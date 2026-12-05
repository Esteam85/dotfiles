# dotfiles

[![CI](https://github.com/Esteam85/dotfiles/actions/workflows/ci.yml/badge.svg)](https://github.com/Esteam85/dotfiles/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Esteam85/dotfiles)](https://github.com/Esteam85/dotfiles/releases)

Mi entorno de macOS (Apple Silicon) en un comando: zsh, git, Homebrew, macOS,
Docker/Colima, VS Code y Claude Code. Versionado con semver, idempotente y
pensado para mantenerse con IA.

## 🆕 Mac nueva

```sh
curl -fsSL https://raw.githubusercontent.com/Esteam85/dotfiles/main/bootstrap.sh | bash
```

Instala Xcode CLT, clona el repo por HTTPS (no necesita llave SSH), instala
Homebrew y todo lo demás. Opciones:

```sh
# Una versión específica
curl -fsSL …/bootstrap.sh | DOTFILES_REF=v1.0.0 bash
# Saltarse pasos
curl -fsSL …/bootstrap.sh | bash -s -- --skip macos,colima
```

Después: copia tu llave SSH (`~/.ssh/github-esteam85`) desde 1Password,
`gh auth login`, y corre `dot doctor`.

## 🔄 Mac que ya tiene los dotfiles

```sh
dot update
```

Hace `git pull`, actualiza submódulos y Oh My Zsh, instala lo nuevo del
Brewfile, re-enlaza symlinks, sincroniza extensiones de VS Code y te muestra el
CHANGELOG de lo que cambió. Cuando hay una versión nueva en GitHub, la terminal
te avisa al abrirse (se revisa en segundo plano una vez al día).

> **Viniendo de v0.x** (el `install.sh` antiguo): `cd ~/.dotfiles && git pull && ./install.sh`.
> Tus archivos previos quedan respaldados como `*.backup.<fecha>`.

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

### Configurar la Mac del trabajo

```sh
cd ~/.dotfiles && git pull
bin/dot profile work
# copia tus archivos privados a ~/.zshrc.local, ~/.gitconfig.local, ~/.Brewfile.local
./install.sh link && exec zsh && dot doctor
dot install bundle apps
```

## 🧰 `dot`

| Comando | Qué hace |
|---|---|
| `dot install [paso…]` | Setup completo o solo algunos pasos: `xcode brew submodules omz bundle link dirs macos apps colima vscode` |
| `dot update` | Trae la última versión y la aplica |
| `dot doctor [--ai]` | Revisa que todo esté bien; `--ai` le pide a Claude el diagnóstico y los comandos para arreglarlo |
| `dot link` | Solo symlinks (`symlinks/links.txt` + `profiles/<perfil>/links.txt`) |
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
