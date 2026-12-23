package ui

import (
	"image"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/image/draw"

	"github.com/ikerbrandao/Apolo/internal/art"
)

// gallery is what the terminal can show. Modern ones take real pictures, which
// fit twice as many pixels into the same space as the blocks for the others.
type gallery struct {
	asked  bool // the terminal has answered, or it never will
	sharp  bool // it shows pictures
	steady bool // it swaps a picture without a flicker

	cellW, cellH int // in pixels

	// Pictures are kept for as long as they are of use, because drawing one
	// and sending it for the first time is a lot of work.
	size  image.Point
	th    *theme
	reel  [reelLen]image.Image
	name  image.Image
	cover image.Image // the framed one
	of    image.Image // the one without a frame it was made from

	dawn   image.Image // the bar of the first run
	dawnOf dawnKey
}

// scale is the size of the big pixels in real ones: half of a character.
func (g *gallery) scale() int { return max(1, (g.cellW+1)/2) }

const (
	reelLen = 24                      // pictures that make up a turn of the record
	lap     = 4800 * time.Millisecond // how long a turn takes
	sunrise = 1200 * time.Millisecond // how long the logo takes to come up
)

func (m *Model) terminal(msg tea.ImageSupportMsg) {
	g := &m.pics
	if !g.asked {
		m.born, m.now = time.Now(), time.Now()
	}
	*g = gallery{
		asked: true, steady: g.steady,
		sharp: msg.Protocol != tea.ImageProtocolHalfBlocks,
		cellW: msg.CellWidth, cellH: msg.CellHeight,
	}
	// The logo only comes up in the installer. Apolo itself opens complete.
	if m.scr != installing || !m.lively() {
		m.born = m.now.Add(-time.Minute)
	}
}

// mode takes note of terminals that can hold a frame back until it is complete.
// They say so before they answer the question about pictures.
func (m *Model) mode(msg tea.ModeReportMsg) {
	if msg.Mode == ansi.ModeSynchronizedOutput && msg.Value != ansi.ModeNotRecognized {
		m.pics.steady = true
	}
}

// fresh returns the size in pixels of a picture that covers w×h cells, and
// forgets the ones that were made for another size or theme. Sixels come in
// rows of six pixels and what is left over is cut off, so it is not drawn on.
func (g *gallery) fresh(w, h int, th *theme) (size image.Point) {
	size = image.Pt(w*g.cellW, h*g.cellH/6*6)
	if g.size != size || g.th != th {
		g.size, g.th = size, th
		g.reel, g.name, g.cover, g.of = [reelLen]image.Image{}, nil, nil, nil
	}
	return size
}

// rising tells how much of the sunrise has passed, 0..1.
func (m *Model) rising() float64 {
	if m.Still {
		return 1
	}
	return min(1, float64(m.now.Sub(m.born))/float64(sunrise))
}

// lively tells whether the logo moves. It stays still where it would flicker.
func (m *Model) lively() bool {
	return !m.Still && (!m.pics.sharp || m.pics.steady)
}

// sun draws the mark for the current moment, in the middle of w×h cells.
func (m *Model) sun(w, h int) ([]string, []tea.Image) {
	g := &m.pics
	rise := m.rising()
	n := min(w, 2*h)
	if !g.asked {
		return make([]string, h), nil
	}
	if !g.sharp {
		s := art.Turn(m.turned)
		if rise < 1 {
			s = art.Sunrise(rise)
		}
		lines := s.Canvas(n, m.th.mark).Lines()
		for i := range lines {
			lines[i] = strings.Repeat(" ", (w-n)/2) + lines[i]
		}
		return lines, nil
	}
	size := g.fresh(n, h, m.th)
	draw := func(s art.Sun) image.Image {
		n := min(size.X, size.Y) / g.scale()
		at := size.Sub(image.Pt(n, n).Mul(g.scale())).Div(2)
		return s.Canvas(n, m.th.mark).Picture(g.scale(), image.Pt(size.X, h*g.cellH), at)
	}
	box := tea.Image{X: (w - n) / 2, Width: n, Height: h, Fit: tea.FitStretch}
	if rise < 1 {
		box.Image = draw(art.Sunrise(rise))
		return make([]string, h), []tea.Image{box}
	}
	at := int(m.turned*reelLen) % reelLen
	if g.reel[at] == nil {
		g.reel[at] = draw(art.Turn(float64(at) / reelLen))
	}
	// The other pictures come along hidden, which makes the library keep them
	// ready to be shown again.
	var out []tea.Image
	for i, img := range g.reel {
		if img == nil {
			continue
		}
		box.Image, box.Clip = img, nil
		if i != at {
			box.Clip = &image.Rectangle{}
		}
		out = append(out, box)
	}
	return make([]string, h), out
}

// wordmark draws the name in w cells. A band of light crosses it once it is
// complete.
func (m *Model) wordmark(w int) ([]string, []tea.Image) {
	g := &m.pics
	l := art.Lettering{Reveal: 1, Sweep: -1}
	t := m.now.Sub(m.born).Seconds()
	if !m.Still {
		l.Reveal, l.Sweep = (t-0.15)/0.75, (t-0.75)/0.8
	}
	if !g.sharp {
		if !g.asked {
			l.Reveal = 0
		}
		if t > 3 {
			l.Sweep = math.Mod(t-3, 7)/1.1 - 0.15
		}
		return l.Canvas(w, m.th.mark).Lines(), nil
	}
	draw := func(l art.Lettering) image.Image {
		cv := l.Canvas(w*g.cellW/g.scale(), m.th.mark)
		rows := (cv.H*g.scale() + g.cellH - 1) / g.cellH
		return cv.Picture(g.scale(), image.Pt(w*g.cellW, rows*g.cellH), image.Point{})
	}
	img := g.name
	if !m.Still && t <= 2 {
		img = draw(l)
	} else if img == nil || img.Bounds().Dx() != w*g.cellW {
		img = draw(art.Lettering{Reveal: 1, Sweep: -1})
		g.name = img
	}
	rows := img.Bounds().Dy() / g.cellH
	return make([]string, rows), []tea.Image{{Image: img, Width: w, Height: rows, Fit: tea.FitStretch}}
}

// artwork shows the cover in its frame. While there is no cover, the record of
// the logo takes its place.
func (m *Model) artwork(l layout) ([]string, []tea.Image) {
	if l.art == 0 {
		return nil, nil
	}
	g := &m.pics
	w := l.art
	// Videos are 16:9, and a character is about twice as high as it is wide.
	h := (w*9 + 31) / 32
	if g.sharp {
		h = (w*g.cellW*9/16 + g.cellH - 1) / g.cellH
	}
	if m.cover == nil {
		return m.sun(w, h)
	}
	if g.sharp {
		size := g.fresh(w, h, m.th)
		if g.of != m.cover {
			g.of, g.cover = m.cover, framed(m.cover, size, image.Pt(size.X, h*g.cellH), g.scale(), m.th)
		}
		return make([]string, h), []tea.Image{{Image: g.cover, Width: w, Height: h, Fit: tea.FitStretch}}
	}
	// In text, the frame is a line around whole characters.
	fits := within(m.cover, image.Pt(w-2, 2*(h-2)))
	in := image.Pt(fits.X, (fits.Y+1)/2)
	left := (w - in.X - 2) / 2
	line := func(left, mid, right string) string {
		return paint(m.th.gold, left+strings.Repeat(mid, in.X)+right)
	}
	lines := []string{line(m.gl.tl, m.gl.h, m.gl.tr)}
	for range in.Y {
		side := paint(m.th.gold, m.gl.v)
		lines = append(lines, side+strings.Repeat(" ", in.X)+side)
	}
	lines = append(lines, line(m.gl.bl, m.gl.h, m.gl.br))
	for i := range lines {
		lines[i] = strings.Repeat(" ", left) + lines[i]
	}
	return lines, []tea.Image{{Image: m.cover, X: left + 1, Y: 1, Width: in.X, Height: in.Y, Fit: tea.FitStretch}}
}

// within is the size of a picture that was scaled to fit into a box. Nothing of
// it is cut off.
func within(img image.Image, box image.Point) image.Point {
	b := img.Bounds()
	scale := min(float64(box.X)/float64(b.Dx()), float64(box.Y)/float64(b.Dy()))
	return image.Pt(max(1, int(math.Round(float64(b.Dx())*scale))), max(1, int(math.Round(float64(b.Dy())*scale))))
}

// framed puts a cover into a golden frame with a mat, like a record on a wall.
// It is made of the same big pixels as the logo, and has the same shadow.
func framed(cover image.Image, room, size image.Point, scale int, th *theme) *image.NRGBA {
	out := image.NewNRGBA(image.Rectangle{Max: size})
	const line, mat, shadow = 1, 1, 1 // in big pixels
	edge := (line + mat) * scale
	in := within(cover, room.Sub(image.Pt(1, 1).Mul(2*edge+shadow*scale)))
	at := room.Sub(in).Sub(image.Pt(1, 1).Mul(shadow * scale)).Div(2)

	bar := func(x0, y0, x1, y1 int, c art.RGB) { art.Fill(out, image.Rect(x0, y0, x1, y1), 1, image.Point{}, c) }
	x0, y0, x1, y1 := at.X-edge, at.Y-edge, at.X+in.X+edge, at.Y+in.Y+edge
	s := scale
	bar(x1, y0+2*s, x1+s, y1, th.mark.Record)
	bar(x0+2*s, y1, x1, y1+s, th.mark.Record)
	bar(x1-s, y1-s, x1, y1, th.mark.Record) // behind the missing corner
	const bands = 6
	for i := range bands {
		// The corners are left out, which makes them round.
		c := th.mark.Metal(float64(i)/(bands-1), bands-1)
		from, to := y0+s+(y1-y0-2*s)*i/bands, y0+s+(y1-y0-2*s)*(i+1)/bands
		bar(x0, from, x1, to, c)
	}
	bar(x0+s, y0, x1-s, y0+s, th.mark.Light)
	bar(x0+s, y1-s, x1-s, y1, th.mark.Copper)
	bar(x0+s, y0+s, x1-s, y1-s, th.mat)
	draw.CatmullRom.Scale(out, image.Rectangle{Min: at, Max: at.Add(in)}, cover, cover.Bounds(), draw.Over, nil)
	return out
}
