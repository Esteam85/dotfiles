# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com) and the project uses
[Semantic Versioning](https://semver.org). New entries are generated from
Conventional Commits by `dot release`.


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
