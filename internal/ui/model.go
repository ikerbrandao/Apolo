// Package ui is the terminal interface of Apolo.
package ui

import (
	"context"
	"errors"
	"image"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"

	"github.com/ikerbrandao/Apolo/internal/art"
	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/history"
	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/platform"
	"github.com/ikerbrandao/Apolo/internal/settings"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

type screen int

const (
	home screen = iota
	looking
	asking
	options
	tracks
	folders
	working
	finished
	news
	tagging
	installing
)

// Options is what the interface needs to start.
type Options struct {
	Version  string
	Link     string // from the command line, may be empty
	Text     *i18n.Text
	Settings *settings.Settings
	History  *history.History
	Box      tools.Box
	Setup    bool // download the tools and leave
	Plain    bool // use only symbols that every console font has
	Still    bool // no animations
}

// Model is the whole interface.
type Model struct {
	Options
	tx  *i18n.Text
	th  *theme
	gl  glyphs
	w   int
	h   int
	scr screen

	now     time.Time
	born    time.Time // when the current sunrise started
	ticking bool
	blurred bool

	eng     *engine.Engine
	finding bool // the tools are being looked for
	setup   *setup
	noTools error
	risen   *setup // a complete installation, for the moment before Apolo leaves
	since   time.Time

	input  field
	burst  burst
	mouse  pointer
	pics   gallery
	turned float64 // how many times the record has turned
	clip   string  // a link found in the clipboard
	used   string  // the last link taken from it
	note   i18n.Message
	detail string
	locked bool // the note is about a site that wants a login

	link   engine.Link
	target string // the address being looked up
	list   bool
	choice int // cursor of the asking screen

	seq    int // drops answers to questions nobody is waiting for
	cancel context.CancelFunc
	ending sync.WaitGroup // canceled downloads that are still cleaning up

	media *engine.Media
	cover image.Image
	row   int
	picks []bool
	cur   int // cursor of the track list
	shelf shelf
	open  func(dir, file string) error // shows a folder

	leaving bool // Apolo asks whether to close
	stay    bool // the cursor is on "stay"

	decided bool // the user chose tracks by hand
	fold    browser
	edit    editor
	job     *job

	release *tools.Release // a newer Apolo
	update  *setup         // set while it is being installed
	failed  error          // why that did not work
	Restart bool           // the new version is in place and wants to start

	saved   int // songs saved since Apolo opened
	savedIn string
}

// setup is a download of the tools, or of a new version.
type setup struct {
	done, total atomic.Int64
	shown       float64
}

func (s *setup) portion() float64 {
	if t := s.total.Load(); t > 0 {
		return float64(s.done.Load()) / float64(t)
	}
	return 0
}

type (
	frameMsg time.Time
	clipMsg  string
	toolsMsg struct{ eng *engine.Engine } // nil when something is missing
	setupMsg struct {
		eng *engine.Engine
		err error
	}
	refreshMsg struct {
		eng *engine.Engine
		err error
	}
	probeMsg struct {
		seq   int
		media *engine.Media
		err   error
	}
	coverMsg struct {
		media *engine.Media
		img   image.Image
	}
)

// New builds the interface.
func New(o Options) *Model {
	now := time.Now()
	return &Model{
		Options: o, tx: o.Text, gl: glyphSet(o.Plain), th: darkTheme(art.Hex(0x0C0C0C)),
		now: now, born: now, w: 80, h: 24, open: platform.Open,
	}
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor, tea.RequestImageSupport, m.tick()}
	if m.Setup {
		m.scr = installing
		return tea.Batch(append(cmds, m.install())...)
	}
	// The first screen does not wait for any of this.
	m.finding = true
	cmds = append(cmds, readClipboard, m.find(), m.lookForNews())
	if m.Link != "" {
		m.input.set(m.Link)
		cmds = append(cmds, m.submit(m.Link))
	}
	return tea.Batch(cmds...)
}

func readClipboard() tea.Msg {
	s, err := clipboard.ReadAll()
	if err != nil || len(s) > 4096 {
		return clipMsg("")
	}
	return clipMsg(s)
}

func (m *Model) find() tea.Cmd {
	box := m.Box
	return func() tea.Msg {
		eng, ok := box.Find()
		if !ok {
			eng = nil
		}
		return toolsMsg{eng}
	}
}

// install downloads the tools. The installer has done it already, unless Apolo
// came to this computer in another way.
func (m *Model) install() tea.Cmd {
	s := &setup{}
	m.setup, m.noTools = s, nil
	box, warm := m.Box, m.Setup
	return tea.Batch(m.tick(), func() tea.Msg {
		box.Clean()
		eng, err := box.Setup(context.Background(), func(done, total int64) {
			s.done.Store(done)
			s.total.Store(total)
		})
		if err == nil && warm {
			tools.Warm(context.Background(), eng)
		}
		return setupMsg{eng, err}
	})
}

// tidy removes what earlier runs left behind, and then looks for a new yt-dlp
// once a day. In this order, nothing that is new or in use gets removed.
func (m *Model) tidy() tea.Cmd {
	box, stale := m.Box, time.Since(m.Settings.Checked) > 24*time.Hour
	return func() tea.Msg {
		box.Clean()
		tools.CleanSelf()
		engine.Sweep()
		if !stale {
			return nil
		}
		eng, err := box.Refresh(context.Background())
		return refreshMsg{eng, err}
	}
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		bg := art.FromColor(msg.Color)
		if msg.IsDark() {
			m.th = darkTheme(bg)
		} else {
			m.th = lightTheme(bg)
		}
	case tea.ImageSupportMsg:
		m.terminal(msg)
		return m, m.tick()
	case tea.ModeReportMsg:
		m.mode(msg)
	case tea.FocusMsg:
		m.blurred = false
		return m, tea.Batch(readClipboard, m.tick())
	case tea.BlurMsg:
		m.blurred = true
	case clipMsg:
		m.clip = ""
		if l, err := engine.ParseLink(string(msg)); err == nil && l.URL != m.used {
			m.clip = l.URL
		}
	case frameMsg:
		m.ticking = false
		passed := time.Time(msg).Sub(m.now)
		m.now = time.Time(msg)
		m.animate(passed)
		if m.risen != nil && m.now.Sub(m.since) > dawnStays {
			return m, m.quit()
		}
		return m, m.tick()
	case toolsMsg:
		m.finding = false
		if msg.eng == nil {
			return m, m.install()
		}
		return m, tea.Batch(m.equipped(msg.eng), m.tidy())
	case setupMsg:
		return m, m.toolsReady(msg)
	case refreshMsg:
		if msg.err == nil {
			m.Settings.Checked = time.Now()
			_ = m.Settings.Save()
			if msg.eng != nil {
				m.eng = msg.eng
			}
		}
	case newsMsg:
		m.learn(msg)
	case updateMsg:
		return m, m.updated(msg)
	case probeMsg:
		return m, m.found(msg)
	case coverMsg:
		if msg.media == m.media {
			m.cover = msg.img
		}
	case eventMsg:
		return m, m.progress(msg)
	case tea.PasteMsg:
		return m, m.paste(msg.Content)
	case tea.KeyPressMsg:
		if msg.String() == "enter" && m.burst.running(time.Now()) {
			return m, nil // the line break at the end of what was pasted
		}
		cmd := m.key(msg)
		m.restock()
		return m, tea.Batch(cmd, m.burst.key(msg, time.Now()))
	case tea.MouseClickMsg:
		cmd := m.mouseDown(msg.Mouse())
		m.restock()
		return m, cmd
	case tea.MouseMotionMsg:
		m.mouseMove(msg.Mouse())
	case tea.MouseReleaseMsg:
		m.mouse.drag = nil
	case tea.MouseWheelMsg:
		m.wheel(msg.Mouse())
	case burstMsg:
		m.burstEnded(msg)
	}
	return m, nil
}

func (m *Model) key(k tea.KeyPressMsg) tea.Cmd {
	if m.leaving {
		return m.keyLeaving(k)
	}
	if f := m.typing(); f != nil && f.selected() != "" {
		switch s := f.selected(); k.String() {
		case "ctrl+x":
			f.insert("")
			return write(s)
		case "ctrl+c":
			f.move(f.pos, false)
			return write(s)
		}
	}
	if k.String() == "ctrl+c" {
		if m.scr == installing {
			return m.quit()
		}
		return m.leave()
	}
	switch m.scr {
	case home:
		return m.keyHome(k)
	case looking:
		if k.String() == "esc" {
			m.goHome()
		}
	case asking:
		return m.keyAsking(k)
	case options:
		return m.keyOptions(k)
	case tracks:
		m.keyTracks(k)
	case folders:
		m.keyFolders(k)
	case working:
		return m.keyWorking(k)
	case finished:
		return m.keyFinished(k)
	case news:
		return m.keyNews(k)
	case tagging:
		return m.keyTags(k)
	}
	return nil
}

func (m *Model) quit() tea.Cmd {
	m.stop()
	return tea.Quit
}

// stop ends whatever is running in the background.
func (m *Model) stop() {
	m.seq++
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	if m.scr == working {
		// The workers may be waiting to report; let them go.
		events := m.job.events
		m.ending.Go(func() {
			for range events {
			}
		})
	}
}

// Close waits a moment for canceled downloads to remove their files. Call it
// after the interface has ended.
func (m *Model) Close() {
	m.stop()
	done := make(chan struct{})
	go func() {
		m.ending.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
}

// tick schedules the next frame, at a pace that suits what is on screen.
// Screens that do not move cost nothing.
func (m *Model) tick() tea.Cmd {
	if m.ticking {
		return nil
	}
	every := time.Duration(0)
	switch {
	case m.scr == looking && m.pics.sharp:
		every = 100 * time.Millisecond
	case m.scr == working || m.scr == looking || m.scr == news && m.update != nil:
		every = 40 * time.Millisecond
	case m.scr == finished && m.job != nil && m.now.Sub(m.job.ended) < 3*time.Second:
		every = 40 * time.Millisecond
	case m.scr == installing && m.now.Sub(m.born) < 2500*time.Millisecond:
		every = 33 * time.Millisecond
		if m.pics.sharp {
			every = 80 * time.Millisecond
		}
	case (m.scr == home || m.scr == asking || m.scr == news || m.scr == installing || m.leaving) && !m.blurred && m.lively():
		every = 80 * time.Millisecond
		if m.pics.sharp {
			every = lap / reelLen
		}
	}
	if m.Still && every > 0 {
		every = 0
		if m.scr == working || m.scr == looking || m.setup != nil || m.update != nil {
			every = 250 * time.Millisecond
		}
	}
	if every == 0 && m.setup != nil {
		every = 250 * time.Millisecond
	}
	if every == 0 {
		return nil
	}
	m.ticking = true
	return tea.Tick(every, func(t time.Time) tea.Msg { return frameMsg(t) })
}

// animate moves displayed numbers toward the real ones.
func (m *Model) animate(passed time.Duration) {
	if m.lively() && m.rising() == 1 {
		turn := lap
		if m.scr == looking {
			turn = lap / 2
		}
		m.turned += min(0.2, float64(passed)/float64(turn))
	}
	// The same speed at any number of frames per second.
	step := 1 - math.Pow(0.78, float64(passed)/float64(40*time.Millisecond))
	ease := func(shown *float64, real float64) {
		if m.Still {
			*shown = real
			return
		}
		*shown += (real - *shown) * step
		if real-*shown < 0.001 {
			*shown = real
		}
	}
	if m.setup != nil {
		ease(&m.setup.shown, m.setup.portion())
	}
	if m.risen != nil {
		ease(&m.risen.shown, 1)
	}
	if m.update != nil {
		ease(&m.update.shown, m.update.portion())
	}
	if m.job != nil {
		ease(&m.job.shown, m.job.portion())
		for _, t := range m.job.items {
			ease(&t.shown, t.pct)
		}
	}
}

// seconds is the clock of all animations.
func (m *Model) seconds() float64 {
	if m.Still {
		return 0
	}
	return m.now.Sub(m.born).Seconds()
}

// toolsReady continues after a download of the tools.
func (m *Model) toolsReady(msg setupMsg) tea.Cmd {
	s := m.setup
	m.setup, m.noTools = nil, msg.err
	if msg.err != nil {
		if m.scr == installing {
			return m.quit()
		}
		if m.scr == looking || errors.Is(msg.err, tools.ErrNoFFmpeg) {
			m.goHome()
			m.complainTools()
		}
		return nil
	}
	m.Settings.Checked = time.Now()
	_ = m.Settings.Save()
	if m.scr == installing {
		m.eng = msg.eng
		if !m.lively() {
			return m.quit()
		}
		m.risen, m.since = s, m.now // the sun gets to the end
		m.risen.total.Store(0)      // without a number
		return m.tick()
	}
	return m.equipped(msg.eng)
}

// equipped goes on with a link that was waiting for the tools.
func (m *Model) equipped(eng *engine.Engine) tea.Cmd {
	m.eng = eng
	if m.scr == looking {
		return m.look()
	}
	return nil
}

func (m *Model) complainTools() { m.say(m.trouble()) }

func (m *Model) trouble() (msg i18n.Message, detail string) {
	if errors.Is(m.noTools, tools.ErrNoFFmpeg) {
		how := "sudo apt install ffmpeg"
		if runtime.GOOS == "darwin" {
			how = "brew install ffmpeg"
		}
		return m.tx.NoFFmpeg(how), ""
	}
	if m.scr == installing {
		msg = m.tx.InstallLater
	} else {
		msg = m.tx.PreparingFailed
	}
	if m.noTools != nil {
		detail = m.noTools.Error()
	}
	return msg, detail
}

// folder is the setting for where files go. Songs and videos have one each.
func (m *Model) folder() *string {
	if m.Settings.Video {
		return &m.Settings.VideoDir
	}
	return &m.Settings.Dir
}

// dir is the folder the files will go to; playlists get their own.
func (m *Model) dir() string {
	if m.media != nil && m.media.List {
		return filepath.Join(*m.folder(), platform.FolderName(m.media.Title))
	}
	return *m.folder()
}

// Trouble is why the tools are not all there after a setup, or nothing.
func (m *Model) Trouble() string {
	if m.eng != nil {
		return ""
	}
	msg, detail := m.trouble()
	var b strings.Builder
	for _, s := range []string{msg.What, msg.Fix, detail} {
		if s != "" {
			b.WriteString("  " + s + "\n")
		}
	}
	return b.String()
}

// Goodbye is printed after the interface closes, so that something useful
// stays on screen.
func (m *Model) Goodbye() string {
	if m.saved == 0 {
		return ""
	}
	return "\n  " + strong(m.th.gold, "Apolo") + "  " + m.tx.Saved(m.saved, m.Settings.Video) + " " + m.savedIn + "\n\n"
}

// layout is the grid every screen is built on: artwork on the left, words on
// the right.
type layout struct {
	w    int // width of the whole block
	art  int // width of the artwork in cells, 0 when it does not fit
	gap  int
	main int // width of the column on the right
}

func (m *Model) layout() layout {
	l := layout{gap: 4, main: art.WordmarkWidth}
	switch {
	case m.w >= 98 && m.h >= 30:
		l.art, l.main = 30, 61
	case m.w >= 88 && m.h >= 28:
		l.art = 28
	case m.w >= 84 && m.h >= 26:
		l.art = 24
	case m.w >= 78 && m.h >= 22:
		l.art = 20
		l.gap = 3
	default:
		l.gap = 0
		l.main = max(20, min(76, m.w-4))
	}
	l.w = l.art + l.gap + l.main
	if m.media != nil && !m.leaving && l.main > art.WordmarkWidth && l.art > 0 {
		// Covers of videos are wide, and the words next to them short.
		l.art, l.main = l.art+l.main-art.WordmarkWidth, art.WordmarkWidth
	}
	return l
}

// top is the space above every screen. It only depends on the window, so
// nothing jumps when one screen gives way to the next. View takes some of it
// away when a message would not fit otherwise.
func (m *Model) top() int { return max(0, min(3, (m.h-18)/3)) }

// View implements tea.Model.
func (m *Model) View() tea.View {
	var body, foot []string
	var pics []tea.Image
	m.mouse.zones = m.mouse.zones[:0]
	l := m.layout()
	switch scr := m.scr; {
	case m.leaving:
		body, foot, pics = m.viewLeaving(l)
	case scr == home, scr == looking, scr == asking:
		body, foot, pics = m.viewHome(l)
	case scr == options:
		body, foot, pics = m.viewOptions(l)
	case scr == tracks:
		body, foot = m.viewTracks(l)
	case scr == folders:
		body, foot = m.viewFolders(l)
	case scr == working, scr == finished:
		body, foot, pics = m.viewJob(l)
	case scr == news:
		body, foot, pics = m.viewNews(l)
	case scr == tagging:
		body, foot, pics = m.viewTags(l)
	case scr == installing:
		body, foot, pics = m.viewInstall(l)
	}

	left := max(1, (m.w-l.w)/2)
	top := max(0, min(m.top(), m.h-len(body)-len(foot)-1))
	indent := strings.Repeat(" ", left)
	var b strings.Builder
	room := max(0, m.h-top-len(foot)-1)
	if len(body) > room {
		body = body[:room]
	}
	b.WriteString(strings.Repeat("\n", top))
	for y, s := range append(append(body, ""), foot...) {
		if s != "" {
			b.WriteString(m.place(indent+fit(s, m.w-left), top+y))
		}
		b.WriteByte('\n')
	}
	for i := range pics {
		pics[i].X += left
		pics[i].Y += top
	}

	v := tea.NewView(strings.TrimSuffix(b.String(), "\n"))
	v.AltScreen = true
	v.ReportFocus = true
	v.MouseMode = tea.MouseModeCellMotion
	v.Images = pics
	v.WindowTitle = "Apolo"
	if m.scr == installing && m.setup != nil {
		v.ProgressBar = tea.NewProgressBar(tea.ProgressBarDefault, int(m.setup.portion()*100))
	}
	if m.job != nil && m.scr == working {
		p := int(m.job.portion() * 100)
		v.ProgressBar = tea.NewProgressBar(tea.ProgressBarDefault, p)
		v.WindowTitle = percent(m.job.portion()) + "  Apolo"
	}
	return v
}

// hints renders keyboard help such as "enter download   esc back". Clicking
// one is the same as pressing the key.
func (m *Model) hints(l layout, pairs ...string) []string {
	var lines []string
	line := ""
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			continue
		}
		s := paint(m.th.text, pairs[i]) + " " + paint(m.th.faint, pairs[i+1])
		if line != "" && width(line)+3+width(s) > l.w {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += "   "
		}
		if key := pairs[i]; key != "↑↓" && key != "←→" {
			s = m.click(s, func() tea.Cmd { return m.key(named(key)) })
		}
		line += s
	}
	return append(lines, line)
}

// complaint renders what went wrong and what to do about it.
func (m *Model) complaint(msg i18n.Message, detail string, w int) []string {
	var out []string
	for _, s := range wrap(msg.What, w, 2) {
		out = append(out, strong(m.th.bad, s))
	}
	for _, s := range wrap(msg.Fix, w, 2) {
		out = append(out, paint(m.th.text, s))
	}
	if detail != "" {
		for _, s := range wrap(m.tx.Detail+": "+detail, w, 2) {
			out = append(out, paint(m.th.faint, s))
		}
		// The mouse cannot select it, so there is a button instead.
		out = append(out, m.click(paint(m.th.gold, m.tx.Copy), func() tea.Cmd { return write(detail) }))
	}
	return out
}

// Motionless tells whether the user asked programs not to animate.
func Motionless() bool {
	return os.Getenv("APOLO_STILL") != "" || os.Getenv("NO_MOTION") != "" || os.Getenv("REDUCE_MOTION") != ""
}
