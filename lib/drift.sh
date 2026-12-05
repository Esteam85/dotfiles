# shellcheck shell=bash
# Drift: what is installed on this Mac but not declared in the repo (extra), and
# what is declared but not installed (missing). Brew formulae, casks and VS Code
# extensions. `dot drift add` writes extras into the right file.

DRIFT_MARKER="# --- Added with dot drift"
VSCODE_EXTENSIONS="$DOTFILES_PATH/ides/vscode/extensions.txt"

# Brewfiles that apply to this Mac: shared, active profile, ~/.Brewfile.local.
brewfiles_active() {
  printf '%s\n' "$DOTFILES_PATH/mac/brew/Brewfile" "$DOTFILES_PATH/profiles/$(dotfiles_profile)/Brewfile"
  [[ -f "$HOME/.Brewfile.local" ]] && echo "$HOME/.Brewfile.local"
  return 0
}

# declared <brew|cask>: short names declared in the active Brewfiles ("tap/x/name" → "name").
declared() {
  local f
  while IFS= read -r f; do
    sed -nE "s/^[[:space:]]*$1[[:space:]]+\"([^\"]+)\".*/\\1/p" "$f"
  done < <(brewfiles_active) | sed 's#.*/##' | sort -u
}

declared_vscode() {
  [[ -f "$VSCODE_EXTENSIONS" ]] || return 0
  grep -vE '^[[:space:]]*(#|$)' "$VSCODE_EXTENSIONS" | tr '[:upper:]' '[:lower:]' | sort -u
}

# Prints "<extra|missing> <brew|cask|vscode> <name>" lines.
drift_list() {
  if has brew; then
    local leaves formulae casks
    leaves="$(brew leaves --installed-on-request 2>/dev/null | sed 's#.*/##' | sort -u)"
    formulae="$(brew list --formula -1 2>/dev/null | sort -u)"
    casks="$(brew list --cask -1 2>/dev/null | sort -u)"
    comm -23 <(printf '%s\n' "$leaves") <(declared brew) | sed '/^$/d; s/^/extra brew /'
    comm -23 <(printf '%s\n' "$casks") <(declared cask) | sed '/^$/d; s/^/extra cask /'
    comm -13 <(printf '%s\n' "$formulae") <(declared brew) | sed '/^$/d; s/^/missing brew /'
    comm -13 <(printf '%s\n' "$casks") <(declared cask) | sed '/^$/d; s/^/missing cask /'
  fi
  if has code; then
    local installed
    installed="$(code --list-extensions 2>/dev/null | tr '[:upper:]' '[:lower:]' | sort -u)"
    comm -23 <(printf '%s\n' "$installed") <(declared_vscode) | sed '/^$/d; s/^/extra vscode /'
    comm -13 <(printf '%s\n' "$installed") <(declared_vscode) | sed '/^$/d; s/^/missing vscode /'
  fi
}

drift_report() {
  local list kind state
  list="$(drift_list)"
  for state in extra missing; do
    if [[ "$state" == extra ]]; then
      step "Installed here, not in the repo"
    else
      step "In the repo, not installed here"
    fi
    for kind in brew cask vscode; do
      local names
      names="$(awk -v s="$state" -v k="$kind" '$1 == s && $2 == k { print $3 }' <<<"$list" | paste -sd' ' -)"
      [[ -n "$names" ]] && warn "$kind: $names"
    done
    grep -q "^$state " <<<"$list" || ok "nothing"
  done
  info "Add extras: dot drift add [--to shared|profile|local] brew:NAME cask:NAME vscode:ID"
  info "Install missing: dot install bundle vscode"
}

# drift_add_brew <file> <line>: appends under the "Added with dot drift" block.
drift_append() {
  local file="$1" line="$2"
  if [[ "$DRY_RUN" == 1 ]]; then info "[dry-run] ${file/#$HOME/~} += $line"; return; fi
  touch "$file"
  if [[ "$file" == "$DOTFILES_PATH/mac/brew/Brewfile" ]]; then
    # Keep the shared Brewfile's profile/local includes at the end: insert above them.
    local tmp
    tmp="$(mktemp)"
    awk -v marker="$DRIFT_MARKER" -v line="$line" '
      /^# --- Profile packages/ && !done {
        if (!seen) print marker " (move into the right section) ---"
        print line; print ""; done = 1
      }
      index($0, marker) == 1 { seen = 1 }
      { print }
      END { if (!done) print line }
    ' "$file" >"$tmp" && cat "$tmp" >"$file" && rm -f "$tmp"
  else
    grep -qF "$DRIFT_MARKER" "$file" || printf '\n%s ---\n' "$DRIFT_MARKER" >>"$file"
    echo "$line" >>"$file"
  fi
  info "added   $line -> ${file/#$HOME/~}"
}

drift_add() {
  local to=shared item kind name file
  [[ "${1:-}" == --to ]] && { to="${2:-}"; shift 2; }
  [[ "${1:-}" == --to=* ]] && { to="${1#*=}"; shift; }
  case "$to" in
    shared) file="$DOTFILES_PATH/mac/brew/Brewfile" ;;
    profile) file="$DOTFILES_PATH/profiles/$(dotfiles_profile)/Brewfile" ;;
    local) file="$HOME/.Brewfile.local" ;;
    *) die "--to must be shared, profile or local" ;;
  esac
  (($#)) || die "Usage: dot drift add [--to shared|profile|local] brew:NAME cask:NAME vscode:ID"
  for item in "$@"; do
    kind="${item%%:*}" name="${item#*:}"
    case "$kind" in
      brew | cask)
        if declared "$kind" | grep -qx "${name##*/}"; then info "ok      $kind $name already declared"; continue; fi
        drift_append "$file" "$kind \"$name\""
        ;;
      vscode)
        if declared_vscode | grep -qx "$(tr '[:upper:]' '[:lower:]' <<<"$name")"; then info "ok      $name already listed"; continue; fi
        if [[ "$DRY_RUN" == 1 ]]; then info "[dry-run] extensions.txt += $name"; continue; fi
        echo "$name" >>"$VSCODE_EXTENSIONS"
        info "added   $name -> ides/vscode/extensions.txt"
        ;;
      *) die "Unknown kind in '$item' (use brew:, cask: or vscode:)" ;;
    esac
  done
  ok "Done. Review with: git -C $DOTFILES_PATH diff"
}
