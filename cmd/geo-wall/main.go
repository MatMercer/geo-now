// Command geo-wall keeps the desktop wallpaper set to the latest GOES-East
// full disk image, refreshing it every 30 minutes.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/davidbyttow/govips/v2/vips"
	"matbm.net/geonow/imagery"
	"matbm.net/geonow/wallpaper"
)

const (
	refreshInterval = 30 * time.Minute
	jpegQuality     = 92
)

func main() {
	vips.Startup(nil)
	defer vips.Shutdown()

	for {
		if err := setGoesWallpaper(); err != nil {
			log.Fatalf("Failed to set GOES wallpaper: %v", err)
		}
		time.Sleep(refreshInterval)
	}
}

// setGoesWallpaper downloads the latest GOES image and sets it as the
// wallpaper of every display, rendered at each display's exact pixel size.
func setGoesWallpaper() error {
	displays, err := wallpaper.Displays()
	if err != nil {
		return fmt.Errorf("failed to list displays: %w", err)
	}

	goesSource := imagery.GoesSource{MaxWidth: 10000}

	log.Println("Downloading GOES image...")
	raw, err := goesSource.DownloadImage()
	if err != nil {
		return fmt.Errorf("failed to download image: %w", err)
	}

	var processed bytes.Buffer
	if err := goesSource.PostProcess(raw, &processed); err != nil {
		return fmt.Errorf("failed to post-process image: %w", err)
	}

	dir, err := outputDir()
	if err != nil {
		return err
	}

	// Displays with the same resolution share one rendered image.
	rendered := map[[2]int]string{}
	for _, d := range displays {
		size := [2]int{d.Width, d.Height}
		imagePath, ok := rendered[size]
		if !ok {
			jpeg, err := resize(processed.Bytes(), d.Width, d.Height)
			if err != nil {
				return err
			}
			imagePath = filepath.Join(dir, fmt.Sprintf("goes-latest-%dx%d.jpg", d.Width, d.Height))
			if err := os.WriteFile(imagePath, jpeg, 0o644); err != nil {
				return fmt.Errorf("failed to write image to disk: %w", err)
			}
			log.Printf("Image saved to %s", imagePath)
			rendered[size] = imagePath
		}

		if err := wallpaper.SetFor(d, imagePath); err != nil {
			return fmt.Errorf("failed to set wallpaper: %w", err)
		}
		log.Printf("Wallpaper set on %s (%dx%d)", d.Name, d.Width, d.Height)
	}
	return nil
}

// resize fits the square GOES image inside a targetWidth x targetHeight
// canvas with black bars, the same way handlers.resizeImage does.
func resize(img []byte, targetWidth, targetHeight int) ([]byte, error) {
	log.Printf("Resizing image to %dx%d...", targetWidth, targetHeight)
	vipsImg, err := vips.NewImageFromBuffer(img)
	if err != nil {
		return nil, fmt.Errorf("failed to load image for resizing: %w", err)
	}
	defer vipsImg.Close()

	side := min(targetWidth, targetHeight)
	embedLeft := (targetWidth - side) / 2
	embedTop := (targetHeight - side) / 2

	if err := vipsImg.ThumbnailWithSize(side, side, vips.InterestingAttention, vips.SizeForce); err != nil {
		return nil, fmt.Errorf("failed to create thumbnail: %w", err)
	}
	if err := vipsImg.EmbedBackground(embedLeft, embedTop, targetWidth, targetHeight, &vips.Color{R: 0, G: 0, B: 0}); err != nil {
		return nil, fmt.Errorf("failed to embed image: %w", err)
	}
	params := vips.NewJpegExportParams()
	params.Quality = jpegQuality
	jpeg, _, err := vipsImg.ExportJpeg(params)
	if err != nil {
		return nil, fmt.Errorf("failed to export image to JPEG: %w", err)
	}
	return jpeg, nil
}

// outputDir returns ~/.config/geo-wall, creating it if needed.
func outputDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".config", "geo-wall")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
