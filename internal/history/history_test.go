package history

import (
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
		if err := h.Add(song, file); err != nil {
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
	if none.Add([]string{"x"}, "y") != nil || none.Files([]string{"x"}) != nil {
		t.Error("without a list there is nothing to remember")
	}
}

func must(data []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return data
}
