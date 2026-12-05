---
name: release
description: Cut a new semver release of these dotfiles (VERSION, CHANGELOG, signed tag, GitHub Release). Use when the user asks to release, publish a version, bump the version or tag.
---

# Release the dotfiles

1. Check the state: `git status`, current branch must be `main` and clean,
   `git fetch --tags`, then `git log --oneline "v$(cat VERSION)..HEAD"`.
2. If there are no commits since the last tag, stop and say so.
3. Run `convco check "v$(cat VERSION)..HEAD"`. If commits are not conventional,
   tell the user which ones; `auto` bumping will ignore them.
4. Propose the bump and explain it from the commits
   (`feat!`/BREAKING → major, `feat` → minor, `fix`/`perf` → patch).
   Preview with `dot --dry-run release <level>`.
5. After the user agrees: `dot release <level>`. Show the new CHANGELOG section.
6. Only push when the user says so: `git push origin main --follow-tags`.
   The `release` workflow then creates the GitHub Release; check it with
   `gh run list --workflow release.yml -L 1` and `gh release view "v$(cat VERSION)"`.
