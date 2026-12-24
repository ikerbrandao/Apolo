package ui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/platform"
)

// hasFirefox is replaced in tests.
var hasFirefox = platform.Firefox

// stranger is the site that wants a login and may not see it yet. It is empty
// when there is none, or when the login was used and did not help.
func (m *Model) stranger() string {
	links := []string{m.target}
	if m.scr == finished {
		links = nil
		for _, it := range m.job.with(engine.Failed) {
			if it.problem.Reason.WantsLogin() {
				links = append(links, m.media.Tracks[it.track].URL)
			}
		}
	}
	for _, link := range links {
		site := engine.Site(link)
		if site != "" && (m.Settings.Browser == "" || !slices.Contains(m.Settings.Logins, site)) {
			return site
		}
	}
	return ""
}

// offer explains what a login can do when a site wants to know who is asking.
// The button goes to the foot of the screen, which is never cut off. Apolo does
// not touch the login of a browser before the user says yes, and yes is for one
// site only.
func (m *Model) offer(w int) (why, button []string) {
	th, tx := m.th, m.tx
	site := m.stranger()
	if site == "" {
		return nil, nil
	}
	text := tx.LoginHint
	if hasFirefox() {
		text = tx.LoginWhy(site)
		button = []string{m.click(pill(th.onGold, th.gold, tx.SignIn), m.signIn) + "  " + paint(th.faint, "ctrl+l"), ""}
	}
	for _, s := range wrap(text, w, 2) {
		why = append(why, paint(th.muted, s))
	}
	return why, button
}

// signIn uses the login of Firefox for this site from now on and tries again.
func (m *Model) signIn() tea.Cmd {
	site := m.stranger()
	if site == "" || !hasFirefox() {
		return nil
	}
	if m.Settings.Browser == "" {
		m.Settings.Logins = nil
	}
	m.Settings.Browser = "firefox"
	m.Settings.Logins = append(m.Settings.Logins, site)
	_ = m.Settings.Save()
	if m.scr == finished {
		return m.keyFinished(named("r"))
	}
	return m.look()
}

// signOut stops using the login anywhere.
func (m *Model) signOut() {
	m.Settings.Browser, m.Settings.Logins = "", nil
	_ = m.Settings.Save()
}
