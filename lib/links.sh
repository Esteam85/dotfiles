# shellcheck shell=bash
# Symlink management driven by symlinks/links.txt plus the active profile's
# profiles/<name>/links.txt. In both, $HOME and $PROFILE are expanded.

# Prints "src<TAB>dest" for every manifest entry of a profile (default: the active one).
links_list() {
  local profile manifest line src dest
  profile="${1:-$(dotfiles_profile)}"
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

# Prints "src<TAB>dest<TAB>process" for the links listed in symlinks/retired.txt.
links_retired() {
  local manifest="$DOTFILES_PATH/symlinks/retired.txt" line src dest proc
  [[ -f "$manifest" ]] || return 0
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "${line// }" || "$line" == \#* ]] && continue
    src="$(echo "${line%%->*}" | xargs)"
    dest="${line#*->}"
    proc=""
    [[ "$dest" == *"|"* ]] && { proc="${dest#*|}"; dest="${dest%%|*}"; }
    dest="$(echo "$dest" | sed -e 's/^ *//' -e 's/ *$//')"
    proc="$(echo "$proc" | xargs)"
    printf '%s\t%s\t%s\n' "$DOTFILES_PATH/$src" "${dest//\$HOME/$HOME}" "$proc"
  done <"$manifest"
}

# retire_links: replaces each retired symlink that still points at the repo with a
# real copy of the file it points to, so the app keeps its data. The copy is checked
# before it replaces the link, and it waits while the app is open (a running app
# writes through the link).
retire_links() {
  local src dest proc tmp
  while IFS=$'\t' read -r src dest proc; do
    [[ -L "$dest" && "$(readlink "$dest")" == "$src" ]] || continue
    if [[ ! -e "$src" ]]; then
      run rm "$dest"
      info "removed ${dest/#$HOME/~} (it pointed at a file that is gone)"
      continue
    fi
    if [[ -n "$proc" ]] && pgrep -qx "$proc"; then
      warn "${dest/#$HOME/~} is still a link into the repo, but $proc is open: quit it and run dot link again"
      continue
    fi
    tmp="$dest.dotfiles-tmp.$$"
    if [[ "$DRY_RUN" == 1 ]]; then
      info "[dry-run] would replace the link ${dest/#$HOME/~} with a copy of $src"
      continue
    fi
    if ! cp -p "$src" "$tmp" || ! cmp -s "$src" "$tmp"; then
      rm -f "$tmp"
      warn "could not copy $src; left ${dest/#$HOME/~} as it was"
      continue
    fi
    mv -f "$tmp" "$dest"
    info "unlinked ${dest/#$HOME/~} (now a real file, no longer in sync with the repo)"
  done < <(links_retired)
}

# link_one <src> <dest>: idempotent; backs up whatever is in the way.
link_one() {
  local src="$1" dest="$2"
  [[ -e "$src" ]] || { warn "Missing in repo, skipped: $src"; return 0; }
  if [[ -L "$dest" && "$(readlink "$dest")" == "$src" ]]; then
    info "ok      ${dest/#$HOME/~}"
    return 0
  fi
  if is_repo_link "$dest"; then
    # Our own link to another file (e.g. the other profile): not user data, no backup.
    run rm "$dest"
  elif [[ -e "$dest" || -L "$dest" ]]; then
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
  retire_links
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
      err "${dest/#$HOME/~} is not linked to the repo (fix: dot link)"
      bad=1
    fi
  done < <(links_list)
  return "$bad"
}

# Prints "src<TAB>dest" for the shared manifest and every profile, without duplicates.
links_list_all() {
  local p
  for p in $(profiles_list); do links_list "$p"; done | awk -F'\t' '!seen[$2]++'
}

# True when $1 is a symlink pointing into the repo (created by `dot link`).
is_repo_link() { [[ -L "$1" && "$(readlink "$1")" == "$DOTFILES_PATH/"* ]]; }

# Most recent <dest>.backup.<timestamp> holding user data (not one of our links).
latest_backup() {
  local b last=""
  for b in "$1".backup.*; do
    [[ -e "$b" || -L "$b" ]] && ! is_repo_link "$b" && last="$b"
  done
  [[ -n "$last" ]] && printf '%s\n' "$last"
  return 0
}

# Removes every dotfiles symlink and puts back the newest backup of what was there.
unlink_all() {
  local src dest backup n=0
  while IFS=$'\t' read -r src dest; do
    is_repo_link "$dest" || continue
    run rm "$dest"
    n=$((n + 1))
    backup="$(latest_backup "$dest")"
    if [[ -n "$backup" ]]; then
      run mv "$backup" "$dest"
      info "restored ${dest/#$HOME/~} <- ${backup/#$HOME/~}"
    else
      info "removed  ${dest/#$HOME/~}"
    fi
  done < <(links_list_all)
  info "$n symlink(s) removed"
}

# Removes symlinks that point into the repo at files that no longer exist
# (left behind by older versions of these dotfiles). Only dangling links.
clean_dangling_links() {
  local dir depth link target n=0
  while read -r depth dir; do
    [[ -d "$dir" ]] || continue
    while IFS= read -r -d '' link; do
      target="$(readlink "$link")"
      [[ "$target" == "$DOTFILES_PATH/"* && ! -e "$target" ]] || continue
      run rm "$link"
      info "removed dangling ${link/#$HOME/~} -> ${target/#$HOME/~}"
      n=$((n + 1))
    done < <(find "$dir" -maxdepth "$depth" -type l -print0 2>/dev/null)
  done < <(printf '%s\n' "1 $HOME" "2 $HOME/.config" "1 $HOME/.claude" "1 $HOME/.local/bin" \
    "1 $HOME/Library/Application Support/Code/User")
  info "$n dangling symlink(s) removed"
}
