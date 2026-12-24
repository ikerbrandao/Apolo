package engine

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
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

	Replace map[int]string // old files of tracks that are in the folder already
	Numbers map[int]string // what the names in a playlist begin with, if not Media.Number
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
	var left patience
	var workers sync.WaitGroup
	for range min(Parallel, len(b.Picks)) {
		workers.Go(func() {
			for i := range queue {
				if why := left.lost(); why != "" {
					events <- Event{Track: i, Stage: Failed, Problem: &Problem{Later, why}}
					continue
				}
				left.heard(e.fetch(ctx, b, i, events, &login))
			}
		})
	}
	go func() {
		workers.Wait()
		close(events)
	}()
	return events
}

// patience runs out when one track after the other fails for a reason that the
// next one shares. Asking for all of the others anyway would only make a site
// refuse for longer.
type patience struct {
	mu     sync.Mutex
	failed int    // in a row
	why    string // set when it is over
}

func (p *patience) heard(problem *Problem) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if problem == nil || !problem.Reason.Shared() {
		p.failed = 0
	} else if p.failed++; p.failed >= 3 && p.why == "" {
		p.why = "stopped after: " + problem.Detail
	}
}

func (p *patience) lost() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.why
}

// fetch downloads one track, trying again when the failure may be temporary. It
// returns why it gave up.
func (e *Engine) fetch(ctx context.Context, b Batch, i int, events chan<- Event, login *atomic.Bool) *Problem {
	const attempts = 2
	link := b.Media.Tracks[i].URL
	if login.Load() {
		if signed := e.signIn(Robot, link); signed != nil {
			e = signed
		}
	}
	for n := 1; ; n++ {
		events <- Event{Track: i, Stage: Looking}
		songs, problem := e.attempt(ctx, b, i, events)
		if ctx.Err() != nil {
			return nil
		}
		if problem == nil {
			for _, s := range songs {
				done := Event{Track: i, Stage: Finished, Percent: 1, Path: s.path}
				if b.Choice.Lyrics && !b.Choice.Video {
					events <- Event{Track: i, Stage: Reading, Percent: 1}
					done.Lyrics = e.sing(ctx, s.path, s.tags)
				}
				events <- done
			}
			return nil
		}
		if signed := e.signIn(problem.Reason, link); signed != nil {
			e, n = signed, 0
			login.Store(true)
			continue
		}
		if n == attempts || !problem.Passing() {
			events <- Event{Track: i, Stage: Failed, Problem: problem}
			return problem
		}
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return nil
		}
	}
}

// song is a finished file and the tags that went into it.
type song struct {
	path string
	tags Tags
}

// attempt downloads a track. Nearly every one is a single file, but some links
// of a playlist hold several.
func (e *Engine) attempt(ctx context.Context, b Batch, i int, events chan<- Event) ([]song, *Problem) {
	fail := func(r Reason, err error) ([]song, *Problem) { return nil, &Problem{r, clean(err.Error())} }
	work, err := workplace(b.Dir)
	if err != nil {
		return fail(Disk, err)
	}
	defer os.RemoveAll(work)
	link := b.Media.Tracks[i].URL
	login, forget, problem := e.cookies(ctx, link)
	if problem != nil {
		return nil, problem
	}
	defer forget()

	// Texts of a site end up in the output too. They cannot pass for a line of
	// yt-dlp without this word.
	parts := newParts(rand.Text(), b.Choice.Video)
	args := append(login, b.args(i, parts.mark)...)
	if b.Media.raw != nil {
		// The lookup already has everything yt-dlp needs. If it went stale
		// meanwhile, yt-dlp goes back to the link by itself.
		const details = "info.json"
		if err := os.WriteFile(filepath.Join(work, details), b.Media.raw, 0o600); err != nil {
			return fail(Disk, err)
		}
		args = append(args, "--load-info-json", details)
	} else {
		args = append(args, "--", link)
	}

	cmd := e.command(ctx, args...)
	cmd.Dir = work
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, w := io.Pipe()
	cmd.Stdout = w
	wait, err := start(cmd)
	if err != nil {
		return fail(Unknown, err)
	}
	var reader sync.WaitGroup
	reader.Go(func() {
		lines := bufio.NewScanner(out)
		lines.Buffer(nil, 1<<20)
		for lines.Scan() {
			if ev, ok := parts.read(lines.Text()); ok {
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
	case ctx.Err() != nil:
		return fail(Unknown, ctx.Err())
	case err != nil && stderr.Len() == 0:
		return fail(Unknown, err)
	case err != nil:
		return nil, e.diagnose(stderr.String())
	case len(parts.songs) == 0 && parts.live:
		return fail(Live, errors.New("this is a live stream"))
	case len(parts.songs) == 0:
		return fail(Unknown, errors.New("yt-dlp finished without a file"))
	}
	old := b.Replace[i]
	for n := range parts.songs {
		s := &parts.songs[n]
		if s.path, err = b.place(i, filepath.Join(work, filepath.Base(s.path)), old, s.tags); err != nil {
			return fail(Disk, err)
		}
		old = "" // which only one of them can replace
	}
	return parts.songs, nil
}

// sing puts synced lyrics next to a song, in a file that players look for. It
// tells whether there are any; a song without them is still a song.
func (e *Engine) sing(ctx context.Context, path string, t Tags) bool {
	file := strings.TrimSuffix(path, filepath.Ext(path)) + ".lrc"
	if _, err := os.Lstat(file); err == nil {
		return true // which somebody may have corrected by hand
	}
	text, err := lyrics.Find(ctx, lyrics.Song{Title: t.Title, Artist: t.Artist, Album: t.Album, Length: e.length(ctx, path)})
	if err != nil || text == "" {
		return false
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return errors.Is(err, fs.ErrExist)
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Close()); err != nil {
		_ = os.Remove(file)
	}
	return err == nil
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

// args translates a choice into yt-dlp options.
func (b Batch) args(i int, mark string) []string {
	// Apolo names the file itself, so it needs to know what is in there. JSON
	// keeps every answer on its line.
	about := "%(title|)j\t\t"
	if !b.Choice.Video {
		about = "%(meta_title,title|)j\t%(meta_artist|)j\t%(meta_album,album|)j"
	}
	args := []string{
		// --print alone would send half of the progress to stderr.
		"--no-quiet", "--newline", "--progress", "--progress-delta", "0.1",
		"--no-playlist", "--no-mtime",
		"--retries", "5", "--fragment-retries", "5", "--concurrent-fragments", "4",
		"--progress-template", "download:" + mark + "\tdown\t%(progress.status)s\t%(progress.downloaded_bytes)s\t%(progress.total_bytes)s\t%(progress.total_bytes_estimate)s\t%(progress.speed)s",
		"--progress-template", "postprocess:" + mark + "\tpost\t%(progress.status)s\t%(progress.postprocessor)s",
		"--print", "after_move:" + mark + "\tfile\t%(filepath)j\t" + about,
		// A stream has no end.
		"--match-filters", "!is_live", "--print", "pre_process:" + mark + "\tlive\t%(is_live|)j",
		"--output", "%(autonumber)s.%(ext)s",
		"--embed-metadata",
		// The description is an advert more often than not.
		"--parse-metadata", ":(?P<meta_comment>)",
		"--parse-metadata", ":(?P<meta_description>)",
		"--parse-metadata", ":(?P<meta_synopsis>)",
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
	number := 0
	if b.Media.List {
		if number, _ = strconv.Atoi(strings.TrimRight(b.number(i), "- ")); number == 0 {
			number = i + 1
		}
	}
	args = append(args, b.Media.tagArgs(i, number)...)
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

// Number is what the names of the files of a playlist begin with: the place of
// the track in it.
func (m *Media) Number(i int) string { return fmt.Sprintf("%0*d - ", m.Digits(), i+1) }

// Digits is how long the numbers of a playlist are. Playlists grow, and files
// with longer numbers than the others would not sort well.
func (m *Media) Digits() int { return max(2, len(strconv.Itoa(len(m.Tracks)*3/2))) }

// parts follows the files that make up one track: a video usually comes as
// one file with the picture and another with the sound.
type parts struct {
	mark       string // starts every line of yt-dlp output that is meant for Apolo
	want, done int
	base       int64

	songs []song // the finished files, still in the work folder
	live  bool   // it was a stream, so there will be none
}

func newParts(mark string, video bool) *parts {
	if video {
		return &parts{mark: mark, want: 2}
	}
	return &parts{mark: mark, want: 1}
}

// read takes in a line of yt-dlp output. It returns an event if there is one.
func (p *parts) read(line string) (Event, bool) {
	f := strings.Split(line, "\t")
	if f[0] != p.mark || len(f) < 3 {
		return Event{}, false
	}
	switch {
	case f[1] == "file" && len(f) == 6:
		if path := text(f[2]); path != "" {
			p.songs = append(p.songs, song{path, Tags{clean(text(f[3])), clean(text(f[4])), clean(text(f[5]))}})
		}
	case f[1] == "live":
		p.live = f[2] == "true"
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

// text reads a JSON string, which is empty when yt-dlp knows nothing.
func text(s string) string {
	var out string
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
