package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/history"
)

func put(t *testing.T, dir string, files ...string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func track(id, site, title, artist string) engine.Track {
	return engine.Track{Tags: engine.Tags{Title: title, Artist: artist}, Site: site, IDs: []string{"youtube " + id}}
}

func TestOnlyWhatIsNewInAPlaylist(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.History = history.Load(filepath.Join(t.TempDir(), "history.jsonl"))
	m.media = &engine.Media{Title: "Mix", List: true, Tracks: []engine.Track{
		track("new", "Queen - Innuendo", "Innuendo", "Queen"),
		track("renumbered", "Clocks", "Clocks", "Coldplay"),                                      // in the list of downloads
		track("old", "Queen - Bohemian Rhapsody (Official Video)", "Bohemian Rhapsody", "Queen"), // from version 1.1
		track("detailed", "Yellow", "Yellow", "Someone"),                                         // the artist was found out later
		track("live", "Clocks (Live)", "Clocks (Live)", "Coldplay"),
		track("other format", "Paradise", "Paradise", "Coldplay"),
	}}
	put(t, m.dir(), "01 - Coldplay - Clocks.mp3", "02 - Queen - Bohemian Rhapsody (Official Video).mp3",
		"04 - Coldplay - Yellow.mp3", "06 - Coldplay - Paradise.flac", "cover.jpg")
	if err := m.History.Add([]string{"youtube renumbered"}, "01 - Coldplay - Clocks.mp3"); err != nil {
		t.Fatal(err)
	}

	m.openOptions()
	if got := fmt.Sprint(m.picked()); got != "[0 4 5]" {
		t.Errorf("chose %s", got)
	}
	text := ansi.Strip(m.View().Content)
	if !strings.Contains(text, "3 are in the folder already") || !strings.Contains(text, "Download 3 songs") {
		t.Errorf("the screen does not say so:\n%s", text)
	}

	// Another format is another file.
	m.row = rowFormat
	press(m, "left") // MP3 → FLAC
	if got := fmt.Sprint(m.picked()); got != "[0 1 2 3 4]" {
		t.Errorf("as FLAC it chose %s", got)
	}
	press(m, "right")

	// The last word is the user's.
	m.scr, m.cur = tracks, 1
	press(m, "space", "enter")
	if got := fmt.Sprint(m.picked()); got != "[0 1 4 5]" {
		t.Errorf("after ticking one it is %s", got)
	}
	m.row = rowFormat
	press(m, "left")
	if got := fmt.Sprint(m.picked()); got != "[0 1 4 5]" {
		t.Errorf("changing the format changed the choice to %s", got)
	}
}

func TestNothingNew(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	opened := ""
	m.open = func(dir, file string) error { opened = dir; return nil }
	scenes(m)["nothing new"]()
	if len(m.picked()) != 0 || !strings.Contains(ansi.Strip(m.View().Content), "Open the folder") {
		t.Fatalf("there is nothing to download, but %v is chosen", m.picked())
	}
	press(m, "enter")
	if m.scr != options || opened != m.dir() {
		t.Errorf("screen %d, opened %q", m.scr, opened)
	}
	// Looking at the tracks does not choose one.
	m.row = rowTracks
	press(m, "enter", "enter")
	if len(m.picked()) != 0 {
		t.Errorf("chose %v", m.picked())
	}
}

func TestTheButtonIsAlwaysThere(t *testing.T) {
	for _, h := range []int{30, 24, 20, 17, 15} {
		m := newModel(t, "pt", 40, h)
		scenes(m)["nothing new"]()
		if text := ansi.Strip(m.View().Content); !strings.Contains(text, "Abrir a pasta") {
			t.Errorf("no button in %d lines:\n%s", h, text)
		}
	}
}

func TestSongIsThereAlready(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	put(t, m.Settings.Dir, "Queen - Innuendo (Live).mp3")
	open := func() string {
		m.media = &engine.Media{Title: "Innuendo", Artist: "Queen", Tracks: []engine.Track{track("x", "Innuendo", "Innuendo", "Queen")}}
		m.openOptions()
		return ansi.Strip(m.View().Content)
	}
	if text := open(); strings.Contains(text, "Already") {
		t.Errorf("that is another version of the song:\n%s", text)
	}
	put(t, m.Settings.Dir, "Queen - Innuendo.mp3")
	if text := open(); !strings.Contains(text, "Already in this folder") || !strings.Contains(text, "Download again") {
		t.Errorf("the screen does not say so:\n%s", text)
	}
	if len(m.picked()) != 1 {
		t.Error("it can still be downloaded")
	}
}
