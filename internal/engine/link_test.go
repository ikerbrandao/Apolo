package engine

import (
	"errors"
	"testing"
)

func TestParseLink(t *testing.T) {
	const yt = "https://www.youtube.com"
	for in, want := range map[string]Link{
		"https://www.youtube.com/watch?v=abc":                    {URL: yt + "/watch?v=abc"},
		"  https://youtu.be/abc?si=tracking&t=42 ":               {URL: yt + "/watch?v=abc"},
		"m.youtube.com/watch?v=abc":                              {URL: yt + "/watch?v=abc"},
		"ouve isso: https://youtu.be/abc, é muito bom":           {URL: yt + "/watch?v=abc"},
		"https://music.youtube.com/watch?v=abc":                  {URL: "https://music.youtube.com/watch?v=abc"},
		"https://www.youtube.com/playlist?list=PL1":              {URL: yt + "/playlist?list=PL1"},
		"https://www.youtube.com/watch?v=abc&list=PL1&index=3":   {URL: yt + "/watch?v=abc", Song: yt + "/watch?v=abc", List: yt + "/playlist?list=PL1"},
		"https://www.youtube.com/watch?v=abc&list=RDabc":         {URL: yt + "/watch?v=abc"}, // endless mix
		"https://www.youtube.com/watch?v=abc&list=WL":            {URL: yt + "/watch?v=abc"}, // watch later
		"https://music.youtube.com/watch?v=abc&list=RDCLAK5uy_1": {URL: "https://music.youtube.com/watch?v=abc", Song: "https://music.youtube.com/watch?v=abc", List: "https://music.youtube.com/playlist?list=RDCLAK5uy_1"},
		"https://soundcloud.com/someone/sets/album":              {URL: "https://soundcloud.com/someone/sets/album"},
		"(https://someone.bandcamp.com/track/song)":              {URL: "https://someone.bandcamp.com/track/song"},
	} {
		got, err := ParseLink(in)
		if err != nil || got != want {
			t.Errorf("%q:\n got %+v, %v\nwant %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "bohemian rhapsody", "C:\\Users\\me", "https://", "a.b"} {
		if got, err := ParseLink(in); !errors.Is(err, ErrNoLink) {
			t.Errorf("%q should not be a link, got %+v, %v", in, got, err)
		}
	}
	for in, want := range map[string]error{
		"https://youtu.be/a\nhttps://youtu.be/b":                   ErrManyLinks,
		"youtu.be/a and youtu.be/b":                                ErrManyLinks,
		"https://open.spotify.com/track/1 or https://youtu.be/b":   ErrManyLinks,
		"https://youtu.be/a https://www.youtube.com/watch?v=a&t=1": nil, // one song
		"https:// https://youtu.be/a":                              nil,
		"https://example.com/?to=https://youtu.be/b":               nil,
	} {
		if _, err := ParseLink(in); !errors.Is(err, want) {
			t.Errorf("%q: got %v", in, err)
		}
	}
	for in, want := range map[string]string{
		"https://open.spotify.com/track/1":     "Spotify",
		"https://www.deezer.com/track/1":       "Deezer",
		"https://music.apple.com/br/album/1":   "Apple Music",
		"https://music.amazon.com.br/albums/1": "Amazon Music",
	} {
		var locked *ProtectedError
		if _, err := ParseLink(in); !errors.As(err, &locked) || locked.Service != want {
			t.Errorf("%q: got %v, want %s", in, err, want)
		}
	}
}
