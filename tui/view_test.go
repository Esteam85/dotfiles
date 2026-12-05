package main

import (
	"errors"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// Renders every screen at a typical and a narrow size. Run with
// `DOT_TUI_SHOW=1 go test -run TestRender -v` to see them.
func TestRenderScreens(t *testing.T) {
	st := parseStatus([]byte("version=1.0.0\nlatest=1.1.0\nprofile=work\nprofile_saved=1\nprofiles=personal work\n" +
		"branch=main\ndirty=2\nsync=diverged\nsteps=xcode brew submodules omz bundle secrets tui link dirs macos apps colima vscode\nmacos=27.0\narch=arm64\n"))
	for _, size := range [][2]int{{110, 40}, {60, 30}} {
		m := newModel(Engine{Path: "/nonexistent", DryRun: true}, "")
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.Update(statusMsg{status: st, fetched: true})
		show(t, "home", m.View())

		m.startInstall()
		m.selected["colima"] = false
		show(t, "steps", m.View())

		m.openProfile(forMigrate)
		show(t, "profile", m.View())

		m.run = &runState{id: 1, spec: RunSpec{Title: "Instalando 3 pasos", Args: []string{"install", "brew", "link", "dirs"}, Total: 3}}
		m.screen = screenRun
		for _, l := range []string{"🚀 dotfiles v1.0.0: brew link dirs", "💪 Homebrew", "✅ Already installed", "💪 Symlinks (profile: work)",
			"   linked  ~/.zshrc", "⚠️  Missing in repo, skipped: x", "💪 Work folders"} {
			m.Update(lineMsg{1, l})
		}
		show(t, "run", m.View())
		m.Update(doneMsg{1, errors.New("exit status 1")})
		show(t, "run-done", m.View())

		m.run = &runState{id: 2, spec: RunSpec{Title: "Doctor", Args: []string{"doctor"}, Doctor: true}}
		for _, l := range []string{"💪 System", "✅ Xcode", "❌ zsh is the login shell", "💪 Repo", "⚠️  v1.1.0 is available"} {
			m.Update(lineMsg{2, l})
		}
		m.Update(doneMsg{2, nil})
		show(t, "doctor", m.View())
	}
}

func show(t *testing.T, name, view string) {
	t.Helper()
	if strings.TrimSpace(view) == "" {
		t.Fatalf("%s: empty view", name)
	}
	if os.Getenv("DOT_TUI_SHOW") != "" {
		t.Logf("\n===== %s =====\n%s", name, view)
	}
}

func TestStartupFlow(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent"}, "migrate")
	m.Update(statusMsg{status: parseStatus([]byte("profile=work\nprofiles=personal work\n"))})
	if m.screen != screenProfile || m.purpose != forMigrate || m.profiles()[m.profCursor] != "work" {
		t.Fatalf("migrate flow: screen=%v purpose=%v", m.screen, m.purpose)
	}
	m = newModel(Engine{Path: "/nonexistent"}, "install")
	m.Update(statusMsg{status: parseStatus([]byte("profile=personal\nprofile_saved=0\nprofiles=personal work\n"))})
	if m.screen != screenProfile || m.purpose != forInstall {
		t.Fatalf("fresh install should ask the profile first")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.screen != screenSteps || m.profile != "personal" || len(m.steps) == 0 {
		t.Fatalf("after picking a profile the step list opens: screen=%v", m.screen)
	}
}

func TestInstallDefersSecrets(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent"}, "")
	m.status = parseStatus([]byte("profile_saved=1\nsteps=bundle secrets link\n"))
	m.startInstall()
	m.eng.DryRun = true // dry-run keeps secrets in the stream (it never prompts)
	if m.runInstall(); m.run == nil || len(m.run.spec.Then) != 0 || m.run.spec.Total != 3 {
		t.Fatalf("dry-run install should stream all 3 steps")
	}
	m.run.cancel()
}
