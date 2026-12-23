package art

import (
	"math"
	"strconv"
	"strings"
)

var eighths = []rune(" ▏▎▍▌▋▊▉")

// Bar is a progress bar of one row: what is done in one color, the rest in
// another. Fonts that only have halves of a block get only those.
func Bar(width int, done float64, lit, dark RGB, halves bool) string {
	units := int(math.Round(clamp01(done) * float64(width) * 8))
	if halves {
		units = units / 4 * 4
	}
	var b strings.Builder
	b.WriteString(fg(lit))
	b.WriteString(strings.Repeat("█", units/8))
	if rest := width - units/8; rest > 0 {
		b.WriteString("\x1b[48;2;" + strconv.Itoa(int(dark.R)) + ";" + strconv.Itoa(int(dark.G)) + ";" + strconv.Itoa(int(dark.B)) + "m")
		b.WriteRune(eighths[units%8])
		b.WriteString(strings.Repeat(" ", rest-1))
	}
	return b.String() + reset
}

// Shimmer colors text with a band of light that travels through it.
func Shimmer(text string, base, light RGB, t float64) string {
	rs := []rune(text)
	span := float64(len(rs)) + 16
	pos := math.Mod(t*22, span) - 8
	var b strings.Builder
	for i, r := range rs {
		d := (float64(i) - pos) / 3.5
		b.WriteString(fg(Mix(base, light, math.Exp(-d*d))))
		b.WriteRune(r)
	}
	return b.String() + reset
}
