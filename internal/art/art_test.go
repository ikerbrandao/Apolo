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
	}
}

func TestWordmark(t *testing.T) {
	for _, w := range []int{WordmarkWidth, 61, 105, 121, 136} {
		// Between two letters there is a column without anything in it.
		cv := Lettering{Sweep: -1}.Canvas(w, testPalette)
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

func TestBar(t *testing.T) {
	gold, blue := Hex(0xFFBE3B), Hex(0x2F4682)
	for _, c := range []struct {
		done   float64
		halves bool
		want   string
	}{
		{-1, false, "          "},
		{0, false, "          "},
		{0.42, false, "████▎     "},
		{0.42, true, "████      "},
		{0.47, true, "████▌     "},
		{1, false, "██████████"},
		{2, true, "██████████"},
	} {
		s := Bar(10, c.done, gold, blue, c.halves)
		if got := ansi.Strip(s); got != c.want {
			t.Errorf("%v is %q, not %q", c.done, got, c.want)
		}
		if n := strings.Count(s, "38;2;"); n != 1 || strings.Count(s, "48;2;") > 1 {
			t.Errorf("%v has more than the two colors: %q", c.done, s)
		}
	}
}
