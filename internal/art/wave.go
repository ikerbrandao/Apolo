package art

import (
	"hash/fnv"
	"math"
	"strings"
)

// Wave is a progress bar shaped like the waveform of a song. The part already
// done is lit like a sunrise and moves; the rest waits in the dark.
type Wave struct {
	Width  int
	Rows   int
	Seed   string  // the same seed always gives the same silhouette
	Done   float64 // 0..1
	Time   float64 // seconds, drives the motion
	Energy float64 // 0 still, 1 lively
	Blocks bool    // use only ▄ and █, for fonts without the finer steps
}

var eighths = []rune(" ▁▂▃▄▅▆▇█")

// Lines renders the wave, one string per row.
func (w Wave) Lines(lit Ramp, dark RGB) []string {
	h := fnv.New32a()
	h.Write([]byte(w.Seed))
	seed := float64(h.Sum32() % 9973)

	rows := make([]strings.Builder, w.Rows)
	edge := w.Done * float64(w.Width)
	for x := range w.Width {
		if x%2 == 1 { // a gap between bars, so it reads as sound
			for r := range w.Rows {
				rows[r].WriteByte(' ')
			}
			continue
		}
		fx := float64(x)
		level := silhouette(fx, seed)
		c := dark
		if on := clamp01(edge - fx); on > 0 {
			level += w.Energy * 0.22 * math.Sin(w.Time*7+fx*0.9) * math.Sin(w.Time*2.3+fx*0.23)
			// The front of the sunrise is the brightest part.
			heat := math.Exp(-(edge - fx) / 5)
			c = Mix(lit.At(fx/math.Max(1, float64(w.Width-1))), RGB{255, 246, 220}, heat*0.75*math.Min(1, w.Energy*2))
			c = Mix(dark, c, on)
		}
		level = math.Max(0.14, math.Min(1, level))
		units := int(math.Round(level * float64(w.Rows) * 8))
		for r := range w.Rows {
			// Row 0 is the top one.
			u := min(8, max(0, units-(w.Rows-1-r)*8))
			if w.Blocks {
				u = (u + 2) / 4 * 4
				if r == w.Rows-1 && u == 0 {
					u = 4
				}
			}
			if u == 0 {
				rows[r].WriteByte(' ')
				continue
			}
			rows[r].WriteString(fg(c))
			rows[r].WriteRune(eighths[u])
		}
	}
	out := make([]string, w.Rows)
	for i := range rows {
		out[i] = rows[i].String() + reset
	}
	return out
}

// silhouette is a believable loudness curve: slow phrases with fast detail.
func silhouette(x, seed float64) float64 {
	n := func(f, k float64) float64 { return math.Sin(x*f+seed*k)*0.5 + 0.5 }
	phrase := 0.4 + 0.6*n(0.13, 1.3)
	detail := 0.2 + 0.8*(0.5*n(0.97, 2.1)+0.3*n(2.31, 0.7)+0.2*n(0.37, 3.3))
	return phrase*detail*1.15 + 0.06
}

// Line draws a one row progress bar, for lists where a waveform would be too
// loud.
func Line(width int, done float64, lit Ramp, dark RGB, glyph string) string {
	var b strings.Builder
	edge := clamp01(done) * float64(width)
	for x := range width {
		on := clamp01(edge - float64(x))
		b.WriteString(fg(Mix(dark, lit.At(float64(x)/math.Max(1, float64(width-1))), on)))
		b.WriteString(glyph)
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
