package ui

import (
	"image"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

func TestFirstRun(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.terminal(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
	m.now = m.born.Add(10 * time.Second)
	scenes(m)["setup"]()
	find(t, m, "40%")
	find(t, m, m.tx.PreparingPaste)
	if s := ansi.Strip(m.View().Content); strings.Contains(s, m.tx.Placeholder) || strings.Count(s, "▀") < 200 {
		t.Errorf("the bar should have the stage:\n%s", s)
	}
	// A link makes room for the text box.
	m.Update(tea.PasteMsg{Content: "https://youtu.be/abc"})
	find(t, m, "youtu.be/abc")
	find(t, m, "40%")
	m.eng = nil // the tools are what everyone waits for
	press(m, "enter")
	if m.scr != looking {
		t.Fatalf("screen is %d", m.scr)
	}
	find(t, m, "40%")

	// The sun gets to the end before the bar goes away.
	scenes(m)["setup"]()
	m.input.set("")
	m.Update(setupMsg{eng: &engine.Engine{}})
	find(t, m, m.tx.Prepared)
	for range 20 {
		m.animate(100 * time.Millisecond)
	}
	if m.risen == nil || m.risen.shown != 1 {
		t.Errorf("the bar did not get to the end: %+v", m.risen)
	}
	m.now = m.now.Add(2 * dawnStays)
	m.animate(100 * time.Millisecond)
	find(t, m, m.tx.Placeholder)
}

func TestFirstRunInALowWindow(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {80, 20}, {40, 15}, {30, 12}} {
		m := newModel(t, "pt", size[0], size[1])
		m.terminal(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
		scenes(m)["setup"]()
		find(t, m, "40%")
		scenes(m)["setup with a link"]()
		find(t, m, "40%")
		find(t, m, "youtu.be")
	}
}

// Pictures are only sent again when they change, and rarely where they flicker.
func TestDawnAsPictures(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	bar := func() image.Image {
		t.Helper()
		pics := m.View().Images
		last := pics[len(pics)-1]
		if last.Width != m.layout().w || last.Height != dawnTall {
			t.Fatalf("no bar, but %dx%d", last.Width, last.Height)
		}
		return last.Image
	}
	for _, steady := range []bool{true, false} {
		m.pics.steady = steady
		m.terminal(tea.ImageSupportMsg{Protocol: tea.ImageProtocolSixel, CellWidth: 12, CellHeight: 23})
		m.now = m.born.Add(10 * time.Second)
		scenes(m)["setup"]()
		first := bar()
		if bar() != first {
			t.Error("the same moment was drawn twice")
		}
		m.now = m.now.Add(time.Second)
		if moved := bar() != first; moved != steady {
			t.Errorf("moved is %v where steady is %v", moved, steady)
		}
		m.setup.shown = 0.42
		if changed := bar() != first; changed != steady {
			t.Errorf("a small step was shown: %v, steady is %v", changed, steady)
		}
		m.setup.shown = 0.6
		if bar() == first {
			t.Error("a big step was not shown")
		}
	}
}
