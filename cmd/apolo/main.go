// Apolo downloads music from a link, with nothing to configure.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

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
	conf := settings.Load(platform.ConfigFile(), platform.Library(), platform.VideoLibrary())
	tx := i18n.For(conf.Language, platform.Language())
	link := strings.Join(os.Args[1:], " ")
	switch link {
	case "--help", "-h", "help", "/?":
		fmt.Print(tx.Usage)
		return
	case "--version", "-v", "version":
		fmt.Println("Apolo", versionName())
		return
	}
	if conf.Homeless() || platform.ConfigFile() == "" || platform.ToolsDir() == "" {
		fmt.Fprint(os.Stderr, tx.NoHome)
		os.Exit(1)
	}
	o := ui.Options{
		Version:  versionName(),
		Link:     link,
		Text:     tx,
		Settings: conf,
		History:  history.Load(platform.HistoryFile()),
		Box:      tools.Box{Dir: platform.ToolsDir()},
		Plain:    platform.PlainGlyphs(),
		Still:    ui.Motionless(),
	}
	visible := term.IsTerminal(os.Stdout.Fd()) && term.IsTerminal(os.Stdin.Fd())
	switch {
	case link == "--setup":
		install := ui.Install
		if !visible {
			install = func(o ui.Options) error { _, err := o.Box.Setup(context.Background(), nil); return err }
		}
		if err := install(o); err != nil {
			fmt.Fprint(os.Stderr, "\n"+ui.Trouble(tx, err))
			os.Exit(1)
		}
		return
	case strings.HasPrefix(link, "-"):
		fmt.Fprint(os.Stderr, tx.Usage)
		os.Exit(2)
	case !visible:
		fmt.Fprint(os.Stderr, tx.Usage)
		os.Exit(1)
	}

	app := ui.New(o)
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
