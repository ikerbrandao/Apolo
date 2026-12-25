package engine

import (
	"slices"
	"testing"
)

func TestReadOutput(t *testing.T) {
	p := newParts("@apolo", false)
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
		{"@other\tpost\tstarted\tMetadata", Event{}, false},
	} {
		if got, ok := p.read(c.line); got != c.want || ok != c.ok {
			t.Errorf("%q: got %+v, %v", c.line, got, ok)
		}
	}
}

func TestVideoProgressNeverGoesBack(t *testing.T) {
	p := newParts("@apolo", true)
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

// A site has a say in every one of these texts.
func TestReadFiles(t *testing.T) {
	p := newParts("word", false)
	for _, line := range []string{
		`word	file	"/w/00001.mp3"	"A \"title\"\twith\nlines"	"\u97f3\u697d"	`,
		`word	file	"/w/00002.mp3"			`,
		`word	file	/w/forged.mp3	"x"	"x"	"x"`,
		`@apolo	file	"/w/forged.mp3"	"x"	"x"	"x"`,
		`word	live	true`,
	} {
		if _, ok := p.read(line); ok {
			t.Errorf("%q is no news about the progress", line)
		}
	}
	want := []song{{"/w/00001.mp3", Tags{`A "title" with lines`, "音楽", ""}}, {"/w/00002.mp3", Tags{}}}
	if !slices.Equal(p.songs, want) || !p.live {
		t.Errorf("got %+v, live %v", p.songs, p.live)
	}
}

func TestFileNames(t *testing.T) {
	list := Batch{Media: &Media{List: true, Tracks: make([]Track, 120)}, Numbers: map[int]string{8: "0131 - "}}
	song := Tags{Title: "Innuendo", Artist: "Queen"}
	if got := list.name(6, song); got != "007 - Queen - Innuendo" {
		t.Errorf("got %q", got)
	}
	if got := list.name(8, song); got != "0131 - Queen - Innuendo" {
		t.Errorf("got %q", got)
	}
	alone := Batch{Media: &Media{Tracks: []Track{{Tags: Tags{Title: "Found before"}}}}, Choice: Choice{Video: true}}
	if got := alone.name(0, Tags{Title: "A video"}); got != "A video" {
		t.Errorf("got %q", got)
	}
	if got := alone.name(0, Tags{}); got != "Found before" {
		t.Errorf("without a title it is %q", got)
	}
}

// A playlist that grows should not end up with numbers of two lengths.
func TestDigits(t *testing.T) {
	for n, want := range map[int]string{3: "01 - ", 66: "01 - ", 67: "001 - ", 99: "001 - ", 700: "0001 - "} {
		if got := (&Media{Tracks: make([]Track, n)}).Number(0); got != want {
			t.Errorf("%d tracks: %q", n, got)
		}
	}
}

func TestPatience(t *testing.T) {
	bad, other := &Problem{Robot, "http error 429"}, &Problem{Gone, "deleted"}
	for _, c := range []struct {
		heard []*Problem
		lost  bool
	}{
		{[]*Problem{bad, bad}, false},
		{[]*Problem{bad, bad, nil, bad, bad, other, bad}, false},
		{[]*Problem{other, other, other, other}, false},
		{[]*Problem{nil, bad, {Offline, ""}, {Disk, ""}}, true},
		{[]*Problem{bad, bad, bad, nil}, true}, // that one had begun before
	} {
		var p patience
		for _, problem := range c.heard {
			p.heard(problem)
		}
		if got := p.lost() != ""; got != c.lost {
			t.Errorf("%v: lost is %v", c.heard, got)
		}
	}
}
