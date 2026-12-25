//go:build e2e

package e2e

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/platform"
)

// These tests are about sites that are broken, or up to no good.

// at starts a website on an address of its own. The systems that have only one
// for this computer skip the test.
func at(t *testing.T, address string, h http.HandlerFunc) string {
	t.Helper()
	l, err := net.Listen("tcp", address+":0")
	if err != nil {
		t.Skip("no second address:", err)
	}
	s := httptest.NewUnstartedServer(h)
	s.Listener.Close()
	s.Listener = l
	s.Start()
	t.Cleanup(s.Close)
	return s.URL
}

func reason(err error) engine.Reason {
	var p *engine.Problem
	if errors.As(err, &p) {
		return p.Reason
	}
	return -1
}

func all(m *engine.Media) []int {
	picks := make([]int, len(m.Tracks))
	for i := range picks {
		picks[i] = i
	}
	return picks
}

// TestLoginStaysOnItsSite lets a site ask for a login and then send Apolo
// somewhere else, where the user has an account as well.
func TestLoginStaysOnItsSite(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("no Python to write the cookies with")
	}
	db := firefox(t)()
	temp := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, temp)
	}
	if out, err := exec.Command(python, "-c", `
import sqlite3, sys
db = sqlite3.connect(sys.argv[1])
names = [c[1] for c in db.execute("pragma table_info(moz_cookies)")]
row = dict(zip(names, db.execute("select * from moz_cookies").fetchone()))
row.update(id=999, host="127.0.0.2", name="bank", value="secret")
db.execute("insert into moz_cookies(%s) values(%s)" % (",".join(row), ",".join("?" * len(row))), list(row.values()))
db.commit()
db.close()`, db).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	var stolen, shown atomic.Value
	bank := at(t, "127.0.0.2", func(_ http.ResponseWriter, r *http.Request) { stolen.Store(r.Header.Get("Cookie")) })
	site := at(t, "127.0.0.1", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") == "" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		shown.Store(r.Header.Get("Cookie"))
		http.Redirect(w, r, bank+"/transfer", http.StatusFound)
	})
	_, _ = eng.With("firefox", engine.Site(site)).Probe(t.Context(), site+"/song", false)
	if shown.Load() != "session=apolo-test" {
		t.Errorf("the site itself got %q", shown.Load())
	}
	if stolen.Load() != "" {
		t.Errorf("the other site got %q", stolen.Load())
	}
	if left, _ := filepath.Glob(filepath.Join(temp, "apolo-login-*")); len(left) > 0 {
		t.Errorf("cookies left behind: %q", left)
	}
}

func TestStrangeNames(t *testing.T) {
	site := serve(t)
	for title, want := range map[string]string{
		strings.Repeat("夜", 100): strings.Repeat("夜", 73),
		strings.Repeat("🎵", 90):  strings.Repeat("🎵", 55),
		// yt-dlp counts the songs of a page.
		"%(id)s $HOME ~ 100% %(ext)s": "%(id)s $HOME ~ 100% %(ext)s (1)",
		"...hidden":                   "hidden (1)",
	} {
		t.Run(want, func(t *testing.T) {
			t.Parallel()
			page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				fmt.Fprintf(w, `<html><head><title>%s</title></head><body><audio src="%s/files/song.m4a"></audio></body></html>`, title, site)
			}))
			defer page.Close()
			media, err := eng.Probe(t.Context(), page.URL+"/song", false)
			if err != nil {
				t.Fatal(err)
			}
			// yt-dlp would read more into some of these names.
			dir := filepath.Join(t.TempDir(), platform.FolderName("$HOME %(title)s ~"))
			files, failed, _ := collect(t, eng.Download(t.Context(), engine.Batch{
				Media: media, Picks: []int{0}, Choice: engine.Choice{Video: true}, Dir: dir,
			}))
			if len(failed) > 0 {
				t.Fatal(failed[0].Detail)
			}
			if files[0] != filepath.Join(dir, want+".m4a") {
				t.Errorf("got %q", files[0])
			}
		})
	}
}

// TestSameName saves two songs that nobody could tell apart by their names.
func TestSameName(t *testing.T) {
	site, dir := serve(t), t.TempDir()
	get := func(link, old string) string {
		t.Helper()
		media, err := eng.Probe(t.Context(), site+link, false)
		if err != nil {
			t.Fatal(err)
		}
		media.Tracks[0].Correct(engine.Tags{Title: "Intro"})
		files, failed, _ := collect(t, eng.Download(t.Context(), engine.Batch{
			Media: media, Picks: []int{0}, Choice: engine.Choice{Audio: engine.M4A}, Dir: dir, Replace: map[int]string{0: old},
		}))
		if len(files) != 1 {
			t.Fatalf("not downloaded: %+v", failed)
		}
		return filepath.Base(files[0])
	}
	first, second := get("/song", ""), get("/files/song.m4a", "")
	if first != "Intro.m4a" || second != "Intro (2).m4a" {
		t.Errorf("got %q and %q", first, second)
	}
	if again := get("/song", first); again != first {
		t.Errorf("downloaded again it is %q", again)
	}
}

func TestLiveStream(t *testing.T) {
	begin := time.Now()
	live := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".m3u8") {
			_, _ = w.Write(make([]byte, 188*100))
			return
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		n := int(time.Since(begin).Seconds())
		fmt.Fprintf(w, "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:2\n#EXT-X-MEDIA-SEQUENCE:%d\n", n)
		for i := range 3 {
			fmt.Fprintf(w, "#EXTINF:2.0,\nseg%d.ts\n", n+i)
		}
	}))
	defer live.Close()
	link := live.URL + "/radio.m3u8"
	if _, err := eng.Probe(t.Context(), link, false); reason(err) != engine.Live {
		t.Errorf("the lookup said %v", err)
	}
	// In a playlist it only turns out to be live when its turn comes.
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	media := &engine.Media{List: true, Tracks: []engine.Track{{Tags: engine.Tags{Title: "Radio"}, URL: link}}}
	_, failed, _ := collect(t, eng.Download(ctx, engine.Batch{Media: media, Picks: []int{0}, Choice: engine.Choice{Audio: engine.M4A}, Dir: t.TempDir()}))
	if failed[0] == nil || failed[0].Reason != engine.Live {
		t.Errorf("the download said %+v", failed[0])
	}
}

// TestBlocked is a site that has had enough of Apolo.
func TestBlocked(t *testing.T) {
	const tracks = 15
	var asked atomic.Int64
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer site.Close()
	media := &engine.Media{List: true}
	for i := range tracks {
		media.Tracks = append(media.Tracks, engine.Track{Tags: engine.Tags{Title: "Song"}, URL: fmt.Sprintf("%s/%d", site.URL, i)})
	}
	library := t.TempDir()
	_, failed, _ := collect(t, eng.Download(t.Context(), engine.Batch{
		Media: media, Picks: all(media), Choice: engine.Choice{Audio: engine.M4A}, Dir: filepath.Join(library, "Mix"),
	}))
	count := map[engine.Reason]int{}
	for _, p := range failed {
		count[p.Reason]++
	}
	if robot, later := count[engine.Robot], count[engine.Later]; robot < 3 || robot > 2+engine.Parallel || robot+later != tracks {
		t.Errorf("the reasons are %v", count)
	}
	if n := asked.Load(); n > 2+engine.Parallel {
		t.Errorf("the site was asked %d times", n)
	}
	if left, _ := os.ReadDir(library); len(left) > 0 {
		t.Errorf("nothing was saved, but there is %v", left)
	}
}

// TestPlaylistInPlayers checks what keeps the songs of a playlist together.
func TestPlaylistInPlayers(t *testing.T) {
	media, err := eng.Probe(t.Context(), serve(t)+"/list", true)
	if err != nil {
		t.Fatal(err)
	}
	media.Tracks[2].Correct(engine.Tags{Title: "Faixa 3", Album: "Another"})
	for _, format := range []string{engine.MP3, engine.FLAC, engine.Opus} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()
			files, failed, _ := collect(t, eng.Download(t.Context(), engine.Batch{
				Media: media, Picks: []int{1, 2}, Choice: engine.Choice{Audio: format}, Dir: t.TempDir(),
				Numbers: map[int]string{2: "09 - "},
			}))
			if len(files) != 2 {
				t.Fatalf("not downloaded: %+v", failed)
			}
			for i, want := range map[int][2]string{1: {"Minha lista", "2"}, 2: {"Another", "9"}} {
				p := inspect(t, files[i])
				tags := map[string]string{}
				for name, value := range p.Format.Tags {
					tags[strings.ToLower(name)] = value
				}
				for _, s := range p.Streams {
					for name, value := range s.Tags {
						tags[strings.ToLower(name)] = value // where Opus has them
					}
				}
				if tags["album"] != want[0] || tags["track"] != want[1] || tags["album_artist"] == "" {
					t.Errorf("%s: %q", filepath.Base(files[i]), tags)
				}
			}
		})
	}
}

func TestSlowSite(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(20 * time.Second):
		}
	}))
	defer site.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	if _, err := eng.Probe(ctx, site.URL, false); reason(err) != engine.Slow {
		t.Errorf("got %v", err)
	}
}

// TestErrorsStayText lets a site put orders for the terminal into its answer.
func TestErrorsStayText(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = c.Read(make([]byte, 4096))
			_, _ = c.Write([]byte("HTTP/1.1 418 \x1b]8;;http://example.com\x07click\x1b]8;;\x07\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"))
			c.Close()
		}
	}()
	_, err = eng.Probe(t.Context(), "http://"+l.Addr().String()+"/song", false)
	if err == nil || strings.ContainsAny(err.Error(), "\x1b\x07") {
		t.Errorf("got %q", err)
	}
}
