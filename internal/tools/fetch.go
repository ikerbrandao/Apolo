package tools

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// client gives up on servers that stop answering but not on slow downloads.
var client = func() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 30 * time.Second
	return &http.Client{Transport: t}
}()

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Apolo")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	return res, nil
}

// latestTag asks GitHub for the newest release. It reads the redirect of the
// web page because the API allows only a few calls per hour.
func latestTag(ctx context.Context, repo string) (string, error) {
	res, err := get(ctx, "https://github.com/"+repo+"/releases/latest")
	if err != nil {
		return "", err
	}
	res.Body.Close()
	dir, tag := path.Split(res.Request.URL.Path)
	if !strings.HasSuffix(dir, "/releases/tag/") || !reTag.MatchString(tag) {
		return "", fmt.Errorf("no release found for %s", repo)
	}
	return tag, nil
}

var reTag = regexp.MustCompile(`^v?\d[\w.-]*$`)

type archive struct {
	url, sums string
	signature string   // of the checksums, for what comes from us
	other     *archive // where else to get it when that fails
	dest      string
	keep      func(name string) string // maps names inside the zip, "" to skip
	check     func(dir string) error   // looks at the files before they are put in place
}

// install downloads, verifies and unpacks an archive. The destination only
// appears once everything went well.
func install(ctx context.Context, m *meter, a archive) error {
	parent := filepath.Dir(a.dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(parent, ".new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	file := filepath.Join(work, "download.zip")
	for try := 1; ; try++ {
		from := a
		if try%2 == 0 && a.other != nil {
			from = *a.other
		}
		if err = download(ctx, m, from, file); err == nil {
			break
		}
		if try == 3 || ctx.Err() != nil {
			return err
		}
		time.Sleep(time.Duration(try) * time.Second)
	}
	out := filepath.Join(work, "out")
	if err := unzip(file, out, a.keep); err != nil {
		return err
	}
	if a.check != nil {
		if err := a.check(out); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(a.dest); err != nil {
		return err
	}
	return settle(out, a.dest)
}

// settle renames a folder with new programs. On Windows the virus scanner may
// still be looking at them, and lets go after a moment.
func settle(from, to string) error {
	for try := 1; ; try++ {
		err := os.Rename(from, to)
		if err == nil || try == 10 {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func download(ctx context.Context, m *meter, a archive, file string) error {
	want, err := expected(ctx, a)
	if err != nil {
		return err
	}
	res, err := get(ctx, a.url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()

	size := max(res.ContentLength, 0)
	m.add(0, size)
	sum := sha256.New()
	c := &counter{m: m}
	if _, err := io.Copy(io.MultiWriter(f, sum, c), res.Body); err != nil {
		m.add(-c.n, -size)
		return err
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != want {
		m.add(-c.n, -size)
		return fmt.Errorf("%s: wrong checksum, the download was discarded", path.Base(a.url))
	}
	return f.Close()
}

type counter struct {
	m *meter
	n int64
}

func (c *counter) Write(p []byte) (int, error) {
	c.n += int64(len(p))
	c.m.add(int64(len(p)), 0)
	return len(p), nil
}

// expected downloads the published checksum of an archive.
func expected(ctx context.Context, a archive) (string, error) {
	text, err := read(ctx, a.sums)
	if err != nil {
		return "", err
	}
	if a.signature != "" {
		signature, err := read(ctx, a.signature)
		if err != nil {
			return "", err
		}
		if !Trusts(text, signature) {
			return "", errUnsigned
		}
	}
	if sum := findSum(string(text), path.Base(a.url)); sum != "" {
		return sum, nil
	}
	return "", fmt.Errorf("no checksum published for %s", path.Base(a.url))
}

// read downloads a short text.
func read(ctx context.Context, url string) ([]byte, error) {
	res, err := get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(io.LimitReader(res.Body, 1<<20))
}

var reSum = regexp.MustCompile(`(?i)\b[0-9a-f]{64}\b`)

// findSum reads both "sum  file" lists and the output of PowerShell's
// Get-FileHash, which holds a single sum.
func findSum(text, file string) string {
	for line := range strings.Lines(text) {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == file && reSum.MatchString(f[0]) {
			return strings.ToLower(f[0])
		}
	}
	if all := reSum.FindAllString(text, -1); len(all) == 1 && strings.Contains(text, file) {
		return strings.ToLower(all[0])
	}
	return ""
}

// unzip unpacks an archive into a new folder. Nothing in it can get out of there,
// whatever its names and links say.
func unzip(file, dest string, keep func(string) string) error {
	z, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer z.Close()
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	var links []string
	for _, f := range z.File {
		name := f.Name
		if keep != nil {
			name = keep(name)
		}
		if name == "" || strings.HasSuffix(f.Name, "/") {
			continue
		}
		name = filepath.FromSlash(name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("%s: unsafe path in archive", name)
		}
		if err := extract(f, root, name); err != nil {
			return err
		}
		if f.Mode()&os.ModeSymlink != 0 {
			links = append(links, name)
		}
	}
	// One link can lead through another, so they are followed once all of them
	// are there. Some lead nowhere, which does no harm.
	for _, name := range links {
		if _, err := root.Stat(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s: unsafe link in archive: %w", name, err)
		}
	}
	return nil
}

func extract(f *zip.File, root *os.Root, to string) error {
	if err := root.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	if f.Mode()&os.ModeSymlink != 0 {
		target, err := io.ReadAll(io.LimitReader(in, 4096))
		if err != nil {
			return err
		}
		link := filepath.FromSlash(string(target))
		if filepath.IsAbs(link) || strings.HasPrefix(string(target), "/") || !filepath.IsLocal(filepath.Join(filepath.Dir(to), link)) {
			return fmt.Errorf("%s: unsafe link in archive", f.Name)
		}
		return root.Symlink(string(target), to)
	}
	// Some archives do not record permissions, and all of these are programs
	// or their libraries.
	out, err := root.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
