# shellcheck shell=bash
# Secrets (SSH keys, ~/.*.local files) kept in a password manager instead of
# the repo. Each profile picks a provider and a list of items in
# profiles/<profile>/secrets.txt:
#
#   provider bitwarden|1password
#   <item name in the vault>  ->  <destination ($HOME expanded)>
#
# Bitwarden stores each file as the notes of a secure note; 1Password as a
# document. Item names are generic on purpose: this repo is public.

secrets_manifest() { echo "$DOTFILES_PATH/profiles/$(dotfiles_profile)/secrets.txt"; }

secrets_provider() {
  local m
  m="$(secrets_manifest)"
  [[ -f "$m" ]] || return 0
  awk '$1 == "provider" { print $2; exit }' "$m"
}

# Prints "item<TAB>dest" for every entry of the active profile.
secrets_list() {
  local m line item dest
  m="$(secrets_manifest)"
  [[ -f "$m" ]] || return 0
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ "$line" == *"->"* && "$line" != \#* ]] || continue
    item="$(echo "${line%%->*}" | sed -e 's/^ *//' -e 's/ *$//')"
    dest="$(echo "${line#*->}" | sed -e 's/^ *//' -e 's/ *$//')"
    printf '%s\t%s\n' "$item" "${dest//\$HOME/$HOME}"
  done <"$m"
}

provider_cli() {
  case "$1" in
    bitwarden) echo bw ;;
    1password) echo op ;;
    *) return 1 ;;
  esac
}

provider_package() {
  case "$1" in
    bitwarden) echo 'brew "bitwarden-cli"' ;;
    1password) echo 'cask "1password-cli"' ;;
  esac
}

# Logs in / unlocks the vault. Prompts only when there is a terminal.
vault_ready() {
  local provider="$1" status
  case "$provider" in
    bitwarden)
      has jq || { warn "jq is needed for Bitwarden (brew install jq)"; return 1; }
      status="$(bw status 2>/dev/null | jq -r .status)"
      if [[ "$status" == unauthenticated ]]; then
        [[ -t 0 ]] || return 1
        info "Bitwarden: log in (email, master password, 2FA)"
        bw login --quiet || return 1
        status=locked
      fi
      if [[ "$status" == locked ]]; then
        [[ -t 0 ]] || return 1
        info "Bitwarden: unlock the vault"
        BW_SESSION="$(bw unlock --raw)" || return 1
        export BW_SESSION
      fi
      bw sync --quiet >/dev/null 2>&1 || true
      ;;
    1password)
      op whoami >/dev/null 2>&1 && return 0
      [[ -t 0 ]] || return 1
      info "1Password: sign in (or turn on 'Integrate with 1Password CLI' in the app)"
      eval "$(op signin)" || return 1
      ;;
    *) return 1 ;;
  esac
}

# vault_get <provider> <item>: prints the stored file to stdout.
vault_get() {
  case "$1" in
    bitwarden) bw get notes "$2" 2>/dev/null ;;
    1password) op document get "$2" 2>/dev/null ;;
  esac
}

# vault_put <provider> <item> <file>: creates or updates the item.
vault_put() {
  local provider="$1" item="$2" file="$3" id
  case "$provider" in
    bitwarden)
      id="$(bw list items --search "$item" 2>/dev/null | jq -r --arg n "$item" 'map(select(.name == $n)) | .[0].id // empty')"
      if [[ -n "$id" ]]; then
        bw get item "$id" | jq --rawfile notes "$file" '.notes = $notes' | bw encode | bw edit item "$id" >/dev/null
      else
        bw get template item | jq --arg n "$item" --rawfile notes "$file" \
          '.type = 2 | .secureNote = {type: 0} | .login = null | .name = $n | .notes = $notes' |
          bw encode | bw create item >/dev/null
      fi
      ;;
    1password)
      if op document get "$item" >/dev/null 2>&1; then
        op document edit "$item" "$file" >/dev/null
      else
        op document create "$file" --title "$item" >/dev/null
      fi
      ;;
  esac
}

# Private keys and *.local files are 600; public keys 644.
secret_mode() { [[ "$1" == *.pub ]] && echo 644 || echo 600; }

# Checks the provider CLI and the vault. Returns 1 (after explaining) when not usable.
secrets_prepare() {
  local provider="$1" cli
  cli="$(provider_cli "$provider")" || { warn "Unknown secrets provider '$provider' in $(secrets_manifest)"; return 1; }
  if ! has "$cli"; then
    warn "$cli not installed: add $(provider_package "$provider") to the profile Brewfile and run dot install bundle"
    return 1
  fi
  if [[ "$DRY_RUN" == 1 ]]; then return 0; fi
  if ! vault_ready "$provider"; then
    warn "$provider vault is locked and there is no terminal to unlock it: run dot secrets pull"
    return 1
  fi
}

secrets_pull() {
  local provider item dest tmp n=0 missing=0
  provider="$(secrets_provider)"
  [[ -n "$provider" ]] || { info "No secrets.txt for profile $(dotfiles_profile), skipped"; return 0; }
  secrets_prepare "$provider" || return 0
  while IFS=$'\t' read -r item dest; do
    if [[ "$DRY_RUN" == 1 ]]; then
      info "[dry-run] $provider:$item -> ${dest/#$HOME/~}"
      continue
    fi
    tmp="$(umask 077 && mktemp)"
    if ! vault_get "$provider" "$item" >"$tmp" || [[ ! -s "$tmp" ]]; then
      rm -f "$tmp"
      warn "Not in $provider: $item (save it from a Mac that has it: dot secrets push)"
      missing=$((missing + 1))
      continue
    fi
    [[ "$(tail -c1 "$tmp")" == "" ]] || echo >>"$tmp" # keys need the trailing newline
    if [[ -f "$dest" ]] && cmp -s "$tmp" "$dest"; then
      rm -f "$tmp"
      info "ok      ${dest/#$HOME/~}"
      continue
    fi
    if [[ -e "$dest" || -L "$dest" ]]; then
      mv "$dest" "$dest.backup.$(date +%Y%m%d%H%M%S)"
      info "backup  ${dest/#$HOME/~}"
    fi
    mkdir -p "$(dirname "$dest")"
    [[ "$(dirname "$dest")" == "$HOME/.ssh" ]] && chmod 700 "$HOME/.ssh"
    install -m "$(secret_mode "$dest")" "$tmp" "$dest"
    rm -f "$tmp"
    info "restored ${dest/#$HOME/~}"
    n=$((n + 1))
  done < <(secrets_list)
  if ((missing)); then warn "$missing secret(s) missing in $provider"; else ok "Secrets in place ($n updated)"; fi
}

secrets_push() {
  local provider item dest n=0
  provider="$(secrets_provider)"
  [[ -n "$provider" ]] || die "No secrets.txt for profile $(dotfiles_profile)"
  secrets_prepare "$provider" || return 1
  while IFS=$'\t' read -r item dest; do
    [[ -f "$dest" ]] || { info "skip    ${dest/#$HOME/~} (not on this Mac)"; continue; }
    if [[ "$DRY_RUN" == 1 ]]; then info "[dry-run] ${dest/#$HOME/~} -> $provider:$item"; continue; fi
    vault_put "$provider" "$item" "$dest" || { err "Could not save $item"; continue; }
    info "saved   ${dest/#$HOME/~} -> $provider:$item"
    n=$((n + 1))
  done < <(secrets_list)
  [[ "$DRY_RUN" == 1 ]] || ok "$n secret(s) saved in $provider"
}

# Offline overview: provider, CLI, and which files exist locally.
secrets_status() {
  local provider item dest
  provider="$(secrets_provider)"
  [[ -n "$provider" ]] || { info "No secrets.txt for profile $(dotfiles_profile)"; return 0; }
  step "Secrets: $provider (profile $(dotfiles_profile))"
  if has "$(provider_cli "$provider")"; then ok "$(provider_cli "$provider") installed"; else warn "$(provider_cli "$provider") not installed"; fi
  while IFS=$'\t' read -r item dest; do
    if [[ -f "$dest" ]]; then
      ok "${dest/#$HOME/~}  ($item)"
    elif [[ "$dest" == *.local ]]; then
      info "${dest/#$HOME/~} not present (optional; dot secrets pull if you keep one)"
    else
      warn "${dest/#$HOME/~} missing  ($item)"
    fi
  done < <(secrets_list)
  info "dot secrets pull: restore from $provider · dot secrets push: save this Mac's files"
}
