// Apolo downloads music from a link, with nothing to configure.
package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/ikerbrandao/Apolo/internal/engine"
	"github.com/ikerbrandao/Apolo/internal/history"
	"github.com/ikerbrandao/Apolo/internal/i18n"
	"github.com/ikerbrandao/Apolo/internal/platform"
	"github.com/ikerbrandao/Apolo/internal/settings"
	"github.com/ikerbrandao/Apolo/internal/tools"
	"github.com/ikerbrandao/Apolo/internal/ui"
)

// version is set when a release is built.
var version = ""

func main() {
	tx := i18n.For(platform.Language())
	link := strings.Join(os.Args[1:], " ")
	switch link {
	case "--help", "-h", "help", "/?":
		fmt.Print(tx.Usage)
		return
	case "--version", "-v", "version":
		fmt.Println("Apolo", versionName())
		return
	}
	if strings.HasPrefix(link, "-") {
		fmt.Fprint(os.Stderr, tx.Usage)
		os.Exit(2)
	}
	if !term.IsTerminal(os.Stdout.Fd()) || !term.IsTerminal(os.Stdin.Fd()) {
		fmt.Fprint(os.Stderr, tx.Usage)
		os.Exit(1)
	}

	box := tools.Box{Dir: platform.ToolsDir()}
	box.Clean()
	tools.CleanSelf()
	engine.Sweep()
	app := ui.New(ui.Options{
		Version:  versionName(),
		Link:     link,
		Text:     tx,
		Settings: settings.Load(platform.ConfigFile(), platform.Library(), platform.VideoLibrary()),
		History:  history.Load(platform.HistoryFile()),
		Box:      box,
		Plain:    platform.PlainGlyphs(),
		Still:    ui.Motionless(),
	})
	_, err := tea.NewProgram(app).Run()
	app.Close()
	if err == nil && app.Restart {
		var code int
		if code, err = tools.Relaunch(versionName()); err == nil {
			os.Exit(code)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Apolo:", err)
		os.Exit(1)
	}
	fmt.Print(app.Goodbye())
}

func versionName() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
