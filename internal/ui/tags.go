package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

// editor corrects the title, the artist and the album of a song.
type editor struct {
	track  int
	back   screen // where it was opened
	fields [3]field
	at     int // the one being edited
}

func (m *Model) openTags(i int) {
	t := m.media.Tracks[i]
	m.edit = editor{track: i, back: m.scr}
	for n, s := range []string{t.Title, t.Artist, t.Album} {
		m.edit.fields[n].set(s)
	}
	m.scr = tagging
}

// corrected is the track as it would be saved now.
func (m *Model) corrected() engine.Track {
	t, f := m.media.Tracks[m.edit.track], &m.edit.fields
	t.Correct(engine.Tags{Title: f[0].value(), Artist: f[1].value(), Album: f[2].value()})
	return t
}

func (m *Model) keyTags(k tea.KeyPressMsg) tea.Cmd {
	e := &m.edit
	switch k.String() {
	case "esc":
		m.scr = e.back
	case "enter":
		m.media.Tracks[e.track] = m.corrected()
		m.shelf = shelf{} // there may be a file with the new name
		m.scr, m.row = e.back, rowGo
	case "tab", "down":
		e.at = (e.at + 1) % len(e.fields)
	case "shift+tab", "up":
		e.at = (e.at + len(e.fields) - 1) % len(e.fields)
	case "ctrl+v":
		msg, _ := readClipboard().(clipMsg)
		return m.paste(string(msg))
	default:
		e.fields[e.at].key(k)
	}
	return nil
}

// touch continues in the field that was clicked.
func (e *editor) touch(f *field) {
	for i := range e.fields {
		if f == &e.fields[i] {
			e.at = i
		}
	}
}

func (m *Model) viewTags(l layout) (body, foot []string, pics []tea.Image) {
	th, tx, e := m.th, m.tx, &m.edit
	w, now := l.main, m.corrected()
	album := tx.Optional
	if m.media.List {
		album = tx.IfKnown // not even yt-dlp knows it yet
	}
	hints := [3]string{now.Title, tx.NoArtist, album}

	col := 0
	for _, s := range append([]string{tx.File, tx.OnSite}, tx.TagNames[:]...) {
		col = max(col, width(s))
	}
	room := w - col - 4
	right := []string{strong(th.text, tx.FixTags), ""}
	for i := range e.fields {
		f, on := &e.fields[i], i == e.at
		lead, edge := "  "+paint(th.muted, pad(tx.TagNames[i], col)), th.border
		if on {
			lead, edge = paint(th.gold, "› ")+strong(th.text, pad(tx.TagNames[i], col)), th.gold
		}
		right = append(right, lead+"  "+m.mark(pad(f.view(th, room, hints[i], on), room), zone{text: f}))
		if m.h >= 18 {
			right = append(right, strings.Repeat(" ", col+4)+paint(edge, strings.Repeat(m.gl.h, room)))
		}
	}
	about := func(name string, lines ...string) {
		for _, s := range lines {
			right = append(right, "  "+paint(th.faint, pad(name, col))+"  "+paint(th.muted, s))
			name = ""
		}
	}
	number := ""
	if m.media.List {
		number = m.media.Number(e.track)
	}
	file := number + now.File()
	ext := "." + m.Settings.Audio
	right = append(right, "")
	about(tx.File, fit(file, room-width(ext))+ext)
	about(tx.OnSite, wrap(now.Site, room, 2)...)

	left, pics := m.artwork(l)
	body = right
	if l.art > 0 {
		body = beside(left, right, l.art, l.gap)
	}
	return body, m.hints(l, "enter", tx.Keys.Keep, "tab", tx.Keys.Next, "esc", tx.Keys.Cancel), pics
}

// label is what a track is called on screen: songs by their name, videos like
// on the site.
func (m *Model) label(i int) string {
	t := m.media.Tracks[i]
	if m.Settings.Video && t.Site != "" {
		return t.Site
	}
	return t.Title
}

// by is the artist of a track, if that says more than the playlist does.
func (m *Model) by(i int) string {
	a := m.media.Tracks[i].Artist
	if m.Settings.Video || strings.EqualFold(a, m.media.Artist) {
		return ""
	}
	return a
}
