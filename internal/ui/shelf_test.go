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
	if err := m.History.Add([]string{"youtube renumbered"}, "01 - Coldplay - Clocks.mp3", 0); err != nil {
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

func remember(t *testing.T, m *Model) {
	t.Helper()
	m.History = history.Load(filepath.Join(t.TempDir(), "history.jsonl"))
}

func add(t *testing.T, m *Model, id, file string, height int) {
	t.Helper()
	if err := m.History.Add([]string{"youtube " + id}, file, height); err != nil {
		t.Fatal(err)
	}
}

// Two songs can have the same name and still be two songs.
func TestNamesakes(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	remember(t, m)
	m.media = &engine.Media{Title: "Mix", List: true, Tracks: []engine.Track{
		track("one", "Intro", "Intro", "Banda"), track("two", "Intro", "Intro", "Banda"),
	}}
	put(t, m.dir(), "01 - Banda - Intro.mp3")
	m.openOptions()
	if got := fmt.Sprint(m.picked()); got != "[1]" {
		t.Errorf("one file cannot be both songs, chose %s", got)
	}
	add(t, m, "two", "01 - Banda - Intro.mp3", 0)
	m.openOptions()
	if got := fmt.Sprint(m.picked()); got != "[0]" {
		t.Errorf("the file is the second song, chose %s", got)
	}

	alone := func(id, title string) string {
		m.media = &engine.Media{Title: title, Artist: "Banda", Tracks: []engine.Track{track(id, title, title, "Banda")}}
		m.openOptions()
		return ansi.Strip(m.View().Content)
	}
	put(t, m.Settings.Dir, "Banda - Intro.mp3", "Banda - C.mp3")
	add(t, m, "one", "Banda - Intro.mp3", 0)
	if text := alone("three", "Intro"); strings.Contains(text, "Download again") {
		t.Errorf("that would replace another song:\n%s", text)
	}
	if text := alone("one", "Intro"); !strings.Contains(text, "Download again") {
		t.Errorf("this one is there:\n%s", text)
	}
	if text := alone("plus", "C++"); strings.Contains(text, "Download again") {
		t.Errorf("C++ is not C:\n%s", text)
	}
}

func TestPlaylistsWithTheSameTitle(t *testing.T) {
	m := newModel(t, "pt", 120, 30)
	remember(t, m)
	open := func(id, by string) string {
		m.media = &engine.Media{Title: "Favoritas", Artist: by, List: true, IDs: []string{"youtubetab " + id}, Tracks: []engine.Track{track(id, "x", "x", "y")}}
		return filepath.Base(m.dir())
	}
	keep := func() {
		if err := m.History.Keep(m.media.IDs, m.dir()); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ id, by, want string }{
		{"1", "Ana", "Favoritas"},
		{"2", "Bia", "Favoritas (Bia)"},
		{"3", "Bia", "Favoritas (Bia) (2)"},
		{"4", "", "Favoritas (2)"},
		{"1", "Ana", "Favoritas"},
		{"2", "Bia", "Favoritas (Bia)"},
	} {
		if got := open(c.id, c.by); got != c.want {
			t.Errorf("%s by %q goes to %q, not %q", c.id, c.by, got, c.want)
		}
		keep()
	}
	open("2", "Bia")
	m.media.Title = "Renamed"
	if got := filepath.Base(m.dir()); got != "Favoritas (Bia)" {
		t.Errorf("after a new title it goes to %q", got)
	}
	// Another library starts from the beginning.
	m.Settings.Dir = t.TempDir()
	if got := m.dir(); got != filepath.Join(m.Settings.Dir, "Renamed") {
		t.Errorf("got %q", got)
	}
}

func TestNumbers(t *testing.T) {
	names := strings.Fields
	for _, c := range []struct {
		what     string
		files    []string
		playlist string
		want     string
	}{
		{what: "new", playlist: "a b c", want: "a=01 b=02 c=03"},
		{what: "only grew", files: names("01-a 02-b"), playlist: "a b c d", want: "c=03 d=04"},
		{what: "some were left out", files: names("01-a 03-c"), playlist: "a b c d", want: "b=02 d=04"},
		{what: "new on top", files: names("01-a 02-b"), playlist: "x a b y", want: "x=03 y=04"},
		{what: "one was removed", files: names("01-a 02-b 03-c"), playlist: "a c d", want: "d=04"},
		{what: "a hole after that", files: names("01-a 05-b"), playlist: "x a b", want: "x=06"},
		{what: "long numbers stay long", files: names("001-a"), playlist: "a b", want: "b=002"},
	} {
		m := newModel(t, "en", 120, 30)
		remember(t, m)
		m.media = &engine.Media{Title: "Mix", List: true}
		for _, s := range names(c.playlist) {
			m.media.Tracks = append(m.media.Tracks, track(s, "song "+s, "song "+s, ""))
		}
		for _, f := range c.files {
			number, title, _ := strings.Cut(f, "-")
			file := number + " - song " + title + ".mp3"
			put(t, m.dir(), file)
			add(t, m, title, file, 0)
		}
		m.openOptions()
		var got []string
		numbers := m.prefixes(m.picked())
		for _, i := range m.picked() {
			got = append(got, strings.TrimPrefix(m.media.Tracks[i].Title, "song ")+"="+strings.TrimSuffix(numbers[i], " - "))
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: got %q, want %q", c.what, got, c.want)
		}
		// Downloaded again, a song keeps its place.
		for i, file := range m.shelf.files {
			if file != "" && !strings.HasPrefix(file, m.prefix(i)) {
				t.Errorf("%s: %q would become %q", c.what, file, m.prefix(i))
			}
		}
	}
}

func TestBetterVideo(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	remember(t, m)
	m.Settings.Video, m.Settings.Height = true, 480
	m.media = &engine.Media{Title: "Mix", List: true, Tracks: []engine.Track{
		track("small", "Clip", "Clip", ""), track("best", "Film", "Film", ""), track("older", "Show", "Show", ""),
	}}
	put(t, m.dir(), "01 - Clip.mp4", "02 - Film.mp4", "03 - Show.mp4")
	add(t, m, "small", "01 - Clip.mp4", 480)
	add(t, m, "best", "02 - Film.mp4", 0)
	for height, want := range map[int]string{480: "[]", 720: "[0]", 0: "[0]"} {
		m.Settings.Height = height
		m.openOptions()
		if got := fmt.Sprint(m.picked()); got != want {
			t.Errorf("for %dp it chose %s", height, got)
		}
	}
	if m.shelf.files[0] != "01 - Clip.mp4" {
		t.Error("the small one has to make room for the better one")
	}
}
