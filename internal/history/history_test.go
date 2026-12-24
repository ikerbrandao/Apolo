package history

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Apolo", "history.jsonl")
	h := Load(path)
	add := func(file string, song ...string) {
		t.Helper()
		if err := h.Add(song, file, 0); err != nil {
			t.Fatal(err)
		}
	}
	add(filepath.Join("some", "folder", "Queen - Innuendo.mp3"), "youtube abc", "https://youtu.be/abc")
	add("Queen - Innuendo.flac", "youtube abc")
	add("Queen - Innuendo.flac", "youtube abc")
	if err := os.WriteFile(path, append(must(os.ReadFile(path)), "half a li"...), 0o600); err != nil {
		t.Fatal(err)
	}

	h = Load(path)
	if got := h.Files([]string{"youtube abc"}); !slices.Equal(got, []string{"Queen - Innuendo.mp3", "Queen - Innuendo.flac"}) {
		t.Errorf("got %q", got)
	}
	if got := h.Files([]string{"https://youtu.be/abc"}); !slices.Equal(got, []string{"Queen - Innuendo.mp3"}) {
		t.Errorf("by its address: %q", got)
	}
	if got := h.Files([]string{"youtube other"}); got != nil {
		t.Errorf("never downloaded, but %q", got)
	}

	var none *History
	if none.Add([]string{"x"}, "y", 0) != nil || none.Files([]string{"x"}) != nil {
		t.Error("without a list there is nothing to remember")
	}
}

func must(data []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return data
}

// Different songs may have the same name, and the last one to be saved has it.
func TestNamesakes(t *testing.T) {
	h := Load(filepath.Join(t.TempDir(), "history.jsonl"))
	one, two := []string{"youtube 1", "https://youtu.be/1"}, []string{"youtube 2"}
	if h.Others(one, "Intro.mp3") {
		t.Error("nobody knows whose file it is")
	}
	_ = h.Add(one, "Intro.mp3", 0)
	if h.Others(one[1:], "Intro.mp3") || !h.Others(two, "Intro.mp3") || !h.Others(nil, "Intro.mp3") {
		t.Error("it belongs to the first song")
	}
	_ = h.Add(two, "Intro.mp3", 0)
	h = Load(h.path)
	if h.Others(two, "Intro.mp3") || !h.Others(one, "Intro.mp3") {
		t.Error("now it belongs to the second one")
	}
}

func TestHeights(t *testing.T) {
	h := Load(filepath.Join(t.TempDir(), "history.jsonl"))
	clip := []string{"youtube clip"}
	for _, want := range []int{480, 1080, 0} {
		if err := h.Add(clip, "Clip.mp4", want); err != nil {
			t.Fatal(err)
		}
		if got := Load(h.path).Height(clip, "Clip.mp4"); got != want {
			t.Errorf("saved with %d, but it says %d", want, got)
		}
	}
	if got := Load(h.path).Files(clip); len(got) != 1 {
		t.Errorf("it is still one file: %q", got)
	}
}

func TestFolders(t *testing.T) {
	h := Load(filepath.Join(t.TempDir(), "history.jsonl"))
	ana, bia := []string{"youtubetab ana"}, []string{"youtubetab bia"}
	dir := filepath.Join("music", "Favoritas")
	for range 2 {
		if err := h.Keep(ana, dir); err != nil {
			t.Fatal(err)
		}
	}
	if n := bytes.Count(must(os.ReadFile(h.path)), []byte("\n")); n != 1 {
		t.Errorf("one folder takes %d lines", n)
	}
	h = Load(h.path)
	if got := h.Folders(ana); !slices.Equal(got, []string{dir}) || h.Folders(bia) != nil {
		t.Errorf("got %q", got)
	}
	if h.Taken(ana, dir) || !h.Taken(bia, dir) || !h.Taken(bia, filepath.Join("music", "favoritas")) || h.Taken(bia, "elsewhere") || h.Taken(nil, dir) {
		t.Error("the folder belongs to the first playlist")
	}
	var none *History
	if none.Keep(ana, dir) != nil || none.Folders(ana) != nil || none.Taken(ana, dir) || none.Others(ana, "x") || none.Height(ana, "x") != 0 {
		t.Error("without a list there is nothing to remember")
	}
}
