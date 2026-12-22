package ui

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
)

// Apolo takes the mouse over from the terminal, which would otherwise select
// whole lines across the screen. Text can be selected in text boxes alone,
// and everything that has a key can be clicked too.

// zone is a part of the screen that reacts to the mouse.
type zone struct {
	x, y, w int
	do      func() tea.Cmd // what a click does
	text    *field         // or the text box that lives there
}

func (z zone) has(x, y int) bool { return y == z.y && x >= z.x && x < z.x+z.w }

// pointer is what the mouse is doing.
type pointer struct {
	zones []zone
	drag  *zone // the text box in which a selection is being made
	last  time.Time
	at    int // where the last click fell, to recognize double clicks
}

// While a screen is put together its zones are marked with escape sequences
// that have no width. View finds where they ended up and removes them.
var reMark = regexp.MustCompile(`\x1b\[(\d+)z`)

func (m *Model) mark(s string, z zone) string {
	m.mouse.zones = append(m.mouse.zones, z)
	return "\x1b[" + strconv.Itoa(len(m.mouse.zones)) + "z" + s + "\x1b[0z"
}

// click makes a piece of the screen clickable.
func (m *Model) click(s string, do func() tea.Cmd) string { return m.mark(s, zone{do: do}) }

// place removes the marks from a finished line and records where they were.
func (m *Model) place(line string, y int) string {
	marks := reMark.FindAllStringSubmatchIndex(line, -1)
	if marks == nil {
		return line
	}
	var out strings.Builder
	x, last, open := 0, 0, -1
	for _, at := range marks {
		piece := line[last:at[0]]
		out.WriteString(piece)
		x += width(piece)
		last = at[1]
		id, _ := strconv.Atoi(line[at[2]:at[3]])
		if open >= 0 {
			m.mouse.zones[open].w = x - m.mouse.zones[open].x
		}
		if open = id - 1; open >= 0 {
			m.mouse.zones[open].x, m.mouse.zones[open].y = x, y
		}
	}
	out.WriteString(line[last:])
	return out.String()
}

func (m *Model) zoneAt(x, y int) *zone {
	for i := range m.mouse.zones {
		if m.mouse.zones[i].has(x, y) {
			return &m.mouse.zones[i]
		}
	}
	return nil
}

const doubleClick = 400 * time.Millisecond

func (m *Model) mouseDown(e tea.Mouse) tea.Cmd {
	z := m.zoneAt(e.X, e.Y)
	switch e.Button {
	case tea.MouseRight:
		// Like in every Windows console: copy what is selected, or paste.
		if f := m.typing(); f != nil && f.selected() != "" {
			s := f.selected()
			f.move(f.pos, false)
			return write(s)
		}
		msg, _ := readClipboard().(clipMsg)
		return m.paste(string(msg))
	case tea.MouseLeft:
		switch {
		case z == nil:
			if f := m.typing(); f != nil {
				f.move(f.pos, false)
			}
		case z.text != nil:
			m.edit.touch(z.text)
			now, at := time.Now(), z.text.at(e.X-z.x)
			if at == m.mouse.at && now.Sub(m.mouse.last) < doubleClick {
				z.text.selectAll()
				m.mouse.last = time.Time{}
				return nil
			}
			m.mouse.last, m.mouse.at = now, at
			z.text.move(at, e.Mod.Contains(tea.ModShift))
			held := *z
			m.mouse.drag = &held
		case z.do != nil:
			return z.do()
		}
	}
	return nil
}

// mouseMove extends the selection, wherever the mouse has gone meanwhile.
func (m *Model) mouseMove(e tea.Mouse) {
	if d := m.mouse.drag; d != nil && e.Button == tea.MouseLeft {
		x := e.X - d.x
		if d.text.at(x) != m.mouse.at {
			m.mouse.last = time.Time{} // dragging, not clicking twice
		}
		if x < 0 {
			d.text.move(d.text.start-1, true)
			return
		}
		d.text.move(d.text.at(x), true)
	}
}

// wheel moves the cursor of the lists.
func (m *Model) wheel(e tea.Mouse) {
	if m.leaving {
		return
	}
	by := map[tea.MouseButton]int{tea.MouseWheelUp: -3, tea.MouseWheelDown: 3}[e.Button]
	switch m.scr {
	case tracks:
		m.cur = max(0, min(len(m.picks)-1, m.cur+by))
	case folders:
		if b := &m.fold; !b.naming {
			b.cur = max(0, min(len(b.items)-1, b.cur+by))
		}
	}
}

// typing returns the text box in use, if there is one.
func (m *Model) typing() *field {
	switch {
	case m.leaving:
		return nil
	case m.scr == home:
		return &m.input
	case m.scr == folders && m.fold.naming:
		return &m.fold.newName
	case m.scr == tagging:
		return &m.edit.fields[m.edit.at]
	}
	return nil
}

// write puts text in the clipboard, through the terminal if need be.
func write(s string) tea.Cmd {
	return func() tea.Msg {
		if clipboard.WriteAll(s) == nil {
			return nil
		}
		return tea.SetClipboard(s)()
	}
}

// named is the key a hint on screen talks about.
func named(name string) tea.KeyPressMsg {
	special := map[string]rune{"enter": tea.KeyEnter, "esc": tea.KeyEscape, "space": tea.KeySpace, "←": tea.KeyLeft}
	if c, ok := special[name]; ok {
		return tea.KeyPressMsg{Code: c}
	}
	if c, ok := strings.CutPrefix(name, "ctrl+"); ok {
		return tea.KeyPressMsg{Code: []rune(c)[0], Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}
