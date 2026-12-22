package art

import (
	"image"
	"math"
)

// Dawn is a progress bar that tells a story: the record of the logo rolls over
// the bars of an equalizer, and wherever it has been the night is over.
type Dawn struct {
	Done float64 // 0..1
	Time float64 // seconds, moves the bars, the record and the stars
}

// Canvas draws the bar on w×h pixels, in a golden frame.
func (d Dawn) Canvas(w, h int, p Palette) *Canvas {
	cv := NewCanvas(w, h)
	in := frame(cv, p)
	n := in.Dy() // the record is as high as the picture
	left := in.Min.X + int(math.Round(clamp01(d.Done)*float64(in.Dx()-n)))
	at := float64(left) + float64(n)/2                          // the middle of the record
	day := float64(in.Min.X) + clamp01(d.Done)*float64(in.Dx()) // where the night begins
	d.sky(cv, in, at, day, p)
	d.bars(cv, in, at, day, p)

	sun := Turn(d.Time / 4)
	sun.Spin = at/float64(n)*2*math.Pi + d.Time*0.8 // it rolls
	disc := sun.Canvas(n, p)
	for y := range n {
		for x := range n {
			c, on := disc.At(x, y)
			if on {
				cv.Set(left+x, in.Min.Y+y, coin(float64(x)+0.5-float64(n)/2, float64(y)+0.5-float64(n)/2, c, n, p))
			}
		}
	}
	return cv
}

// coin colors a pixel of a small record. The hole would be too big without it,
// and a really small one has no room for grooves.
func coin(dx, dy float64, c RGB, n int, p Palette) RGB {
	switch d := math.Hypot(dx, dy); {
	case d < 0.8:
		return p.Ink
	case d < 0.13*float64(n):
		return p.Copper
	case d > 0.32*float64(n) || n >= 18:
		return c
	case dx+dy < 0:
		return p.Light
	}
	return p.Gold
}

// frame draws a golden frame with a shadow, like the one of the covers, and
// returns the room inside.
func frame(cv *Canvas, p Palette) image.Rectangle {
	right, bottom := cv.W-2, cv.H-2
	for x := 2; x <= right; x++ {
		cv.Set(x, bottom+1, p.Record)
	}
	for y := 2; y <= bottom; y++ {
		cv.Set(right+1, y, p.Record)
	}
	cv.Set(right, bottom, p.Record)
	for x := 1; x < right; x++ {
		cv.Set(x, 0, p.Light)
		cv.Set(x, bottom, p.Copper)
	}
	for y := 1; y < bottom; y++ {
		c := p.Metal(float64(y)/float64(bottom), 5)
		cv.Set(0, y, c)
		cv.Set(right, y, c)
	}
	return image.Rect(1, 1, right, bottom)
}

// bayer spreads a change of color over pixels that have only one each.
var bayer = [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

func (d Dawn) sky(cv *Canvas, in image.Rectangle, sun, day float64, p Palette) {
	night := Ramp{p.Ink, Mix(p.Ink, p.Record, 0.16), Mix(p.Ink, p.Record, 0.34)}
	light := Ramp{Mix(p.Ink, p.Record, 0.75), Mix(p.Record, p.Copper, 0.48), Mix(p.Ink, p.Copper, 0.82)}
	size := float64(in.Dy())
	for y := in.Min.Y; y < in.Max.Y; y++ {
		deep := float64(y-in.Min.Y) / math.Max(1, size-1)
		for x := in.Min.X; x < in.Max.X; x++ {
			grain := (bayer[y%4][x%4] + 0.5) / 16
			band := math.Min(2, math.Floor(deep*2.4+grain*0.6)) / 2
			// Light goes ahead of the sun, less and less of it.
			ahead := (math.Hypot(float64(x)+0.5-sun, (deep-0.5)*size) - size*0.55) / size
			c := night.At(band)
			if float64(x) < day || clamp01(1-ahead) > grain {
				c = light.At(band)
			} else if deep < 0.6 && star(x, y) && math.Sin(d.Time*1.7+float64(x*7+y*3)) > -0.6 {
				c = Mix(p.Ink, p.Light, 0.55+0.35*float64(x%2))
			}
			cv.Set(x, y, c)
		}
	}
}

// star tells whether there is one at a place of the sky.
func star(x, y int) bool {
	k := uint32(x)*2654435761 ^ uint32(y)*40503*65537
	return (k^k>>13)*2246822519>>16%53 == 0
}

func (d Dawn) bars(cv *Canvas, in image.Rectangle, sun, day float64, p Palette) {
	wide := 2
	if in.Dx() < 110 {
		wide = 1
	}
	room := float64(in.Dy())
	for i := 0; ; i++ {
		x := in.Min.X + 1 + i*(wide+1)
		if x+wide > in.Max.X {
			return
		}
		middle := float64(x) + float64(wide)/2
		lit := middle <= day
		level := silhouette(float64(i)*2, 4)
		if lit {
			level += 0.16 * math.Sin(d.Time*6+float64(i)*0.9) * math.Sin(d.Time*2.1+float64(i)*0.31)
		}
		high := (0.08 + 0.5*clamp01(level)) * room
		// They bow to the record, which would be hard to see among them.
		if r, off := room*0.5+1, math.Abs(middle-sun); off < r {
			high = min(high, room/2-math.Sqrt(r*r-off*off)*0.8)
		}
		top := max(1, int(math.Round(high)))
		for k := range top {
			c := Mix(p.Ink, p.Record, 0.8)
			if k == top-1 {
				c = p.Record
			}
			if lit {
				c = p.Metal(float64(top-1-k)/math.Max(3, float64(top-1)), 4)
			}
			for b := range wide {
				cv.Set(x+b, in.Max.Y-1-k, c)
			}
		}
	}
}
