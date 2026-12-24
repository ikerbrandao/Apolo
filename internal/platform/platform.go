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

// The functions below return nothing when the system does not name the folders
// of the user. The one for temporary files is no replacement: everyone can write
// to it, and Apolo would run the programs that somebody left there.

// ConfigFile is where the settings live.
func ConfigFile() string { return config("config.json") }

// HistoryFile is the list of downloaded songs.
func HistoryFile() string { return config("history.jsonl") }

func config(name string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Apolo", name)
}

// ToolsDir is where yt-dlp and friends live. They are large and can be
// downloaded again, so they stay out of folders that get synchronized.
func ToolsDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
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
	// Most systems stop at 255 bytes, and an emoji has four of them.
	for r := []rune(name); len(r) > 80 || len(name) > 200; name = string(r) {
		r = r[:len(r)-1]
	}
	name = strings.Trim(name, ". ")
	switch {
	case name == "":
		return "Playlist"
	case Reserved(name):
		return "_" + name
	}
	return name
}

// Reserved tells whether Windows keeps a name for a device, with any extension.
func Reserved(name string) bool {
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	switch base = strings.TrimSpace(base); base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(base) == 4 && (base[:3] == "COM" || base[:3] == "LPT") && base[3] >= '0' && base[3] <= '9'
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
