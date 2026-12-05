# AI in the terminal, powered by Claude Code (`claude -p`). Uses Haiku for
# speed; override with DOT_AI_MODEL=sonnet. Everything is a no-op without claude.
(( $+commands[claude] )) || return 0

: "${DOT_AI_MODEL:=haiku}"

_ai() { command claude -p --model "$DOT_AI_MODEL" "$@" 2>/dev/null | sed '/^```/d'; }

# ask "¿cómo libero el puerto 8080?"  → short answer right in the terminal
ask() {
  [[ $# -eq 0 ]] && { echo 'uso: ask "pregunta"'; return 1; }
  _ai "Answer in Spanish, briefly, for a developer on macOS ($(uname -m)) using zsh. $*"
}

# explain tar -xzvf foo.tgz  → what a command and each flag does
explain() {
  [[ $# -eq 0 ]] && { echo 'uso: explain <comando>'; return 1; }
  _ai "Explain in Spanish, briefly, what this shell command does and each flag. Warn if it is destructive: $*"
}

# some_command 2>&1 | why  → explains an error and how to fix it
why() {
  _ai "This is terminal output from macOS/zsh. In Spanish: what went wrong, and the exact command to fix it."
}

# aic: writes a Conventional Commits message for the staged changes and opens
# it in the editor so you can review it before committing.
aic() {
  git diff --cached --quiet && { echo "No hay cambios en stage (git add …)"; return 1; }
  local msg
  msg="$(git diff --cached | _ai "Write a Conventional Commits message for this diff: \
'type(scope): subject' (imperative, max 72 chars), then a blank line and a short body only if useful. \
Output only the message.")"
  [[ -z "$msg" ]] && { echo "Claude no respondió"; return 1; }
  git commit -e -m "$msg"
}

# Ctrl+G: turns the natural-language text in your prompt into a command.
# Type e.g. "borra las imágenes docker sin usar", press Ctrl+G, review, Enter.
_ai_cmd_widget() {
  [[ -z "$BUFFER" ]] && return
  local request="$BUFFER" cmd
  zle -M "🤖 Claude está pensando…"
  cmd="$(_ai "Convert this request into ONE zsh command for macOS ($(uname -m)). \
Reply with only the command on a single line: no markdown, no explanation. Request: $request")"
  zle -M ""
  if [[ -n "$cmd" ]]; then
    BUFFER="$cmd"
    CURSOR=${#BUFFER}
  fi
  zle reset-prompt
}
zle -N _ai_cmd_widget
bindkey '^g' _ai_cmd_widget
