package ui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/art"
)

// theme is gold on lapis lazuli: gold for what is alive or chosen, blue for
// what waits.
type theme struct {
	bg, mat                    art.RGB // mat goes around the cover
	text, muted, faint         art.RGB
	gold, light, night, border art.RGB
	frame, chosen              art.RGB // around choices, and behind the one in force
	onGold, onNight            art.RGB
	good, bad                  art.RGB
	mark                       art.Palette
}

// themeFor suits the background of the terminal.
func themeFor(msg tea.BackgroundColorMsg) *theme {
	if msg.IsDark() {
		return darkTheme(art.FromColor(msg.Color))
	}
	return lightTheme(art.FromColor(msg.Color))
}

func darkTheme(bg art.RGB) *theme {
	return &theme{
		bg: bg, mat: art.Mix(art.Hex(0x0A1330), bg, 0.35),
		text: art.Hex(0xF1ECDF), muted: art.Hex(0x98A1B8), faint: art.Hex(0x727D9C),
		gold: art.Hex(0xFFBE3B), light: art.Hex(0xFFEDB8), night: art.Hex(0x2F4682), border: art.Hex(0x3C5596),
		frame: art.Mix(art.Hex(0xFFBE3B), bg, 0.25), chosen: art.Mix(art.Hex(0xFFBE3B), bg, 0.78),
		onGold: art.Hex(0x1A1405), onNight: art.Hex(0xFFFFFF),
		good: art.Hex(0x8CC98F), bad: art.Hex(0xF47C6E),
		mark: art.Palette{
			Light: art.Hex(0xFFEDB8), Gold: art.Hex(0xFFBE3B), Copper: art.Hex(0xE5702B),
			Record: art.Hex(0x2B4FA8), Ink: art.Hex(0x0A1330),
		},
	}
}

func lightTheme(bg art.RGB) *theme {
	return &theme{
		bg: bg, mat: bg,
		text: art.Hex(0x1B2340), muted: art.Hex(0x59637E), faint: art.Hex(0x737D96),
		gold: art.Hex(0xA86400), light: art.Hex(0xD98A00), night: art.Hex(0xBBC8E6), border: art.Hex(0x7F95C9),
		frame: art.Mix(art.Hex(0xC27A00), bg, 0.2), chosen: art.Mix(art.Hex(0xFFBE3B), bg, 0.6),
		onGold: art.Hex(0xFFFBF0), onNight: art.Hex(0x1B2340),
		good: art.Hex(0x2E7D43), bad: art.Hex(0xB3361E),
		mark: art.Palette{
			Light: art.Hex(0xF7C34A), Gold: art.Hex(0xE79A12), Copper: art.Hex(0xBF4A12),
			Record: art.Hex(0x2B4FA8), Ink: art.Hex(0x0A1330),
		},
	}
}

const (
	off  = "\x1b[0m"
	bold = "\x1b[1m"
)

func sgr(layer int, c art.RGB) string {
	return "\x1b[" + strconv.Itoa(layer) + ";2;" + strconv.Itoa(int(c.R)) + ";" + strconv.Itoa(int(c.G)) + ";" + strconv.Itoa(int(c.B)) + "m"
}

func paint(c art.RGB, s string) string  { return sgr(38, c) + s + off }
func strong(c art.RGB, s string) string { return bold + sgr(38, c) + s + off }

// pill is text on a colored background.
func pill(fg, bg art.RGB, s string) string {
	return bold + sgr(38, fg) + sgr(48, bg) + " " + s + " " + off
}

func width(s string) int { return ansi.StringWidth(s) }

// fit cuts a string to at most n cells.
func fit(s string, n int) string { return ansi.Truncate(s, max(0, n), "…") }

// pad makes a string exactly n cells wide.
func pad(s string, n int) string {
	s = fit(s, n)
	return s + strings.Repeat(" ", max(0, n-width(s)))
}

// spread puts one string at each end of a line n cells wide.
func spread(left, right string, n int) string {
	left = fit(left, n-width(right)-1)
	return left + strings.Repeat(" ", max(0, n-width(left)-width(right))) + right
}

// wrap breaks text into at most rows lines of n cells.
func wrap(s string, n, rows int) []string {
	if n <= 0 {
		return nil
	}
	lines := strings.Split(ansi.Wrap(s, n, " "), "\n")
	if len(lines) > rows {
		lines[rows-1] = fit(lines[rows-1]+" "+lines[rows], n)
		lines = lines[:rows]
	}
	return lines
}

// beside puts two blocks next to each other. The left one is lw cells wide.
func beside(left, right []string, lw, gap int) []string {
	out := make([]string, max(len(left), len(right)))
	for i := range out {
		l, r := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = l + strings.Repeat(" ", max(0, lw-width(l))+gap) + r
	}
	return out
}

// middle centers a block vertically in a space of h rows.
func middle(lines []string, h int) []string {
	if len(lines) >= h {
		return lines
	}
	out := make([]string, (h-len(lines))/2, h)
	return append(out, lines...)
}

// glyphs are the symbols that not every console font has.
type glyphs struct {
	check                string
	tl, tr, bl, br, h, v string
}

func glyphSet(plain bool) glyphs {
	if plain {
		return glyphs{"√", "┌", "┐", "└", "┘", "─", "│"}
	}
	return glyphs{"✓", "╭", "╮", "╰", "╯", "─", "│"}
}
