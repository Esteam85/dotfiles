# dotfiles

[![CI](https://github.com/Esteam85/dotfiles/actions/workflows/ci.yml/badge.svg)](https://github.com/Esteam85/dotfiles/actions/workflows/ci.yml)
[![E2E macOS](https://github.com/Esteam85/dotfiles/actions/workflows/e2e-macos.yml/badge.svg)](https://github.com/Esteam85/dotfiles/actions/workflows/e2e-macos.yml)
[![Release](https://img.shields.io/github/v/release/Esteam85/dotfiles)](https://github.com/Esteam85/dotfiles/releases)

Mi entorno de macOS (Apple Silicon) en un comando: zsh, git, Homebrew, macOS,
Docker/Colima, VS Code y Claude Code. Versionado con semver, idempotente y
pensado para mantenerse con IA.

## 🆕 Mac nueva

```sh
curl -fsSL https://raw.githubusercontent.com/Esteam85/dotfiles/main/bootstrap.sh | bash
```

Instala Xcode CLT, clona el repo por HTTPS (no necesita llave SSH), baja la
TUI `dot-tui` de la última release y la abre: eliges perfil, marcas qué instalar
y ves cada paso avanzar en vivo. Sin terminal interactiva (o con argumentos) usa
el instalador clásico. Opciones:

```sh
# Una versión específica
curl -fsSL …/bootstrap.sh | DOTFILES_REF=v1.0.0 bash
# Saltarse pasos
curl -fsSL …/bootstrap.sh | bash -s -- --skip macos,colima
```

El paso `secrets` trae tu llave SSH y tus `~/.*.local` desde el gestor de
contraseñas del perfil (ver abajo). Después solo queda `gh auth login` y `dot doctor`.

Cada semana, en cada release y en cada PR que toca el instalador, GitHub Actions
corre este bootstrap en un macOS limpio y revisa que todo quede bien
(symlinks, zsh, la TUI, que cada paquete del Brewfile siga existiendo).

## 🔄 Mac que ya tiene los dotfiles

```sh
dot          # la TUI: Actualizar, Doctor, Perfil…
dot update   # lo mismo sin TUI
```

Hace `git pull`, actualiza submódulos y Oh My Zsh, instala lo nuevo del
Brewfile, re-enlaza symlinks, sincroniza extensiones de VS Code y te muestra el
CHANGELOG de lo que cambió. Cuando hay una versión nueva en GitHub, la terminal
te avisa al abrirse (se revisa en segundo plano una vez al día).

### 🧳 Mac con una versión vieja de los dotfiles

Si el clon es de antes de una reescritura del historial (o de v0.x), `git pull`
no sirve. Corre el mismo bootstrap de la Mac nueva: detecta el clon viejo,
**respalda todo** en `~/.local/state/dotfiles/migrate-<fecha>/` (todas las ramas
en `local.bundle`, cambios sin commitear en `uncommitted.patch`, archivos
sueltos en `untracked.tgz`), lo deja en `origin/main` y abre la TUI en
**Migrar**: eliges el perfil, ves una vista previa y confirmas.

```sh
curl -fsSL https://raw.githubusercontent.com/Esteam85/dotfiles/main/bootstrap.sh | bash
# o, si esa Mac ya tiene una versión con `dot migrate`:
dot migrate --profile work
```

`dot migrate` también borra los symlinks que apuntan a archivos que ya no
existen en el repo. Tus archivos previos quedan respaldados como `*.backup.<fecha>`.

## 💻 Perfiles: una config, varias Macs

| Perfil | Mac | Qué agrega |
|---|---|---|
| `personal` | la personal (por defecto) | AWS/k8s/Heroku, settings de Claude Code |
| `work` | la del trabajo | herramientas genéricas (pyenv, nvm); no linkea los settings de Claude Code |

Cada perfil tiene `zshrc.zsh`, `gitconfig`, `Brewfile` y `links.txt`. Se elige
una vez con `dot profile work` y queda guardado en `~/.config/dotfiles/profile`.

**Nada de empresas en el repo**: es público. Lo de cada empresa (identidad,
llaves, registries internos, CLIs y repos privados) vive solo en esa Mac:

| Archivo local | Para qué |
|---|---|
| `~/.zshrc.local` | variables, PATH, funciones y aliases del trabajo |
| `~/.gitconfig.local` | email y llave del trabajo, URLs, hooks |
| `~/.Brewfile.local` | paquetes que solo usa esa Mac |

### 🔐 Secretos: Bitwarden (personal) y 1Password (work)

`profiles/<perfil>/secrets.txt` dice qué gestor usa el perfil y qué archivos
trae: la llave SSH y los tres `~/.*.local`. En Bitwarden se guardan como notas
seguras y en 1Password como documentos, con nombres genéricos
(`dotfiles/zshrc.local`, …): el repo no sabe nada de tu empresa.

```sh
dot secrets        # qué hay en este Mac y qué falta
dot secrets push   # guarda los archivos de este Mac en el gestor (la primera vez)
dot secrets pull   # los restaura en un Mac nuevo (lo hace solo `dot install`)
```

Pide la contraseña maestra cuando hace falta; lo que ya existe y es distinto se
respalda como `*.backup.<fecha>`.

### Configurar la Mac del trabajo

```sh
cd ~/.dotfiles && git pull
bin/dot profile work
# copia tus archivos privados a ~/.zshrc.local, ~/.gitconfig.local, ~/.Brewfile.local
# (una sola vez; después: dot secrets push, y las próximas Macs los traen solas)
./install.sh link && exec zsh && dot doctor
dot install bundle apps
```

## ✨ La TUI

`dot` sin argumentos abre `dot-tui`, hecha en Go con
[Bubble Tea](https://github.com/charmbracelet/bubbletea):

- **Instalar**: checklist de pasos, barra de progreso y log en vivo.
- **Doctor**: cada problema trae su arreglo; eliges uno, Enter, y vuelve a revisar. Con `a` le pregunta a Claude.
- **Sincronizar**: lo que instalaste a mano y no está en el repo (Homebrew, casks, extensiones de VS Code): lo marcas y eliges si va al Brewfile compartido, al del perfil o a `~/.Brewfile.local`. También instala lo que el repo tiene y a ese Mac le falta.
- **Ajustes de macOS**: cada ajuste de `mac/defaults.txt` con su valor en este Mac; `a` aplica los del repo, `m`/`M` declaran los tuyos en el repo.
- **Respaldos**: los `*.backup.<fecha>` que dejan `link`/`secrets` y las carpetas de `migrate`; restauras con Enter (lo actual se respalda antes) y `t` manda los de más de 30 días a la Papelera.
- **Cambios del repo**: lo que cambió en `~/.dotfiles` sin commitear. Marcas archivos y commiteas solo esos (el hook revisa el formato y se firma como siempre), ves el diff con `v`, o descartas uno con `d` (antes guarda un parche en `~/.local/state/dotfiles/discarded/`). Nunca hace push. Avisa cuando un archivo del repo es el archivo vivo de una app (un symlink), que por eso cambia solo.
- **Apps por defecto**: qué app abre cada extensión (`.md`, `.json`, `.docx`…) según `mac/duti/default-app-extensions.sh` frente a este Mac; `a` aplica las del repo, `m`/`M` declaran las tuyas.
- **Chuleta**: tus alias, funciones y teclas (`dfu`, `ll`, `ask`, `Ctrl+G`…) con qué hace cada una y un ejemplo; `/` filtra.
- Cada pantalla con opciones trae un panel **ℹ** que explica la opción resaltada.
- **Actualizar**, **Perfil**, **Secretos**, **Re-enlazar**.
- **Migrar un Mac viejo** y **Desinstalar**: primero una vista previa (`--dry-run`), después confirmas.
- `d` activa el modo dry-run para todo; pide la contraseña de sudo una sola vez.

La TUI es solo la cara: todo lo hace el CLI en bash (`bin/dot` + `lib/`), así
que cada acción también se puede correr a mano o en scripts. El paso `tui` la
compila con Go si lo tienes, o baja el binario de la release.

## 🧰 `dot`

| Comando | Qué hace |
|---|---|
| `dot` | Abre la TUI (si está instalada; si no, la ayuda) |
| `dot install [paso…]` | Setup completo o solo algunos pasos: `xcode brew submodules omz bundle secrets tui link dirs macos apps colima vscode` |
| `dot update` | Trae la última versión y la aplica |
| `dot migrate [--profile p]` | Pone al día un clon viejo o divergido (respalda antes) |
| `dot doctor [--ai]` | Revisa que todo esté bien (incluso si el clon divergió); `--ai` le pide a Claude el diagnóstico y los comandos para arreglarlo |
| `dot status [--porcelain]` | Versión, perfil, rama y si el clon está al día con GitHub |
| `dot link` | Solo symlinks (`symlinks/links.txt` + `profiles/<perfil>/links.txt`) |
| `dot secrets [pull\|push]` | Llaves SSH y `~/.*.local` desde Bitwarden / 1Password |
| `dot backups [restore <path>\|clean]` | Lista, restaura o manda a la Papelera los respaldos |
| `dot macos [keep <key>\|--all]` | Ajustes de macOS (teclado, Dock, trackpad…) que difieren de `mac/defaults.txt`; `keep` declara los tuyos, `dot install macos` aplica los del repo |
| `dot cheatsheet [--check]` | Tus alias, funciones y teclas con qué hace cada una (`shell/cheatsheet.txt`); `--check` falla si defines uno y no lo documentas |
| `dot changes [diff <path>\|commit -m "msg" <path>…\|discard <path>]` | Cambios sin commitear del repo: ver, commitear solo lo que eliges, o revertir un archivo guardando antes su parche (un binario que una app reescribe sola, como la base de datos de una app enlazada, pide `--force`; la TUI nunca lo toca) |
| `dot apps [keep <ext>\|--all]` | Qué app abre cada extensión y cuáles difieren de `mac/duti/`; `keep` declara las tuyas, `dot install apps` aplica las del repo |
| `dot drift [add …]` | Qué instalaste a mano que no está en el repo (y al revés); `add` lo declara |
| `dot uninstall` | Quita los symlinks y restaura los backups (el repo, los paquetes y tus `*.local` quedan) |
| `dot profile [personal\|work]` | Ver o cambiar el perfil de esta Mac |
| `dot check` | ¿Hay una release nueva? |
| `dot release [auto\|patch\|minor\|major] [--push]` | Nueva versión semver: VERSION + CHANGELOG + tag firmado |
| `dot ai ["prompt"]` | Abre Claude Code dentro del repo, que ya conoce sus reglas |
| `dot --dry-run …` | Muestra qué haría sin tocar nada |

Todo es **idempotente**: correrlo dos veces no rompe nada y nunca borra: lo que
estorbe se respalda.

## 🤖 IA nativa

**En la terminal** (Claude Code, modelo Haiku para que sea rápido):

| | |
|---|---|
| `Ctrl+G` | Escribe lo que quieres en español (“borra las imágenes de docker sin usar”), presiona Ctrl+G y se convierte en el comando. Lo revisas y le das Enter |
| `ask "…"` | Respuesta corta en la terminal |
| `explain <cmd>` | Qué hace un comando y cada flag, avisando si es destructivo |
| `cmd 2>&1 \| why` | Explica un error y cómo arreglarlo |
| `aic` | Mensaje de commit (Conventional Commits) generado desde lo que está en stage, para revisarlo antes de commitear |
| `cl` / `clc` | `claude` / `claude --continue` |

**Para mantener el repo**: `CLAUDE.md` (y `AGENTS.md` para otros agentes)
explica la estructura y las reglas. Skills incluidas, desde `dot ai`:

- **add-tool**: “agrega htop a todas mis Macs” → lo pone en el lugar correcto y lo verifica.
- **sync-machine**: encuentra lo que instalaste a mano y no está en los dotfiles.
- **release**: propone el bump semver a partir de los commits y publica la versión.

**Claude Code versionado**: `claude/settings.json` y `claude/CLAUDE.md` se
enlazan a `~/.claude/`, así cada Mac tiene la misma configuración e instrucciones.

## 🏷️ Versionado

- [SemVer](https://semver.org) + [Conventional Commits](https://www.conventionalcommits.org):
  `feat:` → minor, `fix:` → patch, `feat!:` / `BREAKING CHANGE` → major.
- `dot release --push` crea el tag `vX.Y.Z`; GitHub Actions publica la Release con
  las notas del `CHANGELOG.md`.
- CI valida cada push/PR: shellcheck, sintaxis zsh y un smoke test de `dot` con un `$HOME` falso.
- Hooks locales: `pre-commit install --hook-type pre-commit --hook-type commit-msg`.

## 🔐 Local y privado

Nunca van al repo (es público):

- `~/.zshrc.local`, `~/.gitconfig.local`, `~/.Brewfile.local`: todo lo de empresas, tokens y cosas de una sola Mac.

## 📁 Estructura

```
bin/dot              CLI
lib/                 pasos de instalación y symlinks
bootstrap.sh         instalador para Mac nueva
shell/               zsh (.zshenv, .zprofile, .zshrc), aliases, funciones, IA
git/                 .gitconfig, ignore global, allowed_signers
profiles/            capa por Mac: personal, work (genéricos)
mac/                 Brewfile, defaults de macOS, duti, AeroSpace, Colima, plugins de OMZ
ides/vscode/         settings + extensiones
claude/              config global de Claude Code
.claude/skills/      skills para mantener este repo
symlinks/links.txt   qué se enlaza y dónde
```
