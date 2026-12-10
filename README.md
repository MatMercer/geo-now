# geonow

## geo-wall: live Earth wallpaper

`cmd/geo-wall` sets your desktop wallpaper to the latest GOES-East full disk
image and refreshes it every 30 minutes.

Supported OS: macOS. On other systems it exits with an "unsupported" error.

1. Install Go 1.26+ and libvips (`brew install go vips`).
2. Build it:
   ```sh
   # Homebrew keeps libarchive (a vips dependency) out of the default
   # pkg-config path, so point pkg-config at it.
   export PKG_CONFIG_PATH="$(brew --prefix libarchive)/lib/pkgconfig"
   go build ./cmd/geo-wall
   ```
3. Run `./geo-wall`. The first run asks for permission to control System Events.

The current image is kept at `~/.config/geo-wall/goes-latest.jpg`.

### Adding another OS

The app only calls `wallpaper.Set(path)`. To support a new OS, add
`wallpaper/wallpaper_<goos>.go` with a `set(path string) error` function, and
exclude that OS from the `//go:build` line in `wallpaper/wallpaper_unsupported.go`.
