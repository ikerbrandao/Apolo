// Package history remembers which songs were downloaded, so that a playlist can
// be brought up to date without getting everything again. The list stays on the
// computer.
package history

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

// History is a list of songs and the files they became. A nil one is empty and
// remembers nothing.
type History struct {
	path  string
	files map[string][]string // names of files by the names of their song
}

// entry is one line of the list.
type entry struct {
	Song []string `json:"song"` // everything that identifies it
	File string   `json:"file"` // without the folder, which may be moved
}

// Load reads the list. Lines that make no sense are skipped.
func Load(path string) *History {
	h := &History{path: path, files: map[string][]string{}}
	data, _ := os.ReadFile(path)
	for line := range bytes.Lines(data) {
		var e entry
		if json.Unmarshal(line, &e) == nil {
			h.learn(e)
		}
	}
	return h
}

func (h *History) learn(e entry) {
	for _, id := range e.Song {
		if !slices.Contains(h.files[id], e.File) {
			h.files[id] = append(h.files[id], e.File)
		}
	}
}

// Add remembers the file of a song.
func (h *History) Add(song []string, file string) error {
	if h == nil || len(song) == 0 || file == "" {
		return nil
	}
	e := entry{song, filepath.Base(file)}
	if known := h.Files(song); slices.Contains(known, e.File) {
		return nil
	}
	h.learn(e)
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o755); err != nil {
		return err
	}
	// One write for each line, so that two Apolos do not mix theirs.
	f, err := os.OpenFile(h.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Files returns the names of all files a song became.
func (h *History) Files(song []string) []string {
	if h == nil {
		return nil
	}
	var out []string
	for _, id := range song {
		for _, f := range h.files[id] {
			if !slices.Contains(out, f) {
				out = append(out, f)
			}
		}
	}
	return out
}
