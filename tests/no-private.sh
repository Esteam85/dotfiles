#!/usr/bin/env bash
# Fails when tracked files contain things that belong in ~/.*.local instead:
# absolute home paths (/Users/<name>) or email addresses other than the personal one.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

ALLOWED_EMAILS='contacto@econtreras\.net|noreply@anthropic\.com|your\.email@company\.com'
files=()
while IFS= read -r f; do [[ -f "$f" && ! -L "$f" ]] && files+=("$f"); done < <(
  git ls-files | grep -v -e '^mac/oh-my-zsh/' -e '^mac/Rocket/' -e '^tests/no-private.sh$')
bad=0

if hits=$(grep -nE '/Users/[A-Za-z0-9._-]+' "${files[@]}" 2>/dev/null); then
  echo "❌ Absolute home paths (use \$HOME or ~):"; echo "$hits"; bad=1
fi
if hits=$(grep -noE '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}' "${files[@]}" 2>/dev/null | grep -vE "$ALLOWED_EMAILS" | grep -v '@github\.com'); then
  echo "❌ Unexpected email addresses (company identities go in ~/.gitconfig.local):"; echo "$hits"; bad=1
fi
((bad == 0)) && echo "✅ No private paths or emails"
exit "$bad"
