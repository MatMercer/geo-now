# geonow

## geo-wall: live Earth wallpaper

`cmd/geo-wall` sets your desktop wallpaper to the latest GOES-East full disk
image and refreshes it every 30 minutes. Each display gets an image rendered
at its exact pixel size, so macOS never rescales it.

Supported OS: macOS. On other systems it exits with an "unsupported" error.

1. Install Go 1.26+ and libvips (`brew install go vips`).
2. Build it:
   ```sh
   # Homebrew keeps libarchive (a vips dependency) out of the default
   # pkg-config path, so point pkg-config at it.
   export PKG_CONFIG_PATH="$(brew --prefix libarchive)/lib/pkgconfig"
   go build ./cmd/geo-wall
   ```
3. Run `./geo-wall`. It lives in the system tray (the menu bar on macOS), whose
   menu shows when the image was last updated and has Force Refresh, the
   notch and menu bar toggles, Start at Login, and Quit.

By default the Earth is kept below the notch and the menu bar. Pass
`-avoid-notch=false` or `-avoid-menu-bar=false` to start with those toggles off.

The current images are kept in `~/.config/geo-wall/` as
`goes-latest-<width>x<height>-top<inset>.jpg`.

### Start at Login

The `autostart` package hides the per-OS work behind `Enable`, `Disable` and
`IsEnabled`:

- **macOS:** from a `.app` on macOS 13+, the app registers itself as a login
  item (it shows in System Settings > General > Login Items). A bare binary
  gets a LaunchAgent in `~/Library/LaunchAgents` instead.
- **Windows:** a value under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`.
- **Linux/BSD:** an XDG entry in `~/.config/autostart`.

### Adding another OS

The app only calls `wallpaper.Displays()` and `wallpaper.SetFor(display, path)`
(or `wallpaper.Set(path)` for every display). To support a new OS, add
`wallpaper/wallpaper_<goos>.go` with `displays()` and `setFor()`, and
exclude that OS from the `//go:build` line in `wallpaper/wallpaper_unsupported.go`.
