package lyrics

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFind(t *testing.T) {
	var asked []string
	all := []record{
		{"Yellow", "Coldplay", "Live 2003", 267, "[00:01.00] another recording"},
		{"Yellow (Live)", "Coldplay", "", 266, "[00:01.00] live"},
		{"Yellow", "Someone else", "", 266, "[00:01.00] a cover"},
		{"Yellow", "Coldplay", "Parachutes", 268, "[00:32.10] Look at the stars\r\n[00:35.00]\nnonsense\n[00:36.20] Look how they shine\x00 for you\n"},
		{"Yellow", "Coldplay", "Parachutes", 290, "[00:50.00] too long"},
		{"Clocks", "Coldplay", "", 307, ""},
		{"Get Lucky", "Daft Punk feat. Pharrell Williams", "", 369.6, "[01:02.03] Like the legend"},
		{"Jeito Carinhoso - Ao Vivo", "Jads & Jadson", "", 185, "[00:10.00] ao vivo"},
		{"Jeito Carinhoso", "Jads & Jadson", "", 186.4, "[00:12.00] sem dizer"},
		{"Ai Se Eu Te Pego (Remix)", "Michel Telo", "", 170, "[00:01.00] remix"},
		{"Ai Se Eu Te Pego", "Michel Telo", "", 171, "[00:02.00] nossa"},
		{"Sem hora", "Alguém", "", 100, "[00:01.00]\n[00:02.00]\n"},
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		title, artist := r.URL.Query().Get("track_name"), r.URL.Query().Get("artist_name")
		asked = append(asked, artist+" - "+title)
		var found []record
		for _, r := range all {
			// This is about how the real one searches.
			if strings.Contains(plain(r.Title), plain(title)) && (strings.Contains(plain(r.Artist), plain(artist)) || r.Artist == "Someone else") {
				found = append(found, r)
			}
		}
		_ = json.NewEncoder(w).Encode(found)
	}))
	defer s.Close()
	t.Setenv("APOLO_LYRICS", s.URL)

	for _, c := range []struct {
		song Song
		want string
	}{
		{Song{"Yellow", "Coldplay", "Parachutes", 267 * time.Second}, "[00:32.10] Look at the stars\n[00:35.00]\n[00:36.20] Look how they shine for you\n"},
		{Song{"Yellow", "Coldplay", "", 267 * time.Second}, "[00:01.00] another recording\n"},
		{Song{"Yellow (Live)", "Coldplay", "", 267 * time.Second}, "[00:01.00] live\n"},
		{Song{"Yellow", "Coldplay", "", 275 * time.Second}, ""},
		{Song{"Clocks", "Coldplay", "", 307 * time.Second}, ""},
		{Song{"Get Lucky (feat. Pharrell Williams)", "Daft Punk, Pharrell Williams & Nile Rodgers", "", 369 * time.Second}, "[01:02.03] Like the legend\n"},
		{Song{"Jeito Carinhoso (Ao Vivo)", "Jads & Jadson", "", 186 * time.Second}, "[00:10.00] ao vivo\n"},
		{Song{"Jeito Carinhoso", "Jads & Jadson", "", 186 * time.Second}, "[00:12.00] sem dizer\n"},
		{Song{"Jeito Carinhoso", "Jads & Jadson", "", 184 * time.Second}, "[00:10.00] ao vivo\n"},
		{Song{"Ai se eu te pego", "Michel Teló", "", 170 * time.Second}, "[00:02.00] nossa\n"},
		{Song{"Sem hora", "Alguém", "", 100 * time.Second}, ""},
	} {
		if got, err := Find(t.Context(), c.song); err != nil || got != c.want {
			t.Errorf("%+v: got %q, %v", c.song, got, err)
		}
	}

	asked = nil
	if _, err := Find(t.Context(), Song{Title: "Yellow", Length: time.Minute}); err != nil || asked != nil {
		t.Errorf("without an artist there is nothing to ask for, but it asked %q", asked)
	}
	s.Close()
	if _, err := Find(t.Context(), Song{"Yellow", "Coldplay", "", 267 * time.Second}); err == nil {
		t.Error("the site is gone and nobody noticed")
	}
}

func TestNames(t *testing.T) {
	for in, want := range map[string]string{
		"Anitta & Ludmilla": "Anitta", "Jorge e Mateus": "Jorge", "Earth, Wind & Fire": "Earth", "AC/DC": "AC/DC",
		"Eminem ft. Dido": "Eminem", "Beyoncé": "Beyoncé", "Foxes": "Foxes",
	} {
		if got := first(in); got != want {
			t.Errorf("first(%q) = %q", in, got)
		}
	}
	for in, want := range map[string]string{
		"Stan (feat. Dido)": "Stan", "Stan ft. Dido": "Stan", "Stan - Remastered 2011": "Stan", "Stan - Live at the BBC": "Stan", "Infiel - Ao Vivo": "Infiel", "99 - Problems": "99 - Problems", "(Audio)": "(Audio)", "Without Me": "Without Me", "Sonhar com Você": "Sonhar com Você",
	} {
		if got := bare(in); got != want {
			t.Errorf("bare(%q) = %q", in, got)
		}
	}
}
