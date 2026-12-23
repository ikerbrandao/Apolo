package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ikerbrandao/Apolo/internal/platform"
)

// browser walks through the folders of the computer. An empty dir is the
// starting point, with the well-known folders and the drives.
type browser struct {
	now     string // the folder in use
	library string // the one Apolo proposes
	dir     string
	items   []entry
	cur     int
	failed  bool
	naming  bool
	newName field

	into *string // the setting that is being changed
	back screen  // where it is shown
}

type entry struct {
	path  string
	place string // name of a well-known folder
	pick  bool   // choosing it ends the search instead of opening it
}

// open starts at the well-known folders, with the cursor on the current one.
func (b *browser) open(now, library string) {
	b.now, b.library = now, library
	b.visit("")
	for i, e := range b.items {
		if e.path == now {
			b.cur = i
		}
	}
}

func (b *browser) visit(dir string) {
	var items []entry
	if dir == "" {
		items = append(items, entry{path: b.library, place: "apolo", pick: true})
		if b.now != "" && b.now != b.library {
			items = slices.Insert(items, 0, entry{path: b.now, place: "now", pick: true})
		}
		for _, p := range platform.Places() {
			items = append(items, entry{path: p.Path, place: p.ID})
		}
	} else {
		list, err := os.ReadDir(dir)
		if err != nil {
			b.failed = true
			return
		}
		items = append(items, entry{path: dir, place: "here", pick: true})
		for _, e := range list {
			path := filepath.Join(dir, e.Name())
			if strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "$") || platform.Hidden(path) {
				continue
			}
			// Links to folders count as folders.
			if st, err := os.Stat(path); err == nil && st.IsDir() {
				items = append(items, entry{path: path})
			}
		}
		slices.SortStableFunc(items[1:], func(a, c entry) int {
			return strings.Compare(strings.ToLower(a.path), strings.ToLower(c.path))
		})
	}
	b.dir, b.items, b.cur, b.failed, b.naming = dir, items, 0, false, false
}

// up goes to the parent folder and keeps the cursor on the one it came from.
func (b *browser) up() {
	if b.dir == "" {
		return
	}
	from := b.dir
	parent := filepath.Dir(from)
	if parent == from {
		parent = ""
	}
	b.visit(parent)
	for i, e := range b.items {
		if e.path == from && !e.pick {
			b.cur = i
		}
	}
}

// paste jumps to a folder whose path was copied elsewhere.
func (b *browser) paste(s string) {
	if b.naming {
		b.newName.insert(s)
		return
	}
	if dir, ok := asFolder(s); ok {
		b.visit(dir)
	} else {
		b.failed = true
	}
}

// asFolder reads the path of a folder that exists. Windows puts it in quotes
// when it is copied from the Explorer.
func asFolder(s string) (string, bool) {
	s = strings.Trim(s, `"' `)
	st, err := os.Stat(s)
	return filepath.Clean(s), filepath.IsAbs(s) && err == nil && st.IsDir()
}

// browse opens the screen that changes a folder.
func (m *Model) browse(into *string, library string) {
	m.fold.open(*into, library)
	m.fold.into, m.fold.back = into, m.scr
	m.scr = folders
}

func (m *Model) keyFolders(k tea.KeyPressMsg) {
	b := &m.fold
	if b.naming {
		switch k.String() {
		case "esc":
			b.naming = false
		case "enter":
			name := b.newName.value()
			if name == "" {
				b.naming = false
				return
			}
			path := filepath.Join(b.dir, platform.FolderName(name))
			if err := os.MkdirAll(path, 0o755); err != nil {
				b.naming, b.failed = false, true
				return
			}
			b.visit(path)
		default:
			b.newName.key(k)
		}
		return
	}
	switch k.String() {
	case "up", "k":
		b.cur--
	case "down", "j":
		b.cur++
	case "pgup":
		b.cur -= 10
	case "pgdown":
		b.cur += 10
	case "home":
		b.cur = 0
	case "end":
		b.cur = len(b.items) - 1
	case "left", "backspace":
		b.up()
	case "right":
		if e := b.items[b.cur]; !e.pick {
			b.visit(e.path)
		}
	case "n":
		if b.dir != "" {
			b.naming = true
			b.newName.set("")
		}
	case "enter":
		e := b.items[b.cur]
		if !e.pick {
			b.visit(e.path)
			return
		}
		*b.into = e.path
		if m.scr = b.back; m.scr == options {
			m.row = rowGo
		} else {
			_ = m.Settings.Save()
		}
	case "esc":
		m.scr = b.back
	}
	b.cur = max(0, min(len(b.items)-1, b.cur))
}

func (m *Model) viewFolders(l layout) (body, foot []string) {
	th, tx, b := m.th, m.tx, &m.fold
	title := tx.Computer
	if b.dir != "" {
		title = fitPath(platform.Tidy(b.dir), l.w)
	}
	body = []string{strong(th.text, title), ""}

	switch {
	case b.naming:
		foot = m.hints(l, "enter", tx.Keys.Create, "esc", tx.Keys.Cancel)
	default:
		enter := tx.Keys.Open
		if b.items[b.cur].pick {
			enter = tx.Keys.Save
		}
		if b.dir == "" {
			foot = m.hints(l, "enter", enter, "↑↓", tx.Keys.Move, "esc", tx.Keys.Back)
			break
		}
		foot = m.hints(l, "enter", enter, "↑↓", tx.Keys.Move, "←", tx.Keys.Up, "n", tx.Keys.NewFolder, "esc", tx.Keys.Back)
	}

	if b.naming {
		return append(body, m.newFolderBox(l.w)...), foot
	}
	from, to := window(b.cur, len(b.items), m.h-len(foot)-9)
	for i := from; i < to; i++ {
		e := b.items[i]
		name, side := filepath.Base(e.path), ""
		switch {
		case e.place == "here":
			name = tx.SaveHere
		case e.place == "apolo":
			name, side = "Apolo", platform.Tidy(e.path)
		case e.place != "":
			name, side = tx.Places[e.place], platform.Tidy(e.path)
		case b.dir == "":
			name = platform.Tidy(e.path)
		}
		s := m.item(name, i == b.cur)
		if e.pick && i != b.cur {
			s = "  " + paint(th.gold, name)
		}
		if side != "" {
			s = pad(s, 24) + "  " + paint(th.faint, fitPath(side, l.w-26))
		}
		body = append(body, m.click(fit(s, l.w), func() tea.Cmd {
			b.cur = i
			m.keyFolders(named("enter"))
			return nil
		}))
	}
	body = append(body, m.more(from, len(b.items)-to))
	if b.failed {
		body = append(body, paint(th.bad, tx.FolderError))
	}
	return body, foot
}

func (m *Model) newFolderBox(w int) []string {
	th, g := m.th, m.gl
	bar := strings.Repeat(g.h, w-2)
	name := &m.fold.newName
	text := m.mark(pad(name.view(th, w-6, m.tx.NewFolderName, true), w-6), zone{text: name})
	return []string{
		paint(th.muted, m.tx.NewFolder),
		paint(th.border, g.tl+bar+g.tr),
		paint(th.border, g.v) + paint(th.gold, " › ") + text + " " + paint(th.border, g.v),
		paint(th.border, g.bl+bar+g.br),
	}
}
