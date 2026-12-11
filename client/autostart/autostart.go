// Package autostart starts the running program when the user logs in,
// without the caller having to know which operating system it runs on.
//
// Each supported OS has its own implementation in a file guarded by a build
// constraint: macOS (Service Management for a .app, otherwise a LaunchAgent),
// Windows (the Run registry key) and Linux/BSD (an XDG autostart entry).
// Other systems fall back to autostart_unsupported.go, which returns
// ErrUnsupported.
package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// ErrUnsupported is returned on operating systems that have no autostart
// implementation yet.
var ErrUnsupported = errors.New("autostart: not supported on " + runtime.GOOS)

// ErrNeedsApproval is returned by Enable when the OS registered the program
// but waits for the user to allow it (macOS, in System Settings > General >
// Login Items, which Enable opens).
var ErrNeedsApproval = errors.New("autostart: allow the app in System Settings > General > Login Items")

// App identifies the program to start at login: always the executable that
// is currently running.
type App struct {
	// ID is a reverse-DNS identifier such as "net.matbm.geo-wall". It names
	// the macOS LaunchAgent and the Linux autostart entry.
	ID string
	// Name is shown to the user. It names the Windows registry value.
	Name string
}

// Enable starts the program at every login from now on.
func (a App) Enable() error {
	exe, err := executable()
	if err != nil {
		return err
	}
	return a.enable(exe)
}

// Disable stops starting the program at login. Disabling an app that is not
// enabled is not an error.
func (a App) Disable() error {
	return a.disable()
}

// IsEnabled reports whether the program starts at login.
func (a App) IsEnabled() (bool, error) {
	return a.isEnabled()
}

// executable returns the absolute path of the running program, with symbolic
// links resolved.
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("autostart: find executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}
