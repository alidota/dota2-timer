// Command appicon renders the countdown dial from a 64-unit grid.
// Run from the project root. No fonts or third-party imagery are needed.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// segment measures distance to a hand with rounded ends, from the pivot.
func segment(x, y, u, v float64) float64 {
	t := min(1, max(0, (x*u+y*v)/(u*u+v*v)))
	return math.Hypot(x-t*u, y-t*v)
}

func pixel(x, y float64) color.NRGBA {
	x, y = x-32, y-32
	if math.Hypot(max(math.Abs(x)-18, 0), max(math.Abs(y)-18, 0)) > 14 {
		return color.NRGBA{}
	}
	mint := color.NRGBA{91, 222, 191, 255}
	white := color.NRGBA{240, 242, 245, 255}
	// The missing eighth of the ring frames a diamond at 1:30.
	r := math.Hypot(x, y)
	if math.Abs(x-14.5)+math.Abs(y+14.5) <= 6.5 {
		return mint
	}
	if math.Abs(r-20.5) <= 2.6 && !(x > 0 && y < 0 && math.Abs(x+y) < 11.5) {
		return mint
	}
	if segment(x, y, 0, -11) <= 2.4 || segment(x, y, 8, 5) <= 2.4 || r <= 3.2 {
		return white
	}
	return color.NRGBA{32, 35, 41, 255}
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
