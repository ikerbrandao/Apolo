package tools

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const sum = "a450f28de01bcad49005eb4a1963883e871c19a0a1f642292882e5d079f3482d"

func TestFindSum(t *testing.T) {
	list := strings.Repeat("0", 64) + "  other.zip\n" + sum + " *tool.zip\n"
	if got := findSum(list, "tool.zip"); got != sum {
		t.Errorf("list: got %q", got)
	}
	windows := "\r\nAlgorithm : SHA256\r\nHash      : " + strings.ToUpper(sum) + "\r\nPath      : C:\\a\\tool.zip\r\n"
	if got := findSum(windows, "tool.zip"); got != sum {
		t.Errorf("Get-FileHash: got %q", got)
	}
	if got := findSum(list, "missing.zip"); got != "" {
		t.Errorf("a missing file has no sum, got %q", got)
	}
}

func pack(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, text := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func sumOf(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func serve(t *testing.T, data []byte, sum string) archive {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".zip") {
			_, _ = w.Write(data)
			return
		}
		_, _ = w.Write([]byte(sum + "  tool.zip\n"))
	}))
	t.Cleanup(s.Close)
	return archive{url: s.URL + "/tool.zip", sums: s.URL + "/sums", dest: filepath.Join(t.TempDir(), "tool")}
}

func TestInstall(t *testing.T) {
	data := pack(t, map[string]string{"build/bin/tool.exe": "program", "build/doc/readme.txt": "words"})
	hash := sha256.Sum256(data)
	a := serve(t, data, hex.EncodeToString(hash[:]))
	a.keep = func(name string) string {
		if strings.Contains(name, "/bin/") {
			return filepath.Base(name)
		}
		return ""
	}
	var done, total int64
	m := &meter{report: func(d, n int64) { done, total = d, n }}
	if err := install(t.Context(), m, a); err != nil {
		t.Fatal(err)
	}
	files, _ := os.ReadDir(a.dest)
	if len(files) != 1 || files[0].Name() != "tool.exe" {
		t.Errorf("installed %v", files)
	}
	if done != int64(len(data)) || total != done {
		t.Errorf("reported %d of %d bytes", done, total)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(a.dest), ".new-*")); len(left) > 0 {
		t.Errorf("left behind %v", left)
	}
}

func TestInstallFromSomewhereElse(t *testing.T) {
	data := pack(t, map[string]string{"tool.exe": "program"})
	hash := sha256.Sum256(data)
	good := serve(t, data, hex.EncodeToString(hash[:]))
	broken := serve(t, data, strings.Repeat("0", 64))
	broken.other = &good
	var done, total int64
	if err := install(t.Context(), &meter{report: func(d, n int64) { done, total = d, n }}, broken); err != nil {
		t.Fatal(err)
	}
	if !isFile(filepath.Join(broken.dest, "tool.exe")) {
		t.Error("nothing was installed")
	}
	if done != int64(len(data)) || total != done {
		t.Errorf("reported %d of %d bytes", done, total)
	}
}

func TestDownloadRefusesWrongChecksum(t *testing.T) {
	a := serve(t, pack(t, map[string]string{"tool.exe": "tampered"}), sum)
	m := &meter{}
	err := download(t.Context(), m, a, filepath.Join(t.TempDir(), "x.zip"))
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("got %v", err)
	}
	if m.done.Load() != 0 || m.total.Load() != 0 {
		t.Error("a discarded download still counts as progress")
	}
}

func TestUnzipStaysInside(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "evil.zip")
	if err := os.WriteFile(file, pack(t, map[string]string{"../evil.txt": "x"}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := unzip(file, filepath.Join(dir, "out"), nil); err == nil {
		t.Error("a path outside of the folder was accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "evil.txt")); err == nil {
		t.Error("a file escaped")
	}
}

// link is an entry of an archive that leads somewhere else.
type link struct{ name, to string }

func packLinks(t *testing.T, entries ...link) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "links.zip")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name}
		text := e.to
		if strings.HasPrefix(text, "=") {
			text = text[1:] // a file with this text
		} else {
			h.SetMode(0o777 | os.ModeSymlink)
		}
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestLinksStayInside(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need special rights there")
	}
	outside := t.TempDir()
	for name, entries := range map[string][]link{
		"absolute":      {{"a", outside}, {"a/evil", "=x"}},
		"upwards":       {{"a", "../.."}},
		"in two steps":  {{"d/a", ".."}, {"b", "d/a/.."}},
		"in two halves": {{"d/e/up", "../.."}, {"out", "d/e/up/.."}, {"out/evil", "=x"}},
		"in a circle":   {{"a", "b"}, {"b", "a"}},
	} {
		dir := t.TempDir()
		if err := unzip(packLinks(t, entries...), filepath.Join(dir, "out"), nil); err == nil {
			t.Errorf("%s: it was accepted", name)
		}
		if exists(filepath.Join(outside, "evil")) || exists(filepath.Join(dir, "evil")) {
			t.Errorf("%s: a file escaped", name)
		}
	}
	// Programs for macOS have harmless ones.
	dir := t.TempDir()
	if err := unzip(packLinks(t, link{"lib/v3/python", "=program"}, link{"lib/now", "v3"}, link{"python", "lib/now/python"}, link{"doc", "missing"}), dir, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "python")); string(got) != "program" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestCleanKeepsTheNewestVersion(t *testing.T) {
	b := Box{Dir: t.TempDir()}
	for _, v := range []string{"2026.01.01", "2026.12.12", ".new-1", ".new-2"} {
		if err := os.MkdirAll(filepath.Join(b.Dir, "yt-dlp", v), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(filepath.Join(b.Dir, "yt-dlp", ".new-1"), old, old); err != nil {
		t.Fatal(err)
	}
	b.Clean()
	var names []string
	left, _ := os.ReadDir(filepath.Join(b.Dir, "yt-dlp"))
	for _, e := range left {
		names = append(names, e.Name())
	}
	if got := strings.Join(names, " "); got != ".new-2 2026.12.12" {
		t.Errorf("kept %q", got)
	}
}
