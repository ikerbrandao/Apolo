package ui

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/settings"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

func TestCommandsWhileTyping(t *testing.T) {
	m := newModel(t, "pt", 120, 30)
	_, before := find(t, m, "esc "+m.tx.Keys.Quit)
	clickOn(t, m, "/ comandos")
	for _, c := range m.tx.Commands {
		find(t, m, c.What)
	}
	if _, now := find(t, m, "esc "+m.tx.Keys.Clear); now != before {
		t.Errorf("the keys jumped from line %d to %d", before, now)
	}
	press(m, "esc")
	if m.leaving || !m.input.empty() {
		t.Error("esc should only close the list")
	}

	for typed, want := range map[string]string{
		"/":              "[0 1 2]",
		"/a":             "[1 2]",
		"/AT":            "[2]",
		"/configuracoes": "[0]",
		"/Configurações": "[0]",
		"/ajuda ":        "[1]",
		"/update":        "[2]", // English is understood as well
		"/ajudar":        "[]",
		"ajuda":          "[]",
		"https://a.b/a":  "[]",
	} {
		m.input.set(typed)
		if got := fmt.Sprint(m.matches()); got != want {
			t.Errorf("%q matches %s, want %s", typed, got, want)
		}
	}

	m.input.set("")
	press(m, "/", "x", "enter")
	if m.scr != home || m.note != m.tx.NoCommand {
		t.Errorf("screen %d says %+v", m.scr, m.note)
	}
	press(m, "esc", "/", "up", "up", "enter")
	if m.scr != help || !m.input.empty() {
		t.Fatalf("screen is %d with %q in the box", m.scr, m.input.value())
	}
	press(m, "up", "down", "enter")
	if m.scr != prefs {
		t.Errorf("the help should open the settings, not screen %d", m.scr)
	}
	press(m, "esc", "/", "a", "down", "s") // what is typed next moves the mark back
	if m.scr != home || m.at != 0 {
		t.Errorf("screen %d, mark on %d", m.scr, m.at)
	}
	press(m, "esc", "/")
	clickOn(t, m, "/ajuda")
	if m.scr != help {
		t.Errorf("a click opened screen %d", m.scr)
	}
}

func TestCommandOnTheCommandLine(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Link = "/help"
	m.Init()
	if m.scr != help {
		t.Errorf("screen is %d", m.scr)
	}
}

func TestSettingsScreen(t *testing.T) {
	m := newModel(t, "pt", 120, 30)
	saved := func() *settings.Settings {
		return settings.Load(filepath.Join(m.Box.Dir, "config.json"), "/", "/")
	}
	songs, videos := t.TempDir(), t.TempDir()
	m.run(i18n.Settings)
	for _, dir := range []string{songs, videos} {
		press(m, "enter")
		if m.scr != folders {
			t.Fatalf("screen is %d", m.scr)
		}
		press(m, "esc")
		if m.scr != prefs {
			t.Fatalf("esc leads to screen %d", m.scr)
		}
		press(m, "enter")
		m.Update(tea.PasteMsg{Content: dir})
		press(m, "enter")
		if m.scr != prefs {
			t.Fatalf("a chosen folder leads to screen %d", m.scr)
		}
		press(m, "down")
	}
	if s := saved(); s.Dir != songs || s.VideoDir != videos {
		t.Errorf("songs go to %q, videos to %q", s.Dir, s.VideoDir)
	}

	press(m, "right")
	find(t, m, "Settings")
	find(t, m, "Folder for songs")
	if got := saved().Language; got != "en" {
		t.Errorf("the language is saved as %q", got)
	}
	clickOn(t, m, "Português")
	find(t, m, "Configurações")
	if got := saved().Language; got != "pt" {
		t.Errorf("the language is saved as %q", got)
	}
	press(m, "esc")
	find(t, m, i18n.For("pt").Placeholder)

	// Choosing a folder for a download works as before.
	scenes(m)["folders"]()
	press(m, "esc")
	if m.scr != options {
		t.Errorf("screen is %d", m.scr)
	}
}

// answer runs what a command does until it says what /update found.
func answer(t *testing.T, cmd tea.Cmd) soughtMsg {
	t.Helper()
	if cmd == nil {
		t.Fatal("nobody asked")
	}
	switch msg := cmd().(type) {
	case soughtMsg:
		return msg
	case tea.BatchMsg:
		for _, c := range msg {
			if c != nil {
				if msg, ok := c().(soughtMsg); ok {
					return msg
				}
			}
		}
	}
	t.Fatal("nobody asked")
	return soughtMsg{}
}

func TestUpdateCommand(t *testing.T) {
	published(t)
	m := newModel(t, "pt", 120, 30)
	m.Still = true
	m.Version = "v1.1.0"

	// "Not now" is for the line on the first screen alone.
	m.Settings.Update = settings.Update{Checked: time.Now(), Found: "v1.2.0", PutOff: "v1.2.0", Later: time.Now().Add(newsLater)}
	if wait, _ := m.newsIn(); wait == 0 {
		t.Fatal("it was put off")
	}
	for range 2 {
		cmd := m.run(i18n.Update)
		find(t, m, m.tx.Seeking)
		m.Update(answer(t, cmd))
		find(t, m, m.tx.NewVersion)
		find(t, m, "Um sol mais alto")
		find(t, m, m.tx.Keys.Update)
		press(m, "esc")
		if m.scr != home || m.release != nil {
			t.Fatalf("screen %d, release %v", m.scr, m.release)
		}
	}

	// An answer that comes too late opens nothing.
	late := answer(t, m.run(i18n.Update))
	press(m, "esc")
	later := m.Settings.Update.Later
	m.Update(late)
	if m.scr != home || m.release != nil || m.Settings.Update.Later != later {
		t.Error("the user had left already")
	}

	// The new version would cut a download of the tools short.
	m.Update(answer(t, m.run(i18n.Update)))
	m.setup = &setup{}
	press(m, "enter")
	if m.update != nil || strings.Contains(screenText(m), m.tx.Keys.Update) {
		t.Error("the update began during the download of the tools")
	}
	m.setup = nil
	press(m, "enter")
	if m.update == nil {
		t.Error("the update did not begin")
	}
}

func TestUpdateCommandWithoutAnUpdate(t *testing.T) {
	published(t)
	m := newModel(t, "pt", 120, 30)
	m.Still = true
	m.Version = "v1.2.0"
	m.Update(answer(t, m.run(i18n.Update)))
	find(t, m, m.tx.UpToDate)
	find(t, m, m.tx.ThisOne)
	find(t, m, "Um sol mais alto") // the notes can be read again
	later := m.Settings.Update.Later
	press(m, "enter", "esc")
	if m.update != nil || m.scr != home || m.Settings.Update.Later != later {
		t.Error("there was nothing to install or to put off")
	}

	// Without an answer, enter asks again.
	cmd := m.run(i18n.Update)
	msg := answer(t, cmd)
	m.Update(soughtMsg{msg.seq, nil, errors.New("offline")})
	find(t, m, m.tx.SeekFailed.What)
	find(t, m, "enter "+m.tx.Keys.Retry)
	press(m, "enter")
	if !m.seeking {
		t.Error("it did not try again")
	}

	// The files arrive after the release does.
	assets := ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v1.3.0","body":"","immutable":false,"assets":[%s]}`, assets)
	}))
	defer s.Close()
	t.Setenv("APOLO_RELEASE", s.URL)
	m.Update(answer(t, m.run(i18n.Update)))
	find(t, m, m.tx.NotYet.What)

	// Files that others could still replace are left alone.
	assets = `{"name":"checksums.txt","browser_download_url":"x"}`
	for _, ending := range []string{".zip", ".tar.gz"} {
		assets += fmt.Sprintf(`,{"name":"apolo-%s-%s%s","browser_download_url":"x"}`, runtime.GOOS, runtime.GOARCH, ending)
	}
	m.Update(answer(t, m.run(i18n.Update)))
	find(t, m, m.tx.NotLocked.What)
	if press(m, "enter"); m.seeking || m.update != nil {
		t.Error("it was installed anyway")
	}

	// Scoop and Homebrew do it themselves.
	t.Setenv("APOLO_NO_UPDATE", "1")
	m.run(i18n.Update)
	find(t, m, m.tx.NotByMe.What)
	if press(m, "enter"); m.seeking || m.update != nil {
		t.Error("this copy must not update itself")
	}
}

// The notes of the running version are only shown for that version.
func TestNotesOfAnotherVersion(t *testing.T) {
	r := published(t)
	m := newModel(t, "pt", 120, 30)
	m.Version = "v1.9.0"
	m.run(i18n.Update)
	m.Update(soughtMsg{m.seq, r, nil})
	find(t, m, m.tx.UpToDate)
	if strings.Contains(screenText(m), "Um sol") || !tools.Newer(m.Version, r.Version) {
		t.Error("these are the notes of an older version")
	}
}
