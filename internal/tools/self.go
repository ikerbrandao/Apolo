package tools

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Release is a published version of David itself.
type Release struct {
	Version string
	notes   string
	files   archive
	locked  bool // GitHub lets nobody change the files, not even us
}

var reRelease = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

// Newer tells whether a is a later release than b. Builds that did not come
// from a release never have a newer version.
func Newer(a, b string) bool {
	x, y := reRelease.FindStringSubmatch(a), reRelease.FindStringSubmatch(b)
	if x == nil || y == nil {
		return false
	}
	for i := 1; i < len(x); i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return false
}

// Why David cannot replace itself with a release.
var (
	ErrNoFiles = errors.New("the release has no program for this computer yet")
	ErrOpen    = errors.New("the files of the release can still be changed")
	ErrFixed   = errors.New("the program file cannot be replaced by this user")
)

// Latest looks for a release that is newer than the running version. It
// returns nil when there is none that this copy of David could install.
func Latest(ctx context.Context, running string) (*Release, error) {
	r, err := Newest(ctx)
	if err != nil || !Newer(r.Version, running) || r.Installable() != nil {
		return nil, err
	}
	return r, nil
}

// Newest returns the latest release, even if it is the one that is running.
func Newest(ctx context.Context) (*Release, error) {
	url := os.Getenv("DAVID_RELEASE") // used by the tests
	if url == "" {
		url = "https://api.github.com/repos/ikerbrandao/David/releases/latest"
	}
	res, err := get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var found struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		Locked bool   `json:"immutable"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&found); err != nil {
		return nil, err
	}
	r := &Release{Version: found.Tag, notes: found.Body, locked: found.Locked}
	ending := ".tar.gz"
	if runtime.GOOS == "windows" {
		ending = ".zip"
	}
	for _, a := range found.Assets {
		switch a.Name {
		case command + "-" + runtime.GOOS + "-" + runtime.GOARCH + ending:
			r.files.url = a.URL
		case "checksums.txt":
			r.files.sums = a.URL
		}
	}
	return r, nil
}

// Installable tells what keeps David from replacing itself with the release.
func (r *Release) Installable() error {
	switch {
	case r.files.url == "" || r.files.sums == "":
		return ErrNoFiles // they arrive a few minutes after the release does
	case !r.locked:
		// The checksums come from the same place as the files, so whoever could
		// replace one could replace the other.
		return ErrOpen
	case !replaceable():
		return ErrFixed
	}
	return nil
}

// self is the program file that is running. It is looked up only once, because
// the answer changes when the file is renamed.
var self = sync.OnceValues(func() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
})

// replaceable tells whether this user may change the program file.
func replaceable() bool {
	exe, err := self()
	if err != nil {
		return false
	}
	f, err := os.CreateTemp(filepath.Dir(exe), ".new-")
	if err != nil {
		return false
	}
	f.Close()
	return os.Remove(f.Name()) == nil
}

var (
	reBullet = regexp.MustCompile(`^\s*[-*]\s+(.+)$`)
	reLink   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	reStrong = regexp.MustCompile("\\*\\*|__|`")
)

// News returns the bullets under the first heading that contains title, or all
// of them when no heading does.
func (r *Release) News(title string) []string {
	var all, under []string
	inside := false
	for line := range strings.Lines(r.notes) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "#") {
			inside = under == nil && strings.Contains(strings.ToLower(line), strings.ToLower(title))
			continue
		}
		if b := reBullet.FindStringSubmatch(line); b != nil {
			s := reStrong.ReplaceAllString(reLink.ReplaceAllString(b[1], "$1"), "")
			s = strings.Map(func(r rune) rune {
				if r < ' ' || r >= 0x7f && r < 0xa0 {
					return -1
				}
				return r
			}, s)
			all = append(all, s)
			if inside {
				under = append(under, s)
			}
		}
	}
	if under != nil {
		return under
	}
	return all
}

// Install puts the release in the place of the program that is running. It
// takes effect the next time David starts.
func (r *Release) Install(ctx context.Context, report Progress) error {
	me, err := self()
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(me), ".new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	file := filepath.Join(work, "download")
	if err := download(ctx, &meter{report: report}, r.files, file); err != nil {
		return err
	}
	fresh := filepath.Join(work, exe(command))
	if err := unpackProgram(file, fresh); err != nil {
		return err
	}
	// Better find out now than after the old program is gone.
	out, err := exec.CommandContext(ctx, fresh, "--version").Output()
	if err != nil {
		return fmt.Errorf("the new version does not start: %w", err)
	}
	if got := strings.TrimSpace(string(out)); got != "David "+r.Version {
		return fmt.Errorf("expected %s, the download holds %q", r.Version, got)
	}
	others := twins(me)
	if err := swap(me, fresh); err != nil {
		return err
	}
	for _, other := range others {
		link := filepath.Join(work, "link")
		if os.Link(me, link) == nil {
			_ = swap(other, link)
		}
	}
	return nil
}

// swap replaces a program file. Windows does not let go of one that is running,
// but it can be renamed.
func swap(exe, fresh string) error {
	old := exe + ".old"
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	if err := os.Rename(fresh, exe); err != nil {
		return errors.Join(err, os.Rename(old, exe))
	}
	_ = os.Remove(old) // works right away on other systems
	return nil
}

// CleanSelf removes what an earlier update left next to the program.
func CleanSelf() {
	me, err := self()
	if err != nil {
		return
	}
	dir := filepath.Dir(me)
	for _, name := range []string{filepath.Base(me), exe(command), exe(oldCommand)} {
		_ = os.Remove(filepath.Join(dir, name+".old"))
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".new-*"))
	for _, dir := range left {
		if st, err := os.Stat(dir); err == nil && time.Since(st.ModTime()) > time.Hour {
			_ = os.RemoveAll(dir)
		}
	}
}

// unpackProgram takes the program out of a release archive.
func unpackProgram(file, to string) error {
	name := exe(command)
	if runtime.GOOS == "windows" {
		dir := to + ".out"
		if err := unzip(file, dir, func(n string) string {
			if n != name {
				return ""
			}
			return name
		}); err != nil {
			return err
		}
		return os.Rename(filepath.Join(dir, name), to)
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	for t := tar.NewReader(z); ; {
		h, err := t.Next()
		if err != nil {
			return fmt.Errorf("no program in the download: %w", err)
		}
		if h.Name != name || h.Typeflag != tar.TypeReg {
			continue
		}
		out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, t); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	}
}

// Relaunch runs the program file again in the same terminal, after an update,
// and returns the code it ended with.
func Relaunch() (int, error) {
	exe, err := self()
	if err != nil {
		return 1, err
	}
	return relaunch(exe, os.Environ())
}
