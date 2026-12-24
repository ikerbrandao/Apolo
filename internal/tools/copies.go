package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Every version of a program has a folder of its own, so an update never touches
// files that are in use. Those of yt-dlp are in "yt-dlp" and have the name of the
// version. The others are next to it, such as "ffmpeg-2026-12-24" with the day
// they were installed. Up to version 1.5 of Apolo they were just "ffmpeg" and
// "deno", which comes before all others and counts as the oldest.

// copies returns the folders of a program, the newest one last.
func (b Box) copies(tool string) []string {
	parent := b.Dir
	if tool == "yt-dlp" {
		parent = filepath.Join(b.Dir, tool)
	}
	entries, _ := os.ReadDir(parent)
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		if tool == "yt-dlp" || name == tool || strings.HasPrefix(name, tool+"-") {
			out = append(out, filepath.Join(parent, name))
		}
	}
	slices.Sort(out) // versions of yt-dlp are dates too
	return out
}

// newest returns the latest folder in which find comes up with something, and
// what that is. Nobody removes the folder until this program ends.
func (b Box) newest(tool string, find func(dir string) string) string {
	for _, dir := range slices.Backward(b.copies(tool)) {
		if find(dir) == "" {
			continue
		}
		hold(dir)
		// Another Apolo may have been quicker.
		if found := find(dir); found != "" {
			return found
		}
	}
	return ""
}

func program(name string) func(dir string) string {
	return func(dir string) string {
		if path := filepath.Join(dir, exe(name)); isFile(path) {
			return path
		}
		return ""
	}
}

// dated is where a copy that is installed today goes.
func (b Box) dated(tool, version string) string {
	name := tool + "-" + time.Now().UTC().Format(time.DateOnly)
	if version != "" {
		name += "-" + version
	}
	return filepath.Join(b.Dir, name)
}

// lasting is how long a copy of ffmpeg or Deno is good for. Both open files from
// any site, so mistakes in them that others have found should not stay here.
const lasting = 30 * 24 * time.Hour

// old tells whether our own copy of a program needs to be replaced. The ones
// that came with the system are taken care of by the system.
func (b Box) old(tool string) bool {
	copies := b.copies(tool)
	if len(copies) == 0 {
		return false
	}
	dir := copies[len(copies)-1]
	if day, ok := strings.CutPrefix(filepath.Base(dir), tool+"-"); ok && len(day) >= len(time.DateOnly) {
		if since, err := time.Parse(time.DateOnly, day[:len(time.DateOnly)]); err == nil {
			return time.Since(since) > lasting
		}
	}
	st, err := os.Stat(filepath.Join(dir, exe(tool)))
	return err == nil && time.Since(st.ModTime()) > lasting
}

// starts returns a test for a copy that is about to replace one that works.
func (b Box) starts(tool string, args ...string) func(dir string) error {
	if len(b.copies(tool)) == 0 {
		return nil
	}
	return func(dir string) error {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := exec.CommandContext(ctx, filepath.Join(dir, exe(tool)), args...).Run(); err != nil {
			return fmt.Errorf("the new %s does not start: %w", tool, err)
		}
		return nil
	}
}

const lockName = ".lock"

// held are the lock files of the folders in use. They stay open for as long as
// this program runs.
var held = struct {
	sync.Mutex
	files map[string]*os.File
}{files: map[string]*os.File{}}

// hold tells other Apolos that a folder is in use. It is no reason to give up
// when that does not work, such as on a disk that cannot be written to.
func hold(dir string) {
	held.Lock()
	defer held.Unlock()
	if held.files[dir] != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, lockName), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return
	}
	if err := share(f); err != nil {
		f.Close()
		return
	}
	held.files[dir] = f
}

// discard removes a folder, unless an Apolo is using it: then it has to stay in
// one piece.
func discard(dir string) {
	free, ok := alone(dir)
	if !ok {
		return
	}
	old := filepath.Join(filepath.Dir(dir), ".old-"+filepath.Base(dir))
	err := os.Rename(dir, old)
	free()
	if err == nil {
		_ = os.RemoveAll(old)
	}
}
