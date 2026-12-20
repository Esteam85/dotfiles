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
	"Cambios del repo":        "Lo que cambió en ~/.dotfiles y aún no está en un commit. Marca archivos y commitea solo esos (el hook revisa el formato y se firma como siempre), mira el diff o descarta uno (antes guardo un parche). Nunca hace push. Comando: dot changes.",
	"Apps por defecto":        "Qué app abre cada tipo de archivo (.md, .json, .docx…) según mac/duti/ frente a lo que tiene este Mac. Puedes aplicar las del repo o conservar las tuyas y declararlas. Comando: dot apps.",
	"Chuleta":                 "Tus alias, funciones y teclas (dfu, ll, ask, Ctrl+G…) con qué hace cada una y un ejemplo. «/» filtra. No cambia nada. Comando: dot cheatsheet.",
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
	driftHelp = "Cada fila es algo instalado aquí que el repo no declara. Márcalo con espacio y enter para anotarlo en el Brewfile (o en extensions.txt si es de VS Code): así tus otros Macs también lo tendrán."
	driftKeys = "brew = programa de terminal · cask = app · vscode = extensión · «i» instala lo que el repo tiene y aquí falta."
)

func backupsHelp(kind string) string {
	if kind == "migrate" {
		return "Copia completa de un clon viejo guardada por dot migrate. No se restaura desde aquí: está en la carpeta indicada y la recuperas a mano."
	}
	return "Copia de un archivo que dot reemplazó (al enlazar, bajar secretos o restaurar). Enter lo devuelve a su lugar; antes respalda lo que haya ahora."
}

// What each mac/defaults.txt setting does, keyed by its `defaults` key.
var settingHelp = map[string]string{
	"KeyRepeat":                            "Qué tan rápido se repite una tecla al mantenerla pulsada. Se mide en pasos de 15 ms: menor = más rápido (1 es más rápido que lo que deja elegir el panel de Ajustes). Puede pedir cerrar sesión para notarse.",
	"InitialKeyRepeat":                     "Cuánto esperas con la tecla pulsada antes de que empiece a repetirse. Pasos de 15 ms: 12 son 180 ms. Menor = empieza antes. Puede pedir cerrar sesión para notarse.",
	"AppleKeyboardUIMode":                  "Acceso total con teclado: con 3, la tecla Tab mueve el foco por TODOS los controles (botones, listas, casillas) y no solo por los campos de texto.",
	"com.apple.keyboard.fnState":           "Qué hacen F1–F12. Con false funcionan como teclas especiales (brillo, volumen…) y necesitas Fn para usarlas como F1–F12; con true es al revés.",
	"NSAutomaticSpellingCorrectionEnabled": "Corrección ortográfica automática al escribir. En false, macOS no te cambia las palabras por su cuenta (útil si escribes código o en dos idiomas).",
	"Clicking":                             "Tocar el trackpad una vez cuenta como clic, sin tener que presionarlo. La fila «(Bluetooth)» es lo mismo para un Magic Trackpad externo.",
	"TrackpadThreeFingerDrag":              "Mover ventanas y seleccionar texto arrastrando con tres dedos, sin mantener el clic pulsado. La fila «(Bluetooth)» es lo mismo para un Magic Trackpad externo.",
	"autohide":                             "El Dock se esconde y solo aparece cuando llevas el mouse al borde de la pantalla. Libera espacio.",
	"autohide-time-modifier":               "Duración de la animación al esconder o mostrar el Dock, en segundos. 0.1 es casi instantánea (lo normal es medio segundo).",
	"autohide-delay":                       "Espera antes de que el Dock aparezca al acercar el mouse al borde, en segundos. 0 = aparece al instante (lo normal es medio segundo).",
	"autohide-fullscreen-delayed":          "En apps a pantalla completa, false hace que el Dock aparezca sin esa espera extra.",
	"tilesize":                             "Tamaño de los iconos del Dock en píxeles (lo normal es 48; el máximo es 128).",
	"AppleShowAllFiles":                    "Muestra los archivos ocultos (los que empiezan con punto, como .zshrc) en el Finder. Se puede alternar con Cmd+Shift+. cuando quieras.",
	"NSStatusItemSelectionPadding":         "Espacio de relleno alrededor de cada icono de la barra de menú, en píxeles (lo normal es 16). Menor = iconos más juntos; caben más, útil con el notch. Puede pedir cerrar sesión.",
	"NSStatusItemSpacing":                  "Separación entre los iconos de la barra de menú, en píxeles (lo normal es 16). Menor = iconos más juntos. Puede pedir cerrar sesión.",
}

// settingPanel is the help for the highlighted macOS setting: what it does and
// what each key would do to it.
func settingPanel(it Setting) string {
	text := settingHelp[it.Key]
	if text == "" {
		text = "Ajuste de mac/defaults.txt (clave " + it.Key + ")."
	}
	if it.OK {
		return text + "\nYa coincide con el repo (" + it.Want + ")."
	}
	return text + "\nEste Mac: " + it.Current + " · repo: " + it.Want +
		". «a» aplica el del repo (todos los ajustes distintos) · «m» conserva el tuyo y lo declara en mac/defaults.txt."
}

// helpHeight is the number of lines helpBox takes, so lists can leave room for it.
func (m *model) helpHeight(text string) int {
	if text == "" {
		return 0
	}
	w := max(min(m.w-8, 100), 30)
	return lipgloss.Height(sPanel.Width(w).Render(sAccent.Render("ℹ ")+sDim.Render(text))) + 1
}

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

// What each file extension in mac/duti/default-app-extensions.sh is.
var extHelp = map[string]string{
	"yaml": "Configuración en YAML (docker-compose, GitHub Actions, Kubernetes…).",
	"txt":  "Texto plano.",
	"csv":  "Tablas de texto separadas por comas.",
	"md":   "Documentos Markdown (README, notas).",
	"json": "Datos y configuración en JSON.",
	"py":   "Código Python.",
	"odt":  "Documento de texto de LibreOffice Writer (OpenDocument).",
	"ott":  "Plantilla de documento de Writer.",
	"odm":  "Documento maestro de Writer (reúne varios documentos).",
	"otm":  "Plantilla de documento maestro de Writer.",
	"fodt": "Documento de Writer en un solo archivo XML plano.",
	"docx": "Documento de Word.",
	"docm": "Documento de Word con macros.",
	"dotx": "Plantilla de Word.",
	"dotm": "Plantilla de Word con macros.",
	"rtf":  "Texto con formato básico (Rich Text Format).",
	"wpd":  "Documento de WordPerfect (formato antiguo).",
	"wps":  "Documento de Microsoft Works (formato antiguo).",
	"wri":  "Documento de Windows Write (formato antiguo).",
	"ods":  "Hoja de cálculo de LibreOffice Calc.",
	"ots":  "Plantilla de hoja de cálculo de Calc.",
	"fods": "Hoja de Calc en un solo archivo XML plano.",
	"xls":  "Hoja de cálculo de Excel (formato antiguo).",
	"xlt":  "Plantilla de Excel (formato antiguo).",
	"xlsx": "Hoja de cálculo de Excel.",
	"xlsm": "Hoja de Excel con macros.",
	"xlsb": "Hoja de Excel en formato binario.",
	"xltx": "Plantilla de Excel.",
	"xltm": "Plantilla de Excel con macros.",
	"dif":  "Tabla en Data Interchange Format, un intercambio antiguo entre hojas de cálculo.",
	"slk":  "Hoja de cálculo en formato SYLK (antiguo).",
	"dbf":  "Base de datos dBase (formato antiguo).",
	"key":  "Presentación de Keynote.",
	"odp":  "Presentación de LibreOffice Impress.",
	"otp":  "Plantilla de presentación de Impress.",
	"fodp": "Presentación de Impress en un solo archivo XML plano.",
	"pptx": "Presentación de PowerPoint.",
	"pptm": "Presentación de PowerPoint con macros.",
	"potx": "Plantilla de PowerPoint.",
	"potm": "Plantilla de PowerPoint con macros.",
	"odg":  "Dibujo o diagrama de LibreOffice Draw.",
	"otg":  "Plantilla de dibujo de Draw.",
	"fodg": "Dibujo de Draw en un solo archivo XML plano.",
	"vsd":  "Diagrama de Visio (formato antiguo).",
	"vsdx": "Diagrama de Visio.",
	"vsdm": "Diagrama de Visio con macros.",
	"dxf":  "Dibujo CAD en el formato de intercambio de AutoCAD.",
	"emf":  "Imagen vectorial de Windows (Enhanced Metafile).",
	"wmf":  "Imagen vectorial de Windows (Metafile).",
	"odf":  "Fórmula matemática de LibreOffice Math.",
	"odb":  "Base de datos de LibreOffice Base.",
	"odc":  "Gráfico de LibreOffice.",
	"oxt":  "Extensión de LibreOffice.",
	"pub":  "Publicación de Microsoft Publisher.",
	"hwp":  "Documento de Hangul Word Processor (procesador de texto coreano).",
}
