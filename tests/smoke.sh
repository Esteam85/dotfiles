#!/usr/bin/env bash
# Smoke test: runs `dot` against a throwaway $HOME. Safe to run anywhere (used by CI).
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FAKE_HOME="$(mktemp -d)"
trap 'rm -rf "$FAKE_HOME"' EXIT
export HOME="$FAKE_HOME" DOTFILES_PATH="$REPO"
unset DOTFILES_PROFILE
dot() { "$REPO/bin/dot" "$@"; }
fail() { echo "FAIL: $*" >&2; exit 1; }

echo "== help / version"
dot help >/dev/null
[[ "$(dot version)" == "dotfiles v$(cat "$REPO/VERSION")"* ]] || fail "version"

echo "== dry-run changes nothing"
dot --dry-run install link dirs >/dev/null
[[ -z "$(ls -A "$HOME")" ]] || fail "dry-run created files: $(ls -A "$HOME")"

echo "== link backs up existing files"
echo "old" >"$HOME/.zshrc"
dot link >/dev/null
[[ -L "$HOME/.zshrc" && "$(readlink "$HOME/.zshrc")" == "$REPO/shell/zsh/.zshrc" ]] || fail ".zshrc not linked"
compgen -G "$HOME/.zshrc.backup.*" >/dev/null || fail "no backup of the old .zshrc"

echo "== every manifest entry is linked"
# shellcheck source=lib/common.sh
source "$REPO/lib/common.sh"
# shellcheck source=lib/links.sh
source "$REPO/lib/links.sh"
links_check >/dev/null || fail "links_check"

echo "== link is idempotent"
before="$(find "$HOME" | sort)"
dot link >/dev/null
[[ "$(find "$HOME" | sort)" == "$before" ]] || fail "second run changed \$HOME"

echo "== profile is detected, saved and linked"
[[ "$(cat "$HOME/.config/dotfiles/profile" 2>/dev/null || true)" == "" ]] || fail "profile saved by link alone"
dot install link >/dev/null
[[ "$(cat "$HOME/.config/dotfiles/profile")" == personal ]] || fail "personal profile not saved"
[[ "$(readlink "$HOME/.config/dotfiles/profile.gitconfig")" == "$REPO/profiles/personal/gitconfig" ]] || fail "profile gitconfig"
[[ -L "$HOME/.claude/settings.json" ]] || fail "personal profile links"

echo "== switching profile relinks"
dot profile work --dry-run >/dev/null
dot profile work >/dev/null
[[ "$(readlink "$HOME/.config/dotfiles/profile.gitconfig")" == "$REPO/profiles/work/gitconfig" ]] || fail "work gitconfig"
[[ "$(cat "$HOME/.config/dotfiles/profile")" == work ]] || fail "work not saved"

echo "== every profile has the same files"
for p in "$REPO"/profiles/*/; do
  for f in Brewfile gitconfig links.txt zshrc.zsh; do [[ -f "$p$f" ]] || fail "$p$f missing"; done
done

echo "== unknown step is rejected"
if dot install nope >/dev/null 2>&1; then fail "unknown step accepted"; fi

echo "OK"
