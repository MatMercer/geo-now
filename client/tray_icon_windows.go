package main

import (
	_ "embed"

	"fyne.io/systray"
)

// Windows needs the tray icon in ICO format.
//
//go:embed icon/tray.ico
var trayIcon []byte

func setTrayIcon() {
	systray.SetIcon(trayIcon)
}
