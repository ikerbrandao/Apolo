package art

import (
	"strconv"
	"strings"
)

// Canvas is a grid of square pixels. Every terminal cell shows two of them,
// one above the other.
type Canvas struct {
	W, H int
	px   []pixel
}

type pixel struct {
	c RGB
	a float64
}

// NewCanvas returns a transparent canvas. Odd heights are rounded up so that
// the canvas always fills whole rows.
func NewCanvas(w, h int) *Canvas {
	h += h % 2
	return &Canvas{W: w, H: h, px: make([]pixel, w*h)}
}

// Over paints a color with the given coverage on top of a pixel.
func (cv *Canvas) Over(x, y int, c RGB, a float64) {
	if x < 0 || y < 0 || x >= cv.W || y >= cv.H || a <= 0 {
		return
	}
	a = clamp01(a)
	p := &cv.px[y*cv.W+x]
	out := a + p.a*(1-a)
	p.c = Mix(p.c, c, a/out)
	p.a = out
}

// At returns the color and coverage of a pixel.
func (cv *Canvas) At(x, y int) (RGB, float64) {
	p := cv.px[y*cv.W+x]
	return p.c, p.a
}

// visible is the coverage below which a pixel is left to the terminal.
const visible = 0.045

// Lines renders the canvas over the terminal background, one string per row.
func (cv *Canvas) Lines(bg RGB) []string {
	lines := make([]string, 0, cv.H/2)
	var b strings.Builder
	for y := 0; y < cv.H; y += 2 {
		b.Reset()
		last := ""
		for x := range cv.W {
			top, bot := cv.px[y*cv.W+x], cv.px[(y+1)*cv.W+x]
			sgr, glyph := "", " "
			switch t, u := top.a > visible, bot.a > visible; {
			case t && u:
				ct, cb := Mix(bg, top.c, top.a), Mix(bg, bot.c, bot.a)
				if ct == cb {
					sgr, glyph = fg(ct), "█"
				} else {
					sgr, glyph = fg(ct)+back(cb), "▀"
				}
			case t:
				sgr, glyph = fg(Mix(bg, top.c, top.a)), "▀"
			case u:
				sgr, glyph = fg(Mix(bg, bot.c, bot.a)), "▄"
			}
			if sgr != last {
				if last != "" {
					b.WriteString(reset)
				}
				b.WriteString(sgr)
				last = sgr
			}
			b.WriteString(glyph)
		}
		if last != "" {
			b.WriteString(reset)
		}
		lines = append(lines, b.String())
	}
	return lines
}

const reset = "\x1b[0m"

func fg(c RGB) string   { return "\x1b[38;2;" + triple(c) + "m" }
func back(c RGB) string { return "\x1b[48;2;" + triple(c) + "m" }

func triple(c RGB) string {
	return strconv.Itoa(int(c.R)) + ";" + strconv.Itoa(int(c.G)) + ";" + strconv.Itoa(int(c.B))
}
