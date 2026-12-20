# shellcheck shell=bash
# Uncommitted changes in the dotfiles repo: list, show, commit and discard them.
# Commits go through the repo's hooks (shellcheck, Conventional Commits) and are
# signed as usual. Discarding never loses work: the diff is saved first.

# shellcheck source=lib/links.sh
source "$DOTFILES_PATH/lib/links.sh"

CHANGES_STATE="$HOME/.local/state/dotfiles/discarded"

_git() { git -C "$DOTFILES_PATH" "$@"; }

# Prints "status<TAB>path<TAB>staged<TAB>added<TAB>deleted<TAB>linked-to" per change.
# status: M modified, A new and staged, D deleted, R renamed, ? untracked.
# added/deleted are "-" for binary files; linked-to is where an app or tool reads
# the file from when the repo file is a symlink target (so it changes by itself).
changes_list() {
  local rec xy path status staged add del stat linked links
  links="$(links_list_all)"
  while IFS= read -r -d '' rec; do
    xy="${rec:0:2}"
    path="${rec:3}"
    if [[ "${xy:0:1}" == R || "${xy:0:1}" == C ]]; then
      IFS= read -r -d '' _ || true # the original name of a rename follows
    fi
    case "$xy" in
      '??') status='?' ;;
      *D*) status=D ;;
      R* | C*) status=R ;;
      A* | ' A') status=A ;;
      *) status=M ;;
    esac
    staged=0
    [[ "${xy:0:1}" != ' ' && "$xy" != '??' ]] && staged=1
    if [[ "$status" == '?' ]]; then
      stat="$(_git diff --no-index --numstat -- /dev/null "$path" 2>/dev/null || true)"
    else
      stat="$(_git diff HEAD --numstat -- "$path" 2>/dev/null || true)"
    fi
    add="$(awk 'NR == 1 { print $1 }' <<<"$stat")"
    del="$(awk 'NR == 1 { print $2 }' <<<"$stat")"
    linked="$(awk -F'\t' -v p="$DOTFILES_PATH/$path" '$1 == p { print $2; exit }' <<<"$links")"
    printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$status" "$path" "$staged" "${add:--}" "${del:--}" "${linked/#$HOME/~}"
  done < <(_git status --porcelain=v1 -z --untracked-files=all)
}

changes_report() {
  local status path staged add del linked n=0
  step "Changes in the repo"
  while IFS=$'\t' read -r status path staged add del linked; do
    n=$((n + 1))
    if [[ "$add" == - ]]; then
      info "$status  $path  (binary)${linked:+  · used by $linked}"
    else
      info "$status  $path  +$add -$del${linked:+  · used by $linked}"
    fi
  done < <(changes_list)
  if ((n == 0)); then ok "No uncommitted changes"; return 0; fi
  info "Show: dot changes diff <path> · Commit: dot changes commit -m \"msg\" <path>... · Revert: dot changes discard <path>"
}

# Dies unless $1 is one of the repo's current changes. Sets CHANGE_STATUS.
_change_known() {
  local status path
  while IFS=$'\t' read -r status path _; do
    if [[ "$path" == "$1" ]]; then CHANGE_STATUS="$status"; return 0; fi
  done < <(changes_list)
  die "Not an uncommitted change: $1 (see: dot changes)"
}

changes_diff() {
  local path="${1:?Usage: dot changes diff <path>}" add linked bytes
  _change_known "$path"
  IFS=$'\t' read -r add linked < <(changes_list | awk -F'\t' -v p="$path" '$2 == p { print $4 "\t" $6 }')
  if [[ "$add" == - ]]; then
    bytes="$(wc -c <"$DOTFILES_PATH/$path" 2>/dev/null | tr -d ' ' || echo 0)"
    info "Binary file ($bytes bytes): a diff cannot be shown."
    [[ -z "$linked" ]] || info "It is the live file of $linked, so the app that uses it rewrites it."
    return 0
  fi
  if [[ "$CHANGE_STATUS" == '?' ]]; then
    (cd "$DOTFILES_PATH" && git --no-pager diff --no-color --no-index -- /dev/null "$path") || true
  else
    _git --no-pager diff --no-color HEAD -- "$path"
  fi
}

# changes_commit -m <message> <path>...: commits only those paths.
changes_commit() {
  local msg="" paths=() p
  while (($#)); do
    case "$1" in
      -m) msg="${2:-}"; shift 2 ;;
      --) shift; paths+=("$@"); break ;;
      *) paths+=("$1"); shift ;;
    esac
  done
  [[ -n "${msg// }" ]] || die "Usage: dot changes commit -m \"type: message\" <path>..."
  ((${#paths[@]})) || die "Pick at least one path (see: dot changes)"
  for p in "${paths[@]}"; do _change_known "$p"; done
  step "Committing ${#paths[@]} file(s)"
  run git -C "$DOTFILES_PATH" add -- "${paths[@]}"
  # --only: ignore anything else that happens to be staged.
  run git -C "$DOTFILES_PATH" commit --only -m "$msg" -- "${paths[@]}" || die "Commit refused (read the hook output above)"
  ok "Committed: $msg"
  info "Push it yourself when you are ready: git push (never done automatically)"
}

# changes_discard <path>: reverts a tracked file after saving its diff.
changes_discard() {
  local path="${1:?Usage: dot changes discard <path>}" patch
  _change_known "$path"
  [[ "$CHANGE_STATUS" != '?' ]] || die "$path is a new file: nothing to revert (delete it by hand if you do not want it)"
  patch="$CHANGES_STATE/$(date +%Y%m%d%H%M%S)-$(basename "$path").patch"
  step "Reverting $path"
  run mkdir -p "$CHANGES_STATE"
  if [[ "$DRY_RUN" == 1 ]]; then
    info "[dry-run] would save the diff to ${patch/#$HOME/~} and restore $path from HEAD"
    return 0
  fi
  _git diff --binary HEAD -- "$path" >"$patch"
  _git checkout HEAD -- "$path"
  ok "Reverted $path"
  info "Your changes are saved: git -C ~/.dotfiles apply ${patch/#$HOME/~}"
}
