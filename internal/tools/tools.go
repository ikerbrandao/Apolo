// Package tools finds or installs the programs Apolo is built on: yt-dlp,
// ffmpeg and a JavaScript runtime, which yt-dlp needs for YouTube. Everything
// goes to a private folder and every download is checked against the SHA-256
// sum published by its authors.
package tools

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

// ErrNoFFmpeg means that ffmpeg has to be installed by hand on this system.
var ErrNoFFmpeg = errors.New("ffmpeg not found")

// Box is the folder that holds the programs.
type Box struct{ Dir string }

// Find returns an engine if everything is already in place.
func (b Box) Find() (*engine.Engine, bool) {
	e := &engine.Engine{YtDlp: b.ytdlp(), FFmpeg: b.ffmpeg(), JS: b.js()}
	return e, e.YtDlp != "" && e.FFmpeg != "" && e.JS != ""
}

// Progress reports how many bytes have arrived. Total grows while the sizes
// of the downloads become known.
type Progress func(done, total int64)

// Setup installs whatever is missing.
func (b Box) Setup(ctx context.Context, report Progress) (*engine.Engine, error) {
	var jobs []func(context.Context, *meter) error
	if b.ytdlp() == "" {
		jobs = append(jobs, b.installYtDlp)
	}
	if b.js() == "" {
		jobs = append(jobs, b.installDeno)
	}
	if b.ffmpeg() == "" {
		if runtime.GOOS != "windows" {
			return nil, ErrNoFFmpeg
		}
		jobs = append(jobs, b.installFFmpeg)
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	m := &meter{report: report}
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Go(func() {
			if err := job(ctx, m); err != nil {
				cancel(err)
			}
		})
	}
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	e, ok := b.Find()
	if !ok {
		return nil, errors.New("the tools were installed but cannot be found in " + b.Dir)
	}
	return e, nil
}

// Warm starts every program once. Windows examines a program the first time it
// runs, which can take seconds, and the first song should not have to wait.
func Warm(ctx context.Context, e *engine.Engine) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	_, js, _ := strings.Cut(e.JS, ":")
	var wg sync.WaitGroup
	wg.Go(func() { _, _ = e.Version(ctx) })
	wg.Go(func() { _ = exec.CommandContext(ctx, filepath.Join(e.FFmpeg, exe("ffmpeg")), "-version").Run() })
	wg.Go(func() { _ = exec.CommandContext(ctx, filepath.Join(e.FFmpeg, exe("ffprobe")), "-version").Run() })
	wg.Go(func() { _ = exec.CommandContext(ctx, js, "--version").Run() })
	wg.Wait()
}

// Refresh installs a newer yt-dlp when there is one. YouTube changes often,
// and an old yt-dlp is the most common reason for failed downloads.
func (b Box) Refresh(ctx context.Context) (*engine.Engine, error) {
	if os.Getenv("APOLO_YTDLP") != "" {
		return nil, nil
	}
	latest, err := latestTag(ctx, "yt-dlp/yt-dlp")
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(b.Dir, "yt-dlp", latest)); err == nil {
		return nil, nil
	}
	if err := b.installYtDlp(ctx, &meter{}); err != nil {
		return nil, err
	}
	e, ok := b.Find()
	if !ok {
		return nil, nil
	}
	return e, nil
}

// Every version of yt-dlp has a folder of its own. That way an update never
// touches files that are in use.
func (b Box) versions() []string {
	entries, _ := os.ReadDir(filepath.Join(b.Dir, "yt-dlp"))
	var v []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			v = append(v, e.Name())
		}
	}
	slices.Sort(v) // versions are dates
	return v
}

func (b Box) ytdlp() string {
	if p := os.Getenv("APOLO_YTDLP"); p != "" {
		return p
	}
	for _, v := range slices.Backward(b.versions()) {
		dir := filepath.Join(b.Dir, "yt-dlp", v)
		found, _ := filepath.Glob(filepath.Join(dir, "yt-dlp*"))
		for _, f := range found {
			if st, err := os.Stat(f); err == nil && st.Mode().IsRegular() {
				return f
			}
		}
	}
	return ""
}

func (b Box) ffmpeg() string {
	dir := filepath.Join(b.Dir, "ffmpeg")
	if isFile(filepath.Join(dir, exe("ffmpeg"))) && isFile(filepath.Join(dir, exe("ffprobe"))) {
		return dir
	}
	f, err := exec.LookPath("ffmpeg")
	if err != nil {
		return ""
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return ""
	}
	return filepath.Dir(f)
}

// js prefers our own Deno, then a recent enough Deno or Node.js on PATH.
func (b Box) js() string {
	if own := filepath.Join(b.Dir, "deno", exe("deno")); isFile(own) {
		return "deno:" + own
	}
	for _, r := range []struct {
		name         string
		major, minor int
	}{{"deno", 2, 3}, {"node", 22, 0}} {
		if p, err := exec.LookPath(r.name); err == nil && atLeast(p, r.major, r.minor) {
			return r.name + ":" + p
		}
	}
	return ""
}

var reVersion = regexp.MustCompile(`(\d+)\.(\d+)`)

func atLeast(path string, major, minor int) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	v := reVersion.FindSubmatch(out)
	if err != nil || v == nil {
		return false
	}
	a, _ := strconv.Atoi(string(v[1]))
	c, _ := strconv.Atoi(string(v[2]))
	return a > major || a == major && c >= minor
}

func (b Box) installYtDlp(ctx context.Context, m *meter) error {
	asset, ok := map[string]string{
		"windows/amd64": "yt-dlp_win.zip",
		"windows/arm64": "yt-dlp_win_arm64.zip",
		"linux/amd64":   "yt-dlp_linux.zip",
		"linux/arm64":   "yt-dlp_linux_aarch64.zip",
		"darwin/amd64":  "yt-dlp_macos.zip",
		"darwin/arm64":  "yt-dlp_macos.zip",
	}[platform]
	if !ok {
		return unsupported("yt-dlp")
	}
	tag, err := latestTag(ctx, "yt-dlp/yt-dlp")
	if err != nil {
		return err
	}
	base := "https://github.com/yt-dlp/yt-dlp/releases/download/" + tag + "/"
	return install(ctx, m, archive{
		url: base + asset, sums: base + "SHA2-256SUMS",
		dest: filepath.Join(b.Dir, "yt-dlp", tag),
	})
}

// Clean removes old versions of yt-dlp and unfinished downloads. Call it when
// nothing is running yet.
func (b Box) Clean() {
	versions := b.versions()
	var junk []string
	if len(versions) > 1 {
		for _, v := range versions[:len(versions)-1] {
			junk = append(junk, filepath.Join(b.Dir, "yt-dlp", v))
		}
	}
	for _, pattern := range []string{".new-*", filepath.Join("yt-dlp", ".new-*"), filepath.Join("yt-dlp", ".old-*")} {
		found, _ := filepath.Glob(filepath.Join(b.Dir, pattern))
		for _, f := range found {
			// Another Apolo may be in the middle of a download.
			if st, err := os.Stat(f); err == nil && time.Since(st.ModTime()) > time.Hour {
				_ = os.RemoveAll(f)
			}
		}
	}
	for _, dir := range junk {
		// Renaming fails on Windows while another Apolo is using the
		// folder, and then it has to stay in one piece.
		old := filepath.Join(filepath.Dir(dir), ".old-"+filepath.Base(dir))
		if os.Rename(dir, old) == nil {
			_ = os.RemoveAll(old)
		}
	}
}

func (b Box) installDeno(ctx context.Context, m *meter) error {
	target, ok := map[string]string{
		"windows/amd64": "x86_64-pc-windows-msvc",
		"windows/arm64": "aarch64-pc-windows-msvc",
		"linux/amd64":   "x86_64-unknown-linux-gnu",
		"linux/arm64":   "aarch64-unknown-linux-gnu",
		"darwin/amd64":  "x86_64-apple-darwin",
		"darwin/arm64":  "aarch64-apple-darwin",
	}[platform]
	if !ok {
		return unsupported("Deno")
	}
	tag, err := latestTag(ctx, "denoland/deno")
	if err != nil {
		return err
	}
	url := "https://github.com/denoland/deno/releases/download/" + tag + "/deno-" + target + ".zip"
	return install(ctx, m, archive{url: url, sums: url + ".sha256sum", dest: filepath.Join(b.Dir, "deno")})
}

func (b Box) installFFmpeg(ctx context.Context, m *meter) error {
	asset, ok := map[string]string{
		"windows/amd64": "ffmpeg-master-latest-win64-gpl-shared.zip",
		"windows/arm64": "ffmpeg-master-latest-winarm64-gpl-shared.zip",
	}[platform]
	if !ok {
		return unsupported("ffmpeg")
	}
	from := func(maker string) archive {
		base := "https://github.com/" + maker + "/FFmpeg-Builds/releases/download/latest/"
		return archive{url: base + asset, sums: base + "checksums.sha256"}
	}
	// Both replace their files once a day, at different times. For some minutes
	// they are missing then, or do not match the checksums.
	first, second := from("yt-dlp"), from("BtbN")
	return install(ctx, m, archive{
		url: first.url, sums: first.sums, other: &second,
		dest: filepath.Join(b.Dir, "ffmpeg"),
		// Only the programs matter, not the headers, docs or the player.
		keep: func(name string) string {
			dir, file := filepath.Split(filepath.FromSlash(name))
			if filepath.Base(dir) != "bin" || file == "ffplay.exe" {
				return ""
			}
			return file
		},
	})
}

const platform = runtime.GOOS + "/" + runtime.GOARCH

func unsupported(what string) error {
	return errors.New("there is no " + what + " for " + platform)
}

func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

// meter adds up the progress of downloads that run side by side.
type meter struct {
	report      Progress
	done, total atomic.Int64
}

func (m *meter) add(done, total int64) {
	d, t := m.done.Add(done), m.total.Add(total)
	if m.report != nil {
		m.report(d, t)
	}
}
