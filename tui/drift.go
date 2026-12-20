package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DriftItem is one line of `dot drift --porcelain`: "<extra|missing> <kind> <name>".
type DriftItem struct {
	State, Kind, Name string
}

func parseDrift(out string) []DriftItem {
	var items []DriftItem
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) == 3 && (f[0] == "extra" || f[0] == "missing") {
			items = append(items, DriftItem{f[0], f[1], f[2]})
		}
	}
	return items
}

type driftMsg struct {
	items []DriftItem
	err   error
}

func (e Engine) loadDrift() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, e.dot(), "drift", "--porcelain")
		cmd.Env = append(os.Environ(), "DOTFILES_PATH="+e.Path, "HOMEBREW_NO_AUTO_UPDATE=1")
		out, err := cmd.Output()
		return driftMsg{parseDrift(string(out)), err}
	}
}

type driftState struct {
	loading  bool
	err      error
	extras   []DriftItem
	missing  []DriftItem
	selected map[int]bool
	cursor   int
	asking   bool // choosing where to declare the selected extras
}

func (m *model) openDrift() tea.Cmd {
	m.drift = driftState{loading: true, selected: map[int]bool{}}
	m.screen = screenDrift
	return tea.Batch(m.eng.loadDrift(), m.spin.Tick)
}

func (m *model) onDrift(msg driftMsg) {
	d := &m.drift
	d.loading, d.err = false, msg.err
	d.extras, d.missing = nil, nil
	for _, it := range msg.items {
		if it.State == "extra" {
			d.extras = append(d.extras, it)
		} else {
			d.missing = append(d.missing, it)
		}
	}
}

func (m *model) driftKey(key string) tea.Cmd {
	d := &m.drift
	if d.asking {
		to := map[string]string{"s": "shared", "p": "profile", "l": "local"}[key]
		d.asking = false
		if to == "" {
			return nil
		}
		args := []string{"drift", "add", "--to", to}
		for i, it := range d.extras {
			if d.selected[i] {
				args = append(args, it.Kind+":"+it.Name)
			}
		}
		return m.startRun(RunSpec{Title: "Declarando en el repo", Args: args, After: afterDrift})
	}
	n := len(d.extras)
	switch key {
	case "up", "k":
		if n > 0 {
			d.cursor = (d.cursor - 1 + n) % n
		}
	case "down", "j", "tab":
		if n > 0 {
			d.cursor = (d.cursor + 1) % n
		}
	case " ", "x":
		if n > 0 {
			d.selected[d.cursor] = !d.selected[d.cursor]
		}
	case "a":
		all := m.countSelected() == n
		d.selected = map[int]bool{}
		for i := range d.extras {
			d.selected[i] = !all
		}
	case "enter":
		if m.countSelected() > 0 {
			d.asking = true
		} else {
			m.flash = "Marca con espacio lo que quieres declarar en el repo"
		}
	case "i":
		if len(d.missing) > 0 {
			return m.startRun(RunSpec{Title: "Instalando lo que falta", Args: []string{"install", "bundle", "vscode"}, Total: 2, Sudo: true, After: afterDrift})
		}
	case "r":
		return m.openDrift()
	case "esc", "q":
		m.screen = screenHome
	}
	return nil
}

func (m *model) countSelected() int {
	n := 0
	for _, v := range m.drift.selected {
		if v {
			n++
		}
	}
	return n
}

var kindLabel = map[string]string{"brew": "brew  ", "cask": "cask  ", "vscode": "vscode"}

func (m *model) viewDrift() string {
	d := &m.drift
	var b strings.Builder
	b.WriteString(sTitle.Render("Sincronizar este Mac con el repo") + "\n")
	b.WriteString(sDim.Render("Lo que instalaste a mano y no está en el repo, y lo que el repo tiene y aquí falta.") + "\n\n")
	if d.loading {
		b.WriteString(m.spin.View() + sDim.Render(" revisando Homebrew y VS Code…"))
		return withHelp(b.String(), "esc volver")
	}
	if d.err != nil {
		b.WriteString(sErr.Render("No pude calcular el drift: " + d.err.Error()))
		return withHelp(b.String(), "r reintentar · esc volver")
	}

	b.WriteString(sAccent.Render(fmt.Sprintf("Instalado aquí, no en el repo (%d)", len(d.extras))) + "\n")
	if len(d.extras) == 0 {
		b.WriteString(sOK.Render("  ✓ nada: el repo describe todo lo que instalaste") + "\n")
	}
	maxRows := max(m.h-22-m.helpHeight(driftHelp+"\n"+driftKeys), 4)
	start := max(0, min(d.cursor-maxRows/2, len(d.extras)-maxRows))
	for i := start; i < len(d.extras) && i < start+maxRows; i++ {
		it := d.extras[i]
		box := sDim.Render("[ ]")
		if d.selected[i] {
			box = sOK.Render("[✓]")
		}
		label := sDim.Render(kindLabel[it.Kind]) + " " + it.Name
		if i == d.cursor {
			b.WriteString(sCursor.Render("❯ ") + box + " " + sSelected.Render(kindLabel[it.Kind]+" "+it.Name) + "\n")
		} else {
			b.WriteString("  " + box + " " + label + "\n")
		}
	}
	if len(d.extras) > maxRows {
		b.WriteString(sDim.Render(fmt.Sprintf("  … %d en total", len(d.extras))) + "\n")
	}

	b.WriteString("\n" + sAccent.Render(fmt.Sprintf("En el repo, falta aquí (%d)", len(d.missing))) + "\n")
	if len(d.missing) == 0 {
		b.WriteString(sOK.Render("  ✓ nada") + "\n")
	}
	for _, kind := range []string{"brew", "cask", "vscode"} {
		var names []string
		for _, it := range d.missing {
			if it.Kind == kind {
				names = append(names, it.Name)
			}
		}
		if len(names) > 0 {
			line := strings.Join(names, " ")
			if w := m.w - 16; w > 20 && lipgloss.Width(line) > w {
				line = line[:w-1] + "…"
			}
			b.WriteString("  " + sWarn.Render(kindLabel[kind]) + " " + sDim.Render(line) + "\n")
		}
	}

	if d.asking {
		b.WriteString("\n" + sTitle.Render(fmt.Sprintf("¿Dónde declaro %s?", plural(m.countSelected(), "paquete", "paquetes"))) + "\n")
		b.WriteString("  " + sAccent.Render("s") + " Brewfile compartido (todas tus Macs)\n")
		b.WriteString("  " + sAccent.Render("p") + " Brewfile del perfil " + sTitle.Render(m.status["profile"]) + "\n")
		b.WriteString("  " + sAccent.Render("l") + " ~/.Brewfile.local (solo este Mac, fuera del repo)\n")
		b.WriteString(sDim.Render("  Las extensiones de VS Code siempre van a ides/vscode/extensions.txt") + "\n")
		return withHelp(b.String(), "s / p / l elegir · esc cancelar")
	}
	b.WriteString(m.viewFlash())
	b.WriteString(m.helpBox2(b.String(), driftHelp, driftKeys))
	keys := "espacio marcar · a todos · enter declarar en el repo · r recargar · esc volver"
	if len(d.missing) > 0 {
		keys = "espacio marcar · a todos · enter declarar · i instalar lo que falta · r recargar · esc volver"
	}
	return withHelp(b.String(), keys)
}
