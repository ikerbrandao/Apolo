package art

import (
	"image"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

var testPalette = Palette{
	Light: Hex(0xFFEDB8), Gold: Hex(0xFFBE3B), Copper: Hex(0xE5702B),
	Record: Hex(0x2B4FA8), Ink: Hex(0x0A1330),
}

func painted(cv *Canvas) (n int) {
	for y := range cv.H {
		for x := range cv.W {
			if _, on := cv.At(x, y); on {
				n++
			}
		}
	}
	return n
}

func TestSun(t *testing.T) {
	for _, n := range []int{20, 24, 30, 57, 60} {
		full, again := Turn(0.3).Canvas(n, testPalette), Turn(1.3).Canvas(n, testPalette)
		if _, on := full.At(0, 0); on {
			t.Errorf("%d: the corners should be empty", n)
		}
		if c, _ := full.At(n/2, n/2); c != testPalette.Ink {
			t.Errorf("%d: the record has no hole, but %v", n, c)
		}
		different := 0
		for i := range full.px {
			if full.px[i] != again.px[i] {
				different++
			}
		}
		if different > n*n/100 {
			t.Errorf("%d: a turn does not end where it began, %d pixels changed", n, different)
		}
		if early, late := painted(Sunrise(0.05).Canvas(n, testPalette)), painted(Sunrise(1).Canvas(n, testPalette)); early >= late {
			t.Errorf("%d: the sun does not rise, %d pixels and then %d", n, early, late)
		}
	}
}

func TestWordmark(t *testing.T) {
	for _, w := range []int{WordmarkWidth, 61, 105, 121, 136} {
		before := -1
		for _, reveal := range []float64{0, 0.3, 0.6, 1} {
			now := painted(Lettering{Reveal: reveal, Sweep: -1}.Canvas(w, testPalette))
			if now <= before {
				t.Errorf("%d: at %.1f the name has %d pixels, not more than %d", w, reveal, now, before)
			}
			before = now
		}
		// Between two letters there is a column without anything in it.
		cv := Lettering{Reveal: 1, Sweep: -1}.Canvas(w, testPalette)
		words := 0
		for x, last := 0, false; x < cv.W; x++ {
			used := false
			for y := range cv.H {
				_, on := cv.At(x, y)
				used = used || on
			}
			if used && !last {
				words++
			}
			last = used
		}
		if words != len(word) {
			t.Errorf("%d: %d letters can be told apart", w, words)
		}
	}
}

func TestCanvas(t *testing.T) {
	red, blue := RGB{255, 0, 0}, RGB{0, 0, 255}
	cv := NewCanvas(4, 3)
	cv.Set(0, 0, red)
	cv.Set(1, 1, blue)
	cv.Set(2, 0, red)
	cv.Set(2, 1, red)
	cv.Set(3, 2, blue)
	cv.Set(9, 9, blue)
	if got := ansi.Strip(strings.Join(cv.Lines(), "|")); got != "▀▄█ |   ▀" {
		t.Errorf("as text it is %q", got)
	}
	img := cv.Picture(5, image.Pt(30, 20), image.Pt(3, 2))
	for at, want := range map[image.Point]RGB{{3, 2}: red, {7, 6}: red, {8, 7}: blue, {18, 12}: blue, {22, 16}: blue} {
		if c := img.NRGBAAt(at.X, at.Y); (RGB{c.R, c.G, c.B}) != want || c.A != 255 {
			t.Errorf("%v is %v", at, c)
		}
	}
	for _, at := range []image.Point{{2, 2}, {8, 6}, {23, 16}} {
		if c := img.NRGBAAt(at.X, at.Y); c.A != 0 {
			t.Errorf("%v should be empty, it is %v", at, c)
		}
	}
}

// The night gives way to the day, and the picture stays complete meanwhile.
func TestDawn(t *testing.T) {
	p := Palette{Light: Hex(0xFFEDB8), Gold: Hex(0xFFBE3B), Copper: Hex(0xE5702B), Record: Hex(0x2B4FA8), Ink: Hex(0x0A1330)}
	for _, size := range [][2]int{{190, 26}, {190, 14}, {95, 14}, {95, 8}, {40, 8}} {
		w, h := size[0], size[1]
		before := -1
		for _, done := range []float64{-1, 0, 0.25, 0.5, 0.75, 1, 2} {
			cv := Dawn{Done: done, Time: 3}.Canvas(w, h, p)
			if cv.W != w || cv.H != h {
				t.Fatalf("%dx%d turned into %dx%d", w, h, cv.W, cv.H)
			}
			lit := 0
			for y := 1; y < h-2; y++ {
				for x := 1; x < w-2; x++ {
					c, on := cv.At(x, y)
					if !on {
						t.Fatalf("%dx%d at %v: nothing at %d,%d", w, h, done, x, y)
					}
					if y == h-3 && c.R > c.B { // the feet of the bars
						lit++
					}
				}
			}
			if done > 0 && done <= 1 && lit <= before {
				t.Errorf("%dx%d at %v: %d lit pixels after %d", w, h, done, lit, before)
			}
			before = lit
		}
		if before < w-10 {
			t.Errorf("%dx%d: only %d of %d pixels are lit at the end", w, h, before, w)
		}
	}
}
