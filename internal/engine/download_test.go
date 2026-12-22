package engine

import "testing"

func TestReadOutput(t *testing.T) {
	p := newParts(false)
	for _, c := range []struct {
		line string
		want Event
		ok   bool
	}{
		{"[download] Destination: x", Event{}, false},
		{"@apolo\tdown\tdownloading\t50\t100\tNA\t2.5", Event{Stage: Downloading, Bytes: 50, Total: 100, Percent: 0.5, Speed: 2.5}, true},
		{"@apolo\tdown\tdownloading\t50\tNA\t200.0\tNA", Event{Stage: Downloading, Bytes: 50, Total: 200, Percent: 0.25}, true},
		{"@apolo\tpost\tstarted\tExtractAudio", Event{Stage: Converting, Percent: 1}, true},
		{"@apolo\tpost\tstarted\tMetadata", Event{Stage: Tagging, Percent: 1}, true},
		{"@apolo\tpost\tfinished\tMetadata", Event{}, false},
		{"@apolo\tfile\t/m/a\tb.mp3", Event{Path: "/m/a\tb.mp3"}, true},
	} {
		if got, ok := p.read(c.line); got != c.want || ok != c.ok {
			t.Errorf("%q: got %+v, %v", c.line, got, ok)
		}
	}
}

func TestVideoProgressNeverGoesBack(t *testing.T) {
	p := newParts(true)
	last := 0.0
	for _, line := range []string{
		"@apolo\tdown\tdownloading\t50\t100\tNA\t1", "@apolo\tdown\tfinished\t100\t100\tNA\t1",
		"@apolo\tdown\tdownloading\t1\t10\tNA\t1", "@apolo\tdown\tfinished\t10\t10\tNA\t1",
		"@apolo\tpost\tstarted\tMerger",
	} {
		ev, ok := p.read(line)
		if !ok || ev.Percent < last {
			t.Errorf("%q: %v after %v", line, ev.Percent, last)
		}
		last = ev.Percent
	}
}

func TestFileNames(t *testing.T) {
	list := Batch{Media: &Media{List: true, Tracks: make([]Track, 120)}}
	if got := list.name(6); got != "007 - %(meta_artist&{} - |)s%(meta_title)s" {
		t.Errorf("got %q", got)
	}
	song := Batch{Media: &Media{Tracks: make([]Track, 1)}, Choice: Choice{Video: true}}
	if got := song.name(0); got != "%(title)s" {
		t.Errorf("got %q", got)
	}
}
