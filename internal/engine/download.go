package engine

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ikerbrandao/Apolo/internal/lyrics"
)

// Audio formats.
const (
	MP3  = "mp3"
	M4A  = "m4a"
	Opus = "opus"
	FLAC = "flac"
)

// Choice is what the user wants out of a link.
type Choice struct {
	Video  bool
	Audio  string // one of the audio formats
	Height int    // largest video height, 0 for the best there is
	Lyrics bool   // look for synced lyrics, only for music
}

// Stage is how far along a track is.
type Stage int

const (
	Waiting Stage = iota
	Looking
	Downloading
	Converting
	Tagging
	Reading // the lyrics
	Finished
	Failed
)

// Event is news about one track of a batch.
type Event struct {
	Track   int
	Stage   Stage
	Percent float64 // 0..1
	Bytes   int64
	Total   int64
	Speed   float64 // bytes per second
	Path    string  // the finished file
	Lyrics  bool    // there is a file with its lyrics too
	Problem *Problem
}

// Batch is a set of tracks to download into a folder.
type Batch struct {
	Media  *Media
	Picks  []int // positions in Media.Tracks
	Choice Choice
	Dir    string

	Replace map[int]bool // tracks whose old file has to go
}

// Parallel is how many tracks are downloaded at the same time. More than this
// makes YouTube slow everyone down.
const Parallel = 3

// Download starts a batch. The channel is closed when all tracks are done or
// ctx is canceled; it must be drained.
func (e *Engine) Download(ctx context.Context, b Batch) <-chan Event {
	events := make(chan Event, 64)
	queue := make(chan int)
	go func() {
		defer close(queue)
		for _, i := range b.Picks {
			select {
			case queue <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	// Once a site wanted a login for one track, it will for the others.
	var login atomic.Bool
	login.Store(b.Media.signedIn)
	var workers sync.WaitGroup
	for range min(Parallel, len(b.Picks)) {
		workers.Go(func() {
			for i := range queue {
				e.fetch(ctx, b, i, events, &login)
			}
		})
	}
	go func() {
		workers.Wait()
		close(events)
	}()
	return events
}

// fetch downloads one track, trying again when the failure may be temporary.
func (e *Engine) fetch(ctx context.Context, b Batch, i int, events chan<- Event, login *atomic.Bool) {
	const attempts = 2
	if login.Load() {
		if signed := e.signIn(Robot); signed != nil {
			e = signed
		}
	}
	for n := 1; ; n++ {
		events <- Event{Track: i, Stage: Looking}
		path, tags, problem := e.attempt(ctx, b, i, events)
		if ctx.Err() != nil {
			return
		}
		if problem == nil {
			done := Event{Track: i, Stage: Finished, Percent: 1, Path: path}
			if b.Choice.Lyrics && !b.Choice.Video {
				events <- Event{Track: i, Stage: Reading, Percent: 1}
				done.Lyrics = e.sing(ctx, path, tags)
			}
			events <- done
			return
		}
		if signed := e.signIn(problem.Reason); signed != nil {
			e, n = signed, 0
			login.Store(true)
			continue
		}
		if n == attempts || !problem.Passing() {
			events <- Event{Track: i, Stage: Failed, Problem: problem}
			return
		}
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return
		}
	}
}

// mark starts every line of yt-dlp output that is meant for Apolo.
const mark = "@apolo"

// attempt downloads a track. It returns the file and the tags that went into it.
func (e *Engine) attempt(ctx context.Context, b Batch, i int, events chan<- Event) (path string, tags Tags, problem *Problem) {
	fail := func(r Reason, err string) (string, Tags, *Problem) { return "", Tags{}, &Problem{r, err} }
	// Unfinished files live in a private folder, so the user's folder only
	// ever holds complete songs.
	tmp, err := os.MkdirTemp("", workPrefix)
	if err != nil {
		return fail(Disk, err.Error())
	}
	defer os.RemoveAll(tmp)
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return fail(Disk, err.Error())
	}

	args := b.args(i, tmp)
	if b.Media.raw != nil {
		// The lookup already has everything yt-dlp needs. If it went stale
		// meanwhile, yt-dlp goes back to the link by itself.
		details := filepath.Join(tmp, "info.json")
		if err := os.WriteFile(details, b.Media.raw, 0o600); err != nil {
			return fail(Disk, err.Error())
		}
		args = append(args, "--load-info-json", details)
	} else {
		args = append(args, "--", b.Media.Tracks[i].URL)
	}

	cmd := e.command(ctx, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, w := io.Pipe()
	cmd.Stdout = w
	wait, err := start(cmd)
	if err != nil {
		return fail(Unknown, err.Error())
	}
	var reader sync.WaitGroup
	reader.Go(func() {
		lines := bufio.NewScanner(out)
		lines.Buffer(nil, 1<<20)
		parts := newParts(b.Choice.Video)
		for lines.Scan() {
			if f := strings.Split(lines.Text(), "\t"); len(f) == 5 && f[0] == mark && f[1] == "tags" {
				tags = Tags{clean(f[2]), clean(f[3]), clean(f[4])}
				continue
			}
			if ev, ok := parts.read(lines.Text()); ok {
				if ev.Path != "" {
					path = ev.Path
					continue
				}
				ev.Track = i
				events <- ev
			}
		}
		_, _ = io.Copy(io.Discard, out)
	})
	err = wait()
	w.Close()
	reader.Wait()
	switch {
	case err != nil && stderr.Len() == 0:
		return fail(Unknown, err.Error())
	case err != nil:
		return "", Tags{}, e.diagnose(stderr.String())
	case path == "":
		return fail(Unknown, "yt-dlp finished without a file")
	}
	return path, tags, nil
}

// sing puts synced lyrics next to a song, in a file that players look for. It
// tells whether there are any; a song without them is still a song.
func (e *Engine) sing(ctx context.Context, path string, t Tags) bool {
	text, err := lyrics.Find(ctx, lyrics.Song{Title: t.Title, Artist: t.Artist, Album: t.Album, Length: e.length(ctx, path)})
	if err != nil || text == "" {
		return false
	}
	file := strings.TrimSuffix(path, filepath.Ext(path)) + ".lrc"
	return os.WriteFile(file, []byte(text), 0o644) == nil
}

// length measures a song. The site may have been wrong about it, and lyrics
// have to fit to the second.
func (e *Engine) length(ctx context.Context, path string) time.Duration {
	probe := "ffprobe"
	if e.FFmpeg != "" {
		dir := e.FFmpeg
		if st, err := os.Stat(dir); err == nil && !st.IsDir() {
			dir = filepath.Dir(dir)
		}
		probe = filepath.Join(dir, probe)
	}
	cmd := exec.CommandContext(ctx, probe, "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", path)
	var out bytes.Buffer
	cmd.Stdout = &out
	wait, err := start(cmd)
	if err != nil || wait() != nil {
		return 0
	}
	return time.Duration(number(strings.TrimSpace(out.String())) * float64(time.Second))
}

const workPrefix = "apolo-song-"

// Sweep removes unfinished files left behind by a crash or a power cut.
func Sweep() {
	left, _ := filepath.Glob(filepath.Join(os.TempDir(), workPrefix+"*"))
	for _, dir := range left {
		// Another Apolo may still be busy with the recent ones.
		if st, err := os.Stat(dir); err == nil && time.Since(st.ModTime()) > 24*time.Hour {
			_ = os.RemoveAll(dir)
		}
	}
}

// args translates a choice into yt-dlp options.
func (b Batch) args(i int, tmp string) []string {
	args := []string{
		// --print alone would send half of the progress to stderr.
		"--no-quiet", "--newline", "--progress", "--progress-delta", "0.1",
		"--no-playlist", "--no-mtime",
		"--retries", "5", "--fragment-retries", "5", "--concurrent-fragments", "4",
		"--progress-template", "download:" + mark + "\tdown\t%(progress.status)s\t%(progress.downloaded_bytes)s\t%(progress.total_bytes)s\t%(progress.total_bytes_estimate)s\t%(progress.speed)s",
		"--progress-template", "postprocess:" + mark + "\tpost\t%(progress.status)s\t%(progress.postprocessor)s",
		"--print", "after_move:" + mark + "\tfile\t%(filepath)s",
		"--paths", "home:" + b.Dir, "--paths", "temp:" + tmp,
		"--output", b.name(i) + ".%(ext)s",
		"--trim-filenames", "160",
		"--embed-metadata",
		// The description is an advert more often than not.
		"--parse-metadata", ":(?P<meta_comment>)",
		"--parse-metadata", ":(?P<meta_description>)",
		"--parse-metadata", ":(?P<meta_synopsis>)",
	}
	if b.Replace[i] {
		args = append(args, "--force-overwrites")
	}
	if b.Choice.Video {
		sort := "res,ext:mp4:m4a"
		if h := b.Choice.Height; h > 0 {
			sort = fmt.Sprintf("res:%d,ext:mp4:m4a", h)
		}
		// Channels made by YouTube for artists are called "Artist - Topic".
		args = append(args, "--replace-in-metadata", "artist,uploader,channel", " - Topic$", "")
		return append(args, "--format", "bestvideo*+bestaudio/best", "--format-sort", sort, "--merge-output-format", "mp4")
	}
	args = append(args, b.Media.tagArgs(i)...)
	if b.Choice.Lyrics {
		args = append(args, "--print", "after_move:"+mark+"\ttags\t%(meta_title)s\t%(meta_artist|)s\t%(meta_album,album|)s")
	}
	source := "bestaudio/best"
	switch b.Choice.Audio {
	case M4A:
		source = "bestaudio[ext=m4a]/bestaudio/best"
	case Opus:
		source = "bestaudio[acodec=opus]/bestaudio/best"
	case MP3:
		args = append(args, "--audio-quality", "320K")
	}
	return append(args, "--format", source, "--extract-audio", "--audio-format", b.Choice.Audio,
		// Album covers are square; video thumbnails are not. They are cropped
		// while being converted, so pictures that are JPEG already have to
		// become something else.
		"--embed-thumbnail", "--convert-thumbnails", "jpg>png/jpg",
		"--postprocessor-args", `ThumbnailsConvertor+ffmpeg_o:-q:v 2 -vf crop="'min(iw,ih)':'min(iw,ih)'"`)
}

// name is the output template of a track, without the extension. Tracks of a
// playlist are numbered so that they sort in the right order.
func (b Batch) name(i int) string {
	name := "%(title)s"
	if !b.Choice.Video {
		name = "%(meta_title)s"
		if t := &b.Media.Tracks[i]; t.Artist != "" || !b.Media.settled(t.Artist, t.found.Artist) {
			name = "%(meta_artist&{} - |)s" + name
		}
	}
	if !b.Media.List {
		return name
	}
	return b.Media.Number(i) + name
}

// Number is what the names of the files of a playlist begin with.
func (m *Media) Number(i int) string {
	digits := max(2, len(strconv.Itoa(len(m.Tracks))))
	return fmt.Sprintf("%0*d - ", digits, i+1)
}

// parts follows the files that make up one track: a video usually comes as
// one file with the picture and another with the sound.
type parts struct {
	want, done int
	base       int64
}

func newParts(video bool) *parts {
	if video {
		return &parts{want: 2}
	}
	return &parts{want: 1}
}

// read turns a line of yt-dlp output into an event.
func (p *parts) read(line string) (Event, bool) {
	f := strings.Split(line, "\t")
	if f[0] != mark || len(f) < 3 {
		return Event{}, false
	}
	switch {
	case f[1] == "file":
		return Event{Path: strings.Join(f[2:], "\t")}, true
	case f[1] == "down" && len(f) == 7:
		got, total := number(f[3]), number(f[4])
		if total <= 0 {
			total = number(f[5])
		}
		ev := Event{Stage: Downloading, Bytes: p.base + int64(got), Speed: number(f[6])}
		if total > 0 {
			ev.Total = p.base + int64(total)
			// The picture is most of a video, so it gets most of the bar.
			lo, hi := 0.0, 1.0
			if p.want == 2 {
				lo, hi = 0, 0.9
				if p.done > 0 {
					lo, hi = 0.9, 1
				}
			}
			ev.Percent = lo + (hi-lo)*min(1, got/total)
		}
		if f[2] == "finished" {
			p.done++
			p.base += int64(got)
		}
		return ev, true
	case f[1] == "post" && len(f) == 4 && f[2] == "started":
		switch f[3] {
		case "ExtractAudio", "Merger", "VideoRemuxer", "VideoConvertor":
			return Event{Stage: Converting, Percent: 1}, true
		case "Metadata", "EmbedThumbnail":
			return Event{Stage: Tagging, Percent: 1}, true
		}
	}
	return Event{}, false
}

func number(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}
