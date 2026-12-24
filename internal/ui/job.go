package ui

import (
	"context"
	"fmt"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/art"
	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/platform"
)

// job is a running or finished download.
type job struct {
	seq     int
	events  <-chan engine.Event
	items   []*item
	byTrack map[int]*item
	dir     string
	height  int // the limit for videos
	began   time.Time
	shown   float64 // progress on screen, which trails the real one smoothly
	sure    bool    // esc was pressed once
}

type item struct {
	track   int
	title   string
	stage   engine.Stage
	pct     float64
	shown   float64
	bytes   int64
	total   int64
	speed   float64
	path    string
	lyrics  bool
	problem *engine.Problem
}

type eventMsg struct {
	seq  int
	ev   engine.Event
	open bool
}

// begin downloads the given tracks.
func (m *Model) begin(picks []int) tea.Cmd {
	if len(picks) == 0 {
		return nil
	}
	m.stop()
	_ = m.Settings.Save()
	s := m.Settings
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	j := &job{seq: m.seq, dir: m.dir(), began: time.Now(), byTrack: map[int]*item{}}
	m.shelf = m.survey() // the last download may have changed it
	replace := map[int]string{}
	for _, i := range picks {
		if old := m.shelf.files[i]; !m.History.Others(m.media.Tracks[i].IDs, old) {
			replace[i] = old
		}
		it := &item{track: i, title: m.label(i)}
		j.items = append(j.items, it)
		j.byTrack[i] = it
	}
	choice := engine.Choice{Video: s.Video, Audio: s.Audio, Lyrics: s.Lyrics}
	if s.Video {
		choice.Height = m.height()
	}
	j.height = choice.Height
	j.events = m.eng.With(s.Browser, s.Logins...).Download(ctx, engine.Batch{
		Media: m.media, Picks: picks, Dir: j.dir, Choice: choice, Replace: replace, Numbers: m.prefixes(picks),
	})
	m.job, m.scr = j, working
	return tea.Batch(m.tick(), j.next())
}

func (j *job) next() tea.Cmd {
	return func() tea.Msg {
		ev, open := <-j.events
		return eventMsg{j.seq, ev, open}
	}
}

func (m *Model) progress(msg eventMsg) tea.Cmd {
	j := m.job
	if j == nil || msg.seq != j.seq || m.scr != working {
		return nil
	}
	if !msg.open {
		return m.finish()
	}
	it, ev := j.byTrack[msg.ev.Track], msg.ev
	it.stage, it.speed = ev.Stage, ev.Speed
	switch ev.Stage {
	case engine.Looking:
		it.pct = 0
	case engine.Failed:
		it.problem, it.pct = ev.Problem, 1
	case engine.Finished:
		it.pct = 1
	default:
		// A full bar means that the song is there, and not only downloaded.
		it.pct = max(it.pct, min(0.99, ev.Percent))
	}
	if ev.Total > 0 {
		it.bytes, it.total = ev.Bytes, ev.Total
	}
	if ev.Path != "" {
		it.path, it.lyrics = ev.Path, ev.Lyrics
		_ = m.History.Add(m.media.Tracks[it.track].IDs, ev.Path, j.height)
		if m.media.List {
			_ = m.History.Keep(m.media.IDs, j.dir)
		}
	}
	return j.next()
}

func (m *Model) finish() tea.Cmd {
	j := m.job
	m.scr = finished
	if m.Still {
		j.shown = j.portion() // no more frames will come
	}
	done := len(j.with(engine.Finished))
	m.saved += done
	m.savedIn = j.dir
	title := m.tx.NothingSaved
	if done > 0 {
		title = m.tx.Saved(done, m.Settings.Video) + " " + platform.Tidy(j.dir)
	}
	return tea.Batch(m.tick(), tea.SendNotification(tea.Notification{
		Title: "Apolo", Body: title, OnlyWhenUnfocused: true,
	}))
}

func (j *job) with(s engine.Stage) []*item {
	var out []*item
	for _, it := range j.items {
		if it.stage == s {
			out = append(out, it)
		}
	}
	return out
}

// locked tells whether a login may save some of the tracks that failed.
func (j *job) locked() bool {
	return slices.ContainsFunc(j.with(engine.Failed), func(it *item) bool { return it.problem.Reason.WantsLogin() })
}

func (j *job) portion() float64 {
	sum := 0.0
	for _, it := range j.items {
		sum += it.pct
	}
	return sum / float64(len(j.items))
}

func (m *Model) keyWorking(k tea.KeyPressMsg) tea.Cmd {
	if k.String() != "esc" {
		m.job.sure = false
		return nil
	}
	if !m.job.sure {
		m.job.sure = true
		return nil
	}
	m.stop()
	if done := len(m.job.with(engine.Finished)); done > 0 {
		m.saved += done
		m.savedIn = m.job.dir
	}
	m.job, m.scr, m.row = nil, options, rowGo
	m.shelf = shelf{} // some may be there now
	return nil
}

func (m *Model) keyFinished(k tea.KeyPressMsg) tea.Cmd {
	j := m.job
	switch k.String() {
	case "enter", "esc":
		m.input.set("")
		m.goHome()
		return tea.Batch(readClipboard, m.tick())
	case "o":
		if done := j.with(engine.Finished); len(done) > 0 {
			file := ""
			if len(done) == 1 {
				file = done[0].path
			}
			_ = m.open(j.dir, file)
		}
	case "ctrl+l":
		if j.locked() {
			return m.signIn()
		}
	case "r":
		var again []int
		for _, it := range j.with(engine.Failed) {
			again = append(again, it.track)
		}
		return m.begin(again)
	case "q":
		return m.leave()
	}
	return nil
}

func (m *Model) viewJob(l layout) (body, foot []string, pics []tea.Image) {
	j, th, tx := m.job, m.th, m.tx
	w := l.main
	right := m.heading(w, 2)
	if len(right) < 3 {
		right = append(right, "")
	}
	right = append(right, "")
	bar := m.bar(w, j.shown)
	if m.scr == finished && len(j.with(engine.Finished)) == 0 {
		bar = art.Bar(w, j.shown, m.th.bad, m.th.night, m.Plain)
	}
	right = append(right, bar, "")

	over := m.scr == finished
	if over {
		right = append(right, m.summary(w)...)
	} else {
		right = append(right, m.numbers(w)...)
	}

	left, pics := m.artwork(l)
	body = right
	if l.art > 0 {
		body = beside(left, right, l.art, l.gap)
	}

	failed := j.with(engine.Failed)
	if over {
		done := j.with(engine.Finished)
		if len(j.items) > 1 {
			body = append(body, m.failures(failed, l.w)...)
		}
		if j.locked() {
			var why []string
			why, foot = m.offer(l.w)
			body = append(append(body, ""), why...)
		}
		open, retry := "", ""
		if len(done) > 0 {
			open = tx.Keys.OpenFolder
		}
		if len(failed) > 0 {
			retry = tx.Keys.Retry
		}
		return body, append(foot, m.hints(l, "enter", tx.Keys.Another, "o", open, "r", retry, "esc", tx.Keys.Home)...), pics
	}

	if len(j.items) > 1 {
		body = append(body, "")
		body = append(body, m.queue(l.w, m.h-m.top()-len(body)-3)...)
	}
	if j.sure {
		again := func() tea.Cmd { return m.key(named("esc")) }
		return body, []string{m.click(strong(th.gold, tx.SureCancel), again)}, pics
	}
	return body, m.hints(l, "esc", tx.Keys.Cancel), pics
}

// numbers are the facts under the bar while it fills up.
func (m *Model) numbers(w int) []string {
	j, th, tx := m.job, m.th, m.tx
	speed := 0.0
	for _, it := range j.with(engine.Downloading) {
		speed += it.speed
	}
	left := ""
	if len(j.items) > 1 {
		if p, passed := j.portion(), time.Since(j.began); p > 0.04 && p < 1 {
			left = tx.Left(span(time.Duration(float64(passed) * (1 - p) / p)))
		}
		done := len(j.with(engine.Finished)) + len(j.with(engine.Failed))
		return []string{
			spread(strong(th.gold, percent(j.shown))+"  "+paint(th.text, tx.DoneOf(done, len(j.items))), paint(th.muted, left), w),
			paint(th.faint, rate(speed)),
		}
	}
	it := j.items[0]
	facts := ""
	if it.stage == engine.Downloading {
		if it.total > 0 {
			facts = tx.Of(size(it.bytes), size(it.total))
		}
		if it.speed > 0 && it.total > it.bytes {
			left = tx.Left(span(time.Duration(float64(it.total-it.bytes) / it.speed * float64(time.Second))))
		}
	}
	return []string{
		spread(strong(th.gold, percent(j.shown))+"  "+paint(th.text, tx.Stages[it.stage]), paint(th.muted, left), w),
		spread(paint(th.faint, facts), paint(th.faint, rate(speed)), w),
	}
}

func rate(speed float64) string {
	if speed <= 0 {
		return ""
	}
	return size(int64(speed)) + "/s"
}

// summary says what was saved and where.
func (m *Model) summary(w int) []string {
	j, th, tx := m.job, m.th, m.tx
	done, failed := j.with(engine.Finished), j.with(engine.Failed)
	if len(done) == 0 {
		if len(j.items) == 1 {
			p := failed[0].problem
			detail := ""
			if p.Reason == engine.Unknown {
				detail = p.Detail
			}
			return m.complaint(tx.Reasons[p.Reason], detail, w)
		}
		return []string{strong(th.bad, tx.NothingSaved)}
	}
	out := []string{
		strong(th.good, m.gl.check+" "+tx.Ready) + "  " + paint(th.text, tx.Saved(len(done), m.Settings.Video)),
		paint(th.gold, fitPath(platform.Tidy(j.dir), w)),
	}
	if m.Settings.Lyrics && !m.Settings.Video {
		n := 0
		for _, it := range done {
			if it.lyrics {
				n++
			}
		}
		out = append(out, paint(th.muted, tx.WithLyrics(n, len(done))))
	}
	return out
}

// failures lists the tracks of a playlist that were left behind.
func (m *Model) failures(failed []*item, w int) []string {
	if len(failed) == 0 {
		return nil
	}
	th, tx := m.th, m.tx
	out := []string{"", strong(th.bad, tx.NotSaved(len(failed)))}
	rows := max(1, m.h-26)
	if why := halted(failed); why != nil {
		for _, s := range wrap(tx.Halted+" "+tx.Reasons[why.Reason].Fix, w, 2) {
			out = append(out, paint(th.text, s))
			rows = max(1, rows-1)
		}
	}
	for i, it := range failed {
		if i == rows && len(failed) > rows+1 {
			return append(out, "  "+paint(th.faint, fmt.Sprintf("+ %d", len(failed)-i)))
		}
		why := paint(th.faint, tx.Reasons[it.problem.Reason].What)
		out = append(out, spread("  "+paint(th.text, it.title), why, w))
	}
	return out
}

// halted tells why some tracks were not even tried, or nil if all of them were.
func halted(failed []*item) *engine.Problem {
	var why *engine.Problem
	later := false
	for _, it := range failed {
		later = later || it.problem.Reason == engine.Later
		if it.problem.Reason.Shared() {
			why = it.problem
		}
	}
	if !later {
		return nil
	}
	return why
}

// queue lists the tracks of a playlist around the ones in progress.
func (m *Model) queue(w, rows int) []string {
	j, th, tx := m.job, m.th, m.tx
	cur := len(j.items) - 1
	for i, it := range j.items {
		if it.stage < engine.Finished {
			cur = i
			break
		}
	}
	from, to := window(cur+1, len(j.items), max(2, rows-1))
	var out []string
	for _, it := range j.items[from:to] {
		icon, name, side := paint(th.faint, " "), paint(th.faint, it.title), paint(th.faint, clock(m.media.Tracks[it.track].Duration))
		switch it.stage {
		case engine.Finished:
			icon, name = paint(th.good, m.gl.check), paint(th.muted, it.title)
		case engine.Failed:
			icon, name = paint(th.bad, "×"), paint(th.muted, it.title)
			side = paint(th.bad, tx.Stages[engine.Failed])
		case engine.Looking, engine.Downloading, engine.Converting, engine.Tagging, engine.Reading:
			icon, name = paint(th.gold, "›"), paint(th.text, it.title)
			side = paint(th.gold, percent(it.shown))
			if it.stage != engine.Downloading {
				side = paint(th.muted, tx.Stages[it.stage])
			}
		}
		out = append(out, spread(icon+" "+name, side, w))
	}
	return append(out, m.more(from, len(j.items)-to))
}
