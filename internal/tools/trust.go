package tools

import (
	"bytes"
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"errors"
	"strings"
)

// The checksums of a release come from the same place as its files, so they
// only tell whether a download was damaged. The signature tells who made them:
// its key is not on GitHub's release page, and whoever changes a file there
// cannot sign the new sum.

//go:embed release.pub
var published string

// onlyKey takes the place of the published ones in programs built by the tests.
var onlyKey string

var errUnsigned = errors.New("the release is not signed by the makers of Apolo")

// trusted are the keys that may sign a release. There can be several, so that
// a new one is known before it takes over.
func trusted() []ed25519.PublicKey {
	list := published
	if onlyKey != "" {
		list = onlyKey
	}
	var keys []ed25519.PublicKey
	for line := range strings.Lines(list) {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if key, err := base64.StdEncoding.DecodeString(line); err == nil && len(key) == ed25519.PublicKeySize {
			keys = append(keys, key)
		}
	}
	return keys
}

// Signs tells whether releases have to be signed, which they do since there is
// a key.
func Signs() bool { return len(trusted()) > 0 }

// Trusts checks the signature of a text, in base64.
func Trusts(text, signature []byte) bool {
	raw, err := base64.StdEncoding.DecodeString(string(bytes.TrimSpace(signature)))
	if err != nil {
		return false
	}
	for _, key := range trusted() {
		if ed25519.Verify(key, text, raw) {
			return true
		}
	}
	return false
}
