package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/i18n"
)

// find returns the cell where a text begins on screen.
func find(t *testing.T, m *Model, text string) (x, y int) {
	t.Helper()
	for y, line := range strings.Split(ansi.Strip(m.View().Content), "\n") {
		if i := strings.Index(line, text); i >= 0 {
			return width(line[:i]), y
		}
	}
	t.Fatalf("%q is not on screen", text)
	return 0, 0
}

func clickOn(t *testing.T, m *Model, text string) {
	t.Helper()
	x, y := find(t, m, text)
	m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
}

func TestSelectingInTheTextBox(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	if m.View().MouseMode == tea.MouseModeNone {
		t.Fatal("the terminal still selects by itself")
	}
	m.input.set("https://example.com/song")
	x, y := find(t, m, "https://")
	drag := func(from, to int) {
		m.Update(tea.MouseClickMsg{X: x + from, Y: y, Button: tea.MouseLeft})
		m.Update(tea.MouseMotionMsg{X: x + to, Y: y + 5, Button: tea.MouseLeft})
		m.Update(tea.MouseReleaseMsg{X: x + to, Y: y + 5, Button: tea.MouseLeft})
		m.Update(tea.MouseMotionMsg{X: x, Y: y}) // the button is up: nothing happens
		m.View()
	}
	drag(8, 15)
	if got := m.input.selected(); got != "example" {
		t.Errorf("selected %q", got)
	}
	drag(8, -30)
	if got := m.input.selected(); got != "https://" {
		t.Errorf("dragging out of the box selected %q", got)
	}
	drag(19, 90)
	press(m, "x")
	if got := m.input.value(); got != "https://example.comx" {
		t.Errorf("typing over the selection left %q", got)
	}
	// A click next to the box selects nothing, two inside select it all.
	m.Update(tea.MouseClickMsg{X: 2, Y: 2, Button: tea.MouseLeft})
	if m.input.selected() != "" {
		t.Error("a click outside should drop the selection")
	}
	m.Update(tea.MouseClickMsg{X: x + 3, Y: y, Button: tea.MouseLeft})
	m.Update(tea.MouseClickMsg{X: x + 3, Y: y, Button: tea.MouseLeft})
	if m.input.selected() != m.input.value() {
		t.Errorf("a double click selected %q", m.input.selected())
	}
	if _, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}); cmd == nil || m.scr != home {
		t.Error("ctrl+c should copy the selection")
	}
}

func TestSelectingInLongText(t *testing.T) {
	m := newModel(t, "en", 80, 24)
	long := "https://example.com/" + strings.Repeat("0123456789", 20) + "/end"
	m.input.set(long)
	x, y := find(t, m, "/end")
	m.Update(tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	m.Update(tea.MouseMotionMsg{X: x + 4, Y: y, Button: tea.MouseLeft})
	if got := m.input.selected(); got != "end" {
		t.Errorf("selected %q", got)
	}
}

func TestSelectingWithTheKeyboard(t *testing.T) {
	f := field{}
	f.set("abcdef")
	shift := func(c rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: c, Mod: tea.ModShift} }
	f.key(shift(tea.KeyLeft))
	f.key(shift(tea.KeyLeft))
	if f.selected() != "ef" {
		t.Errorf("selected %q", f.selected())
	}
	f.key(tea.KeyPressMsg{Code: tea.KeyLeft})
	f.key(tea.KeyPressMsg{Code: 'X', Text: "X"})
	if f.value() != "abcdXef" {
		t.Errorf("got %q", f.value())
	}
	f.key(shift(tea.KeyHome))
	f.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if f.value() != "ef" {
		t.Errorf("got %q", f.value())
	}
	f.key(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	f.key(tea.KeyPressMsg{Code: tea.KeyDelete})
	if !f.empty() {
		t.Errorf("got %q", f.value())
	}
}

func TestClicking(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Settings.VideoDir = filepath.FromSlash("/films") // short enough for any system
	m.media = playlist(5)
	m.openOptions()
	clickOn(t, m, "FLAC")
	if m.Settings.Audio != engine.FLAC || m.row != rowFormat {
		t.Errorf("format is %s, row %d", m.Settings.Audio, m.row)
	}
	clickOn(t, m, "Video")
	clickOn(t, m, "720p")
	if !m.Settings.Video || m.Settings.Height != 720 {
		t.Errorf("video is %v, height %d", m.Settings.Video, m.Settings.Height)
	}
	clickOn(t, m, "5 of 5")
	clickOn(t, m, "Música número 2")
	clickOn(t, m, "confirm")
	if m.scr != options || len(m.picked()) != 4 {
		t.Errorf("screen %d with %d tracks", m.scr, len(m.picked()))
	}
	clickOn(t, m, "Folder")
	if m.scr != options {
		t.Error("only what looks like a button should react")
	}
	clickOn(t, m, filepath.FromSlash("/films"))
	if m.scr != folders {
		t.Fatalf("screen is %d, not the folders", m.scr)
	}
	clickOn(t, m, "back")
	clickOn(t, m, "back")
	if m.scr != home {
		t.Errorf("screen is %d, not the first one", m.scr)
	}
}

// What can be changed is in a frame, and what explains it is not.
func TestChoicesAreFramed(t *testing.T) {
	for lang, tx := range i18n.Languages {
		for _, size := range [][2]int{{120, 30}, {80, 24}} {
			m := newModel(t, lang, size[0], size[1])
			scenes(m)["song"]()
			lines := strings.Split(ansi.Strip(m.View().Content), "\n")
			for _, want := range []string{"│ " + tx.Music + " │ " + tx.Video + " │", "│ MP3 │ M4A │ Opus │ FLAC │", "│ " + tx.No + " │ " + tx.Yes + " │"} {
				x, y := find(t, m, want)
				for _, at := range []struct {
					y           int
					left, right string
				}{{y - 1, m.gl.tl, m.gl.tr}, {y + 1, m.gl.bl, m.gl.br}} {
					if edge := ansi.Cut(lines[at.y], x, x+width(want)); !strings.HasPrefix(edge, at.left) || !strings.HasSuffix(edge, at.right) {
						t.Errorf("%s at %v: %q has the edge %q", lang, size, want, edge)
					}
				}
			}
			before, _ := find(t, m, "│ "+tx.Music)
			clickOn(t, m, tx.Video)
			if after, _ := find(t, m, "│ "+tx.Music); after != before || !m.Settings.Video {
				t.Errorf("%s: the frame went from %d to %d", lang, before, after)
			}
			m.Settings.Video = false
		}
	}
	// Every setting can be reached in a window that is too small for frames.
	m := newModel(t, "pt", 40, 15)
	scenes(m)["song"]()
	clickOn(t, m, "Opus")
	clickOn(t, m, "Sim")
	if m.Settings.Audio != engine.Opus || !m.Settings.Lyrics {
		t.Errorf("chose %s, lyrics %v", m.Settings.Audio, m.Settings.Lyrics)
	}
}

func TestWheel(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.media = playlist(50)
	m.openOptions()
	m.scr = tracks
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if m.cur != 3 {
		t.Errorf("cursor is on %d", m.cur)
	}
}

func TestMarksNeverReachTheScreen(t *testing.T) {
	for lang := range i18n.Languages {
		for _, w := range []int{120, 60, 24} {
			m := newModel(t, lang, w, 30)
			for name, enter := range scenes(m) {
				enter()
				if reMark.MatchString(m.View().Content) {
					t.Errorf("%s at %d", name, w)
				}
				for _, z := range m.mouse.zones {
					if z.x+z.w > w {
						t.Errorf("%s at %d: a zone leaves the window", name, w)
					}
				}
			}
		}
	}
}
