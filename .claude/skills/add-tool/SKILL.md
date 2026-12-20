---
name: add-tool
description: Add a new tool, app, alias, function, dotfile or macOS setting to these dotfiles the right way. Use when the user says "agrega/add X", "instala X en todas mis Macs", "quiero un alias para…".
---

# Add something to the dotfiles

Pick the right home, change only that, and verify. First decide: is it for **every
Mac** (shared files below) or **only this one**? Machine-only things go in
`profiles/<profile>/` (`zshrc.zsh`, `gitconfig`, `Brewfile`, `links.txt`); see the
active one with `dot profile`.

| Request | Where |
|---|---|
| CLI tool / app | `mac/brew/Brewfile`, in the matching section. Check the exact name with `brew info <name>` / `brew info --cask <name>`; add the tap line at the top if it is a third-party tap. |
| Alias | `shell/aliases.sh`, in the matching group. Check it does not shadow a command (`type <name>`). Also add a line to `shell/cheatsheet.txt` (`dot cheatsheet --check` fails without it). |
| Shell function / keybinding | `shell/functions.sh` (AI-related ones in `shell/ai.zsh`), plus its line in `shell/cheatsheet.txt`. |
| Environment variable | `shell/exports.sh`; PATH entries in `shell/zsh/.zprofile`. |
| Config file to sync (e.g. `~/.config/foo/config`) | Copy it into the repo (e.g. `config/foo/config`), add `config/foo/config -> $HOME/.config/foo/config` to `symlinks/links.txt`, run `dot link`. |
| macOS setting | A line in `mac/defaults.txt` (`group \| description \| domain \| key \| type \| value`) so `dot macos`/doctor check it; only arrays and non-`defaults` settings go in `mac/macos.sh`. Also add its explanation to `settingHelp` in `tui/help.go` (a test fails otherwise). |
| VS Code extension | `ides/vscode/extensions.txt`. |
| Company-specific, secret or one-Mac-only | `~/.zshrc.local`, `~/.gitconfig.local` or `~/.Brewfile.local`; never the repo (it is public). |

Then:
1. Apply it on this machine (`brew install …`, `dot link`, `dot install macos`, or `exec zsh`).
2. Run the checks from CLAUDE.md ("Verify before finishing").
3. Suggest a conventional commit, e.g. `feat(brew): add ripgrep`.
