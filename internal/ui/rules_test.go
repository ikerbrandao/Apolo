package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/i18n"
)

// Taking the first of several links would leave the others behind in silence.
func TestSeveralLinks(t *testing.T) {
	for lang := range i18n.Languages {
		m := newModel(t, lang, 100, 30)
		m.Update(tea.PasteMsg{Content: "https://youtu.be/a\nhttps://youtu.be/b"})
		m.burst = burst{}
		m.key(named("enter"))
		if s := screenText(m); m.scr != home || !strings.Contains(s, m.tx.ManyLinks.What) {
			t.Errorf("screen %d:\n%s", m.scr, s)
		}
	}
}

func TestHaltedDownload(t *testing.T) {
	for lang := range i18n.Languages {
		m := newModel(t, lang, 120, 40)
		m.media = playlist(12)
		m.openOptions()
		j := &job{byTrack: map[int]*item{}, began: time.Now()}
		for i := range m.media.Tracks {
			why := engine.Later
			if i < 3 {
				why = engine.Robot
			}
			j.items = append(j.items, &item{track: i, title: m.label(i), stage: engine.Failed, problem: &engine.Problem{Reason: why}})
		}
		m.job = j
		m.finish()
		s := screenText(m)
		for _, part := range []string{m.tx.Halted, m.tx.Reasons[engine.Later].What, m.tx.Keys.Retry} {
			if !strings.Contains(s, part) {
				t.Errorf("%s: %q is missing:\n%s", lang, part, s)
			}
		}
		// Everything that is left is tried again, not only what failed.
		m.key(named("r"))
		if m.scr != working || len(m.job.items) != 12 {
			t.Errorf("%s: screen %d with %d tracks", lang, m.scr, len(m.job.items))
		}
		m.Close()
	}
}

func TestDetailsStayText(t *testing.T) {
	m := newModel(t, "en", 100, 30)
	m.say(m.tx.Reasons[engine.Unknown], "\x1b]8;;http://example.com\x07click\u009b31m")
	if s := m.View().Content; strings.Contains(s, "example.com\x07") || strings.Contains(s, "\u009b") {
		t.Errorf("got %q", s)
	}
}
