package ui

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/i18n"
)

func screenText(m *Model) string { return ansi.Strip(m.View().Content) }

func withFirefox(t *testing.T, there bool) {
	t.Helper()
	before := hasFirefox
	hasFirefox = func() bool { return there }
	t.Cleanup(func() { hasFirefox = before })
}

// refuse is a site that turns a lookup down.
func refuse(m *Model, why engine.Reason) {
	m.target, m.scr = "https://example.com/song", looking
	m.Update(probeMsg{m.seq, nil, &engine.Problem{Reason: why, Detail: "no"}})
}

func TestSigningIn(t *testing.T) {
	withFirefox(t, true)
	m := newModel(t, "en", 120, 40)
	refuse(m, engine.Gone)
	if strings.Contains(screenText(m), m.tx.SignIn) {
		t.Error("a login does not bring a song back")
	}
	refuse(m, engine.Robot)
	if m.Settings.Browser != "" {
		t.Fatal("nobody was asked about the login")
	}
	clickOn(t, m, m.tx.SignIn)
	if m.scr != looking || m.Settings.Browser != "firefox" || !slices.Equal(m.Settings.Logins, []string{"example.com"}) {
		t.Fatalf("screen %d, login from %q for %q", m.scr, m.Settings.Browser, m.Settings.Logins)
	}
	refuse(m, engine.NoLogin)
	if s := screenText(m); strings.Contains(s, m.tx.SignIn) || !strings.Contains(s, m.tx.Reasons[engine.NoLogin].Fix) {
		t.Errorf("the login was used already:\n%s", s)
	}
	// The way out is on the first screen.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	clickOn(t, m, m.tx.Keys.SignOut)
	if m.Settings.Browser != "" || m.Settings.Logins != nil || strings.Contains(screenText(m), m.tx.Keys.SignOut) {
		t.Error("the login is still used")
	}
}

// The offer has to be complete in the windows most people have.
func TestOfferFits(t *testing.T) {
	withFirefox(t, true)
	for lang := range i18n.Languages {
		for _, size := range [][2]int{{120, 30}, {80, 24}} {
			for _, why := range []engine.Reason{engine.Robot, engine.AgeLimit, engine.Private} {
				m := newModel(t, lang, size[0], size[1])
				refuse(m, why)
				s := screenText(m)
				for _, part := range []string{m.tx.Reasons[why].What, m.tx.Reasons[why].Fix, m.tx.LoginWhy("example.com"), m.tx.SignIn} {
					if !strings.Contains(s, part) {
						t.Errorf("%s at %v: %q is missing:\n%s", lang, size, part, s)
					}
				}
			}
		}
	}
}

func TestSigningInWithoutFirefox(t *testing.T) {
	withFirefox(t, false)
	m := newModel(t, "en", 120, 40)
	refuse(m, engine.AgeLimit)
	if s := screenText(m); strings.Contains(s, m.tx.SignIn) || !strings.Contains(s, "Tip:") {
		t.Errorf("without Firefox there is only a tip:\n%s", s)
	}
	m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if m.scr != home || m.Settings.Browser != "" {
		t.Error("there is no login to use")
	}
}

func TestSigningInForSomeTracks(t *testing.T) {
	withFirefox(t, true)
	m := newModel(t, "en", 120, 40)
	m.media = playlist(3)
	for i := range m.media.Tracks {
		m.media.Tracks[i].URL = "https://www.example.com/" + strconv.Itoa(i)
	}
	m.openOptions()
	m.job = &job{byTrack: map[int]*item{}}
	for i := range 3 {
		it := &item{track: i, stage: engine.Failed, problem: &engine.Problem{Reason: engine.AgeLimit}}
		if i == 0 {
			it.stage, it.problem = engine.Finished, nil
		}
		m.job.items = append(m.job.items, it)
	}
	m.finish()
	clickOn(t, m, m.tx.SignIn)
	if m.scr != working || len(m.job.items) != 2 {
		t.Errorf("screen %d with %d tracks, not the two that failed", m.scr, len(m.job.items))
	}
	m.Close() // waits for the downloads that were just canceled
}

// Every site is a question of its own.
func TestSigningInToAnotherSite(t *testing.T) {
	withFirefox(t, true)
	m := newModel(t, "pt", 120, 40)
	m.Settings.Browser, m.Settings.Logins = "firefox", []string{"youtube.com"}
	refuse(m, engine.Robot)
	if s := screenText(m); !strings.Contains(s, m.tx.LoginWhy("example.com")) {
		t.Fatalf("the user is not asked:\n%s", s)
	}
	m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if m.scr != looking || !slices.Equal(m.Settings.Logins, []string{"youtube.com", "example.com"}) {
		t.Errorf("screen %d, login for %q", m.scr, m.Settings.Logins)
	}
	// Here it was used and did not help, so the key means what it always does.
	refuse(m, engine.Private)
	if s := screenText(m); strings.Contains(s, m.tx.SignIn) {
		t.Errorf("it is offered again:\n%s", s)
	}
}
