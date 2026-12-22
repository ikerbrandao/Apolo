// Package platform holds the few things that differ between systems.
package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// Place is a folder that people know by name.
type Place struct {
	ID   string // "music", "downloads", "videos", "desktop" or "" for a drive
	Path string
}

// Places returns the well-known folders that exist on this computer.
func Places() []Place {
	var out []Place
	for _, id := range []string{"music", "downloads", "videos", "desktop"} {
		if p := known(id); p != "" {
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				out = append(out, Place{id, p})
			}
		}
	}
	return append(out, drives()...)
}

// Library is the folder for songs until the user picks another one.
func Library() string { return library("music", "Music") }

// VideoLibrary is the same for videos.
func VideoLibrary() string { return library("videos", "Videos") }

func library(id, name string) string {
	dir := known(id)
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, name)
	}
	return filepath.Join(dir, "Apolo")
}

// ConfigFile is where the settings live.
func ConfigFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Apolo", "config.json")
}

// HistoryFile is the list of downloaded songs.
func HistoryFile() string { return filepath.Join(filepath.Dir(ConfigFile()), "history.jsonl") }

// ToolsDir is where yt-dlp and friends live. They are large and can be
// downloaded again, so they stay out of folders that get synchronized.
func ToolsDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Apolo", "tools")
}

// Language is the language of the system, such as "pt-BR", unless APOLO_LANG
// says otherwise.
func Language() string {
	if lang := os.Getenv("APOLO_LANG"); lang != "" {
		return lang
	}
	return systemLanguage()
}

// Tidy shortens a path for display by replacing the home folder with "~".
func Tidy(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if rel, err := filepath.Rel(home, path); err == nil && filepath.IsLocal(rel) {
		if rel == "." {
			return "~"
		}
		return "~" + string(filepath.Separator) + rel
	}
	return path
}

// FolderName makes a playlist title safe to use as the name of a folder on
// any system.
func FolderName(title string) string {
	name := strings.Map(func(r rune) rune {
		switch {
		case r < 0x20:
			return -1
		case strings.ContainsRune(`<>:"/\|?*`, r):
			return ' '
		}
		return r
	}, title)
	name = strings.Join(strings.Fields(name), " ")
	if r := []rune(name); len(r) > 80 {
		name = string(r[:80])
	}
	name = strings.Trim(name, ". ")
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	switch base = strings.TrimSpace(base); {
	case name == "":
		return "Playlist"
	case base == "CON", base == "PRN", base == "AUX", base == "NUL",
		len(base) == 4 && (base[:3] == "COM" || base[:3] == "LPT") && base[3] >= '0' && base[3] <= '9':
		return "_" + name
	}
	return name
}

// Firefox tells whether this computer has a Firefox that has been used. It is
// the one browser that lets other programs read its logins on every system.
func Firefox() bool {
	for _, dir := range firefoxDirs() {
		for _, profile := range []string{"*", filepath.Join("Profiles", "*")} {
			if found, _ := filepath.Glob(filepath.Join(dir, profile, "cookies.sqlite")); len(found) > 0 {
				return true
			}
		}
	}
	return false
}
