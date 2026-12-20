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

// Setting is one line of `dot macos --porcelain`.
type Setting struct {
	OK                              bool
	Group, Desc, Current, Want, Key string
}

func parseSettings(out string) []Setting {
	var list []Setting
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) >= 6 && (f[0] == "ok" || f[0] == "diff") {
			list = append(list, Setting{f[0] == "ok", f[1], f[2], f[3], f[4], f[5]})
		}
	}
	return list
}

type macosMsg struct {
	list []Setting
	err  error
}

func (e Engine) loadMacos() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, e.dot(), "macos", "--porcelain")
		cmd.Env = append(os.Environ(), "DOTFILES_PATH="+e.Path)
		out, err := cmd.Output()
		return macosMsg{parseSettings(string(out)), err}
	}
}

type macosState struct {
	loading bool
	err     error
	list    []Setting
	cursor  int
}

func (s *macosState) diffs() int {
	n := 0
	for _, it := range s.list {
		if !it.OK {
			n++
		}
	}
	return n
}

func (m *model) openMacos() tea.Cmd {
	m.macos = macosState{loading: true}
	m.screen = screenMacos
	return tea.Batch(m.eng.loadMacos(), m.spin.Tick)
}

func (m *model) onMacos(msg macosMsg) {
	s := &m.macos
	s.loading, s.list, s.err = false, msg.list, msg.err
	s.cursor = 0
	for i, it := range s.list { // start on the first difference
		if !it.OK {
			s.cursor = i
			break
		}
	}
}

func (m *model) macosKey(key string) tea.Cmd {
	s := &m.macos
	n := len(s.list)
	switch key {
	case "up", "k":
		if n > 0 {
			s.cursor = (s.cursor - 1 + n) % n
		}
	case "down", "j", "tab":
		if n > 0 {
			s.cursor = (s.cursor + 1) % n
		}
	case "a":
		if s.diffs() == 0 {
			m.flash = "Todo coincide con mac/defaults.txt: nada que aplicar."
			return nil
		}
		return m.startRun(RunSpec{Title: "Aplicando los ajustes del repo", Args: []string{"install", "macos"}, Total: 1, After: afterMacos})
	case "m":
		if n == 0 || s.list[s.cursor].OK {
			return nil
		}
		it := s.list[s.cursor]
		return m.startRun(RunSpec{Title: "Declarando tu valor de " + it.Desc, Args: []string{"macos", "keep", it.Key}, After: afterMacos})
	case "M":
		if s.diffs() == 0 {
			return nil
		}
		return m.startRun(RunSpec{Title: "Declarando los valores de este Mac", Args: []string{"macos", "keep", "--all"}, After: afterMacos})
	case "r":
		return m.openMacos()
	case "esc", "q":
		m.screen = screenHome
	}
	return nil
}

func (m *model) viewMacos() string {
	s := &m.macos
	var b strings.Builder
	b.WriteString(sTitle.Render("Ajustes de macOS") + "\n")
	b.WriteString(sDim.Render("Lo que dice mac/defaults.txt vs. lo que tiene este Mac.") + "\n\n")
	if s.loading {
		b.WriteString(m.spin.View() + sDim.Render(" leyendo defaults…"))
		return withHelp(b.String(), "esc volver")
	}
	if s.err != nil {
		b.WriteString(sErr.Render("No pude leer los ajustes: " + s.err.Error()))
		return withHelp(b.String(), "r reintentar · esc volver")
	}
	// Rows with their group headers, windowed around the cursor.
	type row struct {
		text   string
		cursor bool
	}
	var rows []row
	last := ""
	for i, it := range s.list {
		if it.Group != last {
			rows = append(rows, row{text: sStep.Render(it.Group)})
			last = it.Group
		}
		mark, val := sOK.Render("✓"), sDim.Render(it.Want)
		if !it.OK {
			mark, val = sWarn.Render("≠"), sWarn.Render(it.Current)+sDim.Render(" → repo: ")+it.Want
		}
		name := it.Desc
		if i == s.cursor {
			name = sSelected.Render(name)
		}
		rows = append(rows, row{text: mark + " " + name + "  " + val, cursor: i == s.cursor})
	}
	at := 0
	for i, r := range rows {
		if r.cursor {
			at = i
		}
	}
	maxRows := max(m.h-18-m.helpHeight(settingPanel(s.list[s.cursor])), 4)
	start := max(0, min(at-maxRows/2, len(rows)-maxRows))
	for i := start; i < len(rows) && i < start+maxRows; i++ {
		if rows[i].cursor {
			b.WriteString(sCursor.Render("❯ ") + rows[i].text + "\n")
		} else {
			b.WriteString("  " + rows[i].text + "\n")
		}
	}
	b.WriteString("\n")
	if d := s.diffs(); d > 0 {
		b.WriteString(sWarn.Render(fmt.Sprintf("%d de %d ajustes distintos.", d, len(s.list))) + "\n")
	} else {
		b.WriteString(sOK.Render(fmt.Sprintf("✓ Los %d ajustes coinciden con el repo.", len(s.list))) + "\n")
	}
	b.WriteString(m.viewFlash())
	b.WriteString(m.helpBox(b.String(), settingPanel(s.list[s.cursor])))
	return withHelp(b.String(), "a aplicar los del repo · m mantener el mío · M mantener todos los míos · r recargar · esc volver")
}
