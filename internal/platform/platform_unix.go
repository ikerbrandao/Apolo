//go:build !windows

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func known(id string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	if runtime.GOOS != "darwin" {
		key := map[string]string{"music": "MUSIC", "downloads": "DOWNLOAD", "videos": "VIDEOS", "desktop": "DESKTOP"}[id]
		if out, err := exec.Command("xdg-user-dir", key).Output(); err == nil {
			// Folders that are not configured come back as the home folder.
			if p := strings.TrimSpace(string(out)); p != "" && filepath.Clean(p) != filepath.Clean(home) {
				return p
			}
		}
	}
	name := map[string]string{"music": "Music", "downloads": "Downloads", "videos": "Videos", "desktop": "Desktop"}[id]
	if runtime.GOOS == "darwin" && id == "videos" {
		name = "Movies"
	}
	return filepath.Join(home, name)
}

func drives() []Place {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []Place{{"", home}}
}

func systemLanguage() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

// Hidden tells whether the system hides a folder from the user.
func Hidden(string) bool { return false }

// Open shows a folder in the file manager. When file is set, it is selected
// where that is possible.
func Open(dir, file string) error {
	if runtime.GOOS == "darwin" {
		if file != "" {
			return exec.Command("open", "-R", file).Start()
		}
		return exec.Command("open", dir).Start()
	}
	return exec.Command("xdg-open", dir).Start()
}

// PlainGlyphs is true in terminals whose fonts miss most symbols.
func PlainGlyphs() bool { return os.Getenv("TERM") == "linux" }

func firefoxDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	if runtime.GOOS == "darwin" {
		return []string{filepath.Join(home, "Library", "Application Support", "Firefox")}
	}
	dirs := []string{
		filepath.Join(home, ".mozilla", "firefox"),
		filepath.Join(home, "snap", "firefox", "common", ".mozilla", "firefox"),
		filepath.Join(home, ".var", "app", "org.mozilla.firefox", ".mozilla", "firefox"),
		filepath.Join(home, ".var", "app", "org.mozilla.firefox", "config", "mozilla", "firefox"),
	}
	if config, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, filepath.Join(config, "mozilla", "firefox"))
	}
	return dirs
}
