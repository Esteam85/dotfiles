# shellcheck shell=bash
# Cheatsheet of the shell shortcuts this repo defines (aliases, functions, key
# bindings) and the ones its plugins bring. The data lives in shell/cheatsheet.txt:
#   group | name | what it does | example (optional; may contain "|")

CHEATSHEET="${DOTFILES_PATH:?}/shell/cheatsheet.txt"

# Prints "group<TAB>name<TAB>description<TAB>example" per entry, in file order.
cheatsheet_list() {
  [[ -f "$CHEATSHEET" ]] || return 0
  awk -F'|' '
    function trim(s) { gsub(/^[[:space:]]+|[[:space:]]+$/, "", s); return s }
    /^[[:space:]]*(#|$)/ { next }
    NF >= 3 {
      ex = ""
      for (i = 4; i <= NF; i++) ex = ex (i > 4 ? "|" : "") $i
      print trim($1) "\t" trim($2) "\t" trim($3) "\t" trim(ex)
    }' "$CHEATSHEET"
}

cheatsheet_report() {
  local group name desc example last=""
  while IFS=$'\t' read -r group name desc example; do
    [[ "$group" != "$last" ]] && { step "$group"; last="$group"; }
    printf '   %s%-12s%s %s\n' "$C_BOLD" "$name" "$C_RESET" "$desc"
    [[ -n "$example" ]] && info "             ej: $example"
  done < <(cheatsheet_list)
  return 0
}

# Names defined by shell/*.sh and shell/*.zsh that a person can type.
cheatsheet_defined() {
  local f
  for f in "$DOTFILES_PATH"/shell/*.sh "$DOTFILES_PATH"/shell/*.zsh; do
    [[ -f "$f" ]] || continue
    # aliases
    sed -n -E "s/^alias ([^=]+)=.*/\1/p" "$f"
    # public functions (name() { ... } or function name {), not _private ones
    sed -n -E 's/^function ([a-zA-Z][a-zA-Z0-9_-]*).*/\1/p; s/^([a-zA-Z][a-zA-Z0-9_-]*)\(\) *\{.*/\1/p' "$f"
    # key bindings: bindkey '^g' -> Ctrl+G
    sed -n -E "s/^bindkey '\\^(.)'.*/Ctrl+\1/p" "$f" | tr '[:lower:]' '[:upper:]' | sed 's/^CTRL+/Ctrl+/'
  done | sort -u
}

# Fails (listing them) when something the repo defines has no cheatsheet entry.
cheatsheet_check() {
  local name missing=0 listed
  listed="$(cheatsheet_list | cut -f2)"
  while IFS= read -r name; do
    [[ -n "$name" ]] || continue
    if ! grep -qxF -- "$name" <<<"$listed"; then
      err "Not in shell/cheatsheet.txt: $name"
      missing=$((missing + 1))
    fi
  done < <(cheatsheet_defined)
  ((missing == 0)) || return 1
  ok "Every alias, function and key binding is in the cheatsheet"
}
