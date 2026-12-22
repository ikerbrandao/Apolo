package platform

import "testing"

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
	} {
		if got := FolderName(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestLanguage(t *testing.T) {
	for in, want := range map[string]string{"pt-BR": "pt", "pt_PT.UTF-8": "pt", "en-US": "en", "de-DE": "en"} {
		t.Setenv("APOLO_LANG", in)
		if got := Language(); got != want {
			t.Errorf("%s: got %s", in, got)
		}
	}
}
