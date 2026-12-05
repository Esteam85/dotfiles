#!/usr/bin/env bash
# One-liner setup for a brand-new Mac (no SSH keys, no Homebrew, nothing):
#
#   curl -fsSL https://raw.githubusercontent.com/Esteam85/dotfiles/main/bootstrap.sh | bash
#
# Optional env vars:
#   DOTFILES_REF=v1.2.0      install a specific release instead of main
#   DOTFILES_PATH=~/.dotfiles where to clone
# With no arguments it opens the dot TUI (install on a new Mac, migrate on a Mac
# with an old clone). Arguments skip the TUI and go to `dot install`/`dot migrate`
# (e.g. `| bash -s -- --skip macos`).
set -euo pipefail

REPO_URL="https://github.com/Esteam85/dotfiles.git"
DOTFILES_PATH="${DOTFILES_PATH:-$HOME/.dotfiles}"
DOTFILES_REF="${DOTFILES_REF:-}"
export DOTFILES_PATH

say() { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
# /dev/tty can exist and be readable yet fail to open (CI, no controlling terminal).
has_tty() { (exec </dev/tty) 2>/dev/null; }

[[ "$(uname -s)" == Darwin ]] || { echo "This bootstrap is for macOS." >&2; exit 1; }

# 1. Xcode Command Line Tools (provides git). Wait until the GUI installer finishes.
if ! xcode-select -p >/dev/null 2>&1; then
  say "Installing Xcode Command Line Tools (accept the dialog)…"
  xcode-select --install || true
  until xcode-select -p >/dev/null 2>&1; do sleep 10; done
fi

# 2. Clone over HTTPS: works before any SSH key exists. Pushes still go over SSH
#    thanks to url.pushInsteadOf in git/.gitconfig.
flow=install
if [[ -d "$DOTFILES_PATH/.git" ]]; then
  say "Dotfiles already at $DOTFILES_PATH, checking it against GitHub…"
  g=(git -C "$DOTFILES_PATH")
  "${g[@]}" fetch --quiet --force --tags origin
  if "${g[@]}" merge-base --is-ancestor HEAD origin/main 2>/dev/null; then
    "${g[@]}" checkout --quiet main 2>/dev/null || true
    "${g[@]}" merge --ff-only --quiet origin/main || say "Could not fast-forward; continuing with the local copy."
  else
    # An old clone (e.g. from before a history rewrite): keep everything, then move to origin/main.
    backup="$HOME/.local/state/dotfiles/migrate-$(date +%Y%m%d%H%M%S)"
    say "Old or diverged clone: backing it up to $backup and moving to origin/main…"
    mkdir -p "$backup"
    "${g[@]}" bundle create "$backup/local.bundle" --all
    "${g[@]}" diff HEAD --binary >"$backup/uncommitted.patch" || true
    (cd "$DOTFILES_PATH" && git ls-files --others --exclude-standard -z | tar --null -T - -czf "$backup/untracked.tgz") || true
    "${g[@]}" checkout --quiet --force -B main origin/main
    flow=migrate
  fi
  "${g[@]}" submodule update --init --recursive --quiet || true
else
  say "Cloning dotfiles into ${DOTFILES_PATH}…"
  git clone --recurse-submodules "$REPO_URL" "$DOTFILES_PATH"
fi

if [[ -n "$DOTFILES_REF" ]]; then
  say "Checking out $DOTFILES_REF"
  git -C "$DOTFILES_PATH" fetch --tags --quiet
  git -C "$DOTFILES_PATH" checkout --quiet "$DOTFILES_REF"
  git -C "$DOTFILES_PATH" submodule update --init --recursive --quiet
fi

dot="$DOTFILES_PATH/bin/dot"

# 3. Interactive terminal and no arguments: get the TUI (prebuilt binary, or
#    built with Go if present) and let it guide the rest. Reattach stdin to the
#    terminal because this script itself arrives through a pipe.
if (($# == 0)) && has_tty; then
  say "Getting the dot TUI…"
  "$dot" install tui </dev/tty >/dev/null 2>&1 || true
  if [[ -x "$HOME/.local/bin/dot-tui" ]]; then
    exec "$dot" tui "$flow" </dev/tty
  fi
  say "TUI not available; using the classic installer."
fi

# 4. Classic, non-interactive path (also used with arguments, e.g. --skip macos).
say "Running dot ${flow}…"
if [[ "$flow" == migrate ]]; then set -- migrate "$@"; else set -- install "$@"; fi
if has_tty; then
  exec "$dot" "$@" </dev/tty
else
  exec "$dot" "$@"
fi
