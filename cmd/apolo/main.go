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
	setup := link == "--setup"
	if setup {
		link = ""
	}
	if strings.HasPrefix(link, "-") {
		fmt.Fprint(os.Stderr, tx.Usage)
		os.Exit(2)
	}
	box := tools.Box{Dir: platform.ToolsDir()}
	if !term.IsTerminal(os.Stdout.Fd()) || !term.IsTerminal(os.Stdin.Fd()) {
		if !setup {
			fmt.Fprint(os.Stderr, tx.Usage)
			os.Exit(1)
		}
		if _, err := box.Setup(context.Background(), nil); err != nil {
			fmt.Fprintf(os.Stderr, "Apolo: %s %s\n%v\n", tx.InstallLater.What, tx.InstallLater.Fix, err)
			os.Exit(1)
		}
		return
	}

	app := ui.New(ui.Options{
		Version:  versionName(),
		Link:     link,
		Text:     tx,
		Settings: settings.Load(platform.ConfigFile(), platform.Library(), platform.VideoLibrary()),
		History:  history.Load(platform.HistoryFile()),
		Box:      box,
		Setup:    setup,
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
	if why := app.Trouble(); setup && why != "" {
		fmt.Fprint(os.Stderr, "\n"+why)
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
