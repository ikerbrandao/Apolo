package engine

import (
	"regexp"
	"strings"
)

// Reason says why something could not be downloaded, in terms the interface
// can explain.
type Reason int

const (
	Unknown Reason = iota
	Offline
	Robot       // the site wants proof that this is not a bot
	Private     // private or for members only
	AgeLimit    // needs a signed-in adult account
	Region      // blocked in this country
	Gone        // removed, or never existed
	Unsupported // no downloader knows this site
	Live        // a live stream, or one that has not started
	Refused     // the server refused to send the file
	Disk        // the file could not be written
	Encrypted
	Empty   // a playlist with nothing in it
	NoLogin // the site did not recognize the login of the browser
	Slow    // the site took too long to answer
	Later   // not tried, because the ones before it failed
)

// Problem is a failed download or lookup.
type Problem struct {
	Reason Reason
	Detail string // the original message, for bug reports
}

func (p *Problem) Error() string { return p.Detail }

// Passing tells whether trying again right away may work.
func (p *Problem) Passing() bool {
	return p.Reason == Offline || p.Reason == Refused || p.Reason == Unknown
}

// Shared tells whether the next track would most likely fail as well.
func (r Reason) Shared() bool { return r == Robot || r == NoLogin || r == Offline || r == Disk }

// Windows translates its messages, so there the error numbers have to do.
var signs = []struct {
	reason Reason
	words  []string
}{
	{NoLogin, []string{"cookies database", "failed to load cookies"}},
	{Robot, []string{"not a bot", "captcha", "too many requests", "http error 429"}},
	{AgeLimit, []string{"confirm your age", "age-restricted", "inappropriate for some users"}},
	{Private, []string{"private video", "video is private", "members-only", "join this channel", "login required", "requires authentication", "playlist is private", "music premium members", "http error 401"}},
	{Region, []string{"in your country", "geo restrict", "geo-restrict", "from your location"}},
	{Live, []string{"live event will begin", "premieres in", "is not currently live", "this live event has ended"}},
	{Encrypted, []string{"drm protected", "drm-protected", "known to use drm"}},
	{Gone, []string{"video unavailable", "does not exist", "has been removed", "no longer available", "account associated with this video has been terminated", "http error 404", "http error 410", "incomplete youtube id"}},
	{Unsupported, []string{"unsupported url", "is not a valid url", "no video could be found", "no video formats found"}},
	{Disk, []string{"no space left", "not enough space", "permission denied", "access is denied", "read-only file system", "unable to create directory", "errno 13", "errno 28", "winerror 5]", "winerror 112]"}},
	{Refused, []string{"http error 403", "http error 5", "did not get any data blocks", "fragment 1 not found"}},
	{Offline, []string{"getaddrinfo failed", "name or service not known", "temporary failure in name resolution", "failed to resolve", "network is unreachable", "timed out", "connection refused", "connection reset", "unable to connect", "nodename nor servname", "failed to establish a new connection", "winerror 10051]", "winerror 10053]", "winerror 10054]", "winerror 10060]", "winerror 10061]", "winerror 10065]", "winerror 11001]"}},
}

var reTag = regexp.MustCompile(`^ERROR:\s*(\[[^\]]+\]\s*)?([\w-]+:\s+)?`)

// diagnose reads what yt-dlp wrote on stderr.
func diagnose(stderr string) *Problem {
	detail := ""
	for line := range strings.Lines(stderr) {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "ERROR:") {
			detail = line
		} else if detail == "" && line != "" && !strings.HasPrefix(line, "WARNING:") {
			detail = line
		}
	}
	low := strings.ToLower(detail)
	low = strings.ReplaceAll(low, "’", "'")
	for _, s := range signs {
		for _, w := range s.words {
			if strings.Contains(low, w) {
				return &Problem{s.reason, tidy(detail)}
			}
		}
	}
	return &Problem{Unknown, tidy(detail)}
}

// tidy keeps the part of a yt-dlp message that says what happened. Sites have a
// say in it, so what could give orders to the terminal has to go.
func tidy(s string) string {
	s = reTag.ReplaceAllString(s, "")
	for _, cut := range []string{"; please report", " Use --", ". Confirm you are on", " (caused by"} {
		if i := strings.Index(s, cut); i > 0 {
			s = s[:i]
		}
	}
	return clean(s)
}
