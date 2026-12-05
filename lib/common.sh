# shellcheck shell=bash
# Shared helpers for every dotfiles script. Source it, do not execute it.

DOTFILES_PATH="${DOTFILES_PATH:-$HOME/.dotfiles}"
DRY_RUN="${DRY_RUN:-0}"

if [[ -t 1 ]]; then
  C_RESET=$'\033[0m' C_DIM=$'\033[2m' C_BOLD=$'\033[1m'
  C_RED=$'\033[31m' C_GREEN=$'\033[32m' C_YELLOW=$'\033[33m' C_BLUE=$'\033[34m'
else
  C_RESET='' C_DIM='' C_BOLD='' C_RED='' C_GREEN='' C_YELLOW='' C_BLUE=''
fi

step() { printf '\n%s💪 %s%s\n' "$C_BOLD$C_BLUE" "$*" "$C_RESET"; }
info() { printf '%s   %s%s\n' "$C_DIM" "$*" "$C_RESET"; }
ok()   { printf '%s✅ %s%s\n' "$C_GREEN" "$*" "$C_RESET"; }
warn() { printf '%s⚠️  %s%s\n' "$C_YELLOW" "$*" "$C_RESET" >&2; }
err()  { printf '%s❌ %s%s\n' "$C_RED" "$*" "$C_RESET" >&2; }
die()  { err "$*"; exit 1; }

# run <cmd...>: executes the command, or only prints it when DRY_RUN=1.
run() {
  if [[ "$DRY_RUN" == 1 ]]; then
    printf '%s   [dry-run] %s%s\n' "$C_YELLOW" "$*" "$C_RESET"
    return 0
  fi
  "$@"
}

has() { command -v "$1" >/dev/null 2>&1; }
is_macos() { [[ "$(uname -s)" == Darwin ]]; }
is_apple_silicon() { [[ "$(uname -m)" == arm64 ]]; }

# Puts Homebrew on PATH for this process (needed right after a fresh install).
brew_shellenv() {
  local b
  for b in /opt/homebrew/bin/brew /usr/local/bin/brew /home/linuxbrew/.linuxbrew/bin/brew; do
    if [[ -x "$b" ]]; then eval "$("$b" shellenv)"; return 0; fi
  done
  return 1
}

dotfiles_version() { tr -d '[:space:]' <"$DOTFILES_PATH/VERSION"; }

# Machine profile (personal, work, …): selects profiles/<name>/ for extra zsh,
# git, Homebrew and symlink config. Order: $DOTFILES_PROFILE, the saved choice
# in ~/.config/dotfiles/profile, then auto-detection. Keep in sync with .zshenv.
PROFILE_FILE="$HOME/.config/dotfiles/profile"
dotfiles_profile() {
  if [[ -n "${DOTFILES_PROFILE:-}" ]]; then echo "$DOTFILES_PROFILE"
  elif [[ -s "$PROFILE_FILE" ]]; then tr -d '[:space:]' <"$PROFILE_FILE"
  elif [[ -e "$HOME/.ssh/work.pub" || -d "$HOME/.toolx" ]]; then echo work
  else echo personal
  fi
}

# Saves the profile so zsh, git and brew all agree on it.
save_profile() {
  local p="$1"
  [[ -d "$DOTFILES_PATH/profiles/$p" ]] || die "Unknown profile '$p' (available: $(profiles_list))"
  [[ "$(cat "$PROFILE_FILE" 2>/dev/null)" == "$p" ]] && return 0
  run mkdir -p "$(dirname "$PROFILE_FILE")"
  if [[ "$DRY_RUN" != 1 ]]; then echo "$p" >"$PROFILE_FILE"; fi
  info "profile → $p (saved in ${PROFILE_FILE/#$HOME/~})"
}

profiles_list() { local d; for d in "$DOTFILES_PATH"/profiles/*/; do basename "$d"; done | paste -sd' ' -; }
