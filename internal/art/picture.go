package art

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

// picture paints w×h pixels, each from the color and coverage of its center.
// Soft edges are blended into the background, since not every terminal can.
func picture(w, h int, bg RGB, at func(x, y float64) (RGB, float64)) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	rows := make(chan int, h)
	for y := range h {
		rows <- y
	}
	close(rows)
	var painters sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		painters.Go(func() {
			for y := range rows {
				line := img.Pix[y*img.Stride:]
				for x := range w {
					c, a := at(float64(x)+0.5, float64(y)+0.5)
					if a < 0.02 {
						continue
					}
					c = Mix(bg, c, a)
					line[x*4], line[x*4+1], line[x*4+2], line[x*4+3] = tone(c.R), tone(c.G), tone(c.B), 255
				}
			}
		})
	}
	painters.Wait()
	return img
}

// tone rounds a color to one of 32 levels. Terminals show 256 colors at most
// in a picture, and fewer of them make it quicker to send.
func tone(v uint8) uint8 { return uint8(min(255, (int(v)+4)/8*8)) }

// edge is the coverage of a pixel whose center is d pixels outside of a shape.
func edge(d float64) float64 { return clamp01(0.5 - d) }

// Frame is a golden line with round corners around a picture, with a mat in
// between.
type Frame struct {
	Mat          RGB
	Line, Radius float64
	Inner        image.Rectangle // where the picture is
	InnerRadius  float64
}

// Picture draws the frame w×h pixels big around the pixels that at returns.
func (f Frame) Picture(w, h int, p Palette, bg RGB, at func(x, y int) color.Color) *image.NRGBA {
	in := f.Inner
	return picture(w, h, bg, func(x, y float64) (RGB, float64) {
		out := roundBox(x, y, 0, 0, float64(w), float64(h), f.Radius)
		// The light falls on the frame from the top left.
		c := Ramp{p.Light, p.Gold, p.Copper}.At((x/float64(w) + y/float64(h)) / 2)
		c = Mix(c, f.Mat, edge(out+f.Line))
		if q := image.Pt(int(x), int(y)); q.In(in) {
			d := roundBox(x, y, float64(in.Min.X), float64(in.Min.Y), float64(in.Max.X), float64(in.Max.Y), f.InnerRadius)
			c = Mix(c, FromColor(at(q.X, q.Y)), edge(d))
		}
		return c, edge(out)
	})
}

// roundBox is the distance from a point to a box with round corners, negative
// inside.
func roundBox(x, y, x0, y0, x1, y1, r float64) float64 {
	qx := math.Abs(x-(x0+x1)/2) - (x1-x0)/2 + r
	qy := math.Abs(y-(y0+y1)/2) - (y1-y0)/2 + r
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
}
