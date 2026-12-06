# shellcheck shell=bash
# Backups made by the dotfiles: <dest>.backup.<timestamp> (link, secrets) and
# ~/.local/state/dotfiles/migrate-<timestamp>/ (migrate, bootstrap). Restoring
# never loses the current file and cleaning moves to the Trash, never deletes.

MIGRATE_BACKUPS="$HOME/.local/state/dotfiles"

# shellcheck source=lib/links.sh
source "$DOTFILES_PATH/lib/links.sh"
# shellcheck source=lib/secrets.sh
source "$DOTFILES_PATH/lib/secrets.sh"

# Destinations that may have backups: every symlink of every profile and every secret.
backup_dests() {
  {
    links_list_all | cut -f2
    local p
    for p in $(profiles_list); do DOTFILES_PROFILE="$p" secrets_list | cut -f2; done
  } | sort -u
}

# Prints "<file|migrate><TAB><timestamp><TAB><backup path><TAB><original path>", oldest first.
backups_list() {
  _backups_find | sort -t $'\t' -k2,2
}

_backups_find() {
  local dest b
  while IFS= read -r dest; do
    for b in "$dest".backup.*; do
      [[ -e "$b" || -L "$b" ]] || continue
      printf 'file\t%s\t%s\t%s\n' "${b##*.backup.}" "$b" "$dest"
    done
  done < <(backup_dests)
  for b in "$MIGRATE_BACKUPS"/migrate-*; do
    [[ -d "$b" ]] && printf 'migrate\t%s\t%s\t%s\n' "${b##*/migrate-}" "$b" "$DOTFILES_PATH"
  done
  return 0
}

# Timestamp (YYYYmmddHHMMSS) of N days ago, BSD or GNU date.
days_ago() { date -v-"$1"d +%Y%m%d%H%M%S 2>/dev/null || date -d "$1 days ago" +%Y%m%d%H%M%S; }

# "20261205174201" -> "2026-12-05 17:42"
pretty_ts() { local t="$1"; echo "${t:0:4}-${t:4:2}-${t:6:2} ${t:8:2}:${t:10:2}"; }

backups_report() {
  local kind ts path dest n=0
  step "Backups"
  while IFS=$'\t' read -r kind ts path dest; do
    n=$((n + 1))
    if [[ "$kind" == migrate ]]; then
      info "$(pretty_ts "$ts")  migrate  ${path/#$HOME/~}/  (old clone: git clone ${path/#$HOME/~}/local.bundle)"
    else
      info "$(pretty_ts "$ts")  file     ${path/#$HOME/~}"
    fi
  done < <(backups_list)
  ((n)) || ok "No backups"
  ((n)) && info "Restore: dot backups restore <path> · Old ones to the Trash: dot backups clean [--older-than DAYS]"
  return 0
}

# backups_restore <backup path>: puts a file backup back in place. The current
# file is backed up first (or removed if it is our own symlink).
backups_restore() {
  local target="$1" kind ts path dest found=""
  while IFS=$'\t' read -r kind ts path dest; do
    [[ "$path" == "$target" || "${path/#$HOME/~}" == "$target" ]] && { found=1; break; }
  done < <(backups_list)
  [[ -n "$found" ]] || die "Not a dotfiles backup: $target (see: dot backups)"
  [[ "$kind" == file ]] || die "Migration backups are folders; restore by hand: git clone ${path/#$HOME/~}/local.bundle"
  if is_repo_link "$dest"; then
    run rm "$dest"
  elif [[ -e "$dest" || -L "$dest" ]]; then
    local keep
    keep="$dest.backup.$(date +%Y%m%d%H%M%S)"
    run mv "$dest" "$keep"
    info "backup  ${dest/#$HOME/~} -> ${keep/#$HOME/~}"
  fi
  run mv "$path" "$dest"
  ok "Restored ${dest/#$HOME/~} from $(pretty_ts "$ts")"
  [[ -L "$dest" ]] || info "It is no longer managed by the dotfiles; dot link manages it again."
}

# Moves a path to the macOS Trash (or ~/.local/share/Trash elsewhere) without overwriting.
to_trash() {
  local src="$1" trash name
  trash="$HOME/.Trash"
  is_macos || trash="$HOME/.local/share/Trash/files"
  name="$(basename "$src")"
  [[ -e "$trash/$name" ]] && name="$name.$(date +%s)"
  run mkdir -p "$trash"
  run mv "$src" "$trash/$name"
  info "trashed ${src/#$HOME/~}"
}

backups_clean() {
  local days=30 cutoff kind ts path dest n=0
  case "${1:-}" in
    --older-than) days="${2:?days}" ;;
    --older-than=*) days="${1#*=}" ;;
    --all) days=0 ;;
    "") ;;
    *) die "Usage: dot backups clean [--older-than DAYS | --all]" ;;
  esac
  [[ "$days" =~ ^[0-9]+$ ]] || die "--older-than needs a number of days"
  cutoff="$(days_ago "$days")"
  step "Moving backups older than $days day(s) to the Trash"
  while IFS=$'\t' read -r kind ts path dest; do
    [[ "$ts" < "$cutoff" ]] || continue
    to_trash "$path"
    n=$((n + 1))
  done < <(backups_list)
  ok "$n backup(s) moved to the Trash (recover them from there if needed)"
}
