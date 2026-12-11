package wallpaper

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The macOS implementation talks to AppKit (NSScreen, NSWorkspace) through
// JavaScript for Automation, which avoids cgo and needs no extra permission.

// displaysScript prints the screens as JSON, in pixels: points times the
// backing scale factor. The size is the one the desktop is drawn at. The
// notch height is the top safe-area inset (macOS 12+, 0 without a notch); the
// menu bar height is the gap between the top of the frame and the top of the
// visible frame.
const displaysScript = `
ObjC.import("AppKit");
function run() {
	const screens = $.NSScreen.screens, out = [];
	for (let i = 0; i < screens.count; i++) {
		const s = screens.objectAtIndex(i), k = s.backingScaleFactor, f = s.frame, v = s.visibleFrame;
		const notch = s.respondsToSelector("safeAreaInsets") ? s.safeAreaInsets.top : 0;
		const menuBar = (f.origin.y + f.size.height) - (v.origin.y + v.size.height);
		out.push({
			id: ObjC.unwrap(s.deviceDescription.objectForKey("NSScreenNumber")),
			name: ObjC.unwrap(s.localizedName),
			width: Math.round(f.size.width * k),
			height: Math.round(f.size.height * k),
			notch: Math.round(notch * k),
			menuBar: Math.round(menuBar * k),
		});
	}
	return JSON.stringify(out);
}`

// setScript sets the image argv[1] on the screen whose NSScreenNumber is
// argv[0].
const setScript = `
ObjC.import("AppKit");
function run(argv) {
	const id = Number(argv[0]), url = $.NSURL.fileURLWithPath(argv[1]);
	const screens = $.NSScreen.screens;
	for (let i = 0; i < screens.count; i++) {
		const s = screens.objectAtIndex(i);
		if (ObjC.unwrap(s.deviceDescription.objectForKey("NSScreenNumber")) !== id) continue;
		const err = Ref();
		if (!$.NSWorkspace.sharedWorkspace.setDesktopImageURLForScreenOptionsError(url, s, $.NSDictionary.dictionary, err)) {
			throw new Error(ObjC.unwrap(err[0].localizedDescription));
		}
		return "";
	}
	throw new Error("display " + id + " is not connected");
}`

func displays() ([]Display, error) {
	out, err := runJXA(displaysScript)
	if err != nil {
		return nil, err
	}
	var raw []struct {
		ID      int    `json:"id"`
		Name    string `json:"name"`
		Width   int    `json:"width"`
		Height  int    `json:"height"`
		Notch   int    `json:"notch"`
		MenuBar int    `json:"menuBar"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, fmt.Errorf("wallpaper: parse displays: %w", err)
	}
	ds := make([]Display, len(raw))
	for i, r := range raw {
		ds[i] = Display{
			ID:            r.ID,
			Name:          r.Name,
			Width:         r.Width,
			Height:        r.Height,
			NotchHeight:   r.Notch,
			MenuBarHeight: r.MenuBar,
		}
	}
	return ds, nil
}

// setFor sets the wallpaper of one display.
//
// macOS caches the wallpaper by file path: setting the same path again does
// not redraw the desktop even if the file changed. To make updates visible,
// the image is copied to a uniquely named file, that file is set, and the
// display's copies from previous calls are removed.
func setFor(d Display, path string) error {
	dir, err := copyDir()
	if err != nil {
		return err
	}
	prefix := "wallpaper-" + strconv.Itoa(d.ID) + "-"
	name := prefix + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(path)
	current := filepath.Join(dir, name)
	if err := copyFile(path, current); err != nil {
		return fmt.Errorf("wallpaper: copy image: %w", err)
	}

	if _, err := runJXA(setScript, strconv.Itoa(d.ID), current); err != nil {
		os.Remove(current)
		return fmt.Errorf("wallpaper: set %s: %w", d.Name, err)
	}

	removeOtherCopies(dir, prefix, name)
	return nil
}

func runJXA(script string, args ...string) ([]byte, error) {
	cmd := exec.Command("osascript", append([]string{"-l", "JavaScript", "-e", script}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("osascript: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// copyDir returns the directory holding the wallpaper copies, creating it.
func copyDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("wallpaper: find cache dir: %w", err)
	}
	dir := filepath.Join(cache, "geowall", "wallpaper")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("wallpaper: create %s: %w", dir, err)
	}
	return dir, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

// removeOtherCopies deletes the files in dir starting with prefix, except
// keep. Failures are ignored: a leftover file only costs disk space.
func removeOtherCopies(dir, prefix, keep string) {
	matches, _ := filepath.Glob(filepath.Join(dir, prefix+"*"))
	for _, m := range matches {
		if filepath.Base(m) != keep {
			os.Remove(m)
		}
	}
}
