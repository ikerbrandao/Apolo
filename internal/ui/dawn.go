package ui

import (
	"image"
	"math"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/art"
)

// The installation and updates are the only times Apolo makes anyone wait before
// there is a song. They get an illustrated bar, in which the night turns to day.
// It never shows up when Apolo opens: that has to be instant.

const (
	dawnTall  = 7 // rows of the bar in the installer
	dawnSmall = 4 // and next to other things, which is also the least
	dawnStays = 1600 * time.Millisecond
)

// dawnKey is everything a picture of the bar depends on.
type dawnKey struct {
	size        image.Point
	th          *theme
	done, phase int
}

// dawn draws the bar in w×h cells.
func (m *Model) dawn(w, h int, done float64) ([]string, []tea.Image) {
	g := &m.pics
	if !g.asked {
		return make([]string, h), nil
	}
	if !g.sharp {
		return art.Dawn{Done: done, Time: m.seconds()}.Canvas(w, 2*h, m.th.mark).Lines(), nil
	}
	size, scale := image.Pt(w*g.cellW, h*g.cellH/6*6), g.scale()
	frame := lap / reelLen
	key := dawnKey{size: size, th: m.th, done: int(done * float64(size.X/scale))}
	if m.lively() {
		key.phase = int(m.seconds() / frame.Seconds())
	} else {
		key.done = int(math.Floor(done*20)) * size.X / scale / 20 // every new picture flickers
	}
	if g.dawn == nil || g.dawnOf != key {
		cv := art.Dawn{Done: float64(key.done) / float64(size.X/scale), Time: float64(key.phase) * frame.Seconds()}.
			Canvas(size.X/scale, size.Y/scale, m.th.mark)
		g.dawn, g.dawnOf = cv.Picture(scale, image.Pt(size.X, h*g.cellH), image.Point{}), key
	}
	return make([]string, h), []tea.Image{{Image: g.dawn, Width: w, Height: h, Fit: tea.FitStretch}}
}

// waiting shows how far s is, in at most rows lines: the bar with a line of
// text below, or a line with a thin bar when there is no room for more.
func (m *Model) waiting(s *setup, label, about string, w, tall, rows int) ([]string, []tea.Image) {
	th := m.th
	size := ""
	if s.total.Load() > 0 {
		size = strong(th.text, percent(s.portion()))
	}
	tall = min(tall, rows-1)
	if tall < dawnSmall || w < 40 {
		text := m.shimmer(label) + "  "
		if n := w - width(text) - width(size) - 2; n >= 4 {
			text += art.Line(n, s.shown, th.lit, th.night, m.gl.line) + "  "
		}
		return []string{text + size}, nil
	}
	lines, pics := m.dawn(w, tall, s.shown)
	text := m.shimmer(label) + "  " + size
	if room := w - width(text) - 3; width(about) <= room {
		text = spread(text, paint(th.muted, about), w)
	}
	return append(lines, text), pics
}

// viewInstall is all there is to see of "apolo --setup", which the installer
// runs.
func (m *Model) viewInstall(l layout) (body, foot []string, pics []tea.Image) {
	body, pics = m.header(l)
	s, label, about := m.setup, m.tx.Installing, m.tx.InstallingWhy
	foot = m.hints(l, "ctrl+c", m.tx.Keys.Cancel)
	if s == nil {
		s, label, about, foot = m.risen, m.tx.Installed, "", nil
	}
	if s != nil {
		lines, more := m.waiting(s, label, about, l.w, dawnTall, m.h-len(body)-3)
		below(&body, &pics, lines, more)
	}
	return body, foot, pics
}

// below adds lines and their pictures at the end of a screen.
func below(body *[]string, pics *[]tea.Image, lines []string, more []tea.Image) {
	for _, p := range more {
		p.Y += len(*body)
		*pics = append(*pics, p)
	}
	*body = append(*body, lines...)
}
