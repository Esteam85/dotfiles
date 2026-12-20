package main

import (
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// doctorFixes are the remedies offered by the finished doctor run, if any.
func (m *model) doctorFixes() []Fix {
	if m.run == nil || !m.run.done || !m.run.spec.Doctor {
		return nil
	}
	return m.run.log.Fixes()
}

// applyFix runs a doctor remedy, then comes back to the doctor to verify it.
func (m *model) applyFix(f Fix) tea.Cmd {
	args := strings.Fields(f.Command)
	if len(args) >= 2 && args[0] == "dot" {
		switch args[1] {
		case "migrate":
			return m.startMigrate()
		case "update":
			spec := RunSpec{Title: "Actualizando", Args: []string{"update"}, Total: 7, Sudo: true, After: afterDoctor}
			return m.startRun(spec)
		case "link":
			return m.startRun(RunSpec{Title: "Re-enlazando symlinks", Args: []string{"link"}, Total: 1, After: afterDoctor})
		case "install":
			steps := args[2:]
			return m.startRun(RunSpec{
				Title: "Arreglando: " + strings.Join(steps, ", "),
				Args:  args[1:], Total: len(steps), Sudo: true, After: afterDoctor,
			})
		}
		// Anything else that may prompt (secrets: vault password) runs in the terminal.
		m.after = afterDoctor
		return m.runInteractive(args[1:]...)
	}
	// Non-dot remedies (gh auth login, chsh) are interactive by nature.
	m.after = afterDoctor
	script := `printf '$ %s\n' "$0"; sh -c "$0"; printf '\n↩  Enter para volver a dot… '; read -r _`
	return tea.ExecProcess(exec.Command("sh", "-c", ownScreen(script), f.Command), func(error) tea.Msg { return reloadMsg{} })
}

// What to show after a run (or an interactive command) finishes.
type afterRun int

const (
	afterHome afterRun = iota
	afterDoctor
	afterDrift
	afterBackups
	afterMacos
	afterChanges
	afterApps
)

func (m *model) goAfter(a afterRun) tea.Cmd {
	m.run = nil
	switch a {
	case afterDoctor:
		return m.startDoctor()
	case afterDrift:
		return m.openDrift()
	case afterBackups:
		return m.openBackups()
	case afterMacos:
		return m.openMacos()
	case afterChanges:
		return m.openChanges()
	case afterApps:
		return m.openApps()
	default:
		m.screen = screenHome
		return nil
	}
}
