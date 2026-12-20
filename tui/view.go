package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func (m *model) View() string {
	if m.w == 0 {
		return ""
	}
	var body string
	switch m.screen {
	case screenSteps:
		body = m.viewSteps()
	case screenProfile:
		body = m.viewProfile()
	case screenRun:
		body = m.viewRun()
	case screenDrift:
		body = m.viewDrift()
	case screenBackups:
		body = m.viewBackups()
	case screenMacos:
		body = m.viewMacos()
	case screenCheat:
		body = m.viewCheat()
	case screenChanges:
		body = m.viewChanges()
	case screenApps:
		body = m.viewApps()
	default:
		body = m.viewHome()
	}
	return lipgloss.NewStyle().Padding(1, 2).Render(m.viewHeader() + "\n\n" + body)
}

func (m *model) viewHeader() string {
	s := m.status
	var badges []string
	if v := s["version"]; v != "" {
		badges = append(badges, sTitle.Render("dotfiles v"+v))
	} else {
		badges = append(badges, m.spin.View()+sDim.Render(" leyendo estado…"))
	}
	if p := s["profile"]; p != "" {
		badges = append(badges, sDim.Render("perfil ")+sAccent.Render(p))
	}
	if b := s["branch"]; b != "" {
		badges = append(badges, sDim.Render("rama ")+b)
	}
	switch s["sync"] {
	case "in-sync":
		badges = append(badges, sOK.Render("● al día con origin"))
	case "behind":
		badges = append(badges, sWarn.Render("● atrás de origin"))
	case "ahead":
		badges = append(badges, sOK.Render("● adelante de origin"))
	case "diverged":
		badges = append(badges, sErr.Render("● historial divergido"))
	}
	if s["latest"] != "" && s["latest"] != s["version"] {
		badges = append(badges, badge("v"+s["latest"]+" disponible", lipgloss.Color("#000"), cGreen))
	}
	if m.eng.DryRun {
		badges = append(badges, badge("DRY-RUN", lipgloss.Color("#000"), cYellow))
	}
	if s["macos"] != "" {
		badges = append(badges, sDim.Render("macOS "+s["macos"]+" · "+s["arch"]))
	}
	info := strings.Join(badges, sDim.Render("  ·  "))
	sub := sDim.Render("tu Mac, a tu manera")
	right := lipgloss.NewStyle().PaddingLeft(2).Render("\n" + sub + "\n\n" + wrap(info, m.w-34, "  ·  "))
	return lipgloss.JoinHorizontal(lipgloss.Top, renderLogo(), right)
}

// wrap keeps badges on screen in narrow terminals by breaking at separators.
func wrap(s string, width int, sep string) string {
	if width < 20 || lipgloss.Width(s) <= width {
		return s
	}
	sepR := sDim.Render(sep)
	parts := strings.Split(s, sepR)
	var lines []string
	cur := ""
	for _, p := range parts {
		switch {
		case cur == "":
			cur = p
		case lipgloss.Width(cur+sepR+p) > width:
			lines = append(lines, cur)
			cur = p
		default:
			cur += sepR + p
		}
	}
	return strings.Join(append(lines, cur), "\n")
}

func (m *model) notices() []string {
	s := m.status
	var out []string
	if s["sync"] == "diverged" {
		out = append(out, sErr.Render("⚠ Este clon tiene un historial distinto a GitHub (versión vieja de los dotfiles).")+
			"\n  "+sDim.Render("Usa ")+sAccent.Render("Migrar un Mac viejo")+sDim.Render(": respalda todo y lo deja como origin/main."))
	}
	if s["profile_saved"] == "0" {
		out = append(out, sAccent.Render("👋 Primera vez en este Mac.")+sDim.Render(" Elige ")+sTitle.Render("Instalar")+
			sDim.Render(": te pregunto el perfil y luego qué instalar."))
	}
	if s["latest"] != "" && s["latest"] != s["version"] && s["sync"] != "diverged" {
		out = append(out, sOK.Render("🆕 Hay una versión nueva (v"+s["latest"]+").")+sDim.Render(" Usa ")+sTitle.Render("Actualizar")+sDim.Render("."))
	}
	if n := s["dirty"]; n != "" && n != "0" {
		out = append(out, sWarn.Render("✎ "+n+" cambio(s) sin commitear en el repo.")+sDim.Render(" Revísalos en ")+sAccent.Render("Cambios del repo")+sDim.Render("."))
	}
	if m.stErr != nil && len(s) == 0 {
		out = append(out, sErr.Render("No pude leer el estado: "+m.stErr.Error()))
	}
	return out
}

func (m *model) viewHome() string {
	var b strings.Builder
	if n := m.notices(); len(n) > 0 {
		b.WriteString(sPanel.Render(strings.Join(n, "\n")) + "\n\n")
	}
	titleW := 0
	for _, it := range m.menu {
		titleW = max(titleW, lipgloss.Width(it.title))
	}
	for i, it := range m.menu {
		num := sDim.Render(fmt.Sprintf("%d ", i+1))
		title := it.title + strings.Repeat(" ", titleW-lipgloss.Width(it.title))
		desc := sDim.Render(it.desc)
		if it.title == "Migrar un Mac viejo" && m.status["sync"] == "diverged" {
			desc = sErr.Render(it.desc)
		}
		if i == m.cursor {
			b.WriteString(sCursor.Render("❯ ") + num + it.icon + " " + sSelected.Render(title) + "  " + desc)
		} else {
			b.WriteString("  " + num + it.icon + " " + title + "  " + desc)
		}
		b.WriteByte('\n')
	}
	b.WriteString(m.viewFlash())
	b.WriteString(m.helpBox(b.String(), menuHelp[m.menu[m.cursor].title]))
	return withHelp(b.String(), "↑/↓ mover · enter elegir · 1-9 atajo · d dry-run (vista previa) · s refrescar · q salir")
}

func (m *model) viewSteps() string {
	var b strings.Builder
	title := "¿Qué instalo?"
	if m.profile != "" {
		title += sDim.Render("  (perfil " + m.profile + ")")
	}
	b.WriteString(sTitle.Render(title) + "\n" + sDim.Render("Todo es idempotente: lo que ya está instalado se salta.") + "\n\n")
	for i, s := range m.steps {
		box := sDim.Render("[ ]")
		if m.selected[s] {
			box = sOK.Render("[✓]")
		}
		name := fmt.Sprintf("%-11s", s)
		line := box + " " + name + " " + sDim.Render(stepInfo[s])
		if i == m.stepCursor {
			line = sCursor.Render("❯ ") + box + " " + sSelected.Render(name) + " " + stepInfo[s]
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	n := 0
	for _, s := range m.steps {
		if m.selected[s] {
			n++
		}
	}
	b.WriteString("\n" + sAccent.Render(plural(n, "paso", "pasos")+" seleccionados"))
	if m.eng.DryRun {
		b.WriteString(sWarn.Render("  · dry-run: no cambia nada"))
	}
	b.WriteString(m.viewFlash())
	b.WriteString(m.helpBox(b.String(), stepHelp[m.steps[m.stepCursor]]))
	return withHelp(b.String(), "espacio marcar · a todos/ninguno · d dry-run (no cambia nada) · enter instalar · esc volver")
}

func (m *model) viewProfile() string {
	var b strings.Builder
	q := map[purpose]string{
		forInstall: "¿Qué perfil tiene este Mac?",
		forSwitch:  "Cambiar el perfil de este Mac",
		forMigrate: "¿Con qué perfil queda este Mac después de migrar?",
	}[m.purpose]
	b.WriteString(sTitle.Render(q) + "\n" + sDim.Render("El perfil elige profiles/<nombre>/: zsh, gitconfig, Brewfile y symlinks extra.") + "\n\n")
	desc := map[string]string{
		"personal": "tu Mac personal",
		"work":     "Mac del trabajo (lo de la empresa va en ~/.zshrc.local, nunca en el repo)",
	}
	for i, p := range m.profiles() {
		cur := ""
		if p == m.status["profile"] {
			cur = sDim.Render(" (actual)")
		}
		if i == m.profCursor {
			b.WriteString(sCursor.Render("❯ ") + sSelected.Render(p) + cur + "  " + desc[p] + "\n")
		} else {
			b.WriteString("  " + p + cur + "  " + sDim.Render(desc[p]) + "\n")
		}
	}
	b.WriteString(m.helpBox(b.String(), profileHelp[m.profiles()[m.profCursor]]))
	return withHelp(b.String(), "enter elegir · esc volver")
}

func (m *model) viewRun() string {
	r := m.run
	var b strings.Builder
	lg := &r.log

	// Title line.
	icon := m.spin.View()
	state := sDim.Render("corriendo…")
	end := time.Now()
	if r.done {
		end = r.end
		switch {
		case r.err != nil && r.spec.Doctor:
			icon, state = sWarn.Render("!"), sWarn.Render("encontró problemas")
		case r.err != nil:
			icon, state = sErr.Render("✗"), sErr.Render("falló: "+r.err.Error())
		case lg.Total(KindErr) > 0:
			icon, state = sWarn.Render("!"), sWarn.Render("terminó con errores")
		default:
			icon, state = sOK.Render("✓"), sOK.Render("listo")
		}
	}
	dry := ""
	if m.dry(r.spec) {
		dry = "  " + badge("DRY-RUN", lipgloss.Color("#000"), cYellow)
	}
	elapsed := ""
	if !r.start.IsZero() {
		elapsed = "  " + end.Sub(r.start).Round(time.Second).String()
	}
	b.WriteString(icon + " " + sTitle.Render(r.spec.Title) + dry + "  " + state + sDim.Render(elapsed) + "\n")
	b.WriteString(sDim.Render("$ dot "+strings.Join(r.spec.Args, " ")) + "\n")

	// Progress.
	if r.spec.Total > 0 {
		done := 0
		for _, s := range lg.Sections {
			if s.Done {
				done++
			}
		}
		pct := float64(done) / float64(r.spec.Total)
		if r.done && r.err == nil {
			pct = 1
		}
		b.WriteString(m.bar.ViewAs(min(pct, 1)) + sDim.Render(fmt.Sprintf("  %d/%d", min(done, r.spec.Total), r.spec.Total)) + "\n")
	}

	// Step checklist (compact), not for doctor, whose log already is the report.
	if !r.spec.Doctor && len(lg.Sections) > 0 {
		b.WriteByte('\n')
		secs := lg.Sections
		if len(secs) > 6 {
			b.WriteString(sDim.Render(fmt.Sprintf("  … %d pasos antes", len(secs)-6)) + "\n")
			secs = secs[len(secs)-6:]
		}
		for _, s := range secs {
			mark := m.spin.View()
			if s.Done || r.done {
				mark = map[Kind]string{KindOK: sOK.Render("✓"), KindWarn: sWarn.Render("!"), KindErr: sErr.Render("✗")}[s.Worst()]
			}
			extra := ""
			if n := s.Count(KindWarn); n > 0 {
				extra += sWarn.Render(fmt.Sprintf("  %d aviso(s)", n))
			}
			if n := s.Count(KindErr); n > 0 {
				extra += sErr.Render(fmt.Sprintf("  %d error(es)", n))
			}
			b.WriteString("  " + mark + " " + s.Title + extra + "\n")
		}
	}

	// Log.
	b.WriteByte('\n')
	b.WriteString(lipgloss.NewStyle().BorderLeft(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(cFaint).PaddingLeft(1).Render(m.vp.View()))
	b.WriteByte('\n')

	// Doctor remedies: pick one and press enter.
	if fixes := m.doctorFixes(); len(fixes) > 0 {
		b.WriteString("\n" + sTitle.Render("Arreglos") + sDim.Render("  (enter aplica el marcado y vuelve a revisar)") + "\n")
		for i, f := range fixes {
			if i >= 6 {
				b.WriteString(sDim.Render(fmt.Sprintf("  … y %d más", len(fixes)-6)) + "\n")
				break
			}
			mark := sWarn.Render("!")
			if f.Worst == KindErr {
				mark = sErr.Render("✗")
			}
			issue := f.Issues[0]
			if len(f.Issues) > 1 {
				issue += fmt.Sprintf(" (+%d)", len(f.Issues)-1)
			}
			if i == m.fixCursor {
				b.WriteString(sCursor.Render("❯ ") + mark + " " + sSelected.Render(f.Command) + sDim.Render("  ← "+issue) + "\n")
			} else {
				b.WriteString("  " + mark + " " + f.Command + sDim.Render("  ← "+issue) + "\n")
			}
		}
	}

	// Summary and keys.
	if r.done {
		ok, warn, errs := lg.Total(KindOK), lg.Total(KindWarn), lg.Total(KindErr)
		b.WriteString("\n" + sOK.Render(fmt.Sprintf("✓ %d", ok)) + "  " + sWarn.Render(fmt.Sprintf("! %d", warn)) + "  " + sErr.Render(fmt.Sprintf("✗ %d", errs)))
		if r.spec.Next != nil && r.err == nil {
			b.WriteString("\n\n" + sAccent.Render("Esto fue una vista previa. ") + sTitle.Render("¿Lo hago de verdad?") + sDim.Render("  y/enter sí · esc no"))
		}
	}
	b.WriteString(m.viewFlash())
	keys := "↑/↓ pgup/pgdn scroll · f seguir log · ctrl+c cancelar"
	if r.done {
		keys = "↑/↓ scroll · r repetir · esc volver"
		if r.spec.Doctor {
			keys = "pgup/pgdn scroll · a preguntarle a Claude · r repetir · esc volver"
			if len(m.doctorFixes()) > 0 {
				keys = "↑/↓ elegir arreglo · enter aplicar · pgup/pgdn scroll · a Claude · r repetir · esc volver"
			}
			if m.status["sync"] == "diverged" {
				keys += " · m migrar"
			}
		}
	}
	return withHelp(b.String(), keys)
}

// withHelp appends the key help one blank line below the body.
func withHelp(body, keys string) string {
	return strings.TrimRight(body, "\n") + "\n\n" + sHelp.Render(keys)
}

func (m *model) viewFlash() string {
	if m.flash == "" {
		return ""
	}
	return "\n" + sWarn.Render(m.flash)
}

func renderLine(l Line, width int) string {
	t := l.Text
	if w := width - 4; w > 10 && lipgloss.Width(t) > w {
		t = t[:min(len(t), w-1)] + "…"
	}
	switch l.Kind {
	case KindStep:
		return sStep.Render("▸ " + t)
	case KindOK:
		return sOK.Render("✓ ") + t
	case KindWarn:
		return sWarn.Render("! " + t)
	case KindErr:
		return sErr.Render("✗ " + t)
	case KindDry:
		return sWarn.Render("~ ") + sDim.Render(t)
	case KindBanner:
		return sAccent.Render(t)
	case KindInfo:
		return sDim.Render("  " + t)
	default:
		return sDim.Render("  " + t)
	}
}
