package main

import (
	_ "embed"

	"fyne.io/systray"
)

// A template icon is drawn black or white by macOS to match the menu bar.
//
//go:embed icon/tray-template.png
var trayTemplateIcon []byte

//go:embed icon/tray.png
var trayIcon []byte

func setTrayIcon() {
	systray.SetTemplateIcon(trayTemplateIcon, trayIcon)
}
