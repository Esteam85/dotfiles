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

## COMMAND-NOT-FOUND PLUGING HOMEBREW CONFIG
HB_CNF_HANDLER="$(brew --repository)/Library/Taps/homebrew/homebrew-command-not-found/handler.sh"
if [ -f "$HB_CNF_HANDLER" ]; then
source "$HB_CNF_HANDLER";
fi

# NVM
source $(brew --prefix nvm)/nvm.sh


zle         -N    _display_dirmove
bindkey  '^h'  _display_dirmove

zle -N _reverse_search
bindkey '^r' _reverse_search


# OpenSSL
export LDFLAGS="-L$(brew --prefix openssl)/lib"
export CPPFLAGS="-I$(brew --prefix openssl)/include"
export PYTHON_CONFIGURE_OPTS="--with-openssl=$(brew --prefix openssl)"

export RANGER_toolx_LOCATION=$HOME/.toolx
export RANGER_toolx_VENV_LOCATION=$HOME/.toolx/toolx_venv 
declare toolx_BIN_LOCATION="$HOME/.toolx/toolx_venv/bin"
export PATH="$PATH:$toolx_BIN_LOCATION"

#THIS MUST BE AT THE END OF THE FILE FOR SDKMAN TO WORK!!!
export SDKMAN_DIR="$HOME/.sdkman"
[[ -s "$HOME/.sdkman/bin/sdkman-init.sh" ]] && source "$HOME/.sdkman/bin/sdkman-init.sh"

# Go private for work
export GOPRIVATE=github.com/company/*,github.com/company-src/*
export GONOSUMDB=github.com/company/*,github.com/company-src/*export RANGER_toolx_LOCATION=$HOME/.toolx #Added by toolx CLI
export RANGER_toolx_VENV_LOCATION=$HOME/.toolx/toolx_venv 

# Added by toolxcli:
export PATH="$HOME/.toolx/toolx_venv/bin:$PATH" # Added by toolxcli

#oh-my-zsh
source $ZSH/oh-my-zsh.sh
test -e "${HOME}/.iterm2_shell_integration.zsh" && source "${HOME}/.iterm2_shell_integration.zsh"
# Added by Python Dev Environment Installer
export HOMEBREW_BIN_LOCATION="/opt/homebrew/bin"
export PATH="$HOMEBREW_BIN_LOCATION:$PATH"
# Added by Python Dev Environment Installer

# Added by toolx CLI installation process
                export toolx_BIN_LOCATION="$HOME/.toolx/toolx_venv/bin"
                export PATH="$PATH:$toolx_BIN_LOCATION"
                # Added by toolx CLI installation processexport PATH="$HOME/.local/bin:$PATH"
export PATH="$HOME/.local/bin:$PATH"
