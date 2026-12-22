package art

import (
	"image"
	"math"
)

// The name is drawn, not typed: heavy letters in bands of gold, like a sunset,
// with a blue shadow. Both of its round letters are records with a spindle.

// glyph tells which pixels belong to a letter w pixels wide and h high whose
// lines are s thick. Points are the centers of pixels.
type glyph struct {
	wide float64 // relative to the height
	has  func(x, y, w, h, s float64) (on, spindle bool)
}

var word = []glyph{letterA, letterP, letterO, letterL, letterO}

var letterO = glyph{1, func(x, y, w, h, s float64) (bool, bool) {
	r := h / 2
	d := math.Hypot(x-r, y-r)
	return d <= r && d > r-s, d <= 0.085*h
}}

var letterL = glyph{0.6, func(x, y, w, h, s float64) (bool, bool) { return x < s || y > h-s, false }}

var letterP = glyph{0.77, func(x, y, w, h, s float64) (bool, bool) {
	r := math.Round(0.66*h) / 2
	if d := math.Hypot(x-(w-r), y-r); x > w-r {
		return d <= r && d > r-s, false
	}
	return x < s || y < s || y > 2*r-s && y < 2*r, false
}}

var letterA = glyph{1, func(x, y, w, h, s float64) (bool, bool) {
	// Two legs that meet in a flat top.
	leg := w/2 - (w/2-0.55*s)*(1-(y-0.5)/(h-1))
	x = math.Abs(x - w/2)
	bar := math.Round(0.64 * h)
	return x <= leg && (x > leg-1.02*s || y > bar && y < bar+s-1), false
}}

// WordmarkWidth is the least space the name needs.
const WordmarkWidth = 53

// Lettering is the name at one moment.
type Lettering struct {
	Reveal float64 // 0..1, how much of it has been drawn, from left to right
	Sweep  float64 // place of a band of light, 0 left and 1 right; hidden elsewhere
}

// lettering is how the name fits into a width.
func lettering(w int) (h, gap int) {
	h = (w - 1) / 5
	room := w - 1
	for _, g := range word {
		room -= int(math.Round(g.wide * float64(h)))
	}
	return h, room / (len(word) - 1)
}

// Canvas draws the name w pixels wide.
func (l Lettering) Canvas(w int, p Palette) *Canvas {
	h, gap := lettering(w)
	cv := NewCanvas(w, h+1) // the last row is for the shadow
	stroke := math.Round(0.19 * float64(h))
	spindles := map[image.Point]bool{}
	var letters []image.Point
	left := 0
	for _, g := range word {
		wide := int(math.Round(g.wide * float64(h)))
		for y := range h {
			for x := range wide {
				on, spindle := g.has(float64(x)+0.5, float64(y)+0.5, float64(wide), float64(h), stroke)
				if on || spindle {
					at := image.Pt(left+x, y)
					letters, spindles[at] = append(letters, at), spindle
				}
			}
		}
		left += wide + gap
	}
	// Light leans, like it does on a polished edge.
	place := func(at image.Point) float64 { return (float64(at.X) + 0.6*float64(h-1-at.Y)) / float64(w) }
	drawn := l.Reveal * 1.2
	for _, at := range letters {
		if place(at) < drawn {
			cv.Set(at.X+1, at.Y+1, p.Record)
		}
	}
	for _, at := range letters {
		x := place(at)
		if x >= drawn {
			continue
		}
		c := p.Metal(float64(at.Y)/float64(h-1), 6)
		if spindles[at] {
			c = p.Copper
		}
		white := RGB{255, 255, 255}
		switch away := math.Abs(x - l.Sweep); {
		case away < 0.025, l.Reveal < 1 && drawn-x < 0.03: // what is being drawn glows
			c = Mix(c, white, 0.85)
		case away < 0.06:
			c = Mix(c, white, 0.45)
		}
		cv.Set(at.X, at.Y, c)
	}
	return cv
}
