package platform

import (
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
		if got := ToolsDir(); got != filepath.Join("/home/someone", ".cache", "Apolo", "tools") {
			t.Errorf("got %q", got)
		}
	}
}
