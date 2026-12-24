package engine

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// WantsLogin tells whether a problem may go away for someone the site knows.
func (r Reason) WantsLogin() bool { return r == Robot || r == AgeLimit || r == Private }

// families are sites with more than one address, by the one people know. All of
// them share a login.
var families = map[string]string{
	"youtube.com":          "youtube.com",
	"youtu.be":             "youtube.com",
	"youtube-nocookie.com": "youtube.com",
	"facebook.com":         "facebook.com",
	"fb.watch":             "facebook.com",
	"x.com":                "x.com",
	"twitter.com":          "x.com",
}

func host(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
}

// Site is the site behind a link, as people call it. A login is lent to one
// site at a time.
func Site(link string) string {
	h := host(link)
	for domain, name := range families {
		if under(h, domain) {
			return name
		}
	}
	for _, sub := range []string{"www.", "m."} {
		if rest, ok := strings.CutPrefix(h, sub); ok && strings.Contains(rest, ".") {
			return rest
		}
	}
	return h
}

// With returns an engine that may show the login the user already has in a
// browser to some sites. It only does so when one of them refuses to go on
// without: most links work without an account, and are better kept apart from
// it.
func (e *Engine) With(browser string, sites ...string) *Engine {
	c := *e
	c.jar = nil
	if browser != "" && len(sites) > 0 {
		c.jar = &jar{browser: browser, sites: sites}
	}
	return &c
}

// signIn returns an engine that shows the login to the site of a link, or nil
// when it may not or when that would not help.
func (e *Engine) signIn(why Reason, link string) *Engine {
	if e.jar == nil || e.signedIn || !why.WantsLogin() || !slices.Contains(e.jar.sites, Site(link)) {
		return nil
	}
	c := *e
	c.signedIn = true
	return &c
}

// diagnose reads what yt-dlp wrote on stderr. A site that still wants a login
// after it was shown one did not recognize it.
func (e *Engine) diagnose(stderr string) *Problem {
	p := diagnose(stderr)
	if e.signedIn && (p.Reason == Robot || p.Reason == AgeLimit) {
		p.Reason = NoLogin
	}
	return p
}

// jar holds the cookies of a browser, which are what a login is made of.
type jar struct {
	browser string
	sites   []string // the ones the user agreed to

	mu      sync.Mutex
	cookies []string // lines of a cookies file, nil until somebody asks
}

const loginPrefix = "apolo-login-"

// cookies gives one call of yt-dlp what the browser knows about the site of a
// link, and nothing else. With all of the browser at hand, yt-dlp would sign in
// to every other site that this one sends it to.
func (e *Engine) cookies(ctx context.Context, link string) (args []string, forget func(), problem *Problem) {
	forget = func() {}
	if !e.signedIn {
		return nil, forget, nil
	}
	all, problem := e.jar.open(ctx, e)
	if problem != nil {
		return nil, forget, problem
	}
	mine := []string{"# Netscape HTTP Cookie File"}
	for _, line := range all {
		if domain, _, ok := strings.Cut(strings.TrimPrefix(line, "#HttpOnly_"), "\t"); ok && lends(domain, link) {
			mine = append(mine, line)
		}
	}
	if len(mine) == 1 {
		return nil, forget, &Problem{NoLogin, "the browser has no login for " + Site(link)}
	}
	// yt-dlp writes to the file too, so every call needs its own. It is not in
	// the folder for unfinished songs, which may be on a shared disk.
	dir, err := os.MkdirTemp("", loginPrefix)
	if err != nil {
		return nil, forget, &Problem{Disk, clean(err.Error())}
	}
	forget = func() { _ = os.RemoveAll(dir) }
	file := filepath.Join(dir, "cookies.txt")
	if err := os.WriteFile(file, []byte(strings.Join(mine, "\n")+"\n"), 0o600); err != nil {
		forget()
		return nil, func() {}, &Problem{Disk, clean(err.Error())}
	}
	return []string{"--cookies", file}, forget, nil
}

// lends tells whether a cookie goes to the site of a link: the ones a browser
// would send there, and those of its other addresses.
func lends(domain, link string) bool {
	domain, h := strings.ToLower(strings.TrimPrefix(domain, ".")), host(link)
	if domain == "" || h == "" {
		return false
	}
	for d := range families {
		if under(domain, d) && families[d] == Site(link) {
			return true
		}
	}
	return under(h, domain) || domain == "www."+h
}

// open reads the cookies of the browser with the help of yt-dlp.
func (j *jar) open(ctx context.Context, e *Engine) ([]string, *Problem) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.cookies != nil {
		return j.cookies, nil
	}
	dir, err := os.MkdirTemp("", loginPrefix)
	if err != nil {
		return nil, &Problem{Disk, clean(err.Error())}
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "cookies.txt")
	// Without a link yt-dlp complains, but not before it has written the file.
	_, err = e.run(ctx, "--cookies-from-browser", j.browser, "--cookies", file)
	data, missing := os.ReadFile(file)
	if missing != nil {
		p := &Problem{Detail: "the login could not be read"}
		if errors.As(err, &p) && p.Reason == Slow {
			return nil, p
		}
		return nil, &Problem{NoLogin, p.Detail}
	}
	j.cookies = strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	return j.cookies, nil
}
