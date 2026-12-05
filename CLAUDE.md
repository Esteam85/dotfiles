# dotfiles: guide for AI agents

Personal macOS dotfiles for a Go/Node/Java developer, managed by the `dot` CLI
and released with semver tags. Read this before changing anything.

## Layout
| Path | What |
|---|---|
| `bin/dot` | The CLI: install, update, doctor, link, check, release, ai |
| `lib/common.sh` | Logging, `run` (honors `DRY_RUN=1`), helpers |
| `lib/steps.sh` | Install steps (`ALL_STEPS`). Each one is idempotent |
| `lib/links.sh` + `symlinks/links.txt` | Symlink manifest: `repo/path -> $HOME/dest` |
| `bootstrap.sh` | `curl … \| bash` entry point for a brand-new Mac |
| `install.sh` | Backwards-compatible alias of `dot install` |
| `shell/zsh/.zshenv` `.zprofile` `.zshrc` | zsh entry points (vars / PATH / interactive) |
| `shell/*.sh`, `shell/*.zsh` | aliases, functions, AI helpers, update notice |
| `git/` | `.gitconfig`, global `ignore`, `allowed_signers` |
| `mac/brew/Brewfile` | Curated package list, grouped by category |
| `mac/macos.sh` | `defaults write` settings |
| `mac/docker/colima.sh` | Colima VM (never deletes it) |
| `profiles/<name>/` | Per-machine layer: `zshrc.zsh`, `gitconfig`, `Brewfile`, `links.txt` (`personal`, `work` = work Mac) |
| `mac/duti/`, `mac/aerospace/` | Default apps per extension; AeroSpace window manager config |
| `claude/` | Global Claude Code config, linked into `~/.claude/` |
| `.claude/skills/` | Skills for maintaining this repo |
| `VERSION`, `CHANGELOG.md` | Current semver and release notes |

## Rules
- **Idempotent**: every step must be safe to run on an already-configured Mac.
  Write whole values (`defaults write … -array a b`), never append; check before creating.
- **Never delete user data**: `link_one` backs up to `<dest>.backup.<timestamp>`.
  No `rm -rf` of anything outside the repo.
- Wrap side effects in `run …` so `dot --dry-run` works.
- **Shared vs per-machine**: anything that only makes sense on one Mac (work tools,
  work identity, internal registries, machine paths) goes in `profiles/<name>/`, never in
  the shared files. The profile comes from `~/.config/dotfiles/profile` (`dot profile`),
  else auto-detection (`~/.ssh/work.pub` or `~/.toolx` → `work`). Every profile must have
  the same four files (the smoke test checks it).
- New dotfile to manage → add a line to `symlinks/links.txt` (or the profile's `links.txt`).
- New package → add it to the right section of `mac/brew/Brewfile` with `brew`/`cask`.
  Never regenerate it with `brew bundle dump` (it pulls in every dependency).
- Secrets, work-specific or per-machine config → `~/.zshrc.local` / `~/.gitconfig.local`,
  never in this public repo.
- Shell scripts are bash (`set -euo pipefail`) and must pass `shellcheck`.
  zsh-only files use the `.zsh` extension or live under `shell/zsh/`.
- Text the user sees in the terminal may be in Spanish; code and comments in English.

## Verify before finishing
```sh
shellcheck -x bin/dot lib/*.sh install.sh bootstrap.sh mac/*.sh mac/docker/*.sh tests/*.sh
for f in shell/zsh/.z* shell/*.zsh shell/*.sh profiles/*/zshrc.zsh; do zsh -n "$f"; done
bash tests/smoke.sh          # runs `dot link` against a fake $HOME
dot doctor                   # on the real machine
```

## Commits and releases
- Conventional Commits, enforced by the pre-commit `commit-msg` hook (convco).
  `feat:` → minor, `fix:`/`perf:` → patch, `feat!:` or `BREAKING CHANGE:` → major.
- Release from `main`: `dot release` (auto bump from commits) or
  `dot release patch|minor|major`, then `--push`. Pushing a `v*` tag makes
  GitHub Actions publish the GitHub Release from `CHANGELOG.md`.
- Other Macs pick it up with `dot update` (they get a notice at shell start).
