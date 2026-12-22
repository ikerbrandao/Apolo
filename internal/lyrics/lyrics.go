// Package lyrics finds synced lyrics at LRCLIB, a free collection that anyone
// can add to.
package lyrics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Song is what has to match.
type Song struct {
	Title, Artist, Album string
	Length               time.Duration
}

// site can be changed by the tests.
func site() string {
	if s := os.Getenv("APOLO_LYRICS"); s != "" {
		return s
	}
	return "https://lrclib.net"
}

var client = &http.Client{Timeout: 12 * time.Second}

type record struct {
	Title  string  `json:"trackName"`
	Artist string  `json:"artistName"`
	Album  string  `json:"albumName"`
	Length float64 `json:"duration"`
	Synced string  `json:"syncedLyrics"`
}

// Find returns the lyrics of a song in the LRC format, or nothing if there are
// none that fit.
func Find(ctx context.Context, s Song) (string, error) {
	if s.Title == "" || s.Artist == "" || s.Length <= 0 {
		return "", nil
	}
	title, artist := bare(s.Title), first(s.Artist)
	queries := [][2]string{{s.Title, s.Artist}}
	if title != s.Title || artist != s.Artist {
		queries = append(queries, [2]string{title, artist})
	}
	for _, q := range queries {
		found, err := search(ctx, q[0], q[1])
		if err != nil {
			return "", err
		}
		if text := pick(found, s); text != "" {
			return text, nil
		}
	}
	return "", nil
}

func search(ctx context.Context, title, artist string) ([]record, error) {
	q := url.Values{"track_name": {title}, "artist_name": {artist}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, site()+"/api/search?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Apolo")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("lyrics: %s", res.Status)
	}
	var found []record
	err = json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&found)
	return found, err
}

// apart is how much the lengths may differ. Lyrics for a longer recording, such
// as a video with an intro, would run ahead of the song or behind it.
const apart = 2.0

// pick returns the lyrics whose recording is most like the song.
func pick(found []record, s Song) string {
	best, least := "", math.Inf(1)
	for _, r := range found {
		away := math.Abs(r.Length - s.Length.Seconds())
		if away > apart || !same(r.Title, s.Title) || !similar(r.Artist, s.Artist) {
			continue
		}
		if s.Album != "" && plain(r.Album) == plain(s.Album) {
			away -= apart // the same album wins
		}
		if reLive.MatchString(r.Title) != reLive.MatchString(s.Title) {
			away += apart // often left out of a title, so it is no reason to say no
		}
		if text := tidy(r.Synced); text != "" && away < least {
			best, least = text, away
		}
	}
	return best
}

// same compares titles without what is in brackets. A remix has other words or
// another pace, though.
func same(a, b string) bool {
	return plain(bare(a)) == plain(bare(b)) && strings.Join(version(a), " ") == strings.Join(version(b), " ")
}

// similar tells whether one of two lists of artists contains the first of the
// other.
func similar(a, b string) bool {
	x, y := plain(a), plain(b)
	return strings.Contains(x, plain(first(b))) || strings.Contains(y, plain(first(a)))
}

var (
	reBrackets = regexp.MustCompile(`\s*[(\[{][^)\]}]*[)\]}]`)
	reGuest    = regexp.MustCompile(`(?i)\s+(?:(?:feat|ft|featuring)\.?|part\.)\s.*$`)
	reArtists  = regexp.MustCompile(`(?i)\s*(?:,|;|&|\s+(?:feat|ft|featuring|part|e|and|x|y|with|com)\.?\s).*$`)
	reLive     = regexp.MustCompile(`(?i)\b(?:live|ao vivo|en vivo|en directo)\b`)
	reAfter    = regexp.MustCompile(`(?i)\s+[-–—]\s+[^-–—]*\b(?:live|ao vivo|en vivo|en directo|remaster(?:ed|izad[oa])?|version|vers[aã]o|edit)\b[^-–—]*$`)
	reVersion  = regexp.MustCompile(`(?i)\b(?:remix|acoustic|ac[uú]stic[oa]|instrumental|karaok[eê]|sped up|slowed|demo|cover|nightcore)\b`)
	reLine     = regexp.MustCompile(`^\s*(?:\[\d{1,3}:\d{2}(?:[.:]\d{1,3})?\]\s*)+`)
)

// bare is a title without brackets, guests and notes such as "- Live".
func bare(title string) string {
	out := title
	for _, re := range []*regexp.Regexp{reBrackets, reGuest, reAfter} {
		out = re.ReplaceAllString(out, "")
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return title
	}
	return out
}

// first is the main artist of several.
func first(artist string) string {
	if out := strings.TrimSpace(reArtists.ReplaceAllString(artist, "")); out != "" {
		return out
	}
	return artist
}

func version(title string) []string {
	return reVersion.FindAllString(strings.ToLower(title), -1)
}

// tidy keeps the lines that belong into a file with lyrics. Without a single
// one that has a time it returns nothing.
func tidy(text string) string {
	var out strings.Builder
	timed := false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, line))
		if !reLine.MatchString(line) {
			continue
		}
		timed = timed || reLine.ReplaceAllString(line, "") != ""
		out.WriteString(line + "\n")
	}
	if !timed {
		return ""
	}
	return out.String()
}

// plain keeps the letters and digits, in lower case and without accents.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, norm.NFKD.String(s))
}
