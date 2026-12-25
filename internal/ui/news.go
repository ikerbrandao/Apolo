package ui

import (
	"context"
	"errors"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/settings"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

// A new version is mentioned in one quiet line of the first screen, and stays
// there until the user cares to look. Nothing ever pops up. Whoever wants to
// know right now types /update.

type (
	lookMsg struct{} // it is time to ask for a new version
	newsMsg struct {
		release *tools.Release
		err     error
	}
	soughtMsg struct {
		seq     int
		release *tools.Release
		err     error
	}
	updateMsg struct {
		seq int
		err error
	}
)

const (
	newsEvery = 15 * time.Minute
	newsAgain = time.Minute        // after a failure, and then twice as long each time
	newsLater = 7 * 24 * time.Hour // how long "not now" lasts, for that version
)

// fixed tells that someone else updates Apolo, such as Scoop or Homebrew.
func fixed() bool { return os.Getenv("APOLO_NO_UPDATE") != "" }

// putOff tells whether the user said "not now" to a version, or to a later one.
func (m *Model) putOff(version string) bool {
	up := m.Settings.Update
	return time.Now().Before(up.Later) && (version == up.PutOff || tools.Newer(up.PutOff, version))
}

// newsIn tells how long to wait before asking for a new version, if at all.
// Nobody has to wait for an update that was found already.
func (m *Model) newsIn() (wait time.Duration, ever bool) {
	up := m.Settings.Update
	if !tools.Newer("v999999.0.0", m.Version) || fixed() {
		return 0, false
	}
	if tools.Newer(up.Found, m.Version) && !m.putOff(up.Found) {
		return 0, true
	}
	return min(max(0, newsEvery-time.Since(up.Checked)), newsEvery), true
}

// lookForNews begins to ask every 15 minutes for as long as Apolo is open.
func (m *Model) lookForNews() tea.Cmd {
	switch wait, ever := m.newsIn(); {
	case !ever:
		return nil
	case wait > 0:
		return lookIn(wait)
	}
	return m.askForNews()
}

func lookIn(wait time.Duration) tea.Cmd {
	return tea.Tick(wait, func(time.Time) tea.Msg { return lookMsg{} })
}

func (m *Model) askForNews() tea.Cmd {
	running := m.Version
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		r, err := tools.Latest(ctx, running)
		return newsMsg{r, err}
	}
}

// learn takes the answer, and tells when to ask again.
func (m *Model) learn(msg newsMsg) tea.Cmd {
	switch {
	case msg.err != nil:
		// The computer may have just started and not be online yet.
		m.patient = min(max(newsAgain, 2*m.patient), newsEvery)
		return lookIn(m.patient)
	case m.scr == news || m.update != nil:
		return lookIn(newsEvery) // nothing changes while the user reads about it
	}
	up, before := &m.Settings.Update, m.Settings.Update.Found
	up.Checked, up.Found = time.Now(), ""
	if msg.release != nil {
		up.Found = msg.release.Version
	}
	if m.release != nil || !m.putOff(up.Found) {
		m.release = msg.release
	}
	// Another window may have saved other choices by now, so the time alone is
	// no reason to write the file again.
	if !m.looked || up.Found != before {
		_ = m.Settings.Save()
	}
	m.looked, m.patient = true, 0
	return lookIn(newsEvery)
}

// versionLine is the corner of the first screen that tells the version.
func (m *Model) versionLine() string {
	th := m.th
	switch from := tools.UpdatedFrom(); {
	case m.release != nil && m.setup == nil:
		return m.click(paint(th.text, "ctrl+n")+" "+paint(th.gold, m.tx.NewVersion), func() tea.Cmd {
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

// openUpdate is what /update does. Unlike the line on the first screen, it does
// not care about "not now" or about when Apolo asked the last time.
func (m *Model) openUpdate() tea.Cmd {
	m.scr, m.failed, m.latest = news, nil, nil
	switch {
	case fixed():
		m.say(m.tx.NotByMe, "")
	case m.release == nil:
		return m.seek()
	}
	return m.tick()
}

func (m *Model) seek() tea.Cmd {
	m.stop()
	m.say(i18n.Message{}, "")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	m.cancel, m.seeking = cancel, true
	seq := m.seq
	return tea.Batch(m.tick(), func() tea.Msg {
		r, err := tools.Newest(ctx)
		return soughtMsg{seq, r, err}
	})
}

func (m *Model) sought(msg soughtMsg) {
	if msg.seq != m.seq {
		return
	}
	m.stop()
	if msg.err != nil {
		m.say(m.tx.SeekFailed, msg.err.Error())
		return
	}
	m.release, m.latest = nil, msg.release
	if tools.Newer(msg.release.Version, m.Version) {
		switch err := msg.release.Installable(); {
		case errors.Is(err, tools.ErrNoFiles):
			m.say(m.tx.NotYet, "")
			return // so the first screen asks again soon
		case errors.Is(err, tools.ErrOpen):
			m.say(m.tx.NotLocked, "")
		case err != nil:
			m.say(m.tx.NotHere, "")
		default:
			m.release = msg.release
		}
	}
	m.Settings.Update.Checked, m.Settings.Update.Found = time.Now(), ""
	if m.release != nil {
		m.Settings.Update.Found = m.release.Version
	}
	_ = m.Settings.Save()
}

// unanswered tells whether asking again could help.
func (m *Model) unanswered() bool {
	return m.release == nil && (m.note == m.tx.SeekFailed || m.note == m.tx.NotYet)
}

func (m *Model) keyNews(k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "enter":
		switch {
		case m.unanswered():
			return m.seek()
		case m.release != nil && m.update == nil && m.setup == nil:
			return m.installUpdate()
		}
	case "esc":
		if m.update != nil {
			m.stop() // the result is dropped, and the old version stays
			m.update = nil
			return nil
		}
		if m.release != nil && m.failed == nil {
			m.Settings.Update.Later = time.Now().Add(newsLater)
			m.Settings.Update.PutOff = m.release.Version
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
	var right []string
	switch {
	case m.release != nil:
		right = []string{strong(th.gold, tx.NewVersion), paint(th.muted, tx.FromTo(m.Version, m.release.Version)), ""}
		right = append(right, m.notes(m.release, l, len(right))...)
	case m.seeking:
		right = []string{strong(th.gold, "Apolo"), m.shimmer(tx.Seeking)}
	case m.note != (i18n.Message{}):
		right = m.complaint(m.note, m.detail, l.main)
	default:
		right = []string{strong(th.gold, tx.UpToDate), paint(th.muted, tx.YouHave(m.Version))}
		if m.latest != nil && m.latest.Version == m.Version {
			right = append(right, "", strong(th.text, tx.ThisOne))
			right = append(right, m.notes(m.latest, l, len(right))...)
		}
	}
	body = right
	if l.art > 0 {
		var sun []string
		sun, pics = m.sun(l.art, l.art/2)
		body = beside(sun, middle(right, l.art/2), l.art, l.gap)
	}
	switch {
	case m.update != nil:
		body = append(body, "")
		body = append(body, m.waiting(m.update, tx.Updating, tx.UpdatingWhy, l.w, m.h-len(body)-3)...)
		return body, m.hints(l, "esc", tx.Keys.Cancel), pics
	case m.release == nil:
		enter := ""
		if m.unanswered() {
			enter = tx.Keys.Retry
		}
		return body, m.hints(l, "enter", enter, "esc", tx.Keys.Back), pics
	}
	later := tx.Keys.Later
	if m.failed != nil {
		later = tx.Keys.Back
		body = append(append(body, ""), m.complaint(tx.UpdateFailed, m.failed.Error(), l.w)...)
	}
	if m.setup != nil {
		// The tools come first, because the new version would cut them short.
		body = append(body, "")
		body = append(body, m.waiting(m.setup, tx.Preparing, tx.PreparingWhy, l.w, m.h-len(body)-2)...)
		return body, m.hints(l, "esc", later), pics
	}
	button := m.click(pill(th.onGold, th.gold, tx.Keys.Update), func() tea.Cmd { return m.key(named("enter")) })
	return body, append([]string{button + "  " + paint(th.faint, "enter"), ""}, m.hints(l, "esc", later)...), pics
}

// notes is what changed in a release, below some lines that are there already.
func (m *Model) notes(r *tools.Release, l layout, above int) (out []string) {
	rows := max(4, l.art/2-above)
	for _, s := range r.News(m.tx.NewsTitle) {
		lines := wrap(s, l.main-2, 3)
		if rows -= len(lines); rows < 0 {
			break
		}
		for i, line := range lines {
			dot := "  "
			if i == 0 {
				dot = paint(m.th.gold, "•") + " "
			}
			out = append(out, dot+paint(m.th.text, line))
		}
	}
	return out
}
