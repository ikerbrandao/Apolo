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
