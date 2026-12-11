// Command geo-wall keeps the desktop wallpaper set to the latest GOES-East
// full disk image, refreshing it every 30 minutes. It lives in the system
// tray (the menu bar on macOS), whose menu can refresh the image or quit.
package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/systray"
	"github.com/davidbyttow/govips/v2/vips"
	"matbm.net/geonow/client/autostart"
)

const refreshInterval = 30 * time.Minute

// loginItem starts geo-wall at login.
var loginItem = autostart.App{ID: "net.matbm.geo-wall", Name: "geo-wall"}

var (
	avoidNotch   = flag.Bool("avoid-notch", true, "keep the Earth below the notch")
	avoidMenuBar = flag.Bool("avoid-menu-bar", true, "keep the Earth below the menu bar")
)

func main() {
	flag.Parse()

	useBundledVips()
	// vips logs every step at info level; keep warnings and errors only.
	vips.LoggingSettings(nil, vips.LogLevelWarning)
	vips.Startup(nil)

	u := &updater{
		layout:  layout{avoidNotch: *avoidNotch, avoidMenuBar: *avoidMenuBar},
		refresh: make(chan struct{}, 1),
	}
	// systray.Run must own the main thread (a macOS requirement) and only
	// returns after systray.Quit.
	systray.Run(u.onReady, vips.Shutdown)
}

// useBundledVips keeps a libvips that was copied into the app bundle (see
// the Makefile) from loading the optional modules of a system-wide libvips:
// vips looks for them under $VIPSHOME, which defaults to the prefix it was
// built with, and modules built against another copy of libvips can crash
// it. JPEG support, all geo-wall needs, is built into libvips itself.
func useBundledVips() {
	if os.Getenv("VIPSHOME") != "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	contents := filepath.Join(filepath.Dir(exe), "..")
	if libs, _ := filepath.Glob(filepath.Join(contents, "Frameworks", "libvips*.dylib")); len(libs) > 0 {
		os.Setenv("VIPSHOME", filepath.Clean(contents))
	}
}

// updater sets the wallpaper on a timer and on request, one update at a
// time.
type updater struct {
	mu      sync.Mutex
	layout  layout
	refresh chan struct{} // buffered: one pending request is enough
	status  *systray.MenuItem
}

func (u *updater) onReady() {
	setTrayIcon()
	systray.SetTooltip("geo-wall")

	u.status = systray.AddMenuItem("Starting…", "")
	u.status.Disable()
	refresh := systray.AddMenuItem("Force Refresh", "Download the latest image now")
	systray.AddSeparator()
	notch := systray.AddMenuItemCheckbox("Avoid Notch", "Keep the Earth below the notch", u.layout.avoidNotch)
	menuBar := systray.AddMenuItemCheckbox("Avoid Menu Bar", "Keep the Earth below the menu bar", u.layout.avoidMenuBar)
	systray.AddSeparator()
	startAtLogin := systray.AddMenuItemCheckbox("Start at Login", "Start geo-wall when you log in", false)
	if on, err := loginItem.IsEnabled(); err != nil {
		log.Printf("Start at login unavailable: %v", err)
		startAtLogin.Disable()
	} else if on {
		startAtLogin.Check()
	}
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit", "Quit geo-wall")

	go u.run()
	go func() {
		for {
			select {
			case <-refresh.ClickedCh:
				u.requestRefresh()
			case <-notch.ClickedCh:
				u.toggle(notch, func(l *layout, on bool) { l.avoidNotch = on })
			case <-menuBar.ClickedCh:
				u.toggle(menuBar, func(l *layout, on bool) { l.avoidMenuBar = on })
			case <-startAtLogin.ClickedCh:
				toggleStartAtLogin(startAtLogin)
			case <-quit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

// run updates the wallpaper now, then again every refreshInterval or as soon
// as a refresh is requested.
func (u *updater) run() {
	timer := time.NewTimer(0)
	for {
		select {
		case <-timer.C:
		case <-u.refresh:
		}
		u.status.SetTitle("Updating…")
		u.mu.Lock()
		l := u.layout
		u.mu.Unlock()
		if err := setGoesWallpaper(l); err != nil {
			log.Printf("Failed to set GOES wallpaper: %v", err)
			u.status.SetTitle("Update failed at " + time.Now().Format("15:04"))
		} else {
			u.status.SetTitle("Updated at " + time.Now().Format("15:04"))
		}
		timer.Reset(refreshInterval)
	}
}

// requestRefresh asks run to update now. A request made while one is
// already pending is dropped.
func (u *updater) requestRefresh() {
	select {
	case u.refresh <- struct{}{}:
	default:
	}
}

// toggle flips a checkbox item, applies it to the layout and redraws the
// wallpaper with it.
func (u *updater) toggle(item *systray.MenuItem, apply func(*layout, bool)) {
	on := !item.Checked()
	if on {
		item.Check()
	} else {
		item.Uncheck()
	}
	u.mu.Lock()
	apply(&u.layout, on)
	u.mu.Unlock()
	u.requestRefresh()
}

// toggleStartAtLogin turns starting at login on or off, then shows the state
// the OS actually reports.
func toggleStartAtLogin(item *systray.MenuItem) {
	var err error
	if item.Checked() {
		err = loginItem.Disable()
	} else {
		err = loginItem.Enable()
	}
	switch {
	case errors.Is(err, autostart.ErrNeedsApproval):
		log.Print(err)
	case err != nil:
		log.Printf("Failed to change start at login: %v", err)
	}
	if on, err := loginItem.IsEnabled(); err == nil && on {
		item.Check()
	} else {
		item.Uncheck()
	}
}
