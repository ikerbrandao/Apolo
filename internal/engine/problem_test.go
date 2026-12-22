package engine

import "testing"

func TestDiagnose(t *testing.T) {
	for in, want := range map[string]Reason{
		"ERROR: [youtube] aqz: Sign in to confirm you’re not a bot. Use --cookies-from-browser or --cookies": Robot,
		"ERROR: [youtube] aqz: Sign in to confirm your age. This video may be inappropriate for some users.": AgeLimit,
		"ERROR: [youtube] aqz: Private video. Sign in if you've been granted access to this video":           Private,
		"ERROR: [youtube] aqz: Video unavailable. The uploader has not made this available in your country":  Region,
		"ERROR: [youtube] aqz: Video unavailable":                                                            Gone,
		"ERROR: [youtube:tab] PL1: YouTube said: The playlist does not exist.":                               Gone,
		"ERROR: unable to download video data: HTTP Error 403: Forbidden":                                    Refused,
		"ERROR: Unsupported URL: https://example.com/":                                                       Unsupported,
		"ERROR: [DRM] The requested site is known to use DRM protection.":                                    Encrypted,
		"ERROR: unable to open for writing: [Errno 28] No space left on device":                              Disk,
		"ERROR: [generic] Unable to download webpage: <urlopen error [Errno 11001] getaddrinfo failed>":      Offline,
		"ERROR: [generic] Unable to download webpage: [WinError 10060] Uma tentativa de conexão falhou":      Offline,
		"ERROR: unable to open for writing: [WinError 5] Acesso negado: 'C:\\x'":                             Disk,
		"WARNING: something minor\nERROR: [x] y: A brand new kind of failure":                                Unknown,
	} {
		if got := diagnose(in); got.Reason != want {
			t.Errorf("%q: got %d (%s), want %d", in, got.Reason, got.Detail, want)
		}
	}
	got := diagnose("ERROR: [youtube] aqz-KE: Something odd; please report this issue on https://github.com").Detail
	if got != "Something odd" {
		t.Errorf("detail is %q", got)
	}
}
