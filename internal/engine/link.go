// Package engine turns links into files. It drives yt-dlp and hides its
// options, output format and error messages from the rest of Apolo.
package engine

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// Link is something the user pasted that looks like it can be downloaded.
type Link struct {
	URL string

	// Song and List are both set when the link points to a song that was
	// opened from inside a playlist, so the user has to say which one to get.
	Song, List string
}

// Ambiguous tells whether the user has to choose between song and playlist.
func (l Link) Ambiguous() bool { return l.Song != "" && l.List != "" }

var (
	// ErrNoLink means that the text has no web address in it.
	ErrNoLink = errors.New("no link in text")
	// ErrManyLinks means that it has several, and Apolo takes one at a time.
	ErrManyLinks = errors.New("more than one link in text")
)

// ProtectedError means that the service encrypts its songs.
type ProtectedError struct{ Service string }

func (e *ProtectedError) Error() string { return e.Service + " songs are encrypted" }

var (
	reURL  = regexp.MustCompile(`(?i)https?://[^\s<>"']+`)
	reBare = regexp.MustCompile(`(?i)(?:^|\s)((?:[a-z0-9-]+\.)+[a-z]{2,}/[^\s<>"']+)`)
)

var protected = map[string]string{
	"spotify.com":      "Spotify",
	"spotify.link":     "Spotify",
	"deezer.com":       "Deezer",
	"music.apple.com":  "Apple Music",
	"tidal.com":        "Tidal",
	"music.amazon.com": "Amazon Music",
}

// ParseLink finds a link in pasted text and cleans it up.
func ParseLink(text string) (Link, error) {
	all := reURL.FindAllString(text, -1)
	if all == nil {
		for _, m := range reBare.FindAllStringSubmatch(text, -1) {
			all = append(all, "https://"+m[1])
		}
	}
	var link Link
	err := ErrNoLink
	for _, raw := range all {
		// The same one twice is still one. Taking the first of several without
		// a word would leave the others behind.
		switch next, wrong := parse(raw); {
		case errors.Is(wrong, ErrNoLink):
		case errors.Is(err, ErrNoLink):
			link, err = next, wrong
		case next.URL != link.URL:
			return Link{}, ErrManyLinks
		}
	}
	return link, err
}

func parse(raw string) (Link, error) {
	raw = strings.TrimRight(raw, ".,;)]}")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return Link{}, ErrNoLink
	}
	host := strings.ToLower(u.Hostname())
	for domain, name := range protected {
		if under(host, domain) || (name == "Amazon Music" && strings.HasPrefix(host, "music.amazon.")) {
			return Link{}, &ProtectedError{name}
		}
	}
	if under(host, "youtube.com") || host == "youtu.be" {
		return youtube(u, host), nil
	}
	return Link{URL: raw}, nil
}

func under(host, domain string) bool {
	return host == domain || strings.HasSuffix(host, "."+domain)
}

func youtube(u *url.URL, host string) Link {
	q := u.Query()
	id, list := q.Get("v"), q.Get("list")
	if host == "youtu.be" {
		id = strings.Trim(u.Path, "/")
	}
	if id == "" {
		return Link{URL: u.String()}
	}
	base := "https://www.youtube.com"
	if host == "music.youtube.com" {
		base = "https://music.youtube.com"
	}
	song := base + "/watch?v=" + url.QueryEscape(id)
	if list == "" || !shareable(list) {
		return Link{URL: song}
	}
	return Link{URL: song, Song: song, List: base + "/playlist?list=" + url.QueryEscape(list)}
}

// shareable is false for lists that only exist for the person watching:
// endless mixes, "watch later" and "liked videos".
func shareable(list string) bool {
	if strings.HasPrefix(list, "RDCLAK") {
		return true // playlists curated by YouTube Music
	}
	return !strings.HasPrefix(list, "RD") && list != "WL" && list != "LL" && list != "LM"
}
