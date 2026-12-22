package art

import "math"

// The wordmark is drawn, not typed: round letters are true circles, echoing
// the record, and every stroke is two pixels wide.
const (
	wordH  = 10.0
	stroke = 2.0
)

type glyph struct {
	w      float64
	inside func(x, y float64) bool
}

var word = []glyph{letterA, letterP, letterO, letterL, letterO}

var letterO = glyph{10, func(x, y float64) bool {
	d := math.Hypot(x-5, y-5)
	return d <= 5 && d >= 5-stroke-0.1
}}

var letterL = glyph{6.5, func(x, y float64) bool {
	return x <= stroke || y >= wordH-stroke
}}

var letterP = glyph{8, func(x, y float64) bool {
	if x <= stroke {
		return true
	}
	const r = 3.25
	if x <= 8-r {
		return y <= stroke || (y >= 2*r-stroke && y <= 2*r)
	}
	d := math.Hypot(x-(8-r), y-r)
	return d <= r && d >= r-stroke
}}

var letterA = glyph{10, func(x, y float64) bool {
	// Two legs that meet in a flat, two pixel wide apex.
	left := 4 * (1 - y/wordH)
	right := wordH - left
	if x < left || x > right {
		return false
	}
	if x <= left+2.15 || x >= right-2.15 {
		return true
	}
	return y >= 6 && y <= 7.7
}}

const letterGap = 2.0

// WordmarkWidth is the width of the wordmark in cells.
var WordmarkWidth = func() int {
	w := 0.0
	for _, g := range word {
		w += math.Ceil(g.w) + letterGap
	}
	return int(w - letterGap)
}()

// Wordmark draws "APOLO". Reveal goes from 0 to 1 and uncovers it from left to
// right; sweep is the position of a band of light, where 0 is the left edge
// and 1 the right edge. Values outside that range hide the band.
func Wordmark(p Palette, reveal, sweep float64) *Canvas {
	cv := NewCanvas(WordmarkWidth, int(wordH))
	const ss = 4
	metal := Ramp{p.Light, p.Gold, p.Gold, p.Copper}
	x0 := 0.0
	total := float64(WordmarkWidth)
	for _, g := range word {
		cells := int(math.Ceil(g.w))
		for y := range int(wordH) {
			for x := range cells {
				n := 0
				for sy := range ss {
					for sx := range ss {
						if g.inside(float64(x)+(float64(sx)+0.5)/ss, float64(y)+(float64(sy)+0.5)/ss) {
							n++
						}
					}
				}
				if n == 0 {
					continue
				}
				gx := x0 + float64(x)
				// The band leans like light does on a polished edge.
				pos := (gx + (wordH-float64(y))*0.6) / total
				c := metal.At(float64(y) / (wordH - 1))
				glow := math.Exp(-math.Pow((pos-sweep)/0.07, 2))
				c = Mix(c, RGB{255, 255, 255}, glow*0.85)
				shown := smooth(0, 0.12, reveal*1.25-gx/total)
				cv.Over(int(gx), y, c, float64(n)/(ss*ss)*shown)
			}
		}
		x0 += float64(cells) + letterGap
	}
	return cv
}
