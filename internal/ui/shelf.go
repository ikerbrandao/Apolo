package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/ikerbrandao/Apolo/internal/platform"
)

// shelf is what the folder of the download already holds, in the chosen format.
type shelf struct {
	what  string   // the folder and the format it is about
	files []string // by track, empty for the missing ones
	small []bool   // videos in a lower quality than the one asked for now
	owned int      // how many are there, and good enough

	numbers map[int]bool // the ones that files of a playlist begin with
	digits  int          // how long those are, 0 without any
}

// stock looks into the folder when something about the download has changed.
// Tracks that are there already are left out, until the user decides about
// them.
func (m *Model) stock() {
	if m.shelf.what == m.wanted() {
		return
	}
	m.shelf = m.survey()
	if m.media.List && !m.decided {
		for i := range m.picks {
			m.picks[i] = !m.owns(i)
		}
	}
}

// restock keeps the shelf right after a key or a click.
func (m *Model) restock() {
	if m.scr == options || m.scr == tracks {
		m.stock()
	}
}

func (m *Model) kinds() []string {
	if m.Settings.Video {
		return []string{".mp4", ".mkv", ".webm"}
	}
	return []string{"." + m.Settings.Audio}
}

// wanted names everything a shelf depends on.
func (m *Model) wanted() string {
	height := 0
	if m.Settings.Video {
		height = m.height()
	}
	return fmt.Sprint(m.kinds()[0], height, " ", m.dir())
}

// survey reads the folder.
func (m *Model) survey() shelf {
	s := shelf{
		what: m.wanted(), numbers: map[int]bool{},
		files: make([]string, len(m.media.Tracks)), small: make([]bool, len(m.media.Tracks)),
	}
	there, numbered, named := map[string]bool{}, map[int][]string{}, map[string][]string{}
	entries, _ := os.ReadDir(m.dir())
	for _, e := range entries {
		file := e.Name()
		ext := filepath.Ext(file)
		if e.IsDir() || !slices.Contains(m.kinds(), strings.ToLower(ext)) {
			continue
		}
		there[file] = true
		name := strings.TrimSuffix(file, ext)
		if at := reNumber.FindStringSubmatch(name); at != nil && m.media.List {
			n, _ := strconv.Atoi(at[1])
			numbered[n] = append(numbered[n], file)
			s.numbers[n] = true
			if d := len(at[1]); s.digits == 0 || d < s.digits {
				s.digits = d
			}
			name = name[len(at[0]):]
		}
		named[plain(name)] = append(named[plain(name)], file)
	}

	// What the list of downloads knows comes first. The first versions of Apolo
	// did not keep one, so names count as well, once for each file.
	claimed := map[string]bool{}
	for i, t := range m.media.Tracks {
		for _, file := range m.History.Files(t.IDs) {
			if there[file] {
				s.files[i], claimed[file] = file, true
				break
			}
		}
	}
	for i := range s.files {
		if s.files[i] != "" {
			continue
		}
		for _, file := range m.namesakes(i, numbered, named) {
			if !claimed[file] && !m.History.Others(m.media.Tracks[i].IDs, file) {
				s.files[i], claimed[file] = file, true
				break
			}
		}
	}

	for i, file := range s.files {
		if file == "" {
			continue
		}
		had, want := m.History.Height(m.media.Tracks[i].IDs, file), m.height()
		s.small[i] = m.Settings.Video && had > 0 && (want == 0 || want > had)
		if !s.small[i] {
			s.owned++
		}
	}
	return s
}

var reNumber = regexp.MustCompile(`^(\d+) - `)

// namesakes are the files that may be a track, going by their names.
func (m *Model) namesakes(i int, numbered map[int][]string, named map[string][]string) (files []string) {
	t := m.media.Tracks[i]
	names := []string{t.String(), t.Site}
	if m.Settings.Video {
		names = []string{m.label(i)}
	} else if !m.media.List {
		names = append(names, m.media.Artist+" - "+m.media.Title)
	}
	for _, name := range names {
		if name = plain(name); name != "" {
			files = append(files, named[name]...)
		}
	}
	// yt-dlp may have found out more about it than the playlist told.
	if title := plain(t.Title); m.media.List && len(title) > 3 {
		for _, file := range numbered[i+1] {
			if strings.Contains(plain(file), title) {
				files = append(files, file)
			}
		}
	}
	return files
}

// plain keeps the letters and digits of a name, because the rest changes on the
// way into a file name. The two signs do not, and C++ is not C.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '+' || r == '#' {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// owns tells whether a track is in the folder already, as good as it is wanted.
func (m *Model) owns(i int) bool {
	return i < len(m.shelf.files) && m.shelf.files[i] != "" && !m.shelf.small[i]
}

// prefixes is what the names of tracks of a playlist begin with. The number is
// the place in the playlist for as long as that only grows at its end. When
// songs come in elsewhere, the places of all others change but their files do
// not, so the new ones go on after the largest number.
func (m *Model) prefixes(picks []int) map[int]string {
	if !m.media.List {
		return nil
	}
	s, out := &m.shelf, map[int]string{}
	last, moved := 0, false
	for n := range s.numbers {
		last = max(last, n)
	}
	for i, file := range s.files {
		at := reNumber.FindStringSubmatch(file)
		switch {
		case file == "":
			moved = moved || s.numbers[i+1]
		case at != nil:
			n, _ := strconv.Atoi(at[1])
			moved = moved || n != i+1
			out[i] = at[0] // downloaded again, it stays where it is
		default:
			out[i] = ""
		}
	}
	digits := s.digits
	if digits == 0 {
		digits = m.media.Digits()
	}
	for _, i := range picks {
		if _, ok := out[i]; ok {
			continue
		}
		n := i + 1
		if moved {
			last++
			n = last
		}
		out[i] = fmt.Sprintf("%0*d - ", digits, n)
	}
	return out
}

// prefix is what the name of one track begins with, next to the chosen ones.
func (m *Model) prefix(i int) string {
	picks := m.picked()
	if !slices.Contains(picks, i) {
		picks = append(picks, i)
	}
	return m.prefixes(picks)[i]
}

// dir is the folder the files will go to. Playlists get their own, and keep it
// when they or others are renamed.
func (m *Model) dir() string {
	library := *m.folder()
	if m.media == nil || !m.media.List {
		return library
	}
	for _, dir := range m.History.Folders(m.media.IDs) {
		if filepath.Dir(dir) == filepath.Clean(library) {
			return dir
		}
	}
	title := platform.FolderName(m.media.Title)
	name := title
	if m.media.Artist != "" {
		name = platform.FolderName(m.media.Title + " (" + m.media.Artist + ")")
	}
	for n := 1; ; n++ {
		dir := filepath.Join(library, title)
		if !m.History.Taken(m.media.IDs, dir) {
			return dir
		}
		title = name
		if n > 1 {
			title = fmt.Sprintf("%s (%d)", name, n)
		}
	}
}

// showFolder opens the folder of the download, with the song selected if there
// is only one.
func (m *Model) showFolder() {
	file := ""
	if !m.media.List && m.owns(0) {
		file = filepath.Join(m.dir(), m.shelf.files[0])
	}
	_ = m.open(m.dir(), file)
}
