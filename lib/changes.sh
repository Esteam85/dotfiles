# shellcheck shell=bash
# Uncommitted changes in the dotfiles repo: list, show, commit and discard them.
# Commits go through the repo's hooks (shellcheck, Conventional Commits) and are
# signed as usual. Discarding never loses work: the diff is saved first.

# shellcheck source=lib/links.sh
source "$DOTFILES_PATH/lib/links.sh"

CHANGES_STATE="$HOME/.local/state/dotfiles/discarded"

_git() { git -C "$DOTFILES_PATH" "$@"; }

# Prints "status<TAB>path<TAB>staged<TAB>added<TAB>deleted<TAB>linked-to<TAB>from" per change.
# status: M modified, A new and staged, D deleted, R renamed, ? untracked.
# added/deleted are "-" for binary files; linked-to is where an app or tool reads
# the file from when the repo file is a symlink target (so it changes by itself);
# from is the original path of a rename or copy (path is the new one), else empty.
# Fields may be empty: read them with awk or cut, never with `IFS=$'\t' read`,
# which collapses consecutive tabs.
changes_list() {
  local rec xy path status staged add del stat linked links from
  links="$(links_list_all)"
  while IFS= read -r -d '' rec; do
    xy="${rec:0:2}"
    path="${rec:3}"
    from=""
    if [[ "${xy:0:1}" == R || "${xy:0:1}" == C ]]; then
      IFS= read -r -d '' from || true # the original name of a rename follows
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
    printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$status" "$path" "$staged" "${add:--}" "${del:--}" "${linked/#$HOME/~}" "$from"
  done < <(_git status --porcelain=v1 -z --untracked-files=all)
}

changes_report() {
  local line status path add del linked from n=0
  step "Changes in the repo"
  while IFS= read -r line; do
    n=$((n + 1))
    status="$(_field "$line" 1)"; path="$(_field "$line" 2)"; add="$(_field "$line" 4)"
    del="$(_field "$line" 5)"; linked="$(_field "$line" 6)"; from="$(_field "$line" 7)"
    [[ -z "$from" ]] || path="$from -> $path"
    if [[ "$add" == - ]]; then
      info "$status  $path  (binary)${linked:+  · used by $linked}"
    else
      info "$status  $path  +$add -$del${linked:+  · used by $linked}"
    fi
  done < <(changes_list)
  if ((n == 0)); then ok "No uncommitted changes"; return 0; fi
  info "Show: dot changes diff <path> · Commit: dot changes commit -m \"msg\" <path>... · Revert: dot changes discard <path>"
}

# _field <tab-separated line> <n>: field n, empty fields included.
_field() { awk -F'\t' -v n="$2" '{ print $n }' <<<"$1"; }

# Dies unless $1 is one of the repo's current changes. Sets CHANGE_STATUS and
# CHANGE_FROM (the original path when it is a rename, else empty) and
# CHANGE_RISKY=1 for a binary file that an app rewrites by itself.
_change_known() {
  local line
  line="$(changes_list | awk -F'\t' -v p="$1" '$2 == p { print }')"
  [[ -n "$line" ]] || die "Not an uncommitted change: $1 (see: dot changes)"
  CHANGE_STATUS="$(_field "$line" 1)"
  CHANGE_FROM="$(_field "$line" 7)"
  CHANGE_RISKY=0
  if [[ "$(_field "$line" 4)" == - && -n "$(_field "$line" 6)" ]]; then CHANGE_RISKY=1; fi
}

# Refuses a binary that an app rewrites by itself unless --force was given:
# it cannot be reviewed, may hold personal data, and replacing it under a
# running app corrupts it.
_guard_risky() {
  local path="$1" force="$2"
  [[ "$CHANGE_RISKY" == 1 && "$force" != 1 ]] || return 0
  die "$path is a binary that an app rewrites by itself (see: dot changes diff $path). Pass --force if you really mean it."
}

changes_diff() {
  local path="${1:?Usage: dot changes diff <path>}" add linked bytes line
  _change_known "$path"
  line="$(changes_list | awk -F'\t' -v p="$path" '$2 == p { print }')"
  add="$(_field "$line" 4)"; linked="$(_field "$line" 6)"
  if [[ "$add" == - ]]; then
    bytes="$(wc -c <"$DOTFILES_PATH/$path" 2>/dev/null | tr -d ' ' || echo 0)"
    info "Binary file ($bytes bytes): a diff cannot be shown."
    [[ -z "$linked" ]] || info "It is the live file of $linked, so the app that uses it rewrites it."
    return 0
  fi
  if [[ "$CHANGE_STATUS" == '?' ]]; then
    (cd "$DOTFILES_PATH" && git --no-pager diff --no-color --no-index -- /dev/null "$path") || true
  else
    # a rename also names its original path, so git shows it as a rename
    if [[ -n "$CHANGE_FROM" ]]; then
      _git --no-pager diff --no-color -M HEAD -- "$CHANGE_FROM" "$path"
    else
      _git --no-pager diff --no-color HEAD -- "$path"
    fi
  fi
}

# changes_commit -m <message> <path>...: commits only those paths.
changes_commit() {
  local msg="" paths=() specs=() adds=() p force=0
  while (($#)); do
    case "$1" in
      -m) msg="${2:-}"; shift 2 ;;
      --force) force=1; shift ;;
      --) shift; paths+=("$@"); break ;;
      *) paths+=("$1"); shift ;;
    esac
  done
  [[ -n "${msg// }" ]] || die "Usage: dot changes commit -m \"type: message\" <path>..."
  ((${#paths[@]})) || die "Pick at least one path (see: dot changes)"
  # A renamed file is two paths to git: commit the old one too, or its deletion
  # would stay staged and the history would end up with both files.
  for p in "${paths[@]}"; do
    _change_known "$p"
    _guard_risky "$p" "$force"
    specs+=("$p")
    if [[ -n "$CHANGE_FROM" ]]; then
      specs+=("$CHANGE_FROM") # a rename is already in the index: nothing to add
    else
      adds+=("$p")
    fi
  done
  step "Committing ${#paths[@]} file(s)"
  ((${#adds[@]} == 0)) || run git -C "$DOTFILES_PATH" add -A -- "${adds[@]}"
  # --only: ignore anything else that happens to be staged.
  run git -C "$DOTFILES_PATH" commit --only -m "$msg" -- "${specs[@]}" || die "Commit refused (read the hook output above)"
  ok "Committed: $msg"
  info "Push it yourself when you are ready: git push (never done automatically)"
}

# changes_discard <path>: reverts a tracked file after saving its diff.
changes_discard() {
  local path="${1:?Usage: dot changes discard <path> [--force]}" force=0 patch
  [[ "${2:-}" != --force ]] || force=1
  _change_known "$path"
  # Nothing is saved or touched until these checks pass: git cannot restore a path HEAD does not have.
  [[ "$CHANGE_STATUS" != '?' ]] || die "$path is a new file: nothing to revert (delete it by hand if you do not want it)"
  [[ "$CHANGE_STATUS" != A ]] || die "$path is a new staged file: nothing to revert (unstage it with git restore --staged $path)"
  [[ -z "$CHANGE_FROM" ]] || die "$path was renamed from $CHANGE_FROM: undo it with git mv $path $CHANGE_FROM"
  _guard_risky "$path" "$force"
  # The whole path in the name, so two files with the same name cannot overwrite each other's patch.
  patch="$CHANGES_STATE/$(date +%Y%m%d%H%M%S)-${path//\//__}.patch"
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
