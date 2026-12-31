package art

import (
	"image"
	"math"
)

// Strings is the number of strings of the harp. Small ones have fewer.
const Strings = 9

// Harp is one frame of the David mark: the harp he played for the king. Its
// strings are the bars of an equalizer.
type Harp struct {
	Levels [Strings]float64 // 0..1, how far each string is lit, the longest first
}

// Palette is the set of colors the mark and the name are drawn with.
type Palette struct {
	Light  RGB // the hottest point of the metal
	Gold   RGB
	Copper RGB
	Lapis  RGB // the lacquer of the harp, and the shadow of the letters
	Ink    RGB // the lacquer in the dark
}

// Metal is the color of gold from its lit side, 0, to its dark one, 1. It comes
// in bands, because a smooth change needs more pixels than there are.
func (p Palette) Metal(t, bands float64) RGB {
	return Ramp{p.Light, p.Gold, p.Gold, p.Copper}.At(math.Round(t*bands) / bands)
}

// The harp is drawn on a square of 64 units. Its three parts are curves: the
// neck goes up from the shoulder on the left to the pin, the pillar down from
// there to the foot, and the body closes the triangle.
var (
	neck   = curve{{9, 19}, {23, 31}, {31, 5}, {52, 8}}
	body   = curve{{9, 20}, {12, 39}, {27, 49}, {47, 56}}
	pillar = curve{{53, 8}, {59, 24}, {57, 42}, {52, 57}}
)

type point struct{ x, y float64 }

// curve is a cubic Bézier curve.
type curve [4]point

func (c curve) at(t float64) point {
	u := 1 - t
	k := [4]float64{u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t}
	var p point
	for i := range c {
		p.x += k[i] * c[i].x
		p.y += k[i] * c[i].y
	}
	return p
}

// dots are places along a curve, close enough to each other to measure from.
func (c curve) dots() (out [65]point) {
	for i := range out {
		out[i] = c.at(float64(i) / 64)
	}
	return out
}

// near finds the place of a curve that is closest to p: where it is, from 0 to
// 1, how far away, and whether p is above it, for someone who follows the curve
// to the right.
func near(dots *[65]point, p point) (t, d float64, above bool) {
	at, best := 0, math.Inf(1)
	for i, q := range dots {
		if e := (p.x-q.x)*(p.x-q.x) + (p.y-q.y)*(p.y-q.y); e < best {
			at, best = i, e
		}
	}
	a, b := dots[max(0, at-1)], dots[min(len(dots)-1, at+1)]
	return float64(at) / 64, math.Sqrt(best), (b.x-a.x)*(p.y-a.y) < (b.y-a.y)*(p.x-a.x)
}

// Canvas draws the mark on n×n pixels. It is designed for 64 of them.
func (h Harp) Canvas(n int, p Palette) *Canvas {
	cv := NewCanvas(n, n)
	unit := float64(n) / 64
	wood := frame(n, p)

	// The strings hang between the neck and the body, one pixel wide and at the
	// same distance from each other.
	solid := func(x, y int) bool { _, on := wood[image.Pt(x, y)]; return on }
	pitch := max(2, int(math.Round(4.4*unit)))
	for i, level := range h.Levels {
		x := int(53*unit) - (i+1)*pitch
		top := 0
		for top < n && !solid(x, top) {
			top++
		}
		for top < n && solid(x, top) {
			top++
		}
		end := top
		for end < n && !solid(x, end) {
			end++
		}
		if end == n || end-top < 2 {
			continue // there is no room for this one
		}
		lit := end - int(math.Round(level*float64(end-top)))
		for y := top; y < end; y++ {
			switch {
			case y == lit || y == lit+1 && n >= 40:
				cv.Set(x, y, p.Light)
			case y > lit:
				cv.Set(x, y, p.Gold)
			default:
				cv.Set(x, y, p.Lapis)
			}
		}
	}
	if n >= tiny {
		for at := range wood {
			cv.Set(at.X+1, at.Y+1, p.Lapis)
		}
	}
	for at, c := range wood {
		cv.Set(at.X, at.Y, c)
	}
	return cv
}

// tiny is the size below which there is only room for thin lines: no shadow, no
// golden edge around the body and no pin.
const tiny = 20

// frame is everything of the harp that does not move.
func frame(n int, p Palette) map[image.Point]RGB {
	unit := float64(n) / 64
	fine := n >= 40 // there is room for the light on the edges and for the grain
	least := func(units, pixels float64) float64 {
		if n < tiny {
			pixels *= 0.62
		}
		return math.Max(units, pixels/unit)
	}
	centered := func(v float64) float64 { return (math.Floor(v*unit) + 0.5) / unit }
	pin := point{centered(54), centered(7.5)} // or it would look bent
	foot, floor := int(math.Round(57*unit)), int(math.Round(61.5*unit))
	necks, bodies, pillars := neck.dots(), body.dots(), pillar.dots()

	out := map[image.Point]RGB{}
	for y := range floor {
		for x := range n {
			q := point{(float64(x) + 0.5) / unit, (float64(y) + 0.5) / unit}
			metal := func(darker float64) RGB { return p.Metal(clamp01((q.y-3)/58+darker), 6) }
			set := func(c RGB) { out[image.Pt(x, y)] = c }

			t, d, above := near(&bodies, q)
			if w := least(2.8+3.6*t, 1); d <= w {
				switch {
				case n < tiny:
					set(p.Lapis)
				case d > w-least(1.6, 0.9) && above:
					set(metal(-0.1))
				case d > w-least(1.6, 0.9):
					set(metal(0.1))
				case fine && int(d/1.4)%2 == 1:
					set(Mix(p.Ink, p.Lapis, 0.62))
				default:
					set(Mix(p.Ink, p.Lapis, 0.95))
				}
			}
			if _, d, above = near(&pillars, q); d <= least(2.3, 0.9) {
				c := metal(0)
				if fine && above && d > 0.9 {
					c = Mix(c, p.Light, 0.55)
				}
				set(c)
			}
			if t, d, above = near(&necks, q); d <= least(2.5+0.5*t, 1) {
				c := metal(0)
				if fine && above && d > 1 {
					c = Mix(c, p.Light, 0.6)
				}
				set(c)
			}
			switch d := math.Hypot(q.x-pin.x, q.y-pin.y); {
			case n < tiny:
			case d < least(1.5, 0.8):
				set(p.Copper)
			case d <= 5.2:
				set(metal(-0.1))
			}
			if wider := 0.6 * (q.y - 57); y >= foot && q.x > 40-wider && q.x < 57+wider {
				set(metal(-0.1))
			}
		}
	}
	return out
}

// Play is the mark while music plays. Every whole number of rounds looks the
// same, so a round can be shown over and over.
func Play(t float64) Harp {
	var h Harp
	t *= 2 * math.Pi
	for i := range Strings {
		k := float64(i)
		wave := 0.5*math.Sin(t+k*1.7) + 0.3*math.Sin(2*t+k*2.9) + 0.2*math.Sin(3*t+k*0.7)
		h.Levels[i] = math.Max(0.15, clamp01(0.62+0.42*wave))
	}
	return h
}
