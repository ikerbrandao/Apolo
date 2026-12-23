package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/art"
	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

func newInstaller(lang string, run func() error) *installer {
	return &installer{tx: i18n.For(lang), th: darkTheme(art.Hex(0)), w: 120, run: run, cancel: func() {}}
}

func TestInstaller(t *testing.T) {
	m := newInstaller("pt", nil)
	line := func() string { return strings.Trim(ansi.Strip(m.View().Content), "\n") }
	if s := line(); s != "  "+strings.Repeat(" ", 40)+"  0%" {
		t.Errorf("it begins with %q", s)
	}
	m.report(50e6, 100e6)
	m.Update(frameMsg{})
	if s := line(); s != "  "+strings.Repeat("█", 20)+strings.Repeat(" ", 20)+"  50%  50.0 MB de 100.0 MB" {
		t.Errorf("half of it is %q", s)
	}
	if v := m.View(); v.AltScreen || v.ProgressBar == nil || v.ProgressBar.Value != 50 {
		t.Errorf("not in the line below the command, or not in the taskbar: %+v", v)
	}
	m.report(50e6, 200e6) // the size of another file
	m.Update(frameMsg{})
	if s := line(); !strings.Contains(s, "50%") {
		t.Errorf("the bar went back: %q", s)
	}
	m.report(200e6, 200e6)
	m.Update(frameMsg{})
	if s := line(); !strings.Contains(s, "99%") {
		t.Errorf("it is not over before the files are unpacked: %q", s)
	}
	if _, cmd := m.Update(installedMsg{}); !quits(cmd) || m.err != nil {
		t.Error("it should leave by itself")
	}
	if s := line(); !strings.Contains(s, strings.Repeat("█", 40)+"  100%") || m.View().ProgressBar != nil {
		t.Errorf("it ends with %q", s)
	}
	for w := range 130 {
		m.w = w
		if n := width(line()); n >= max(w, 10) {
			t.Errorf("%d cells in a window of %d", n, w)
		}
	}
}

func TestInstallerWithTrouble(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	m := newInstaller("en", nil)
	m.cancel = cancel
	m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if ctx.Err() == nil {
		t.Error("ctrl+c did not stop the download")
	}
	for _, err := range []error{ctx.Err(), errors.New("no internet"), tools.ErrNoFFmpeg} {
		if _, cmd := m.Update(installedMsg{err}); !quits(cmd) || m.err != err {
			t.Errorf("%v should end the installation", err)
		}
		if m.shown == 1 {
			t.Error("the bar is full")
		}
		why := Trouble(m.tx, err)
		want := m.tx.InstallLater.Fix
		if err == tools.ErrNoFFmpeg {
			want = "ffmpeg"
		}
		if !strings.Contains(why, want) || strings.Contains(why, "canceled") {
			t.Errorf("%v: %q", err, why)
		}
	}
}

// Apolo opens complete, whatever the tools are up to.
func TestOpening(t *testing.T) {
	for _, protocol := range []tea.ImageProtocol{tea.ImageProtocolHalfBlocks, tea.ImageProtocolSixel} {
		m := newModel(t, "en", 120, 30)
		m.eng, m.born = nil, time.Now()
		m.now = m.born
		m.Init()
		m.pics.steady = true
		m.terminal(tea.ImageSupportMsg{Protocol: protocol, CellWidth: 12, CellHeight: 23})
		complete := func() {
			t.Helper()
			find(t, m, m.tx.Placeholder)
			find(t, m, "/ "+m.tx.Keys.Commands)
			if protocol == tea.ImageProtocolSixel && len(shown(m.View().Images)) != 2 {
				t.Error("the logo should be there from the start")
			}
		}
		complete()

		// Without the tools it is the same, with the bar below.
		m.Update(toolsMsg{})
		m.setup.report(40, 100)
		m.animate(time.Minute)
		complete()
		find(t, m, "40%")
		find(t, m, "███")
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
	m.setup.report(40, 100)
	m.animate(time.Minute)
	find(t, m, "40%")
	m.Update(setupMsg{eng: &engine.Engine{}})
	if m.cancel == nil {
		t.Error("the link was not looked up")
	}
	m.stop()
}

func TestTheBarIsFullWhenTheSongIsThere(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	scenes(m)["working"]()
	events := make(chan engine.Event)
	m.job.events, m.job.seq = events, m.seq
	defer close(events)
	it := m.job.items[0]
	for _, c := range []struct {
		stage engine.Stage
		want  float64
	}{{engine.Downloading, 0.99}, {engine.Converting, 0.99}, {engine.Finished, 1}} {
		m.Update(eventMsg{m.seq, engine.Event{Stage: c.stage, Percent: 1}, true})
		if it.pct != c.want {
			t.Errorf("stage %d: the bar is at %v", c.stage, it.pct)
		}
	}
}

// A song and an update have the same bar, and it is full at the end.
func TestTheSameBar(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	scenes(m)["working"]()
	m.job.shown = 0.5
	has := func(bar string) {
		t.Helper()
		if !strings.Contains(m.View().Content, bar) {
			t.Errorf("%q is not on screen", bar)
		}
	}
	has(m.bar(m.layout().main, 0.5))
	m.job.items[0].stage, m.job.items[0].pct = engine.Finished, 1
	m.scr = finished
	for range 100 {
		m.ticking = false
		if m.tick() == nil {
			break
		}
		m.animate(40 * time.Millisecond)
	}
	if m.job.shown != 1 || m.tick() != nil {
		t.Errorf("the bar stopped at %v", m.job.shown)
	}
	m.release = &tools.Release{Version: "v9.0.0"}
	m.scr, m.update = news, &setup{shown: 0.5}
	has(m.bar(m.layout().w, 0.5))
}

func TestWaitingInALowWindow(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {80, 20}, {40, 15}, {30, 12}} {
		m := newModel(t, "pt", size[0], size[1])
		m.terminal(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
		for _, name := range []string{"setup", "setup with a link", "setup while looking"} {
			scenes(m)[name]()
			find(t, m, "40%")
		}
	}
}
