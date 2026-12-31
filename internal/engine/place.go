package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	workPrefix = ".david-song-"
	oldPrefix  = ".apolo-song-" // from before version 1.7
)

// workplace makes a hidden folder for unfinished files. It is on the same disk
// as the folder the songs go to, so that putting one in its place is a matter of
// renaming it: that works at once or not at all, and a disk that is full, slow
// or unplugged never leaves half a song there.
func workplace(dir string) (string, error) {
	for {
		st, err := os.Stat(dir)
		if err == nil && !st.IsDir() {
			return "", fmt.Errorf("%s is not a folder", dir)
		}
		up := filepath.Dir(dir)
		if err == nil || up == dir {
			break
		}
		dir = up
	}
	work, err := os.MkdirTemp(dir, workPrefix)
	if err == nil {
		hide(work)
	}
	return work, err
}

// place moves a finished file into the folder of the batch, which is made now:
// a download that saves nothing leaves nothing behind. Another file with the
// same name stays, unless it is the old one of this very song.
func (b Batch) place(i int, from, old string, t Tags) (string, error) {
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return "", err
	}
	name, ext := filepath.Join(b.Dir, b.name(i, t)), filepath.Ext(from)
	for n := 1; ; n++ {
		to := name + ext
		if n > 1 {
			to = fmt.Sprintf("%s (%d)%s", name, n, ext)
		}
		// An empty file keeps the name from being taken in the meantime.
		f, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		switch {
		case err == nil:
			f.Close()
			if err := os.Rename(from, to); err != nil {
				_ = os.Remove(to)
				return "", err
			}
			return to, nil
		case !errors.Is(err, fs.ErrExist):
			return "", err
		case old != "" && same(to, filepath.Join(b.Dir, old)):
			return to, os.Rename(from, to)
		}
	}
}

// same tells whether two paths lead to one file. Some systems do not care about
// capitals or about how an accent is written.
func same(a, b string) bool {
	x, err := os.Lstat(a)
	if err != nil {
		return false
	}
	y, err := os.Lstat(b)
	return err == nil && os.SameFile(x, y)
}

// name is what the file of a track is called, without the extension. Tracks of
// a playlist are numbered so that they sort in the right order.
func (b Batch) name(i int, t Tags) string {
	if t.Title == "" {
		t = b.Media.Tracks[i].Tags
	}
	if !b.Media.List {
		return t.File()
	}
	return b.number(i) + t.File()
}

func (b Batch) number(i int) string {
	if n, ok := b.Numbers[i]; ok {
		return n
	}
	return b.Media.Number(i)
}

// Sweep removes unfinished files left behind by a crash or a power cut. They are
// in the folders for songs and videos, right above them or in the folder of a
// playlist.
func Sweep(libraries ...string) {
	sweep(os.TempDir(), loginPrefix, "apolo-login-", "apolo-song-") // from before version 1.7
	for _, dir := range libraries {
		sweep(filepath.Dir(dir), workPrefix, oldPrefix)
		for _, sub := range sweep(dir, workPrefix, oldPrefix) {
			sweep(sub, workPrefix, oldPrefix)
		}
	}
}

// sweep looks into one folder, and returns the others that are in it.
func sweep(dir string, prefixes ...string) (others []string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		switch {
		case !e.IsDir():
		case !slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(e.Name(), p) }):
			others = append(others, path)
		default:
			// Another David may still be busy with the recent ones.
			if st, err := e.Info(); err == nil && time.Since(st.ModTime()) > 24*time.Hour {
				_ = os.RemoveAll(path)
			}
		}
	}
	return others
}
