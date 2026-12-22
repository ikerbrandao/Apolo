package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) keyTracks(k tea.KeyPressMsg) {
	last := len(m.picks) - 1
	page := max(1, m.h-8)
	switch k.String() {
	case "up", "k":
		m.cur--
	case "down", "j":
		m.cur++
	case "pgup":
		m.cur -= page
	case "pgdown":
		m.cur += page
	case "home":
		m.cur = 0
	case "end":
		m.cur = last
	case "space", "x":
		m.picks[m.cur], m.decided = !m.picks[m.cur], true
		m.cur++
	case "a":
		all := len(m.picked()) < len(m.picks)
		for i := range m.picks {
			m.picks[i] = all
		}
		m.decided = true
	case "e":
		if !m.Settings.Video {
			m.openTags(m.cur)
		}
	case "enter", "esc", "left":
		if len(m.picked()) == 0 && m.shelf.owned == 0 {
			m.picks[m.cur] = true // downloading nothing makes no sense
		}
		m.scr, m.row = options, rowGo
	}
	m.cur = max(0, min(last, m.cur))
}

func (m *Model) viewTracks(l layout) (body, foot []string) {
	th, tx := m.th, m.tx
	body = []string{
		spread(strong(th.text, m.media.Title), paint(th.gold, tx.Picked(len(m.picked()), len(m.picks))), l.w),
		"",
	}
	fix := tx.Keys.Fix
	if m.Settings.Video {
		fix = ""
	}
	foot = m.hints(l, "space", tx.Keys.Toggle, "a", tx.Keys.All, "e", fix, "↑↓", tx.Keys.Move, "enter", tx.Keys.Confirm)
	from, to := window(m.cur, len(m.picks), m.h-len(foot)-8)
	digits := len(fmt.Sprint(len(m.picks)))
	for i := from; i < to; i++ {
		t := m.media.Tracks[i]
		dot, c := paint(th.gold, "●"), th.text
		if !m.picks[i] {
			dot, c = paint(th.faint, "○"), th.faint
			if m.owns(i) {
				dot, c = paint(th.good, m.gl.check), th.muted
			}
		}
		lead := "  "
		if i == m.cur {
			lead = paint(th.gold, "› ")
		}
		name := paint(c, m.label(i))
		if i == m.cur {
			name = strong(c, m.label(i))
		}
		if by := m.by(i); by != "" {
			name += "  " + paint(th.faint, by)
		}
		left := lead + dot + " " + paint(th.faint, fmt.Sprintf("%*d", digits, i+1)) + "  " + name
		body = append(body, m.click(spread(left, paint(th.faint, clock(t.Duration)), l.w), func() tea.Cmd {
			m.cur = i
			m.picks[i], m.decided = !m.picks[i], true
			return nil
		}))
	}
	return append(body, m.more(from, len(m.picks)-to)), foot
}

// more tells that a list goes on beyond what is visible.
func (m *Model) more(above, below int) string {
	var s []string
	if above > 0 {
		s = append(s, fmt.Sprintf("↑ %d", above))
	}
	if below > 0 {
		s = append(s, fmt.Sprintf("↓ %d", below))
	}
	if s == nil {
		return ""
	}
	return "  " + paint(m.th.faint, strings.Join(s, "  "))
}

// window picks the part of a list to show so that cur stays near the middle.
func window(cur, n, rows int) (from, to int) {
	rows = max(1, rows)
	from = max(0, min(cur-rows/2, n-rows))
	return from, min(n, from+rows)
}
