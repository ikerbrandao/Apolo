package engine

import (
	"regexp"
	"strings"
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

// File is the name of the file, without what no system allows there. yt-dlp has
// the last word on it, and replaces the same characters.
func (t Tags) File() string { return allowed.Replace(t.String()) }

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

// tags works out the title and the artist. Changes here have to be made in
// tagArgs too.
func (in *info) tags() Tags {
	artist, channel := without(channels, clean(in.Artist)), clean(in.Channel)
	if channel == "" {
		channel = clean(in.Uploader)
	}
	channel = without(channels, channel)
	t := Tags{Title: without(noise, clean(in.Track)), Artist: artist, Album: clean(in.Album)}
	if t.Title == "" {
		t.Title = aside.ReplaceAllString(without(noise, clean(in.Title)), " $1")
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
		t.Title = in.link()
	}
	return t
}

// settled tells whether a tag is written as it is: because everything about the
// song is known, or because the user changed it. Otherwise yt-dlp decides.
func (m *Media) settled(now, found string) bool { return m.raw != nil || now != found }

// tagArgs makes yt-dlp write the tags of a track.
func (m *Media) tagArgs(i int) []string {
	t := &m.Tracks[i]
	var args []string
	parse := func(from, to string) { args = append(args, "--parse-metadata", from+":"+to) }
	if m.raw == nil {
		remove := func(fields string, rules []*regexp.Regexp) {
			for _, re := range rules {
				args = append(args, "--replace-in-metadata", fields, re.String(), "")
			}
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
	for _, f := range []struct{ name, now, found string }{
		{"title", t.Title, t.found.Title}, {"artist", t.Artist, t.found.Artist}, {"album", t.Album, t.found.Album},
	} {
		if m.settled(f.now, f.found) {
			// The brackets keep yt-dlp from taking a single word for the name
			// of a field.
			parse("["+strings.NewReplacer("%", "%%", ":", `\:`).Replace(f.now)+"]", `^\[(?P<meta_`+f.name+`>.*)\]$`)
		}
	}
	return args
}
