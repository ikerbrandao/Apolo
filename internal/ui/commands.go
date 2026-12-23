package ui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/text/unicode/norm"

	"github.com/ikerbrandao/Apolo/internal/i18n"
)

// A slash in the text box, which no link begins with, opens a list of commands.
// They are for what is not needed for every song.

// bare is a command the way people type it: in any case, without the accents.
func bare(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(s))
}

// slash tells whether a command is being typed.
func (m *Model) slash() bool { return strings.HasPrefix(m.input.value(), "/") }

// matches are the commands that begin with what was typed. The names of the
// other languages work too, if they mean nothing in this one.
func (m *Model) matches() []int {
	if !m.slash() {
		return nil
	}
	typed := bare(m.input.value())
	texts := []*i18n.Text{m.tx}
	for _, code := range i18n.Codes() {
		texts = append(texts, i18n.Languages[code])
	}
	for _, tx := range texts {
		var out []int
		for i, c := range tx.Commands {
			if strings.HasPrefix(bare(c.Name), typed) {
				out = append(out, i)
			}
		}
		if out != nil {
			return out
		}
	}
	return nil
}

// command runs the marked one of the commands that match.
func (m *Model) command() tea.Cmd {
	all := m.matches()
	if len(all) == 0 {
		m.say(m.tx.NoCommand, "")
		return nil
	}
	return m.run(all[min(m.at, len(all)-1)])
}

func (m *Model) run(command int) tea.Cmd {
	m.goHome()
	m.input.set("")
	m.at = 0
	switch command {
	case i18n.Settings:
		m.scr, m.pref = prefs, prefSongs
	case i18n.Help:
		m.scr = help
	case i18n.Update:
		return m.openUpdate()
	}
	return m.tick()
}

// commands is a list of them with one marked. A click runs the one below it.
func (m *Model) commands(all []int, w int) []string {
	col := 0
	for _, c := range m.tx.Commands {
		col = max(col, width(c.Name))
	}
	var out []string
	for i, c := range all {
		name, what := m.tx.Commands[c].Name, m.tx.Commands[c].What
		s := m.item(pad(name, col), i == min(m.at, len(all)-1)) + "   " + paint(m.th.faint, fit(what, w-col-5))
		out = append(out, m.click(s, func() tea.Cmd { return m.run(c) }))
	}
	return out
}

// every is the list of all commands.
func (m *Model) every() []int {
	out := make([]int, len(m.tx.Commands))
	for i := range out {
		out[i] = i
	}
	return out
}

func (m *Model) keyHelp(k tea.KeyPressMsg) tea.Cmd {
	n := len(m.tx.Commands)
	switch k.String() {
	case "up", "shift+tab":
		m.at = (m.at + n - 1) % n
	case "down", "tab":
		m.at = (m.at + 1) % n
	case "enter":
		return m.run(m.at)
	case "esc":
		m.goHome()
		return m.tick()
	}
	return nil
}

func (m *Model) viewHelp(l layout) (body, foot []string, pics []tea.Image) {
	tx := m.tx
	list := append([]string{strong(m.th.text, tx.CommandsHere), ""}, m.commands(m.every(), l.w)...)
	foot = m.hints(l, "enter", tx.Keys.Open, "↑↓", tx.Keys.Move, "esc", tx.Keys.Back)
	body, pics = m.under(l, list, len(foot))
	return body, foot, pics
}

// under puts the header above some lines, unless there is no room for both.
func (m *Model) under(l layout, lines []string, foot int) ([]string, []tea.Image) {
	head, pics := m.header(l)
	if len(head)+len(lines)+foot+1 > m.h {
		return lines, nil
	}
	return append(head, lines...), pics
}
