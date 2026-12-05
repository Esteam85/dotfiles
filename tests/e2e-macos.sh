#!/usr/bin/env bash
# End-to-end check on a clean macOS (GitHub's macos runner), run after
# bootstrap.sh has installed the dotfiles into $HOME. See .github/workflows/e2e-macos.yml.
set -euo pipefail

DOTFILES_PATH="${DOTFILES_PATH:-$HOME/.dotfiles}"
export DOTFILES_PATH
dot() { "$DOTFILES_PATH/bin/dot" "$@"; }
fail() { echo "::error::$*" >&2; exit 1; }

echo "== status"
dot status

echo "== every symlink is in place"
# shellcheck source=lib/common.sh
source "$DOTFILES_PATH/lib/common.sh"
# shellcheck source=lib/links.sh
source "$DOTFILES_PATH/lib/links.sh"
links_check || fail "symlinks"

echo "== a new login zsh starts cleanly"
out="$(zsh -lic 'echo "dot=$(command -v dot)"' 2>&1)" || fail "zsh -i failed: $out"
echo "$out" | tail -3
[[ "$out" == *"dot=$DOTFILES_PATH/bin/dot"* ]] || fail "dot is not on PATH in zsh"

echo "== the TUI is installed and runs"
"$HOME/.local/bin/dot-tui" --version || fail "dot-tui"

echo "== every Brewfile entry still exists in Homebrew"
brewfiles=("$DOTFILES_PATH/mac/brew/Brewfile" "$DOTFILES_PATH"/profiles/*/Brewfile)
bad=0
while read -r kind name; do
  case "$kind" in
    tap) { brew tap "$name" && brew trust --tap "$name"; } </dev/null >/dev/null 2>&1 || { echo "::error::tap $name"; bad=1; } ;;
  esac
done < <(sed -nE 's/^[[:space:]]*(tap)[[:space:]]+"([^"]+)".*/\1 \2/p' "${brewfiles[@]}")
while read -r kind name; do
  flag="--formula"; [[ "$kind" == cask ]] && flag="--cask"
  brew info "$flag" "$name" </dev/null >/dev/null 2>&1 || { echo "::error::$kind $name no longer exists"; bad=1; }
done < <(sed -nE 's/^[[:space:]]*(brew|cask)[[:space:]]+"([^"]+)".*/\1 \2/p' "${brewfiles[@]}")
((bad == 0)) || fail "Some Brewfile entries are gone"

echo "== doctor (informational: no SSH key or gh login on CI)"
dot doctor || true

echo "OK"
