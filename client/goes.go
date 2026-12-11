package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/davidbyttow/govips/v2/vips"
	"matbm.net/geonow/client/wallpaper"
	"matbm.net/geonow/imagery"
)

const jpegQuality = 92

// layout controls where the Earth is placed on each display.
type layout struct {
	avoidNotch   bool // keep the Earth below the notch
	avoidMenuBar bool // keep the Earth below the menu bar
}

// setGoesWallpaper downloads the latest GOES image and sets it as the
// wallpaper of every display, rendered at each display's exact pixel size.
func setGoesWallpaper(l layout) error {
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

	// Displays with the same layout share one rendered image.
	rendered := map[[3]int]string{}
	for _, d := range displays {
		top := l.topInset(d)
		layout := [3]int{d.Width, d.Height, top}
		imagePath, ok := rendered[layout]
		if !ok {
			jpeg, err := resize(processed.Bytes(), d.Width, d.Height, top)
			if err != nil {
				return err
			}
			imagePath = filepath.Join(dir, fmt.Sprintf("goes-latest-%dx%d-top%d.jpg", d.Width, d.Height, top))
			if err := os.WriteFile(imagePath, jpeg, 0o644); err != nil {
				return fmt.Errorf("failed to write image to disk: %w", err)
			}
			log.Printf("Image saved to %s", imagePath)
			rendered[layout] = imagePath
		}

		if err := wallpaper.SetFor(d, imagePath); err != nil {
			return fmt.Errorf("failed to set wallpaper: %w", err)
		}
		log.Printf("Wallpaper set on %s (%dx%d)", d.Name, d.Width, d.Height)
	}
	return nil
}

// topInset returns how many pixels at the top of d the Earth must stay
// below.
func (l layout) topInset(d wallpaper.Display) int {
	top := 0
	if l.avoidNotch {
		top = max(top, d.NotchHeight)
	}
	if l.avoidMenuBar {
		top = max(top, d.MenuBarHeight)
	}
	return top
}

// resize fits the square GOES image inside a targetWidth x targetHeight
// canvas with black bars, the same way handlers.resizeImage does. The Earth is
// kept out of the top topInset pixels and centered in the area below them.
func resize(img []byte, targetWidth, targetHeight, topInset int) ([]byte, error) {
	log.Printf("Resizing image to %dx%d (top inset %d)...", targetWidth, targetHeight, topInset)
	if topInset < 0 || topInset >= targetHeight {
		topInset = 0
	}
	vipsImg, err := vips.NewImageFromBuffer(img)
	if err != nil {
		return nil, fmt.Errorf("failed to load image for resizing: %w", err)
	}
	defer vipsImg.Close()

	availableHeight := targetHeight - topInset
	side := min(targetWidth, availableHeight)
	embedLeft := (targetWidth - side) / 2
	embedTop := topInset + (availableHeight-side)/2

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
