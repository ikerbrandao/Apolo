package engine

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestDecodeSong(t *testing.T) {
	m, err := decode([]byte(`{"title":"Artist - Song (Official Video)","track":"Song","artist":"Artist","channel":"Artist - Topic",
		"duration":185.4,"webpage_url":"https://x/1","thumbnail":"https://x/t.jpg",
		"thumbnails":[{"url":"https://x/small.jpg","width":120},{"url":"https://x/good.webp","width":1280},{"url":"https://x/huge.png","width":4000}],
		"formats":[{"height":null,"vcodec":"none"},{"height":720,"vcodec":"avc1"},{"height":1080,"vcodec":"vp9"},{"height":720,"vcodec":"vp9"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if m.List || m.Title != "Song" || m.Artist != "Artist" || m.Cover != "https://x/good.webp" {
		t.Errorf("got %+v", m)
	}
	if fmt.Sprint(m.Heights) != "[1080 720]" {
		t.Errorf("heights are %v", m.Heights)
	}
	if m.Length().Round(time.Second) != 185*time.Second {
		t.Errorf("length is %v", m.Length())
	}
}

func TestDecodePlaylist(t *testing.T) {
	m, err := decode([]byte(`{"_type":"playlist","title":"Mix\nof  things","channel":"Someone","entries":[
		{"title":"One","url":"https://x/1","duration":60,"thumbnails":[{"url":"https://x/1.jpg","width":360}]},
		{"title":"[Private video]","url":"https://x/2"},
		null,
		{"title":"Tab","entries":[{"title":"Two","url":"https://x/3","duration":null}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !m.List || m.Title != "Mix of things" || len(m.Tracks) != 2 || m.Hidden != 2 || m.Cover != "https://x/1.jpg" {
		t.Errorf("got %+v", m)
	}
	for _, in := range []string{`null`, `{"_type":"playlist","title":"Empty","entries":[]}`} {
		var p *Problem
		if _, err := decode([]byte(in)); !errors.As(err, &p) || p.Reason != Empty {
			t.Errorf("%s: got %v", in, err)
		}
	}
}

// A stream has no end, and neither would the download.
func TestDecodeLive(t *testing.T) {
	for _, in := range []string{`{"title":"Radio","is_live":true}`, `{"title":"Premiere","is_live":null,"live_status":"is_upcoming"}`} {
		var p *Problem
		if _, err := decode([]byte(in)); !errors.As(err, &p) || p.Reason != Live {
			t.Errorf("%s: got %v", in, err)
		}
	}
	if _, err := decode([]byte(`{"title":"Concert","is_live":false,"live_status":"was_live"}`)); err != nil {
		t.Error("this one is over:", err)
	}
	m, err := decode([]byte(`{"_type":"playlist","id":"PL1","extractor_key":"YoutubeTab","title":"Mix","entries":[
		{"title":"One","url":"https://x/1"},{"title":"Radio","url":"https://x/2","live_status":"is_live"}]}`))
	if err != nil || len(m.Tracks) != 1 || m.Hidden != 1 {
		t.Errorf("got %+v, %v", m, err)
	}
	if fmt.Sprint(m.IDs) != "[youtubetab PL1]" {
		t.Errorf("the playlist is known as %q", m.IDs)
	}
}

// Sites have a say in addresses and messages, but not in what the terminal does.
func TestNoOrdersForTheTerminal(t *testing.T) {
	m, err := decode([]byte(`{"webpage_url":"https://x/\u001b]8;;y\u0007"}`))
	if err != nil {
		t.Fatal(err)
	}
	p := diagnose("ERROR: [generic] x: HTTP Error 418: \x1b]8;;http://x\x07click\u009b31m\n")
	for _, s := range []string{m.Title, m.Tracks[0].Title, p.Detail} {
		if s == "" || clean(s) != s {
			t.Errorf("got %q", s)
		}
	}
}
