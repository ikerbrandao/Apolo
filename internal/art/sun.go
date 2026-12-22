package art

import "math"

// Rays is the number of equalizer bars around the disc.
const Rays = 16

// Sun is one frame of the Apolo mark: a vinyl record that is also a sun. Its
// rays are the bars of an equalizer.
type Sun struct {
	Rise   float64       // 0..1, how far the disc has grown
	Levels [Rays]float64 // 0..1, the length of each ray, clockwise from the top
	Spin   float64       // angle of the light on the record, in radians
}

// Palette is the set of colors the mark and the name are drawn with.
type Palette struct {
	Light  RGB // the hottest point of the metal
	Gold   RGB
	Copper RGB
	Record RGB // the vinyl, and the shadow of the letters
	Ink    RGB // the vinyl in the dark
}

// Metal is the color of gold from its lit side, 0, to its dark one, 1. It comes
// in bands, because a smooth change needs more pixels than there are.
func (p Palette) Metal(t, bands float64) RGB {
	return Ramp{p.Light, p.Gold, p.Gold, p.Copper}.At(math.Round(t*bands) / bands)
}

// Canvas draws the mark on n×n pixels. It is designed for 64 of them.
func (s Sun) Canvas(n int, p Palette) *Canvas {
	cv := NewCanvas(n, n)
	mid, unit := float64(n)/2, float64(n)/64
	size := math.Round(18.6 * unit)
	disc := size * s.Rise
	from := size + 2.6*unit
	full := mid - from
	half := math.Max(1, 2.05*unit)
	const pitch = 2 * math.Pi / Rays
	for y := range n {
		for x := range n {
			dx, dy := float64(x)+0.5-mid, float64(y)+0.5-mid
			d := math.Hypot(dx, dy)
			if d <= disc {
				cv.Set(x, y, s.record(p, dx, dy, d, disc, unit))
				continue
			}
			turn := math.Atan2(dx, -dy) / pitch
			i := math.Round(turn)
			if n < 28 && int(i)%2 != 0 {
				continue // there is no room for all of them
			}
			sin, cos := math.Sincos((turn - i) * pitch)
			across, along := math.Abs(sin)*d, (cos*d-from)/full
			if across <= half && along >= 0 && along <= s.Levels[(int(i)+Rays)%Rays] {
				cv.Set(x, y, p.Metal(along, 6))
			}
		}
	}
	return cv
}

// record colors a pixel of the disc, which is at a distance d from the center.
func (s Sun) record(p Palette, dx, dy, d, disc, unit float64) RGB {
	line := math.Max(1, 1.5*unit) // what a thin line measures
	label := 0.42 * disc
	light := math.Abs(math.Cos(math.Atan2(dy, dx) - s.Spin))
	switch {
	case d < math.Max(1.5, 2.3*unit): // the spindle hole
		return p.Ink
	case d < label-line:
		if dx+dy < 0 {
			return Mix(p.Gold, p.Light, 0.55)
		}
		return p.Gold
	case d < label:
		return Mix(p.Copper, p.Gold, 0.5)
	case d > disc-line: // the rim
		if light > 0.8 {
			return p.Light
		}
		return p.Gold
	case unit > 0.7 && (d < label+1 || d > disc-line-1):
		return p.Ink
	}
	// Light on vinyl forms two opposite wedges. On a real record they stay
	// still; turning them is what makes the disc look like it is playing.
	ridge := int((d-label)/line)%2 == 1
	pick := func(yes, no RGB) RGB {
		if ridge {
			return yes
		}
		return no
	}
	switch {
	case light > 0.975:
		return pick(p.Light, Mix(p.Gold, p.Light, 0.45))
	case light > 0.90:
		return pick(p.Gold, Mix(p.Gold, p.Copper, 0.4))
	case light > 0.82:
		return pick(Mix(p.Record, p.Gold, 0.4), Mix(p.Record, p.Gold, 0.22))
	}
	return pick(Mix(p.Ink, p.Record, 0.95), Mix(p.Ink, p.Record, 0.62))
}

// Turn is the mark while a record plays. Every whole number of turns looks the
// same, so a turn can be shown over and over.
func Turn(t float64) Sun {
	s := Sun{Rise: 1, Spin: 0.8 + math.Pi*t}
	t *= 2 * math.Pi
	for i := range Rays {
		k := float64(i)
		rest := 0.92
		if i%2 == 1 {
			rest = 0.62
		}
		wave := 0.5*math.Sin(t+k*1.7) + 0.3*math.Sin(2*t+k*2.9) + 0.2*math.Sin(3*t+k*0.7)
		s.Levels[i] = math.Max(0.2, clamp01(rest+0.34*wave))
	}
	return s
}

// Sunrise is the mark coming up, from 0 to 1: the disc grows, then its rays
// shoot out, one after the other.
func Sunrise(t float64) Sun {
	s := Turn(0)
	s.Rise = math.Max(0.02, EaseOutBack(t/0.5))
	for i := range Rays {
		grown := smooth(0, 1, (t-0.35-0.35*float64(i)/Rays)/0.3)
		s.Levels[i] = s.Levels[i]*grown - (1 - grown) // below zero there is no ray
	}
	return s
}
