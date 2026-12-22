package ui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// field is a one line text input. The text between from and pos is selected;
// without a selection both are the place of the cursor.
type field struct {
	text      []rune
	from, pos int
	start     int // first visible character
}

func (f *field) value() string { return strings.TrimSpace(string(f.text)) }
func (f *field) empty() bool   { return len(f.text) == 0 }

func (f *field) set(s string) {
	f.text = []rune(s)
	f.move(len(f.text), false)
}

func (f *field) selectAll() { f.from, f.pos = 0, len(f.text) }

// selection returns the bounds of the selected text, in order.
func (f *field) selection() (from, to int) { return min(f.from, f.pos), max(f.from, f.pos) }

func (f *field) selected() string {
	from, to := f.selection()
	return string(f.text[from:to])
}

// move puts the cursor somewhere else. Extending drags the selection along.
func (f *field) move(to int, extend bool) {
	f.pos = max(0, min(len(f.text), to))
	if !extend {
		f.from = f.pos
	}
}

// insert replaces the selection.
func (f *field) insert(s string) {
	in := []rune(printable(s))
	from, to := f.selection()
	f.text = append(f.text[:from:from], append(in, f.text[to:]...)...)
	f.move(from+len(in), false)
}

// printable drops the characters that cannot be seen. The Windows console
// leaves some in pasted text: one for each time shift would be pressed.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsPrint(r):
			return r
		}
		return -1
	}, s)
}

// key edits the text and tells whether the key was used.
func (f *field) key(k tea.KeyPressMsg) bool {
	name := k.String()
	extend := strings.HasPrefix(name, "shift+")
	from, to := f.selection()
	switch strings.TrimPrefix(name, "shift+") {
	case "left":
		if from < to && !extend {
			f.move(from, false)
			break
		}
		f.move(f.pos-1, extend)
	case "right":
		if from < to && !extend {
			f.move(to, false)
			break
		}
		f.move(f.pos+1, extend)
	case "home":
		f.move(0, extend)
	case "end", "ctrl+e":
		f.move(len(f.text), extend)
	case "ctrl+a":
		f.selectAll()
	case "backspace", "ctrl+h":
		if from == to {
			f.move(f.pos-1, true)
		}
		f.insert("")
	case "delete":
		if from == to {
			f.move(f.pos+1, true)
		}
		f.insert("")
	case "ctrl+u", "ctrl+backspace", "ctrl+w":
		f.set("")
	default:
		if k.Text == "" {
			return false
		}
		f.insert(k.Text)
	}
	return true
}

// at returns the character shown in a cell of the field, counted from its left.
func (f *field) at(cell int) int {
	i, w := f.start, 0
	for ; i < len(f.text); i++ {
		w += width(string(f.text[i]))
		if w > cell {
			break
		}
	}
	return max(0, i)
}

// view shows the part of the text around the cursor in n cells.
func (f *field) view(th *theme, n int, hint string, focused bool) string {
	cursor := func(s string) string { return sgr(38, th.onGold) + sgr(48, th.gold) + s + off }
	if len(f.text) == 0 {
		f.start = 0
		hint = fit(hint, n)
		if !focused || hint == "" {
			return paint(th.faint, hint)
		}
		r := []rune(hint)
		return cursor(string(r[:1])) + paint(th.muted, string(r[1:]))
	}
	// Scroll no more than it takes to keep the cursor in sight, so that the
	// text stays still under the mouse.
	f.start = max(0, min(f.start, f.pos))
	for width(string(f.text[f.start:f.pos])) > n-1 {
		f.start++
	}
	for f.start > 0 && width(string(f.text[f.start-1:])) < n {
		f.start--
	}
	from, to := f.selection()
	var b strings.Builder
	used := 0
	for i := f.start; i <= len(f.text); i++ {
		s := " "
		if i < len(f.text) {
			s = string(f.text[i])
		} else if i != f.pos || !focused {
			break
		}
		if used += width(s); used > n {
			break
		}
		switch {
		case i == f.pos && focused:
			b.WriteString(cursor(s))
		case i >= from && i < to && focused:
			b.WriteString(sgr(38, th.onNight) + sgr(48, th.night) + s + off)
		default:
			b.WriteString(paint(th.text, s))
		}
	}
	return b.String()
}
