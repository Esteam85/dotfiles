package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// App is one line of `dot apps --porcelain`.
type App struct {
	State, Group, Ext, Want, WantName, Cur, CurName string
}

func parseApps(out string) []App {
	var list []App
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) >= 7 && (f[0] == "ok" || f[0] == "diff" || f[0] == "noapp") {
			list = append(list, App{f[0], f[1], f[2], f[3], f[4], f[5], f[6]})
		}
	}
	return list
}

type appsMsg struct {
	list []App
	err  error
}

func (e Engine) loadApps() tea.Cmd {
	return func() tea.Msg {
		out, err := e.capture("apps", "--porcelain")
		return appsMsg{parseApps(out), err}
	}
}

type appsState struct {
	loading bool
	err     error
	list    []App
	cursor  int
}

// diffs counts the extensions that do not open with the repo's app.
func (s *appsState) diffs() int {
	n := 0
	for _, it := range s.list {
		if it.State != "ok" {
			n++
		}
	}
	return n
}

// applicable counts the differences `dot install apps` can fix (the app is installed).
func (s *appsState) applicable() int {
	n := 0
	for _, it := range s.list {
		if it.State == "diff" {
			n++
		}
	}
	return n
}

func (m *model) openApps() tea.Cmd {
	m.apps = appsState{loading: true}
	m.screen = screenApps
	return tea.Batch(m.eng.loadApps(), m.spin.Tick)
}

func (m *model) appsKey(key string) tea.Cmd {
	s := &m.apps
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
		if s.applicable() == 0 {
			m.flash = "Nada que aplicar: no hay diferencias, o las apps del repo no están instaladas."
			return nil
		}
		return m.startRun(RunSpec{Title: "Aplicando las apps por defecto del repo", Args: []string{"install", "apps"}, Total: 1, After: afterApps})
	case "m":
		if n == 0 || s.list[s.cursor].State == "ok" || s.list[s.cursor].Cur == "none" {
			return nil
		}
		it := s.list[s.cursor]
		return m.startRun(RunSpec{Title: "Declarando " + it.CurName + " para ." + it.Ext, Args: []string{"apps", "keep", it.Ext}, After: afterApps})
	case "M":
		if s.diffs() == 0 {
			return nil
		}
		return m.startRun(RunSpec{Title: "Declarando las apps de este Mac", Args: []string{"apps", "keep", "--all"}, After: afterApps})
	case "r":
		return m.openApps()
	case "esc", "q":
		m.screen = screenHome
	}
	return nil
}

func (m *model) viewApps() string {
	s := &m.apps
	var b strings.Builder
	b.WriteString(sTitle.Render("Apps por defecto") + "\n")
	b.WriteString(sDim.Render("Qué app abre cada tipo de archivo: lo que dice el repo vs. este Mac.") + "\n\n")
	if s.loading {
		b.WriteString(m.spin.View() + sDim.Render(" preguntándole a macOS…"))
		return withHelp(b.String(), "esc volver")
	}
	if s.err != nil {
		b.WriteString(sErr.Render("No pude leer las apps: " + s.err.Error()))
		return withHelp(b.String(), "r reintentar · esc volver")
	}
	if len(s.list) == 0 {
		b.WriteString(sWarn.Render("mac/duti/default-app-extensions.sh no declara ninguna."))
		return withHelp(b.String(), "esc volver")
	}
	s.cursor = clamp(s.cursor, len(s.list))
	var rows []listRow
	last := ""
	for i, it := range s.list {
		if it.Group != last {
			rows = append(rows, listRow{text: sStep.Render(it.Group)})
			last = it.Group
		}
		mark, val := sOK.Render("✓"), sDim.Render(it.CurName)
		switch it.State {
		case "diff":
			mark, val = sWarn.Render("≠"), sWarn.Render(it.CurName)+sDim.Render(" → repo: ")+it.WantName
		case "noapp":
			mark, val = sErr.Render("!"), sWarn.Render(it.CurName)+sDim.Render(" → repo: ")+sErr.Render(it.WantName+" (no instalada)")
		}
		name := fmt.Sprintf(".%-6s", it.Ext)
		if i == s.cursor {
			name = sSelected.Render(name)
		}
		rows = append(rows, listRow{text: mark + " " + name + " " + val, cursor: i == s.cursor})
	}
	panel := appPanel(s.list[s.cursor])
	maxRows := max(m.h-18-m.helpHeight(panel), 4)
	b.WriteString(renderWindow(rows, maxRows) + "\n")
	if d := s.diffs(); d > 0 {
		b.WriteString(sWarn.Render(fmt.Sprintf("%d de %d extensiones abren con otra app.", d, len(s.list))) + "\n")
	} else {
		b.WriteString(sOK.Render(fmt.Sprintf("✓ Las %d extensiones abren con la app del repo.", len(s.list))) + "\n")
	}
	b.WriteString(m.viewFlash())
	b.WriteString(m.helpBox(b.String(), panel))
	return withHelp(b.String(), "a aplicar las del repo · m mantener la mía · M mantener todas las mías · r recargar · esc volver")
}

// appPanel explains the highlighted extension and what each key would do to it.
func appPanel(it App) string {
	what := extHelp[it.Ext]
	if what == "" {
		what = "Archivos ." + it.Ext + "."
	}
	switch it.State {
	case "ok":
		return what + "\nYa abre con " + it.CurName + ", igual que el repo."
	case "noapp":
		return what + "\nEl repo quiere " + it.WantName + " (" + it.Want + "), pero no está instalada en este Mac: instálala (Instalar → bundle) y luego pulsa «a». Hoy abre con " + it.CurName + "."
	}
	return what + "\nEste Mac lo abre con " + it.CurName + "; el repo dice " + it.WantName +
		". «a» aplica las del repo (todas las extensiones que difieren) · «m» conserva " + it.CurName + " y lo declara en mac/duti/default-app-extensions.sh."
}
