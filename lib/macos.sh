# shellcheck shell=bash
# Declarative macOS settings (mac/defaults.txt): read, compare and write them.
# Sourced by bin/dot and by mac/macos.sh, so it only needs bash and `defaults`.

MACOS_DEFAULTS="${DOTFILES_PATH:?}/mac/defaults.txt"

# Prints "line<TAB>group<TAB>description<TAB>domain<TAB>key<TAB>type<TAB>value" per setting.
macos_settings() {
  awk -F'|' '
    /^[[:space:]]*(#|$)/ { next }
    NF == 6 {
      for (i = 1; i <= 6; i++) gsub(/^[[:space:]]+|[[:space:]]+$/, "", $i)
      print NR "\t" $1 "\t" $2 "\t" $3 "\t" $4 "\t" $5 "\t" $6
    }' "$MACOS_DEFAULTS"
}

# _defaults <domain> <verb> <key> [args...]: handles the "currentHost:" prefix.
_defaults() {
  local domain="$1" verb="$2"; shift 2
  if [[ "$domain" == currentHost:* ]]; then
    defaults -currentHost "$verb" "${domain#currentHost:}" "$@"
  else
    defaults "$verb" "$domain" "$@"
  fi
}

# Normalizes a value so the desired one and `defaults read` compare equal.
_norm() {
  case "$1" in
    bool) case "$2" in true | 1 | YES | yes) echo 1 ;; false | 0 | NO | no) echo 0 ;; *) echo "$2" ;; esac ;;
    int | float) awk -v v="$2" 'BEGIN { if (v ~ /^-?[0-9.]+$/) printf "%g\n", v; else print v }' ;;
    *) echo "$2" ;;
  esac
}

# Human form of a value: true/false for bools, "unset" when missing.
_show() {
  [[ -z "$2" ]] && { echo unset; return; }
  [[ "$1" == bool ]] && { [[ "$2" == 1 ]] && echo true || echo false; return; }
  echo "$2"
}

# Prints "<ok|diff><TAB>group<TAB>description<TAB>current<TAB>desired<TAB>key<TAB>line" per setting.
macos_list() {
  local line group desc domain key type value cur want state
  while IFS=$'\t' read -r line group desc domain key type value; do
    cur="$(_defaults "$domain" read "$key" 2>/dev/null </dev/null || true)"
    [[ -n "$cur" ]] && cur="$(_norm "$type" "$cur")"
    want="$(_norm "$type" "$value")"
    state="diff"
    [[ "$cur" == "$want" ]] && state=ok
    printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$state" "$group" "$desc" "$(_show "$type" "$cur")" "$(_show "$type" "$want")" "$key" "$line"
  done < <(macos_settings)
}

macos_report() {
  local state group desc cur want key line last="" n=0 diff=0
  while IFS=$'\t' read -r state group desc cur want key line; do
    [[ "$group" != "$last" ]] && { step "$group"; last="$group"; }
    n=$((n + 1))
    if [[ "$state" == ok ]]; then
      ok "$desc"
    else
      warn "$desc: $cur (repo: $want)  [$key]"
      diff=$((diff + 1))
    fi
  done < <(macos_list)
  echo
  if ((diff)); then
    info "$diff of $n settings differ. Apply the repo's: dot install macos · keep yours: dot macos keep <key>|--all"
  else
    ok "All $n settings match mac/defaults.txt"
  fi
}

# True when every setting matches (used by doctor).
macos_in_sync() { ! macos_list | grep -q '^diff'; }

# Writes every setting (mac/macos.sh runs this; `dot --dry-run` never gets here).
macos_apply() {
  local line group desc domain key type value
  while IFS=$'\t' read -r line group desc domain key type value; do
    _defaults "$domain" write "$key" "-$type" "$value" </dev/null
  done < <(macos_settings)
}

# macos_keep <key>...|--all: writes this Mac's current values into mac/defaults.txt
# for the settings that differ (unset ones are left alone).
macos_keep() {
  [[ $# -gt 0 ]] || die "Usage: dot macos keep <key>... | --all"
  local state group desc cur want key line edits="" n=0 k
  while IFS=$'\t' read -r state group desc cur want key line; do
    [[ "$state" == diff && "$cur" != unset ]] || continue
    if [[ "$1" != --all ]]; then
      for k in "$@"; do [[ "$k" == "$key" ]] && break; done
      [[ "$k" == "$key" ]] || continue
    fi
    edits+="$line"$'\t'"$cur"$'\n'
    info "keep  $desc: $cur (was $want)"
    n=$((n + 1))
  done < <(macos_list)
  ((n)) || { ok "Nothing to keep (already equal, unset or unknown key)"; return 0; }
  local tmp
  tmp="$(mktemp)"
  # Replace only the value after the last "|", keeping the line's alignment.
  awk -F'\t' 'NR == FNR { v[$1] = $2; next }
    FNR in v { sub(/\|[^|]*$/, "| " v[FNR]) } { print }' <(printf '%s' "$edits") "$MACOS_DEFAULTS" >"$tmp"
  if [[ "${DRY_RUN:-0}" == 1 ]]; then
    diff -u "$MACOS_DEFAULTS" "$tmp" | sed -n '3,$p' | sed 's/^/   /' || true
    rm -f "$tmp"
    return 0
  fi
  mv "$tmp" "$MACOS_DEFAULTS"
  ok "$n setting(s) now declared with this Mac's values in mac/defaults.txt (commit them)"
}
