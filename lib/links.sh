# shellcheck shell=bash
# Symlink management driven by symlinks/links.txt plus the active profile's
# profiles/<name>/links.txt. In both, $HOME and $PROFILE are expanded.

# Prints "src<TAB>dest" for every manifest entry.
links_list() {
  local profile manifest line src dest
  profile="$(dotfiles_profile)"
  for manifest in "$DOTFILES_PATH/symlinks/links.txt" "$DOTFILES_PATH/profiles/$profile/links.txt"; do
    [[ -f "$manifest" ]] || continue
    while IFS= read -r line || [[ -n "$line" ]]; do
      [[ -z "${line// }" || "$line" == \#* ]] && continue
      src="${line%%->*}"; dest="${line#*->}"
      src="$(echo "$src" | xargs)"; dest="$(echo "$dest" | sed -e 's/^ *//' -e 's/ *$//')"
      src="${src//\$PROFILE/$profile}"
      dest="${dest//\$HOME/$HOME}"
      printf '%s\t%s\n' "$DOTFILES_PATH/$src" "$dest"
    done <"$manifest"
  done
}

# link_one <src> <dest>: idempotent; backs up whatever is in the way.
link_one() {
  local src="$1" dest="$2"
  [[ -e "$src" ]] || { warn "Missing in repo, skipped: $src"; return 0; }
  if [[ -L "$dest" && "$(readlink "$dest")" == "$src" ]]; then
    info "ok      ${dest/#$HOME/~}"
    return 0
  fi
  if [[ -e "$dest" || -L "$dest" ]]; then
    local backup
    backup="$dest.backup.$(date +%Y%m%d%H%M%S)"
    info "backup  ${dest/#$HOME/~} -> ${backup/#$HOME/~}"
    run mv "$dest" "$backup"
  fi
  run mkdir -p "$(dirname "$dest")"
  run ln -s "$src" "$dest"
  info "linked  ${dest/#$HOME/~}"
}

link_all() {
  local src dest
  while IFS=$'\t' read -r src dest; do
    link_one "$src" "$dest"
  done < <(links_list)

  # Shortcuts into iCloud Drive, only when iCloud (and the folder) exists.
  local icloud="$HOME/Library/Mobile Documents/com~apple~CloudDocs" folder
  if [[ -d "$icloud" ]]; then
    [[ -e "$HOME/icloud" ]] || run ln -s "$icloud/" "$HOME/icloud"
    for folder in Samy Amorcita; do
      [[ -d "$icloud/$folder" && ! -e "$HOME/$folder" ]] && run ln -s "$icloud/$folder" "$HOME/$folder"
    done
  fi
  return 0
}

# Returns non-zero and prints the offenders when a link is missing or wrong.
links_check() {
  local src dest bad=0
  while IFS=$'\t' read -r src dest; do
    if [[ -L "$dest" && "$(readlink "$dest")" == "$src" ]]; then
      ok "${dest/#$HOME/~}"
    else
      err "${dest/#$HOME/~} is not linked to the repo (run: dot link)"
      bad=1
    fi
  done < <(links_list)
  return "$bad"
}
