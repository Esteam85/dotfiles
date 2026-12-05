#!/usr/bin/env bash
# Backwards-compatible entry point: same as `dot install [step...]`.
# On a brand-new Mac use bootstrap.sh instead (see README).
DOTFILES_PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export DOTFILES_PATH
exec "$DOTFILES_PATH/bin/dot" install "$@"
