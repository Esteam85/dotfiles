package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Explanations shown in an ℹ panel under every menu, for the highlighted option.
// Keep them factual: they describe what the matching `dot` command really does.

var menuHelp = map[string]string{
	"Instalar":                "Te deja elegir pasos (Homebrew, paquetes, symlinks, ajustes de macOS…) y corre solo esos. Es seguro repetirlo: lo que ya está listo se salta. Comando: dot install <pasos>.",
	"Actualizar":              "git pull del repo y luego pone al día submódulos, Oh My Zsh, paquetes del Brewfile, esta TUI, symlinks y extensiones de VS Code. Pide tu contraseña de sudo. Comando: dot update.",
	"Doctor":                  "Solo revisa, no cambia nada: symlinks, shell, git, llave de firma, secretos, ajustes. Si algo falla, te ofrece el arreglo con una tecla. Comando: dot doctor.",
	"Sincronizar":             "Compara lo que instalaste a mano (brew, apps, extensiones de VS Code) con lo que declara el repo. Puedes declarar en el repo lo que te sobra, o instalar lo que te falta. Comando: dot drift.",
	"Migrar un Mac viejo":     "Para un clon con historial viejo (el Doctor avisa «divergido»). Primero muestra una vista previa; luego respalda todo, lo deja igual que origin/main y limpia symlinks viejos. Comando: dot migrate.",
	"Perfil":                  "Un perfil es la capa por máquina: zshrc, gitconfig y Brewfile extra (personal o work). Cambiarlo lo guarda en ~/.config/dotfiles/profile y re-enlaza los symlinks; sus paquetes los instalas después con Instalar → bundle. Comando: dot profile.",
	"Secretos":                "Tus llaves SSH y ~/.zshrc.local viven en Bitwarden/1Password, no en el repo. Aquí ves el estado; [t] las baja a este Mac y [s] sube las de este Mac. Pide tu contraseña maestra. Comando: dot secrets.",
	"Re-enlazar symlinks":     "Recrea los symlinks de tu carpeta personal hacia el repo (.zshrc, .gitconfig, config de Claude…). Si ya había un archivo de verdad, lo respalda como *.backup.<fecha>. Comando: dot link.",
	"Ajustes de macOS":        "Muestra qué ajustes (teclado, Dock, trackpad…) difieren de mac/defaults.txt. Puedes aplicar los del repo o conservar el tuyo y declararlo en el repo. Comando: dot macos.",
	"Respaldos":               "Lista los archivos *.backup.* y las migraciones que dot guardó antes de reemplazar algo. Puedes restaurar uno, o mandar los de +30 días a la Papelera. Nunca borra de verdad. Comando: dot backups.",
	"Desinstalar":             "Quita los symlinks y restaura tus archivos originales desde los backups. No desinstala apps ni borra el repo. Antes te enseña una vista previa. Comando: dot uninstall.",
	"Abrir Claude en el repo": "Abre Claude Code dentro de ~/.dotfiles, con las reglas del repo (CLAUDE.md) cargadas. Útil para pedirle cambios a tus dotfiles. Comando: dot ai.",
	"Salir":                   "Cierra la TUI. También funciona q o esc.",
}

var stepHelp = map[string]string{
	"xcode":      "Herramientas de línea de comandos de Apple (git, compiladores). Homebrew las necesita. Si faltan, se abre un instalador de Apple: termínalo y vuelve a correr Instalar.",
	"brew":       "Instala Homebrew, el gestor de paquetes de macOS, si no lo tienes.",
	"submodules": "Descarga los plugins de zsh que el repo trae como submódulos de git.",
	"omz":        "Instala Oh My Zsh (el framework del shell) sin pisar tu .zshrc.",
	"bundle":     "Instala todo lo del Brewfile (mac/brew/Brewfile más el de tu perfil): programas de terminal y apps. Suele ser el paso más largo.",
	"secrets":    "Baja tus llaves SSH y ~/.*.local desde el gestor de contraseñas. Pide la master password, así que corre al final en la terminal normal.",
	"tui":        "Instala dot-tui, esta pantalla, en ~/.local/bin.",
	"link":       "Crea los symlinks desde tu carpeta personal hacia el repo. Lo que ya existía se respalda como *.backup.<fecha>.",
	"dirs":       "Crea ~/Development, ~/go/bin, ~/.kube y ~/.aws si faltan. No toca lo que ya existe.",
	"macos":      "Aplica mac/defaults.txt (Dock, teclado, trackpad…) y reinicia Dock y Finder para que se note.",
	"apps":       "Con duti, fija qué app abre cada extensión (por ejemplo .md y .json con VS Code). Requiere que esas apps estén instaladas.",
	"colima":     "Prepara Colima, la máquina virtual que corre Docker en tu Mac. Nunca borra una existente.",
	"vscode":     "Instala las extensiones de VS Code listadas en ides/vscode/extensions.txt. Las que ya tienes se saltan.",
}

var profileHelp = map[string]string{
	"personal": "Usa profiles/personal/: zshrc, gitconfig, Brewfile y secretos de tu Mac personal (Bitwarden).",
	"work":     "Usa profiles/work/: lo mismo pero para el Mac del trabajo (1Password). Lo propio de la empresa va en ~/.zshrc.local, nunca en el repo.",
}

const (
	driftHelp = "Cada fila es algo instalado aquí que el repo no declara. Márcalo con espacio y pulsa enter para anotarlo en el Brewfile (brew/cask) o en extensions.txt (VS Code); así tus otros Macs también lo tendrán. Lo que no marques se queda como está."
	driftKeys = "brew = programa de terminal · cask = app con interfaz · vscode = extensión. «i» instala lo que el repo tiene y aquí falta."
)

func backupsHelp(kind string) string {
	if kind == "migrate" {
		return "Copia completa de un clon viejo guardada por dot migrate. No se restaura desde aquí: está en la carpeta indicada y la recuperas a mano."
	}
	return "Copia de un archivo que dot reemplazó (al enlazar, bajar secretos o restaurar). Enter lo devuelve a su lugar; antes respalda lo que haya ahora."
}

const macosHelp = "≠ significa que este Mac difiere del repo (tu valor → el valor del repo). «a» aplica TODOS los valores del repo; «m» conserva el tuyo en el ajuste resaltado y lo declara en mac/defaults.txt; «M» lo hace con todos. ✓ = ya coincide."

// helpBox renders an explanation panel under `body`. It hides itself when it
// would not fit, so the menu above never scrolls off screen.
func (m *model) helpBox(body, text string) string {
	if text == "" {
		return ""
	}
	w := max(min(m.w-8, 100), 30)
	box := sPanel.Width(w).Render(sAccent.Render("ℹ ") + sDim.Render(text))
	// header(5) + gap(2) + padding(2) + footer help(2) + blank line before the box(1)
	if 12+strings.Count(body, "\n")+lipgloss.Height(box) > m.h {
		return ""
	}
	return "\n" + box + "\n"
}

// helpBox2 is helpBox with an extra line.
func (m *model) helpBox2(body, text, extra string) string {
	if extra == "" {
		return m.helpBox(body, text)
	}
	return m.helpBox(body, text+"\n"+extra)
}
