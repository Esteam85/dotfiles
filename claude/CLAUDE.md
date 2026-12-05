# Global instructions for Claude Code
<!-- Managed by ~/.dotfiles (claude/CLAUDE.md), symlinked to ~/.claude/CLAUDE.md. -->

## About me and my machine
- I write in Spanish: answer in Spanish; code, commits and code comments in English.
- macOS on Apple Silicon, zsh + Oh My Zsh, Homebrew. Docker runs on Colima (`docker context colima`).
- Node versions via fnm (not nvm). Go binaries in ~/go/bin.
- Handy CLIs available: eza, fzf, ripgrep (rg), fd, jq, yq, gh, zoxide.

## How I work
- Git: Conventional Commits (`feat:`, `fix:`, `chore:`…), commits are SSH-signed.
  Branch off `main`; never push or open PRs unless I ask.
- Prefer small, reviewable changes and say what you verified and how.

## My dotfiles
- My environment config lives in ~/.dotfiles, managed with the `dot` CLI
  (`dot doctor`, `dot update`, `dot install <step>`). To change shell, git, brew,
  macOS or Claude settings, edit the files in ~/.dotfiles, not the symlinks' targets.
- Private or per-machine shell config goes in ~/.zshrc.local (not in git).
