#!/usr/bin/env bash
# macOS defaults. Idempotent: every value is written, never appended.
# Run via `dot install macos`.
set -euo pipefail

# Close System Settings so it does not overwrite what we write here.
osascript -e 'tell application "System Settings" to quit' >/dev/null 2>&1 || true

# Single-value settings are declared in mac/defaults.txt (checked by `dot macos`).
DOTFILES_PATH="${DOTFILES_PATH:-$(cd "$(dirname "$0")/.." && pwd)}"
# shellcheck source=lib/macos.sh
source "$DOTFILES_PATH/lib/macos.sh"
macos_apply

# --- Keyboard ---------------------------------------------------------------
# Input sources: U.S. (default) + Latin American. Written as a whole array so
# re-running never duplicates entries.
US='{ InputSourceKind = "Keyboard Layout"; "KeyboardLayout ID" = 0; "KeyboardLayout Name" = "U.S."; }'
LATAM='{ InputSourceKind = "Keyboard Layout"; "KeyboardLayout ID" = 89; "KeyboardLayout Name" = "Latin American"; }'
defaults write com.apple.HIToolbox AppleEnabledInputSources -array "$US" "$LATAM" \
  '{ "Bundle ID" = "com.apple.CharacterPaletteIM"; InputSourceKind = "Non Keyboard Input Method"; }' \
  '{ "Bundle ID" = "com.apple.PressAndHold"; InputSourceKind = "Non Keyboard Input Method"; }' \
  '{ "Bundle ID" = "com.apple.inputmethod.EmojiFunctionRowItem"; InputSourceKind = "Non Keyboard Input Method"; }'
defaults write com.apple.HIToolbox AppleSelectedInputSources -array "$US"
# Older versions of this script appended to this unused key on every run.
defaults delete -g AppleKeyboardLayouts >/dev/null 2>&1 || true

# --- Default browser --------------------------------------------------------
# Writing LaunchServices plists by hand is unreliable; `defaultbrowser` (Brewfile)
# uses the official API. macOS shows a confirmation dialog the first time.
if command -v defaultbrowser >/dev/null 2>&1 && [[ -d "/Applications/Google Chrome.app" ]]; then
  defaultbrowser chrome >/dev/null 2>&1 || true
fi

# Apply Dock/Finder changes now.
killall Dock Finder >/dev/null 2>&1 || true
