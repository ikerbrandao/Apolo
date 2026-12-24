package tools

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newBox is an empty one. The lock files in it stay open until a program ends,
// and Windows does not remove files that are open, so they are closed first.
func newBox(t *testing.T) Box {
	t.Helper()
	b := Box{Dir: t.TempDir()}
	t.Cleanup(func() {
		held.Lock()
		defer held.Unlock()
		for dir, f := range held.files {
			if strings.HasPrefix(dir, b.Dir) {
				f.Close()
				delete(held.files, dir)
			}
		}
	})
	return b
}

// put makes a program that does nothing.
func put(t *testing.T, path ...string) string {
	t.Helper()
	file := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return file
}

func names(t *testing.T, dir string) string {
	t.Helper()
	var out []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return strings.Join(out, " ")
}

func TestNewestCopy(t *testing.T) {
	b := newBox(t)
	t.Setenv("PATH", "")
	t.Setenv("APOLO_YTDLP", "")
	old := put(t, b.Dir, "deno", exe("deno"))
	if got := b.js(); got != "deno:"+old {
		t.Errorf("the one of version 1.5 is %q", got)
	}
	put(t, b.Dir, "deno-2026-01-02-v2.6.0", exe("deno"))
	fresh := put(t, b.Dir, "deno-2026-02-03-v2.7.1", exe("deno"))
	put(t, b.Dir, "deno-2026-03-04-v2.8.0", "damaged")
	put(t, b.Dir, ".new-1", exe("deno"))
	if got := b.js(); got != "deno:"+fresh {
		t.Errorf("got %q", got)
	}
	put(t, b.Dir, "ffmpeg", exe("ffmpeg"))
	if got := b.ffmpeg(); got != "" {
		t.Errorf("half of ffmpeg is %q", got)
	}
	put(t, b.Dir, "ffmpeg", exe("ffprobe"))
	if got := b.ffmpeg(); got != filepath.Join(b.Dir, "ffmpeg") {
		t.Errorf("got %q", got)
	}
}

func TestOldCopies(t *testing.T) {
	day := func(ago int) string { return time.Now().UTC().AddDate(0, 0, -ago).Format(time.DateOnly) }
	for name, want := range map[string]bool{
		"":                          false, // the one of the system is not ours
		"ffmpeg-" + day(3):          false,
		"ffmpeg-" + day(40):         true,
		"ffmpeg-" + day(40) + "-v1": true,
	} {
		b := newBox(t)
		if name != "" {
			put(t, b.Dir, name, exe("ffmpeg"))
		}
		if got := b.old("ffmpeg"); got != want {
			t.Errorf("%q: old is %v", name, got)
		}
	}
	// Version 1.5 did not write down when it was.
	b := newBox(t)
	file := put(t, b.Dir, "ffmpeg", exe("ffmpeg"))
	if b.old("ffmpeg") {
		t.Error("that one is new")
	}
	then := time.Now().Add(-lasting - time.Hour)
	if err := os.Chtimes(file, then, then); err != nil {
		t.Fatal(err)
	}
	hold(filepath.Dir(file)) // which changes the folder, but not the program
	if !b.old("ffmpeg") {
		t.Error("that one is old")
	}
}

// A copy that does not start is no replacement for one that does.
func TestDamagedReplacement(t *testing.T) {
	b := newBox(t)
	if b.starts("deno") != nil {
		t.Error("anything is better than nothing")
	}
	put(t, b.Dir, "deno", exe("deno"))
	if err := b.starts("deno")(t.TempDir()); err == nil {
		t.Error("there is no program")
	}
	a := archive{dest: filepath.Join(b.Dir, "deno-2026-01-01"), check: func(string) error { return errors.New("broken") }}
	data := pack(t, map[string]string{"deno": "x"})
	served := serve(t, data, sumOf(data))
	a.url, a.sums = served.url, served.sums
	if err := install(t.Context(), &meter{}, a); err == nil || exists(a.dest) {
		t.Errorf("it was installed anyway: %v", err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// TestSecondApolo cleans up while another process uses an old version.
func TestSecondApolo(t *testing.T) {
	if dir := os.Getenv("APOLO_TEST_HOLD"); dir != "" {
		hold(dir)
		put(t, dir, "ready")
		_, _ = os.Stdin.Read(make([]byte, 1)) // until the other one is done
		return
	}
	b := newBox(t)
	used, free := filepath.Join(b.Dir, "yt-dlp", "2026.01.01"), filepath.Join(b.Dir, "yt-dlp", "2026.02.02")
	put(t, used, exe("yt-dlp"))
	put(t, free, exe("yt-dlp"))
	put(t, b.Dir, "yt-dlp", "2026.03.03", exe("yt-dlp"))
	put(t, b.Dir, "deno", exe("deno"))
	put(t, b.Dir, "deno-2026-01-01-v2.6.0", exe("deno"))

	other := exec.Command(os.Args[0], "-test.run", "^TestSecondApolo$")
	other.Env = append(os.Environ(), "APOLO_TEST_HOLD="+used)
	in, err := other.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	for begin := time.Now(); !exists(filepath.Join(used, "ready")); time.Sleep(20 * time.Millisecond) {
		if time.Since(begin) > 20*time.Second {
			t.Fatal("the other one does not start")
		}
	}
	b.Clean()
	if got := names(t, filepath.Join(b.Dir, "yt-dlp")); got != "2026.01.01 2026.03.03" {
		t.Errorf("while it is in use there is %q", got)
	}
	if got := names(t, used); got != ".lock ready "+exe("yt-dlp") {
		t.Errorf("the one in use holds %q", got)
	}
	if got := names(t, b.Dir); got != "deno-2026-01-01-v2.6.0 yt-dlp" {
		t.Errorf("of the others there is %q", got)
	}
	in.Close()
	_ = other.Wait()
	b.Clean()
	if got := names(t, filepath.Join(b.Dir, "yt-dlp")); got != "2026.03.03" {
		t.Errorf("afterwards there is %q", got)
	}
}
