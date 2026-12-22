package art

import (
	"image"
	"math"
)

// Rays is the number of equalizer columns around the disc.
const Rays = 24

// steps is how many lights each column has.
const steps = 6

// Sun is one frame of the Apolo mark: a vinyl record that is also a sun. Its
// rays are the columns of an equalizer.
type Sun struct {
	Rise   float64       // 0..1, how far the disc has grown
	Levels [Rays]float64 // 0..1, how much of each ray is lit, clockwise from the top
	Spin   float64       // angle of the light on the record, in radians
}

// Palette is the set of colors the mark and the wordmark are drawn with.
type Palette struct {
	Light  RGB // the hottest point of the metal
	Gold   RGB
	Copper RGB
	Record RGB    // the vinyl
	Ink    RGB    // the vinyl in the shadow
	Rest   RGB    // the lights of the equalizer that are off
	Lines  [3]RGB // the three lines of the letters, from the outside in
}

// The mark is designed on a circle of radius 1.
const (
	discR  = 0.585
	raysR  = 0.655 // where the rays begin
	stepR  = 0.056 // height of a light with the gap that follows
	gapR   = 0.0165
	labelR = 0.375 // relative to the disc, like the ones below
	holeR  = 0.075
)

// Picture draws the mark in full detail, centered in w×h pixels.
func (s Sun) Picture(w, h int, p Palette, bg RGB) *image.NRGBA {
	r := float64(min(w, h)) / 2
	return picture(w, h, bg, func(x, y float64) (RGB, float64) {
		return s.at(p, (x-float64(w)/2)/r, (y-float64(h)/2)/r, r)
	})
}

// at colors a point of the mark; r is the size of its radius in pixels, which
// tells how soft the edges have to be.
func (s Sun) at(p Palette, x, y, r float64) (RGB, float64) {
	d := math.Hypot(x, y)
	disc := discR * s.Rise
	if d < disc+1/r {
		return s.record(p, x, y, d/disc, disc*r), edge((d - disc) * r)
	}
	if d < raysR-gapR || d > 1.01 {
		return RGB{}, 0
	}
	const pitch = 2 * math.Pi / Rays
	turn := math.Atan2(x, -y) / pitch
	i := math.Round(turn)
	sin, cos := math.Sincos((turn - i) * pitch)
	across, along := math.Abs(sin)*d, cos*d
	k := math.Floor((along - raysR + gapR/2) / stepR)
	if k < 0 || k >= steps {
		return RGB{}, 0
	}
	// Each light is a rounded bar that gets wider toward the outside.
	low := raysR + k*stepR
	tall := (stepR - gapR) / 2
	wide := along * math.Tan(pitch/2) * 0.62
	const round = 0.012
	qx, qy := across-wide+round, math.Abs(along-low-tall)-tall+round
	far := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - round
	on := clamp01(s.Levels[(int(i)+Rays)%Rays]*steps - k)
	return Mix(p.Rest, p.heat(k/(steps-1)), on), edge(far * r)
}

// heat is the color of a ray from the disc, 0, to its tip, 1.
func (p Palette) heat(t float64) RGB { return Ramp{p.Light, p.Gold, p.Gold, p.Copper}.At(t) }

// record colors a point of the disc. d is its distance from the center, 0..1,
// and r the radius of the disc in pixels.
func (s Sun) record(p Palette, x, y, d, r float64) RGB {
	angle := math.Atan2(y, x)
	inside := func(at float64) float64 { return edge((d - at) * r) }

	// Light on vinyl forms two opposite wedges. On a real record they stay
	// still; turning them is what makes the disc look like it is playing.
	wedge := math.Pow(math.Abs(math.Cos(angle-s.Spin)), 7)
	glint := 0.55 * math.Pow(math.Abs(math.Cos(angle-s.Spin-1.15)), 26)
	groove := 0.5 + 0.5*math.Sin(d*2*math.Pi*25)
	groove = 0.5 + (groove-0.5)*clamp01(r/25/3) // finer than the pixels: a flat tone
	pause := 1.0
	for _, at := range [...]float64{0.52, 0.68, 0.84} { // between two songs
		pause *= 1 - 0.75*math.Exp(-math.Pow((d-at)/0.0085, 2))
	}
	c := Mix(p.Ink, p.Record, (0.30+0.18*smooth(0.4, 1, d))+0.28*groove*pause)
	c = Mix(c, Mix(p.Gold, p.Light, 0.75*wedge*wedge), 0.92*(0.95*wedge+glint)*(0.62+0.38*groove)*pause)

	// The gold rim.
	c = Mix(Mix(p.Gold, p.Light, 0.5+0.5*math.Cos(2*(angle-s.Spin))), c, inside(0.955))
	c = Mix(c, p.Ink, inside(0.955)*(1-inside(0.93)))

	// The label, lit from above.
	lit := 0.5 + 0.5*math.Sin(angle+2.4)
	label := Mix(Mix(p.Copper, p.Gold, 0.45), Mix(p.Gold, p.Light, 0.55), 0.8*lit+0.2*(1-d/labelR))
	label = Mix(Mix(p.Copper, p.Gold, 0.6*lit), label, inside(0.335))
	label = Mix(label, p.Copper, 0.6*inside(0.222)*(1-inside(0.2)))
	c = Mix(c, p.Ink, inside(labelR))
	c = Mix(c, label, inside(labelR-0.013))
	return Mix(c, p.Ink, inside(holeR))
}

// Canvas draws the mark with size×size of the big pixels a terminal has. That
// is too few for the details, so half of the rays go and the rest is solid.
func (s Sun) Canvas(size int, p Palette) *Canvas {
	cv := NewCanvas(size, size)
	const ss = 4
	mid := float64(size) / 2
	unit := float64(size) / 24 // this version is designed on a 24 px grid
	disc := 6.6 * unit * s.Rise
	hole := math.Max(0.16, 1.2/math.Max(disc, 1)) // never less than two pixels
	from, full, half := 7.7*unit, 4.3*unit, 0.95*unit

	var sin, cos [Rays]float64
	for i := 0; i < Rays; i += 2 {
		sin[i], cos[i] = math.Sincos(2 * math.Pi * float64(i) / Rays)
	}
	ray := func(x, y float64) (RGB, bool) {
		for i := 0; i < Rays; i += 2 {
			along, across := x*sin[i]-y*cos[i], math.Abs(x*cos[i]+y*sin[i])
			if across <= half && along >= from && along <= from+full {
				if along > from+full*s.Levels[i] {
					return p.Rest, true
				}
				return p.heat((along - from) / full), true
			}
		}
		return RGB{}, false
	}
	face := func(x, y, d float64) RGB {
		switch {
		case d < hole: // the spindle hole
			return p.Ink
		case d < 0.42: // the label
			return Mix(p.Copper, p.Gold, 0.35)
		case d > 0.87:
			return Mix(p.Gold, p.Light, 0.3)
		}
		wedge := math.Pow(math.Abs(math.Cos(math.Atan2(y, x)-s.Spin)), 5)
		return Mix(Mix(p.Ink, p.Record, 0.6), p.Gold, 0.92*wedge)
	}

	for y := range size {
		for x := range size {
			var r, g, b, n float64
			for sub := range ss * ss {
				dx := float64(x) + (float64(sub%ss)+0.5)/ss - mid
				dy := float64(y) + (float64(sub/ss)+0.5)/ss - mid
				d := math.Hypot(dx, dy)
				var c RGB
				if d <= disc {
					c = face(dx, dy, d/disc)
				} else if hot, ok := ray(dx, dy); ok {
					c = hot
				} else {
					continue
				}
				r, g, b, n = r+float64(c.R), g+float64(c.G), b+float64(c.B), n+1
			}
			if n > 0 {
				cv.Over(x, y, RGB{uint8(r / n), uint8(g / n), uint8(b / n)}, n/(ss*ss))
			}
		}
	}
	return cv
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
			rest = 0.58
		}
		wave := 0.5*math.Sin(t+k*1.7) + 0.3*math.Sin(2*t+k*2.9) + 0.2*math.Sin(3*t+k*0.7)
		s.Levels[i] = math.Max(1.0/steps, clamp01(rest+0.34*wave))
	}
	return s
}

// Sunrise is the mark coming up, from 0 to 1: the disc grows, then its rays
// light up from the inside out, one after the other.
func Sunrise(t float64) Sun {
	s := Turn(0)
	s.Rise = math.Max(0.02, EaseOutBack(t/0.5))
	for i := range Rays {
		s.Levels[i] *= smooth(0, 1, (t-0.35-0.35*float64(i)/Rays)/0.3)
	}
	return s
}
