#!/usr/bin/env bash
# macOS defaults. Idempotent: every value is written, never appended.
# Run via `dot install macos`.
set -euo pipefail

# Close System Settings so it does not overwrite what we write here.
osascript -e 'tell application "System Settings" to quit' >/dev/null 2>&1 || true

# --- Keyboard ---------------------------------------------------------------
# Fast key repeat
defaults write NSGlobalDomain KeyRepeat -int 1
defaults write NSGlobalDomain InitialKeyRepeat -int 12
# Use keyboard navigation to move focus between controls
defaults write NSGlobalDomain AppleKeyboardUIMode -int 3
# Fn key changes the input language
defaults write -g com.apple.keyboard.fnState -bool false
# No autocorrect
defaults write -g NSAutomaticSpellingCorrectionEnabled -bool false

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

# --- Trackpad ---------------------------------------------------------------
# Tap to click and three-finger drag (built-in and Bluetooth trackpads)
for domain in com.apple.AppleMultitouchTrackpad com.apple.driver.AppleBluetoothMultitouch.trackpad; do
  defaults write "$domain" Clicking -bool true
  defaults write "$domain" TrackpadThreeFingerDrag -bool true
done

# --- Dock -------------------------------------------------------------------
defaults write com.apple.dock autohide -bool true
defaults write com.apple.dock autohide-time-modifier -float 0.1
defaults write com.apple.dock autohide-delay -float 0
defaults write com.apple.dock autohide-fullscreen-delayed -bool false
defaults write com.apple.dock tilesize -int 80

# --- Finder -----------------------------------------------------------------
defaults write com.apple.finder AppleShowAllFiles -bool true

# --- Menu bar -----------------------------------------------------------------
# Tighter spacing between menu bar icons (fits more on notched screens)
defaults -currentHost write -globalDomain NSStatusItemSelectionPadding -int 6
defaults -currentHost write -globalDomain NSStatusItemSpacing -int 6

# --- Default browser --------------------------------------------------------
# Writing LaunchServices plists by hand is unreliable; `defaultbrowser` (Brewfile)
# uses the official API. macOS shows a confirmation dialog the first time.
if command -v defaultbrowser >/dev/null 2>&1 && [[ -d "/Applications/Google Chrome.app" ]]; then
  defaultbrowser chrome >/dev/null 2>&1 || true
fi

# Apply Dock/Finder changes now.
killall Dock Finder >/dev/null 2>&1 || true
