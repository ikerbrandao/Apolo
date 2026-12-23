package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/platform"
)

// The settings that hold for every song. What changes from one to the next is
// chosen on the options screen. Every change is saved at once.
const (
	prefSongs = iota
	prefVideos
	prefLanguage
	prefCount
)

func (m *Model) keyPrefs(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "esc":
		m.goHome()
		return m.tick()
	case "up", "shift+tab":
		m.pref = (m.pref + prefCount - 1) % prefCount
	case "down", "tab":
		m.pref = (m.pref + 1) % prefCount
	case "left":
		if m.pref == prefLanguage {
			m.speak(cycle(i18n.Codes(), m.code(), -1))
		}
	case "right", "enter", "space":
		switch m.pref {
		case prefSongs:
			m.browse(&m.Settings.Dir, platform.Library())
		case prefVideos:
			m.browse(&m.Settings.VideoDir, platform.VideoLibrary())
		case prefLanguage:
			m.speak(cycle(i18n.Codes(), m.code(), 1))
		}
	}
	return nil
}

// code is the language on screen.
func (m *Model) code() string {
	for _, code := range i18n.Codes() {
		if i18n.Languages[code] == m.tx {
			return code
		}
	}
	return ""
}

// speak changes the language right away.
func (m *Model) speak(code string) {
	m.tx = i18n.For(code)
	m.Settings.Language = code
	_ = m.Settings.Save()
}

func (m *Model) viewPrefs(l layout) (body, foot []string, pics []tea.Image) {
	th, tx := m.th, m.tx
	names := [prefCount]string{tx.Songs, tx.Videos, tx.Language}
	col := 0
	for _, n := range names {
		col = max(col, width(n))
	}
	name := func(row int) string {
		if m.pref == row {
			return paint(th.gold, "› ") + strong(th.text, pad(names[row], col)) + "  "
		}
		return "  " + paint(th.muted, pad(names[row], col)) + "  "
	}
	const in = 2 // paths begin where the text in the frame does
	room := l.w - col - 4

	lines := []string{strong(th.text, tx.Settings), ""}
	for row, dir := range []string{m.Settings.Dir, m.Settings.VideoDir} {
		path := paint(th.text, fitPath(platform.Tidy(dir), room-in))
		lines = append(lines, m.click(name(row)+strings.Repeat(" ", in)+path, func() tea.Cmd {
			m.pref = row
			return m.keyPrefs(named("enter"))
		}))
	}

	var labels []string
	on, all := 0, 1
	for i, code := range i18n.Codes() {
		if code == m.code() {
			on = i
		}
		labels = append(labels, i18n.Languages[code].Itself)
		all += width(labels[i]) + 3
	}
	pick := func(i int) { m.speak(i18n.Codes()[i]) }
	if all > room {
		// Only the one in use, and a click goes on to the next.
		now := on
		labels, on = labels[on:on+1], 0
		pick = func(int) { m.speak(cycle(i18n.Codes(), i18n.Codes()[now], 1)) }
	}
	answer := m.choices(labels, on, m.pref == prefLanguage, m.h >= 14, room, func(i int) tea.Cmd {
		m.pref = prefLanguage
		pick(i)
		return nil
	})
	for i, s := range answer {
		if i == len(answer)/2 {
			lines = append(lines, name(prefLanguage)+s)
		} else {
			lines = append(lines, strings.Repeat(" ", col+4)+s)
		}
	}

	enter, change := tx.Keys.Edit, ""
	if m.pref == prefLanguage {
		enter, change = "", tx.Keys.Change
	}
	foot = m.hints(l, "enter", enter, "↑↓", tx.Keys.Move, "←→", change, "esc", tx.Keys.Back)
	body, pics = m.under(l, lines, len(foot))
	return body, foot, pics
}
