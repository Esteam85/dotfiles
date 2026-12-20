#!/usr/bin/env bash
# Smoke test: runs `dot` against a throwaway $HOME. Safe to run anywhere (used by CI).
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FAKE_HOME="$(mktemp -d)"
trap 'rm -rf "$FAKE_HOME"' EXIT
export HOME="$FAKE_HOME" DOTFILES_PATH="$REPO"
unset DOTFILES_PROFILE
dot() { "$REPO/bin/dot" "$@"; }
fail() { echo "FAIL: $*" >&2; exit 1; }

echo "== help / version"
dot help >/dev/null
[[ "$(dot version)" == "dotfiles v$(cat "$REPO/VERSION")"* ]] || fail "version"

echo "== dry-run changes nothing"
dot --dry-run install link dirs >/dev/null
[[ -z "$(ls -A "$HOME")" ]] || fail "dry-run created files: $(ls -A "$HOME")"

echo "== link backs up existing files"
echo "old" >"$HOME/.zshrc"
dot link >/dev/null
[[ -L "$HOME/.zshrc" && "$(readlink "$HOME/.zshrc")" == "$REPO/shell/zsh/.zshrc" ]] || fail ".zshrc not linked"
compgen -G "$HOME/.zshrc.backup.*" >/dev/null || fail "no backup of the old .zshrc"

echo "== every manifest entry is linked"
# shellcheck source=lib/common.sh
source "$REPO/lib/common.sh"
# shellcheck source=lib/links.sh
source "$REPO/lib/links.sh"
links_check >/dev/null || fail "links_check"

echo "== link is idempotent"
before="$(find "$HOME" | sort)"
dot link >/dev/null
[[ "$(find "$HOME" | sort)" == "$before" ]] || fail "second run changed \$HOME"

echo "== profile is detected, saved and linked"
[[ "$(cat "$HOME/.config/dotfiles/profile" 2>/dev/null || true)" == "" ]] || fail "profile saved by link alone"
dot install link >/dev/null
[[ "$(cat "$HOME/.config/dotfiles/profile")" == personal ]] || fail "personal profile not saved"
[[ "$(readlink "$HOME/.config/dotfiles/profile.gitconfig")" == "$REPO/profiles/personal/gitconfig" ]] || fail "profile gitconfig"
[[ -L "$HOME/.claude/settings.json" ]] || fail "personal profile links"

echo "== switching profile relinks"
dot profile work --dry-run >/dev/null
dot profile work >/dev/null
[[ "$(readlink "$HOME/.config/dotfiles/profile.gitconfig")" == "$REPO/profiles/work/gitconfig" ]] || fail "work gitconfig"
[[ "$(cat "$HOME/.config/dotfiles/profile")" == work ]] || fail "work not saved"

echo "== every profile has the same files"
for p in "$REPO"/profiles/*/; do
  for f in Brewfile gitconfig links.txt secrets.txt zshrc.zsh; do [[ -f "$p$f" ]] || fail "$p$f missing"; done
done

echo "== unknown step is rejected"
if dot install nope >/dev/null 2>&1; then fail "unknown step accepted"; fi

echo "== status --porcelain"
grep -q '^profile=work$' <<<"$(dot status --porcelain)" || fail "status profile"
grep -q '^steps=.*tui' <<<"$(dot status --porcelain)" || fail "status steps"

echo "== uninstall removes links and restores the backup"
dot --dry-run uninstall >/dev/null
[[ -L "$HOME/.zshrc" ]] || fail "dry-run uninstall removed a link"
dot uninstall >/dev/null
[[ ! -L "$HOME/.zshrc" && "$(cat "$HOME/.zshrc")" == old ]] || fail ".zshrc backup not restored"
leftover="$(find "$HOME" -type l -exec sh -c 'case "$(readlink "$1")" in "$2"/*) echo "$1";; esac' _ {} "$REPO" \;)"
[[ -z "$leftover" ]] || fail "links left after uninstall: $leftover"

echo "== migrate moves a diverged clone to origin/main, backing it up"
G=(git -c user.name=t -c user.email=noreply@github.com -c commit.gpgsign=false -c init.defaultBranch=main)
WORK="$(mktemp -d)"
trap 'rm -rf "$FAKE_HOME" "$WORK"' EXIT
copy_tree() { (cd "$REPO" && git ls-files -co --exclude-standard -z | xargs -0 tar cf - 2>/dev/null) | tar xf - -C "$1"; }
mkdir "$WORK/seed" "$WORK/old"
copy_tree "$WORK/seed"
"${G[@]}" -C "$WORK/seed" init -q && "${G[@]}" -C "$WORK/seed" add -A && "${G[@]}" -C "$WORK/seed" commit -qm new
"${G[@]}" clone -q --bare "$WORK/seed" "$WORK/origin.git"
copy_tree "$WORK/old"
"${G[@]}" -C "$WORK/old" init -q && "${G[@]}" -C "$WORK/old" add -A && "${G[@]}" -C "$WORK/old" commit -qm "old history"
"${G[@]}" -C "$WORK/old" remote add origin "$WORK/origin.git"
echo "local edit" >>"$WORK/old/README.md"
echo "scratch" >"$WORK/old/notes.txt"
ln -s "$WORK/old/gone/oldrc" "$HOME/.oldrc"
DOTFILES_PATH="$WORK/old" "$WORK/old/bin/dot" migrate --profile work --skip submodules,tui >/dev/null
[[ "$(git -C "$WORK/old" rev-parse HEAD)" == "$(git -C "$WORK/old" rev-parse origin/main)" ]] || fail "not on origin/main"
[[ "$(git -C "$WORK/old" branch --show-current)" == main ]] || fail "not on main"
b="$(compgen -G "$HOME/.local/state/dotfiles/migrate-*")" || fail "no migrate backup"
git bundle verify -q "$b/local.bundle" 2>/dev/null || [[ -s "$b/local.bundle" ]] || fail "bad bundle"
grep -q "local edit" "$b/uncommitted.patch" || fail "uncommitted changes not saved"
grep -q notes.txt <<<"$(tar tzf "$b/untracked.tgz")" || fail "untracked files not saved"
[[ ! -L "$HOME/.oldrc" ]] || fail "dangling link not cleaned"
[[ "$(readlink "$HOME/.zshrc")" == "$WORK/old/shell/zsh/.zshrc" ]] || fail "not relinked after migrate"
[[ "$(cat "$HOME/.config/dotfiles/profile")" == work ]] || fail "profile not saved"
grep -q '^sync=in-sync$' <<<"$(DOTFILES_PATH="$WORK/old" "$WORK/old/bin/dot" status --porcelain)" || fail "status after migrate"

echo "== secrets: push then pull through fake bw and op CLIs"
STUBS="$WORK/stubs" VAULT="$WORK/vault"
mkdir -p "$STUBS" "$VAULT"
# Fake Bitwarden CLI: items are files in $VAULT, the item id is its name.
cat >"$STUBS/bw" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
V="$FAKE_VAULT"; key() { printf '%s' "$1" | tr '/' '_'; }
case "$1 ${2:-}" in
  "status "*) echo '{"status":"unlocked"}' ;;
  "sync "*) ;;
  "get notes") cat "$V/$(key "$3")" 2>/dev/null || exit 1 ;;
  "get template") echo '{"type":1,"name":"","notes":null,"login":{}}' ;;
  "get item") jq -n --arg n "$3" --rawfile notes "$V/$(key "$3")" '{id: $n, name: $n, notes: $notes}' ;;
  "list items") for f in "$V"/*; do [[ -e "$f" ]] && basename "$f"; done | tr '_' '/' | jq -R . | jq -s 'map({id: ., name: .})' ;;
  "encode "*) base64 ;;
  "create item" | "edit item") j="$(base64 -d)"; jq -j .notes <<<"$j" >"$V/$(key "$(jq -r .name <<<"$j")")" ;;
esac
EOF
cat >"$STUBS/op" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
V="$FAKE_VAULT"; key() { printf '%s' "$1" | tr '/' '_'; }
case "$1 ${2:-}" in
  "whoami "*) echo fake ;;
  "document get") cat "$V/$(key "$3")" 2>/dev/null || exit 1 ;;
  "document edit") cp "$4" "$V/$(key "$3")" ;;
  "document create") cp "$3" "$V/$(key "$5")" ;;
esac
EOF
chmod +x "$STUBS/bw" "$STUBS/op"
for p in personal work; do
  rm -rf "${VAULT:?}"/* "$HOME/.ssh"
  mkdir -p "$HOME/.ssh"
  printf 'KEY-%s\n' "$p" >"$HOME/.ssh/github-esteam85"
  echo "export FROM=$p" >"$HOME/.zshrc.local"
  echo "$p" >"$HOME/.config/dotfiles/profile"
  PATH="$STUBS:$PATH" FAKE_VAULT="$VAULT" dot secrets push >/dev/null
  [[ -s "$VAULT/dotfiles_zshrc.local" ]] || fail "$p: push did not store zshrc.local"
  rm -rf "$HOME/.ssh" "$HOME/.zshrc.local"
  echo "stale" >"$HOME/.gitconfig.local"
  PATH="$STUBS:$PATH" FAKE_VAULT="$VAULT" dot secrets pull >/dev/null 2>&1
  [[ "$(cat "$HOME/.ssh/github-esteam85")" == "KEY-$p" ]] || fail "$p: key not restored"
  [[ -n "$(find "$HOME/.ssh/github-esteam85" -perm 600)" ]] || fail "$p: key mode"
  [[ "$(cat "$HOME/.zshrc.local")" == "export FROM=$p" ]] || fail "$p: zshrc.local not restored"
  [[ "$(cat "$HOME/.gitconfig.local")" == stale ]] || fail "$p: a file missing in the vault was overwritten"
  before="$(find "$HOME" | sort)"
  PATH="$STUBS:$PATH" FAKE_VAULT="$VAULT" dot secrets pull >/dev/null 2>&1
  [[ "$(find "$HOME" | sort)" == "$before" ]] || fail "$p: second pull changed \$HOME"
  rm -f "$HOME/.gitconfig.local"
done

echo "== drift: detect and declare extras (fake brew and code, on the migrated copy)"
cat >"$STUBS/brew" <<'EOF'
#!/usr/bin/env bash
case "$*" in
  "leaves --installed-on-request") printf '%s\n' yq handmade-tool ;;
  "list --formula -1") printf '%s\n' yq handmade-tool ;;
  "list --cask -1") printf '%s\n' handmade-app ;;
esac
EOF
cat >"$STUBS/code" <<'EOF'
#!/usr/bin/env bash
[[ "$1" == --list-extensions ]] && printf '%s\n' Some.Extension
EOF
chmod +x "$STUBS/brew" "$STUBS/code"
D="$WORK/old"
drift() { PATH="$STUBS:$PATH" DOTFILES_PATH="$D" "$D/bin/dot" drift "$@"; }
echo personal >"$HOME/.config/dotfiles/profile"
out="$(drift --porcelain)"
grep -qx 'extra brew handmade-tool' <<<"$out" || fail "drift: extra brew"
grep -qx 'extra cask handmade-app' <<<"$out" || fail "drift: extra cask"
grep -qx 'extra vscode some.extension' <<<"$out" || fail "drift: extra vscode"
grep -q '^extra brew yq$' <<<"$out" && fail "drift: declared formula reported as extra"
grep -q '^missing brew ' <<<"$out" || fail "drift: missing brews not reported"
drift add --dry-run brew:handmade-tool >/dev/null
git -C "$D" diff --quiet || fail "drift add --dry-run changed files"
drift add brew:handmade-tool vscode:Some.Extension >/dev/null
drift add --to local cask:handmade-app >/dev/null
grep -qx 'cask "handmade-app"' "$HOME/.Brewfile.local" || fail "drift: local Brewfile"
grep -qx 'Some.Extension' "$D/ides/vscode/extensions.txt" || fail "drift: vscode"
awk '/^brew "handmade-tool"/ { a = NR } /^# --- Profile packages/ { p = NR } END { exit !(a && a < p) }' "$D/mac/brew/Brewfile" \
  || fail "drift: shared entry must go above the profile includes"
out="$(drift --porcelain)"
grep -q '^extra ' <<<"$out" && fail "drift: extras left after add: $out"
before="$(git -C "$D" diff)"
drift add brew:handmade-tool >/dev/null
[[ "$(git -C "$D" diff)" == "$before" ]] || fail "drift add is not idempotent"

echo "== backups: list, restore and clean (to the Trash)"
B() { DOTFILES_PATH="$REPO" "$REPO/bin/dot" backups "$@"; }
echo personal >"$HOME/.config/dotfiles/profile"
rm -f "$HOME/.gitconfig"; echo "mine" >"$HOME/.gitconfig"
dot link >/dev/null
bk="$(compgen -G "$HOME/.gitconfig.backup.*" | head -1)" || fail "link made no backup"
grep -q "$bk" <<<"$(B --porcelain)" || fail "backups: not listed"
B restore "$bk" >/dev/null
[[ ! -L "$HOME/.gitconfig" && "$(cat "$HOME/.gitconfig")" == mine ]] || fail "backups: not restored"
if B restore "$HOME/not-a-backup" >/dev/null 2>&1; then fail "backups: restored a random path"; fi
echo old >"$HOME/.zshenv.backup.20200101000000"
B --dry-run clean >/dev/null
[[ -e "$HOME/.zshenv.backup.20200101000000" ]] || fail "backups: dry-run clean moved files"
B clean --older-than 30 >/dev/null
[[ ! -e "$HOME/.zshenv.backup.20200101000000" ]] || fail "backups: old backup kept"
compgen -G "$HOME/.Trash/.zshenv.backup.*" >/dev/null || compgen -G "$HOME/.local/share/Trash/files/.zshenv.backup.*" >/dev/null \
  || fail "backups: not in the Trash"
compgen -G "$HOME/.local/state/dotfiles/migrate-*" >/dev/null || fail "backups: recent migrate backup was cleaned"

echo "== macos: compare, keep and apply settings (fake defaults, on the migrated copy)"
cat >"$STUBS/defaults" <<'EOF2'
#!/usr/bin/env bash
host=""; [[ "$1" == -currentHost ]] && { host="host."; shift; }
f="$FAKE_DEFAULTS/$host$2.$3"
case "$1" in
  read) [[ -f "$f" ]] && cat "$f" ;;
  write) v="$5"; [[ "$4" == -bool ]] && { [[ "$v" == true ]] && v=1 || v=0; }; echo "$v" >"$f" ;;
  *) exit 0 ;;
esac
EOF2
chmod +x "$STUBS/defaults"
export FAKE_DEFAULTS="$WORK/defaults"; mkdir -p "$FAKE_DEFAULTS"
M() { PATH="$STUBS:$PATH" DOTFILES_PATH="$D" "$D/bin/dot" macos "$@"; }
n="$(grep -c '^diff' <<<"$(M --porcelain)")"
[[ "$n" == "$(grep -cE '^[^#].*\|' "$D/mac/defaults.txt")" ]] || fail "macos: everything should differ on a blank Mac ($n)"
PATH="$STUBS:$PATH" DOTFILES_PATH="$D" bash -c 'source "$DOTFILES_PATH/lib/macos.sh"; macos_apply'
grep -q '^diff' <<<"$(M --porcelain)" && fail "macos: settings differ after apply"
echo 64 >"$FAKE_DEFAULTS/com.apple.dock.tilesize"
grep -q $'^diff\tDock\tIcon size\t64\t' <<<"$(M --porcelain)" || fail "macos: changed value not reported"
M --dry-run keep tilesize >/dev/null
grep -qE 'tilesize +\| int +\| 80$' "$D/mac/defaults.txt" || fail "macos: keep --dry-run changed the file"
M keep tilesize >/dev/null
grep -qE 'tilesize +\| int +\| 64$' "$D/mac/defaults.txt" || fail "macos: keep did not declare 64"
grep -q '^diff' <<<"$(M --porcelain)" && fail "macos: differs after keep"

echo "== cheatsheet: every alias, function and key binding is listed"
dot cheatsheet --check >/dev/null || fail "cheatsheet: repo shortcuts missing from shell/cheatsheet.txt"
[[ "$(dot cheatsheet --porcelain | wc -l)" -ge 20 ]] || fail "cheatsheet: too few entries"
grep -q $'\tnpm run build 2>&1 | why$' <<<"$(dot cheatsheet --porcelain)" || fail "cheatsheet: example with a pipe was cut"
CS="$WORK/cs"; mkdir -p "$CS/shell" "$CS/lib"
cp "$D/shell/cheatsheet.txt" "$CS/shell/"; cp "$D/lib/cheatsheet.sh" "$D/lib/common.sh" "$CS/lib/"
cp "$D"/shell/*.sh "$D"/shell/*.zsh "$CS/shell/"
echo "alias newalias='echo hi'" >>"$CS/shell/aliases.sh"
if DOTFILES_PATH="$CS" bash -c 'source "$DOTFILES_PATH/lib/common.sh"; source "$DOTFILES_PATH/lib/cheatsheet.sh"; cheatsheet_check' >/dev/null 2>&1; then
  fail "cheatsheet: an undocumented alias passed the check"
fi

echo "== changes: list, diff, commit only what is asked, discard with a saved patch"
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=noreply@github.com GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=noreply@github.com
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false
rm -f "$HOME/.gitconfig" # the backups test left a fake one that git rejects
C() { DOTFILES_PATH="$D" "$D/bin/dot" changes "$@"; }
"${G[@]}" -C "$D" add -A && "${G[@]}" -C "$D" commit -qm "baseline"
echo "first" >"$D/c-new.txt"; echo "# edit" >>"$D/README.md"
grep -q $'^?\tc-new.txt\t0\t1\t0\t' <<<"$(C --porcelain)" || fail "changes: untracked file not listed"
grep -q $'^M\tREADME.md\t0\t1\t0\t' <<<"$(C --porcelain)" || fail "changes: modified file not listed"
grep -q '^+first' <<<"$(C diff c-new.txt)" || fail "changes: diff of a new file"
grep -q '^+# edit' <<<"$(C diff README.md)" || fail "changes: diff of a modified file"
if C diff ../etc/passwd >/dev/null 2>&1; then fail "changes: diff accepted a path that is not a change"; fi
if C commit -m "" README.md >/dev/null 2>&1; then fail "changes: empty message accepted"; fi
"${G[@]}" -C "$D" add README.md
C --dry-run commit -m "feat: x" c-new.txt >/dev/null
[[ "$("${G[@]}" -C "$D" rev-list --count HEAD)" == 2 ]] || fail "changes: dry-run committed"
C commit -m "feat: add c-new" c-new.txt >/dev/null
[[ "$("${G[@]}" -C "$D" log -1 --format=%s)" == "feat: add c-new" ]] || fail "changes: commit not made"
[[ "$("${G[@]}" -C "$D" show --name-only --format= HEAD)" == c-new.txt ]] || fail "changes: commit took staged files it was not asked for"
if C discard c-new.txt >/dev/null 2>&1; then fail "changes: discarded a file that is already committed and clean"; fi
# a staged rename must commit as a rename: the old path leaves HEAD in the same commit
"${G[@]}" -C "$D" mv c-new.txt c-moved.txt
grep -q $'^R\tc-moved.txt\t1\t.*\tc-new.txt$' <<<"$(C --porcelain)" || fail "changes: rename not reported with its original path"
if C discard c-moved.txt >/dev/null 2>&1; then fail "changes: discard accepted a renamed file"; fi
C commit -m "chore: rename c-new" c-moved.txt >/dev/null
grep -qx c-new.txt <<<"$("${G[@]}" -C "$D" ls-tree HEAD --name-only)" && fail "changes: rename left the old path in HEAD"
grep -qx c-moved.txt <<<"$("${G[@]}" -C "$D" ls-tree HEAD --name-only)" || fail "changes: rename did not add the new path"
# only the README.md staged earlier on purpose may remain: no dangling deletion of the old name
[[ "$("${G[@]}" -C "$D" diff --cached --name-only)" == README.md ]] || fail "changes: rename left a staged change behind"
patches() { { compgen -G "$HOME/.local/state/dotfiles/discarded/*.patch" || true; } | wc -l | tr -d ' '; }
# a new staged file has nothing in HEAD to go back to: refuse before saving any patch
echo "n" >"$D/a-new.txt"; "${G[@]}" -C "$D" add a-new.txt
n0="$(patches)"
if C discard a-new.txt >/dev/null 2>&1; then fail "changes: discard accepted a new staged file"; fi
[[ "$(patches)" == "$n0" ]] || fail "changes: a refused discard still saved a patch"
"${G[@]}" -C "$D" reset -q a-new.txt; rm -f "$D/a-new.txt"
# a binary that an app rewrites by itself needs --force, for both commit and discard
printf '\000changed-by-the-app' >>"$D/mac/iterm2/.hushlogin"
grep -q $'^M\tmac/iterm2/.hushlogin\t0\t-\t-\t' <<<"$(C --porcelain)" || fail "changes: live binary not reported as binary"
n0="$(patches)"
if C commit -m "chore: db" mac/iterm2/.hushlogin >/dev/null 2>&1; then fail "changes: committed a live binary without --force"; fi
if C discard mac/iterm2/.hushlogin >/dev/null 2>&1; then fail "changes: discarded a live binary without --force"; fi
[[ "$(patches)" == "$n0" ]] || fail "changes: a refused discard of the live binary saved a patch"
C discard mac/iterm2/.hushlogin --force >/dev/null
[[ "$(patches)" == "$((n0 + 1))" ]] || fail "changes: forced discard saved no patch"
"${G[@]}" -C "$D" diff --quiet -- mac/iterm2/.hushlogin || fail "changes: forced discard did not restore the binary"
# same file name in two folders, discarded in the same second: two patches, none overwritten
echo "# t1" >>"$D/profiles/personal/links.txt"; echo "# t2" >>"$D/profiles/work/links.txt"
n0="$(patches)"
C discard profiles/personal/links.txt >/dev/null; C discard profiles/work/links.txt >/dev/null
[[ "$(patches)" == "$((n0 + 2))" ]] || fail "changes: patches of same-named files overwrote each other"
echo "scratch" >"$D/c-scratch.txt"
if C discard c-scratch.txt >/dev/null 2>&1; then fail "changes: discarded an untracked file"; fi
C --dry-run discard README.md >/dev/null
grep -q '^# edit' "$D/README.md" || fail "changes: dry-run discard reverted the file"
C discard README.md >/dev/null
grep -q '^# edit' "$D/README.md" && fail "changes: file not reverted"
patch="$(compgen -G "$HOME/.local/state/dotfiles/discarded/*-README.md.patch")" || fail "changes: no patch saved"
"${G[@]}" -C "$D" apply "$patch"
grep -q '^# edit' "$D/README.md" || fail "changes: saved patch does not restore the edit"
unset GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL GIT_CONFIG_COUNT GIT_CONFIG_KEY_0 GIT_CONFIG_VALUE_0

echo "== apps: compare, keep and report missing apps (fake duti and mdfind, on the migrated copy)"
cat >"$STUBS/duti" <<'EOF3'
#!/usr/bin/env bash
[[ "$1" == -x ]] || exit 0
case "$2" in
  yaml) printf '%s\n' "Visual Studio Code" /Applications/VSCode.app com.microsoft.VSCode ;;
  md) printf '%s\n' GoLand /Applications/GoLand.app com.jetbrains.goland ;;
  *) echo "Failed to get default application for extension '$2'" >&2; exit 1 ;;
esac
EOF3
cat >"$STUBS/mdfind" <<'EOF3'
#!/usr/bin/env bash
case "$*" in
  *com.microsoft.VSCode*) echo "/Applications/Visual Studio Code.app" ;;
  *com.jetbrains.goland*) echo "/Applications/GoLand.app" ;;
esac
EOF3
chmod +x "$STUBS/duti" "$STUBS/mdfind"
A() { PATH="$STUBS:$PATH" DOTFILES_PATH="$D" "$D/bin/dot" apps "$@"; }
grep -q $'^ok\tVS Code (text and code files)\tyaml\t' <<<"$(A --porcelain)" || fail "apps: matching extension not ok"
grep -q $'^diff\tVS Code (text and code files)\tmd\tcom.microsoft.VSCode\tVisual Studio Code\tcom.jetbrains.goland\tGoLand\t' <<<"$(A --porcelain)" || fail "apps: different app not reported"
grep -q $'^noapp\tLibreOffice.*\todt\torg.libreoffice.script\tnot installed\tnone\tnone\t' <<<"$(A --porcelain)" || fail "apps: missing app not reported"
A --dry-run keep md >/dev/null
grep -q '^duti -s com.microsoft.VSCode md all' "$D/mac/duti/default-app-extensions.sh" || fail "apps: keep --dry-run changed the file"
A keep md odt >/dev/null
grep -q '^duti -s com.jetbrains.goland md all' "$D/mac/duti/default-app-extensions.sh" || fail "apps: keep did not declare GoLand"
grep -q '^duti -s org.libreoffice.script odt all' "$D/mac/duti/default-app-extensions.sh" || fail "apps: keep touched an extension with no current app"
grep -q $'^ok\t.*\tmd\t' <<<"$(A --porcelain)" || fail "apps: md differs after keep"

echo "== retired links: become real files, wait for a running app, keep the data"
RET="$HOME/Library/Application Support/Rocket/rocket.db"
SRC="$D/mac/Rocket/rocket.db"
mkdir -p "$(dirname "$RET")" "$(dirname "$SRC")"; rm -f "$RET"
echo "live data" >"$SRC"; ln -s "$SRC" "$RET"
cat >"$STUBS/pgrep" <<'EOF4'
#!/usr/bin/env bash
exit "${FAKE_PGREP:-1}"
EOF4
chmod +x "$STUBS/pgrep"
RL() { PATH="$STUBS:$PATH" DOTFILES_PATH="$D" "$D/bin/dot" "$@"; }
FAKE_PGREP=0 RL link >/dev/null 2>&1
[[ -L "$RET" ]] || fail "retired: the link was replaced while the app was open"
RL --dry-run link >/dev/null 2>&1
[[ -L "$RET" ]] || fail "retired: dry-run replaced the link"
FAKE_PGREP=1 RL link >/dev/null 2>&1
[[ -f "$RET" && ! -L "$RET" ]] || fail "retired: not a real file after dot link"
cmp -s "$RET" "$SRC" || fail "retired: the copy differs from the original"
[[ -f "$SRC" ]] || fail "retired: the repo file was touched"
echo "app data" >"$RET"
FAKE_PGREP=1 RL link >/dev/null 2>&1
grep -q "app data" "$RET" || fail "retired: a second dot link overwrote the app's own file"
# a Mac whose repo file is already gone (pulled after it was removed): the dangling link is cleaned
rm -f "$RET"; ln -s "$SRC" "$RET"; rm -f "$SRC"
FAKE_PGREP=1 RL link >/dev/null 2>&1
[[ ! -e "$RET" && ! -L "$RET" ]] || fail "retired: dangling link not removed"
! grep -q 'Rocket' "$REPO/symlinks/links.txt" || fail "retired: still in links.txt"

echo "OK"
