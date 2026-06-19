#shell init
source "$DOTFILES_PATH/shell/init.sh"

#ZSH options
setopt PROMPT_SUBST

ZSH_THEME="cloud"
plugins=(
    git
    zsh-autosuggestions
    web-search
    macos
    colorize
    zsh-syntax-highlighting
    colored-man-pages
    command-not-found
    copy-pasta
    z
    )

#oh-my-zsh
source $ZSH/oh-my-zsh.sh

## COMMAND-NOT-FOUND PLUGIN HOMEBREW CONFIG
HB_CNF_HANDLER="$(brew --repository)/Library/Taps/homebrew/homebrew-command-not-found/handler.sh"
if [ -f "$HB_CNF_HANDLER" ]; then
  source "$HB_CNF_HANDLER"
fi

# NVM
source $(brew --prefix nvm)/nvm.sh

zle      -N   _display_dirmove
bindkey '^h' _display_dirmove

zle -N _reverse_search
bindkey '^r' _reverse_search

# OpenSSL
export LDFLAGS="-L$(brew --prefix openssl)/lib"
export CPPFLAGS="-I$(brew --prefix openssl)/include"
export PYTHON_CONFIGURE_OPTS="--with-openssl=$(brew --prefix openssl)"

# Homebrew
export HOMEBREW_BIN_LOCATION="/opt/homebrew/bin"
export PATH="$HOMEBREW_BIN_LOCATION:$PATH"

# toolx CLI
export RANGER_toolx_LOCATION="$HOME/.toolx"
export RANGER_toolx_VENV_LOCATION="$HOME/.toolx/toolx_venv"
export toolx_BIN_LOCATION="$HOME/.toolx/toolx_venv/bin"
export PATH="$toolx_BIN_LOCATION:$PATH"

toolx() {
  if [[ "$1" != "get" || -z "$2" ]]; then
    command toolx "$@"
    return $?
  fi

  local repo_path="$HOME/Development/toolx_$2"
  local ssh_config="$HOME/.ssh/config"

  command toolx "$@"
  local exit_code=$?

  # toolx exits 0 even on clone failure; detect real success by checking the repo
  local clone_ok=false
  git -C "$repo_path" rev-parse HEAD &>/dev/null && clone_ok=true

  if [[ "$clone_ok" == false ]] && ! grep -q "Host github.com-emu" "$ssh_config" 2>/dev/null; then
    echo "⚡ toolx get failed, adding github.com-emu host and retrying..."

    # Remove partial dir left by the failed attempt (toolx aborts if dir exists)
    if [[ -d "$repo_path" ]] && ! git -C "$repo_path" rev-parse --git-dir &>/dev/null; then
      rm -rf "$repo_path"
    fi

    mkdir -p "$HOME/.ssh" && chmod 700 "$HOME/.ssh"
    printf '\n# BEGIN toolx-emu-temp\nHost github.com-emu\n  HostName github.com\n  User git\n# END toolx-emu-temp\n' >> "$ssh_config"
    chmod 600 "$ssh_config"

    command toolx "$@"
    exit_code=$?

    sed -i '' '/# BEGIN toolx-emu-temp/,/# END toolx-emu-temp/d' "$ssh_config"
    echo "✔ Removed temporary github.com-emu host"
  fi

  if [[ $exit_code -eq 0 && -d "$repo_path/.git" ]]; then
    local current_url
    current_url=$(git -C "$repo_path" remote get-url origin 2>/dev/null)
    if [[ "$current_url" == *"github.com-emu"* ]]; then
      git -C "$repo_path" remote set-url origin "${current_url/github.com-emu/github.com}"
      echo "✔ Remote fixed: ${current_url/github.com-emu/github.com}"
    fi
  fi

  return $exit_code
}

# Go private for work
export GOPRIVATE=github.com/company/*,github.com/company-src/*
export GONOSUMDB=github.com/company/*,github.com/company-src/*
export PATH="$HOME/go/bin:$PATH"

# Local bin
export PATH="$HOME/.local/bin:$PATH"

# Anthropic
export ANTHROPIC_MODEL="claude-sonnet-4-6"

# iTerm2 shell integration
test -e "${HOME}/.iterm2_shell_integration.zsh" && source "${HOME}/.iterm2_shell_integration.zsh"

#THIS MUST BE AT THE END OF THE FILE FOR SDKMAN TO WORK!!!
export SDKMAN_DIR="$HOME/.sdkman"
[[ -s "$HOME/.sdkman/bin/sdkman-init.sh" ]] && source "$HOME/.sdkman/bin/sdkman-init.sh"

# >>> env-wrapper initialize >>>
# Agregado automáticamente por el instalador de env-wrapper
# Para desinstalar, ejecuta: ~/.env-wrapper/uninstall.sh
export PATH="$HOME/.env-wrapper/bin:$PATH"

unalias source 2>/dev/null
unalias . 2>/dev/null
source() {
    builtin source "$@"
    local ret=$?
    if [[ -n "$VIRTUAL_ENV" ]]; then
        export PATH="$HOME/.env-wrapper/bin:$PATH"
    fi
    return $ret
}
alias .='source'

_es_wrapper_guard() {
    case ":$PATH:" in
        *":$HOME/.env-wrapper/bin:"*)
            if [[ "$PATH" != "$HOME/.env-wrapper/bin:"* ]]; then
                export PATH="$HOME/.env-wrapper/bin:${PATH//$HOME\/.env-wrapper\/bin:/}"
            fi
            ;;
        *)
            export PATH="$HOME/.env-wrapper/bin:$PATH"
            ;;
    esac
}
precmd_functions+=(_es_wrapper_guard)
# <<< env-wrapper initialize <<<

# Local secrets (not in repo)
[[ -f "$HOME/.zshrc.local" ]] && source "$HOME/.zshrc.local"

# Claude Code CLI
_claude_bin=$(ls -d "$HOME/Library/Application Support/Claude/claude-code"/*/claude.app/Contents/MacOS 2>/dev/null | sort -V | tail -1)
[[ -n "$_claude_bin" ]] && export PATH="$_claude_bin:$PATH"
unset _claude_bin
export PATH="$HOME/.local/bin:$PATH"
export PATH="$HOME/.local/bin:$PATH"

# Internal Python Registry
export PIP_INDEX_URL='https://pypi.example.com/simple'
export UV_INDEX_URL='https://pypi.example.com/simple'

# Added by git-ai installer on Fri May 29 19:20:57 -04 2026
export PATH="$HOME/.git-ai/bin:$PATH"

# Figurine welcome banner for Claude Code
claude() {
  figurine -f "Standard.flf" "Welcome to Claude Code!"
  $HOME/.local/bin/claude "$@"
}
export PATH="/opt/homebrew/opt/mysql-client/bin:$PATH"
