# Interactive zsh, shared by every Mac. Managed by ~/.dotfiles (dot edit).
# Machine-specific config: profiles/$DOTFILES_PROFILE/zshrc.zsh (in git) and
# ~/.zshrc.local (private, never committed).

source "$DOTFILES_PATH/shell/exports.sh"

# --- Oh My Zsh ---------------------------------------------------------------
setopt PROMPT_SUBST
ZSH_THEME="cloud"
plugins=(
  git
  macos
  web-search
  colorize
  colored-man-pages
  command-not-found
  copy-pasta
  zsh-autosuggestions
  zsh-syntax-highlighting  # must stay last
)
source "$ZSH/oh-my-zsh.sh"

# --- Our config (after OMZ so our aliases win) -------------------------------
source "$DOTFILES_PATH/shell/aliases.sh"
source "$DOTFILES_PATH/shell/functions.sh"
source "$DOTFILES_PATH/shell/ai.zsh"
source "$DOTFILES_PATH/shell/dotfiles.zsh"

# --- Tools -------------------------------------------------------------------
# fzf: Ctrl+R history, Ctrl+T files, Alt+C cd
(( $+commands[fzf] )) && source <(fzf --zsh)
# zoxide: `z foo` jumps to the most used folder matching foo, `zi` to pick one
(( $+commands[zoxide] )) && eval "$(zoxide init zsh)"

# Node: keep nvm on machines that already have Node versions installed with it,
# otherwise fnm (faster; switches automatically on .nvmrc / .node-version).
if [[ -n "$(echo "$HOME"/.nvm/versions/node/*(N[1]))" && -s "${HOMEBREW_PREFIX:-/opt/homebrew}/opt/nvm/nvm.sh" ]]; then
  export NVM_DIR="$HOME/.nvm"
  source "${HOMEBREW_PREFIX:-/opt/homebrew}/opt/nvm/nvm.sh"
elif (( $+commands[fnm] )); then
  eval "$(fnm env --use-on-cd --version-file-strategy=recursive --shell zsh)"
fi

[[ -f "$HOME/.iterm2_shell_integration.zsh" ]] && source "$HOME/.iterm2_shell_integration.zsh"

# --- Machine-specific --------------------------------------------------------
[[ -f "$DOTFILES_PATH/profiles/$DOTFILES_PROFILE/zshrc.zsh" ]] && source "$DOTFILES_PATH/profiles/$DOTFILES_PROFILE/zshrc.zsh"
# Private settings (tokens, one-off work functions…). Not in git.
[[ -f "$HOME/.zshrc.local" ]] && source "$HOME/.zshrc.local"

# SDKMAN must be last
export SDKMAN_DIR="$HOME/.sdkman"
if [[ -s "$SDKMAN_DIR/bin/sdkman-init.sh" ]]; then source "$SDKMAN_DIR/bin/sdkman-init.sh"; fi
