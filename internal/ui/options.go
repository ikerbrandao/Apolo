package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/platform"
)

// The rows of the options screen.
const (
	rowKind = iota
	rowFormat
	rowLyrics // of music
	rowName   // of a single song
	rowFolder
	rowTracks // of a playlist
	rowGo
)

// has tells whether a row of the options is there.
func (m *Model) has(row int) bool {
	switch row {
	case rowLyrics:
		return !m.Settings.Video
	case rowName:
		return !m.media.List && !m.Settings.Video
	case rowTracks:
		return m.media.List
	}
	return true
}

var formats = []string{engine.MP3, engine.M4A, engine.Opus, engine.FLAC}

func (m *Model) openOptions() {
	m.scr = options
	m.row = rowGo // enter alone repeats the choices of last time
	m.cur = 0
	m.picks = make([]bool, len(m.media.Tracks))
	for i := range m.picks {
		m.picks[i] = true
	}
	m.shelf, m.decided = shelf{}, false
	m.stock()
}

// heights are the video sizes on offer. Zero is the best one.
func (m *Model) heights() []int {
	out := []int{0}
	for _, h := range []int{1080, 720, 480, 360} {
		if m.media.List || len(m.media.Heights) == 0 {
			if h >= 480 {
				out = append(out, h)
			}
		} else if h < m.media.Heights[0] {
			out = append(out, h)
		}
	}
	return out
}

// height is the remembered size, or the best one if this video is smaller.
func (m *Model) height() int {
	for _, h := range m.heights() {
		if h == m.Settings.Height {
			return h
		}
	}
	return 0
}

func (m *Model) picked() []int {
	var out []int
	for i, on := range m.picks {
		if on {
			out = append(out, i)
		}
	}
	return out
}

func (m *Model) keyOptions(k tea.KeyPressMsg) tea.Cmd {
	step := func(by int) {
		for ok := false; !ok; ok = m.has(m.row) {
			m.row = (m.row + by + rowGo + 1) % (rowGo + 1)
		}
	}
	switch k.String() {
	case "esc":
		m.goHome()
		return m.tick()
	case "up", "shift+tab":
		step(-1)
	case "down", "tab":
		step(1)
	case "left":
		m.change(-1)
	case "right":
		if m.row == rowName || m.row == rowFolder || m.row == rowTracks {
			m.enterRow()
			return nil
		}
		m.change(1)
	case "o":
		if m.shelf.owned > 0 {
			m.showFolder()
		}
	case "enter", "space":
		switch m.row {
		case rowGo:
			if len(m.picked()) == 0 {
				m.showFolder()
				return nil
			}
			return m.begin(m.picked())
		case rowName, rowFolder, rowTracks:
			m.enterRow()
		default:
			step(1)
		}
	}
	return nil
}

func (m *Model) enterRow() {
	switch m.row {
	case rowName:
		m.openTags(0)
	case rowTracks:
		m.scr = tracks
	case rowFolder:
		m.fold.open(m.Settings.Dir)
		m.scr = folders
	}
}

func (m *Model) change(by int) {
	s := m.Settings
	switch m.row {
	case rowKind:
		s.Video = !s.Video
	case rowFormat:
		if s.Video {
			s.Height = cycle(m.heights(), m.height(), by)
		} else {
			s.Audio = cycle(formats, s.Audio, by)
		}
	case rowLyrics:
		s.Lyrics = !s.Lyrics
	}
}

// cycle returns the neighbor of a value in a list that has no ends.
func cycle[T comparable](all []T, now T, by int) T {
	for i, v := range all {
		if v == now {
			return all[(i+by+len(all))%len(all)]
		}
	}
	return all[0]
}

// heading is the title of the song or playlist.
func (m *Model) heading(w, rows int) []string {
	title, artist := m.media.Title, m.media.Artist
	if !m.media.List && !m.Settings.Video {
		title, artist = m.media.Tracks[0].Title, m.media.Tracks[0].Artist
	}
	if title == "" {
		title = m.tx.Untitled
	}
	var out []string
	for _, s := range wrap(title, w, rows) {
		out = append(out, strong(m.th.text, s))
	}
	about := clock(m.media.Length())
	if m.media.List {
		about = m.tx.Count(len(m.media.Tracks))
		if d := m.media.Length(); d > 0 {
			about += ", " + span(d)
		}
	}
	if artist != "" {
		about = strings.TrimSuffix(fit(artist, w-width(about)-2)+"  "+about, "  ")
	}
	return append(out, paint(m.th.muted, fit(about, w)))
}

func (m *Model) viewOptions(l layout) (body, foot []string, pics []tea.Image) {
	th, tx, s := m.th, m.tx, m.Settings
	w := l.main
	right := append(m.heading(w, 2), "")

	names := []string{tx.Kind, tx.Format, tx.Lyrics, tx.Name, tx.Folder, tx.Tracks}
	if s.Video {
		names[1] = tx.Quality
	}
	col := 0
	for _, n := range names {
		col = max(col, width(n))
	}
	line := func(row int, value string) {
		lead := "  " + paint(th.muted, pad(names[row], col))
		if m.row == row {
			lead = paint(th.gold, "› ") + strong(th.text, pad(names[row], col))
		}
		right = append(right, lead+"  "+value)
	}
	room := w - col - 4
	// These lines go first when the window is too low for all of them.
	var minor []int
	extra := func(s string) {
		minor = append(minor, len(right))
		right = append(right, s)
	}

	line(rowKind, m.segments(rowKind, []string{tx.Music, tx.Video}, map[bool]int{false: 0, true: 1}[s.Video], func(i int) {
		s.Video = i == 1
	}))
	var labels []string
	on, about := 0, tx.About[s.Audio]
	if s.Video {
		about = tx.AboutVideo
		for i, h := range m.heights() {
			label := strconv.Itoa(h) + "p"
			if h == 0 {
				label = tx.Best
				if !m.media.List && len(m.media.Heights) > 0 {
					label = strconv.Itoa(m.media.Heights[0]) + "p"
				}
			}
			if h == m.height() {
				on = i
			}
			labels = append(labels, label)
		}
	} else {
		for i, f := range formats {
			label := strings.ToUpper(f)
			if f == engine.Opus {
				label = "Opus"
			}
			if f == s.Audio {
				on = i
			}
			labels = append(labels, label)
		}
	}
	line(rowFormat, m.segments(rowFormat, labels, on, func(i int) {
		if s.Video {
			s.Height = m.heights()[i]
		} else {
			s.Audio = formats[i]
		}
	}))
	enter := func(row int, s string) string {
		return m.click(s, func() tea.Cmd {
			m.row = row
			return m.keyOptions(named("enter"))
		})
	}
	extra(strings.Repeat(" ", col+5) + paint(th.faint, fit(about, room-1)))
	if m.has(rowLyrics) {
		answer := m.segments(rowLyrics, []string{tx.No, tx.Yes}, map[bool]int{false: 0, true: 1}[s.Lyrics], func(i int) {
			s.Lyrics = i == 1
		})
		line(rowLyrics, answer+" "+paint(th.faint, fit(tx.AboutLyrics, room-width(answer)-1)))
	}
	extra("")
	if m.has(rowName) {
		line(rowName, " "+enter(rowName, paint(th.text, fit(m.media.Tracks[0].String(), room-1))))
	}
	line(rowFolder, " "+enter(rowFolder, paint(th.text, fitPath(platform.Tidy(m.dir()), room-1))))
	if m.has(rowTracks) {
		line(rowTracks, " "+enter(rowTracks, paint(th.text, tx.Picked(len(m.picked()), len(m.picks)))))
	}
	if n := m.shelf.owned; n > 0 {
		right = append(right, strings.Repeat(" ", col+5)+paint(th.good, m.gl.check)+" "+paint(th.muted, fit(tx.Owned(n, len(m.picks)), room-3)))
	}
	if m.media.Hidden > 0 {
		extra(strings.Repeat(" ", col+5) + paint(th.faint, fit(tx.Hidden(m.media.Hidden), room-1)))
	}

	button := tx.Download(len(m.picked()), s.Video)
	switch {
	case len(m.picked()) == 0:
		button = tx.OpenFolder
	case !m.media.List && m.owns(0):
		button = tx.Again
	}
	extra("")
	for i := len(minor) - 1; i >= 0 && len(right)+4 > m.h; i-- {
		right = slices.Delete(right, minor[i], minor[i]+1)
	}
	if m.row == rowGo {
		right = append(right, enter(rowGo, pill(th.onGold, th.gold, button)))
	} else {
		right = append(right, enter(rowGo, " "+paint(th.gold, button)+" "))
	}

	left, pics := m.artwork(l)
	body = right
	if l.art > 0 {
		body = beside(left, right, l.art, l.gap)
	}

	next, change, show := tx.Keys.Next, tx.Keys.Change, ""
	if m.shelf.owned > 0 {
		show = tx.Keys.OpenFolder
	}
	switch m.row {
	case rowGo:
		next, change = tx.Keys.Download, ""
		if len(m.picked()) == 0 {
			next, show = show, ""
		}
	case rowName:
		next, change = tx.Keys.Fix, ""
	case rowFolder:
		next, change = tx.Keys.Edit, ""
	case rowTracks:
		next, change = tx.Keys.Choose, ""
	}
	return body, m.hints(l, "enter", next, "↑↓", tx.Keys.Move, "←→", change, "o", show, "esc", tx.Keys.Back), pics
}

// segments shows all values of a setting with the chosen one lit. A click
// chooses another one.
func (m *Model) segments(row int, labels []string, on int, set func(int)) string {
	var b strings.Builder
	for i, s := range labels {
		switch {
		case i == on && m.row == row:
			s = pill(m.th.onGold, m.th.gold, s)
		case i == on:
			s = " " + strong(m.th.gold, s) + " "
		default:
			s = " " + paint(m.th.faint, s) + " "
		}
		b.WriteString(m.click(s, func() tea.Cmd {
			m.row = row
			set(i)
			return nil
		}))
	}
	return b.String()
}

// fitPath shortens a path in the middle, because both ends matter.
func fitPath(p string, n int) string {
	if width(p) <= n {
		return p
	}
	if n < 8 {
		return fit(p, n)
	}
	r := []rune(p)
	tail := n * 2 / 3
	return string(r[:n-tail-1]) + "…" + fit(string(r[len(r)-min(tail, len(r)):]), tail)
}

// clock formats a duration as 3:45 or 1:02:03.
func clock(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	s := int(d.Round(time.Second).Seconds())
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// span formats a longer duration as 45 s, 12 min or 1 h 20 min.
func span(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	switch {
	case s < 60:
		return fmt.Sprintf("%d s", max(1, s))
	case s < 3600:
		return fmt.Sprintf("%d min", (s+30)/60)
	case s/60%60 == 0:
		return fmt.Sprintf("%d h", s/3600)
	}
	return fmt.Sprintf("%d h %d min", s/3600, s/60%60)
}

func percent(p float64) string { return strconv.Itoa(int(p*100)) + "%" }

// size formats bytes as megabytes, the unit people know from songs.
func size(n int64) string {
	mb := float64(n) / 1e6
	if mb >= 1000 {
		return fmt.Sprintf("%.1f GB", mb/1000)
	}
	return fmt.Sprintf("%.1f MB", mb)
}
