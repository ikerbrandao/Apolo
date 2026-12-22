package art

import "math"

// Rays is the number of equalizer bars around the disc.
const Rays = 12

// Sun is one frame of the Apolo mark: a vinyl record that is also a sun. Its
// rays are the bars of an equalizer.
type Sun struct {
	Size   int           // side of the square, in pixels
	Rise   float64       // 0..1, how far the disc has grown
	Levels [Rays]float64 // 0..1, the length of each ray, clockwise from the top
	Spin   float64       // angle of the light on the record, in radians
}

// Palette is the set of colors the mark and the wordmark are drawn with.
type Palette struct {
	Light  RGB // the hottest point of the metal
	Gold   RGB
	Copper RGB
	Record RGB // the vinyl itself
}

// Canvas draws the frame. Shapes are sampled 4×4 per pixel for smooth edges.
func (s Sun) Canvas(p Palette) *Canvas {
	cv := NewCanvas(s.Size, s.Size)
	const ss = 4
	size := float64(s.Size)
	mid := size / 2
	unit := size / 24 // the mark is designed on a 24 px grid
	disc := 6.6 * unit * s.Rise
	hole := math.Max(0.16, 1.2/math.Max(disc, 1)) // never less than two pixels
	from := 7.7 * unit
	full := 4.3 * unit
	half := 0.95 * unit

	var sin, cos [Rays]float64
	for i := range Rays {
		sin[i], cos[i] = math.Sincos(2 * math.Pi * float64(i) / Rays)
	}
	rays := Ramp{p.Gold, p.Copper}

	for y := range s.Size {
		for x := range s.Size {
			var r, g, b, n float64
			for sy := range ss {
				for sx := range ss {
					dx := float64(x) + (float64(sx)+0.5)/ss - mid
					dy := float64(y) + (float64(sy)+0.5)/ss - mid
					d := math.Hypot(dx, dy)
					var c RGB
					switch {
					case d <= disc:
						c = s.record(p, dx, dy, d/disc, hole)
					case s.Rise > 0.5:
						hit := false
						for i := range Rays {
							along := dx*sin[i] - dy*cos[i]
							across := math.Abs(dx*cos[i] + dy*sin[i])
							end := from + full*s.Levels[i]
							if s.Levels[i] > 0 && across <= half && along >= from && along <= end {
								c, hit = rays.At((along-from)/full), true
								break
							}
						}
						if !hit {
							continue
						}
					default:
						continue
					}
					r, g, b, n = r+float64(c.R), g+float64(c.G), b+float64(c.B), n+1
				}
			}
			if n > 0 {
				cv.Over(x, y, RGB{uint8(r / n), uint8(g / n), uint8(b / n)}, n/(ss*ss))
			}
		}
	}
	return cv
}

// record colors a point of the disc; d is its distance from the center, 0..1.
func (s Sun) record(p Palette, dx, dy, d, hole float64) RGB {
	switch {
	case d < hole: // the spindle hole
		return p.Record
	case d < 0.42: // the label
		return Mix(p.Light, p.Gold, d*2)
	}
	// Light on vinyl forms two opposite wedges. On a real record they stay
	// still; turning them is what makes the disc look like it is playing.
	wedge := math.Pow(math.Abs(math.Cos(math.Atan2(dy, dx)-s.Spin)), 5)
	c := Mix(p.Record, p.Gold, 0.92*wedge)
	if d > 0.87 {
		c = Mix(p.Gold, c, 0.2)
	}
	return c
}

// Spectrum returns ray levels that move like a calm equalizer at time t, in
// seconds. Energy 0 is still, 1 is lively.
func Spectrum(t, energy float64) [Rays]float64 {
	var l [Rays]float64
	for i := range Rays {
		k := float64(i)
		base := 0.74
		if i%2 == 1 {
			base = 0.48
		}
		wave := 0.5*math.Sin(t*2.1+k*1.7) + 0.3*math.Sin(t*3.7+k*2.9) + 0.2*math.Sin(t*5.3+k*0.7)
		l[i] = clamp01(base + wave*(0.10+0.42*energy))
		l[i] = math.Max(l[i], 0.18)
	}
	return l
}
