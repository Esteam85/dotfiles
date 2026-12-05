# Open IDEs in the current folder
alias c.='(code $PWD &>/dev/null &)'
alias w.='(webstorm $PWD &>/dev/null &)'
alias g.='(goland $PWD &>/dev/null &)'
alias i.='(idea $PWD &>/dev/null &)'
alias p.='(pycharm $PWD &>/dev/null &)'

# cat stays plain: ccat (colorize) prints nothing for unknown types like .env
# and breaks scripts and heredocs. Use `ccat` explicitly for colored output.

# OS
alias o.='open .'
alias cdd='cd "$DEVELOPMENT_PATH"'
alias s.='exec zsh'
alias zshrc='code "$DOTFILES_PATH/shell/zsh/.zshrc"'

# eza. `ls` stays a plain listing (directories included) so it is safe to pipe.
alias ls='eza --group-directories-first'
alias ll='eza -al --group-directories-first'
alias ld='eza -lD'
alias lf='eza -lf'
alias lh='eza -dl .* --group-directories-first'
alias lt='eza -al --sort=modified'
alias lS='eza -al --sort=size'
alias tree='eza --tree --level=2'

# dotfiles
alias idf='dot install'
alias dfu='dot update'
alias dfd='dot doctor'

# Claude Code
alias cl='claude'
alias clc='claude --continue'
