package ui

import (
	"context"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/art"
	"github.com/ikerbrandao/Apolo/internal/settings"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

// A new version is mentioned in one quiet line of the first screen, and stays
// there until the user cares to look. Nothing ever pops up.

type (
	newsMsg struct {
		release *tools.Release
		err     error
	}
	updateMsg struct {
		seq int
		err error
	}
)

const (
	newsEvery = 24 * time.Hour
	newsLater = 7 * 24 * time.Hour // how long "not now" lasts
)

// lookForNews asks once a day, or on every start while an update is waiting.
func (m *Model) lookForNews() tea.Cmd {
	up := m.Settings.Update
	due := time.Since(up.Checked) > newsEvery || tools.Newer(up.Found, m.Version)
	if !due || time.Now().Before(up.Later) || !tools.Newer("v999999.0.0", m.Version) || os.Getenv("APOLO_NO_UPDATE") != "" {
		return nil
	}
	running := m.Version
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		r, err := tools.Latest(ctx, running)
		return newsMsg{r, err}
	}
}

func (m *Model) learn(msg newsMsg) {
	if msg.err != nil {
		return // there is always a next time
	}
	m.release = msg.release
	m.Settings.Update.Checked, m.Settings.Update.Found = time.Now(), ""
	if m.release != nil {
		m.Settings.Update.Found = m.release.Version
	}
	_ = m.Settings.Save()
}

// versionLine is the corner of the first screen that tells the version.
func (m *Model) versionLine() string {
	th := m.th
	switch from := tools.UpdatedFrom(); {
	case m.release != nil && m.setup == nil:
		return m.click(paint(th.text, "ctrl+n")+" "+paint(th.gold, m.tx.NewVersion(m.release.Version)), func() tea.Cmd {
			return m.keyHome(named("ctrl+n"))
		})
	case tools.Newer(m.Version, from):
		return paint(th.good, m.gl.check+" "+m.tx.Updated(m.Version))
	}
	return paint(th.faint, m.Version)
}

func (m *Model) openNews() {
	if m.release != nil && m.setup == nil {
		m.scr, m.failed = news, nil
	}
}

func (m *Model) keyNews(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "enter":
		if m.update == nil {
			return m.installUpdate()
		}
	case "esc":
		if m.update != nil {
			m.stop() // the result is dropped, and the old version stays
			m.update = nil
			return nil
		}
		if m.failed == nil {
			m.Settings.Update.Later = time.Now().Add(newsLater)
			_ = m.Settings.Save()
			m.release = nil
		}
		m.goHome()
		return m.tick()
	}
	return nil
}

func (m *Model) installUpdate() tea.Cmd {
	m.stop()
	ctx, cancel := context.WithCancel(context.Background())
	s := &setup{}
	m.cancel, m.update, m.failed = cancel, s, nil
	seq, r := m.seq, m.release
	return tea.Batch(m.tick(), func() tea.Msg {
		return updateMsg{seq, r.Install(ctx, func(done, total int64) {
			s.done.Store(done)
			s.total.Store(total)
		})}
	})
}

// updated hands over to the new version, which opens where this one was.
func (m *Model) updated(msg updateMsg) tea.Cmd {
	if msg.seq != m.seq {
		return nil
	}
	m.stop()
	m.update, m.failed = nil, msg.err
	if msg.err != nil {
		return nil
	}
	m.Settings.Update = settings.Update{Checked: time.Now()}
	_ = m.Settings.Save()
	m.Restart = true
	return m.quit()
}

func (m *Model) viewNews(l layout) (body, foot []string, pics []tea.Image) {
	th, tx := m.th, m.tx
	right := []string{strong(th.gold, "Apolo "+m.release.Version), paint(th.muted, tx.YouHave(m.Version)), ""}
	rows := max(4, l.art/2-len(right))
	for _, s := range m.release.News(tx.NewsTitle) {
		lines := wrap(s, l.main-2, 3)
		if rows -= len(lines); rows < 0 {
			break
		}
		for i, line := range lines {
			dot := "  "
			if i == 0 {
				dot = paint(th.gold, "•") + " "
			}
			right = append(right, dot+paint(th.text, line))
		}
	}
	body = right
	if l.art > 0 {
		var sun []string
		sun, pics = m.sun(l.art, l.art/2)
		body = beside(sun, middle(right, l.art/2), l.art, l.gap)
	}
	if m.update != nil {
		label, size := m.shimmer(tx.Updating)+"  ", "  "+paint(th.text, percent(m.update.portion()))
		bar := art.Line(max(8, l.w-width(label)-width(size)), m.update.shown, th.lit, th.night, m.gl.line)
		return body, append([]string{label + bar + size, ""}, m.hints(l, "esc", tx.Keys.Cancel)...), pics
	}
	later := tx.Keys.Later
	if m.failed != nil {
		later = tx.Keys.Back
		body = append(append(body, ""), m.complaint(tx.UpdateFailed, m.failed.Error(), l.w)...)
	}
	button := m.click(pill(th.onGold, th.gold, tx.Keys.Update), func() tea.Cmd { return m.key(named("enter")) })
	return body, append([]string{button + "  " + paint(th.faint, "enter"), ""}, m.hints(l, "esc", later)...), pics
}
