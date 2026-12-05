# Homebrew <-> Brewfile. The Brewfile is curated by hand (top-level packages
# only), so it is never regenerated with `brew bundle dump`.
function import_apps() {
  dot install bundle
}

function export_apps() {
  echo "Installed but not in the Brewfile ($HOMEBREW_BUNDLE_FILE):"
  brew bundle cleanup --file="$HOMEBREW_BUNDLE_FILE" | grep -v -e '^Would' -e '^Run '
  echo "Add the ones you want to keep to the Brewfile (or: dot ai 'add <pkg> to the Brewfile')."
}

# Ctrl+O: fuzzy-pick a subdirectory and cd into it.
_display_dirmove() {
  local dir
  dir="$(command find . -mindepth 1 -maxdepth 1 -type d -not -name '.git' | sed 's#^\./##' | fzf)" || return
  cd "$dir" && zle reset-prompt
}
zle -N _display_dirmove
bindkey '^o' _display_dirmove
