package ui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// field is a one line text input.
type field struct {
	text []rune
	pos  int
}

func (f *field) value() string { return strings.TrimSpace(string(f.text)) }
func (f *field) empty() bool   { return len(f.text) == 0 }

func (f *field) set(s string) {
	f.text = []rune(s)
	f.pos = len(f.text)
}

func (f *field) insert(s string) {
	in := []rune(printable(s))
	f.text = append(f.text[:f.pos:f.pos], append(in, f.text[f.pos:]...)...)
	f.pos += len(in)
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
	switch k.String() {
	case "left":
		f.pos = max(0, f.pos-1)
	case "right":
		f.pos = min(len(f.text), f.pos+1)
	case "home", "ctrl+a":
		f.pos = 0
	case "end", "ctrl+e":
		f.pos = len(f.text)
	case "backspace", "ctrl+h":
		if f.pos > 0 {
			f.text = append(f.text[:f.pos-1:f.pos-1], f.text[f.pos:]...)
			f.pos--
		}
	case "delete":
		if f.pos < len(f.text) {
			f.text = append(f.text[:f.pos:f.pos], f.text[f.pos+1:]...)
		}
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

// view shows the part of the text around the cursor in n cells.
func (f *field) view(th *theme, n int, hint string, focused bool) string {
	cursor := func(s string) string { return sgr(38, th.onGold) + sgr(48, th.gold) + s + off }
	if len(f.text) == 0 {
		hint = fit(hint, n)
		if !focused || hint == "" {
			return paint(th.faint, hint)
		}
		r := []rune(hint)
		return cursor(string(r[:1])) + paint(th.muted, string(r[1:]))
	}
	start := max(0, f.pos-n+2)
	for width(string(f.text[start:f.pos])) > n-1 {
		start++
	}
	before := string(f.text[start:f.pos])
	at, after := " ", ""
	if f.pos < len(f.text) {
		at, after = string(f.text[f.pos]), string(f.text[f.pos+1:])
	}
	rest := n - width(before) - width(at)
	if len(after) > 0 {
		after = fit(after, rest)
	}
	if !focused {
		return paint(th.text, fit(before+at+after, n))
	}
	return paint(th.text, before) + cursor(at) + paint(th.text, after)
}
