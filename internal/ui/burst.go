package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// burst recognizes pasted text in consoles that do not announce it, such as the
// classic Windows one: it arrives as keys pressed faster than anyone types.
type burst struct {
	text string
	last time.Time
	seq  int
}

// burstMsg says that a burst may be over. It is, if no key came after it.
type burstMsg int

const (
	burstGap  = 40 * time.Millisecond
	burstOver = 150 * time.Millisecond
	burstMin  = 8
)

func (b *burst) key(k tea.KeyPressMsg, now time.Time) tea.Cmd {
	if k.Text == "" {
		return nil // shift alone, for example
	}
	if now.Sub(b.last) > burstGap {
		b.text = ""
	}
	b.text += k.Text
	b.last = now
	b.seq++
	if len(b.text) < burstMin {
		return nil
	}
	seq := b.seq
	return tea.Tick(burstOver, func(time.Time) tea.Msg { return burstMsg(seq) })
}

// burstEnded does what paste does, with the text already typed in.
func (m *Model) burstEnded(msg burstMsg) tea.Cmd {
	if int(msg) != m.burst.seq {
		return nil
	}
	text := m.burst.text
	m.burst.text = ""
	switch m.scr {
	case home:
		if s := m.input.value(); isLink(s) {
			return m.submit(s)
		}
	case folders:
		if dir, ok := asFolder(text); ok {
			m.fold.visit(dir)
		}
	}
	return nil
}
