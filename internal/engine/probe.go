package engine

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Track is one song or video.
type Track struct {
	Tags            // the user may correct them
	Site     string // the title on the site
	Duration time.Duration
	URL      string
	IDs      []string // what tells it apart from all others

	found Tags // before anyone corrected them
}

// Media is what a link leads to.
type Media struct {
	Title  string
	Artist string
	Cover  string // address of the artwork
	Tracks []Track
	List   bool     // a playlist, album or channel
	IDs    []string // what tells the playlist apart from others of the same name

	Heights []int // video sizes on offer, best first; only for a single track
	Hidden  int   // entries of the playlist that are private, deleted or still live

	raw      []byte // full details of a single track, so they are not fetched twice
	signedIn bool   // the site only showed it after a login
}

// Length is the playing time of all tracks.
func (m *Media) Length() time.Duration {
	var d time.Duration
	for _, t := range m.Tracks {
		d += t.Duration
	}
	return d
}

type info struct {
	Type       string  `json:"_type"`
	ID         string  `json:"id"`
	Extractor  string  `json:"extractor_key"`
	From       string  `json:"ie_key"` // the same in the entries of a playlist
	Title      string  `json:"title"`
	Track      string  `json:"track"`
	Artist     string  `json:"artist"`
	Album      string  `json:"album"`
	Channel    string  `json:"channel"`
	Uploader   string  `json:"uploader"`
	Duration   float64 `json:"duration"`
	IsLive     bool    `json:"is_live"`
	Status     string  `json:"live_status"`
	URL        string  `json:"url"`
	WebpageURL string  `json:"webpage_url"`
	Thumbnail  string  `json:"thumbnail"`
	Thumbnails []struct {
		URL           string
		Width, Height int
	} `json:"thumbnails"`
	Formats []struct {
		Height int    `json:"height"`
		VCodec string `json:"vcodec"`
	} `json:"formats"`
	Entries []*info `json:"entries"`
}

// Probe looks up a link without downloading anything.
func (e *Engine) Probe(ctx context.Context, link string, list bool) (*Media, error) {
	which := "--no-playlist"
	if list {
		which = "--yes-playlist"
	}
	login, forget, problem := e.cookies(ctx, link)
	if problem != nil {
		return nil, problem
	}
	defer forget()
	out, err := e.run(ctx, append(login, "--no-warnings", "--dump-single-json", "--flat-playlist", which, "--", link)...)
	if err != nil {
		var p *Problem
		if errors.As(err, &p) {
			if signed := e.signIn(p.Reason, link); signed != nil {
				return signed.Probe(ctx, link, list)
			}
		}
		return nil, err
	}
	m, err := decode(out)
	if err == nil {
		m.signedIn = e.signedIn
	}
	return m, err
}

func decode(raw []byte) (*Media, error) {
	var in *info
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, &Problem{Unknown, "yt-dlp: " + err.Error()}
	}
	if in == nil {
		return nil, &Problem{Empty, "nothing found"}
	}
	m := &Media{Title: in.name(), Artist: in.by(), Cover: in.cover()}
	if in.Type != "playlist" && in.Type != "multi_video" {
		if in.live() {
			return nil, &Problem{Live, "this is a live stream"}
		}
		m.Tracks = []Track{in.track()}
		m.raw = raw
		for _, f := range in.Formats {
			if f.Height > 0 && f.VCodec != "none" && !slices.Contains(m.Heights, f.Height) {
				m.Heights = append(m.Heights, f.Height)
			}
		}
		slices.Sort(m.Heights)
		slices.Reverse(m.Heights)
		return m, nil
	}
	m.List, m.IDs = true, in.ids()
	m.collect(in.Entries)
	if len(m.Tracks) == 0 {
		return nil, &Problem{Empty, "the playlist has no public tracks"}
	}
	return m, nil
}

// collect flattens entries; channels hold one playlist per tab.
func (m *Media) collect(entries []*info) {
	for _, e := range entries {
		switch {
		case e == nil:
			m.Hidden++
		case len(e.Entries) > 0:
			m.collect(e.Entries)
		case e.link() == "", e.live(), e.Title == "[Private video]", e.Title == "[Deleted video]":
			m.Hidden++
		default:
			if m.Cover == "" {
				m.Cover = e.cover()
			}
			m.Tracks = append(m.Tracks, e.track())
		}
	}
}

// live tells whether there is no recording yet. A stream has no end, so getting
// it would go on until the disk is full.
func (in *info) live() bool {
	return in.IsLive || in.Status == "is_live" || in.Status == "is_upcoming"
}

func (in *info) track() Track {
	tags := in.tags()
	return Track{
		Tags:     tags,
		found:    tags,
		Site:     clean(in.Title),
		Duration: time.Duration(in.Duration * float64(time.Second)),
		URL:      in.link(),
		IDs:      in.ids(),
	}
}

// ids are the names under which a song is remembered. Not every playlist tells
// the ID of its songs, but the address is always there.
func (in *info) ids() []string {
	var out []string
	site := in.Extractor
	if site == "" {
		site = in.From
	}
	// "Generic" stands for all sites that yt-dlp does not know by name.
	if site != "" && site != "Generic" && in.ID != "" {
		out = append(out, strings.ToLower(site)+" "+in.ID)
	}
	if link := in.link(); link != "" {
		out = append(out, link)
	}
	return out
}

func (in *info) link() string {
	if in.WebpageURL != "" {
		return in.WebpageURL
	}
	return in.URL
}

func (in *info) name() string {
	for _, s := range []string{in.Track, in.Title} {
		if s = clean(s); s != "" {
			return s
		}
	}
	return clean(in.link())
}

func (in *info) by() string {
	for _, s := range []string{in.Artist, in.Channel, in.Uploader} {
		if s = clean(s); s != "" {
			return strings.TrimSuffix(s, " - Topic")
		}
	}
	return ""
}

// cover picks a picture that is big enough to look sharp but quick to load.
func (in *info) cover() string {
	best, size := "", 0
	for _, t := range in.Thumbnails {
		if t.URL == "" || t.Width > 1300 {
			continue
		}
		if t.Width >= size {
			best, size = t.URL, t.Width
		}
	}
	if best == "" || size == 0 && in.Thumbnail != "" {
		return in.Thumbnail
	}
	return best
}

// clean removes line breaks and control characters, which would otherwise
// break the layout of the terminal.
func clean(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return r < 0x20 || r >= 0x7f && r < 0xa0 || r == ' '
	}), " ")
}
