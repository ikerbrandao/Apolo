//go:build e2e

package e2e

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// pack puts a program into an archive like the ones of a release.
func pack(t *testing.T, bin string) (name string, data []byte) {
	t.Helper()
	program, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	name = "apolo-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		z := zip.NewWriter(&b)
		f, _ := z.Create("apolo.exe")
		_, _ = f.Write(program)
		z.Close()
		return name + ".zip", b.Bytes()
	}
	g := gzip.NewWriter(&b)
	z := tar.NewWriter(g)
	_ = z.WriteHeader(&tar.Header{Name: "LICENSE", Mode: 0o644, Typeflag: tar.TypeReg})
	_ = z.WriteHeader(&tar.Header{Name: "apolo", Mode: 0o755, Size: int64(len(program)), Typeflag: tar.TypeReg})
	_, _ = z.Write(program)
	z.Close()
	g.Close()
	return name + ".tar.gz", b.Bytes()
}

// newKey makes a key with the program that signs the releases. The first result
// tells Apolo about it when it is built, the second one signs a text.
func newKey(t *testing.T) (flag string, sign func(text string) []byte) {
	t.Helper()
	dir := t.TempDir()
	run := func(dir string, env []string, name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %q: %v\n%s", name, args, err, out)
		}
	}
	read := func(name string) []byte {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	public := filepath.Join("internal", "tools", "release.pub")
	if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(public)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, public), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	signer := filepath.Join(dir, "sign.exe")
	run("", nil, "go", "build", "-o", signer, "../../internal/sign")
	run(dir, nil, signer, "new", "test.key")
	flag = "-X github.com/ikerbrandao/Apolo/internal/tools.onlyKey=" + strings.TrimSpace(string(read(public)))
	run("", nil, "go", "build", "-ldflags", flag, "-o", signer, "../../internal/sign")
	return flag, func(text string) []byte {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "sums"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		run(dir, []string{"APOLO_SIGNING_KEY=" + string(read("test.key"))}, signer, "sums")
		return read("sums.sig")
	}
}

// TestUpdate lets an old version replace itself with a new one and goes on
// with it in the same window.
func TestUpdate(t *testing.T) {
	key, sign := newKey(t)
	name, data := pack(t, build(t, "v1.0.1", key))
	sums := fmt.Sprintf("%x  %s\n", sha256.Sum256(data), "file")
	signature := sign(sums)
	mux := http.NewServeMux()
	site := httptest.NewServer(mux)
	defer site.Close()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v1.0.1","body":"### Novidades\n\n- Uma novidade de teste",
"assets":[{"name":%q,"browser_download_url":"%s/file"},{"name":"checksums.txt","browser_download_url":"%s/sums"},
{"name":"checksums.txt.sig","browser_download_url":"%s/sums.sig"}]}`, name, site.URL, site.URL, site.URL)
	})
	var damaged, forged atomic.Bool
	damaged.Store(true)
	mux.HandleFunc("/file", func(w http.ResponseWriter, _ *http.Request) {
		if damaged.Load() {
			_, _ = w.Write(data[1:])
			return
		}
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/sums", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, sums)
	})
	mux.HandleFunc("/sums.sig", func(w http.ResponseWriter, _ *http.Request) {
		if forged.Load() {
			fmt.Fprintln(w, base64.StdEncoding.EncodeToString(make([]byte, 64)))
			return
		}
		_, _ = w.Write(signature)
	})

	bin := build(t, "v1.0.0", key)
	version := func(want string) {
		t.Helper()
		if out, err := exec.Command(bin, "--version").Output(); err != nil || strings.TrimSpace(string(out)) != "Apolo "+want {
			t.Errorf("expected %s, got %s (%v)", want, out, err)
		}
	}

	w := open(t, bin, t.TempDir(), "APOLO_RELEASE="+site.URL+"/latest")
	w.see("Atualização disponível", 20*time.Second)
	w.mouse("Atualização disponível", 0)
	w.see("Uma novidade de teste", 5*time.Second)
	w.send("\x1b") // not now
	w.see("Cole aqui o link", 5*time.Second)
	w.command("/atualizar")
	w.see("Uma novidade de teste", 20*time.Second)
	w.send("\r")
	w.see("Não foi possível atualizar", 20*time.Second)
	version("v1.0.0") // a damaged download changes nothing

	// Neither does one that somebody else has made.
	damaged.Store(false)
	forged.Store(true)
	w.send("\r")
	w.see("not signed by the makers", 20*time.Second)
	version("v1.0.0")

	forged.Store(false)
	w.send("\r")
	w.see("atualizado para v1.0.1", 30*time.Second)
	t.Logf("after the update:\n%s", w.text())
	version("v1.0.1")

	// The new version has to be in control of the keyboard and the window.
	w.send("isto não é um link")
	w.see("não é um link", 5*time.Second)
	time.Sleep(300 * time.Millisecond) // or enter would be taken for a part of pasted text
	w.send("\r")
	w.see("Isso não parece um link", 5*time.Second)
	w.send("\x1b")
	w.see("Cole aqui o link", 5*time.Second)
	w.command("/atualizar")
	w.see("O Apolo está atualizado", 20*time.Second)
	w.see("Uma novidade de teste", 5*time.Second)
	w.send("\x1b")
	w.see("Cole aqui o link", 5*time.Second)
	w.leave()
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(bin), ".new-*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}
