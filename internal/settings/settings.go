// Package settings remembers what the user chose last time.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Settings are the choices that carry over to the next song.
type Settings struct {
	Video    bool      `json:"video"`
	Audio    string    `json:"audio"`
	Height   int       `json:"height"`
	Lyrics   bool      `json:"lyrics"`
	Dir      string    `json:"folder"`
	VideoDir string    `json:"video_folder"`
	Browser  string    `json:"login_from,omitempty"`  // whose login may be used
	Logins   []string  `json:"login_sites,omitempty"` // the sites that may see it
	Language string    `json:"language,omitempty"`    // the one of the system if empty
	Checked  time.Time `json:"tools_checked"`         // last look for a new yt-dlp
	Update   Update    `json:"update,omitzero"`

	path string
}

// Update is what is known about new versions of Apolo.
type Update struct {
	Checked time.Time `json:"checked,omitzero"`
	Found   string    `json:"found,omitempty"`
	Later   time.Time `json:"later,omitzero"`    // when "not now" is over
	PutOff  string    `json:"put_off,omitempty"` // the version it was said to
}

// Load reads the settings file. Without a usable one it returns the defaults,
// which include a folder for songs and one for videos.
func Load(file, songs, videos string) *Settings {
	s := &Settings{}
	if data, err := os.ReadFile(file); err == nil {
		if json.Unmarshal(data, s) != nil {
			*s = Settings{}
		}
	}
	s.path = file
	if s.Browser != "" && s.Logins == nil {
		// Up to version 1.5 there was one yes for all sites. This is the one
		// people said it for.
		s.Logins = []string{"youtube.com"}
	}
	if up := &s.Update; !up.Later.IsZero() && up.PutOff == "" {
		// Up to version 1.6 "not now" was good for all versions. It was said to
		// the one that had been found.
		up.PutOff = up.Found
	}
	switch s.Audio {
	case "mp3", "m4a", "opus", "flac":
	default:
		s.Audio = "mp3"
	}
	if !filepath.IsAbs(s.Dir) {
		s.Dir = songs
	}
	if !filepath.IsAbs(s.VideoDir) {
		s.VideoDir = videos
	}
	return s
}

// Homeless tells whether there is no place for songs or videos.
func (s *Settings) Homeless() bool { return !filepath.IsAbs(s.Dir) || !filepath.IsAbs(s.VideoDir) }

// Save writes the settings file.
func (s *Settings) Save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
