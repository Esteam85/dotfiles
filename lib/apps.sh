# shellcheck shell=bash
# Default app per file extension. The source of truth is the duti script
# mac/duti/default-app-extensions.sh: one `duti -s <bundle id> <ext> all` per
# line, grouped by the comment above them. This reads it, compares it with what
# macOS has now, and can declare this Mac's apps instead. Applying the repo's is
# `dot install apps` (the script itself). Needs only bash 3.2 and duti.

APPS_SCRIPT="${DOTFILES_PATH:?}/mac/duti/default-app-extensions.sh"

# Prints "line<TAB>group<TAB>ext<TAB>bundle id" per entry.
apps_entries() {
  awk '
    /^#!/ { next }
    /^#/ { g = $0; sub(/^# */, "", g); next }
    $1 == "duti" && $2 == "-s" && NF >= 4 { print NR "\t" (g == "" ? "Other" : g) "\t" $4 "\t" $3 }
  ' "$APPS_SCRIPT"
}

# Name of the installed app with this bundle id (empty if it is not installed).
_app_name() {
  local path
  path="$(mdfind "kMDItemCFBundleIdentifier == '$1'" 2>/dev/null | head -1)"
  path="${path##*/}"
  printf '%s\n' "${path%.app}"
}

# Prints "bundle id<TAB>name" once per distinct bundle id of the script. This
# runs in the parent shell on purpose: a cache filled inside $(...) is lost.
_app_names_table() {
  local id
  while IFS= read -r id; do
    printf '%s\t%s\n' "$id" "$(_app_name "$id")"
  done < <(apps_entries | cut -f4 | sort -u)
}

# Prints "<ok|diff|noapp><TAB>group<TAB>ext<TAB>want id<TAB>want name<TAB>current id<TAB>current name<TAB>line".
# noapp: the repo's app is not installed here, so it cannot be applied yet.
apps_list() {
  local line group ext want x cur_name cur_id want_name state names
  names="$(_app_names_table)"
  while IFS=$'\t' read -r line group ext want; do
    x="$(duti -x "$ext" 2>/dev/null </dev/null || true)"
    cur_name="$(sed -n 1p <<<"$x")"
    cur_id="$(sed -n 3p <<<"$x")"
    want_name="$(awk -F'\t' -v i="$want" '$1 == i { print $2 }' <<<"$names")"
    if [[ "$cur_id" == "$want" ]]; then
      state="ok"
    elif [[ -z "$want_name" ]]; then
      state="noapp"
    else
      state="diff"
    fi
    printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$state" "$group" "$ext" "$want" "${want_name:-not installed}" "${cur_id:-none}" "${cur_name:-none}" "$line"
  done < <(apps_entries)
}

apps_report() {
  has duti || die "dot apps needs duti (brew install duti)"
  local state group ext want want_name cur_id cur_name line last="" n=0 diff=0
  while IFS=$'\t' read -r state group ext want want_name cur_id cur_name line; do
    [[ "$group" != "$last" ]] && { step "$group"; last="$group"; }
    n=$((n + 1))
    case "$state" in
      ok) ok ".$ext  $cur_name" ;;
      noapp) warn ".$ext: $cur_name (repo: $want_name, $want)"; diff=$((diff + 1)) ;;
      *) warn ".$ext: $cur_name (repo: $want_name)"; diff=$((diff + 1)) ;;
    esac
  done < <(apps_list)
  echo
  if ((diff)); then
    info "$diff of $n extensions differ. Apply the repo's: dot install apps · keep yours: dot apps keep <ext>|--all"
  else
    ok "All $n extensions open with the app the repo declares"
  fi
}

# apps_keep <ext>...|--all: writes this Mac's current app into the duti script for
# the extensions that differ (those with no current app are left alone).
apps_keep() {
  [[ $# -gt 0 ]] || die "Usage: dot apps keep <ext>... | --all"
  local state group ext want want_name cur_id cur_name line edits="" n=0 k
  while IFS=$'\t' read -r state group ext want want_name cur_id cur_name line; do
    [[ "$state" != ok && "$cur_id" != none ]] || continue
    if [[ "$1" != --all ]]; then
      for k in "$@"; do [[ "$k" == "$ext" ]] && break; done
      [[ "$k" == "$ext" ]] || continue
    fi
    edits+="$line"$'\t'"$cur_id"$'\n'
    info "keep  .$ext: $cur_name (was $want_name)"
    n=$((n + 1))
  done < <(apps_list)
  ((n)) || { ok "Nothing to keep (already equal, no current app or unknown extension)"; return 0; }
  local tmp
  tmp="$(mktemp)"
  # Replace only the bundle id of the changed lines.
  awk 'NR == FNR { split($0, a, "\t"); v[a[1]] = a[2]; next }
    FNR in v { $3 = v[FNR] } { print }' <(printf '%s' "$edits") "$APPS_SCRIPT" >"$tmp"
  if [[ "${DRY_RUN:-0}" == 1 ]]; then
    diff -u "$APPS_SCRIPT" "$tmp" | sed -n '3,$p' | sed 's/^/   /' || true
    rm -f "$tmp"
    return 0
  fi
  cat "$tmp" >"$APPS_SCRIPT" # keep the file mode
  rm -f "$tmp"
  ok "$n extension(s) now declared with this Mac's app in mac/duti/default-app-extensions.sh (commit it)"
}
