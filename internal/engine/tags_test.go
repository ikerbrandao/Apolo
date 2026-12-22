package engine

import (
	"encoding/json"
	"os"
	"testing"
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
