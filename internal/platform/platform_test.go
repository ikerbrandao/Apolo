package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFolderName(t *testing.T) {
	for in, want := range map[string]string{
		"Quiet Classics":     "Quiet Classics",
		`AC/DC: "Live" <1>?`: "AC DC Live 1",
		"Ends with dots...":  "Ends with dots",
		"..":                 "Playlist",
		"":                   "Playlist",
		"con":                "_con",
		"NUL.txt":            "_NUL.txt",
		"COM1":               "_COM1",
		"Coração 音楽":         "Coração 音楽",

		strings.Repeat("a", 90): strings.Repeat("a", 80),
		strings.Repeat("🎵", 80): strings.Repeat("🎵", 50), // 200 bytes
	} {
		if got := FolderName(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

// Everyone can write to the folder for temporary files, so programs from there
// must not be used.
func TestNobodyIsHome(t *testing.T) {
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(name, "")
	}
	for _, path := range []string{ConfigFile(), HistoryFile(), ToolsDir()} {
		if path != "" {
			t.Errorf("got %q", path)
		}
	}
	if runtime.GOOS == "linux" {
		t.Setenv("HOME", "/home/someone")
		if got := ToolsDir(); got != filepath.Join("/home/someone", ".cache", "David", "tools") {
			t.Errorf("got %q", got)
		}
	}
}

// Up to version 1.6 the program had another name, and its folders too.
func TestMoveIn(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "APPDATA", "LOCALAPPDATA"} {
		dir := filepath.Join(home, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv(name, dir)
	}
	config, _ := os.UserConfigDir()
	cache, _ := os.UserCacheDir()
	write := func(text string, path ...string) {
		t.Helper()
		file := filepath.Join(path...)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(file string) string {
		data, _ := os.ReadFile(file)
		return string(data)
	}
	write("settings", config, "Apolo", "config.json")
	write("songs", config, "Apolo", "history.jsonl")
	write("ffmpeg", cache, "Apolo", "tools", "ffmpeg")

	// Until they have moved, everything is used where it is.
	for i := range 2 {
		if got := read(ConfigFile()) + read(HistoryFile()) + read(filepath.Join(ToolsDir(), "ffmpeg")); got != "settingssongsffmpeg" {
			t.Errorf("%d: found %q", i, got)
		}
		MoveIn()
	}
	if ConfigFile() != filepath.Join(config, "David", "config.json") || ToolsDir() != filepath.Join(cache, "David", "tools") {
		t.Errorf("still at %s and %s", ConfigFile(), ToolsDir())
	}

	// What David has is never replaced.
	write("old", config, "Apolo", "config.json")
	MoveIn()
	if got := read(ConfigFile()); got != "settings" {
		t.Errorf("the settings are %q now", got)
	}
}

func TestEnv(t *testing.T) {
	t.Setenv("DAVID_LANG", "")
	t.Setenv("APOLO_LANG", "pt")
	if got := Language(); got != "pt" {
		t.Errorf("the old name is forgotten: %q", got)
	}
	t.Setenv("DAVID_LANG", "en")
	if got := Language(); got != "en" {
		t.Errorf("got %q", got)
	}
}
