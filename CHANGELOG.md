# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com) and the project uses
[Semantic Versioning](https://semver.org). New entries are generated from
Conventional Commits by `dot release`.












## [v1.8.1](https://github.com/Esteam85/dotfiles/compare/v1.8.0...HEAD) (2026-12-20)

### Fixes

* **links:** stop versioning the Rocket database
([5aebbb9](https://github.com/Esteam85/dotfiles/commit/5aebbb937f2b5757e547e9235266420524a205d0))

## [v1.8.0](https://github.com/Esteam85/dotfiles/compare/v1.7.0...HEAD) (2026-12-20)

### Features

* **links:** retire the Rocket database link instead of versioning a live file
([558068c](https://github.com/Esteam85/dotfiles/commit/558068c6ea0933240b63a79a77055b7364fe4446))

## [v1.7.0](https://github.com/Esteam85/dotfiles/compare/v1.6.1...HEAD) (2026-12-20)

### Features

* **tui:** add Chuleta, Cambios del repo and Apps por defecto screens
([96b681d](https://github.com/Esteam85/dotfiles/commit/96b681d242a807f19c87d2fbee2fcafefcdc05d5))
* **cli:** add dot cheatsheet, dot changes and dot apps
([2b1e25e](https://github.com/Esteam85/dotfiles/commit/2b1e25e87e0ca5ffa1e626cc9202d7550186da1c))

### Fixes

* **changes:** handle renames, refuse impossible discards and guard live
binaries
([89d594a](https://github.com/Esteam85/dotfiles/commit/89d594a10b0369c260b59f44c47ec11019ca9a13))

## [v1.6.1](https://github.com/Esteam85/dotfiles/compare/v1.6.0...HEAD) (2026-12-20)

### Fixes

* **tui:** keep room for the info panel on long lists
([dd3d121](https://github.com/Esteam85/dotfiles/commit/dd3d12185a63513812c999af2195c32d79910b7d))

## [v1.6.0](https://github.com/Esteam85/dotfiles/compare/v1.5.0...HEAD) (2026-12-20)

### Features

* **tui:** explain each macOS setting in the Ajustes screen
([71ebe8b](https://github.com/Esteam85/dotfiles/commit/71ebe8b430b2c3ac302c5187224b7d050322faec))

### Fixes

* **macos:** describe the fnState setting by what it does
([cfd647a](https://github.com/Esteam85/dotfiles/commit/cfd647a005c1d3df41c6c8f08831d0565765e00b))

## [v1.5.0](https://github.com/Esteam85/dotfiles/compare/v1.4.0...HEAD) (2026-12-20)

### Features

* **tui:** explain the highlighted option in every menu
([9bcec7c](https://github.com/Esteam85/dotfiles/commit/9bcec7c560e3e95b9ee61509d4b7665bbf537d9b))

### Fixes

* **tui:** run interactive commands on their own screen
([4983fb5](https://github.com/Esteam85/dotfiles/commit/4983fb5a5f73e4dd3c5928e182c22a8d17b72ba2))
* **secrets:** show optional *.local files as info in dot secrets status
([b9dedbf](https://github.com/Esteam85/dotfiles/commit/b9dedbfb176a4bb0ceec6114b354c574bcc4c929))

## [v1.4.0](https://github.com/Esteam85/dotfiles/compare/v1.3.0...HEAD) (2026-12-06)

### Features

* **tui:** add an Ajustes de macOS screen
([2ebe31a](https://github.com/Esteam85/dotfiles/commit/2ebe31acc2af8ed7873a62cd220ea35b5c54e30b))
* **macos:** declare settings in a table and compare them with dot macos
([336158c](https://github.com/Esteam85/dotfiles/commit/336158c4d68f5c85c009fd4a9b1075deb4e35840))
* **tui:** add a Respaldos screen
([370382b](https://github.com/Esteam85/dotfiles/commit/370382b7d74fc51c8aaf0cb1c9d3632892d9b0dd))
* **backups:** list, restore and trash the dotfiles' backups
([ca95d33](https://github.com/Esteam85/dotfiles/commit/ca95d3320590a8c9edb3af5dde8937b4340df6b4))

## [v1.3.0](https://github.com/Esteam85/dotfiles/compare/v1.2.1...HEAD) (2026-12-05)

### Features

* **tui:** one-key doctor fixes and a Sincronizar screen
([6a7e714](https://github.com/Esteam85/dotfiles/commit/6a7e71404878ca6fdcfaf4d38818b4da7e395a9f))
* **drift:** find packages installed by hand and declare them
([577f53a](https://github.com/Esteam85/dotfiles/commit/577f53a9cf3bfd07a835886ba03358e8dd682149))
* **doctor:** suggest a fix for every failed check
([c60d330](https://github.com/Esteam85/dotfiles/commit/c60d330220396c9d5f0bd31513496200a5befbf3))

## [v1.2.1](https://github.com/Esteam85/dotfiles/compare/v1.2.0...HEAD) (2026-12-05)

### Fixes

* **tui:** fall back to the latest dot-tui while a release is still building
([6e1d307](https://github.com/Esteam85/dotfiles/commit/6e1d3075fce8e2e723d3668225cb25bfc55b1e2f))

## [v1.2.0](https://github.com/Esteam85/dotfiles/compare/v1.1.0...HEAD) (2026-12-05)

### Features

* **tui:** add a Secretos screen and run vault prompts in the terminal
([055ae78](https://github.com/Esteam85/dotfiles/commit/055ae786c1a576a14275c31aeed23e8701d11317))
* **secrets:** restore SSH keys and ~/.*.local from Bitwarden or 1Password
([a4fcf74](https://github.com/Esteam85/dotfiles/commit/a4fcf745071f7fb41d5bff3ee96bad709d42c520))

### Fixes

* **brew:** replace the disabled rar cask with unar
([dec27a8](https://github.com/Esteam85/dotfiles/commit/dec27a80b4feda3bedefba2a3c600e56b0e95432))
* **brew:** drop the kindle cask, removed from Homebrew
([76d783a](https://github.com/Esteam85/dotfiles/commit/76d783aa32e458aa2247b9efdbbd43d0e974116d))
* **bootstrap:** brace variables followed by non-ASCII text
([580637a](https://github.com/Esteam85/dotfiles/commit/580637abf1dd5b0c76f3c486560ab764d816ba68))
* **brew:** trust the Brewfiles' taps and replace removed formulae
([e43d378](https://github.com/Esteam85/dotfiles/commit/e43d37881ab6d391623814d0883e7b03bee2d8d7))

## [v1.1.0](https://github.com/Esteam85/dotfiles/compare/v1.0.0...HEAD) (2026-12-05)

### Features

* **dot:** add migrate, uninstall, status and the tui step
([916efea](https://github.com/Esteam85/dotfiles/commit/916efea39c053b8c6867c95cf8204b13f8826f8b))
* **tui:** add dot-tui, a Bubble Tea front-end for dot
([b1873ab](https://github.com/Esteam85/dotfiles/commit/b1873ab19cf50b7691c5d42e3f011d55984ec803))

## v1.0.0 (2026-12-05)

The "next level" release: one-command setup, painless updates, semver releases
and AI built in.

### ⚠ BREAKING CHANGES

- `install.sh` now delegates to the new `dot` CLI. Old machines: `git pull && ./install.sh link`.
- The Go installer (`main.go`, `cmd/`) is replaced by `dot` (bash), which runs on a
  fresh Mac before Go exists.
- Company-specific config is no longer in the repo: it lives in each Mac's
  `~/.zshrc.local`, `~/.gitconfig.local` and `~/.Brewfile.local`.
- `ides/gh/config.yml` was a symlink pointing to itself; removed.
- Node is managed by fnm, except on Macs that already have nvm versions. `ls` is a plain `eza` listing; the
  size-sorted, files-only view is now `lS` / `lf`.
- Dropped `zsh_stats` (Oh My Zsh already provides it), the `zsh-aliases-exa` and
  `bash_loading_animations` submodules.
- Ctrl+H (dir picker) moved to Ctrl+O, because Ctrl+H is Backspace in many terminals.

### Features

- **`dot` CLI**: `install`, `update`, `doctor [--ai]`, `link`, `check`, `version`,
  `release`, `ai`, `edit`, with `--dry-run` and `--skip`.
- **`bootstrap.sh`**: one-line setup for a brand-new Mac; works before any SSH key exists.
- **Semver**: `VERSION`, `CHANGELOG.md`, `dot release` (auto bump via convco),
  GitHub Release workflow, update notice at shell start.
- **AI**: Ctrl+G natural language → command, `ask`, `explain`, `why`, `aic`;
  `CLAUDE.md`/`AGENTS.md`; skills `add-tool`, `sync-machine`, `release`;
  Claude Code global settings and instructions versioned under `claude/`.
- **Profiles** (`profiles/personal`, `profiles/work`): generic per-Mac zsh, git, Brewfile
  and symlinks, chosen with `dot profile`; private `~/.Brewfile.local` support.
- Symlink manifest (`symlinks/links.txt`) with automatic backups.
- `apps` step (duti default apps), AeroSpace config link, menu bar spacing defaults.
- Git: SSH-signed commits and tags, `allowed_signers`, global ignore, rebase on pull,
  HTTPS fetch + SSH push, gh as the credential helper, handy aliases, `~/.gitconfig.local`.
- `.zprofile` managed (Homebrew + PATH); `~/.zshrc.local` for private config.
- fzf keybindings (Ctrl+R/Ctrl+T/Alt+C), zoxide, fnm auto-switch on `.nvmrc`.
- VS Code extensions synced from `ides/vscode/extensions.txt`.
- CI: shellcheck, zsh syntax, smoke test, conventional commit check on PRs; pre-commit hooks.

### Bug Fixes

- Colima no longer deletes the VM (and all images/volumes) on every install.
- Symlinking no longer runs `rm -rf ~/.nvm` or fails on re-runs; it backs up instead.
- Error messages in the installer were executed as commands instead of printed.
- The restart prompt made the installer exit with an error on timeout.
- Fresh Macs: Homebrew is put on PATH right after installing it; submodules are
  fetched before use; the Oh My Zsh installer no longer overwrites `.zshrc` or opens a shell.
- `cdd` pointed to `~/Develop` instead of `~/Development`.
- The directory picker never worked (the `ls` alias hid directories).
- macOS defaults: keyboard layouts were appended on every run; Dock/Finder are now restarted.
- Work folders were all skipped if any of them existed.
- Faster shell startup (~0.1s): no `brew --prefix`, `go env` or nvm on every prompt.

### Chores

- Brewfile rebuilt from what is really installed: grouped, no duplicates, no
  dependency-only libraries, deprecated taps and EOL Python removed.

## v0.1.0

Baseline: the original install script, Brewfile and shell config.
