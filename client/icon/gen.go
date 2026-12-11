//go:build ignore

// Generates geo-wall's icons: a globe (disk outline, equator, central
// meridian and two side meridians), supersampled for anti-aliasing.
//
// Run from this directory with: go run gen.go .
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const ss = 8 // supersampling factor per axis

// render draws an n x n globe with fg strokes, optionally on a fill disk.
func render(n int, fg, fill color.NRGBA, filled bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	c := float64(n) / 2
	r := c - float64(n)*0.06
	w := float64(n) * 0.075 // stroke width
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var stroke, inside int
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := float64(x) + (float64(sx)+0.5)/ss - c
					py := float64(y) + (float64(sy)+0.5)/ss - c
					d := math.Hypot(px, py)
					if d > r+w/2 {
						continue
					}
					if d <= r-w/2 {
						inside++
					}
					on := math.Abs(d-r) <= w/2 || // outline
						(math.Abs(py) <= w/2 && d < r) || // equator
						(math.Abs(px) <= w/2 && d < r) // central meridian
					// side meridians: ellipse x^2/(a^2) + y^2/r^2 = 1 with a = r/2
					a := r * 0.5
					e := math.Sqrt(px*px/(a*a)+py*py/(r*r)) * a
					if math.Abs(e-a) <= w/2*0.9 && d < r {
						on = true
					}
					if on {
						stroke++
					}
				}
			}
			total := float64(ss * ss)
			sa := float64(stroke) / total
			fa := 0.0
			if filled {
				fa = float64(inside-min(inside, stroke)) / total
			}
			// composite stroke over fill
			alpha := sa + fa
			if alpha == 0 {
				continue
			}
			mix := func(a, b uint8) uint8 { return uint8((float64(a)*sa + float64(b)*fa) / alpha) }
			img.SetNRGBA(x, y, color.NRGBA{mix(fg.R, fill.R), mix(fg.G, fill.G), mix(fg.B, fill.B), uint8(math.Min(1, alpha) * 255)})
		}
	}
	return img
}

func encode(img image.Image) []byte {
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

// ico wraps PNG images in an ICO container (supported since Windows Vista).
func ico(pngs [][]byte, sizes []int) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, [3]uint16{0, 1, uint16(len(pngs))})
	off := 6 + 16*len(pngs)
	for i, p := range pngs {
		s := uint8(sizes[i] % 256)
		binary.Write(&b, binary.LittleEndian, struct {
			W, H, Colors, Reserved uint8
			Planes, BPP            uint16
			Size, Offset           uint32
		}{s, s, 0, 0, 1, 32, uint32(len(p)), uint32(off)})
		off += len(p)
	}
	for _, p := range pngs {
		b.Write(p)
	}
	return b.Bytes()
}

func main() {
	dir := os.Args[1]
	black := color.NRGBA{0, 0, 0, 255}
	white := color.NRGBA{255, 255, 255, 255}
	ocean := color.NRGBA{30, 110, 200, 255}
	os.WriteFile(filepath.Join(dir, "tray-template.png"), encode(render(44, black, black, false)), 0o644)
	os.WriteFile(filepath.Join(dir, "tray.png"), encode(render(64, white, ocean, true)), 0o644)
	var pngs [][]byte
	sizes := []int{16, 32, 48}
	for _, s := range sizes {
		pngs = append(pngs, encode(render(s, white, ocean, true)))
	}
	os.WriteFile(filepath.Join(dir, "tray.ico"), ico(pngs, sizes), 0o644)
	// Source for the macOS app icon (geo-wall.icns, built by the Makefile).
	os.WriteFile(filepath.Join(dir, "app.png"), encode(render(1024, white, ocean, true)), 0o644)
}
