package tools

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"v1.1.0", "v1.0.0", true},
		{"v1.0.10", "v1.0.9", true},
		{"v2.0.0", "v1.99.99", true},
		{"v1.0.0", "v1.0.0", false},
		{"v1.0.0", "v1.1.0", false},
		{"v1.1.0", "dev", false},
		{"v1.1.0", "v1.0.1-0.20261222195032-d9909a5c69c6+dirty", false},
		{"v1.2.0-beta", "v1.1.0", false},
		{"", "v1.1.0", false},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestLatest(t *testing.T) {
	mine := "david-" + runtime.GOOS + "-" + runtime.GOARCH + map[bool]string{true: ".zip", false: ".tar.gz"}[runtime.GOOS == "windows"]
	assets, locked := "", false
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v1.2.0","body":"","immutable":%v,"assets":[%s]}`, locked, assets)
	}))
	defer s.Close()
	t.Setenv("DAVID_RELEASE", s.URL)

	look := func(running string) *Release {
		t.Helper()
		r, err := Latest(t.Context(), running)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if look("v1.1.0") != nil {
		t.Error("a release was offered before its files were there")
	}
	if r, err := Newest(t.Context()); err != nil || r.Version != "v1.2.0" || !errors.Is(r.Installable(), ErrNoFiles) {
		t.Errorf("got %+v, %v", r, err)
	}
	assets = `{"name":"` + mine + `","browser_download_url":"https://example.com/file"},{"name":"checksums.txt","browser_download_url":"https://example.com/sums"}`
	if look("v1.1.0") != nil {
		t.Error("a release was offered whose files can still be changed")
	}
	if r, err := Newest(t.Context()); err != nil || !errors.Is(r.Installable(), ErrOpen) {
		t.Errorf("got %+v, %v", r, err)
	}
	locked = true
	if r := look("v1.1.0"); r == nil || r.Version != "v1.2.0" || r.files.url != "https://example.com/file" {
		t.Errorf("unexpected release: %+v", r)
	}
	if look("v1.2.0") != nil || look("dev") != nil {
		t.Error("there is nothing newer")
	}
	if r, err := Newest(t.Context()); err != nil || r.Installable() != nil {
		t.Errorf("got %+v, %v", r, err)
	}
}

// David answers to every way of writing its name, and those who had Apolo can
// go on typing that.
func TestNames(t *testing.T) {
	all := spellings(command)
	if len(all) != 31 || !slices.Contains(all, "David") || !slices.Contains(all, "DAVID") || !slices.Contains(all, "dAvId") || slices.Contains(all, command) {
		t.Errorf("the names are %q", all)
	}
	read := func(path string) string {
		data, _ := os.ReadFile(path)
		return string(data)
	}
	for _, first := range []string{command, oldCommand} {
		dir := t.TempDir()
		me := filepath.Join(dir, exe(first))
		if err := os.WriteFile(me, []byte("one"), 0o755); err != nil {
			t.Fatal(err)
		}
		mine := filepath.Join(dir, "DAVID")
		if runtime.GOOS == "linux" { // elsewhere this is the same as david
			if err := os.WriteFile(mine, []byte("mine"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		answer(me)
		answer(me)
		if got := read(filepath.Join(dir, exe(command))); got != "one" {
			t.Errorf("%s: david is %q", first, got)
		}
		if got := read(filepath.Join(dir, exe("dAvId"))); got != "one" {
			t.Errorf("%s: dAvId is %q", first, got)
		}
		if got := read(mine); runtime.GOOS == "linux" && got != "mine" {
			t.Errorf("%s: a file of the user is %q", first, got)
		}
		var want []string
		if first == oldCommand {
			want = append(want, filepath.Join(dir, exe(command)))
		}
		if got := twins(me); !slices.Equal(got, want) {
			t.Errorf("%s: the other names are %q, not %q", first, got, want)
		}
	}
}

func TestOnPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	if onPath(dir) {
		t.Error("the shell does not look there")
	}
	t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+dir)
	if !onPath(dir) {
		t.Error("the shell does look there")
	}
}

func TestNews(t *testing.T) {
	r := &Release{notes: "### What's new\r\n\r\n- **Pictures** in `full` resolution\r\n- See [the page](https://example.com)\r\n\r\n### Novidades\r\n\r\n- Imagens \x1b[31mnovas\r\n\r\nFim."}
	if got := r.News("What's new"); !slices.Equal(got, []string{"Pictures in full resolution", "See the page"}) {
		t.Errorf("English: %q", got)
	}
	if got := r.News("Novidades"); !slices.Equal(got, []string{"Imagens [31mnovas"}) {
		t.Errorf("Portuguese: %q", got)
	}
	if got := r.News("Neues"); len(got) != 3 {
		t.Errorf("any language is better than none: %q", got)
	}
}

func TestSwap(t *testing.T) {
	dir := t.TempDir()
	exe, fresh := filepath.Join(dir, "david"), filepath.Join(dir, "fresh")
	for file, text := range map[string]string{exe: "one", fresh: "two", exe + ".old": "zero"} {
		if err := os.WriteFile(file, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := swap(exe, fresh); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "two" {
		t.Errorf("the program is %q", got)
	}
	// If the new one is missing, the old one has to survive.
	if err := swap(exe, fresh); err == nil {
		t.Error("there was nothing to put in place")
	}
	if got, _ := os.ReadFile(exe); string(got) != "two" {
		t.Errorf("the program is %q", got)
	}
}
