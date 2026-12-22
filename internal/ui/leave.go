package ui

import (
	tea "charm.land/bubbletea/v2"
)

// leave asks before Apolo closes, because esc and ctrl+c are easy to hit by
// mistake, and so is a button. The screen below stays as it is.
func (m *Model) leave() tea.Cmd {
	m.leaving, m.stay = true, false
	return m.tick()
}

func (m *Model) keyLeaving(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "left", "right", "up", "down", "tab", "shift+tab":
		m.stay = !m.stay
	case "esc":
		m.leaving = false
	case "enter", "space":
		m.leaving = false
		if !m.stay {
			return m.quit()
		}
	case "ctrl+c":
		return m.quit()
	}
	return m.tick()
}

func (m *Model) viewLeaving(l layout) (body, foot []string, pics []tea.Image) {
	th, tx := m.th, m.tx
	body, pics = m.header(l)
	body = append(body, strong(th.text, tx.Leave))
	if m.scr == working || m.setup != nil || m.update != nil {
		body = append(body, paint(th.muted, fit(tx.LeaveBusy, l.w)))
	}
	on := map[bool]int{true: 1}[m.stay]
	body = append(body, m.choices([]string{tx.LeaveYes, tx.LeaveNo}, on, true, len(body)+6 <= m.h, l.w, func(i int) tea.Cmd {
		m.stay = i == 1
		return m.keyLeaving(named("enter"))
	})...)
	return body, m.hints(l, "enter", tx.Keys.Confirm, "←→", tx.Keys.Choose, "esc", tx.Keys.Back), pics
}
