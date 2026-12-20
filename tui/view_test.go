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

func TestDoctorFixesAndDrift(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent"}, "")
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 44})
	m.Update(statusMsg{status: parseStatus([]byte("version=1.2.1\nprofile=personal\nprofiles=personal work\n"))})
	m.run = &runState{id: 7, spec: RunSpec{Title: "Doctor", Args: []string{"doctor"}, Doctor: true}}
	m.screen = screenRun
	for _, l := range []string{"💪 Symlinks", "❌ ~/.zshrc is not linked to the repo (fix: dot link)",
		"💪 Shell", "⚠️  Brewfile satisfied (fix: dot install bundle)", "💪 Git", "⚠️  GitHub CLI logged in (fix: gh auth login)"} {
		m.Update(lineMsg{7, l})
	}
	m.Update(doneMsg{7, errors.New("exit status 1")})
	show(t, "doctor-fixes", m.View())
	if f := m.doctorFixes(); len(f) != 3 {
		t.Fatalf("fixes = %+v", f)
	}
	m.key(tea.KeyMsg{Type: tea.KeyDown})
	if m.fixCursor != 1 {
		t.Fatalf("down should move the fix cursor")
	}
	m.eng.DryRun = true                   // no sudo prompt in tests
	m.key(tea.KeyMsg{Type: tea.KeyEnter}) // dot install bundle → streamed install, back to doctor after
	if m.run == nil || m.run.spec.After != afterDoctor || strings.Join(m.run.spec.Args, " ") != "install bundle" {
		t.Fatalf("enter should run the fix: %+v", m.run)
	}
	m.run.cancel()

	m.openDrift()
	m.Update(driftMsg{items: parseDrift("extra brew handmade\nextra cask some-app\nextra vscode a.b\nmissing brew jq\nmissing cask claude\n")})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	show(t, "drift-ask", m.View())
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if m.run == nil || strings.Join(m.run.spec.Args, " ") != "drift add --to local brew:handmade cask:some-app vscode:a.b" {
		t.Fatalf("drift add args: %+v", m.run)
	}
	m.run.cancel()
}

func TestBackupsScreen(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent", DryRun: true}, "")
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 40})
	m.openBackups()
	m.Update(backupsMsg{list: parseBackups("file\t20261205150909\t/h/.zprofile.backup.20261205150909\t/h/.zprofile\n" +
		"migrate\t20261206100000\t/h/.local/state/dotfiles/migrate-20261206100000\t/h/.dotfiles\n")})
	if len(m.backups.list) != 2 || m.backups.list[0].When() != "2026-12-05 15:09" {
		t.Fatalf("parse: %+v", m.backups.list)
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	show(t, "backups-confirm", m.View())
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if m.run == nil || strings.Join(m.run.spec.Args, " ") != "backups restore /h/.zprofile.backup.20261205150909" || m.run.spec.After != afterBackups {
		t.Fatalf("restore run: %+v", m.run)
	}
	m.run.cancel()
	m.openBackups()
	m.Update(backupsMsg{list: parseBackups("migrate\t20261206100000\t/h/m\t/h/.dotfiles\n")})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.backups.confirm || !strings.Contains(m.flash, "git clone") {
		t.Fatalf("migration backups are restored by hand")
	}
}

func TestMacosScreen(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent", DryRun: true}, "")
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 40})
	m.openMacos()
	m.Update(macosMsg{list: parseSettings("ok\tKeyboard\tFast key repeat\t1\t1\tKeyRepeat\t6\n" +
		"diff\tDock\tIcon size\t83\t80\ttilesize\t22\n")})
	if len(m.macos.list) != 2 || m.macos.cursor != 1 || m.macos.diffs() != 1 {
		t.Fatalf("parse/cursor: %+v", m.macos)
	}
	show(t, "macos", m.View())
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	if m.run == nil || strings.Join(m.run.spec.Args, " ") != "macos keep tilesize" || m.run.spec.After != afterMacos {
		t.Fatalf("keep run: %+v", m.run)
	}
	m.run.cancel()
	m.openMacos()
	m.Update(macosMsg{list: parseSettings("diff\tDock\tIcon size\t83\t80\ttilesize\t22\n")})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if m.run == nil || strings.Join(m.run.spec.Args, " ") != "install macos" {
		t.Fatalf("apply run: %+v", m.run)
	}
	m.run.cancel()
}

func TestEveryOptionHasHelp(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent"}, "")
	for _, it := range m.menu {
		if menuHelp[it.title] == "" {
			t.Errorf("menu %q has no help text", it.title)
		}
	}
	m.status = parseStatus([]byte("profile_saved=1\n"))
	m.startInstall()
	for _, s := range m.steps {
		if stepHelp[s] == "" {
			t.Errorf("step %q has no help text", s)
		}
	}
	for _, p := range m.profiles() {
		if profileHelp[p] == "" {
			t.Errorf("profile %q has no help text", p)
		}
	}
}

func TestEverySettingHasHelp(t *testing.T) {
	data, err := os.ReadFile("../mac/defaults.txt")
	if err != nil {
		t.Skip("mac/defaults.txt not found")
	}
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Split(line, "|")
		if len(f) != 6 || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		n++
		if key := strings.TrimSpace(f[3]); settingHelp[key] == "" {
			t.Errorf("setting %q has no help text", key)
		}
	}
	if n == 0 {
		t.Fatal("no settings parsed")
	}
}

// With long lists the info panel must still fit: the list shrinks, not the panel.
func TestHelpPanelFitsLongLists(t *testing.T) {
	var settings, backups, extras strings.Builder
	for i := 0; i < 17; i++ {
		settings.WriteString("diff\tGroup" + string(rune('A'+i/4)) + "\tSetting\t1\t2\tKeyRepeat\t1\n")
	}
	for i := 0; i < 30; i++ {
		backups.WriteString("file\t20261205150909\t/h/.f" + string(rune('a'+i%26)) + ".backup.20261205150909\t/h/.f\n")
		extras.WriteString("extra brew pkg" + string(rune('a'+i%26)) + "\n")
	}
	for _, h := range []int{32, 36, 44} {
		m := newModel(Engine{Path: "/nonexistent"}, "")
		m.Update(tea.WindowSizeMsg{Width: 120, Height: h})
		m.openMacos()
		m.Update(macosMsg{list: parseSettings(settings.String())})
		m.openBackups()
		m.Update(backupsMsg{list: parseBackups(backups.String())})
		m.openDrift()
		m.Update(driftMsg{items: parseDrift(extras.String())})
		for name, open := range map[string]func(){
			"macos":   func() { m.screen = screenMacos },
			"backups": func() { m.screen = screenBackups },
			"drift":   func() { m.screen = screenDrift },
		} {
			open()
			v := m.View()
			if !strings.Contains(v, "ℹ") {
				t.Errorf("%s at height %d: info panel is hidden", name, h)
			}
			if lines := strings.Count(v, "\n") + 1; lines > h {
				t.Errorf("%s at height %d: view has %d lines", name, h, lines)
			}
		}
	}
}
