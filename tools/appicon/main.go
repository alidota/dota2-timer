// Command appicon renders the development D-shaped dial from a 64-unit grid.
// Run from the project root. No fonts or third-party imagery are needed.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func pixel(x, y float64) color.NRGBA {
	if math.Hypot(max(math.Abs(x-32)-17, 0), max(math.Abs(y-32)-17, 0)) > 15 {
		return color.NRGBA{}
	}
	t := (x + 2*y) / 192
	bg := color.NRGBA{uint8(56 - 29*t), uint8(124 - 64*t), uint8(244 - 70*t), 255}
	dx, dy := x-30, y-32
	// Flat stem and circular bowl, split at two o'clock.
	radius := math.Hypot(max(0, dx), dy)
	if x >= 14 && radius <= 21 && (x <= 22 || radius >= 13) && !(dx > 0 && dy < 0 && math.Abs(dx+dy) < 10) {
		return color.NRGBA{255, 255, 255, 255}
	}
	// Minute hand and pivot.
	reach := min(15, max(0, (dx-dy)/2))
	if math.Hypot(dx-reach, dy+reach) <= 3.3 || math.Hypot(dx, dy) <= 4.7 {
		return color.NRGBA{96, 255, 225, 255}
	}
	return bg
}
func main() {
	const size = 256
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			var r, g, b, n int
			for j := range 4 {
				for i := range 4 {
					c := pixel((float64(4*x+i)+.5)/16, (float64(4*y+j)+.5)/16)
					if c.A > 0 {
						r += int(c.R)
						g += int(c.G)
						b += int(c.B)
						n++
					}
				}
			}
			if n > 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(n * 255 / 16)})
			}
		}
	}
	f, err := os.Create("frontend/public/timer.png")
	if err != nil {
		panic(err)
	}
	if err = png.Encode(f, img); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
}
