//go:build e2e

package e2e

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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

// TestUpdate lets an old version replace itself with a new one and goes on
// with it in the same window.
func TestUpdate(t *testing.T) {
	name, data := pack(t, build(t, "v1.0.1"))
	mux := http.NewServeMux()
	site := httptest.NewServer(mux)
	defer site.Close()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v1.0.1","immutable":true,"body":"### Novidades\n\n- Uma novidade de teste",
"assets":[{"name":%q,"browser_download_url":"%s/file"},{"name":"checksums.txt","browser_download_url":"%s/sums"}]}`, name, site.URL, site.URL)
	})
	damaged := true
	mux.HandleFunc("/file", func(w http.ResponseWriter, _ *http.Request) {
		if damaged {
			_, _ = w.Write(data[1:])
			return
		}
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/sums", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%x  %s\n", sha256.Sum256(data), "file")
	})

	bin := build(t, "v1.0.0")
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

	damaged = false
	w.send("\r")
	w.see("Cole aqui o link", 30*time.Second)
	w.see("v1.0.1", 5*time.Second)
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
