package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Backup is one line of `dot backups --porcelain`.
type Backup struct {
	Kind, Stamp, Path, Dest string
}

func parseBackups(out string) []Backup {
	var list []Backup
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) == 4 && (f[0] == "file" || f[0] == "migrate") {
			list = append(list, Backup{f[0], f[1], f[2], f[3]})
		}
	}
	return list
}

// When formats "20261205174201" as "2026-12-05 17:42".
func (b Backup) When() string {
	if t, err := time.Parse("20060102150405", b.Stamp); err == nil {
		return t.Format("2006-01-02 15:04")
	}
	return b.Stamp
}

type backupsMsg struct {
	list []Backup
	err  error
}

func (e Engine) loadBackups() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, e.dot(), "backups", "--porcelain")
		cmd.Env = append(os.Environ(), "DOTFILES_PATH="+e.Path)
		out, err := cmd.Output()
		return backupsMsg{parseBackups(string(out)), err}
	}
}

type backupsState struct {
	loading bool
	err     error
	list    []Backup
	cursor  int
	confirm bool // asking before restoring the one under the cursor
}

func (m *model) openBackups() tea.Cmd {
	m.backups = backupsState{loading: true}
	m.screen = screenBackups
	return tea.Batch(m.eng.loadBackups(), m.spin.Tick)
}

func (m *model) backupsKey(key string) tea.Cmd {
	s := &m.backups
	n := len(s.list)
	if s.confirm {
		s.confirm = false
		if key == "y" || key == "s" {
			b := s.list[s.cursor]
			return m.startRun(RunSpec{Title: "Restaurando " + home(b.Dest), Args: []string{"backups", "restore", b.Path}, After: afterBackups})
		}
		return nil
	}
	switch key {
	case "up", "k":
		if n > 0 {
			s.cursor = (s.cursor - 1 + n) % n
		}
	case "down", "j", "tab":
		if n > 0 {
			s.cursor = (s.cursor + 1) % n
		}
	case "enter":
		if n == 0 {
			return nil
		}
		if s.list[s.cursor].Kind == "migrate" {
			m.flash = "Respaldo de migración: recupéralo con  git clone " + home(s.list[s.cursor].Path) + "/local.bundle"
			return nil
		}
		s.confirm = true
	case "t":
		real := RunSpec{Title: "A la Papelera: respaldos de más de 30 días", Args: []string{"backups", "clean"}, After: afterBackups}
		return m.startRun(RunSpec{Title: "Vista previa: limpiar respaldos", Args: []string{"backups", "clean"}, ForceDry: true, Next: &real, After: afterBackups})
	case "r":
		return m.openBackups()
	case "esc", "q":
		m.screen = screenHome
	}
	return nil
}

func home(p string) string {
	if h, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, h) {
		return "~" + strings.TrimPrefix(p, h)
	}
	return p
}

func (m *model) viewBackups() string {
	s := &m.backups
	var b strings.Builder
	b.WriteString(sTitle.Render("Respaldos") + "\n")
	b.WriteString(sDim.Render("Lo que link, secrets y migrate guardaron antes de reemplazar algo. Nada se borra: limpiar = Papelera.") + "\n\n")
	if s.loading {
		b.WriteString(m.spin.View() + sDim.Render(" buscando respaldos…"))
		return withHelp(b.String(), "esc volver")
	}
	if s.err != nil {
		b.WriteString(sErr.Render("No pude listar los respaldos: " + s.err.Error()))
		return withHelp(b.String(), "r reintentar · esc volver")
	}
	if len(s.list) == 0 {
		b.WriteString(sOK.Render("✓ No hay respaldos."))
		return withHelp(b.String(), "esc volver")
	}
	maxRows := max(m.h-20-m.helpHeight(backupsHelp(s.list[s.cursor].Kind)), 4)
	start := max(0, min(s.cursor-maxRows/2, len(s.list)-maxRows))
	for i := start; i < len(s.list) && i < start+maxRows; i++ {
		it := s.list[i]
		kind := sDim.Render("archivo  ")
		name := home(it.Path)
		if it.Kind == "migrate" {
			kind = sAccent.Render("migración")
			name += "/"
		}
		row := sDim.Render(it.When()) + "  " + kind + "  "
		if i == s.cursor {
			b.WriteString(sCursor.Render("❯ ") + row + sSelected.Render(name) + "\n")
		} else {
			b.WriteString("  " + row + name + "\n")
		}
	}
	if len(s.list) > maxRows {
		b.WriteString(sDim.Render(fmt.Sprintf("  … %d en total", len(s.list))) + "\n")
	}
	if s.confirm {
		it := s.list[s.cursor]
		b.WriteString("\n" + sTitle.Render("¿Restaurar "+home(it.Dest)+" con la versión del "+it.When()+"?") + "\n")
		b.WriteString(sDim.Render("  Lo que hay ahora se respalda antes (o se quita, si es un symlink del repo).") + "\n")
		return withHelp(b.String(), "y sí · cualquier otra tecla cancela")
	}
	b.WriteString(m.viewFlash())
	b.WriteString(m.helpBox(b.String(), backupsHelp(s.list[s.cursor].Kind)))
	return withHelp(b.String(), "enter restaurar · t mandar los de +30 días a la Papelera · r recargar · esc volver")
}
