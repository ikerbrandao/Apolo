package art

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

var testPalette = Palette{
	Light: Hex(0xFFEDB8), Gold: Hex(0xFFBE3B), Copper: Hex(0xE5702B),
	Lapis: Hex(0x2B4FA8), Ink: Hex(0x0A1330),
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

func TestHarp(t *testing.T) {
	for _, n := range []int{12, 16, 20, 24, 30, 57, 60, 64} {
		silent, loud := Harp{}, Harp{}
		for i := range loud.Levels {
			loud.Levels[i] = 1
		}
		a, b := silent.Canvas(n, testPalette), loud.Canvas(n, testPalette)
		for _, at := range []image.Point{{0, 0}, {0, n - 1}, {n - 1, n - 1}} {
			if _, on := a.At(at.X, at.Y); on {
				t.Errorf("%d: the corner %v should be empty", n, at)
			}
		}
		if painted(a) != painted(b) {
			t.Errorf("%d: the light changes the shape of the harp", n)
		}
		// Every string is a column of its own, with something else around it.
		strings := map[int]bool{}
		for i := range a.px {
			if a.px[i] != b.px[i] {
				strings[i%n] = true
			}
		}
		if len(strings) < 2 || len(strings) > Strings {
			t.Errorf("%d: %d strings", n, len(strings))
		}
		for x := range strings {
			if strings[x+1] {
				t.Errorf("%d: the strings at %d and %d touch", n, x, x+1)
			}
		}
		if n >= 57 && len(strings) < Strings-1 {
			t.Errorf("%d: %d strings, though there is room for more", n, len(strings))
		}
	}
	a, b := Play(0.3), Play(1.3)
	for i := range a.Levels {
		if math.Abs(a.Levels[i]-b.Levels[i]) > 1e-9 {
			t.Errorf("string %d does not end a round where it began it", i)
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
