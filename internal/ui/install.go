package ui

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/art"
	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

// installer is what "apolo --setup" shows: a bar, below what is already in
// the terminal.
type installer struct {
	setup
	tx     *i18n.Text
	th     *theme
	plain  bool
	w      int
	run    func() error
	cancel context.CancelFunc
	over   bool
	err    error
}

type installedMsg struct{ err error }

// Install downloads what is missing of the tools.
func Install(o Options) error {
	if _, ok := o.Box.Find(); ok {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := &installer{tx: o.Text, th: darkTheme(art.Hex(0x0C0C0C)), plain: o.Plain, w: 80, cancel: cancel}
	m.run = func() error {
		o.Box.Clean()
		eng, err := o.Box.Setup(ctx, m.report)
		if err == nil {
			tools.Warm(ctx, eng)
		}
		return err
	}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		return err
	}
	return m.err
}

func (m *installer) tick() tea.Cmd {
	return tea.Tick(50*time.Millisecond, func(t time.Time) tea.Msg { return frameMsg(t) })
}

// Init implements tea.Model.
func (m *installer) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, m.tick(), func() tea.Msg { return installedMsg{m.run()} })
}

// Update implements tea.Model.
func (m *installer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = msg.Width
	case tea.BackgroundColorMsg:
		m.th = themeFor(msg)
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.cancel()
		}
	case frameMsg:
		// The sizes of the files come in one by one, so there is less done at
		// first than it seemed. Unpacking them comes after the last byte.
		m.shown = max(m.shown, min(0.99, m.portion()))
		return m, m.tick()
	case installedMsg:
		m.over, m.err = true, msg.err
		if msg.err == nil {
			m.shown = 1
		}
		return m, tea.Quit
	}
	return m, nil
}

// View implements tea.Model.
func (m *installer) View() tea.View {
	const indent, most = 2, 40
	text := "  " + strong(m.th.gold, percent(m.shown))
	if total := m.total.Load(); total > 0 {
		if s := text + "  " + paint(m.th.muted, m.tx.Of(size(m.done.Load()), size(total))); indent+most+width(s) < m.w {
			text = s
		}
	}
	w := max(1, min(most, m.w-indent-width(text)-1))
	// When the program ends, the last line is lost, so that is an empty one.
	v := tea.NewView("\n" + strings.Repeat(" ", indent) + art.Bar(w, m.shown, m.th.gold, m.th.night, m.plain) + text + "\n\n")
	if !m.over {
		v.ProgressBar = tea.NewProgressBar(tea.ProgressBarDefault, int(m.shown*100))
	}
	return v
}

// Trouble explains why the tools are not all there after Install.
func Trouble(tx *i18n.Text, err error) string {
	msg, detail := toolTrouble(tx, err, tx.InstallLater)
	if errors.Is(err, context.Canceled) {
		detail = ""
	}
	var b strings.Builder
	for _, s := range []string{msg.What, msg.Fix, detail} {
		if s != "" {
			b.WriteString("  " + s + "\n")
		}
	}
	return b.String()
}

// toolTrouble is what to say about an error of the tools: usual, unless there
// is something to be done about it.
func toolTrouble(tx *i18n.Text, err error, usual i18n.Message) (msg i18n.Message, detail string) {
	if errors.Is(err, tools.ErrNoFFmpeg) {
		how := "sudo apt install ffmpeg"
		if runtime.GOOS == "darwin" {
			how = "brew install ffmpeg"
		}
		return tx.NoFFmpeg(how), ""
	}
	if err != nil {
		detail = err.Error()
	}
	return usual, detail
}
