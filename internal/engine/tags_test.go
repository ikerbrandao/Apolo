package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestTags goes through the kinds of names that sites give to songs. The
// end-to-end tests check that yt-dlp agrees with every one of them.
func TestTags(t *testing.T) {
	raw, err := os.ReadFile("testdata/titles.json")
	if err != nil {
		t.Fatal(err)
	}
	var titles []struct {
		In   info
		Want Tags
	}
	if err := json.Unmarshal(raw, &titles); err != nil || len(titles) == 0 {
		t.Fatal("no titles:", err)
	}
	for _, c := range titles {
		if got := c.In.tags(); got != c.Want {
			t.Errorf("%q by %q:\n got %+v\nwant %+v", c.In.Title, c.In.Channel, got, c.Want)
		}
	}
}

// A song has to be recognized whether it comes alone or in a playlist.
func TestIDs(t *testing.T) {
	const link = "https://www.youtube.com/watch?v=abc"
	alone := info{ID: "abc", Extractor: "Youtube", WebpageURL: link}
	listed := info{ID: "abc", From: "Youtube", URL: link}
	other := info{ID: "song", Extractor: "Generic", WebpageURL: "https://example.com/a/song"}
	for in, want := range map[*info]string{
		&alone: "[youtube abc " + link + "]", &listed: "[youtube abc " + link + "]", &other: "[https://example.com/a/song]",
	} {
		if got := fmt.Sprint(in.ids()); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestCorrect(t *testing.T) {
	track := (&info{Title: "Queen - Innuendo (Official Video)"}).track()
	track.Correct(Tags{Title: " Innuendo\n1991 ", Album: "Innuendo"})
	if want := (Tags{"Innuendo 1991", "", "Innuendo"}); track.Tags != want {
		t.Errorf("got %+v, want %+v", track.Tags, want)
	}
	track.Correct(Tags{Title: " ", Artist: "AC/DC"})
	if got := track.File(); got != "AC⧸DC - Innuendo" {
		t.Errorf("a song needs a title: %q", got)
	}
}

func TestEndlessTitle(t *testing.T) {
	long := info{Title: "Song" + strings.Repeat("é", 9000), Channel: "Someone"}
	if got := long.tags(); utf8.RuneCountInString(got.Title) != longestTag || !utf8.ValidString(got.Title) {
		t.Errorf("the title has %d characters", utf8.RuneCountInString(got.Title))
	}
}

func TestArtistsOfAPlaylist(t *testing.T) {
	list := func(artists ...string) *Media {
		m := &Media{List: true}
		for _, a := range artists {
			m.Tracks = append(m.Tracks, Track{Tags: Tags{Artist: a}})
		}
		return m
	}
	for want, m := range map[string]*Media{"Queen": list("Queen", "QUEEN"), "Various Artists": list("Queen", "Moby")} {
		if got := m.artists(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if got := list("", "").artists(); got != "Various Artists" {
		t.Errorf("nobody is known, but it is by %q", got)
	}
}
