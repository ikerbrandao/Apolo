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
		library := platform.Library()
		if m.Settings.Video {
			library = platform.VideoLibrary()
		}
		m.fold.open(*m.folder(), library)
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
	right, fits := m.optionRows(l.main, true)
	if !fits {
		right, _ = m.optionRows(l.main, false)
	}
	left, pics := m.artwork(l)
	body = right
	if l.art > 0 {
		body = beside(left, right, l.art, l.gap)
	}

	tx := m.tx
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

// optionRows is everything that can be set, in w cells. It tells whether the
// window is high enough for it.
func (m *Model) optionRows(w int, tall bool) (right []string, fits bool) {
	th, tx, s := m.th, m.tx, m.Settings
	right = append(m.heading(w, 2), "")

	names := []string{tx.Kind, tx.Format, tx.Lyrics, tx.Name, tx.Folder, tx.Tracks}
	col := width(tx.Quality) // counts for songs too, or everything would move
	for _, n := range names {
		col = max(col, width(n))
	}
	if s.Video {
		names[1] = tx.Quality
	}
	indent := strings.Repeat(" ", col+4)
	// The name of a row is next to the middle line of its value.
	line := func(row int, value ...string) {
		lead := "  " + paint(th.muted, pad(names[row], col))
		if m.row == row {
			lead = paint(th.gold, "› ") + strong(th.text, pad(names[row], col))
		}
		for i, v := range value {
			if i == len(value)/2 {
				right = append(right, lead+"  "+v)
			} else {
				right = append(right, indent+v)
			}
		}
	}
	room := w - col - 4
	// Plain values begin where those in a frame do.
	const in = 2
	text := func(row int, s string) { line(row, strings.Repeat(" ", in)+s) }
	note := func(s string) string { return indent + strings.Repeat(" ", in) + s }
	choose := func(row int, labels []string, on int, set func(i int)) []string {
		return m.choices(labels, on, m.row == row, tall, room, func(i int) tea.Cmd {
			m.row = row
			set(i)
			return nil
		})
	}
	second := map[bool]int{true: 1}
	// These lines go first when the window is too low for all of them.
	var minor []int
	extra := func(s string) {
		minor = append(minor, len(right))
		right = append(right, s)
	}

	line(rowKind, choose(rowKind, []string{tx.Music, tx.Video}, second[s.Video], func(i int) { s.Video = i == 1 })...)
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
	line(rowFormat, choose(rowFormat, labels, on, func(i int) {
		if s.Video {
			s.Height = m.heights()[i]
		} else {
			s.Audio = formats[i]
		}
	})...)
	enter := func(row int, s string) string {
		return m.click(s, func() tea.Cmd {
			m.row = row
			return m.keyOptions(named("enter"))
		})
	}
	extra(note(paint(th.faint, fit(about, room-in))))
	if m.has(rowLyrics) {
		answer := choose(rowLyrics, []string{tx.No, tx.Yes}, second[s.Lyrics], func(i int) { s.Lyrics = i == 1 })
		at := len(answer) / 2
		answer[at] += "  " + paint(th.faint, fit(tx.AboutLyrics, room-width(answer[at])-2))
		line(rowLyrics, answer...)
	}
	extra("")
	if m.has(rowName) {
		text(rowName, enter(rowName, paint(th.text, fit(m.media.Tracks[0].String(), room-in))))
	}
	text(rowFolder, enter(rowFolder, paint(th.text, fitPath(platform.Tidy(m.dir()), room-in))))
	if m.has(rowTracks) {
		text(rowTracks, enter(rowTracks, paint(th.text, tx.Picked(len(m.picked()), len(m.picks)))))
	}
	if n := m.shelf.owned; n > 0 {
		right = append(right, note(paint(th.good, m.gl.check)+" "+paint(th.muted, fit(tx.Owned(n, len(m.picks)), room-in-2))))
	}
	if m.media.Hidden > 0 {
		extra(note(paint(th.faint, fit(tx.Hidden(m.media.Hidden), room-in))))
	}

	button := tx.Download(len(m.picked()), s.Video)
	switch {
	case len(m.picked()) == 0:
		button = tx.OpenFolder
	case !m.media.List && m.owns(0):
		button = tx.Again
	}
	extra("")
	const rest = 4 // the button, the hints and the space around them
	for i := len(minor) - 1; i >= 0 && len(right)+rest > m.h; i-- {
		right = slices.Delete(right, minor[i], minor[i]+1)
	}
	fits = len(right)+rest <= m.h
	if m.row == rowGo {
		right = append(right, enter(rowGo, pill(th.onGold, th.gold, button)))
	} else {
		right = append(right, enter(rowGo, " "+paint(th.gold, button)+" "))
	}
	return right, fits
}

// choices shows all values of a setting in a golden frame, so that nobody takes
// them for an explanation. The one in force is lit, and a click chooses another
// one. Where a frame does not fit, only its upright lines stay, or nothing.
func (m *Model) choices(labels []string, on int, active, tall bool, room int, pick func(int) tea.Cmd) []string {
	th, g := m.th, m.gl
	edge := th.frame
	if active {
		edge = th.gold
	}
	all := 1
	for _, s := range labels {
		all += width(s) + 3
	}
	bars := all <= room
	line := func(left, between, right string, cell func(i int, s string) string) string {
		var b strings.Builder
		for i, s := range labels {
			if bars {
				b.WriteString(paint(edge, left))
			}
			b.WriteString(m.click(cell(i, s), func() tea.Cmd { return pick(i) }))
			left = between
		}
		if bars {
			b.WriteString(paint(edge, right))
		}
		return b.String()
	}
	rule := func(_ int, s string) string { return paint(edge, strings.Repeat(g.h, width(s)+2)) }
	middle := line(g.v, g.v, g.v, func(i int, s string) string {
		switch {
		case i == on && active:
			return pill(th.onGold, th.gold, s)
		case i == on:
			return pill(th.gold, th.chosen, s)
		}
		return " " + paint(th.muted, s) + " "
	})
	if !tall || !bars {
		return []string{middle}
	}
	return []string{line(g.tl, "┬", g.tr, rule), middle, line(g.bl, "┴", g.br, rule)}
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
