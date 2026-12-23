package ui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/platform"
	"github.com/ikerbrandao/Apolo/internal/settings"
	"github.com/ikerbrandao/Apolo/internal/tools"
)

func newModel(t *testing.T, lang string, w, h int) *Model {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	m := New(Options{
		Version:  "v1.2.3",
		Text:     i18n.For(lang),
		Settings: settings.Load(filepath.Join(dir, "config.json"), filepath.Join(dir, "Music", "Apolo"), filepath.Join(dir, "Videos", "Apolo")),
		Box:      tools.Box{Dir: dir},
	})
	m.eng = &engine.Engine{}
	m.open = func(string, string) error { return nil }
	m.now = m.born.Add(10 * time.Second)
	m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

func playlist(n int) *engine.Media {
	m := &engine.Media{Title: "Uma playlist com um título bem comprido que não cabe em uma linha só de jeito nenhum", Artist: "Várias pessoas", List: true, Hidden: 3}
	for i := range n {
		m.Tracks = append(m.Tracks, engine.Track{
			Tags: engine.Tags{Title: fmt.Sprintf("Música número %d 音楽 com nome comprido o bastante para passar da largura da janela", i+1), Artist: "Alguém"}, Duration: 200 * time.Second,
		})
	}
	return m
}

// scenes puts the model into every state a user can see.
func scenes(m *Model) map[string]func() {
	song := &engine.Media{Title: "Song", Artist: "Artist", Tracks: []engine.Track{{Tags: engine.Tags{Title: "Song", Artist: "Artist"}, Site: strings.Repeat("Artist - Song ", 5), Duration: 90 * time.Second}}, Heights: []int{2160, 1080, 720}}
	open := func(media *engine.Media) {
		m.goHome()
		m.media = media
		m.openOptions()
	}
	work := func(media *engine.Media) {
		open(media)
		events := make(chan engine.Event)
		close(events)
		j := &job{events: events, byTrack: map[int]*item{}, began: time.Now().Add(-time.Minute), dir: "/a/very/long/path/to/some/folder/that/does/not/fit/anywhere/at/all/Apolo"}
		for i, t := range media.Tracks {
			it := &item{track: i, title: t.Title, stage: engine.Stage(i % 8), pct: float64(i%10) / 10, bytes: 1e6, total: 5e6, speed: 1e6}
			if it.stage == engine.Failed {
				it.problem = &engine.Problem{Reason: engine.Reason(i % 13), Detail: strings.Repeat("detail ", 30)}
			}
			j.items = append(j.items, it)
			j.byTrack[i] = it
		}
		m.job, m.scr = j, working
	}
	return map[string]func(){
		"home":         m.goHome,
		"leaving":      func() { m.goHome(); m.leave() },
		"leaving work": func() { work(playlist(3)); m.leave() },
		"pasted":       func() { m.goHome(); m.paste("https://youtu.be/x") },
		"copied link": func() {
			m.goHome()
			m.clip = "https://www.youtube.com/watch?v=" + strings.Repeat("x", 200)
		},
		"setup": func() {
			m.goHome()
			m.setup = &setup{shown: 0.4}
			m.setup.done.Store(40)
			m.setup.total.Store(100)
		},
		"setup with a link": func() {
			scenes(m)["setup"]()
			m.input.set("https://youtu.be/x")
		},
		"setup while looking": func() {
			scenes(m)["setup with a link"]()
			m.scr = looking
		},
		"looking": func() { m.setup = nil; m.goHome(); m.scr = looking; m.input.set("https://youtu.be/x") },
		"asking":  func() { m.goHome(); m.scr = asking },
		"error": func() {
			m.goHome()
			m.note, m.detail = m.tx.Reasons[engine.Unknown], strings.Repeat("why ", 60)
		},
		"locked": func() {
			m.goHome()
			m.say(m.tx.Reasons[engine.Robot], "")
			m.locked = true
		},
		"song":     func() { open(song) },
		"playlist": func() { open(playlist(120)) },
		"video":    func() { open(song); m.Settings.Video = true; m.row = rowFormat },
		"nothing new": func() {
			media := playlist(4)
			_ = os.MkdirAll(filepath.Join(m.Settings.Dir, platform.FolderName(media.Title)), 0o755)
			for i, t := range media.Tracks {
				_ = os.WriteFile(filepath.Join(m.Settings.Dir, platform.FolderName(media.Title), media.Number(i)+t.File()+"."+m.Settings.Audio), nil, 0o644)
			}
			open(media)
		},
		"tracks":  func() { open(playlist(120)); m.scr, m.cur = tracks, 60 },
		"name":    func() { open(song); m.Settings.Video = false; m.openTags(0) },
		"names":   func() { open(playlist(120)); m.Settings.Video = false; m.scr = tracks; m.openTags(99) },
		"folders": func() { open(song); m.row = rowFolder; m.enterRow() },
		"naming": func() {
			open(song)
			m.row = rowFolder
			m.enterRow()
			m.fold.visit(os.TempDir())
			m.fold.naming = true
		},
		"menu":              func() { m.goHome(); m.input.set("/") },
		"unknown command":   func() { m.goHome(); m.input.set("/x"); m.keyHome(named("enter")) },
		"help":              func() { m.run(i18n.Help) },
		"settings":          func() { m.run(i18n.Settings) },
		"settings language": func() { m.run(i18n.Settings); m.pref = prefLanguage },
		"seeking":           func() { m.run(i18n.Update); m.seeking = true },
		"up to date":        func() { m.run(i18n.Update); m.stop(); m.latest = &tools.Release{Version: m.Version} },
		"cannot seek": func() {
			m.run(i18n.Update)
			m.stop()
			m.say(m.tx.SeekFailed, strings.Repeat("why ", 60))
		},
		"working": func() { work(song) },
		"working on a playlist": func() {
			work(playlist(120))
		},
		"really cancel": func() { work(playlist(3)); m.job.sure = true },
		"finished":      func() { work(playlist(40)); m.scr = finished },
		"failed": func() {
			work(song)
			m.job.items[0].stage = engine.Failed
			m.job.items[0].problem = &engine.Problem{Detail: strings.Repeat("why ", 60)}
			m.scr = finished
		},
	}
}

func TestEveryScreenFitsEveryWindow(t *testing.T) {
	for lang := range i18n.Languages {
		for _, size := range [][2]int{{200, 60}, {120, 30}, {88, 28}, {80, 24}, {79, 25}, {60, 20}, {40, 15}, {24, 8}} {
			m := newModel(t, lang, size[0], size[1])
			for name, enter := range scenes(m) {
				t.Run(fmt.Sprintf("%s/%dx%d/%s", lang, size[0], size[1], name), func(t *testing.T) {
					enter()
					v := m.View()
					lines := strings.Split(v.Content, "\n")
					if len(lines) > size[1] {
						t.Errorf("%d lines in a window of %d", len(lines), size[1])
					}
					for i, s := range lines {
						if w := ansi.StringWidth(s); w > size[0] {
							t.Errorf("line %d is %d cells wide: %q", i, w, ansi.Strip(s))
						}
					}
					for _, p := range v.Images {
						if p.X+p.Width > size[0] || p.Y+p.Height > size[1] {
							t.Errorf("cover does not fit: %+v", p)
						}
					}
				})
			}
		}
	}
}

func TestTextIsNotCutInStandardWindow(t *testing.T) {
	for lang := range i18n.Languages {
		m := newModel(t, lang, 120, 30)
		m.Settings.Dir = filepath.FromSlash("/Users/someone/Music/Apolo")
		m.Settings.VideoDir = filepath.FromSlash("/Users/someone/Videos/Apolo")
		s := scenes(m)
		for _, name := range []string{"home", "pasted", "leaving", "setup", "setup with a link", "looking", "asking", "song", "video", "name", "folders", "working", "menu", "unknown command", "help", "settings", "settings language", "seeking", "up to date"} {
			s[name]()
			for _, f := range formats {
				m.Settings.Audio = f
				if text := ansi.Strip(m.View().Content); strings.Contains(text, "…") {
					t.Errorf("%s, %s: something is cut off:\n%s", lang, name, text)
				}
			}
			m.Settings.Video = false
		}
	}
}

// press is a person at the keyboard, who is never as fast as pasted text.
func press(m *Model, keys ...string) {
	special := map[string]rune{"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "enter": tea.KeyEnter, "esc": tea.KeyEscape, "space": tea.KeySpace}
	for _, k := range keys {
		msg := tea.KeyPressMsg{Code: special[k]}
		if msg.Code == 0 {
			msg = tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
		}
		m.burst.last = time.Time{}
		m.Update(msg)
	}
}

func TestChoosingWithTheKeyboard(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.media = playlist(3)
	m.openOptions()

	press(m, "down", "down", "right", "right") // format: MP3 → M4A → Opus
	if m.Settings.Audio != engine.Opus {
		t.Errorf("format is %s", m.Settings.Audio)
	}
	press(m, "up", "right", "down", "right") // video, 1080p
	if !m.Settings.Video || m.Settings.Height != 1080 {
		t.Errorf("video is %v, height %d", m.Settings.Video, m.Settings.Height)
	}
	press(m, "down", "down", "enter", "space", "enter") // drop the first track
	if got := m.picked(); fmt.Sprint(got) != "[1 2]" || m.scr != options || m.row != rowGo {
		t.Errorf("picked %v, screen %d, row %d", got, m.scr, m.row)
	}
}

func TestLyrics(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	scenes(m)["song"]()
	if m.Settings.Lyrics {
		t.Error("lyrics tell another site about the song, so they have to be asked for")
	}
	press(m, "down", "down", "down", "right")
	if !m.Settings.Lyrics || m.row != rowLyrics {
		t.Fatalf("row %d, lyrics %v", m.row, m.Settings.Lyrics)
	}
	m.job = &job{items: []*item{{stage: engine.Finished, lyrics: true}, {stage: engine.Finished}, {stage: engine.Failed, problem: &engine.Problem{}}}}
	m.scr = finished
	if text := ansi.Strip(m.View().Content); !strings.Contains(text, "1 of 2 with synced lyrics") {
		t.Errorf("the screen does not say so:\n%s", text)
	}
}

func TestCorrectingASong(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	song := scenes(m)["song"]
	song()
	press(m, "up", "up", "enter") // past the folder
	if m.scr != tagging {
		t.Fatalf("screen is %d, row %d", m.scr, m.row)
	}
	m.Update(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	m.Update(tea.PasteMsg{Content: "Bohemian\nRhapsody "})
	press(m, "down")
	x, y := find(t, m, "optional")
	m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	press(m, "O", "p", "e", "r", "a")
	if text := ansi.Strip(m.View().Content); !strings.Contains(text, "Artist - Bohemian Rhapsody.mp3") {
		t.Errorf("the name of the file is not on screen:\n%s", text)
	}
	press(m, "enter")
	if want := (engine.Tags{Title: "Bohemian Rhapsody", Artist: "Artist", Album: "Opera"}); m.media.Tracks[0].Tags != want {
		t.Errorf("got %+v", m.media.Tracks[0].Tags)
	}
	if m.scr != options || m.row != rowGo {
		t.Errorf("screen %d, row %d: enter should download now", m.scr, m.row)
	}

	// The names of videos stay what they are on the site.
	m.Settings.Video = true
	press(m, "up", "up")
	if m.row != rowFormat {
		t.Errorf("row %d can be reached", m.row)
	}
	m.Settings.Video = false

	m.media = playlist(3)
	m.openOptions()
	m.scr = tracks
	press(m, "down", "e", "!", "esc")
	if m.scr != tracks || strings.Contains(m.media.Tracks[1].Title, "!") {
		t.Errorf("esc saved %q on screen %d", m.media.Tracks[1].Title, m.scr)
	}
	press(m, "e", "!", "enter")
	if m.scr != tracks || !strings.HasSuffix(m.media.Tracks[1].Title, "!") {
		t.Errorf("enter did not save %q on screen %d", m.media.Tracks[1].Title, m.scr)
	}
}

func TestChoosingAFolder(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "Rock", "Live"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.media = playlist(1)
	m.openOptions()
	m.row = rowFolder
	press(m, "enter")
	m.Update(tea.PasteMsg{Content: `"` + dir + `"`})
	press(m, "down", "enter") // into Rock
	press(m, "n", "N", "e", "w", "enter", "enter")
	want := filepath.Join(dir, "Rock", "New")
	if m.Settings.Dir != want || m.scr != options {
		t.Fatalf("folder is %q, want %q", m.Settings.Dir, want)
	}
	if st, err := os.Stat(want); err != nil || !st.IsDir() {
		t.Error("the folder was not created")
	}
	press(m, "up", "up")
	if !strings.HasPrefix(m.dir(), want+string(filepath.Separator)) {
		t.Errorf("playlists should get their own folder, got %q", m.dir())
	}
}

func TestPasting(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	paste := func(text string) {
		t.Helper()
		seq := m.seq
		m.Update(tea.PasteMsg{Content: text})
		if m.scr != home || m.seq != seq {
			t.Fatalf("%q was followed before enter was pressed, screen is %d", text, m.scr)
		}
	}
	paste(" https://www.youtube.com/watch?v=abc&list=PL1 \n")
	find(t, m, m.tx.SearchHow)
	press(m, "enter")
	if m.scr != asking {
		t.Fatalf("a song inside a playlist should ask, screen is %d", m.scr)
	}
	press(m, "down", "enter")
	if m.scr != looking || !strings.HasSuffix(m.target, "list=PL1") || !m.list {
		t.Errorf("target is %q", m.target)
	}
	press(m, "esc")
	m.Update(probeMsg{seq: m.seq - 1, media: playlist(1)})
	if m.scr != home {
		t.Error("a late answer should not open anything")
	}
	// A new link takes the place of the old one.
	paste("https\x00://youtu.be/\x00Abc\r")
	clickOn(t, m, m.tx.Search)
	if m.scr != looking || !strings.HasSuffix(m.target, "Abc") {
		t.Errorf("invisible characters broke the link, screen is %d", m.scr)
	}
	press(m, "esc", "esc")
	paste("https://open.spotify.com/track/1")
	press(m, "enter")
	if m.scr != home || !strings.Contains(m.note.What, "Spotify") {
		t.Errorf("Spotify needs an explanation, got %+v", m.note)
	}
}

func TestCopiedLink(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	m.Update(clipMsg("https://youtu.be/abc"))
	find(t, m, m.tx.ClipHint)
	press(m, "enter")
	if m.scr != home || !strings.HasSuffix(m.input.value(), "abc") {
		t.Fatalf("the first enter should only paste, screen is %d with %q", m.scr, m.input.value())
	}
	press(m, "enter")
	if m.scr != looking {
		t.Errorf("the second enter should search, screen is %d", m.scr)
	}
}

// The classic Windows console turns pasted text into key presses.
func TestPastingAsKeys(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	paste := func(text string) {
		for _, r := range text {
			m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModCtrl}) // shift arrives as this
			m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // the end of the line was copied too
		m.Update(burstMsg(m.burst.seq - 1))
		m.Update(burstMsg(m.burst.seq))
	}
	m.input.set("something old ")
	paste("https://youtu.be/abc")
	if m.scr != home || m.input.value() != "https://youtu.be/abc" {
		t.Fatalf("screen is %d with %q", m.scr, m.input.value())
	}
	press(m, "enter")
	if m.scr != looking || m.target == "" {
		t.Fatalf("the link was not followed, screen is %d", m.scr)
	}

	dir := filepath.Join(t.TempDir(), "jungle and more")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	m.media = playlist(1)
	m.openOptions()
	m.row = rowFolder
	press(m, "enter")
	paste(dir)
	if m.scr != folders || m.fold.dir != dir || m.fold.naming {
		t.Errorf("folder is %q, want %q", m.fold.dir, dir)
	}

	// Typing is not pasting.
	m.goHome()
	m.input.set("")
	for _, r := range "https://youtu.be/abc" {
		m.burst.last = time.Time{}
		if _, cmd := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)}); cmd != nil {
			t.Fatal("typing should wait for enter")
		}
	}
}

func TestVideosHaveAFolderOfTheirOwn(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	songs, videos := m.dir(), platform.VideoLibrary() // macOS calls it Movies
	m.Settings.VideoDir = videos
	scenes(m)["song"]()
	clickOn(t, m, "Video")
	find(t, m, platform.Tidy(videos))
	dir := t.TempDir()
	m.row = rowFolder
	press(m, "enter")
	if at := m.fold.items[m.fold.cur]; at.path != videos {
		t.Errorf("the search begins at %q", at.path)
	}
	m.Update(tea.PasteMsg{Content: dir})
	press(m, "enter")
	if m.scr != options || m.dir() != dir {
		t.Fatalf("videos go to %q on screen %d", m.dir(), m.scr)
	}
	clickOn(t, m, "Music")
	if m.dir() != songs {
		t.Errorf("songs go to %q now", m.dir())
	}
}

// quits tells whether a command ends the program.
func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	switch msg := cmd().(type) {
	case tea.QuitMsg:
		return true
	case tea.BatchMsg:
		for _, c := range msg {
			if c != nil {
				if _, ok := c().(tea.QuitMsg); ok {
					return true
				}
			}
		}
	}
	return false
}

// After a download, esc leads to the first screen. Only there it closes Apolo.
func TestEscAfterADownload(t *testing.T) {
	for _, name := range []string{"finished", "failed"} {
		m := newModel(t, "pt", 120, 30)
		scenes(m)[name]()
		m.input.set("https://youtu.be/x")
		find(t, m, "esc "+m.tx.Keys.Home)
		press(m, "esc")
		if m.scr != home || m.leaving || m.job != nil || !m.input.empty() {
			t.Fatalf("%s: screen %d, leaving is %v", name, m.scr, m.leaving)
		}
		find(t, m, m.tx.Placeholder)
		press(m, "esc")
		find(t, m, m.tx.Leave)
	}
}

func TestLeaving(t *testing.T) {
	ctrlC := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	m := newModel(t, "en", 120, 30)
	m.Still = true // no ticks to wait for
	for name, enter := range scenes(m) {
		if strings.HasPrefix(name, "leaving") {
			continue
		}
		enter()
		scr := m.scr
		if _, cmd := m.Update(ctrlC); quits(cmd) || !m.leaving {
			t.Fatalf("%s: ctrl+c did not ask", name)
		}
		find(t, m, m.tx.Leave)
		clickOn(t, m, m.tx.LeaveNo)
		if m.leaving || m.scr != scr {
			t.Errorf("%s: did not go back", name)
		}
	}

	m.goHome()
	m.input.set("")
	m.setup = nil
	press(m, "esc")
	if !m.leaving || strings.Contains(ansi.Strip(m.View().Content), m.tx.LeaveBusy) {
		t.Fatal("esc should ask, and there is nothing in progress")
	}
	m.Update(tea.PasteMsg{Content: "text"})
	press(m, "esc")
	if m.leaving || !m.input.empty() {
		t.Error("esc should go back, and nothing is typed meanwhile")
	}
	press(m, "esc", "right", "enter")
	if m.leaving {
		t.Error("stay should stay")
	}
	press(m, "esc")
	if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); !quits(cmd) {
		t.Error("enter should close Apolo")
	}
	m.leave()
	if _, cmd := m.Update(ctrlC); !quits(cmd) {
		t.Error("ctrl+c twice should always work")
	}

	// A download goes on behind the question.
	scenes(m)["leaving work"]()
	find(t, m, m.tx.LeaveBusy)
	events := make(chan engine.Event, 1)
	m.job.events, m.job.seq = events, m.seq
	m.Update(eventMsg{seq: m.seq, open: false})
	if m.scr != finished || !m.leaving {
		t.Errorf("screen %d", m.scr)
	}
	press(m, "esc")
	find(t, m, m.tx.NothingSaved)
}

func TestCanceling(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	scenes(m)["working on a playlist"]()
	events := make(chan engine.Event)
	m.job.events = events
	cleaned := false
	go func() {
		events <- engine.Event{} // a worker that still wants to report
		cleaned = true
		close(events)
	}()
	press(m, "esc")
	if m.scr != working {
		t.Fatal("one esc should not be enough")
	}
	press(m, "esc")
	if m.scr != options || m.job != nil {
		t.Fatalf("screen is %d", m.scr)
	}
	m.Close()
	if !cleaned {
		t.Error("closed before the download had cleaned up")
	}
}

func TestLateCover(t *testing.T) {
	m := newModel(t, "en", 120, 30)
	media := playlist(1)
	m.media = media
	m.openOptions()
	m.stop() // what starting the download does
	m.Update(coverMsg{media, image.NewRGBA(image.Rect(0, 0, 8, 8))})
	if m.cover == nil {
		t.Error("the cover of the song on screen was thrown away")
	}
	m.Update(coverMsg{playlist(1), nil})
	if m.cover == nil {
		t.Error("the cover of another song was accepted")
	}
}

func TestEditing(t *testing.T) {
	var f field
	f.insert("olá\nmundo")
	for range 5 {
		f.key(tea.KeyPressMsg{Code: tea.KeyLeft})
	}
	f.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	f.insert("X")
	f.key(tea.KeyPressMsg{Code: tea.KeyDelete})
	if got := f.value(); got != "oláXundo" {
		t.Errorf("got %q", got)
	}
}

// TestDump prints a screen for a look at it: APOLO_DUMP=setup go test -run Dump
func TestDump(t *testing.T) {
	name := os.Getenv("APOLO_DUMP")
	if name == "" {
		t.Skip()
	}
	m := newModel(t, "pt", 120, 30)
	scenes(m)[name]()
	if err := os.WriteFile(os.Getenv("APOLO_DUMP_TO"), []byte(m.View().Content), 0o644); err != nil {
		t.Fatal(err)
	}
}
