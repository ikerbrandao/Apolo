package ui

import (
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/image/draw"

	"github.com/ikerbrandao/Apolo/internal/art"
)

// gallery is what the terminal can show. Modern ones take real pictures, and
// for the others everything is made of colored blocks.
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
}

const (
	reelLen = 24                      // pictures that make up a turn of the record
	lap     = 4800 * time.Millisecond // how long a turn takes
	sunrise = 1200 * time.Millisecond // how long the logo takes to come up
)

func (m *Model) terminal(msg tea.ImageSupportMsg) {
	g := &m.pics
	if !g.asked {
		m.born, m.now = time.Now(), time.Now() // the sunrise waits for this
	}
	*g = gallery{
		asked: true, steady: g.steady,
		sharp: msg.Protocol != tea.ImageProtocolHalfBlocks,
		cellW: msg.CellWidth, cellH: msg.CellHeight,
	}
	if !m.lively() {
		m.born = m.now.Add(-time.Minute) // the sun is up already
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

// sun draws the mark for the current moment, n cells wide.
func (m *Model) sun(n int) ([]string, []tea.Image) {
	g := &m.pics
	rise := m.rising()
	if !g.asked {
		return make([]string, n/2), nil
	}
	if !g.sharp {
		s := art.Turn(m.turned)
		if rise < 1 {
			s = art.Sunrise(rise)
		}
		return s.Canvas(n, m.th.mark).Lines(m.th.bg), nil
	}
	size := g.fresh(n, n/2, m.th)
	box := tea.Image{Width: n, Height: n / 2, Fit: tea.FitStretch}
	if rise < 1 {
		box.Image = whole(art.Sunrise(rise).Picture(size.X, size.Y, m.th.mark, m.th.bg), n/2*g.cellH)
		return make([]string, n/2), []tea.Image{box}
	}
	at := int(m.turned*reelLen) % reelLen
	if g.reel[at] == nil {
		g.reel[at] = whole(art.Turn(float64(at)/reelLen).Picture(size.X, size.Y, m.th.mark, m.th.bg), n/2*g.cellH)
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
	return make([]string, n/2), out
}

// wordmark draws the name in n cells. A band of light crosses it once it is
// complete.
func (m *Model) wordmark(n int) ([]string, []tea.Image) {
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
		return l.Canvas(m.th.mark).Lines(m.th.bg), nil
	}
	w := n * g.cellW
	rows := (art.PictureHeight(w) + g.cellH - 1) / g.cellH
	box := tea.Image{Width: n, Height: rows, Fit: tea.FitStretch}
	if m.Still || t > 2 {
		if g.name == nil || g.name.Bounds().Dx() != w {
			g.name = whole(art.Lettering{Reveal: 1, Sweep: -1}.Picture(w, m.th.mark, m.th.bg), rows*g.cellH)
		}
		box.Image = g.name
	} else {
		box.Image = whole(l.Picture(w, m.th.mark, m.th.bg), rows*g.cellH)
	}
	return make([]string, rows), []tea.Image{box}
}

// whole adds empty rows to a picture so that it fills its cells.
func whole(img *image.NRGBA, h int) *image.NRGBA {
	img.Pix = append(img.Pix, make([]uint8, img.Stride*(h-img.Rect.Dy()))...)
	img.Rect.Max.Y = h
	return img
}

// artwork shows the cover in its frame. While there is no cover, the record of
// the logo takes its place.
func (m *Model) artwork(l layout) ([]string, []tea.Image) {
	if l.art == 0 {
		return nil, nil
	}
	if m.cover == nil {
		return m.sun(l.art)
	}
	g := &m.pics
	w, h := l.art, l.art/2
	if g.sharp {
		size := g.fresh(w, h, m.th)
		if g.of != m.cover {
			g.of, g.cover = m.cover, whole(framed(m.cover, size, m.th), h*g.cellH)
		}
		return make([]string, h), []tea.Image{{Image: g.cover, Width: w, Height: h, Fit: tea.FitStretch}}
	}
	line := func(left, mid, right string) string {
		return paint(m.th.gold, left+strings.Repeat(mid, w-2)+right)
	}
	lines := []string{line(m.gl.tl, m.gl.h, m.gl.tr)}
	for range h - 2 {
		side := paint(m.th.gold, m.gl.v)
		lines = append(lines, side+strings.Repeat(" ", w-2)+side)
	}
	lines = append(lines, line(m.gl.bl, m.gl.h, m.gl.br))
	return lines, []tea.Image{{Image: m.cover, X: 1, Y: 1, Width: w - 2, Height: h - 2, Fit: tea.FitCover}}
}

// framed puts a cover into a thin golden frame with a mat, like a record
// on a wall.
func framed(cover image.Image, size image.Point, th *theme) *image.NRGBA {
	unit := float64(size.X) / 336 // the frame is designed for this width
	line, mat := max(1.5, 3*unit), max(3, 9*unit)
	inset := int(math.Round(line + mat))
	inner := image.Rect(inset, inset, size.X-inset, size.Y-inset)

	picture := image.NewRGBA(inner)
	b := cover.Bounds()
	side := min(b.Dx(), b.Dy())
	crop := image.Rect(0, 0, side, side*inner.Dy()/inner.Dx())
	if inner.Dy() > inner.Dx() {
		crop = image.Rect(0, 0, side*inner.Dx()/inner.Dy(), side)
	}
	crop = crop.Add(b.Min).Add(image.Pt((b.Dx()-crop.Dx())/2, (b.Dy()-crop.Dy())/2))
	draw.CatmullRom.Scale(picture, inner, cover, crop, draw.Src, nil)

	return art.Frame{Mat: th.mat, Line: line, Radius: 13 * unit, Inner: inner, InnerRadius: 5 * unit}.
		Picture(size.X, size.Y, th.mark, th.bg, func(x, y int) color.Color { return picture.RGBAAt(x, y) })
}
