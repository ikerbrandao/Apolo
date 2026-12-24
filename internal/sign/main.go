// Sign makes the key that releases of Apolo are signed with, and signs their
// checksums. It is not a part of Apolo itself.
//
//	go run ./internal/sign new FILE          make a key and keep its secret half in FILE
//	go run ./internal/sign dist/checksums.txt   sign, with the key in APOLO_SIGNING_KEY
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ikerbrandao/Apolo/internal/tools"
)

const public = "internal/tools/release.pub"

func main() {
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 2 && args[0] == "new":
		err = create(args[1], public)
	case len(args) == 1 && args[0] != "new":
		err = sign(args[0], os.Getenv("APOLO_SIGNING_KEY"))
	default:
		err = errors.New("usage: sign new FILE, or sign CHECKSUMS")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sign:", err)
		os.Exit(1)
	}
}

// create writes the secret half of a new key to a file that must not exist yet,
// and adds the other half to the ones Apolo knows.
func create(secret, public string) error {
	open, hidden, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(secret, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(f, base64.StdEncoding.EncodeToString(hidden.Seed()))
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	list, err := os.OpenFile(public, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(list, base64.StdEncoding.EncodeToString(open))
	if err = errors.Join(err, list.Close()); err != nil {
		return err
	}
	fmt.Println("The secret key is in", secret+". Keep a copy in a safe place, and never commit it.")
	fmt.Println("The public key was added to", public+", which has to be committed.")
	return nil
}

// sign writes the signature next to the file.
func sign(file, secret string) error {
	if secret = strings.TrimSpace(secret); secret == "" {
		if tools.Signs() {
			return errors.New("APOLO_SIGNING_KEY is missing, and no Apolo would accept this release")
		}
		fmt.Println("There is no key yet, so the release is not signed. See CONTRIBUTING.md.")
		return nil
	}
	seed, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("APOLO_SIGNING_KEY is not a key") // and not a word about what it is
	}
	text, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	signature := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.NewKeyFromSeed(seed), text)) + "\n")
	if !tools.Trusts(text, signature) {
		return errors.New("APOLO_SIGNING_KEY does not belong to a key in " + public)
	}
	return os.WriteFile(file+".sig", signature, 0o644)
}
