// Package wallpaper sets the desktop wallpaper without the caller having to
// know which operating system it runs on.
//
// Each supported OS provides displays and setFor in a file guarded by a build
// constraint (wallpaper_<goos>.go). Operating systems without an
// implementation fall back to wallpaper_unsupported.go, which returns
// ErrUnsupported.
package wallpaper

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// ErrUnsupported is returned on operating systems that have no wallpaper
// implementation yet.
var ErrUnsupported = errors.New("wallpaper: not supported on " + runtime.GOOS)

// Display is a screen the wallpaper can be set on.
type Display struct {
	// ID identifies the display for SetFor. It is only meaningful while the
	// display stays connected.
	ID   int
	Name string
	// Width and Height are the size in pixels the desktop is drawn at. An
	// image of exactly this size is shown without being rescaled.
	Width, Height int
	// NotchHeight is the height in pixels of the camera housing at the top
	// of the display, or 0 if it has none.
	NotchHeight int
	// MenuBarHeight is the height in pixels of the menu bar on this display,
	// or 0 if it has none or it hides automatically.
	MenuBarHeight int
}

// Displays returns the connected displays.
func Displays() ([]Display, error) {
	return displays()
}

// SetFor sets the image at path as the wallpaper of display d.
func SetFor(d Display, path string) error {
	abs, err := checkImage(path)
	if err != nil {
		return err
	}
	return setFor(d, abs)
}

// Set sets the image at path as the wallpaper of every display.
func Set(path string) error {
	ds, err := Displays()
	if err != nil {
		return err
	}
	for _, d := range ds {
		if err := SetFor(d, path); err != nil {
			return err
		}
	}
	return nil
}

// checkImage returns the absolute path of path, which must be a regular file.
func checkImage(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("wallpaper: resolve %q: %w", path, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("wallpaper: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("wallpaper: %q is a directory", abs)
	}
	return abs, nil
}
