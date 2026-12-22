package ui

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/art"
	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/i18n"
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
		if m.locked {
			return m.signIn()
		}
		if m.Settings.Browser != "" {
			m.Settings.Browser = ""
			_ = m.Settings.Save()
		}
	case "ctrl+v":
		// Terminals usually paste by themselves; this is for the others.
		msg, _ := readClipboard().(clipMsg)
		return m.paste(string(msg))
	default:
		if m.input.key(k) {
			m.say(i18n.Message{}, "")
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
// only explaining why the service is not supported.
func isLink(s string) bool {
	_, err := engine.ParseLink(s)
	var locked *engine.ProtectedError
	return err == nil || errors.As(err, &locked)
}

func (m *Model) submit(text string) tea.Cmd {
	link, err := engine.ParseLink(text)
	var locked *engine.ProtectedError
	switch {
	case errors.As(err, &locked):
		m.say(m.tx.Protected(locked.Service), "")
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
		if m.setup == nil {
			return tea.Batch(m.install(), m.tick())
		}
		return m.tick()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	m.cancel = cancel
	seq, eng, target, list := m.seq, m.eng.With(m.Settings.Browser), m.target, m.list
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
	media := msg.media
	return func() tea.Msg { return coverMsg{media, loadCover(media.Cover)} }
}

// header is the logo with the name and what Apolo is for.
func (m *Model) header(l layout) (body []string, pics []tea.Image) {
	th, tx := m.th, m.tx
	var words []string
	var name []tea.Image
	if l.main >= art.WordmarkWidth && m.h >= 16 {
		words, name = m.wordmark(l.main)
		words = append(words, "")
	} else {
		words = []string{strong(th.gold, "Apolo")}
	}
	tagline := tx.Tagline
	if !m.pics.asked && len(words) > 1 {
		tagline = "" // the letters above it do not have their size yet
	}
	words = append(words, paint(th.muted, tagline))
	if l.art > 0 {
		var sun []string
		sun, pics = m.sun(l.art, l.art/2)
		above := max(0, (l.art/2-len(words))/2)
		for i := range name {
			name[i].X, name[i].Y = l.art+l.gap, above
		}
		body = beside(sun, middle(words, l.art/2), l.art, l.gap)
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
	if wait := cmp.Or(m.setup, m.risen); wait != nil && !busy && m.input.empty() && m.note == (i18n.Message{}) {
		// There is no hurry to type, so the first run has the stage.
		label, about := tx.Preparing, tx.PreparingWhy+" "+tx.PreparingPaste
		if m.setup == nil {
			label, about = tx.Prepared, ""
		}
		if room := m.h - len(body) - 3; room > dawnSmall && l.w >= 40 {
			lines, more := m.waiting(wait, label, about, l.w, dawnTall, room)
			below(&body, &pics, lines, more)
			return body, m.homeKeys(l), pics
		}
	}
	body = append(body, m.inputBox(l.w, busy)...)

	if busy {
		status := tx.Looking
		if strings.Contains(m.target, "list=") && m.list {
			status = tx.LookingList
		}
		if m.eng == nil {
			body = append(body, "")
			m.preparing(&body, &pics, l.w, 2)
		} else {
			body = append(body, "", m.shimmer(status))
		}
		return body, m.hints(l, "esc", tx.Keys.Cancel), pics
	}

	var button []string
	if m.note != (i18n.Message{}) {
		body = append(body, "")
		body = append(body, m.complaint(m.note, m.detail, l.w)...)
		if m.locked {
			var why []string
			why, button = m.offer(l.w)
			body = append(body, why...)
		}
	} else if m.setup == nil {
		body = append(body, "")
		col := 0
		for _, s := range tx.Steps {
			col = max(col, width(s[0]))
		}
		for i, s := range tx.Steps {
			name, how := paint(th.gold, pad(s[0], col)), s[1]
			if i == 0 && !m.input.empty() {
				// The first step is done, so here is the next one.
				button := m.click(pill(th.onGold, th.gold, tx.Search), func() tea.Cmd { return m.keyHome(named("enter")) })
				name, how = button+strings.Repeat(" ", max(0, col-width(tx.Search)-2)), tx.SearchHow
			}
			body = append(body, name+"   "+paint(th.muted, fit(how, l.w-col-3)))
		}
	}
	if m.setup != nil {
		body = append(body, "")
		m.preparing(&body, &pics, l.w, 2+len(button))
	}
	return body, append(button, m.homeKeys(l)...), pics
}

// homeKeys is the help at the bottom of the first screen.
func (m *Model) homeKeys(l layout) []string {
	tx := m.tx
	enter, esc := "", tx.Keys.Quit
	switch {
	case !m.input.empty():
		enter, esc = tx.Keys.Search, tx.Keys.Clear
	case m.clip != "":
		enter = tx.ClipHint
	}
	leave := ""
	if m.Settings.Browser != "" && m.input.empty() {
		leave = tx.Keys.SignOut
	}
	foot := m.hints(l, "enter", enter, "ctrl+v", tx.Keys.Paste, "ctrl+l", leave, "esc", esc)
	version := m.versionLine()
	if last := len(foot) - 1; width(foot[last])+width(version)+3 <= l.w {
		foot[last] = spread(foot[last], version, l.w)
	} else if m.release != nil {
		foot = append(foot, version)
	}
	return foot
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

// preparing adds how far the first run setup is, and leaves some lines free.
func (m *Model) preparing(body *[]string, pics *[]tea.Image, w, free int) {
	if m.setup == nil {
		return
	}
	lines, more := m.waiting(m.setup, m.tx.Preparing, m.tx.PreparingWhy, w, dawnSmall, m.h-len(*body)-free)
	below(body, pics, lines, more)
}
