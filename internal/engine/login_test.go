package engine

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestSite(t *testing.T) {
	for link, want := range map[string]string{
		"https://www.youtube.com/watch?v=abc":  "youtube.com",
		"https://music.youtube.com/playlist":   "youtube.com",
		"https://youtu.be/abc":                 "youtube.com",
		"https://notyoutube.com/abc":           "notyoutube.com",
		"https://youtube.com.example.org/x":    "youtube.com.example.org",
		"https://M.Example.com:8080/x":         "example.com",
		"https://www.com/x":                    "www.com",
		"https://someone.bandcamp.com/track/a": "someone.bandcamp.com",
		"https://youtube.com@example.com/x":    "example.com",
		"http://127.0.0.1:80/x":                "127.0.0.1",
		"no link":                              "",
	} {
		if got := Site(link); got != want {
			t.Errorf("%s: got %q", link, got)
		}
	}
}

// A yes for one site is not a yes for all of them.
func TestSignInOnlyWhereAllowed(t *testing.T) {
	const song = "https://www.youtube.com/watch?v=abc"
	e := (&Engine{}).With("firefox", "youtube.com")
	if e.signIn(Robot, song) == nil {
		t.Error("the user agreed to this one")
	}
	if e.signIn(Robot, "https://example.com/song") != nil {
		t.Error("nobody agreed to that one")
	}
	if e.signIn(Gone, song) != nil {
		t.Error("a login does not bring it back")
	}
	if e.signIn(Robot, song).signIn(Robot, song) != nil {
		t.Error("it was used already")
	}
	if (&Engine{}).With("", "youtube.com").signIn(Robot, song) != nil || (&Engine{}).With("firefox").signIn(Robot, song) != nil {
		t.Error("there is no login to use")
	}
}

func TestCookiesOfOneSite(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	line := func(domain, name string) string { return domain + "\tTRUE\t/\tTRUE\t0\t" + name + "\tsecret" }
	e := &Engine{signedIn: true, jar: &jar{cookies: []string{
		"# Netscape HTTP Cookie File", "",
		line(".youtube.com", "a"), line("#HttpOnly_.youtube.com", "b"), line("music.youtube.com", "c"),
		line(".google.com", "google"), line("notyoutube.com", "other"), line(".com", "all"),
		line(".example.com", "d"), line("www.shop.example.com", "e"), line("bank.example.com", "bank"), line("com", "all"),
	}}}
	names := func(link string) (out []string) {
		t.Helper()
		args, forget, problem := e.cookies(t.Context(), link)
		if problem != nil {
			t.Fatal(problem.Detail)
		}
		defer forget()
		text, err := os.ReadFile(args[1])
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(text)) {
			if f := strings.Split(line, "\t"); len(f) == 7 && f[5] != "all" {
				out = append(out, f[5])
			}
		}
		return out
	}
	if got := names("https://youtu.be/abc"); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("YouTube gets %q", got)
	}
	if got := names("https://shop.example.com/song"); !slices.Equal(got, []string{"d", "e"}) {
		t.Errorf("the shop gets %q", got)
	}
	if _, _, problem := e.cookies(t.Context(), "https://example.org/song"); problem == nil || problem.Reason != NoLogin {
		t.Errorf("there is no login for this one: %+v", problem)
	}
	if left, _ := os.ReadDir(os.Getenv("TMPDIR")); len(left) > 0 {
		t.Errorf("cookies left behind: %v", left)
	}
}
