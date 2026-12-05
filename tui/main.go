// dot-tui is the interactive front-end of the dotfiles `dot` CLI.
// It never changes the machine itself: every action runs `bin/dot <command>`.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

// version is set at build time: -ldflags "-X main.version=1.2.0".
var version = "dev"

func main() {
	flow := ""
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install", "migrate", "doctor":
			flow = os.Args[1] // screen to open first (bootstrap uses install/migrate)
		case "--version", "-v", "version":
			fmt.Println(version)
			return
		case "--help", "-h", "help":
			fmt.Println("dot-tui: interactive front-end for the dotfiles `dot` CLI.\nUsage: dot-tui [install|migrate|doctor]  (or just `dot`)")
			return
		}
	}
	eng := newEngine()
	if _, err := os.Stat(eng.dot()); err != nil {
		fmt.Fprintf(os.Stderr, "dot-tui: %s not found (set DOTFILES_PATH)\n", eng.dot())
		os.Exit(1)
	}
	if _, err := tea.NewProgram(newModel(eng, flow), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "dot-tui:", err)
		os.Exit(1)
	}
}
