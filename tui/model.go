package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type screen int

const (
	screenHome screen = iota
	screenSteps
	screenProfile
	screenRun
	screenDrift
	screenBackups
	screenMacos
	screenCheat
	screenChanges
	screenApps
)

// What the profile picker is for.
type purpose int

const (
	forInstall purpose = iota
	forSwitch
	forMigrate
)

// RunSpec describes one `dot` invocation shown in the run screen.
type RunSpec struct {
	Title    string
	Args     []string
	Env      []string
	Total    int  // expected step headers (0 = unknown, no progress bar)
	Sudo     bool // ask for the password up front and keep it cached
	ForceDry bool // preview: always --dry-run
	Next     *RunSpec
	Doctor   bool
	After    afterRun // screen to go back to when the run is closed
	// Then runs `dot <Then...>` in the normal terminal once the stream ends
	// (password managers need to prompt for the master password).
	Then []string
}

type runState struct {
	id     int
	spec   RunSpec
	log    Log
	ch     <-chan tea.Msg
	cancel func()
	done   bool
	err    error
	start  time.Time
	end    time.Time
}

type menuItem struct {
	icon, title, desc string
	action            func(m *model) tea.Cmd
}

type model struct {
	eng     Engine
	status  Status
	stErr   error
	fetched bool
	screen  screen
	w, h    int

	menu   []menuItem
	cursor int

	steps      []string
	selected   map[string]bool
	stepCursor int

	purpose    purpose
	profCursor int
	profile    string // profile chosen for this install/migrate

	run    *runState
	runSeq int
	spin   spinner.Model
	bar    progress.Model
	vp     viewport.Model
	follow bool

	drift     driftState
	backups   backupsState
	macos     macosState
	cheat     cheatState
	changes   changesState
	apps      appsState
	fixCursor int
	after     afterRun // where to go when an interactive command returns

	flash string
	flow  string // screen to open once the status is known ("install", "migrate", "doctor")
}

var stepInfo = map[string]string{
	"xcode":      "Xcode Command Line Tools (git, compiladores)",
	"brew":       "Homebrew",
	"submodules": "Plugins de zsh (submódulos git)",
	"omz":        "Oh My Zsh",
	"bundle":     "Paquetes y apps del Brewfile (+ el del perfil)",
	"secrets":    "Llaves SSH y ~/.*.local desde Bitwarden / 1Password",
	"tui":        "Esta TUI (dot-tui)",
	"link":       "Symlinks: zsh, git, VS Code, Claude…",
	"dirs":       "Carpetas: ~/Development, ~/go, ~/.kube, ~/.aws",
	"macos":      "Preferencias de macOS (defaults write)",
	"apps":       "Apps por defecto por extensión (duti)",
	"colima":     "Colima + Docker",
	"vscode":     "Extensiones de VS Code",
}

func newModel(eng Engine, flow string) *model {
	sp := spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(lipgloss.NewStyle().Foreground(cPink)))
	m := &model{
		eng:      eng,
		status:   Status{},
		selected: map[string]bool{},
		spin:     sp,
		bar:      progress.New(progress.WithGradient("#FF6AC1", "#6CB6FF"), progress.WithoutPercentage()),
		vp:       viewport.New(80, 10),
		follow:   true,
		flow:     flow,
	}
	m.menu = []menuItem{
		{"🚀", "Instalar", "Mac nuevo o pasos sueltos: elige qué instalar", (*model).startInstall},
		{"🆙", "Actualizar", "git pull + paquetes, plugins, symlinks y extensiones", (*model).startUpdate},
		{"🩺", "Doctor", "Revisa que todo esté en orden y lo arregla", (*model).startDoctor},
		{"🧭", "Sincronizar", "Lo que instalaste a mano ↔ lo que dice el repo", (*model).openDrift},
		{"📝", "Cambios del repo", "Lo que cambiaste en ~/.dotfiles: ver, commitear, descartar", (*model).openChanges},
		{"🧳", "Migrar un Mac viejo", "Respalda, pasa a origin/main y limpia symlinks viejos", (*model).startMigrate},
		{"👤", "Perfil", "Cambia entre personal / work", (*model).startProfile},
		{"🔐", "Secretos", "Llaves SSH y ~/.*.local desde Bitwarden / 1Password", (*model).startSecrets},
		{"🔗", "Re-enlazar symlinks", "dot link", (*model).startLink},
		{"🍎", "Ajustes de macOS", "Teclado, Dock, trackpad…: el repo vs. este Mac", (*model).openMacos},
		{"📂", "Apps por defecto", "Qué app abre cada extensión: el repo vs. este Mac", (*model).openApps},
		{"🗂 ", "Respaldos", "Restaura o manda a la Papelera los *.backup y migraciones", (*model).openBackups},
		{"📖", "Chuleta", "Tus alias, funciones y teclas, y qué hace cada una", (*model).openCheat},
		{"🧹", "Desinstalar", "Quita los symlinks y restaura los backups", (*model).startUninstall},
		{"🤖", "Abrir Claude en el repo", "dot ai", (*model).startAI},
		{"👋", "Salir", "", func(*model) tea.Cmd { return tea.Quit }},
	}
	return m
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.eng.loadStatus(false), m.eng.loadStatus(true), m.spin.Tick)
}

// ------------------------------------------------------------------ actions ---

func (m *model) startInstall() tea.Cmd {
	if m.status["profile_saved"] != "1" && m.profile == "" {
		m.openProfile(forInstall)
		return nil
	}
	m.steps = m.status.List("steps")
	if len(m.steps) == 0 {
		m.steps = []string{"xcode", "brew", "submodules", "omz", "bundle", "secrets", "tui", "link", "dirs", "macos", "apps", "colima", "vscode"}
	}
	if len(m.selected) == 0 {
		for _, s := range m.steps {
			m.selected[s] = true
		}
	}
	m.stepCursor = 0
	m.screen = screenSteps
	return nil
}

func (m *model) runInstall() tea.Cmd {
	var chosen []string
	for _, s := range m.steps {
		if m.selected[s] {
			chosen = append(chosen, s)
		}
	}
	if len(chosen) == 0 {
		m.flash = "Elige al menos un paso"
		return nil
	}
	var env []string
	if m.profile != "" {
		env = append(env, "DOTFILES_PROFILE="+m.profile)
	}
	spec := RunSpec{Sudo: true, Env: env}
	streamed := chosen
	if !m.eng.DryRun && m.selected["secrets"] {
		// The vault prompts for a password: run that step in the terminal at the end.
		streamed = without(chosen, "secrets")
		spec.Then = []string{"secrets", "pull"}
	}
	if len(streamed) == 0 {
		return m.runInteractive(spec.Then...)
	}
	spec.Title = "Instalando " + plural(len(streamed), "paso", "pasos")
	spec.Args = append([]string{"install"}, streamed...)
	spec.Total = len(streamed)
	return m.startRun(spec)
}

func (m *model) startUpdate() tea.Cmd {
	return m.startRun(RunSpec{Title: "Actualizando", Args: []string{"update"}, Total: 7, Sudo: true})
}

func (m *model) startDoctor() tea.Cmd {
	m.fixCursor = 0
	return m.startRun(RunSpec{Title: "Doctor", Args: []string{"doctor"}, Doctor: true})
}

func (m *model) startLink() tea.Cmd {
	return m.startRun(RunSpec{Title: "Re-enlazando symlinks", Args: []string{"link"}, Total: 1})
}

func (m *model) startUninstall() tea.Cmd {
	real := RunSpec{Title: "Desinstalando", Args: []string{"uninstall"}, Total: 1}
	return m.startRun(RunSpec{Title: "Vista previa: desinstalar", Args: []string{"uninstall"}, ForceDry: true, Next: &real})
}

func (m *model) startMigrate() tea.Cmd { m.openProfile(forMigrate); return nil }
func (m *model) startProfile() tea.Cmd { m.openProfile(forSwitch); return nil }

func (m *model) startSecrets() tea.Cmd {
	script := `"$0" secrets
printf '\n[t] traer del gestor · [s] subir los de este Mac · Enter volver: '
read -r a
back() { printf '\n↩  Enter para volver a dot… '; read -r _; }
case "$a" in t | T) "$0" secrets pull; back ;; s | S) "$0" secrets push; back ;; esac`
	return tea.ExecProcess(exec.Command("sh", "-c", ownScreen(script), m.eng.dot()), func(error) tea.Msg { return reloadMsg{} })
}

// ownScreen wraps a shell script so it runs on its own alternate screen.
// Bubble Tea leaves its alt screen before running a command, so without this
// the command's output stays in the terminal's normal buffer and shows up
// again when the TUI quits.
func ownScreen(script string) string {
	return "printf '\\033[?1049h\\033[2J\\033[H'\n" + script + "\nprintf '\\033[?1049l'"
}

// runInteractive runs `dot args...` in the normal terminal and waits for Enter.
func (m *model) runInteractive(args ...string) tea.Cmd {
	script := `"$0" "$@"; printf '\n↩  Enter para volver a dot… '; read -r _`
	c := exec.Command("sh", append([]string{"-c", ownScreen(script), m.eng.dot()}, args...)...)
	return tea.ExecProcess(c, func(error) tea.Msg { return reloadMsg{} })
}

func without(list []string, drop string) []string {
	var out []string
	for _, s := range list {
		if s != drop {
			out = append(out, s)
		}
	}
	return out
}

func (m *model) startAI() tea.Cmd {
	return tea.ExecProcess(exec.Command(m.eng.dot(), "ai"), func(error) tea.Msg { return reloadMsg{} })
}

func (m *model) openProfile(p purpose) {
	m.purpose = p
	m.profCursor = 0
	for i, name := range m.profiles() {
		if name == m.status["profile"] {
			m.profCursor = i
		}
	}
	m.screen = screenProfile
}

func (m *model) profiles() []string {
	if p := m.status.List("profiles"); len(p) > 0 {
		return p
	}
	return []string{"personal", "work"}
}

func (m *model) pickProfile(name string) tea.Cmd {
	switch m.purpose {
	case forInstall:
		m.profile = name
		return m.startInstall()
	case forSwitch:
		return m.startRun(RunSpec{Title: "Cambiando a perfil " + name, Args: []string{"profile", name}, Total: 1})
	default: // migrate
		args := []string{"migrate", "--profile", name}
		real := RunSpec{Title: "Migrando (perfil " + name + ")", Args: args}
		return m.startRun(RunSpec{Title: "Vista previa: migrar (perfil " + name + ")", Args: args, ForceDry: true, Next: &real})
	}
}

// --------------------------------------------------------------------- runs ---

type reloadMsg struct{}

type sudoReadyMsg struct {
	spec RunSpec
	err  error
}

func (m *model) dry(spec RunSpec) bool { return m.eng.DryRun || spec.ForceDry }

func (m *model) startRun(spec RunSpec) tea.Cmd {
	m.flash = ""
	if spec.Sudo && !m.dry(spec) && exec.Command("sudo", "-n", "-v").Run() != nil {
		// Ask once, in the normal terminal, before the TUI takes over the output.
		c := exec.Command("sh", "-c", `printf '\n🔐 dot necesita tu contraseña (Homebrew y ajustes de macOS).\n'; sudo -v`)
		return tea.ExecProcess(c, func(err error) tea.Msg { return sudoReadyMsg{spec, err} })
	}
	return m.launch(spec)
}

func (m *model) launch(spec RunSpec) tea.Cmd {
	m.runSeq++
	eng := m.eng
	eng.DryRun = m.dry(spec)
	ch, cancel := eng.stream(m.runSeq, spec.Sudo, spec.Env, spec.Args...)
	m.run = &runState{id: m.runSeq, spec: spec, ch: ch, cancel: cancel, start: time.Now()}
	m.follow = true
	m.screen = screenRun
	m.resize()
	m.refreshLog()
	return tea.Batch(listen(ch), m.spin.Tick)
}

// ------------------------------------------------------------------- update ---

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		if m.w == 0 || m.h == 0 { // some ptys report no size
			m.w, m.h = 100, 32
		}
		m.resize()
		return m, nil

	case statusMsg:
		if msg.fetched || !m.fetched {
			if len(msg.status) > 0 {
				m.status = msg.status
			}
			m.stErr = msg.err
			m.fetched = m.fetched || msg.fetched
		}
		if flow := m.flow; flow != "" && len(m.status) > 0 {
			m.flow = ""
			switch flow {
			case "install":
				return m, m.startInstall()
			case "migrate":
				return m, m.startMigrate()
			case "doctor":
				return m, m.startDoctor()
			}
		}
		return m, nil

	case reloadMsg:
		if a := m.after; a != afterHome {
			m.after = afterHome
			return m, tea.Batch(m.eng.loadStatus(false), m.goAfter(a))
		}
		return m, m.eng.loadStatus(false)

	case driftMsg:
		m.onDrift(msg)
		return m, nil

	case macosMsg:
		m.onMacos(msg)
		return m, nil

	case cheatMsg:
		m.cheat.loading, m.cheat.list, m.cheat.err = false, msg.list, msg.err
		return m, nil

	case changesMsg:
		s := &m.changes
		s.loading, s.list, s.err = false, msg.list, msg.err
		s.cursor = clamp(s.cursor, len(msg.list))
		for p := range s.selected { // drop marks of files that are no longer changed
			found := false
			for _, c := range msg.list {
				found = found || c.Path == p
			}
			if !found {
				delete(s.selected, p)
			}
		}
		return m, nil

	case appsMsg:
		s := &m.apps
		s.loading, s.list, s.err = false, msg.list, msg.err
		s.cursor = clamp(s.cursor, len(msg.list))
		return m, nil

	case backupsMsg:
		m.backups.loading, m.backups.list, m.backups.err = false, msg.list, msg.err
		m.backups.cursor = min(m.backups.cursor, max(len(msg.list)-1, 0))
		return m, nil

	case sudoReadyMsg:
		if msg.err != nil {
			m.flash = "Sin contraseña de sudo no puedo seguir: " + msg.err.Error()
			return m, nil
		}
		return m, m.launch(msg.spec)

	case lineMsg:
		if m.run == nil || msg.run != m.run.id {
			return m, nil
		}
		m.run.log.Add(msg.line)
		m.refreshLog()
		return m, listen(m.run.ch)

	case doneMsg:
		if m.run == nil || msg.run != m.run.id {
			return m, nil
		}
		m.run.done, m.run.err, m.run.end = true, msg.err, time.Now()
		m.run.log.Finish()
		m.refreshLog()
		if then := m.run.spec.Then; len(then) > 0 && msg.err == nil {
			return m, m.runInteractive(then...)
		}
		if !m.run.spec.ForceDry && !m.eng.DryRun {
			return m, m.eng.loadStatus(false)
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case tea.KeyMsg:
		return m, m.key(msg)
	}
	return m, nil
}

func (m *model) key(k tea.KeyMsg) tea.Cmd {
	key := k.String()
	if key == "ctrl+c" {
		if m.run != nil && !m.run.done {
			m.run.cancel()
			m.flash = "Cancelado"
			return nil
		}
		return tea.Quit
	}
	switch m.screen {
	case screenHome:
		switch key {
		case "up", "k":
			m.cursor = (m.cursor - 1 + len(m.menu)) % len(m.menu)
		case "down", "j", "tab":
			m.cursor = (m.cursor + 1) % len(m.menu)
		case "enter", " ":
			return m.menu[m.cursor].action(m)
		case "d":
			m.eng.DryRun = !m.eng.DryRun
		case "s", "r":
			m.fetched = false
			return tea.Batch(m.eng.loadStatus(false), m.eng.loadStatus(true))
		case "q", "esc":
			return tea.Quit
		default:
			for i, it := range m.menu { // number shortcuts
				if key == fmt.Sprint(i+1) {
					m.cursor = i
					return it.action(m)
				}
			}
		}

	case screenSteps:
		switch key {
		case "up", "k":
			m.stepCursor = (m.stepCursor - 1 + len(m.steps)) % len(m.steps)
		case "down", "j", "tab":
			m.stepCursor = (m.stepCursor + 1) % len(m.steps)
		case " ", "x":
			s := m.steps[m.stepCursor]
			m.selected[s] = !m.selected[s]
		case "a":
			all := true
			for _, s := range m.steps {
				all = all && m.selected[s]
			}
			for _, s := range m.steps {
				m.selected[s] = !all
			}
		case "d":
			m.eng.DryRun = !m.eng.DryRun
		case "enter":
			return m.runInstall()
		case "esc", "q":
			m.screen = screenHome
		}

	case screenProfile:
		ps := m.profiles()
		switch key {
		case "up", "k":
			m.profCursor = (m.profCursor - 1 + len(ps)) % len(ps)
		case "down", "j", "tab":
			m.profCursor = (m.profCursor + 1) % len(ps)
		case "enter", " ":
			return m.pickProfile(ps[m.profCursor])
		case "esc", "q":
			m.screen = screenHome
		}

	case screenDrift:
		return m.driftKey(key)

	case screenBackups:
		return m.backupsKey(key)

	case screenMacos:
		return m.macosKey(key)

	case screenCheat:
		return m.cheatKey(k)

	case screenChanges:
		return m.changesKey(k)

	case screenApps:
		return m.appsKey(key)

	case screenRun:
		r := m.run
		if fixes := m.doctorFixes(); len(fixes) > 0 {
			m.fixCursor = min(m.fixCursor, len(fixes)-1)
			switch key {
			case "up", "k":
				m.fixCursor = (m.fixCursor - 1 + len(fixes)) % len(fixes)
				return nil
			case "down", "j", "tab":
				m.fixCursor = (m.fixCursor + 1) % len(fixes)
				return nil
			case "enter":
				return m.applyFix(fixes[m.fixCursor])
			}
		}
		switch key {
		case "esc", "q":
			if r.done {
				return m.goAfter(r.spec.After)
			}
			return nil
		case "enter", "y":
			if r.done && r.err == nil && r.spec.Next != nil {
				return m.startRun(*r.spec.Next)
			}
			if r.done && key == "enter" {
				return m.goAfter(r.spec.After)
			}
			return nil
		case "r":
			if r.done {
				return m.startRun(r.spec)
			}
		case "a":
			if r.done && r.spec.Doctor {
				c := exec.Command("sh", "-c", ownScreen(`"$0" doctor --ai; printf '\n↩  Enter para volver a dot… '; read _`), m.eng.dot())
				return tea.ExecProcess(c, func(error) tea.Msg { return nil })
			}
		case "m":
			if r.done && r.spec.Doctor && m.status["sync"] == "diverged" {
				return m.startMigrate()
			}
		case "f":
			m.follow = !m.follow
			if m.follow {
				m.vp.GotoBottom()
			}
		default:
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(k)
			m.follow = m.vp.AtBottom()
			return cmd
		}
	}
	return nil
}

func (m *model) resize() {
	w := max(m.w-4, 20)
	m.bar.Width = min(w, 60)
	m.vp.Width = w
	// header(5) + title(2) + progress(2) + sections + help(2)
	used := 11 + m.sectionRows()
	m.vp.Height = max(m.h-used, 5)
}

func (m *model) sectionRows() int {
	if m.run == nil {
		return 0
	}
	if m.run.spec.Doctor {
		if f := m.doctorFixes(); len(f) > 0 {
			return min(len(f), 6) + 3
		}
		return 0
	}
	return min(len(m.run.log.Sections), 6) + 1
}

func (m *model) refreshLog() {
	if m.run == nil {
		return
	}
	m.resize()
	var b strings.Builder
	for _, l := range m.run.log.All() {
		b.WriteString(renderLine(l, m.vp.Width))
		b.WriteByte('\n')
	}
	content := strings.TrimRight(b.String(), "\n")
	m.vp.SetContent(content)
	// Grow with the log up to the space left on screen, instead of a tall empty box.
	m.vp.Height = max(min(strings.Count(content, "\n")+1, m.vp.Height), 1)
	if m.follow {
		m.vp.GotoBottom()
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
