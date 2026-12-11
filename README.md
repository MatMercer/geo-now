# GeoNow

## Layout

- `server/`: the GeoNow HTTP server (image handler, redirector, rate limiting). Build with `go build -o geonow ./server` or the `Dockerfile`.
- `client/`: GeoWall, the desktop tray app, with its `wallpaper`, `autostart` and `power` packages. Build with `make`.
- `imagery/`: GOES and Himawari image fetching, shared by both.

## GeoWall: live Earth wallpaper

GeoWall (`client/`) sets your desktop wallpaper to the latest GOES-East full disk
image and refreshes it every 30 minutes, pausing while the displays sleep and
catching up when they wake. Each display gets an image rendered
at its exact pixel size, so macOS never rescales it.

Supported OS: macOS. On other systems it exits with an "unsupported" error.

1. Install Go 1.26+ and libvips (`brew install go vips`).
2. Build it with `make` (the binary lands in `build/geowall`). The Makefile
   points pkg-config at Homebrew's libarchive, a vips dependency it does not
   find on its own.
3. Run `make run`. It lives in the system tray (the menu bar on macOS), whose
   menu shows when the image was last updated and has Force Refresh, the
   notch and menu bar toggles, Start at Login, and Quit.

By default the Earth is kept below the notch and the menu bar. Pass
`-avoid-notch=false` or `-avoid-menu-bar=false` to start with those toggles off.

The current images are kept in `~/.config/geowall/` as
`goes-latest-<width>x<height>-top<inset>.jpg`.

### macOS app

`make app` builds `build/GeoWall.app`, a menu bar app (no Dock icon) that
runs on Macs without Homebrew: libvips and its dependencies are copied into
`Contents/Frameworks` (needs `brew install dylibbundler`). `make dmg` wraps it
in `build/GeoWall.dmg`, which opens to the usual window for dragging the app
onto Applications (needs `brew install create-dmg`; the first run asks to let
your terminal control Finder, which lays out the window).

The app is signed ad hoc, which runs on the Mac that built it but is blocked
by Gatekeeper elsewhere. To distribute it, sign with a Developer ID and
notarize:

```sh
xcrun notarytool store-credentials geowall   # once
make notarize SIGN_IDENTITY="Developer ID Application: Name (TEAMID)" NOTARY_PROFILE=geowall
```

The app runs on the macOS version its bundled libraries were built for
(Homebrew builds them for the Mac that installs them) and later; the
Makefile writes that version into the app's `LSMinimumSystemVersion`.

**Releases:** pushing a tag such as `v0.2.0` makes the Release workflow build
`geowall-0.2.0-macos-arm64.dmg` on GitHub's oldest Apple Silicon runner
(macOS 15) and publish it as a GitHub release. Pull requests that touch the
app build the dmg as a workflow artifact.

The bundle is built for the Mac's own architecture (Homebrew only installs
vips for it): build on an Apple Silicon Mac and on an Intel Mac for both.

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
`client/wallpaper/wallpaper_<goos>.go` with `displays()` and `setFor()`, and
exclude that OS from the `//go:build` line in `client/wallpaper/wallpaper_unsupported.go`.
