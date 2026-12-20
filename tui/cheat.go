package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Cheat is one line of `dot cheatsheet --porcelain`.
type Cheat struct {
	Group, Name, Desc, Example string
}

func parseCheat(out string) []Cheat {
	var list []Cheat
	for _, line := range strings.Split(out, "\n") {
		f := strings.SplitN(line, "\t", 4)
		if len(f) == 4 {
			list = append(list, Cheat{f[0], f[1], f[2], f[3]})
		}
	}
	return list
}

type cheatMsg struct {
	list []Cheat
	err  error
}

func (e Engine) loadCheat() tea.Cmd {
	return func() tea.Msg {
		out, err := e.capture("cheatsheet", "--porcelain")
		return cheatMsg{parseCheat(out), err}
	}
}

type cheatState struct {
	loading   bool
	err       error
	list      []Cheat
	cursor    int
	filtering bool
	input     textinput.Model
}

// visible is the list narrowed by the filter text (name, description or group).
func (s *cheatState) visible() []Cheat {
	q := strings.ToLower(strings.TrimSpace(s.input.Value()))
	if q == "" {
		return s.list
	}
	var out []Cheat
	for _, c := range s.list {
		if strings.Contains(strings.ToLower(c.Name+" "+c.Desc+" "+c.Group), q) {
			out = append(out, c)
		}
	}
	return out
}

func (m *model) openCheat() tea.Cmd {
	in := textinput.New()
	in.Prompt = "/ "
	in.Placeholder = "filtrar por nombre o por lo que hace"
	in.CharLimit = 60
	m.cheat = cheatState{loading: true, input: in}
	m.screen = screenCheat
	return tea.Batch(m.eng.loadCheat(), m.spin.Tick)
}

func (m *model) cheatKey(k tea.KeyMsg) tea.Cmd {
	s := &m.cheat
	key := k.String()
	if s.filtering {
		switch key {
		case "enter":
			s.filtering = false
			s.input.Blur()
		case "esc":
			s.filtering = false
			s.input.Blur()
			s.input.SetValue("")
		case "up", "down":
			s.cursor = clamp(s.cursor+map[string]int{"up": -1, "down": 1}[key], len(s.visible()))
		default:
			var cmd tea.Cmd
			s.input, cmd = s.input.Update(k)
			s.cursor = clamp(s.cursor, len(s.visible()))
			return cmd
		}
		s.cursor = clamp(s.cursor, len(s.visible()))
		return nil
	}
	n := len(s.visible())
	switch key {
	case "up", "k":
		if n > 0 {
			s.cursor = (s.cursor - 1 + n) % n
		}
	case "down", "j", "tab":
		if n > 0 {
			s.cursor = (s.cursor + 1) % n
		}
	case "/":
		s.filtering = true
		return s.input.Focus()
	case "r":
		return m.openCheat()
	case "esc", "q":
		if s.input.Value() != "" { // first esc clears the filter
			s.input.SetValue("")
			s.cursor = 0
			return nil
		}
		m.screen = screenHome
	}
	return nil
}

func clamp(i, n int) int {
	return max(0, min(i, n-1))
}

func (m *model) viewCheat() string {
	s := &m.cheat
	var b strings.Builder
	b.WriteString(sTitle.Render("Chuleta") + "\n")
	b.WriteString(sDim.Render("Tus alias, funciones y teclas: lo que escribes en la terminal y qué hace.") + "\n\n")
	if s.loading {
		b.WriteString(m.spin.View() + sDim.Render(" leyendo shell/cheatsheet.txt…"))
		return withHelp(b.String(), "esc volver")
	}
	if s.err != nil {
		b.WriteString(sErr.Render("No pude leer la chuleta: " + s.err.Error()))
		return withHelp(b.String(), "r reintentar · esc volver")
	}
	list := s.visible()
	if s.filtering || s.input.Value() != "" {
		b.WriteString(s.input.View() + "\n\n")
	}
	if len(list) == 0 {
		b.WriteString(sWarn.Render("Nada coincide con «" + s.input.Value() + "»."))
		return withHelp(b.String(), "esc borrar el filtro")
	}
	s.cursor = clamp(s.cursor, len(list))
	var rows []listRow
	last := ""
	for i, c := range list {
		if c.Group != last {
			rows = append(rows, listRow{text: sStep.Render(c.Group)})
			last = c.Group
		}
		name := fmt.Sprintf("%-12s", c.Name)
		if i == s.cursor {
			name = sSelected.Render(name)
		}
		rows = append(rows, listRow{text: name + " " + sDim.Render(c.Desc), cursor: i == s.cursor})
	}
	maxRows := max(m.h-17-m.helpHeight(cheatPanel(list[s.cursor])), 4)
	b.WriteString(renderWindow(rows, maxRows))
	b.WriteString(sDim.Render(fmt.Sprintf("\n%d de %d", len(list), len(s.list))) + "\n")
	b.WriteString(m.helpBox(b.String(), cheatPanel(list[s.cursor])))
	keys := "↑/↓ mover · / filtrar · r recargar · esc volver"
	if s.filtering {
		keys = "escribe para filtrar · enter fijar el filtro · esc borrarlo"
	}
	return withHelp(b.String(), keys)
}

// cheatPanel explains the highlighted shortcut with its example.
func cheatPanel(c Cheat) string {
	text := c.Desc + "."
	if c.Example != "" {
		text = strings.TrimRight(c.Desc, ".") + ".\nPruébalo: " + c.Example
	}
	if strings.HasPrefix(c.Name, "Ctrl+") || strings.HasPrefix(c.Name, "Alt+") {
		text += "\nEs una tecla: se pulsa en el prompt, no se escribe."
	}
	return text
}
