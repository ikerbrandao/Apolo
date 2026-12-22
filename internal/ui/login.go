package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/platform"
)

// hasFirefox is replaced in tests.
var hasFirefox = platform.Firefox

// offer explains what a login can do when a site wants to know who is asking.
// The button goes to the foot of the screen, which is never cut off. Apolo does
// not touch the login of a browser before the user says yes.
func (m *Model) offer(w int) (why, button []string) {
	th, tx := m.th, m.tx
	if m.Settings.Browser != "" {
		return nil, nil // it was used, and did not help
	}
	text := tx.LoginHint
	if hasFirefox() {
		text = tx.LoginWhy
		button = []string{m.click(pill(th.onGold, th.gold, tx.SignIn), m.signIn) + "  " + paint(th.faint, "ctrl+l"), ""}
	}
	for _, s := range wrap(text, w, 2) {
		why = append(why, paint(th.muted, s))
	}
	return why, button
}

// signIn uses the login of Firefox from now on and tries again.
func (m *Model) signIn() tea.Cmd {
	if m.Settings.Browser != "" || !hasFirefox() {
		return nil
	}
	m.Settings.Browser = "firefox"
	_ = m.Settings.Save()
	if m.scr == finished {
		return m.keyFinished(named("r"))
	}
	return m.look()
}
