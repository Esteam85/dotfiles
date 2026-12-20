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
	var settings, backups, extras, apps, changes, cheats strings.Builder
	for i := 0; i < 17; i++ {
		settings.WriteString("diff\tGroup" + string(rune('A'+i/4)) + "\tSetting\t1\t2\tKeyRepeat\t1\n")
	}
	for i := 0; i < 30; i++ {
		backups.WriteString("file\t20261205150909\t/h/.f" + string(rune('a'+i%26)) + ".backup.20261205150909\t/h/.f\n")
		extras.WriteString("extra brew pkg" + string(rune('a'+i%26)) + "\n")
	}
	for i := 0; i < 55; i++ {
		apps.WriteString("diff\tGroup" + string(rune('A'+i/9)) + "\text" + string(rune('a'+i%26)) + "\tcom.x\tX\tcom.y\tY\t1\n")
	}
	for i := 0; i < 25; i++ {
		changes.WriteString("M\tdir/file" + string(rune('a'+i%26)) + ".txt\t0\t3\t1\t\t\n")
	}
	for i := 0; i < 46; i++ {
		cheats.WriteString("Group" + string(rune('A'+i/8)) + "\tname" + string(rune('a'+i%26)) + "\tdoes a thing\tex\n")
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
		m.openApps()
		m.Update(appsMsg{list: parseApps(apps.String())})
		m.openChanges()
		m.Update(changesMsg{list: parseChanges(changes.String())})
		m.openCheat()
		m.Update(cheatMsg{list: parseCheat(cheats.String())})
		for name, open := range map[string]func(){
			"macos":   func() { m.screen = screenMacos },
			"backups": func() { m.screen = screenBackups },
			"drift":   func() { m.screen = screenDrift },
			"apps":    func() { m.screen = screenApps },
			"changes": func() { m.screen = screenChanges },
			"cheat":   func() { m.screen = screenCheat },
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

func TestParseNewSections(t *testing.T) {
	c := parseCheat("Dotfiles\tdfu\tAtajo de dot update\tdfu\nIA\twhy\tExplica un error\tnpm run build 2>&1 | why\nTeclas\tCtrl+O\tElige carpeta\t\n")
	if len(c) != 3 || c[1].Example != "npm run build 2>&1 | why" || c[2].Example != "" {
		t.Fatalf("cheat: %+v", c)
	}
	ch := parseChanges("M\tbin/dot\t0\t3\t1\t\t\n?\tnew.txt\t0\t5\t0\t\t\nM\tmac/Rocket/rocket.db\t1\t-\t-\t~/Library/Rocket/rocket.db\t\nR\tc.txt\t1\t0\t0\t\tb.txt\n")
	if len(ch) != 4 || !ch[2].Binary() || !ch[2].Staged || ch[2].Linked == "" || ch[0].Binary() || !ch[2].Risky() || ch[0].Risky() || ch[3].From != "b.txt" || ch[3].Linked != "" {
		t.Fatalf("changes: %+v", ch)
	}
	a := parseApps("diff\tVS Code\tmd\tcom.microsoft.VSCode\tVisual Studio Code\tcom.jetbrains.goland\tGoLand\t6\nnoapp\tLO\todt\torg.x\tnot installed\tcom.apple.TextEdit\tTextEdit\t9\nok\tLO\todm\tx\tX\tx\tX\t10\n")
	if len(a) != 3 || a[1].State != "noapp" {
		t.Fatalf("apps: %+v", a)
	}
}

func TestCheatFilter(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent"}, "")
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 44})
	m.openCheat()
	m.Update(cheatMsg{list: parseCheat("A\tgst\tgit status\tgst\nA\tll\tlista larga\tll\nB\tdfu\tactualiza dotfiles\t\n")})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	for _, r := range "dotf" { // typed text goes to the filter: q or j must not navigate or quit
		m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if v := m.cheat.visible(); len(v) != 1 || v[0].Name != "dfu" {
		t.Fatalf("filter: %+v", v)
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	m.key(tea.KeyMsg{Type: tea.KeyEsc}) // first esc clears the filter, second leaves
	if m.screen != screenCheat || len(m.cheat.visible()) != 3 {
		t.Fatalf("esc should only clear the filter: screen=%v", m.screen)
	}
	m.key(tea.KeyMsg{Type: tea.KeyEsc})
	if m.screen != screenHome {
		t.Fatalf("second esc should go home")
	}
}

func TestChangesScreen(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent", DryRun: true}, "")
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 44})
	m.openChanges()
	m.Update(changesMsg{list: parseChanges("M\tbin/dot\t0\t3\t1\t\t\n?\tnew.txt\t0\t5\t0\t\t\nM\tmac/Rocket/rocket.db\t0\t-\t-\t~/Library/Rocket/rocket.db\t\n")})
	show(t, "changes", m.View())

	// enter with nothing ticked commits the highlighted file; esc leaves no tick behind
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.changes.asking || len(m.changes.chosen()) != 1 {
		t.Fatalf("enter should ask for a message for the highlighted file")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEsc})
	if m.changes.asking || len(m.changes.chosen()) != 0 {
		t.Fatalf("cancel should untick what enter ticked: %+v", m.changes.chosen())
	}

	// an empty message is refused; typed text reaches the commit args
	m.key(tea.KeyMsg{Type: tea.KeySpace})
	m.key(tea.KeyMsg{Type: tea.KeyDown})
	m.key(tea.KeyMsg{Type: tea.KeySpace})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.run != nil || m.flash == "" {
		t.Fatalf("empty message must not run anything")
	}
	for _, r := range "fix: x" {
		m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.run == nil || strings.Join(m.run.spec.Args, "|") != "changes|commit|-m|fix: x|--|bin/dot|new.txt" || m.run.spec.After != afterChanges {
		t.Fatalf("commit run: %+v", m.run)
	}
	m.run.cancel()

	// discard: refused for new files, confirmed with y otherwise
	m.openChanges()
	m.Update(changesMsg{list: parseChanges("?\tnew.txt\t0\t5\t0\t\t\nM\tbin/dot\t0\t3\t1\t\t\n")})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if m.changes.confirm || m.flash == "" {
		t.Fatalf("a new file cannot be reverted")
	}
	m.key(tea.KeyMsg{Type: tea.KeyDown})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	show(t, "changes-confirm", m.View())
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if m.run == nil || strings.Join(m.run.spec.Args, " ") != "changes discard bin/dot" {
		t.Fatalf("discard run: %+v", m.run)
	}
	m.run.cancel()
}

func TestAppsScreen(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent", DryRun: true}, "")
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 44})
	m.openApps()
	m.Update(appsMsg{list: parseApps("ok\tVS Code\tyaml\tcom.microsoft.VSCode\tVisual Studio Code\tcom.microsoft.VSCode\tVisual Studio Code\t3\n" +
		"diff\tVS Code\tmd\tcom.microsoft.VSCode\tVisual Studio Code\tcom.jetbrains.goland\tGoLand\t6\n" +
		"noapp\tLO\todt\torg.libreoffice.script\tnot installed\tcom.apple.TextEdit\tTextEdit\t9\n")})
	if m.apps.diffs() != 2 || m.apps.applicable() != 1 {
		t.Fatalf("counts: %d %d", m.apps.diffs(), m.apps.applicable())
	}
	m.key(tea.KeyMsg{Type: tea.KeyDown})
	show(t, "apps", m.View())
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	if m.run == nil || strings.Join(m.run.spec.Args, " ") != "apps keep md" || m.run.spec.After != afterApps {
		t.Fatalf("keep run: %+v", m.run)
	}
	m.run.cancel()
	m.run = nil
	m.openApps()
	m.Update(appsMsg{list: parseApps("noapp\tLO\todt\torg.x\tnot installed\tcom.apple.TextEdit\tTextEdit\t9\n")})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if m.run != nil || m.flash == "" {
		t.Fatalf("with every app missing there is nothing to apply")
	}
}

func TestEveryExtensionHasHelp(t *testing.T) {
	data, err := os.ReadFile("../mac/duti/default-app-extensions.sh")
	if err != nil {
		t.Skip("duti script not found")
	}
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		if f := strings.Fields(line); len(f) >= 4 && f[0] == "duti" && f[1] == "-s" {
			n++
			if extHelp[f[3]] == "" {
				t.Errorf("extension %q has no help text", f[3])
			}
		}
	}
	if n == 0 {
		t.Fatal("no extensions parsed")
	}
}

func TestChangesGuards(t *testing.T) {
	m := newModel(Engine{Path: "/nonexistent", DryRun: true}, "")
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 44})
	m.openChanges()
	m.Update(changesMsg{list: parseChanges("A\tnew-staged.txt\t1\t2\t0\t\t\n" +
		"R\tc.txt\t1\t0\t0\t\tb.txt\n" +
		"M\tmac/Rocket/rocket.db\t0\t-\t-\t~/Library/Rocket/rocket.db\t\n" +
		"M\tbin/dot\t0\t3\t1\t\t\n")})
	press := func(r rune) { m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}) }
	for i, want := range []string{"stage", "git mv c.txt b.txt", "dot changes discard mac/Rocket/rocket.db --force"} {
		m.flash = ""
		m.changes.cursor = i
		press('d')
		if m.changes.confirm || m.run != nil || !strings.Contains(m.flash, want) {
			t.Fatalf("row %d: d must be refused with %q, got confirm=%v flash=%q", i, want, m.changes.confirm, m.flash)
		}
	}
	// a binary an app rewrites is never committed from here, and the tick enter added is undone
	m.flash = ""
	m.changes.cursor = 2
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.changes.asking || len(m.changes.chosen()) != 0 || !strings.Contains(m.flash, "--force") {
		t.Fatalf("committing the live binary must be refused: asking=%v chosen=%v flash=%q", m.changes.asking, m.changes.chosen(), m.flash)
	}
	m.changes.cursor = 3
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.changes.asking {
		t.Fatalf("an ordinary file must still be committable")
	}
	show(t, "changes-guards", m.View())
}
