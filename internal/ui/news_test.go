package ui

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/settings"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

// published makes v1.2.0 the latest release.
func published(t *testing.T) *tools.Release {
	t.Helper()
	ending := ".tar.gz"
	if runtime.GOOS == "windows" {
		ending = ".zip"
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v1.2.0","immutable":true,"body":%q,"assets":[{"name":"apolo-%s-%s%s","browser_download_url":"http://127.0.0.1:1/a"},{"name":"checksums.txt","browser_download_url":"http://127.0.0.1:1/b"}]}`,
			"### What's new\n- A louder sun\n- "+strings.Repeat("Many words. ", 40)+"\n### Novidades\n- Um sol mais alto\n", runtime.GOOS, runtime.GOARCH, ending)
	}))
	t.Cleanup(s.Close)
	t.Setenv("APOLO_RELEASE", s.URL)
	r, err := tools.Latest(t.Context(), "v1.1.0")
	if err != nil || r == nil {
		t.Fatalf("no release: %v", err)
	}
	return r
}

func TestNewsIsQuiet(t *testing.T) {
	m := newModel(t, "pt", 120, 30)
	m.Version = "v1.1.0"
	m.Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	if m.scr != home {
		t.Fatal("there are no news")
	}
	m.Update(newsMsg{nil, errors.New("offline")})
	if s := screenText(m); !strings.Contains(s, "v1.1.0") || strings.Contains(s, "offline") {
		t.Errorf("nobody needs to know that the check failed:\n%s", s)
	}
	m.Update(newsMsg{published(t), nil})
	if m.scr != home || m.Settings.Update.Found != "v1.2.0" {
		t.Fatal("the news should only be mentioned")
	}
	if s := screenText(m); strings.Contains(s, "v1.2.0") {
		t.Errorf("the number says nothing to most people:\n%s", s)
	}
	clickOn(t, m, "Atualização disponível")
	if s := screenText(m); !strings.Contains(s, "Um sol mais alto") || strings.Contains(s, "louder") || !strings.Contains(s, "v1.1.0") {
		t.Errorf("not the news in Portuguese:\n%s", s)
	}
	clickOn(t, m, m.tx.Keys.Later)
	if s := screenText(m); m.scr != home || strings.Contains(s, m.tx.NewVersion) {
		t.Errorf("it was put off:\n%s", s)
	}
	if m.lookForNews() != nil {
		t.Error("not now means not today")
	}
}

func TestWhenToLookForNews(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	for name, c := range map[string]struct {
		version string
		up      settings.Update
		want    bool
	}{
		"first time":     {"v1.1.0", settings.Update{}, true},
		"not a release":  {"dev", settings.Update{}, false},
		"just now":       {"v1.1.0", settings.Update{Checked: time.Now().Add(-10 * time.Minute)}, false},
		"a while ago":    {"v1.1.0", settings.Update{Checked: time.Now().Add(-20 * time.Minute)}, true},
		"one is waiting": {"v1.1.0", settings.Update{Checked: time.Now().Add(-time.Minute), Found: "v1.2.0"}, true},
		"installed":      {"v1.2.0", settings.Update{Checked: time.Now().Add(-time.Minute), Found: "v1.2.0"}, false},
		"put off":        {"v1.1.0", settings.Update{Found: "v1.2.0", Later: time.Now().Add(time.Hour)}, false},
	} {
		m.Version, m.Settings.Update = c.version, c.up
		if got := m.lookForNews() != nil; got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
	m.Version, m.Settings.Update = "v1.1.0", settings.Update{}
	t.Setenv("APOLO_NO_UPDATE", "1")
	if m.lookForNews() != nil {
		t.Error("the user does not want to hear about it")
	}
}

func TestUpdating(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Version = "v1.1.0"
	m.Update(newsMsg{published(t), nil})
	m.openNews()
	clickOn(t, m, m.tx.Keys.Update)
	if m.update == nil || !strings.Contains(screenText(m), m.tx.Updating) {
		t.Fatal("the update did not begin")
	}
	late := m.seq
	press(m, "esc")
	m.Update(updateMsg{late, nil})
	if m.update != nil || m.Restart || m.scr != news {
		t.Error("the update was canceled")
	}
	press(m, "enter")
	m.Update(updateMsg{m.seq, errors.New("the disk is full")})
	if s := screenText(m); !strings.Contains(s, m.tx.UpdateFailed.What) || !strings.Contains(s, "the disk is full") {
		t.Errorf("the failure is not explained:\n%s", s)
	}
	press(m, "esc")
	if m.scr != home || m.release == nil {
		t.Error("a failed update can be tried again")
	}
	m.openNews()
	press(m, "enter")
	if _, cmd := m.Update(updateMsg{m.seq, nil}); cmd == nil || !m.Restart {
		t.Error("the new version does not start")
	}
}

func TestNewsFit(t *testing.T) {
	r := published(t)
	for _, size := range [][2]int{{200, 60}, {120, 30}, {80, 24}, {60, 20}, {24, 8}} {
		m := newModel(t, "en", size[0], size[1])
		m.Version, m.release = "v1.1.0", r
		check := func(what string) {
			t.Helper()
			lines := strings.Split(screenText(m), "\n")
			if len(lines) > size[1] {
				t.Errorf("%s: %d lines at %v", what, len(lines), size)
			}
			for _, s := range lines {
				if width(s) > size[0] {
					t.Errorf("%s: a line of %d cells at %v", what, width(s), size)
				}
			}
		}
		check("home")
		m.openNews()
		check("news")
		m.update = &setup{}
		check("updating")
		m.update, m.failed = nil, errors.New(strings.Repeat("why ", 60))
		check("failed")
	}
}
