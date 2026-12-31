package engine

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, file, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestWorkplace(t *testing.T) {
	music := t.TempDir()
	for dir, want := range map[string]string{
		music:                       music,
		filepath.Join(music, "Mix"): music,
		filepath.Join(music, "David", "a", "Mix"): music,
	} {
		work, err := workplace(dir)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(work) != want || !strings.HasPrefix(filepath.Base(work), ".") {
			t.Errorf("for %s it is %s", dir, work)
		}
		if err := os.Remove(work); err != nil {
			t.Error(err)
		}
	}
	if left, _ := os.ReadDir(music); len(left) > 0 {
		t.Errorf("folders were made before there was a song: %v", left)
	}
	if work, err := workplace(filepath.Join(write(t, filepath.Join(music, "file"), ""), "Mix")); err == nil {
		t.Errorf("there is a file in the way, but it is %s", work)
	}
}

func TestPlace(t *testing.T) {
	work, dir := t.TempDir(), filepath.Join(t.TempDir(), "Songs")
	b := Batch{Media: &Media{Tracks: make([]Track, 1)}, Dir: dir}
	put := func(text, old string) string {
		t.Helper()
		to, err := b.place(0, write(t, filepath.Join(work, "00001.mp3"), text), old, Tags{Title: "Intro", Artist: "Banda"})
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(to); string(got) != text {
			t.Errorf("%s holds %q, not %q", to, got, text)
		}
		return filepath.Base(to)
	}
	const first, second, third = "Banda - Intro.mp3", "Banda - Intro (2).mp3", "Banda - Intro (3).mp3"
	if got := put("one", ""); got != first {
		t.Errorf("got %q", got)
	}
	if got := put("two", ""); got != second {
		t.Errorf("another song with this name is %q", got)
	}
	if got := put("two again", second); got != second {
		t.Errorf("downloaded again it is %q", got)
	}
	if got := put("three", "Something else.mp3"); got != third {
		t.Errorf("the old file has another name, but this one is %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, first)); string(got) != "one" {
		t.Errorf("the first song was replaced by %q", got)
	}
}

func TestLongNames(t *testing.T) {
	for title, want := range map[string]string{
		strings.Repeat("a", 500):    strings.Repeat("a", 160),
		strings.Repeat("夜", 100):    strings.Repeat("夜", 73),
		strings.Repeat("🎵", 90):     strings.Repeat("🎵", 55),
		"...Baby One More Time":     "Baby One More Time",
		"-rf ~":                     "rf ~",
		"...":                       "_",
		"NUL":                       "_NUL",
		"com1.remix":                "_com1.remix",
		"Constellation":             "Constellation",
		"a\nb\x1b[31m":              "a b [31m",
		"$HOME 100% %(ext)s":        "$HOME 100% %(ext)s",
		"AC/DC: \"Who?\" <a|b> *\\": "AC⧸DC： ＂Who？＂ ＜a｜b＞ ＊⧹",
	} {
		got := Tags{Title: title}.File()
		if got != want {
			t.Errorf("%q: got %q", title, got)
		}
		// The limit of nearly every system, with a number and an extension.
		file := filepath.Join(t.TempDir(), "0001 - "+got+" (12).opus")
		if err := os.WriteFile(file, nil, 0o644); err != nil {
			t.Error(err)
		}
	}
}

func TestSweep(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	music := filepath.Join(t.TempDir(), "Music", "David")
	old, recent := time.Now().Add(-25*time.Hour), time.Now().Add(-time.Hour)
	stays := map[string]bool{}
	folder := func(path string, at time.Time, stay bool) {
		t.Helper()
		write(t, filepath.Join(path, "00001.part"), "")
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
		stays[path] = stay
	}
	folder(filepath.Join(music, "Mix", workPrefix+"1"), old, false)
	folder(filepath.Join(music, "Mix", workPrefix+"2"), recent, true)
	folder(filepath.Join(music, "Mix", "david-song-of the user"), old, true)
	folder(filepath.Join(music, workPrefix+"3"), old, false)
	folder(filepath.Join(filepath.Dir(music), workPrefix+"4"), old, false)
	folder(filepath.Join(music, "Mix", ".apolo-song-7"), old, false)
	if runtime.GOOS != "windows" {
		folder(filepath.Join(os.TempDir(), loginPrefix+"5"), old, false)
		folder(filepath.Join(os.TempDir(), "apolo-login-8"), old, false)
		folder(filepath.Join(os.TempDir(), "apolo-song-6"), old, false)
	}
	Sweep(music, filepath.Join(music, "missing"))
	for path, stay := range stays {
		if exists(path) != stay {
			t.Errorf("%s: it is there: %v", path, !stay)
		}
	}
}

func TestLyricsOfTheUser(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DAVID_LYRICS", "http://127.0.0.1:1")
	mine := write(t, filepath.Join(dir, "Song.lrc"), "written by hand")
	if !(&Engine{}).sing(t.Context(), filepath.Join(dir, "Song.mp3"), Tags{Title: "Song", Artist: "Someone"}) {
		t.Error("there are lyrics")
	}
	if got, _ := os.ReadFile(mine); string(got) != "written by hand" {
		t.Errorf("now they are %q", got)
	}
}
