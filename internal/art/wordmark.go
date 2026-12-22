package art

import (
	"image"
	"math"
)

// The letters of the name are drawn, not typed. Each one is three lines that
// run side by side like the grooves of a record, and all of their curves are
// circles: the O is a record, the A a rising sun.
//
// Letters are 10 units high.
const tall = 10.0

// pen is what the letters are drawn with.
type pen struct {
	line  float64 // width of a line
	pitch float64 // from one line to the next
	bar   float64 // height of the crossbar of the A
	dot   float64 // radius of the center of the O
}

func (p pen) stroke() float64 { return 2*p.pitch + p.line }

// letter tells how deep a point is in the stroke of a letter: 0 at its outer
// edge and the width of the stroke at the inner one. Points beyond that are
// not part of it.
type letter struct {
	w     float64
	depth func(p pen, x, y float64) float64
	extra func(p pen, x, y float64) (line int, away float64) // a detail in the color of a line
}

var word = []letter{letterA, letterP, letterO, letterL, letterO}

func round(x, y, cx, cy, r float64) float64 { return r - math.Hypot(x-cx, y-cy) }

var letterO = letter{10, func(_ pen, x, y float64) float64 {
	return round(x, y, 5, 5, 5)
}, func(p pen, x, y float64) (int, float64) { // the spindle
	return 1, math.Hypot(x-5, y-5) - p.dot
}}

var letterA = letter{9.4, func(_ pen, x, y float64) float64 {
	const r = 4.7
	if y < r {
		return round(x, y, r, r, r)
	}
	return r - math.Abs(x-r)
}, func(p pen, x, y float64) (int, float64) { // the crossbar
	return 2, math.Max(math.Abs(y-p.bar)-p.line/2, math.Abs(x-4.7)-(4.7-p.stroke()))
}}

var letterP = letter{7.4, func(p pen, x, y float64) float64 {
	const r = 3.7
	space := p.pitch - p.line
	switch {
	case y <= r || x > p.stroke()+space:
		return round(x, y, r, r, r)
	case x <= p.stroke()+space/2:
		return x // the stem, which the bowl passes behind
	}
	return -1
}, nil}

var letterL = letter{6.6, func(_ pen, x, y float64) float64 {
	const r = 3.7
	switch {
	case y < tall-r:
		return x
	case x > r:
		return tall - y
	}
	return round(x, y, r, tall-r, r)
}, nil}

// at colors a point of a letter; unit is the size of a unit in pixels.
func (l letter) at(p pen, x, y, unit float64) (line int, cover float64) {
	if x < 0 || x > l.w {
		return 0, 0
	}
	depth := l.depth(p, x, y)
	for i := range 3 {
		if c := edge((math.Abs(depth-p.line/2-float64(i)*p.pitch) - p.line/2) * unit); c > cover {
			line, cover = i, c
		}
	}
	if l.extra != nil {
		if i, away := l.extra(p, x, y); edge(away*unit) > cover {
			line, cover = i, edge(away*unit)
		}
	}
	return line, cover
}

const letterGap = 1.15

// wordW is the width of the name in units.
var wordW = func() float64 {
	w := -letterGap
	for _, l := range word {
		w += l.w + letterGap
	}
	return w
}()

// Lettering is the name at one moment.
type Lettering struct {
	Reveal float64 // 0..1, how much of it has been drawn, from left to right
	Sweep  float64 // place of a band of light, 0 left and 1 right; hidden elsewhere
}

// light colors a line. The lines are drawn one after the other, and the light
// leans like it does on a polished edge. Places are 0 to 1.
func (l Lettering) light(p Palette, line int, x, y float64) (RGB, float64) {
	glow := math.Exp(-math.Pow((x+(1-y)*0.12-l.Sweep)/0.06, 2))
	return Mix(p.Lines[line], RGB{255, 255, 255}, 0.8*glow), smooth(0, 0.12, l.Reveal*1.4-x-0.14*float64(line))
}

// PictureHeight is the height that goes with a width.
func PictureHeight(w int) int { return int(math.Round(float64(w) * tall / wordW)) }

// Picture draws the name w pixels wide.
func (l Lettering) Picture(w int, p Palette, bg RGB) *image.NRGBA {
	unit := float64(w) / wordW
	fine := pen{line: 0.70, pitch: 1.10, bar: 6.55, dot: 0.62}
	return picture(w, PictureHeight(w), bg, func(px, py float64) (RGB, float64) {
		x, y := px/unit, py/unit
		var it letter
		for _, it = range word {
			if x < it.w+letterGap/2 {
				break
			}
			x -= it.w + letterGap
		}
		line, cover := it.at(fine, x, y, unit)
		c, shown := l.light(p, line, px/float64(w), y/tall)
		return c, cover * shown
	})
}

// The name made of the big pixels a terminal has. There is no room for space
// between the lines, and every letter is fitted to whole pixels.
const (
	WordmarkWidth = 53
	blockH        = 11
)

var blockLetters = []struct{ x, w int }{{0, 10}, {12, 8}, {21, 11}, {34, 7}, {42, 11}}

// Canvas draws the name in blocks.
func (l Lettering) Canvas(p Palette) *Canvas {
	cv := NewCanvas(WordmarkWidth, blockH)
	const ss, unit = 4, blockH / tall
	thick := pen{line: 1 / unit, pitch: 1 / unit, bar: 7.5 / unit, dot: 0.45}
	for i, at := range blockLetters {
		for y := range blockH {
			for x := range at.w {
				var r, g, b, n float64
				for sub := range ss * ss {
					px := (float64(x) + (float64(sub%ss)+0.5)/ss) / float64(at.w) * word[i].w
					py := (float64(y) + (float64(sub/ss)+0.5)/ss) / unit
					if line, cover := word[i].at(thick, px, py, 1000); cover > 0 {
						c := p.Lines[line]
						r, g, b, n = r+float64(c.R), g+float64(c.G), b+float64(c.B), n+1
					}
				}
				if n == 0 {
					continue
				}
				glow, shown := l.light(Palette{Lines: [3]RGB{{uint8(r / n), uint8(g / n), uint8(b / n)}}}, 0, float64(at.x+x)/WordmarkWidth, float64(y)/blockH)
				cv.Over(at.x+x, y, glow, n/(ss*ss)*shown)
			}
		}
	}
	return cv
}
