//go:build e2e

package e2e

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/xpty"
)

// build compiles Apolo as if it were the given release.
func build(t *testing.T, version string, flags ...string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "apolo")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-ldflags", strings.Join(append(flags, "-X main.version="+version), " "), "-o", bin, "../../cmd/apolo").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

// window is a terminal with Apolo in it.
type window struct {
	*testing.T
	pty    xpty.Pty
	screen *cvt.SafeEmulator
	cmd    *exec.Cmd
}

// open starts a program with a fresh configuration that saves songs to music
// and videos to a folder next to it. What is extra goes to the environment, or
// to the command line if it starts with a dash.
func open(t *testing.T, bin, music string, extra ...string) *window {
	t.Helper()
	var args, env []string
	for _, s := range extra {
		if strings.HasPrefix(s, "-") {
			args = append(args, s)
		} else {
			env = append(env, s)
		}
	}
	conf := t.TempDir()
	path := eng.FFmpeg + string(os.PathListSeparator) + os.Getenv("PATH")
	if _, js, _ := strings.Cut(eng.JS, ":"); js != "" {
		path = filepath.Dir(js) + string(os.PathListSeparator) + path
	}
	settings, _ := json.Marshal(map[string]any{"audio": "mp3", "folder": music, "video_folder": filepath.Join(filepath.Dir(music), "Meus vídeos"), "tools_checked": time.Now()})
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
	w := &window{T: t, pty: pty, screen: cvt.NewSafeEmulator(cols, rows), cmd: exec.Command(bin, args...)}
	w.cmd.Env = append(append(os.Environ(),
		"APOLO_LANG=pt", "TERM=xterm-256color", "COLORTERM=truecolor",
		"APOLO_YTDLP="+eng.YtDlp, "PATH="+path,
		"APPDATA="+conf, "XDG_CONFIG_HOME="+conf, "HOME="+conf,
	), env...)
	if err := pty.Start(w.cmd); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = w.cmd.Process.Kill()
		pty.Close()
	})
	go func() { _, _ = io.Copy(w.screen, pty) }()
	go func() { _, _ = io.Copy(pty, w.screen) }() // answers to terminal queries
	return w
}

// text is what is on screen, without the colors.
func (w *window) text() string { return ansi.Strip(w.screen.Render()) }

// see waits for a text.
func (w *window) see(text string, within time.Duration) {
	w.Helper()
	for end := time.Now().Add(within); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if strings.Contains(w.text(), text) {
			return
		}
	}
	w.Fatalf("%q never showed up. The screen:\n%s", text, w.text())
}

func (w *window) send(s string) {
	if _, err := w.pty.Write([]byte(s)); err != nil {
		w.Fatal(err)
	}
}

// mouse presses the left button on a text, drags it some cells and lets go.
func (w *window) mouse(text string, drag int) {
	w.Helper()
	for y, line := range strings.Split(w.text(), "\n") {
		if before, _, ok := strings.Cut(line, text); ok {
			x := utf8.RuneCountInString(before) + 1
			w.send(fmt.Sprintf("\x1b[<0;%d;%dM", x, y+1))
			if drag > 0 {
				w.send(fmt.Sprintf("\x1b[<32;%d;%dM", x+drag, y+1))
			}
			w.send(fmt.Sprintf("\x1b[<0;%d;%dm", x+drag, y+1))
			return
		}
	}
	w.Fatalf("%q is not on screen:\n%s", text, w.text())
}

// paste puts a link into the text box and looks for it.
func (w *window) paste(link string) {
	w.Helper()
	w.send("\x1b[200~" + link + "\x1b[201~")
	w.see("Procurar", 5*time.Second)
	w.send("\r")
}

// command types a command and runs it.
func (w *window) command(name string) {
	w.Helper()
	w.send(name)
	w.see("› "+name, 5*time.Second)
	time.Sleep(300 * time.Millisecond) // or enter would be taken for a part of pasted text
	w.send("\r")
}

// leave presses esc and says yes, which has to end the program.
func (w *window) leave() {
	w.Helper()
	w.send("\x1b")
	w.see("Sair do Apolo?", 5*time.Second)
	w.send("\r")
	w.ends()
}

// ends waits until the program is over, which should happen without an error.
func (w *window) ends() {
	w.Helper()
	ended := make(chan error, 1)
	go func() { ended <- xpty.WaitProcess(w.Context(), w.cmd) }()
	select {
	case err := <-ended:
		if err != nil {
			w.Errorf("Apolo ended with %v", err)
		}
	case <-time.After(10 * time.Second):
		w.Errorf("Apolo did not close. The screen:\n%s", w.text())
	}
}

// TestInstalling runs the command of the README in a new PowerShell window and
// then types apolo. It changes the PATH of the user, so only the computers of
// the continuous integration do it.
func TestInstalling(t *testing.T) {
	if runtime.GOOS != "windows" || os.Getenv("CI") == "" {
		t.Skip("this would install Apolo here")
	}
	site := t.TempDir()
	run := func(name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = site
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
	}
	bin, err := os.ReadFile(build(t, "v9.9.9"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(site, "apolo.exe"), bin, 0o755); err != nil {
		t.Fatal(err)
	}
	run("powershell", "-NoProfile", "-Command", "Compress-Archive apolo.exe apolo-windows-amd64.zip")
	zip, err := os.ReadFile(filepath.Join(site, "apolo-windows-amd64.zip"))
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("../../install.ps1")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"checksums.txt": fmt.Appendf(nil, "%x  apolo-windows-amd64.zip\n", sha256.Sum256(zip)), "install.ps1": script} {
		if err := os.WriteFile(filepath.Join(site, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.FileServer(http.Dir(site)))
	defer server.Close()

	// Nothing that is on this computer already may help.
	w := open(t, "powershell", t.TempDir(), "-NoProfile", "-NoLogo",
		"APOLO_MIRROR="+server.URL, "APOLO_YTDLP=", "LOCALAPPDATA="+t.TempDir(), "PATH="+os.Getenv("PATH"))
	w.see("PS ", 30*time.Second)
	w.send("irm " + server.URL + "/install.ps1 | iex\r")
	w.see(" MB de ", 60*time.Second)
	t.Logf("on the way:\n%s", w.text())
	w.see("Type: apolo", 3*time.Minute)
	t.Logf("the end:\n%s", w.text())
	if s := w.text(); !strings.Contains(s, "100%") || !strings.Contains(s, "Downloading Apolo...") {
		t.Error("the bar should stay below the first line of the installer")
	}
	w.send("apolo\r")
	w.see("Cole aqui o link", 10*time.Second)
	w.see("v9.9.9", 5*time.Second)
	time.Sleep(time.Second)
	if s := w.text(); strings.Contains(s, "%") {
		t.Errorf("Apolo still has something to download:\n%s", s)
	}
	w.send("\x1b")
	w.see("Sair do Apolo?", 5*time.Second)
	w.send("\r")
	w.see("PS ", 10*time.Second)
	w.send("exit\r")
	w.ends()
}

// TestCommands changes the language with the keyboard and opens Apolo again.
func TestCommands(t *testing.T) {
	bin, conf := build(t, ""), t.TempDir()
	home := []string{"APPDATA=" + conf, "XDG_CONFIG_HOME=" + conf, "HOME=" + conf}
	w := open(t, bin, t.TempDir(), home...)
	w.see("Cole aqui o link", 20*time.Second)
	w.command("/ajuda")
	w.see("procura versão nova", 5*time.Second)
	w.send("\r")
	w.see("Pasta das músicas", 5*time.Second)
	w.mouse("English", 0)
	w.see("Folder for songs", 5*time.Second)
	w.send("\x1b")
	w.see("Paste the link", 5*time.Second)
	w.send("\x1b")
	w.see("Close Apolo?", 5*time.Second)
	w.send("\r")
	w.ends()

	w = open(t, bin, t.TempDir(), home...)
	w.see("Paste the link", 20*time.Second)
}

// TestInATerminal does what a person does: open Apolo, paste a link, press
// enter and look for the file.
func TestInATerminal(t *testing.T) {
	music := filepath.Join(t.TempDir(), "Minhas músicas")
	w := open(t, build(t, ""), music)
	w.see("Cole aqui o link", 20*time.Second)
	w.send("abcd")
	w.see("abcd", 5*time.Second)
	w.mouse("bcd", 2)
	time.Sleep(300 * time.Millisecond)
	w.send("X")
	w.see("aXd", 5*time.Second)
	site := serve(t)
	link := site + "/song"
	w.paste(link)
	w.see("Baixar música", 60*time.Second)
	w.mouse("FLAC", 0)
	w.see("Para editar", 5*time.Second)
	w.mouse("MP3", 0)
	w.see("320 kbps", 5*time.Second)
	t.Logf("options:\n%s", w.text())
	w.mouse("Baixar música", 0)
	w.see("Pronto", 90*time.Second)
	t.Logf("done:\n%s", w.text())

	found, _ := filepath.Glob(filepath.Join(music, "*.mp3"))
	if len(found) != 1 {
		t.Fatalf("expected one song in %s, found %v", music, found)
	}

	// The same link once more.
	w.send("\r")
	w.see("Cole aqui o link", 5*time.Second)
	w.paste(link)
	w.see("Já está nesta pasta", 60*time.Second)
	before, _ := os.Stat(found[0])
	w.mouse("Baixar de novo", 0)
	w.see("Pronto", 90*time.Second)
	if after, err := os.Stat(found[0]); err != nil || !after.ModTime().After(before.ModTime()) {
		t.Errorf("the file was not replaced: %v", err)
	}
	if again, _ := filepath.Glob(filepath.Join(music, "*")); len(again) != 1 {
		t.Errorf("there should still be one song: %v", again)
	}

	// Videos have a folder of their own.
	w.send("\r")
	w.see("Cole aqui o link", 5*time.Second)
	w.paste(site + "/files/clip.mp4")
	w.see("Baixar música", 60*time.Second)
	w.mouse("Vídeo", 0)
	w.see("Meus vídeos", 5*time.Second)
	w.mouse("Baixar vídeo", 0)
	w.see("Pronto", 90*time.Second)
	if films, _ := filepath.Glob(filepath.Join(filepath.Dir(music), "Meus vídeos", "*.mp4")); len(films) != 1 {
		t.Errorf("expected one video, found %v", films)
	}
	w.send("\x1b") // to the first screen, and only then out of Apolo
	w.see("Cole aqui o link", 5*time.Second)
	w.leave()
}
