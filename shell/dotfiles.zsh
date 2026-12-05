# Tells you when a newer dotfiles release is on GitHub. The network check runs
# in the background at most once a day, so the prompt never waits for it.
() {
  zmodload zsh/datetime
  local cache="${XDG_CACHE_HOME:-$HOME/.cache}/dotfiles" last=0
  if [[ -f "$cache/update-available" ]]; then
    print -P "%F{yellow}🆕 dotfiles v$(<"$cache/update-available") disponible → %Bdot update%b%f"
  fi
  [[ -f "$cache/last-check" ]] && last="$(<"$cache/last-check")"
  if (( EPOCHSECONDS - last > 86400 )) && (( $+commands[dot] )); then
    dot check --quiet &>/dev/null &!
  fi
}
