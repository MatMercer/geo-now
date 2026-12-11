//go:build !darwin && !windows && !linux && !freebsd && !openbsd && !netbsd && !dragonfly

package autostart

func (a App) enable(string) error      { return ErrUnsupported }
func (a App) disable() error           { return ErrUnsupported }
func (a App) isEnabled() (bool, error) { return false, ErrUnsupported }
