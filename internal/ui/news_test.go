package ui

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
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
	m.Update(newsMsg{published(t), nil})
	if s := screenText(m); strings.Contains(s, m.tx.NewVersion) {
		t.Errorf("not now means not today:\n%s", s)
	}
}

// The version is on the first screen, also while a copied link is offered,
// which has the longest help, and nothing moves to make room for it.
func TestVersionIsOnTheFirstScreen(t *testing.T) {
	for _, lang := range []string{"en", "pt"} {
		for _, size := range [][2]int{{123, 32}, {98, 30}, {88, 28}, {84, 26}, {80, 24}} {
			m := newModel(t, lang, size[0], size[1])
			keys := func() int {
				for y, s := range strings.Split(screenText(m), "\n") {
					if strings.Contains(s, "ctrl+v") {
						return y
					}
				}
				return -1
			}
			empty := keys()
			for _, clip := range []string{"", "https://example.com/a-song"} {
				m.clip = clip
				if s := screenText(m); !strings.Contains(s, "v1.2.3") {
					t.Errorf("%s, %v, copied %q: no version:\n%s", lang, size, clip, s)
				}
				if y := keys(); y != empty {
					t.Errorf("%s, %v, copied %q: the keys jumped from %d to %d", lang, size, clip, empty, y)
				}
			}
		}
	}
}

func TestWhenToLookForNews(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	const never = -1
	ago := func(d time.Duration) time.Time { return time.Now().Add(-d) }
	for name, c := range map[string]struct {
		version string
		up      settings.Update
		want    time.Duration
	}{
		"first time":     {"v1.1.0", settings.Update{}, 0},
		"not a release":  {"dev", settings.Update{}, never},
		"just now":       {"v1.1.0", settings.Update{Checked: ago(10 * time.Minute)}, 5 * time.Minute},
		"a while ago":    {"v1.1.0", settings.Update{Checked: ago(20 * time.Minute)}, 0},
		"wrong clock":    {"v1.1.0", settings.Update{Checked: ago(-20 * time.Hour)}, newsEvery},
		"one is waiting": {"v1.1.0", settings.Update{Checked: ago(time.Minute), Found: "v1.2.0"}, 0},
		"installed":      {"v1.2.0", settings.Update{Checked: ago(time.Minute), Found: "v1.2.0"}, 14 * time.Minute},
		"put off":        {"v1.1.0", settings.Update{Checked: ago(time.Minute), Found: "v1.2.0", PutOff: "v1.2.0", Later: ago(-time.Hour)}, 14 * time.Minute},
		"another one":    {"v1.1.0", settings.Update{Checked: ago(time.Minute), Found: "v1.3.0", PutOff: "v1.2.0", Later: ago(-time.Hour)}, 0},
		"a week later":   {"v1.1.0", settings.Update{Checked: ago(time.Minute), Found: "v1.2.0", PutOff: "v1.2.0", Later: ago(time.Hour)}, 0},
	} {
		m.Version, m.Settings.Update = c.version, c.up
		got, ever := m.newsIn()
		if !ever {
			got = never
		}
		if (got - c.want).Abs() > 10*time.Second {
			t.Errorf("%s: %v", name, got)
		}
		if asks := m.lookForNews() != nil; asks != ever {
			t.Errorf("%s: asks is %v", name, asks)
		}
	}
	m.Version, m.Settings.Update = "v1.1.0", settings.Update{}
	t.Setenv("APOLO_NO_UPDATE", "1")
	if m.lookForNews() != nil {
		t.Error("the user does not want to hear about it")
	}
}

// waits runs a command that does nothing but wait, and tells for how long.
func waits(t *testing.T, cmd tea.Cmd) time.Duration {
	t.Helper()
	if cmd == nil {
		t.Fatal("nobody will ask again")
	}
	begin := time.Now()
	if _, ok := cmd().(lookMsg); !ok {
		t.Fatal("this is not about asking again")
	}
	return time.Since(begin)
}

// A computer that has just started may not be online yet, and Apolo may stay
// open for days.
func TestLookingAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := newModel(t, "en", 120, 30)
		m.Version = "v1.1.0"
		tell := func(msg newsMsg, want time.Duration) {
			t.Helper()
			_, cmd := m.Update(msg)
			if got := waits(t, cmd); got != want {
				t.Errorf("asks again in %v, not %v", got, want)
			}
		}
		offline := newsMsg{nil, errors.New("offline")}
		for _, minutes := range []time.Duration{1, 2, 4, 8, 15, 15} {
			tell(offline, minutes*time.Minute)
		}
		tell(newsMsg{nil, nil}, newsEvery)
		tell(offline, newsAgain)
		if m.release != nil {
			t.Fatal("there are no news yet")
		}
		tell(newsMsg{&tools.Release{Version: "v1.2.0"}, nil}, newsEvery)
		if s := screenText(m); !strings.Contains(s, m.tx.NewVersion) {
			t.Errorf("it came out while Apolo was open:\n%s", s)
		}

		m.openNews()
		tell(newsMsg{&tools.Release{Version: "v1.3.0"}, nil}, newsEvery)
		if m.release.Version != "v1.2.0" {
			t.Error("the page changed while the user was reading it")
		}
		if _, cmd := m.Update(lookMsg{}); cmd == nil {
			t.Error("the time has come, and nobody asks")
		}
	})
}

func TestNotNowIsAboutOneVersion(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Version = "v1.1.0"
	mentioned := func(version string) bool {
		t.Helper()
		m.Update(newsMsg{&tools.Release{Version: version}, nil})
		if m.Settings.Update.Found != version {
			t.Errorf("found %q, not %s", m.Settings.Update.Found, version)
		}
		return strings.Contains(screenText(m), m.tx.NewVersion)
	}
	if !mentioned("v1.2.0") {
		t.Fatal("the user knows nothing about it")
	}
	m.openNews()
	press(m, "esc")
	if mentioned("v1.2.0") {
		t.Error("it was put off")
	}
	if !mentioned("v1.3.0") {
		t.Error("nobody has put this one off")
	}
	m.openNews()
	press(m, "esc")
	if mentioned("v1.3.0") || mentioned("v1.2.0") {
		t.Error("both were put off")
	}
	m.Settings.Update.Later = time.Now().Add(-time.Second)
	if !mentioned("v1.3.0") {
		t.Error("the week is over")
	}
}

// Two windows share one file, and a look every 15 minutes must not undo what
// was chosen in the other one.
func TestLookingLeavesTheSettingsAlone(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Version = "v1.1.0"
	file := filepath.Join(t.TempDir(), "config.json")
	m.Settings = settings.Load(file, t.TempDir(), t.TempDir())
	written := func() bool {
		defer os.Remove(file)
		_, err := os.Stat(file)
		return err == nil
	}
	m.Update(newsMsg{nil, nil})
	if !written() {
		t.Error("the next start has to know when this one asked")
	}
	m.Update(newsMsg{nil, nil})
	if written() {
		t.Error("nothing is new")
	}
	m.Update(newsMsg{&tools.Release{Version: "v1.2.0"}, nil})
	if !written() {
		t.Error("the next start has to know about the update")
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
