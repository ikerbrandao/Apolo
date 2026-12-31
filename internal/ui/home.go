package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/David/internal/art"
	"github.com/ikerbrandao/David/internal/engine"
	"github.com/ikerbrandao/David/internal/i18n"
)

func (m *Model) goHome() {
	m.stop()
	m.scr = home
	m.media, m.cover, m.job = nil, nil, nil
	m.say(i18n.Message{}, "")
}

// say shows a message under the text box, or takes it away.
func (m *Model) say(msg i18n.Message, detail string) {
	m.note, m.detail, m.locked = msg, detail, false
}

func (m *Model) keyHome(k tea.KeyPressMsg) tea.Cmd {
	if n := len(m.matches()); n > 0 {
		switch k.String() {
		case "up", "shift+tab":
			m.at = (min(m.at, n-1) + n - 1) % n
			return nil
		case "down", "tab":
			m.at = (m.at + 1) % n
			return nil
		}
	}
	switch k.String() {
	case "enter":
		// The first enter brings in the link that was copied, and only the
		// next one looks for it.
		if m.input.empty() {
			m.fetch()
			return nil
		}
		return m.submit(m.input.value())
	case "esc":
		if m.input.empty() && m.note == (i18n.Message{}) {
			return m.leave()
		}
		m.input.set("")
		m.say(i18n.Message{}, "")
	case "ctrl+n":
		m.openNews()
		return m.tick()
	case "ctrl+l":
		if m.locked && m.stranger() != "" {
			return m.signIn()
		}
		if m.Settings.Browser != "" {
			m.signOut()
		}
	case "ctrl+v":
		// Terminals usually paste by themselves; this is for the others.
		msg, _ := readClipboard().(clipMsg)
		return m.paste(string(msg))
	default:
		if m.input.key(k) {
			m.say(i18n.Message{}, "")
			m.at = 0
		}
	}
	return nil
}

// fetch puts the link in the clipboard into the text box.
func (m *Model) fetch() {
	if m.clip == "" {
		// It may have been copied a moment ago, or be the last one again.
		if msg, _ := readClipboard().(clipMsg); isLink(string(msg)) {
			m.clip = string(msg)
		}
	}
	if m.clip != "" {
		m.paste(m.clip)
	}
}

// paste handles text dropped into any screen that takes text. Nothing happens
// to a link before enter is pressed.
func (m *Model) paste(s string) tea.Cmd {
	s = strings.TrimSpace(printable(s))
	switch {
	case s == "" || m.leaving:
	case m.scr == home:
		m.say(i18n.Message{}, "")
		if isLink(s) {
			m.input.set(s) // a complete one takes the place of what was there
			return nil
		}
		m.input.insert(s)
	case m.scr == folders:
		m.fold.paste(s)
	case m.scr == tagging:
		m.typing().insert(s)
	}
	return nil
}

// isLink tells whether there is something to do with the text, even if it is
// only explaining what is wrong with it.
func isLink(s string) bool {
	_, err := engine.ParseLink(s)
	return !errors.Is(err, engine.ErrNoLink)
}

func (m *Model) submit(text string) tea.Cmd {
	if m.slash() {
		return m.command()
	}
	link, err := engine.ParseLink(text)
	var locked *engine.ProtectedError
	switch {
	case errors.As(err, &locked):
		m.say(m.tx.Protected(locked.Service), "")
		return nil
	case errors.Is(err, engine.ErrManyLinks):
		m.say(m.tx.ManyLinks, "")
		return nil
	case err != nil:
		m.say(m.tx.NoLink, "")
		return nil
	}
	m.say(i18n.Message{}, "")
	m.used, m.clip = link.URL, ""
	m.link = link
	m.target, m.list = link.URL, true
	if link.Ambiguous() {
		m.scr, m.choice = asking, 0
		return m.tick()
	}
	return m.look()
}

func (m *Model) keyAsking(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "up", "down", "tab", "left", "right":
		m.choice = 1 - m.choice
	case "esc":
		m.goHome()
	case "enter":
		if m.choice == 0 {
			m.target, m.list = m.link.Song, false
		} else {
			m.target, m.list = m.link.List, true
		}
		return m.look()
	}
	return nil
}

// look starts the lookup, or waits for the tools if they are on their way.
func (m *Model) look() tea.Cmd {
	m.stop()
	m.scr = looking
	if m.eng == nil {
		if m.setup == nil && !m.finding {
			return tea.Batch(m.install(), m.tick())
		}
		return m.tick()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	m.cancel = cancel
	seq, eng, target, list := m.seq, m.eng.With(m.Settings.Browser, m.Settings.Logins...), m.target, m.list
	return tea.Batch(m.tick(), func() tea.Msg {
		media, err := eng.Probe(ctx, target, list)
		return probeMsg{seq, media, err}
	})
}

func (m *Model) found(msg probeMsg) tea.Cmd {
	if msg.seq != m.seq {
		return nil
	}
	m.stop()
	if msg.err != nil {
		m.goHome()
		var p *engine.Problem
		if !errors.As(msg.err, &p) {
			p = &engine.Problem{Detail: msg.err.Error()}
		}
		detail := ""
		if p.Reason == engine.Unknown {
			detail = p.Detail
		}
		m.say(m.tx.Reasons[p.Reason], detail)
		m.locked = p.Reason.WantsLogin()
		return nil
	}
	m.media = msg.media
	m.openOptions()
	media, link := msg.media, m.target
	return func() tea.Msg { return coverMsg{media, loadCover(media.Cover, link)} }
}

// header is the logo with the name and what David is for.
func (m *Model) header(l layout) (body []string, pics []tea.Image) {
	th, tx := m.th, m.tx
	var words []string
	var name []tea.Image
	if l.main >= art.WordmarkWidth && m.h >= 16 {
		words, name = m.wordmark(l.main)
		words = append(words, "")
	} else {
		words = []string{strong(th.gold, "David")}
	}
	tagline := tx.Tagline
	if !m.pics.asked && len(words) > 1 {
		tagline = "" // the letters above it do not have their size yet
	}
	words = append(words, paint(th.muted, tagline))
	if l.art > 0 {
		var harp []string
		harp, pics = m.harp(l.art, l.art/2)
		above := max(0, (l.art/2-len(words))/2)
		for i := range name {
			name[i].X, name[i].Y = l.art+l.gap, above
		}
		body = beside(harp, middle(words, l.art/2), l.art, l.gap)
	} else {
		body = words
	}
	return append(body, ""), append(pics, name...)
}

func (m *Model) viewHome(l layout) (body, foot []string, pics []tea.Image) {
	th, tx := m.th, m.tx
	body, pics = m.header(l)

	if m.scr == asking {
		for _, s := range wrap(tx.AskTitle, l.w, 2) {
			body = append(body, strong(th.text, s))
		}
		body = append(body, "")
		for i, s := range []string{tx.AskSong, tx.AskList} {
			body = append(body, m.click(m.item(s, i == m.choice), func() tea.Cmd {
				m.choice = i
				return m.keyAsking(named("enter"))
			}))
		}
		return body, m.hints(l, "enter", tx.Keys.Confirm, "↑↓", tx.Keys.Choose, "esc", tx.Keys.Back), pics
	}

	busy := m.scr == looking
	body = append(body, m.inputBox(l.w, busy)...)

	if busy {
		status := tx.Looking
		if strings.Contains(m.target, "list=") && m.list {
			status = tx.LookingList
		}
		if m.setup != nil {
			body = append(body, "")
			body = append(body, m.waiting(m.setup, tx.Preparing, tx.PreparingWhy, l.w, m.h-len(body)-2)...)
		} else {
			body = append(body, "", m.shimmer(status))
		}
		return body, m.hints(l, "esc", tx.Keys.Cancel), pics
	}

	var button []string
	box := len(body)
	switch {
	case m.note != (i18n.Message{}):
		body = append(body, "")
		body = append(body, m.complaint(m.note, m.detail, l.w)...)
		if m.locked {
			var why []string
			why, button = m.offer(l.w)
			body = append(body, why...)
		}
	case m.slash():
		body = append(append(body, ""), m.commands(m.matches(), l.w)...)
	case !m.input.empty() && (m.setup == nil || m.h-len(body) >= 8):
		search := m.click(pill(th.onGold, th.gold, tx.Search), func() tea.Cmd { return m.keyHome(named("enter")) })
		body = append(body, "", search+"   "+paint(th.muted, fit(tx.SearchHow, l.w-width(tx.Search)-5)))
	}
	if m.setup == nil {
		// The commands have their place, or the keys below would jump.
		for len(body) < box+1+len(tx.Commands) {
			body = append(body, "")
		}
	} else {
		body = append(body, "")
		body = append(body, m.waiting(m.setup, tx.Preparing, tx.PreparingWhy, l.w, m.h-len(body)-2)...)
	}
	foot = m.homeKeys(l)
	version := m.versionLine()
	switch last := len(foot) - 1; {
	case width(foot[last])+width(version)+3 <= l.w:
		foot[last] = spread(foot[last], version, l.w)
	case m.release != nil:
		foot = append(foot, version)
	case body[len(body)-1] == "":
		// It takes an empty line above the keys, so nothing has to move.
		body[len(body)-1] = spread("", version, l.w)
	}
	return body, append(button, foot...), pics
}

// homeKeys is the help at the bottom of the first screen.
func (m *Model) homeKeys(l layout) []string {
	tx := m.tx
	enter, esc, move, paste, slash := "", tx.Keys.Quit, "", tx.Keys.Paste, ""
	switch {
	case m.slash():
		esc, paste = tx.Keys.Clear, ""
		if len(m.matches()) > 0 {
			enter, move = tx.Keys.Open, tx.Keys.Move
		}
	case !m.input.empty():
		enter, esc = tx.Keys.Search, tx.Keys.Clear
	case m.clip != "":
		enter = tx.ClipHint
	}
	leave := ""
	if m.input.empty() {
		slash = tx.Keys.Commands
		if m.Settings.Browser != "" {
			leave = tx.Keys.SignOut
		}
	}
	return m.hints(l, "enter", enter, "↑↓", move, "ctrl+v", paste, "/", slash, "ctrl+l", leave, "esc", esc)
}

// item is a line of a menu.
func (m *Model) item(s string, on bool) string {
	if on {
		return paint(m.th.gold, "› ") + strong(m.th.text, s)
	}
	return "  " + paint(m.th.muted, s)
}

func (m *Model) shimmer(s string) string {
	if m.Still {
		return paint(m.th.text, s)
	}
	return art.Shimmer(s, m.th.muted, m.th.light, m.seconds())
}

func (m *Model) inputBox(w int, busy bool) []string {
	th, g := m.th, m.gl
	edge := th.border
	if busy {
		edge = th.faint
	}
	hint := m.tx.Placeholder
	if m.clip != "" {
		hint = m.clip
	}
	bar := strings.Repeat(g.h, w-2)
	text := pad(m.input.view(th, w-6, hint, !busy), w-6)
	if !busy {
		text = m.mark(text, zone{text: &m.input})
	}
	return []string{
		paint(edge, g.tl+bar+g.tr),
		paint(edge, g.v) + paint(th.gold, " › ") + text + " " + paint(edge, g.v),
		paint(edge, g.bl+bar+g.br),
	}
}
