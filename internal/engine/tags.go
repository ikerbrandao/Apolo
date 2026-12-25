package engine

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ikerbrandao/Apolo/internal/platform"
)

// Tags are what a player shows about a song.
type Tags struct{ Title, Artist, Album string }

// String is also the name of the file.
func (t Tags) String() string {
	if t.Artist == "" {
		return t.Title
	}
	return t.Artist + " - " + t.Title
}

// Names of files can have 255 bytes on most systems. These limits leave room for
// a number in front and for the extension.
const (
	longestName  = 160 // characters
	heaviestName = 220 // bytes, which matters for other scripts and for emoji
)

// File is the name of the file, without its extension: the tags, less what some
// system does not allow there.
func (t Tags) File() string {
	// A dot in front hides a file, and a dash looks like an option to programs.
	name := strings.TrimLeft(allowed.Replace(clean(t.String())), ".- ")
	name = strings.TrimSpace(shorten(name, longestName))
	for len(name) > heaviestName {
		_, last := utf8.DecodeLastRuneInString(name)
		name = strings.TrimSpace(name[:len(name)-last])
	}
	if name == "" || platform.Reserved(name) {
		return "_" + name
	}
	return name
}

// shorten keeps the first n characters.
func shorten(s string, n int) string {
	for i := range s {
		if n--; n < 0 {
			return s[:i]
		}
	}
	return s
}

var allowed = strings.NewReplacer(`"`, "＂", "*", "＊", ":", "：", "<", "＜", ">", "＞", "?", "？", "|", "｜", "/", "⧸", `\`, "⧹")

// Correct replaces the tags with those of the user. A song without a title gets
// back the one that was found.
func (t *Track) Correct(now Tags) {
	now = Tags{clean(now.Title), clean(now.Artist), clean(now.Album)}
	if now.Title == "" {
		now.Title = t.found.Title
	}
	t.Tags = now
}

// Sites have one title for everything, such as "Artist - Song (Official Video)
// [4K]". The rules below take it apart. Apolo follows them for what it shows,
// and yt-dlp follows the same ones for the songs of a playlist, which it knows
// much better than Apolo by the time it downloads them. So the expressions have
// to mean the same in Go and in Python.
const (
	official = `(?:official|oficial|officiel(?:le)?|offizielles?|ufficiale)`
	clip     = `(?:(?:music|lyrics?|hd)[ -])?(?:v[ií]deo(?:[ -]?clipe?)?|clipe?|[aá]udio|visuali[sz]er|visualizador|lyrics?)`
	sharp    = `(?:u?hd|hq|[48]k|\d{3,4}p(?:60)?|\d\d ?fps)`
	words    = `(?:(?:with|com|con) )?(?:lyrics?|letras?|legendas?)|legendad[oa]|subtitulad[oa]|tradu[cç][aã]o`
	advert   = `(?:` + official + `|` + clip + `|` + sharp + `|` + words + `|m/?v)`
	// These say nothing about the song when they come after one of the others.
	rest = `(?:[\s,/|•·&+-]+(?:` + advert + `|music|musical|remaster(?:ed|izado|izada)?|in|em|and|e|full|(?:19|20)\d\d))*`
)

// noise is what does not belong in the title of a song.
var noise = compile(
	`(?i)\s*[(\[{【「]\s*`+advert+rest+`\s*[)\]}】」]`,
	`(?i)(?:\s+|\s*[-–—|•·/]+\s*)(?:`+official+`[ -]`+clip+`|`+clip+`[ -]`+official+`|(?:music|lyrics?) video)`+rest+`\s*$`,
	`(?i)\s+(?:[-–—|•·/]+\s*|(?:in|em)\s+)?`+sharp+`\s*$`,
	`\s+[-–—|•·/]+\s*$`,
)

// channels are what sites add to the name of an artist.
var channels = compile(
	`(?i)\s+-\s+topic$`,
	`(?i)vevo$`,
	`(?i)\s+`+official+`(?:\s+(?:channel|canal|music))?$`,
)

const dash = `\s+[-–—]\s+`

// aside is a note behind a dash, such as "Song - (From the Movie)". What comes
// before it is not an artist, so the dash has to go.
var aside = regexp.MustCompile(dash + `([(\[{【「][^()\[\]{}【】「」]*[)\]}】」])\s*$`)

var reDash = regexp.MustCompile(dash)

func compile(list ...string) []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(list))
	for i, s := range list {
		out[i] = regexp.MustCompile(s)
	}
	return out
}

// without removes what the rules find, unless nothing would be left.
func without(rules []*regexp.Regexp, s string) string {
	out := s
	for _, re := range rules {
		out = re.ReplaceAllString(out, "")
	}
	if out = strings.TrimSpace(out); out == "" {
		return s
	}
	return out
}

// longestTag is where names from a site are cut. Python takes minutes to apply
// the rules to a very long one, and no song has such a name.
const longestTag = 300

// tags works out the title and the artist. Changes here have to be made in
// tagArgs too.
func (in *info) tags() Tags {
	tag := func(s string) string { return shorten(clean(s), longestTag) }
	artist, channel := without(channels, tag(in.Artist)), tag(in.Channel)
	if channel == "" {
		channel = tag(in.Uploader)
	}
	channel = without(channels, channel)
	t := Tags{Title: without(noise, tag(in.Track)), Artist: artist, Album: clean(in.Album)}
	if t.Title == "" {
		t.Title = aside.ReplaceAllString(without(noise, tag(in.Title)), " $1")
		all := reDash.FindAllStringIndex(t.Title, -1)
		if len(all) > 0 {
			first, last := all[0], all[len(all)-1]
			switch before, after := t.Title[:first[0]], t.Title[last[1]:]; {
			case artist != "":
				if strings.EqualFold(before, artist) {
					t.Title = t.Title[first[1]:]
				}
			case strings.EqualFold(after, channel):
				t.Title, t.Artist = t.Title[:last[0]], channel
			default:
				t.Title, t.Artist = t.Title[first[1]:], before
			}
		}
	}
	if t.Artist == "" {
		t.Artist = channel
	}
	if t.Title == "" {
		t.Title = clean(in.link())
	}
	return t
}

// settled tells whether a tag is written as it is: because everything about the
// song is known, or because the user changed it. Otherwise yt-dlp decides.
func (m *Media) settled(now, found string) bool { return m.raw != nil || now != found }

// literal is text that yt-dlp takes for nothing else, for the first part of
// --parse-metadata.
func literal(s string) string { return strings.NewReplacer("%", "%%", ":", `\:`).Replace(s) }

// tagArgs makes yt-dlp write the tags of a track, which is the given number of
// its playlist.
func (m *Media) tagArgs(i, number int) []string {
	t := &m.Tracks[i]
	var args []string
	parse := func(from, to string) { args = append(args, "--parse-metadata", from+":"+to) }
	if m.raw == nil {
		remove := func(fields string, rules []*regexp.Regexp) {
			for _, re := range rules {
				args = append(args, "--replace-in-metadata", fields, re.String(), "")
			}
		}
		// First what clean and shorten do to every name.
		for _, rule := range [][2]string{{`[\x00-\x20\x7f-\x9f]+`, " "}, {fmt.Sprintf(`(?s)^(.{%d}).+$`, longestTag), `\1`}} {
			args = append(args, "--replace-in-metadata", "track,title,artist,channel,uploader", rule[0], rule[1])
		}
		const title = `^\s*(?P<meta_title>\S.*?)\s*$`
		parse("%(track,title)s", title)
		remove("track,title", noise)
		args = append(args, "--replace-in-metadata", "title", aside.String(), ` \1`)
		remove("artist,channel,uploader", channels)
		// "Artist - Song" from someone else, "Song - Artist" from the artist,
		// and "Artist - Song" when the artist is known anyway.
		const known = "%(track|)s\t%(artist|)s\t%(channel,uploader|)s\t%(title)s"
		parse(known, `(?i)^\t\t(?P<artist>[^\t]+)\t(?P<track>.+)`+dash+`(?P=artist)\s*$`)
		parse(known, `^\t\t[^\t]*\t\s*(?P<artist>\S.*?)`+dash+`(?P<track>.+)$`)
		parse(known, `(?i)^\t(?P<artist>[^\t]+)\t[^\t]*\t\s*(?P=artist)`+dash+`(?P<track>.+)$`)
		parse("%(track,title)s", title)
		parse("%(artist,channel,uploader|)s", `^\s*(?P<meta_artist>\S.*?)\s*$`)
	}
	if m.List {
		// Players sort songs by album and number, so without these a playlist
		// falls apart there. The album of the site comes first: only if there
		// is none, or if the playlist is that album, the number belongs to it.
		title := strings.TrimPrefix(m.Title, "Album - ")
		known := fmt.Sprintf("%%(album|)s\t%%(track_number|)s\t%s\t%d\t%s", literal(title), number, literal(m.artists()))
		parse(known, `^\t[^\t]*\t(?P<meta_album>[^\t]+)\t(?P<meta_track>\d+)\t(?P<meta_album_artist>[^\t]+)$`)
		parse(known, `(?i)^(?P<meta_album>[^\t]+)\t\t(?P=meta_album)\t(?P<meta_track>\d+)\t`)
	}
	for _, f := range []struct{ name, now, found string }{
		{"title", t.Title, t.found.Title}, {"artist", t.Artist, t.found.Artist}, {"album", t.Album, t.found.Album},
	} {
		if m.settled(f.now, f.found) {
			// The brackets keep yt-dlp from taking a single word for the name
			// of a field.
			parse("["+literal(f.now)+"]", `^\[(?P<meta_`+f.name+`>.*)\]$`)
		}
	}
	return args
}

// artists is who a playlist is by, for players that group songs: the artist all
// songs share, or the usual words for several.
func (m *Media) artists() string {
	for i := range m.Tracks {
		if a := m.Tracks[i].Artist; a == "" || !strings.EqualFold(a, m.Tracks[0].Artist) {
			return "Various Artists"
		}
	}
	return m.Tracks[0].Artist
}
