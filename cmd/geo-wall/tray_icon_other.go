//go:build !darwin && !windows

package main

import (
	_ "embed"

	"fyne.io/systray"
)

//go:embed icon/tray.png
var trayIcon []byte

func setTrayIcon() {
	systray.SetIcon(trayIcon)
}
