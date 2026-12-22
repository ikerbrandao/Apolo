package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "deep", "config.json")
	s := Load(file, dir)
	if s.Audio != "mp3" || s.Dir != dir || s.Video {
		t.Errorf("defaults are %+v", s)
	}
	s.Audio, s.Height = "flac", 720
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if got := Load(file, "/other"); got.Audio != "flac" || got.Height != 720 || got.Dir != dir {
		t.Errorf("got %+v", got)
	}
}

func TestDamagedFileMeansDefaults(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.json")
	for _, text := range []string{"{", `{"audio":"exe","folder":"relative"}`} {
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if s := Load(file, dir); s.Audio != "mp3" || s.Dir != dir {
			t.Errorf("%s: got %+v", text, s)
		}
	}
}
