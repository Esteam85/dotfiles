# Login shell: PATH setup. (Runs after macOS path_helper, so our order wins.)
if [[ -x /opt/homebrew/bin/brew ]]; then
  eval "$(/opt/homebrew/bin/brew shellenv)"
elif [[ -x /usr/local/bin/brew ]]; then
  eval "$(/usr/local/bin/brew shellenv)"
fi

typeset -U path  # no duplicate PATH entries
path=(
  "$DOTFILES_PATH/bin"     # the `dot` CLI
  "$HOME/.local/bin"
  "$HOME/go/bin"
  $path
  "$HOME/Library/Application Support/JetBrains/Toolbox/scripts"
)
export PATH
