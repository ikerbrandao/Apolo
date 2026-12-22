//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"charm.land/cvt"
	"github.com/charmbracelet/x/xpty"
)

// TestInATerminal does what a person does: open Apolo, paste a link, press
// enter and look for the file.
func TestInATerminal(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "apolo")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/apolo").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	music, conf := filepath.Join(t.TempDir(), "Minhas músicas"), t.TempDir()
	env := append(os.Environ(),
		"APOLO_LANG=pt", "TERM=xterm-256color", "COLORTERM=truecolor",
		"APOLO_YTDLP="+eng.YtDlp, "PATH="+eng.FFmpeg+string(os.PathListSeparator)+os.Getenv("PATH"),
		"APPDATA="+conf, "XDG_CONFIG_HOME="+conf, "HOME="+conf,
	)
	if _, js, _ := strings.Cut(eng.JS, ":"); js != "" {
		env = append(env, "PATH="+filepath.Dir(js)+string(os.PathListSeparator)+eng.FFmpeg+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	settings, _ := json.Marshal(map[string]any{"audio": "mp3", "folder": music, "tools_checked": time.Now()})
	config := filepath.Join(conf, "Apolo", "config.json")
	if runtime.GOOS == "darwin" {
		config = filepath.Join(conf, "Library", "Application Support", "Apolo", "config.json")
	}
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, settings, 0o644); err != nil {
		t.Fatal(err)
	}

	const cols, rows = 120, 30
	pty, err := xpty.NewPty(cols, rows)
	if err != nil {
		t.Fatal(err)
	}
	defer pty.Close()
	screen := cvt.NewSafeEmulator(cols, rows)
	cmd := exec.Command(bin)
	cmd.Env = env
	if err := pty.Start(cmd); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill() }()
	go func() { _, _ = io.Copy(screen, pty) }()
	go func() { _, _ = io.Copy(pty, screen) }() // answers to terminal queries

	see := func(text string, within time.Duration) {
		t.Helper()
		for end := time.Now().Add(within); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			if strings.Contains(screen.String(), text) {
				return
			}
		}
		t.Fatalf("%q never showed up. The screen:\n%s", text, screen.String())
	}
	send := func(s string) {
		if _, err := pty.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}

	// mouse presses the left button on a text, drags it some cells and lets go.
	mouse := func(text string, drag int) {
		t.Helper()
		for y, line := range strings.Split(screen.String(), "\n") {
			if before, _, ok := strings.Cut(line, text); ok {
				x := utf8.RuneCountInString(before) + 1
				send(fmt.Sprintf("\x1b[<0;%d;%dM", x, y+1))
				if drag > 0 {
					send(fmt.Sprintf("\x1b[<32;%d;%dM", x+drag, y+1))
				}
				send(fmt.Sprintf("\x1b[<0;%d;%dm", x+drag, y+1))
				return
			}
		}
		t.Fatalf("%q is not on screen:\n%s", text, screen.String())
	}

	see("Cole aqui o link", 20*time.Second)
	send("abcd")
	see("abcd", 5*time.Second)
	mouse("bcd", 2)
	time.Sleep(300 * time.Millisecond)
	send("X")
	see("aXd", 5*time.Second)
	send("\x1b[200~" + serve(t) + "/song\x1b[201~")
	see("Baixar música", 60*time.Second)
	mouse("FLAC", 0)
	see("Para editar", 5*time.Second)
	mouse("MP3", 0)
	see("320 kbps", 5*time.Second)
	t.Logf("options:\n%s", screen.String())
	mouse("Baixar música", 0)
	see("Pronto", 90*time.Second)
	t.Logf("done:\n%s", screen.String())

	found, _ := filepath.Glob(filepath.Join(music, "*.mp3"))
	if len(found) != 1 {
		t.Fatalf("expected one song in %s, found %v", music, found)
	}
	send("\x1b")
	ended := make(chan error, 1)
	go func() { ended <- xpty.WaitProcess(t.Context(), cmd) }()
	select {
	case err := <-ended:
		if err != nil {
			t.Errorf("Apolo ended with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Error("esc did not close Apolo")
	}
}
