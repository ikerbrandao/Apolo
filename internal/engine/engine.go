package engine

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// Engine runs yt-dlp.
type Engine struct {
	YtDlp  string // path to the executable
	FFmpeg string // folder or executable, empty to search PATH
	JS     string // JavaScript runtime as "name:path", empty for the default

	jar      *jar // the login that may be borrowed, nil for none
	signedIn bool // whether it is being used
}

// command prepares a yt-dlp call that dies together with ctx, including every
// process it started.
func (e *Engine) command(ctx context.Context, args ...string) *exec.Cmd {
	base := []string{"--ignore-config", "--encoding", "utf-8", "--color", "never", "--socket-timeout", "20"}
	if e.FFmpeg != "" {
		base = append(base, "--ffmpeg-location", e.FFmpeg)
	}
	if e.JS != "" {
		base = append(base, "--js-runtimes", e.JS)
	}
	cmd := exec.CommandContext(ctx, e.YtDlp, append(base, args...)...)
	cmd.Env = append(os.Environ(), "PYTHONUTF8=1", "PYTHONIOENCODING=utf-8")
	return cmd
}

// Version returns the version of yt-dlp.
func (e *Engine) Version(ctx context.Context) (string, error) {
	out, err := e.run(ctx, "--version")
	return strings.TrimSpace(string(out)), err
}

// run calls yt-dlp, waits for it to end and explains its failure.
func (e *Engine) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := e.command(ctx, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	wait, err := start(cmd)
	if err != nil {
		return nil, &Problem{Unknown, clean(err.Error())}
	}
	if err := wait(); err != nil {
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return nil, &Problem{Slow, "no answer in time"}
		case stderr.Len() == 0:
			return nil, &Problem{Unknown, clean(err.Error())}
		}
		return nil, e.diagnose(stderr.String())
	}
	return stdout.Bytes(), nil
}
