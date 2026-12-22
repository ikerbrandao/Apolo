package ui

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func sixel(m *Model) {
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolSixel, CellWidth: 9, CellHeight: 19})
}

// after moves the clock of the animations.
func after(m *Model, d time.Duration) {
	m.Still = false
	m.now = m.born.Add(d)
}

func shown(pics []tea.Image) (out []tea.Image) {
	for _, p := range pics {
		if p.Clip == nil {
			out = append(out, p)
		}
	}
	return out
}

func TestLogoAsPictures(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	sixel(m)
	after(m, 10*time.Second)
	v := m.View()
	if len(v.Images) != 2 {
		t.Fatalf("%d pictures, not the sun and the name", len(v.Images))
	}
	for _, p := range v.Images {
		// Pictures have the exact size of their cells, or they would be scaled.
		if b := p.Image.Bounds(); b.Dx() != p.Width*9 || b.Dy() != p.Height*19 {
			t.Errorf("%v does not fill %d×%d cells", b, p.Width, p.Height)
		}
	}
	sun := v.Images[0].Image
	if m.View().Images[0].Image != sun {
		t.Error("a frame that is on screen was drawn again")
	}

	// A record that turned once shows the same pictures, and keeps the ones
	// that are waiting out of sight.
	for i := range reelLen {
		m.turned = (float64(i) + 0.5) / reelLen
		if n := len(shown(m.View().Images)); n != 2 {
			t.Fatalf("%d pictures on screen", n)
		}
	}
	m.turned = 1.01
	if p := shown(m.View().Images); p[0].Image != sun {
		t.Error("the second turn draws everything again")
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if n := len(m.View().Images); n != 2 {
		t.Errorf("%d pictures are kept from the old size", n-2)
	}
}

func TestLogoWaitsForTheTerminal(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Still = false
	if len(m.View().Images) != 0 {
		t.Error("a picture before the terminal said it can show them")
	}
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks, CellWidth: 9, CellHeight: 19})
	after(m, 10*time.Second)
	if len(m.View().Images) != 0 {
		t.Error("a picture in a terminal without them")
	}
	find(t, m, "▀")
}

func TestSunriseOnlyWithoutFlicker(t *testing.T) {
	for _, steady := range []bool{true, false} {
		m := newModel(t, "en", 120, 30)
		m.Still = false
		if steady {
			m.Update(tea.ModeReportMsg{Mode: ansi.ModeSynchronizedOutput, Value: ansi.ModeReset})
		}
		sixel(m)
		first := m.View().Images
		m.scr = looking
		m.Update(frameMsg(m.now.Add(400 * time.Millisecond)))
		if moved := first[0].Image != m.View().Images[0].Image; moved != steady {
			t.Errorf("steady is %v, but the logo moved: %v", steady, moved)
		}
	}
}

func TestRecordTurnsOnlyWithoutFlicker(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	sixel(m)
	after(m, 10*time.Second)
	m.ticking = false
	if m.tick() != nil {
		t.Error("the logo moves in a terminal where it would flicker")
	}
	m.Update(tea.ModeReportMsg{Mode: ansi.ModeSynchronizedOutput, Value: ansi.ModeReset})
	m.ticking = false
	if m.tick() == nil {
		t.Error("the logo does not move")
	}
	m.ticking = false
	m.Update(tea.BlurMsg{})
	if m.tick() != nil {
		t.Error("the logo moves behind another window")
	}
}

func TestFramedCover(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.media = playlist(1)
	m.openOptions()
	cover := image.NewRGBA(image.Rect(0, 0, 480, 480))
	draw.Draw(cover, cover.Rect, image.NewUniform(color.RGBA{G: 200, A: 255}), image.Point{}, draw.Src)
	m.cover = cover

	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks, CellWidth: 9, CellHeight: 19})
	p := m.View().Images
	if len(p) != 1 || p[0].Width != 26 || p[0].Height != 12 {
		t.Fatalf("the cover does not fit in a frame of 28×14: %+v", p)
	}
	if x, y := find(t, m, m.gl.tl); x != p[0].X-1 || y != p[0].Y-1 {
		t.Errorf("the frame is at %d,%d and the cover at %d,%d", x, y, p[0].X, p[0].Y)
	}

	sixel(m)
	p = m.View().Images
	if len(p) != 1 || p[0].Width != 28 || p[0].Height != 14 {
		t.Fatalf("the framed cover should use all of the space: %+v", p)
	}
	at := func(x, y int) color.RGBA { return color.RGBAModel.Convert(p[0].Image.At(x, y)).(color.RGBA) }
	if c := at(126, 130); c.G < 190 || c.R > 10 {
		t.Errorf("the middle of the cover is %v", c)
	}
	if c := at(126, 1); c.R < 200 {
		t.Errorf("the frame is %v", c)
	}
	// Sixels cut 266 rows to 264: the lower edge has to be above that.
	if c := at(126, 262); c.R < 200 {
		t.Errorf("the lower edge of the frame is %v", c)
	}
	if m.View().Images[0].Image != p[0].Image {
		t.Error("the cover is framed again for every frame")
	}
}
