---
name: sync-machine
description: Find drift between this Mac and the dotfiles (packages, apps, VS Code extensions, symlinks, shell config edited in place) and propose bringing it into the repo. Use for "sincroniza", "qué me falta en dotfiles", "captura lo que instalé", before migrating to a new Mac.
---

# Capture this machine's drift into the dotfiles

Gather, do not change anything yet:
1. `dot doctor` for broken links and general health.
2. Packages installed but not in the Brewfile:
   `brew bundle cleanup --file=mac/brew/Brewfile` (formulae + casks)
   and `brew leaves --installed-on-request` (ignore libraries that are only dependencies).
3. Apps in `/Applications` not managed by brew: `brew list --cask` vs `ls /Applications`
   (suggest the cask name when one exists: `brew search --cask <name>`).
4. VS Code: `code --list-extensions` vs `ides/vscode/extensions.txt`.
5. Shell: anything appended to `~/.zshrc.local`, `~/.zprofile` backups
   (`ls ~/.*.backup.*`) or tools that installers added to non-managed files.

Report a short table: item, where it is, suggested place in the repo
(follow the `add-tool` skill). Ask which ones to keep, then apply, verify, and
suggest a `feat:`/`chore:` commit. Never add secrets or work-only items.
