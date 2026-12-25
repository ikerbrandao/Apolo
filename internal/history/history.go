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
	"strings"
)

// History is a list of songs and the files they became, and of playlists and
// their folders. A nil one is empty and remembers nothing.
type History struct {
	path    string
	files   map[string][]file   // by the names of their song
	songs   map[string][]string // the other way around: names of songs by file
	folders map[string][]string // by the names of their playlist
	lists   map[string][]string // names of playlists by folder
}

type file struct {
	name   string
	height int
}

// entry is one line of the list, about a song or about a playlist.
type entry struct {
	Song   []string `json:"song,omitempty"`   // everything that identifies it
	File   string   `json:"file,omitempty"`   // without the folder, which may be moved
	Height int      `json:"height,omitempty"` // the limit a video was saved with, if any

	List   []string `json:"list,omitempty"`
	Folder string   `json:"folder,omitempty"`
}

// Load reads the list. Lines that make no sense are skipped.
func Load(path string) *History {
	h := &History{
		path: path, files: map[string][]file{}, songs: map[string][]string{},
		folders: map[string][]string{}, lists: map[string][]string{},
	}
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
	if strangers(h.songs[e.File], e.Song) {
		h.songs[e.File] = nil // the last one to be saved has the name now
	}
	for _, id := range e.Song {
		at := slices.IndexFunc(h.files[id], func(f file) bool { return f.name == e.File })
		if at < 0 {
			h.files[id] = append(h.files[id], file{e.File, e.Height})
		} else {
			h.files[id][at].height = e.Height // it was saved again
		}
		h.songs[e.File] = add(h.songs[e.File], id)
	}
	for _, id := range e.List {
		h.folders[id] = add(h.folders[id], e.Folder)
		h.lists[key(e.Folder)] = add(h.lists[key(e.Folder)], id)
	}
}

func add(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// key makes folders comparable: many systems do not care about capitals.
func key(folder string) string { return strings.ToLower(filepath.Clean(folder)) }

// Add remembers the file of a song. Videos have the largest height they were
// allowed to have, or 0 for no limit.
func (h *History) Add(song []string, path string, height int) error {
	if h == nil || len(song) == 0 || path == "" {
		return nil
	}
	name := filepath.Base(path)
	if slices.Contains(h.Files(song), name) && h.Height(song, name) == height {
		return nil
	}
	return h.write(entry{Song: song, File: name, Height: height})
}

// Keep remembers the folder of a playlist.
func (h *History) Keep(list []string, folder string) error {
	if h == nil || len(list) == 0 || slices.Contains(h.Folders(list), folder) {
		return nil
	}
	return h.write(entry{List: list, Folder: folder})
}

func (h *History) write(e entry) error {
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
			out = add(out, f.name)
		}
	}
	return out
}

// Height is the limit a video was saved with, or 0 if there was none or if
// nobody wrote it down.
func (h *History) Height(song []string, name string) int {
	if h == nil {
		return 0
	}
	for _, id := range song {
		for _, f := range h.files[id] {
			if f.name == name {
				return f.height
			}
		}
	}
	return 0
}

// Others tells whether a file is known to be another song. Different songs may
// well have the same name.
func (h *History) Others(song []string, name string) bool {
	return h != nil && strangers(h.songs[name], song)
}

// Folders returns where the songs of a playlist went.
func (h *History) Folders(list []string) []string {
	if h == nil {
		return nil
	}
	var out []string
	for _, id := range list {
		for _, f := range h.folders[id] {
			out = add(out, f)
		}
	}
	return out
}

// Taken tells whether a folder belongs to another playlist.
func (h *History) Taken(list []string, folder string) bool {
	return h != nil && len(list) > 0 && strangers(h.lists[key(folder)], list)
}

// strangers tells whether there are owners, and none of them is one of ids.
func strangers(owners, ids []string) bool {
	return len(owners) > 0 && !slices.ContainsFunc(owners, func(o string) bool { return slices.Contains(ids, o) })
}
