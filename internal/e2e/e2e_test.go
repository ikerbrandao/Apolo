//go:build e2e

// Package e2e runs Apolo against the real yt-dlp, ffmpeg and Deno. The songs
// come from a local server, so the tests do not depend on any website.
//
//	go test -tags e2e ./internal/e2e
package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/platform"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

var eng *engine.Engine

func TestMain(m *testing.M) {
	if dir := os.Getenv("APOLO_E2E_LIST"); dir != "" {
		os.Exit(pretend(dir))
	}
	if runtime.GOOS == "windows" {
		// Most people do not have Node.js, but the machines of GitHub do.
		// Hide it, so that installing Deno is tested as well.
		var path []string
		for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
			if _, err := os.Stat(filepath.Join(dir, "node.exe")); err != nil {
				path = append(path, dir)
			}
		}
		os.Setenv("PATH", strings.Join(path, ";"))
	}
	dir := os.Getenv("APOLO_TOOLS")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "apolo-e2e-tools")
	}
	box := tools.Box{Dir: dir}
	var err error
	ok := false
	if eng, ok = box.Find(); !ok {
		fmt.Println("installing tools into", dir)
		if eng, err = box.Setup(context.Background(), nil); err != nil {
			fmt.Println("setup:", err)
			os.Exit(1)
		}
	}
	fmt.Printf("yt-dlp: %s\nffmpeg: %s\njs: %s\n", eng.YtDlp, eng.FFmpeg, eng.JS)
	os.Exit(m.Run())
}

func TestToolsRun(t *testing.T) {
	version, err := eng.Version(t.Context())
	if err != nil || version == "" {
		t.Errorf("yt-dlp: %q, %v", version, err)
	}
	_, js, _ := strings.Cut(eng.JS, ":")
	if out, err := exec.Command(js, "--version").CombinedOutput(); err != nil {
		t.Errorf("%s: %v\n%s", js, err, out)
	}
	if runtime.GOOS == "windows" && !strings.HasPrefix(eng.JS, "deno:") {
		t.Errorf("expected Deno, got %s", eng.JS)
	}
}

func program(name string) string {
	if p, err := exec.LookPath(filepath.Join(eng.FFmpeg, name)); err == nil {
		return p
	}
	return name
}

// serve starts a small website with a song page, a video and a playlist.
func serve(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	make := func(args ...string) {
		out, err := exec.Command(program("ffmpeg"), append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("ffmpeg: %v\n%s", err, out)
		}
	}
	make("-f", "lavfi", "-i", "sine=frequency=440:duration=4", "-c:a", "aac", "-b:a", "128k", filepath.Join(dir, "song.m4a"))
	make("-f", "lavfi", "-i", "testsrc=size=1280x720:rate=1:duration=1", "-frames:v", "1", filepath.Join(dir, "cover.jpg"))
	make("-f", "lavfi", "-i", "testsrc=size=320x180:rate=10:duration=2", "-f", "lavfi", "-i", "sine=duration=2", "-pix_fmt", "yuv420p", filepath.Join(dir, "clip.mp4"))

	mux := http.NewServeMux()
	mux.Handle("/files/", http.StripPrefix("/files/", http.FileServer(http.Dir(dir))))
	mux.HandleFunc("/song", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<html><head><title>Aurora: "ação" 100%% / live?</title>
<meta property="og:image" content="http://%[1]s/files/cover.jpg"></head>
<body><audio src="http://%[1]s/files/song.m4a"></audio></body></html>`, r.Host)
	})
	mux.HandleFunc("/members", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("session"); err != nil || c.Value != "apolo-test" {
			http.Error(w, "who are you?", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, `<html><head><title>Só para membros</title></head><body><audio src="http://%s/files/song.m4a"></audio></body></html>`, r.Host)
	})
	mux.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0"><channel><title>Minha lista</title>`)
		for i := range 5 {
			file := "song.m4a"
			if i == 3 {
				file = "missing.m4a"
			}
			fmt.Fprintf(w, `<item><title>Faixa %d</title><link>http://%s/files/%s?n=%d</link></item>`, i+1, r.Host, file, i)
		}
		fmt.Fprint(w, `</channel></rss>`)
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s.URL
}

type probe struct {
	Streams []struct {
		Codec       string `json:"codec_name"`
		Type        string `json:"codec_type"`
		Bitrate     string `json:"bit_rate"`
		Width       int
		Height      int
		Disposition map[string]int
		Tags        map[string]string
	}
	Format struct{ Tags map[string]string }
}

func inspect(t *testing.T, file string) probe {
	t.Helper()
	out, err := exec.Command(program("ffprobe"), "-v", "error", "-show_streams", "-show_format", "-of", "json", file).Output()
	if err != nil {
		t.Fatalf("ffprobe %s: %v", file, err)
	}
	var p probe
	if err := json.Unmarshal(out, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func collect(t *testing.T, events <-chan engine.Event) (files map[int]string, failed map[int]*engine.Problem, stages map[engine.Stage]bool) {
	t.Helper()
	files, failed, stages = map[int]string{}, map[int]*engine.Problem{}, map[engine.Stage]bool{}
	for ev := range events {
		stages[ev.Stage] = true
		switch ev.Stage {
		case engine.Finished:
			files[ev.Track] = ev.Path
		case engine.Failed:
			failed[ev.Track] = ev.Problem
		}
	}
	return
}

func TestSong(t *testing.T) {
	site := serve(t)
	media, err := eng.Probe(t.Context(), site+"/song", false)
	if err != nil {
		t.Fatal(err)
	}
	if media.List || !strings.Contains(media.Title, "ação") || !strings.HasSuffix(media.Cover, "cover.jpg") {
		t.Fatalf("unexpected media: %+v", media)
	}
	codecs := map[string]string{engine.MP3: "mp3", engine.M4A: "aac", engine.Opus: "opus", engine.FLAC: "flac"}
	for format, codec := range codecs {
		t.Run(format, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "Música & Cia 100%")
			files, failed, stages := collect(t, eng.Download(t.Context(), engine.Batch{
				Media: media, Picks: []int{0}, Choice: engine.Choice{Audio: format}, Dir: dir,
			}))
			if len(failed) > 0 {
				t.Fatalf("failed: %v", failed[0].Detail)
			}
			if !stages[engine.Downloading] || !stages[engine.Tagging] {
				t.Errorf("missing stages: %v", stages)
			}
			if filepath.Dir(files[0]) != dir || filepath.Ext(files[0]) != "."+format {
				t.Fatalf("unexpected file %q", files[0])
			}
			got := inspect(t, files[0])
			sound, cover := false, false
			for _, s := range got.Streams {
				switch s.Type {
				case "audio":
					sound = s.Codec == codec
					if format == engine.MP3 && s.Bitrate != "320000" {
						t.Errorf("bitrate is %s", s.Bitrate)
					}
				case "video":
					cover = s.Width == s.Height && s.Width > 0
				}
			}
			if !sound || !cover {
				t.Errorf("sound %v, square cover %v: %+v", sound, cover, got.Streams)
			}
			if left, _ := os.ReadDir(dir); len(left) != 1 {
				t.Errorf("the folder should only hold the song: %v", left)
			}
		})
	}
}

// TestCorrectedSong saves a song under a name with everything that could go
// wrong between Apolo, yt-dlp, ffmpeg and the system.
func TestCorrectedSong(t *testing.T) {
	media, err := eng.Probe(t.Context(), serve(t)+"/song", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []engine.Tags{
		{Title: `É "isso": 100% \ %(title)s [1/2]?`, Artist: "title", Album: "Álbum: o <melhor> | $1 'x'"},
		{Title: "Only a title"},
	} {
		media.Tracks[0].Correct(want)
		dir := t.TempDir()
		files, failed, _ := collect(t, eng.Download(t.Context(), engine.Batch{
			Media: media, Picks: []int{0}, Choice: engine.Choice{Audio: engine.MP3}, Dir: dir,
		}))
		if len(failed) > 0 {
			t.Fatal(failed[0].Detail)
		}
		if got := filepath.Base(files[0]); got != want.File()+".mp3" {
			t.Errorf("the file is %q, not %q", got, want.File())
		}
		if _, err := os.Stat(files[0]); err != nil {
			t.Error(err)
		}
		if tags := inspect(t, files[0]).Format.Tags; tags["title"] != want.Title || tags["artist"] != want.Artist || tags["album"] != want.Album {
			t.Errorf("the tags are %q, not %+v", tags, want)
		}
	}
}

func TestLyrics(t *testing.T) {
	const words = "[00:00.50] La\n[00:02.00] la la\n"
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"trackName": q.Get("track_name"), "artistName": q.Get("artist_name"), "duration": 9, "syncedLyrics": "[00:01.00] too long"},
			{"trackName": q.Get("track_name"), "artistName": q.Get("artist_name"), "duration": 4.2, "syncedLyrics": words},
		})
	}))
	defer site.Close()
	t.Setenv("APOLO_LYRICS", site.URL)
	media, err := eng.Probe(t.Context(), serve(t)+"/song", false)
	if err != nil {
		t.Fatal(err)
	}
	media.Tracks[0].Correct(engine.Tags{Title: "É 1.5: refrão", Artist: "Alguém"})
	for _, format := range []string{engine.MP3, engine.M4A, engine.Opus, engine.FLAC} {
		t.Run(format, func(t *testing.T) {
			var last engine.Event
			for ev := range eng.Download(t.Context(), engine.Batch{
				Media: media, Picks: []int{0}, Choice: engine.Choice{Audio: format, Lyrics: true}, Dir: t.TempDir(),
			}) {
				last = ev
			}
			if last.Stage != engine.Finished || !last.Lyrics {
				t.Fatalf("no lyrics: %+v", last)
			}
			got, err := os.ReadFile(strings.TrimSuffix(last.Path, format) + "lrc")
			if err != nil || string(got) != words {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
}

// pretend is yt-dlp, except that it knows a playlist with the titles that the
// tests of the engine go through.
func pretend(dir string) int {
	args := os.Args[1:]
	last := args[len(args)-1]
	if slices.Contains(args, "--dump-single-json") {
		list, err := os.ReadFile(filepath.Join(dir, "list.json"))
		if err != nil {
			return 1
		}
		_, _ = os.Stdout.Write(list)
		return 0
	}
	args = append(args[:len(args)-2], "--load-info-json", filepath.Join(dir, last+".json"))
	cmd := exec.Command(os.Getenv("APOLO_E2E_YTDLP"), args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if cmd.Run() != nil {
		return 1
	}
	return 0
}

// TestTitles checks that the songs of a playlist get the names Apolo shows,
// although it is yt-dlp that decides about them.
func TestTitles(t *testing.T) {
	site, dir := serve(t), t.TempDir()
	raw, err := os.ReadFile(filepath.Join("..", "engine", "testdata", "titles.json"))
	if err != nil {
		t.Fatal(err)
	}
	var titles []struct{ In map[string]any }
	if err := json.Unmarshal(raw, &titles); err != nil {
		t.Fatal(err)
	}
	write := func(name string, v any) {
		raw, err := json.Marshal(v)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name+".json"), raw, 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	// Python would need minutes to clean this one up as it is.
	titles = append(titles, struct{ In map[string]any }{map[string]any{"title": "Endless" + strings.Repeat(" ", 20000) + "x", "channel": "Someone"}})
	var entries []any
	for i, c := range titles {
		id := strconv.Itoa(i)
		c.In["id"], c.In["url"] = id, id
		entries = append(entries, c.In)
		song := maps.Clone(c.In)
		delete(song, "url")
		song["extractor"], song["extractor_key"], song["webpage_url"] = "test", "Test", site
		song["formats"] = []any{map[string]any{"format_id": "1", "url": site + "/files/song.m4a", "ext": "m4a", "acodec": "aac", "vcodec": "none"}}
		write(id, song)
	}
	write("list", map[string]any{"_type": "playlist", "title": "Titles", "entries": entries})

	fake := *eng
	if fake.YtDlp, err = os.Executable(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APOLO_E2E_LIST", dir)
	t.Setenv("APOLO_E2E_YTDLP", eng.YtDlp)
	media, err := fake.Probe(t.Context(), "list", true)
	if err != nil {
		t.Fatal(err)
	}
	picks := make([]int, len(media.Tracks))
	for i := range picks {
		picks[i] = i
	}
	media.Tracks[1].Correct(engine.Tags{Title: "Corrected: by hand", Album: "Mine"})
	files, failed, _ := collect(t, fake.Download(t.Context(), engine.Batch{
		Media: media, Picks: picks, Choice: engine.Choice{Audio: engine.M4A}, Dir: t.TempDir(),
	}))
	for i, p := range failed {
		t.Errorf("%d failed: %s", i, p.Detail)
	}
	for i, file := range files {
		want := media.Tracks[i].Tags
		album := want.Album
		if album == "" {
			album = "Titles" // the playlist, for want of a better one
		}
		if got := filepath.Base(file); got != media.Number(i)+want.File()+".m4a" {
			t.Errorf("%d: the file is %q, not %q", i, got, want.File())
		}
		if tags := inspect(t, file).Format.Tags; tags["title"] != want.Title || tags["artist"] != want.Artist || tags["album"] != album {
			t.Errorf("%d: the tags are %q, not %+v", i, tags, want)
		}
	}
}

func TestVideo(t *testing.T) {
	site := serve(t)
	media, err := eng.Probe(t.Context(), site+"/files/clip.mp4", false)
	if err != nil {
		t.Fatal(err)
	}
	files, failed, _ := collect(t, eng.Download(t.Context(), engine.Batch{
		Media: media, Picks: []int{0}, Choice: engine.Choice{Video: true, Height: 720}, Dir: t.TempDir(),
	}))
	if len(failed) > 0 {
		t.Fatal(failed[0].Detail)
	}
	if filepath.Ext(files[0]) != ".mp4" || len(inspect(t, files[0]).Streams) != 2 {
		t.Errorf("unexpected file %q", files[0])
	}
}

func TestPlaylist(t *testing.T) {
	site := serve(t)
	media, err := eng.Probe(t.Context(), site+"/list", true)
	if err != nil {
		t.Fatal(err)
	}
	if !media.List || len(media.Tracks) != 5 || media.Title != "Minha lista" {
		t.Fatalf("unexpected media: %+v", media)
	}
	files, failed, _ := collect(t, eng.Download(t.Context(), engine.Batch{
		Media: media, Picks: []int{0, 2, 3, 4}, Choice: engine.Choice{Audio: engine.M4A}, Dir: t.TempDir(),
	}))
	if len(files) != 3 || len(failed) != 1 || failed[3] == nil || failed[3].Reason != engine.Gone {
		t.Fatalf("files %v, failed %v", files, failed)
	}
	if name := filepath.Base(files[2]); !strings.HasPrefix(name, "03 - ") {
		t.Errorf("tracks should be numbered, got %q", name)
	}
}

func TestCancel(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mp4")
		w.Header().Set("Content-Length", "100000000")
		for r.Context().Err() == nil {
			if _, err := w.Write(make([]byte, 4096)); err != nil {
				return
			}
			w.(http.Flusher).Flush()
			time.Sleep(20 * time.Millisecond)
		}
	}))
	defer slow.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	music := t.TempDir()
	media := &engine.Media{List: true, Tracks: []engine.Track{{Tags: engine.Tags{Title: "Slow"}, URL: slow.URL + "/slow.m4a"}}}
	events := eng.Download(ctx, engine.Batch{Media: media, Picks: []int{0}, Choice: engine.Choice{Audio: engine.M4A}, Dir: filepath.Join(music, "A playlist")})
	for ev := range events {
		if ev.Stage == engine.Downloading {
			break
		}
	}
	// What is not finished is on the same disk as the music, but out of sight.
	there, _ := os.ReadDir(music)
	if len(there) != 1 || !strings.HasPrefix(there[0].Name(), ".apolo-song-") {
		t.Errorf("in the folder is %v", there)
	}
	cancel()
	done := time.After(10 * time.Second)
	for {
		select {
		case _, open := <-events:
			if !open {
				if left, _ := os.ReadDir(music); len(left) > 0 {
					t.Errorf("left behind: %v", left)
				}
				return
			}
		case <-done:
			t.Fatal("the download kept running after it was canceled")
		}
	}
}

func TestLookupErrors(t *testing.T) {
	site := serve(t)
	for link, want := range map[string]engine.Reason{
		site + "/files/missing.m4a": engine.Gone,
		"http://127.0.0.1:1/song":   engine.Offline,
	} {
		_, err := eng.Probe(t.Context(), link, false)
		var p *engine.Problem
		if !errors.As(err, &p) || p.Reason != want {
			t.Errorf("%s: got %+v, want reason %d", link, err, want)
		}
	}
}

// firefox makes a home without a Firefox in it. The result puts one there that
// has the login of the test site, and returns the file with it.
func firefox(t *testing.T) (install func() string) {
	t.Helper()
	config := t.TempDir()
	profile := filepath.Join(config, "mozilla", "firefox", "abcd.default")
	if runtime.GOOS == "windows" {
		profile = filepath.Join(config, "Mozilla", "Firefox", "Profiles", "abcd.default")
	}
	t.Setenv("HOME", config)
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("APPDATA", config)
	return func() string {
		t.Helper()
		cookies, err := os.ReadFile(filepath.Join("testdata", "cookies.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(profile, 0o755); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(profile, "cookies.sqlite")
		if err := os.WriteFile(file, cookies, 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
}

// TestLogin opens a page that only a signed-in person can see, with a login
// that was saved by Firefox.
func TestLogin(t *testing.T) {
	install := firefox(t)
	link := serve(t) + "/members"
	refused := func(eng *engine.Engine, want engine.Reason) {
		t.Helper()
		var p *engine.Problem
		if _, err := eng.Probe(t.Context(), link, false); !errors.As(err, &p) || p.Reason != want {
			t.Errorf("expected reason %d, got %v", want, err)
		}
	}
	refused(eng, engine.Private)
	if platform.Firefox() {
		t.Error("there is no Firefox yet")
	}
	refused(eng.With("firefox", engine.Site(link)), engine.NoLogin)

	install()
	if !platform.Firefox() {
		t.Error("Firefox was not found")
	}
	refused(eng, engine.Private)                                // nobody allowed Apolo to use it
	refused(eng.With("firefox", "example.com"), engine.Private) // or only somewhere else
	allowed := eng.With("firefox", engine.Site(link))
	media, err := allowed.Probe(t.Context(), link, false)
	if err != nil {
		t.Fatal(err)
	}
	files, failed, _ := collect(t, allowed.Download(t.Context(), engine.Batch{
		Media: media, Picks: []int{0}, Choice: engine.Choice{Audio: engine.MP3}, Dir: t.TempDir(),
	}))
	if len(files) != 1 {
		t.Errorf("not downloaded: %+v", failed)
	}
}
