// Package art draws everything in Apolo that is not plain text: the sun mark,
// the wordmark and the waveform. It works on small pixel canvases that are
// turned into half-block characters, so it looks the same in any terminal.
package art

import (
	"image/color"
	"math"
)

// RGB is an opaque color with 8 bits per channel.
type RGB struct{ R, G, B uint8 }

// RGBA implements color.Color.
func (c RGB) RGBA() (r, g, b, a uint32) {
	return color.RGBA{c.R, c.G, c.B, 0xff}.RGBA()
}

// Hex builds a color from a 0xRRGGBB literal.
func Hex(v uint32) RGB {
	return RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)}
}

// FromColor converts any color to RGB, ignoring transparency.
func FromColor(c color.Color) RGB {
	r, g, b, _ := c.RGBA()
	return RGB{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
}

// Mix blends a into b; t = 0 is a, t = 1 is b.
func Mix(a, b RGB, t float64) RGB {
	t = clamp01(t)
	return RGB{lerp8(a.R, b.R, t), lerp8(a.G, b.G, t), lerp8(a.B, b.B, t)}
}

// Ramp is a list of evenly spaced color stops.
type Ramp []RGB

// At samples the ramp at t in [0, 1].
func (r Ramp) At(t float64) RGB {
	if len(r) == 1 {
		return r[0]
	}
	x := clamp01(t) * float64(len(r)-1)
	i := int(x)
	if i >= len(r)-1 {
		return r[len(r)-1]
	}
	return Mix(r[i], r[i+1], x-float64(i))
}

func lerp8(a, b uint8, t float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t))
}

func clamp01(t float64) float64 { return math.Max(0, math.Min(1, t)) }

// smooth is the usual smoothstep between two edges.
func smooth(lo, hi, x float64) float64 {
	t := clamp01((x - lo) / (hi - lo))
	return t * t * (3 - 2*t)
}

// EaseOut starts fast and settles gently.
func EaseOut(t float64) float64 {
	t = clamp01(t)
	return 1 - math.Pow(1-t, 3)
}

// EaseOutBack overshoots a little before settling, for things that "land".
func EaseOutBack(t float64) float64 {
	t = clamp01(t)
	const c = 1.4
	return 1 + (c+1)*math.Pow(t-1, 3) + c*math.Pow(t-1, 2)
}
