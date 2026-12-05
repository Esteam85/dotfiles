# Loaded by every zsh (interactive or not). Keep it tiny: only variables.
export DOTFILES_PATH="$HOME/.dotfiles"
export DEVELOPMENT_PATH="$HOME/Development"
export ZSH="$HOME/.oh-my-zsh"
path=("$HOME/.local/bin" $path)

# Machine profile (see profiles/). Saved choice first, then auto-detect; same
# logic as dotfiles_profile in lib/common.sh. Not exported on purpose, so
# `dot profile <name>` takes effect in the next shell.
if [[ -s "$HOME/.config/dotfiles/profile" ]]; then
  DOTFILES_PROFILE="$(<"$HOME/.config/dotfiles/profile")"
elif [[ -e "$HOME/.ssh/work.pub" || -d "$HOME/.toolx" ]]; then
  DOTFILES_PROFILE=work
else
  DOTFILES_PROFILE=personal
fi
