# shellcheck shell=bash
# Install/update steps. Every step is idempotent: running it twice is safe.

ALL_STEPS=(xcode brew submodules omz bundle link dirs macos apps colima vscode)

step_xcode() {
  step "Xcode Command Line Tools"
  if xcode-select -p >/dev/null 2>&1; then ok "Already installed"; return; fi
  run xcode-select --install || true
  warn "Finish the Xcode CLT installer window, then run 'dot install' again."
  exit 1
}

step_brew() {
  step "Homebrew"
  if brew_shellenv; then
    ok "Already installed ($(brew --prefix))"
  else
    run env NONINTERACTIVE=1 /bin/bash -c \
      "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
    brew_shellenv || [[ "$DRY_RUN" == 1 ]] || die "Homebrew is not on PATH after installing it"
    ok "Homebrew installed"
  fi
}

step_submodules() {
  step "Git submodules (zsh plugins)"
  run git -C "$DOTFILES_PATH" submodule sync --quiet
  run git -C "$DOTFILES_PATH" submodule update --init --recursive
  ok "Submodules ready"
}

step_omz() {
  step "Oh My Zsh"
  local zsh_dir="${ZSH:-$HOME/.oh-my-zsh}"
  if [[ -d "$zsh_dir" ]]; then
    if [[ "${DOT_MODE:-install}" == update ]]; then
      run env ZSH="$zsh_dir" zsh "$zsh_dir/tools/upgrade.sh" || warn "Oh My Zsh upgrade failed"
    fi
    ok "Already installed"
    return
  fi
  # --keep-zshrc + RUNZSH=no: do not touch our .zshrc and do not open a new shell mid-install.
  run env RUNZSH=no CHSH=no KEEP_ZSHRC=yes sh -c \
    "$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)" "" --unattended --keep-zshrc
  ok "Oh My Zsh installed"
}

step_bundle() {
  step "Brewfile packages"
  has brew || { warn "brew not found, skipped"; return; }
  local brewfile="$DOTFILES_PATH/mac/brew/Brewfile"
  if brew bundle check --no-upgrade --file="$brewfile" >/dev/null 2>&1; then
    ok "Everything in the Brewfile is installed"
  else
    run brew bundle install --no-upgrade --file="$brewfile" || warn "Some Brewfile entries failed (see above)"
  fi
  if [[ "${DOT_MODE:-install}" == update ]]; then
    run brew upgrade || warn "brew upgrade reported errors"
  fi
  local extra
  extra="$(brew bundle cleanup --file="$brewfile" 2>/dev/null | grep -v -e '^Would' -e '^Run ' || true)"
  if [[ -n "$extra" ]]; then
    info "Installed but not in the Brewfile (add them or run 'brew bundle cleanup --force'):"
    printf '%s\n' "$extra" | sed 's/^/     /'
  fi
}

step_link() {
  step "Symlinks (profile: $(dotfiles_profile))"
  # shellcheck source=lib/links.sh
  source "$DOTFILES_PATH/lib/links.sh"
  link_all
  ok "Symlinks in place"
}

step_dirs() {
  step "Work folders"
  run mkdir -p "$HOME/Development" "$HOME/go/bin" "$HOME/.kube" "$HOME/.aws"
  ok "Development, go, .kube and .aws folders exist"
}

step_macos() {
  step "macOS defaults"
  is_macos || { info "Not macOS, skipped"; return; }
  run bash "$DOTFILES_PATH/mac/macos.sh"
  ok "macOS defaults applied (some need a logout to take effect)"
}

step_apps() {
  step "Default apps per file extension (duti)"
  has duti || { warn "duti not installed, skipped"; return; }
  run bash "$DOTFILES_PATH/mac/duti/default-app-extensions.sh" || warn "Some apps are not installed yet; re-run: dot install apps"
  ok "Default apps set"
}

step_colima() {
  step "Colima + Docker"
  has colima || { warn "colima not installed, skipped"; return; }
  run bash "$DOTFILES_PATH/mac/docker/colima.sh"
}

step_vscode() {
  step "VS Code extensions"
  has code || { info "VS Code CLI not found, skipped"; return; }
  local installed ext
  installed="$(code --list-extensions 2>/dev/null | tr '[:upper:]' '[:lower:]')"
  while IFS= read -r ext; do
    [[ -z "$ext" || "$ext" == \#* ]] && continue
    grep -qx "$(tr '[:upper:]' '[:lower:]' <<<"$ext")" <<<"$installed" && continue
    run code --install-extension "$ext" --force >/dev/null
    info "installed $ext"
  done <"$DOTFILES_PATH/ides/vscode/extensions.txt"
  ok "Extensions in sync"
}

run_steps() {
  local s
  for s in "$@"; do
    declare -F "step_$s" >/dev/null || die "Unknown step: $s (valid: ${ALL_STEPS[*]})"
  done
  for s in "$@"; do "step_$s"; done
}
