package settings

import (
	"encoding/json"
	"fmt"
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

// Up to version 1.5 one yes was good for all sites.
func TestLoginFromBeforeSitesWereAsked(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.json")
	for text, want := range map[string]string{
		`{"login_from":"firefox"}`:                                  "[youtube.com]",
		`{"login_from":"firefox","login_sites":["soundcloud.com"]}`: "[soundcloud.com]",
		`{}`: "[]",
	} {
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(Load(file, dir, dir).Logins); got != want {
			t.Errorf("%s: got %s", text, got)
		}
	}
}

// Up to version 1.6 "not now" silenced the versions after it too.
func TestNotNowFromBeforeItWasAboutOneVersion(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.json")
	for text, want := range map[string]string{
		`{"update":{"found":"v1.4.6","later":"2027-01-01T00:00:00Z"}}`:                    "v1.4.6",
		`{"update":{"found":"v1.7.0","later":"2027-01-01T00:00:00Z","put_off":"v1.6.0"}}`: "v1.6.0",
		`{"update":{"later":"2027-01-01T00:00:00Z"}}`:                                     "",
		`{"update":{"found":"v1.4.6"}}`:                                                   "",
	} {
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := Load(file, dir, dir).Update.PutOff; got != want {
			t.Errorf("%s: got %q", text, got)
		}
	}
}

func TestHomeless(t *testing.T) {
	dir := t.TempDir()
	if s := Load(filepath.Join(dir, "none"), "Music", dir); !s.Homeless() {
		t.Error("there is no place for the songs")
	}
	if s := Load(filepath.Join(dir, "none"), dir, dir); s.Homeless() {
		t.Error("there is a place for everything")
	}
}
