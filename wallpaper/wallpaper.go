// Package wallpaper sets the desktop wallpaper without the caller having to
// know which operating system it runs on.
//
// Each supported OS provides its own implementation of set in a file guarded
// by a build constraint (wallpaper_<goos>.go). Operating systems without an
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

// ErrUnsupported is returned by Set on operating systems that have no
// wallpaper implementation yet.
var ErrUnsupported = errors.New("wallpaper: not supported on " + runtime.GOOS)

// Set sets the image at path as the desktop wallpaper on every screen.
func Set(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("wallpaper: resolve %q: %w", path, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("wallpaper: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("wallpaper: %q is a directory", abs)
	}
	return set(abs)
}
