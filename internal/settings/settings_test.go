package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "deep", "config.json")
	s := Load(file, dir, dir+"/videos")
	if s.Audio != "mp3" || s.Dir != dir || s.VideoDir != dir+"/videos" || s.Video {
		t.Errorf("defaults are %+v", s)
	}
	s.Audio, s.Height, s.Language = "flac", 720, "en"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if got := Load(file, "/other", "/other"); got.Audio != "flac" || got.Height != 720 || got.Language != "en" || got.Dir != dir || got.VideoDir != dir+"/videos" {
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
		if s := Load(file, dir, dir); s.Audio != "mp3" || s.Dir != dir || s.VideoDir != dir {
			t.Errorf("%s: got %+v", text, s)
		}
	}
}

// Videos went to the folder of the songs before they had their own.
func TestSettingsFromBeforeVideosHadAFolder(t *testing.T) {
	dir := t.TempDir()
	file, songs := filepath.Join(dir, "config.json"), filepath.Join(dir, "Songs")
	data, _ := json.Marshal(map[string]any{"video": true, "folder": songs})
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if s := Load(file, dir, filepath.Join(dir, "Videos")); s.Dir != songs || s.VideoDir != filepath.Join(dir, "Videos") {
		t.Errorf("got %+v", s)
	}
}
