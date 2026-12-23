package ui

import "github.com/ikerbrandao/Apolo/internal/art"

// bar shows how far something is. It is the only progress bar there is: one
// row, one color, for songs, for updates and in the installer.
func (m *Model) bar(w int, done float64) string {
	return art.Bar(w, done, m.th.gold, m.th.night, m.Plain)
}

// waiting shows how far a download of the tools or of a new version is, in at
// most rows lines.
func (m *Model) waiting(s *setup, label, about string, w, rows int) []string {
	text := strong(m.th.gold, percent(s.shown)) + "  " + paint(m.th.text, label)
	if width(text)+width(about)+3 <= w {
		text = spread(text, paint(m.th.muted, about), w)
	}
	switch {
	case rows < 2:
		return []string{text}
	case rows < 4:
		return []string{m.bar(w, s.shown), text}
	}
	return []string{m.bar(w, s.shown), "", text}
}
