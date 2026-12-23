package ui

import (
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

func TestInstalling(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Setup = true
	m.Init()
	m.eng = nil
	m.terminal(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
	if m.rising() == 1 {
		t.Error("the logo should come up")
	}
	m.now = m.born.Add(10 * time.Second)
	m.setup.done.Store(40)
	m.setup.total.Store(100)
	find(t, m, "40%")
	find(t, m, m.tx.InstallingWhy)
	if s := ansi.Strip(m.View().Content); strings.Contains(s, m.tx.Placeholder) || strings.Count(s, "▀") < 200 {
		t.Errorf("there should be the bar and no text box:\n%s", s)
	}
	press(m, "esc", "a", "enter")
	if m.scr != installing || m.leaving {
		t.Errorf("a key did something, screen is %d", m.scr)
	}

	// The sun gets to the end before Apolo leaves.
	if _, cmd := m.Update(setupMsg{eng: &engine.Engine{}}); quits(cmd) {
		t.Error("the end of the picture was cut off")
	}
	find(t, m, m.tx.Installed)
	for range 20 {
		m.animate(100 * time.Millisecond)
	}
	if m.risen == nil || m.risen.shown != 1 {
		t.Errorf("the bar did not get to the end: %+v", m.risen)
	}
	if _, cmd := m.Update(frameMsg(m.now.Add(2 * dawnStays))); !quits(cmd) {
		t.Error("Apolo should leave by itself")
	}
	if why := m.Trouble(); why != "" {
		t.Errorf("there was no trouble: %s", why)
	}
}

func TestInstallingWithTrouble(t *testing.T) {
	for name, msg := range map[string]tea.Msg{
		"a failure": setupMsg{err: errors.New("no internet")},
		"ctrl+c":    tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl},
	} {
		m := newModel(t, "en", 120, 30)
		m.Setup = true
		m.Init()
		m.eng = nil
		if _, cmd := m.Update(msg); !quits(cmd) {
			t.Errorf("%s should end the installation", name)
		}
		if why := m.Trouble(); !strings.Contains(why, m.tx.InstallLater.Fix) {
			t.Errorf("%s: %q", name, why)
		}
	}
}

// Apolo opens complete, whatever the tools are up to.
func TestOpening(t *testing.T) {
	for _, protocol := range []tea.ImageProtocol{tea.ImageProtocolHalfBlocks, tea.ImageProtocolSixel} {
		m := newModel(t, "en", 120, 30)
		m.eng, m.born = nil, time.Now()
		m.Init()
		m.pics.steady = true
		m.terminal(tea.ImageSupportMsg{Protocol: protocol, CellWidth: 12, CellHeight: 23})
		if m.rising() != 1 {
			t.Error("the logo should be there from the start")
		}
		complete := func() {
			t.Helper()
			find(t, m, m.tx.Placeholder)
			find(t, m, m.tx.Steps[2][1])
			for _, p := range m.View().Images {
				if p.Width == m.layout().w {
					t.Error("the bar of the installer does not belong here")
				}
			}
		}
		complete()

		// Without the tools it is the same, with a line about the download.
		m.Update(toolsMsg{})
		m.setup.done.Store(40)
		m.setup.total.Store(100)
		complete()
		find(t, m, "40%")
	}
}

func TestALinkWaitsForTheTools(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.eng, m.Link = nil, "https://youtu.be/abc"
	m.Init()
	if m.scr != looking || m.setup != nil {
		t.Fatalf("screen is %d, and a download may have begun", m.scr)
	}
	find(t, m, m.tx.Looking)
	m.Update(toolsMsg{})
	m.setup.done.Store(40)
	m.setup.total.Store(100)
	find(t, m, "40%")
	m.Update(setupMsg{eng: &engine.Engine{}})
	if m.cancel == nil {
		t.Error("the link was not looked up")
	}
	m.stop()
}

func TestWaitingInALowWindow(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {80, 20}, {40, 15}, {30, 12}} {
		m := newModel(t, "pt", size[0], size[1])
		m.terminal(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
		for _, name := range []string{"installing", "setup", "setup with a link", "setup while looking"} {
			scenes(m)[name]()
			find(t, m, "40%")
		}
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
		scenes(m)["installing"]()
		m.now = m.born.Add(10 * time.Second)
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
