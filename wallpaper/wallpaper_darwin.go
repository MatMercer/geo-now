package wallpaper

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// setScript sets the picture of every desktop (one per screen) to the file
// passed as the first argument. Passing the path as an argument avoids having
// to escape it inside the AppleScript source.
var setScript = []string{
	"-e", "on run argv",
	"-e", `tell application "System Events" to tell every desktop to set picture to (item 1 of argv)`,
	"-e", "end run",
}

// set sets the wallpaper on macOS.
//
// macOS caches the wallpaper by file path: setting the same path again does
// not redraw the desktop even if the file changed. To make updates visible,
// the image is copied to a uniquely named file, that file is set as the
// wallpaper, and the copies from previous calls are removed.
func set(path string) error {
	dir, err := copyDir()
	if err != nil {
		return err
	}
	name := "wallpaper-" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(path)
	current := filepath.Join(dir, name)
	if err := copyFile(path, current); err != nil {
		return fmt.Errorf("wallpaper: copy image: %w", err)
	}

	args := append(append([]string{}, setScript...), current)
	if out, err := exec.Command("osascript", args...).CombinedOutput(); err != nil {
		os.Remove(current)
		return fmt.Errorf("wallpaper: osascript: %w: %s", err, strings.TrimSpace(string(out)))
	}

	removeOtherCopies(dir, name)
	return nil
}

// copyDir returns the directory holding the wallpaper copies, creating it.
func copyDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("wallpaper: find cache dir: %w", err)
	}
	dir := filepath.Join(cache, "geonow", "wallpaper")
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

// removeOtherCopies deletes every earlier copy in dir except keep. Failures
// are ignored: a leftover file only costs disk space.
func removeOtherCopies(dir, keep string) {
	matches, _ := filepath.Glob(filepath.Join(dir, "wallpaper-*"))
	for _, m := range matches {
		if filepath.Base(m) != keep {
			os.Remove(m)
		}
	}
}
