package engine

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
)

// Engine runs yt-dlp.
type Engine struct {
	YtDlp  string // path to the executable
	FFmpeg string // folder or executable, empty to search PATH
	JS     string // JavaScript runtime as "name:path", empty for the default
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
	out, err := run(e.command(ctx, "--version"))
	return strings.TrimSpace(string(out)), err
}

// run executes a command to the end and explains its failure.
func run(cmd *exec.Cmd) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	wait, err := start(cmd)
	if err != nil {
		return nil, &Problem{Unknown, err.Error()}
	}
	if err := wait(); err != nil {
		if stderr.Len() == 0 {
			return nil, &Problem{Unknown, err.Error()}
		}
		return nil, diagnose(stderr.String())
	}
	return stdout.Bytes(), nil
}
