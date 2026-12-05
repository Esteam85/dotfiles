#!/usr/bin/env bash
# One-liner setup for a brand-new Mac (no SSH keys, no Homebrew, nothing):
#
#   curl -fsSL https://raw.githubusercontent.com/Esteam85/dotfiles/main/bootstrap.sh | bash
#
# Optional env vars:
#   DOTFILES_REF=v1.2.0      install a specific release instead of main
#   DOTFILES_PATH=~/.dotfiles where to clone
# Any arguments are passed to `dot install` (e.g. `| bash -s -- --skip macos`).
set -euo pipefail

REPO_URL="https://github.com/Esteam85/dotfiles.git"
DOTFILES_PATH="${DOTFILES_PATH:-$HOME/.dotfiles}"
DOTFILES_REF="${DOTFILES_REF:-}"
export DOTFILES_PATH

say() { printf '\033[1;34m==>\033[0m %s\n' "$*"; }

[[ "$(uname -s)" == Darwin ]] || { echo "This bootstrap is for macOS." >&2; exit 1; }

# 1. Xcode Command Line Tools (provides git). Wait until the GUI installer finishes.
if ! xcode-select -p >/dev/null 2>&1; then
  say "Installing Xcode Command Line Tools (accept the dialog)…"
  xcode-select --install || true
  until xcode-select -p >/dev/null 2>&1; do sleep 10; done
fi

# 2. Clone over HTTPS: works before any SSH key exists. Pushes still go over SSH
#    thanks to url.pushInsteadOf in git/.gitconfig.
if [[ -d "$DOTFILES_PATH/.git" ]]; then
  say "Dotfiles already at $DOTFILES_PATH, updating…"
  git -C "$DOTFILES_PATH" pull --ff-only --quiet || say "Could not fast-forward; continuing with the local copy."
else
  say "Cloning dotfiles into $DOTFILES_PATH…"
  git clone --recurse-submodules "$REPO_URL" "$DOTFILES_PATH"
fi

if [[ -n "$DOTFILES_REF" ]]; then
  say "Checking out $DOTFILES_REF"
  git -C "$DOTFILES_PATH" fetch --tags --quiet
  git -C "$DOTFILES_PATH" checkout --quiet "$DOTFILES_REF"
  git -C "$DOTFILES_PATH" submodule update --init --recursive --quiet
fi

# 3. Hand over to the real installer. Reattach stdin to the terminal because
#    this script itself arrives through a pipe.
say "Running dot install…"
if [[ -r /dev/tty ]]; then
  exec "$DOTFILES_PATH/bin/dot" install "$@" </dev/tty
else
  exec "$DOTFILES_PATH/bin/dot" install "$@"
fi
