package art

import (
	"image"
	"math"
)

// The name is drawn, not typed: heavy letters in bands of gold, like a sunset,
// with a blue shadow.

// glyph tells which pixels belong to a letter w pixels wide and h high whose
// lines are s thick. Points are the centers of pixels.
type glyph struct {
	wide float64 // relative to the height
	gap  float64 // the share of the free space that comes after it: slanted letters look further apart
	has  func(x, y, w, h, s float64) bool
}

var word = []glyph{letterD, letterA, letterV, letterI, letterD}

var letterD = glyph{0.86, 0.8, func(x, y, w, h, s float64) bool {
	r := h / 2
	if x > w-r {
		d := math.Hypot(x-(w-r), y-r)
		return d <= r && d > r-s
	}
	return x < s || y < s || y > h-s
}}

var letterA = glyph{1, 0.35, func(x, y, w, h, s float64) bool {
	bar := math.Round(0.64 * h)
	in, leg := legs(x, 1-(y-0.5)/(h-1), w, s)
	return in && (leg || y > bar && y < bar+s-1)
}}

var letterV = glyph{1, 0.8, func(x, y, w, h, s float64) bool {
	_, leg := legs(x, (y-0.5)/(h-1), w, s)
	return leg
}}

var letterI = glyph{0.2, 1.05, func(x, y, w, h, s float64) bool { return true }}

// legs are the two slanted lines of A and V, which meet in a flat end where near
// is 1. A point can be inside of them, and on one of them.
func legs(x, near, w, s float64) (in, on bool) {
	edge := w/2 - (w/2-0.55*s)*near
	x = math.Abs(x - w/2)
	return x <= edge, x <= edge && x > edge-1.02*s
}

// WordmarkWidth is the least space the name needs.
const WordmarkWidth = 53

// Lettering is the name at one moment.
type Lettering struct {
	Sweep float64 // place of a band of light, 0 left and 1 right; hidden elsewhere
}

// lettering is how the name fits into a width: how high it is, and where each
// letter begins.
func lettering(w int) (h int, starts []int) {
	h = (w - 1) / 5
	room, shares := w-1, 0.0
	for i, g := range word {
		room -= g.width(h)
		if i < len(word)-1 {
			shares += g.gap
		}
	}
	x := 0
	for _, g := range word {
		starts = append(starts, x)
		gap := max(2, int(math.Round(float64(room)*g.gap/shares)))
		room, shares = room-gap, shares-g.gap
		x += g.width(h) + gap
	}
	return h, starts
}

func (g glyph) width(h int) int { return int(math.Round(g.wide * float64(h))) }

// Canvas draws the name w pixels wide.
func (l Lettering) Canvas(w int, p Palette) *Canvas {
	h, starts := lettering(w)
	cv := NewCanvas(w, h+1) // the last row is for the shadow
	stroke := math.Round(0.19 * float64(h))
	var letters []image.Point
	for i, g := range word {
		wide := g.width(h)
		for y := range h {
			for x := range wide {
				if g.has(float64(x)+0.5, float64(y)+0.5, float64(wide), float64(h), stroke) {
					letters = append(letters, image.Pt(starts[i]+x, y))
				}
			}
		}
	}
	// Light leans, like it does on a polished edge.
	place := func(at image.Point) float64 { return (float64(at.X) + 0.6*float64(h-1-at.Y)) / float64(w) }
	for _, at := range letters {
		cv.Set(at.X+1, at.Y+1, p.Lapis)
	}
	for _, at := range letters {
		c := p.Metal(float64(at.Y)/float64(h-1), 6)
		white := RGB{255, 255, 255}
		switch away := math.Abs(place(at) - l.Sweep); {
		case away < 0.025:
			c = Mix(c, white, 0.85)
		case away < 0.06:
			c = Mix(c, white, 0.45)
		}
		cv.Set(at.X, at.Y, c)
	}
	return cv
}
