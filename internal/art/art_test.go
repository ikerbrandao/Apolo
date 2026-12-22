package art

import (
	"image"
	"image/color"
	"testing"
)

var testPalette = Palette{
	Light: Hex(0xFFEDB8), Gold: Hex(0xFFBE3B), Copper: Hex(0xE5702B),
	Record: Hex(0x2B4FA8), Ink: Hex(0x0A1330), Rest: Hex(0x1A2850),
	Lines: [3]RGB{Hex(0xFFEDB8), Hex(0xFFB92E), Hex(0xE5702B)},
}

// painted counts the pixels of a picture that are not empty.
func painted(img *image.NRGBA) (n int) {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			n++
		}
	}
	return n
}

func TestSunPicture(t *testing.T) {
	bg := Hex(0x0C0C0C)
	full := Turn(0.3).Picture(120, 114, testPalette, bg)
	if full.Rect != image.Rect(0, 0, 120, 114) {
		t.Errorf("the picture is %v", full.Rect)
	}
	if full.NRGBAAt(0, 0).A != 0 || full.NRGBAAt(60, 57).A == 0 {
		t.Error("the corners should be empty and the middle painted")
	}
	again := Turn(1.3).Picture(120, 114, testPalette, bg)
	for i := range full.Pix {
		if d := int(full.Pix[i]) - int(again.Pix[i]); d < -8 || d > 8 {
			t.Fatal("a turn does not end where it began")
		}
	}
	early, late := painted(Sunrise(0.05).Picture(120, 114, testPalette, bg)), painted(Sunrise(1).Picture(120, 114, testPalette, bg))
	if early >= late {
		t.Errorf("the sun does not rise: %d pixels, then %d", early, late)
	}
}

func TestWordmark(t *testing.T) {
	bg := Hex(0x0C0C0C)
	before := -1
	for _, reveal := range []float64{0, 0.3, 0.6, 1} {
		now := painted(Lettering{Reveal: reveal, Sweep: -1}.Picture(480, testPalette, bg))
		if now <= before {
			t.Errorf("at %.1f the name has %d pixels, not more than %d", reveal, now, before)
		}
		before = now
	}
	cv := Lettering{Reveal: 1, Sweep: -1}.Canvas(testPalette)
	if cv.W != WordmarkWidth {
		t.Errorf("the name is %d blocks wide", cv.W)
	}
	// The letters stay apart, and straight lines are exactly one block wide.
	for _, x := range []int{10, 11, 20, 32, 33, 41} {
		for y := range cv.H {
			if _, a := cv.At(x, y); a > 0 {
				t.Errorf("something is between two letters, at %d,%d", x, y)
			}
		}
	}
	for x, want := range testPalette.Lines {
		if got, a := cv.At(34+x, 2); got != want || a != 1 {
			t.Errorf("line %d of the L is %v with %.2f", x, got, a)
		}
	}
}

func TestFrame(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	f := Frame{Mat: Hex(0x101010), Line: 2, Radius: 8, Inner: image.Rect(8, 8, 92, 92), InnerRadius: 3}
	img := f.Picture(100, 100, testPalette, Hex(0), func(int, int) color.Color { return red })
	if img.NRGBAAt(50, 50).R != 255 || img.NRGBAAt(50, 50).G != 0 {
		t.Errorf("the picture is %v", img.NRGBAAt(50, 50))
	}
	if c := img.NRGBAAt(50, 5); c.R > 0x20 {
		t.Errorf("the mat is %v", c)
	}
	if c := img.NRGBAAt(50, 1); c.R < 0xC0 {
		t.Errorf("the line is %v", c)
	}
	if img.NRGBAAt(0, 0).A != 0 {
		t.Error("the corners are not round")
	}
}
