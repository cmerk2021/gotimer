//go:build ignore

// Generates assets/gotimer.png: go run assets/genicon.go
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	const n = 256
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	c := float64(n) / 2
	bg := color.NRGBA{0x26, 0x2a, 0x33, 0xff}
	ring := color.NRGBA{0xff, 0x8c, 0x1a, 0xff}
	hand := color.NRGBA{0xee, 0xee, 0xee, 0xff}
	// distance from point to segment
	seg := func(px, py, ax, ay, bx, by float64) float64 {
		dx, dy := bx-ax, by-ay
		t := math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/(dx*dx+dy*dy)))
		return math.Hypot(px-ax-t*dx, py-ay-t*dy)
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			px, py := float64(x)+.5, float64(y)+.5
			d := math.Hypot(px-c, py-c-8)
			switch {
			case seg(px, py, c, 14, c, 30) < 9: // top button
				img.Set(x, y, ring)
			case d < 92:
				img.Set(x, y, bg)
				if seg(px, py, c, c+8, c, c-60) < 7 || seg(px, py, c, c+8, c+42, c+30) < 7 || d < 12 {
					img.Set(x, y, hand)
				}
			case d < 110:
				img.Set(x, y, ring)
			}
		}
	}
	f, _ := os.Create("assets/gotimer.png")
	defer f.Close()
	png.Encode(f, img)
}
