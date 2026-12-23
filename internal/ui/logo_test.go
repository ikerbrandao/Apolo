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
		m.scr = installing
		sixel(m)
		first := m.View().Images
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
	// The edges have colors of their own, to see if something is cut off.
	paint := func(w, h int) *image.RGBA {
		cover := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(cover, cover.Rect, image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
		draw.Draw(cover, cover.Rect.Inset(h/12), image.NewUniform(color.RGBA{G: 200, A: 255}), image.Point{}, draw.Src)
		return cover
	}
	m.cover = paint(960, 540)

	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks, CellWidth: 9, CellHeight: 19})
	p := m.View().Images
	if len(p) != 1 || p[0].Width != 32 || p[0].Height != 9 {
		t.Fatalf("the cover should be 16:9: %+v", p)
	}
	if x, y := find(t, m, m.gl.tl); x != p[0].X-1 || y != p[0].Y-1 {
		t.Errorf("the frame is at %d,%d and the cover at %d,%d", x, y, p[0].X, p[0].Y)
	}

	sixel(m)
	for _, size := range []image.Point{{960, 540}, {480, 480}, {300, 500}} {
		m.cover = paint(size.X, size.Y)
		p = m.View().Images
		if len(p) != 1 || p[0].Width != 38 {
			t.Fatalf("the framed cover should have a place of its own: %+v", p)
		}
		// Sixels cut off what is left over from rows of six pixels.
		img, seen := p[0].Image.(*image.NRGBA), image.Rectangle{}
		for y := range img.Rect.Dy() / 6 * 6 {
			for x := range img.Rect.Dx() {
				if c := img.NRGBAAt(x, y); c.R > 250 && c.G < 5 && c.B < 5 {
					seen = seen.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		got, want := float64(seen.Dx())/float64(seen.Dy()), float64(size.X)/float64(size.Y)
		if got < want*0.97 || got > want*1.03 {
			t.Errorf("a cover of %v is shown as %v", size, seen)
		}
		middle := (seen.Min.X + seen.Max.X) / 2
		for _, y := range []int{seen.Min.Y - 2*m.pics.scale(), seen.Max.Y + 2*m.pics.scale() - 1} {
			if c := img.NRGBAAt(middle, y); c.R < 200 || c.B > 200 {
				t.Errorf("no frame around %v: %v", size, c)
			}
		}
	}
	if m.View().Images[0].Image != p[0].Image {
		t.Error("the cover is framed again for every frame")
	}
}

func TestBlackBars(t *testing.T) {
	bright := image.NewUniform(color.RGBA{R: 200, G: 180, A: 255})
	img := image.NewRGBA(image.Rect(0, 0, 480, 360))
	draw.Draw(img, img.Rect, image.Black, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(0, 45, 480, 315), bright, image.Point{}, draw.Src)
	if got := tidy(img).Bounds().Size(); got != image.Pt(480, 270) {
		t.Errorf("with bars: %v", got)
	}
	draw.Draw(img, img.Rect, bright, image.Point{}, draw.Src)
	if got := tidy(img).Bounds().Size(); got != image.Pt(480, 360) {
		t.Errorf("without bars: %v", got)
	}
}
