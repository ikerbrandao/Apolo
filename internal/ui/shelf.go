package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// shelf is what the folder of the download already holds, in the chosen format.
type shelf struct {
	what  string   // the folder and the format it is about
	files []string // by track, empty for the missing ones
	owned int      // how many are there
}

// stock looks into the folder when something about the download has changed.
// Tracks that are there already are left out, until the user decides about
// them.
func (m *Model) stock() {
	kinds := []string{"." + m.Settings.Audio}
	if m.Settings.Video {
		kinds = []string{".mp4", ".mkv", ".webm"}
	}
	what := kinds[0] + " " + m.dir()
	if m.shelf.what == what {
		return
	}
	s := shelf{what: what, files: make([]string, len(m.media.Tracks))}
	there, numbered, named := map[string]bool{}, map[int][]string{}, map[string]string{}
	entries, _ := os.ReadDir(m.dir())
	for _, e := range entries {
		file := e.Name()
		name := file[:len(file)-len(filepath.Ext(file))]
		for _, kind := range kinds {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(file), kind) {
				continue
			}
			there[file] = true
			if at := reNumber.FindStringSubmatch(name); at != nil && m.media.List {
				n, _ := strconv.Atoi(at[1])
				numbered[n] = append(numbered[n], file)
				name = name[len(at[0]):]
			}
			named[plain(name)] = file
		}
	}
	for i := range s.files {
		s.files[i] = m.fileOf(i, there, numbered, named)
		if s.files[i] != "" {
			s.owned++
		}
	}
	m.shelf = s
	if m.media.List && !m.decided {
		for i, file := range s.files {
			m.picks[i] = file == ""
		}
	}
}

// restock keeps the shelf right after a key or a click.
func (m *Model) restock() {
	if m.scr == options || m.scr == tracks {
		m.stock()
	}
}

var reNumber = regexp.MustCompile(`^(\d+) - `)

// fileOf finds the file of a track, first in the list of downloads. The first
// versions of Apolo did not keep one, so names count as well.
func (m *Model) fileOf(i int, there map[string]bool, numbered map[int][]string, named map[string]string) string {
	t := m.media.Tracks[i]
	for _, file := range m.History.Files(t.IDs) {
		if there[file] {
			return file
		}
	}
	names := []string{t.String(), t.Site}
	if m.Settings.Video {
		names = []string{m.label(i)}
	} else if !m.media.List {
		names = append(names, m.media.Artist+" - "+m.media.Title)
	}
	for _, name := range names {
		if name = plain(name); name != "" && named[name] != "" {
			return named[name]
		}
	}
	// yt-dlp may have found out more about it than the playlist told.
	if title := plain(t.Title); m.media.List && len(title) > 3 {
		for _, file := range numbered[i+1] {
			if strings.Contains(plain(file), title) {
				return file
			}
		}
	}
	return ""
}

// plain keeps the letters and digits of a name, because the rest changes on the
// way into a file name.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// owns tells whether a track is in the folder already.
func (m *Model) owns(i int) bool { return i < len(m.shelf.files) && m.shelf.files[i] != "" }

// showFolder opens the folder of the download, with the song selected if there
// is only one.
func (m *Model) showFolder() {
	file := ""
	if !m.media.List && m.owns(0) {
		file = filepath.Join(m.dir(), m.shelf.files[0])
	}
	_ = m.open(m.dir(), file)
}
