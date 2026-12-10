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
	screenWidth     = 4096
	screenHeight    = 2160
	refreshInterval = 30 * time.Minute
)

func main() {
	vips.Startup(nil)
	defer vips.Shutdown()

	for {
		if err := setGoesWallpaper(screenWidth, screenHeight); err != nil {
			log.Fatalf("Failed to set GOES wallpaper: %v", err)
		}
		time.Sleep(refreshInterval)
	}
}

// setGoesWallpaper downloads the latest GOES image, post-processes and
// resizes it to targetWidth x targetHeight, then sets it as the wallpaper.
func setGoesWallpaper(targetWidth, targetHeight int) error {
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

	jpeg, err := resize(processed.Bytes(), targetWidth, targetHeight)
	if err != nil {
		return err
	}

	dir, err := outputDir()
	if err != nil {
		return err
	}
	imagePath := filepath.Join(dir, "goes-latest.jpg")
	if err := os.WriteFile(imagePath, jpeg, 0o644); err != nil {
		return fmt.Errorf("failed to write image to disk: %w", err)
	}
	log.Printf("Image saved to %s", imagePath)

	if err := wallpaper.Set(imagePath); err != nil {
		return fmt.Errorf("failed to set wallpaper: %w", err)
	}
	log.Println("Wallpaper set successfully!")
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
	jpeg, _, err := vipsImg.ExportJpeg(nil)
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
