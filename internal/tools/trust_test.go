package tools

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newKey(t *testing.T) (public string, sign func(text string) string) {
	t.Helper()
	open, secret, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(open), func(text string) string {
		return base64.StdEncoding.EncodeToString(ed25519.Sign(secret, []byte(text))) + "\n"
	}
}

func trust(t *testing.T, list string) {
	t.Helper()
	before := published
	published = list
	t.Cleanup(func() { published = before })
}

func TestTrust(t *testing.T) {
	first, byFirst := newKey(t)
	second, bySecond := newKey(t)
	_, byStranger := newKey(t)
	trust(t, "# nothing yet\n")
	if Signs() || Trusts([]byte("text"), []byte(byFirst("text"))) {
		t.Error("there is no key")
	}
	trust(t, "# keys\n"+first+"\nnot a key\n"+second+"\n")
	if !Signs() || !Trusts([]byte("text"), []byte(byFirst("text"))) || !Trusts([]byte("text"), []byte(bySecond("text"))) {
		t.Error("both keys are ours")
	}
	for _, bad := range []string{"", "?", byFirst("other text"), byStranger("text")} {
		if Trusts([]byte("text"), []byte(bad)) {
			t.Errorf("%q was trusted", bad)
		}
	}
}

// Whoever can change the files of a release can change the checksums as well.
func TestSignedRelease(t *testing.T) {
	key, sign := newKey(t)
	_, byStranger := newKey(t)
	trust(t, key)
	sums := sum + "  tool.zip\n"
	signature := sign(sums)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".sig") {
			_, _ = w.Write([]byte(signature))
			return
		}
		_, _ = w.Write([]byte(sums))
	}))
	defer s.Close()
	a := archive{url: s.URL + "/tool.zip", sums: s.URL + "/sums", signature: s.URL + "/sums.sig"}
	if got, err := expected(t.Context(), a); err != nil || got != sum {
		t.Errorf("got %q, %v", got, err)
	}
	sums = strings.Repeat("0", 64) + "  tool.zip\n"
	if _, err := expected(t.Context(), a); !errors.Is(err, errUnsigned) {
		t.Errorf("the sums were changed: %v", err)
	}
	signature = byStranger(sums)
	if _, err := expected(t.Context(), a); !errors.Is(err, errUnsigned) {
		t.Errorf("somebody else signed them: %v", err)
	}
	r := &Release{files: archive{url: a.url, sums: a.sums}}
	if err := r.Installable(); !errors.Is(err, ErrNoFiles) {
		t.Errorf("without a signature it is %v", err)
	}
}
