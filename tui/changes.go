package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Change is one line of `dot changes --porcelain`.
type Change struct {
	Status, Path string
	Staged       bool
	Add, Del     string // "-" for binary files
	Linked       string // where an app reads this repo file from, if it is a symlink target
	From         string // original path of a rename
}

func (c Change) Binary() bool { return c.Add == "-" }

// Risky is a binary that an app rewrites by itself: it cannot be reviewed and
// replacing it under the running app corrupts it, so the TUI never commits or
// reverts it (the CLI needs --force).
func (c Change) Risky() bool { return c.Binary() && c.Linked != "" }

func parseChanges(out string) []Change {
	var list []Change
	for _, line := range strings.Split(out, "\n") {
		f := strings.SplitN(line, "\t", 7)
		if len(f) == 7 {
			list = append(list, Change{f[0], f[1], f[2] == "1", f[3], f[4], f[5], f[6]})
		}
	}
	return list
}

type changesMsg struct {
	list []Change
	err  error
}

func (e Engine) loadChanges() tea.Cmd {
	return func() tea.Msg {
		out, err := e.capture("changes", "--porcelain")
		return changesMsg{parseChanges(out), err}
	}
}

type changesState struct {
	loading  bool
	err      error
	list     []Change
	cursor   int
	selected map[string]bool
	asking   bool   // typing the commit message
	autoTick string // path ticked only to open the prompt; unticked again on cancel
	confirm  bool   // asking before reverting the file under the cursor
	input    textinput.Model
}

func (s *changesState) chosen() []string {
	var paths []string
	for _, c := range s.list {
		if s.selected[c.Path] {
			paths = append(paths, c.Path)
		}
	}
	return paths
}

func (m *model) openChanges() tea.Cmd {
	in := textinput.New()
	in.Prompt = "❯ "
	in.Placeholder = "feat: …   fix: …   chore: …   docs: …"
	in.CharLimit = 120
	in.Width = 70
	m.changes = changesState{loading: true, selected: map[string]bool{}, input: in}
	m.screen = screenChanges
	return tea.Batch(m.eng.loadChanges(), m.spin.Tick)
}

func (m *model) changesKey(k tea.KeyMsg) tea.Cmd {
	s := &m.changes
	key := k.String()
	n := len(s.list)
	if s.asking {
		switch key {
		case "esc":
			s.asking = false
			s.input.Blur()
			if s.autoTick != "" {
				delete(s.selected, s.autoTick)
				s.autoTick = ""
			}
		case "enter":
			msg := strings.TrimSpace(s.input.Value())
			if msg == "" {
				m.flash = "Escribe el mensaje del commit (por ejemplo: fix: …)"
				return nil
			}
			paths := s.chosen()
			s.asking, s.autoTick = false, ""
			s.input.Blur()
			args := append([]string{"changes", "commit", "-m", msg, "--"}, paths...)
			return m.startRun(RunSpec{Title: "Commit de " + plural(len(paths), "archivo", "archivos"), Args: args, After: afterChanges})
		default:
			var cmd tea.Cmd
			s.input, cmd = s.input.Update(k)
			return cmd
		}
		return nil
	}
	if s.confirm {
		s.confirm = false
		if key == "y" || key == "s" {
			c := s.list[s.cursor]
			return m.startRun(RunSpec{Title: "Descartando " + c.Path, Args: []string{"changes", "discard", c.Path}, After: afterChanges})
		}
		return nil
	}
	m.flash = ""
	switch key {
	case "up", "k":
		if n > 0 {
			s.cursor = (s.cursor - 1 + n) % n
		}
	case "down", "j", "tab":
		if n > 0 {
			s.cursor = (s.cursor + 1) % n
		}
	case " ", "x":
		if n > 0 {
			p := s.list[s.cursor].Path
			s.selected[p] = !s.selected[p]
		}
	case "a":
		all := n > 0
		for _, c := range s.list {
			all = all && s.selected[c.Path]
		}
		for _, c := range s.list {
			s.selected[c.Path] = !all
		}
	case "v":
		if n > 0 {
			c := s.list[s.cursor]
			return m.startRun(RunSpec{Title: "Cambios en " + c.Path, Args: []string{"changes", "diff", c.Path}, After: afterChanges})
		}
	case "enter":
		if n == 0 {
			return nil
		}
		s.autoTick = ""
		if len(s.chosen()) == 0 { // nothing ticked: commit the highlighted one
			s.autoTick = s.list[s.cursor].Path
			s.selected[s.autoTick] = true
		}
		for _, c := range s.list {
			if s.selected[c.Path] && c.Risky() {
				m.flash = c.Path + " es un binario que usa una app (" + c.Linked + "): no se commitea desde aquí. Si de verdad quieres, usa: dot changes commit -m … " + c.Path + " --force"
				if s.autoTick != "" {
					delete(s.selected, s.autoTick)
					s.autoTick = ""
				}
				return nil
			}
		}
		s.asking = true
		return s.input.Focus()
	case "d":
		if n == 0 {
			return nil
		}
		switch c := s.list[s.cursor]; {
		case c.Status == "?":
			m.flash = "Es un archivo nuevo: no hay nada que revertir (bórralo a mano si no lo quieres)."
			return nil
		case c.Status == "A":
			m.flash = "Es un archivo nuevo en stage: no hay nada que revertir (sácalo del stage con git restore --staged " + c.Path + ")."
			return nil
		case c.Status == "R":
			m.flash = "Es un renombrado desde " + c.From + ": deshazlo con git mv " + c.Path + " " + c.From + "."
			return nil
		case c.Risky():
			m.flash = c.Path + " es un binario que usa una app (" + c.Linked + "): reemplazarlo con la app abierta lo corrompe. Si de verdad quieres, usa: dot changes discard " + c.Path + " --force"
			return nil
		}
		s.confirm = true
	case "r":
		return m.openChanges()
	case "esc", "q":
		m.screen = screenHome
	}
	return nil
}

var statusLabel = map[string]string{"M": "modificado", "A": "nuevo, en stage", "D": "borrado", "R": "renombrado", "?": "nuevo, sin seguimiento"}

func (m *model) viewChanges() string {
	s := &m.changes
	var b strings.Builder
	b.WriteString(sTitle.Render("Cambios del repo") + "\n")
	b.WriteString(sDim.Render("Lo que cambió en ~/.dotfiles y aún no está en un commit.") + "\n\n")
	if s.loading {
		b.WriteString(m.spin.View() + sDim.Render(" leyendo git status…"))
		return withHelp(b.String(), "esc volver")
	}
	if s.err != nil {
		b.WriteString(sErr.Render("No pude leer los cambios: " + s.err.Error()))
		return withHelp(b.String(), "r reintentar · esc volver")
	}
	if len(s.list) == 0 {
		b.WriteString(sOK.Render("✓ No hay cambios sin commitear."))
		return withHelp(b.String(), "r recargar · esc volver")
	}
	s.cursor = clamp(s.cursor, len(s.list))
	var rows []listRow
	for i, c := range s.list {
		box := sDim.Render("[ ]")
		if s.selected[c.Path] {
			box = sOK.Render("[✓]")
		}
		size := sOK.Render("+"+c.Add) + " " + sErr.Render("-"+c.Del)
		if c.Binary() {
			size = sDim.Render("binario")
		}
		path := c.Path
		if c.From != "" {
			path = c.From + " → " + c.Path
		}
		if i == s.cursor {
			path = sSelected.Render(path)
		}
		line := box + " " + sWarn.Render(c.Status) + " " + path + "  " + size
		if c.Linked != "" {
			line += sDim.Render("  ↔ la usa una app")
		}
		rows = append(rows, listRow{text: line, cursor: i == s.cursor})
	}
	panel := changePanel(s.list[s.cursor])
	maxRows := max(m.h-18-m.helpHeight(panel), 4)
	b.WriteString(renderWindow(rows, maxRows))
	b.WriteString("\n" + sAccent.Render(fmt.Sprintf("%d de %d marcados", len(s.chosen()), len(s.list))) + "\n")
	if s.asking {
		b.WriteString("\n" + sTitle.Render("Mensaje del commit para "+plural(len(s.chosen()), "archivo", "archivos")) + "\n")
		b.WriteString("  " + s.input.View() + "\n")
		b.WriteString(sDim.Render("  Formato Conventional Commits; el hook del repo lo revisa. No hace push.") + "\n")
		b.WriteString(m.viewFlash())
		return withHelp(b.String(), "enter commitear · esc cancelar")
	}
	if s.confirm {
		c := s.list[s.cursor]
		b.WriteString("\n" + sTitle.Render("¿Revertir "+c.Path+" a como está en el último commit?") + "\n")
		b.WriteString(sDim.Render("  Antes guardo tus cambios como un parche en ~/.local/state/dotfiles/discarded/.") + "\n")
		if c.Linked != "" {
			b.WriteString(sWarn.Render("  Ojo: la usa una app ("+c.Linked+"): también cambia lo que ve esa app.") + "\n")
		}
		return withHelp(b.String(), "y sí · cualquier otra tecla cancela")
	}
	b.WriteString(m.viewFlash())
	b.WriteString(m.helpBox(b.String(), panel))
	return withHelp(b.String(), "espacio marcar · a todos · enter commitear · v ver cambios · d descartar · r recargar · esc volver")
}

// changePanel explains the highlighted change and what can be done with it.
func changePanel(c Change) string {
	text := fmt.Sprintf("%s: %s.", c.Path, statusLabel[c.Status])
	if c.From != "" {
		text = fmt.Sprintf("%s: renombrado desde %s. Se commitea junto con el nombre viejo.", c.Path, c.From)
	}
	if c.Staged {
		text += " Ya está en stage."
	}
	switch {
	case c.Binary():
		text += " Es binario: no se puede revisar línea por línea, así que «v» no muestra un diff."
	case c.Status == "?":
		text += fmt.Sprintf(" Archivo nuevo de %s líneas que git todavía no conoce; commitearlo lo agrega al repo.", c.Add)
	default:
		text += fmt.Sprintf(" %s líneas agregadas y %s quitadas respecto al último commit.", c.Add, c.Del)
	}
	if c.Linked != "" {
		text += "\nEste archivo del repo es el archivo vivo de " + c.Linked + " (un symlink): la app que lo usa lo reescribe sola, por eso vuelve a aparecer modificado. Decide si de verdad debe estar versionado."
	}
	if c.Risky() {
		text += " Por seguridad la TUI no lo commitea ni lo descarta."
	}
	return text
}
