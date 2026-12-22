package art

import (
	"image"
	"strconv"
	"strings"
)

// Canvas is a grid of big square pixels. Each one is a single color or empty:
// blending them at the edges of a shape would only make it look blurred.
type Canvas struct {
	W, H int
	px   []pixel
}

type pixel struct {
	c  RGB
	on bool
}

// NewCanvas returns an empty canvas.
func NewCanvas(w, h int) *Canvas { return &Canvas{W: w, H: h, px: make([]pixel, w*h)} }

// Set colors a pixel. Places outside of the canvas are ignored.
func (cv *Canvas) Set(x, y int, c RGB) {
	if image.Pt(x, y).In(image.Rect(0, 0, cv.W, cv.H)) {
		cv.px[y*cv.W+x] = pixel{c, true}
	}
}

// At returns the color of a pixel and whether it has one.
func (cv *Canvas) At(x, y int) (RGB, bool) {
	if !image.Pt(x, y).In(image.Rect(0, 0, cv.W, cv.H)) {
		return RGB{}, false
	}
	p := cv.px[y*cv.W+x]
	return p.c, p.on
}

// Lines renders the canvas as text. A character shows two pixels, one above the
// other.
func (cv *Canvas) Lines() []string {
	lines := make([]string, 0, (cv.H+1)/2)
	var b strings.Builder
	for y := 0; y < cv.H; y += 2 {
		b.Reset()
		last := ""
		for x := range cv.W {
			top, t := cv.At(x, y)
			bot, u := cv.At(x, y+1)
			sgr, glyph := "", " "
			switch {
			case t && u && top == bot:
				sgr, glyph = fg(top), "█"
			case t && u:
				sgr, glyph = fg(top)+back(bot), "▀"
			case t:
				sgr, glyph = fg(top), "▀"
			case u:
				sgr, glyph = fg(bot), "▄"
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

// Picture renders the canvas as an image of the given size, for terminals that
// can show one. Its pixels become squares of scale real ones.
func (cv *Canvas) Picture(scale int, size, at image.Point) *image.NRGBA {
	img := image.NewNRGBA(image.Rectangle{Max: size})
	for y := range cv.H {
		for x := range cv.W {
			if c, on := cv.At(x, y); on {
				Fill(img, image.Rect(x, y, x+1, y+1), scale, at, c)
			}
		}
	}
	return img
}

// Fill paints a rectangle of big pixels.
func Fill(img *image.NRGBA, r image.Rectangle, scale int, at image.Point, c RGB) {
	r = image.Rectangle{Min: r.Min.Mul(scale).Add(at), Max: r.Max.Mul(scale).Add(at)}.Intersect(img.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		line := img.Pix[y*img.Stride:]
		for x := r.Min.X * 4; x < r.Max.X*4; x += 4 {
			line[x], line[x+1], line[x+2], line[x+3] = c.R, c.G, c.B, 255
		}
	}
}

const reset = "\x1b[0m"

func fg(c RGB) string   { return "\x1b[38;2;" + triple(c) + "m" }
func back(c RGB) string { return "\x1b[48;2;" + triple(c) + "m" }

func triple(c RGB) string {
	return strconv.Itoa(int(c.R)) + ";" + strconv.Itoa(int(c.G)) + ";" + strconv.Itoa(int(c.B))
}
