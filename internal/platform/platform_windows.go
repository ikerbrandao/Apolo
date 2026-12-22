package platform

import (
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func known(id string) string {
	folder := map[string]*windows.KNOWNFOLDERID{
		"music":     windows.FOLDERID_Music,
		"downloads": windows.FOLDERID_Downloads,
		"videos":    windows.FOLDERID_Videos,
		"desktop":   windows.FOLDERID_Desktop,
	}[id]
	p, err := windows.KnownFolderPath(folder, windows.KF_FLAG_DONT_VERIFY)
	if err != nil {
		return ""
	}
	return p
}

func drives() []Place {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var out []Place
	for i := range 26 {
		if mask&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		p, _ := windows.UTF16PtrFromString(root)
		if t := windows.GetDriveType(p); t == windows.DRIVE_FIXED || t == windows.DRIVE_REMOVABLE || t == windows.DRIVE_REMOTE {
			out = append(out, Place{"", root})
		}
	}
	return out
}

func systemLanguage() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(langs) == 0 {
		return ""
	}
	return langs[0]
}

// Hidden tells whether the system hides a folder from the user.
func Hidden(path string) bool {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attr, err := windows.GetFileAttributes(p)
	return err == nil && attr&(windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_SYSTEM) != 0
}

// Open shows a folder in the file manager. When file is set, it is selected.
func Open(dir, file string) error {
	explorer := os.Getenv("SystemRoot") + `\explorer.exe`
	if file != "" {
		cmd := exec.Command(explorer)
		// Explorer does not follow the usual quoting rules.
		cmd.SysProcAttr = &windows.SysProcAttr{CmdLine: `explorer.exe /select,"` + file + `"`}
		return cmd.Start()
	}
	return exec.Command(explorer, dir).Start()
}

// PlainGlyphs is true in the old Windows console, whose fonts miss most
// symbols.
func PlainGlyphs() bool {
	return os.Getenv("WT_SESSION") == "" && os.Getenv("TERM_PROGRAM") == "" && os.Getenv("TERM") == ""
}

func firefoxDirs() []string {
	return []string{
		filepath.Join(os.Getenv("APPDATA"), "Mozilla", "Firefox"),
		// The one from the Microsoft Store has its own place.
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", "Mozilla.Firefox_n80bbvh6b1yt2", "LocalCache", "Roaming", "Mozilla", "Firefox"),
	}
}
