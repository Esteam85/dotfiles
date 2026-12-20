# dotfiles: guide for AI agents

Personal macOS dotfiles for a Go/Node/Java developer, managed by the `dot` CLI
and released with semver tags. Read this before changing anything.

## Layout
| Path | What |
|---|---|
| `bin/dot` | The CLI: install, update, migrate, doctor, status, link, secrets, drift, backups, macos, cheatsheet, changes, apps, uninstall, profile, check, release, ai, tui |
| `tui/` | `dot-tui`: Go + Bubble Tea front-end. It only runs `bin/dot`; never put setup logic in Go |
| `lib/common.sh` | Logging, `run` (honors `DRY_RUN=1`), helpers |
| `lib/steps.sh` | Install steps (`ALL_STEPS`). Each one is idempotent |
| `lib/links.sh` + `symlinks/links.txt` | Symlink manifest: `repo/path -> $HOME/dest` |
| `lib/secrets.sh` + `profiles/*/secrets.txt` | SSH keys and `~/.*.local` from Bitwarden (personal) / 1Password (work) |
| `lib/backups.sh` | `dot backups`: list/restore `*.backup.*` and `migrate-*`; clean = move to the Trash |
| `lib/drift.sh` | `dot drift`: installed-but-undeclared packages/extensions and the reverse |
| `lib/changes.sh` | `dot changes`: uncommitted repo changes; commit only chosen paths; discard saves a patch first |
| `lib/apps.sh` | `dot apps`: default app per extension, read from `mac/duti/default-app-extensions.sh` |
| `lib/cheatsheet.sh` + `shell/cheatsheet.txt` | `dot cheatsheet`: what every alias/function/key binding does; `--check` enforces it |
| `bootstrap.sh` | `curl … \| bash` entry point for a brand-new Mac |
| `install.sh` | Backwards-compatible alias of `dot install` |
| `shell/zsh/.zshenv` `.zprofile` `.zshrc` | zsh entry points (vars / PATH / interactive) |
| `shell/*.sh`, `shell/*.zsh` | aliases, functions, AI helpers, update notice |
| `git/` | `.gitconfig`, global `ignore`, `allowed_signers` |
| `mac/brew/Brewfile` | Curated package list, grouped by category |
| `mac/defaults.txt` + `lib/macos.sh` | Single-value `defaults` settings as a table; `dot macos` compares, `keep` declares this Mac's |
| `mac/macos.sh` | Applies the table plus settings that are not one value (input sources, browser) |
| `mac/docker/colima.sh` | Colima VM (never deletes it) |
| `profiles/<name>/` | Per-machine layer: `zshrc.zsh`, `gitconfig`, `Brewfile`, `links.txt`, `secrets.txt` (`personal`, `work`) |
| `mac/duti/`, `mac/aerospace/` | Default apps per extension; AeroSpace window manager config |
| `claude/` | Global Claude Code config, linked into `~/.claude/` |
| `.claude/skills/` | Skills for maintaining this repo |
| `VERSION`, `CHANGELOG.md` | Current semver and release notes |

## Rules
- **Idempotent**: every step must be safe to run on an already-configured Mac.
  Write whole values (`defaults write … -array a b`), never append; check before creating.
- **Never delete user data**: `link_one` backs up to `<dest>.backup.<timestamp>`;
  `dot backups clean` moves to the Trash instead of deleting.
  No `rm -rf` of anything outside the repo.
- Wrap side effects in `run …` so `dot --dry-run` works.
- **No company-specific content, ever** (this repo is public): no employer names,
  work emails or keys, internal registries/URLs, company CLIs, private org names or
  work usernames in paths. Those go in the work Mac's `~/.zshrc.local`,
  `~/.gitconfig.local` or `~/.Brewfile.local`.
- **Shared vs per-machine**: generic per-machine differences go in `profiles/<name>/`
  (`personal`, `work`), chosen with `dot profile` and saved in `~/.config/dotfiles/profile`
  (default `personal`). Every profile has the same five files (the smoke test checks it).
- Secrets never go in the repo: `secrets.txt` only lists generic vault item names.
- Third-party taps must be trusted (`brew trust`); `step_bundle` trusts the Brewfiles' taps.
- New dotfile to manage → add a line to `symlinks/links.txt` (or the profile's `links.txt`).
- Stop managing a link → move its line to `symlinks/retired.txt` (never just delete it): `dot link`
  then turns it into a real copy on every Mac. `git rm` the repo file only after every Mac has
  updated, or a pull would delete the file under a Mac that still links to it.
- New alias, shell function or key binding → also add it to `shell/cheatsheet.txt`
  (`dot cheatsheet --check` and the smoke test fail otherwise).
- **TUI screens teach**: every screen with options has an ℹ panel (`tui/help.go`) that explains the
  highlighted one. New menu item, install step, profile, macOS setting or file extension → add its
  text there; tests fail when one is missing. Keep list screens windowed so the panel still fits.
- New package → add it to the right section of `mac/brew/Brewfile` with `brew`/`cask`.
  Never regenerate it with `brew bundle dump` (it pulls in every dependency).
- Secrets and per-machine config → `~/.zshrc.local` / `~/.gitconfig.local` / `~/.Brewfile.local`.
- Shell scripts are bash (`set -euo pipefail`) and must pass `shellcheck`.
  zsh-only files use the `.zsh` extension or live under `shell/zsh/`.
- Text the user sees in the terminal may be in Spanish; code and comments in English.
- The TUI parses the CLI's output by the prefixes in `lib/common.sh` (`💪 ✅ ⚠️ ❌`):
  keep using `step/ok/warn/err/info` and `dot status --porcelain` keys stable.
- `bin/dot` must `exit` inside `main`: `dot migrate` rewrites the file while it runs.
- Doctor checks that fail end in `(fix: <command>)` (`check --fix "<command>" …`): the TUI
  turns them into one-key remedies, so give every new check a fix when one exists.

## Verify before finishing
```sh
shellcheck -x bin/dot lib/*.sh install.sh bootstrap.sh mac/*.sh mac/docker/*.sh tests/*.sh
for f in shell/zsh/.z* shell/*.zsh shell/*.sh profiles/*/zshrc.zsh; do zsh -n "$f"; done
bash tests/smoke.sh          # runs `dot link` against a fake $HOME (also checks the cheatsheet)
bash tests/no-private.sh     # no /Users/<name> paths or non-personal emails
# tests/e2e-macos.sh runs in CI after bootstrap on a clean macOS (e2e-macos.yml)
(cd tui && gofmt -l . && go vet ./... && go test ./...)
dot doctor                   # on the real machine
```

## Commits and releases
- Conventional Commits, enforced by the pre-commit `commit-msg` hook (convco).
  `feat:` → minor, `fix:`/`perf:` → patch, `feat!:` or `BREAKING CHANGE:` → major.
- Release from `main`: `dot release` (auto bump from commits) or
  `dot release patch|minor|major`, then `--push`. Pushing a `v*` tag makes
  GitHub Actions publish the GitHub Release from `CHANGELOG.md`.
- Other Macs pick it up with `dot update` (they get a notice at shell start).
