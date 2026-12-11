//go:build linux || freebsd || openbsd || netbsd || dragonfly

package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// XDG desktops (GNOME, KDE, XFCE, ...) start the .desktop entries found in
// $XDG_CONFIG_HOME/autostart at login.

func (a App) desktopPath() (string, error) {
	dir, err := os.UserConfigDir() // $XDG_CONFIG_HOME or ~/.config
	if err != nil {
		return "", fmt.Errorf("autostart: find config dir: %w", err)
	}
	return filepath.Join(dir, "autostart", a.ID+".desktop"), nil
}

func (a App) enable(exe string) error {
	path, err := a.desktopPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	if err := os.WriteFile(path, desktopEntry(a.Name, exe), 0o644); err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	return nil
}

func (a App) disable() error {
	path, err := a.desktopPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("autostart: %w", err)
	}
	return nil
}

func (a App) isEnabled() (bool, error) {
	path, err := a.desktopPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
