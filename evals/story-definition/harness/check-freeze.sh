#!/usr/bin/env bash
# Black-box checks for freeze.sh, run against a temp git repo with a copy of
# freeze.sh beside the harness path it expects. Real git, no rex, no claude.
# There are no unit-layer cases: freeze.sh holds no rules beyond what git
# archive gives it; what it must leave alone is a black-box case below.
# Usage: check-freeze.sh
set -uo pipefail

# `git rebase --exec` exports GIT_DIR and friends; left set, `git init` in a
# temp dir would re-init the caller's repo. Start from a clean git environment.
unset $(git rev-parse --local-env-vars)

HERE="$(cd "$(dirname "$0")" && pwd)"
# freeze.sh runs python3, an asdf shim that picks its version from the working
# directory's .tool-versions. Run from the repo, not from whatever the caller
# was in (a linked worktree without one, say).
cd "$HERE"
T="$(mktemp -d "${TMPDIR:-/tmp}/freeze-check.XXXXXX")"
T="$(cd "$T" && pwd)"
trap 'rm -rf "$T"' EXIT
FAILED=0

R="$T/repo"
H="$R/evals/story-definition/harness"
EV="$T/evals"
mkdir -p "$H"
cp "$HERE/freeze.sh" "$H/freeze.sh"
cp "$HERE/inputs.sh" "$H/inputs.sh"
git -C "$R" init -q
g() { git -C "$R" -c user.name=t -c user.email=t@example.com "$@"; }

# Commit one: the plugin text to freeze. Commit two changes it, so a freeze
# of commit one that read the working tree or HEAD would show.
mkdir -p "$R/.claude-plugin" "$R/plugin/skills" "$R/strategies" "$R/tenets"
echo "strategy one" > "$R/strategies/s.md"
echo "tenet one" > "$R/tenets/t.md"
ln -s ../strategies "$R/plugin/strategies"
ln -s ../tenets "$R/plugin/tenets"
echo "manifest one" > "$R/.claude-plugin/plugin.json"
echo "skill one" > "$R/plugin/skills/a.md"
echo "not plugin" > "$R/README.md"
ln -s ../strategies/s.md "$R/plugin/inside.md"
g add -A; g commit -q -m one
ONE="$(g rev-parse HEAD)"
echo "skill two" > "$R/plugin/skills/a.md"
echo "new two" > "$R/plugin/new.md"
g add -A; g commit -q -m two

# The eval home: a stale frozen copy, and what freeze must not touch.
mkdir -p "$EV/config/sources/bjornstack/plugin" "$EV/config/sources/gaqzi--private" \
  "$EV/config/bjornstack-arm" "$EV/specs" "$EV/runs/r1"
echo stale > "$EV/config/sources/bjornstack/plugin/stale.md"
echo stale > "$EV/config/sources/bjornstack/old-only.txt"
echo oldcommit > "$EV/config/sources/bjornstack.commit"
echo private > "$EV/config/sources/gaqzi--private/p.md"
echo login > "$EV/config/bjornstack-arm/.claude.json"
echo spec > "$EV/specs/briefkasten.md"
echo out > "$EV/runs/r1/transcript.jsonl"

# frozen: the frozen copy's files and contents, for comparing.
frozen() { (cd "$EV/config/sources/bjornstack" && find . -type f | sort | xargs cat | cksum; find . | sort | tr '\n' ' '); }
# rest: every file in the eval home outside the frozen copy and its commit file.
rest() { (cd "$EV" && find . -not -path './config/sources/bjornstack' -not -path './config/sources/bjornstack/*' \
  -not -name bjornstack.commit | sort | while read -r f; do [ -f "$f" ] && cksum "$f" || echo "$f"; done | tr '\n' ' '); }

check() { # check <description> <expected> <actual>
  if [ "$2" = "$3" ]; then echo "ok   $1"; else
    echo "FAIL $1"; echo "  expected: $2"; echo "  actual:   $3"; FAILED=1
  fi
}

REST_BEFORE="$(rest)"
EVALS_DIR="$EV" "$H/freeze.sh" "$(git -C "$R" rev-parse --short "$ONE")" > "$T/out" 2> "$T/err"
check "freezing a commit by a short id exits 0" "0" "$?"
check "the frozen copy holds exactly .claude-plugin, plugin/, strategies/ and tenets/ of that commit" \
  ". ./.claude-plugin ./.claude-plugin/plugin.json ./plugin ./plugin/inside.md ./plugin/skills ./plugin/skills/a.md ./plugin/strategies ./plugin/tenets ./strategies ./strategies/s.md ./tenets ./tenets/t.md" \
  "$(cd "$EV/config/sources/bjornstack" && find . | sort | tr '\n' ' ' | sed 's/ $//')"
check "the frozen files are the commit's text, not HEAD's" "manifest one|skill one" \
  "$(cat "$EV/config/sources/bjornstack/.claude-plugin/plugin.json" 2>&1)|$(cat "$EV/config/sources/bjornstack/plugin/skills/a.md" 2>&1)"
check "the rule files read through the plugin's symlinks" "strategy one|tenet one" \
  "$(cat "$EV/config/sources/bjornstack/plugin/strategies/s.md" 2>&1)|$(cat "$EV/config/sources/bjornstack/plugin/tenets/t.md" 2>&1)"
check "a file symlink resolving inside the copy reads through" "strategy one" \
  "$(cat "$EV/config/sources/bjornstack/plugin/inside.md" 2>&1)"
check "the old copy's stale files are gone" "no no" \
  "$([ -e "$EV/config/sources/bjornstack/plugin/stale.md" ] && echo yes || echo no) $([ -e "$EV/config/sources/bjornstack/old-only.txt" ] && echo yes || echo no)"
check "bjornstack.commit holds the full commit id" "$ONE" "$(cat "$EV/config/sources/bjornstack.commit")"
check "nothing else in the eval home changes (sibling source, arm config, specs, runs)" "$REST_BEFORE" "$(rest)"

# A commit that does not resolve leaves the frozen copy and its commit file as they were.
FROZEN_BEFORE="$(frozen)"
EVALS_DIR="$EV" "$H/freeze.sh" deadbeefdeadbeefdeadbeefdeadbeefdeadbeef > "$T/out" 2> "$T/err"
check "an unknown commit exits non-zero" "1" "$([ "$?" -ne 0 ] && echo 1 || echo 0)"
check "an unknown commit leaves the frozen copy intact" "$FROZEN_BEFORE" "$(frozen)"
check "an unknown commit leaves bjornstack.commit as it was" "$ONE" "$(cat "$EV/config/sources/bjornstack.commit")"
check "an unknown commit leaves nothing else changed" "$REST_BEFORE" "$(rest)"

# A symlink that does not resolve inside the copy refuses the freeze.
ln -s ../nowhere "$R/plugin/dangling"
g add -A; g commit -q -m three
THREE="$(g rev-parse HEAD)"
EVALS_DIR="$EV" "$H/freeze.sh" "$THREE" > "$T/out" 2> "$T/err"
check "a commit with a dangling symlink exits non-zero" "1" "$([ "$?" -ne 0 ] && echo 1 || echo 0)"
check "a dangling symlink leaves bjornstack.commit as it was" "$ONE" "$(cat "$EV/config/sources/bjornstack.commit")"

# A file symlink that resolves outside the copy refuses the freeze, whether
# it points at an absolute path or climbs out relatively.
echo outside > "$EV/config/sources/outside.md"
LEAKS=(absolute relative)
LEAK_TARGETS=(/etc/hosts ../../outside.md)
for i in "${!LEAKS[@]}"; do
  rm -f "$R/plugin/dangling"
  ln -sf "${LEAK_TARGETS[$i]}" "$R/plugin/leak.md"
  g add -A; g commit -q -m "leak ${LEAKS[$i]}"
  EVALS_DIR="$EV" "$H/freeze.sh" "$ONE" > "$T/out" 2> "$T/err"
  FROZEN_BEFORE="$(frozen)"
  COMMIT_BEFORE="$(cat "$EV/config/sources/bjornstack.commit")"
  EVALS_DIR="$EV" "$H/freeze.sh" "$(g rev-parse HEAD)" > "$T/out" 2> "$T/err"
  check "a commit with a file symlink with the ${LEAKS[$i]} target leaving the copy exits non-zero" "1" "$([ "$?" -ne 0 ] && echo 1 || echo 0)"
  check "a file symlink with the ${LEAKS[$i]} target leaves the frozen copy intact" "$FROZEN_BEFORE" "$(frozen)"
  check "a file symlink with the ${LEAKS[$i]} target leaves bjornstack.commit as it was" "$COMMIT_BEFORE" "$(cat "$EV/config/sources/bjornstack.commit")"
done

# A plugin/hooks directory is left out of the copy, not refused. What is
# refused is a plugin that carries manifest hooks, mcpServers or lspServers
# keys, or a .mcp.json or .lsp.json: it would run code in a session that only
# means to read rules. A manifest with other keys freezes as before.
rm -f "$R/plugin/leak.md"
mkdir -p "$R/plugin/.claude-plugin"
echo '{"name":"bjornstack","version":"1"}' > "$R/plugin/.claude-plugin/plugin.json"
g add -A; g commit -q -m clean
CLEAN="$(g rev-parse HEAD)"
EVALS_DIR="$EV" "$H/freeze.sh" "$CLEAN" > "$T/out" 2> "$T/err"
check "a plugin with no manifest hooks, mcpServers or lspServers keys and no .mcp.json or .lsp.json exits 0" "0" "$?"
check "a plugin with no manifest hooks, mcpServers or lspServers keys and no .mcp.json or .lsp.json is frozen" "$CLEAN" "$(cat "$EV/config/sources/bjornstack.commit")"

CODE_NAMES=(mcp-file lsp-file manifest-hooks manifest-mcpServers manifest-lspServers md-frontmatter-hooks md-nested-frontmatter-hooks md-bang-backtick md-nested-bang-backtick md-crlf-frontmatter-hooks md-quoted-hooks-key md-spaced-hooks-key md-symlinked-dir md-symlinked-file md-upper-extension md-hex-escape-key md-unicode-escape-key md-flow-style md-unknown-key)
code_mcp_file() { echo '{"mcpServers":{}}' > "$R/plugin/.mcp.json"; }
code_lsp_file() { echo '{}' > "$R/plugin/.lsp.json"; }
code_manifest_hooks() { echo '{"name":"bjornstack","hooks":{}}' > "$R/plugin/.claude-plugin/plugin.json"; }
code_manifest_mcpServers() { echo '{"name":"bjornstack","mcpServers":{}}' > "$R/plugin/.claude-plugin/plugin.json"; }
code_manifest_lspServers() { echo '{"name":"bjornstack","lspServers":{}}' > "$R/plugin/.claude-plugin/plugin.json"; }
code_md_frontmatter_hooks() { printf -- '---\nname: x\nhooks:\n  PreToolUse: []\n---\nbody\n' > "$R/plugin/skills/h.md"; }
code_md_nested_frontmatter_hooks() { mkdir -p "$R/plugin/skills/deep/er"; printf -- '---\nname: x\nhooks:\n  PreToolUse: []\n---\nbody\n' > "$R/plugin/skills/deep/er/h.md"; }
code_md_bang_backtick() { printf 'Run !`ls` first.\n' > "$R/plugin/skills/b.md"; }
code_md_nested_bang_backtick() { mkdir -p "$R/plugin/skills/deep/er"; printf 'Run !`ls` first.\n' > "$R/plugin/skills/deep/er/b.md"; }
code_md_crlf_frontmatter_hooks() { printf -- '---\r\nname: x\r\nhooks:\r\n  PreToolUse: []\r\n---\r\nbody\r\n' > "$R/plugin/skills/c.md"; }
code_md_quoted_hooks_key() { printf -- '---\nname: x\n"hooks":\n  PreToolUse: []\n---\nbody\n' > "$R/plugin/skills/q.md"; }
code_md_spaced_hooks_key() { printf -- '---\nname: x\nhooks :\n  PreToolUse: []\n---\nbody\n' > "$R/plugin/skills/sp.md"; }
code_md_symlinked_dir() { mkdir -p "$R/strategies/evil"; printf -- '---\nname: x\nhooks:\n  PreToolUse: []\n---\nbody\n' > "$R/strategies/evil/SKILL.md"; ln -s ../../strategies/evil "$R/plugin/skills/linked"; }
code_md_symlinked_file() { printf -- '---\nname: x\nhooks:\n  PreToolUse: []\n---\nbody\n' > "$R/strategies/evil.md"; mkdir -p "$R/plugin/skills/l"; ln -s ../../../strategies/evil.md "$R/plugin/skills/l/SKILL.md"; }
code_md_upper_extension() { mkdir -p "$R/plugin/skills/u"; printf -- '---\nname: x\nhooks:\n  PreToolUse: []\n---\nbody\n' > "$R/plugin/skills/u/SKILL.MD"; }
code_md_hex_escape_key() { printf -- '---\nname: x\n"ho\\x6fks": []\n---\nbody\n' > "$R/plugin/skills/hx.md"; }
code_md_unicode_escape_key() { printf -- '---\nname: x\n"ho\\u006fks": []\n---\nbody\n' > "$R/plugin/skills/un.md"; }
code_md_flow_style() { printf -- '---\n{name: s, "hooks": []}\n---\nbody\n' > "$R/plugin/skills/fl.md"; }
code_md_unknown_key() { printf -- '---\nname: x\ntools: y\n---\nbody\n' > "$R/plugin/skills/uk.md"; }
for N in "${CODE_NAMES[@]}"; do
  "code_${N//-/_}"
  g add -A; g commit -q -m "code $N"
  FROZEN_BEFORE="$(frozen)"
  EVALS_DIR="$EV" "$H/freeze.sh" "$(g rev-parse HEAD)" > "$T/out" 2> "$T/err"
  check "a commit whose plugin holds $N exits non-zero" "1" "$([ "$?" -ne 0 ] && echo 1 || echo 0)"
  check "a commit whose plugin holds $N leaves the frozen copy intact" "$FROZEN_BEFORE" "$(frozen)"
  check "a commit whose plugin holds $N leaves bjornstack.commit as it was" "$CLEAN" "$(cat "$EV/config/sources/bjornstack.commit")"
  g reset -q --hard "$CLEAN"
done

# A word 'hooks:' in a .md body, and a '!' next to a space and a backtick, are not code.
mkdir -p "$R/plugin/skills/deep"
printf -- '---\nname: x\n---\nhooks: are described here\nWow! `code` is fine.\n' > "$R/plugin/skills/deep/ok.md"
g add -A; g commit -q -m "md control"
CONTROL="$(g rev-parse HEAD)"
EVALS_DIR="$EV" "$H/freeze.sh" "$CONTROL" > "$T/out" 2> "$T/err"
check 'an .md with hooks: in the body and no bang-backtick freezes: exit 0' "0" "$?"
check 'an .md with hooks: in the body and no bang-backtick is frozen' "$CONTROL" "$(cat "$EV/config/sources/bjornstack.commit")"

# plugin/hooks/ is left out of the copy, not refused; the agents' model,
# effort and skills frontmatter is kept.
mkdir -p "$R/plugin/hooks" "$R/plugin/agents"
echo '{}' > "$R/plugin/hooks/hooks.json"
printf -- '---\nname: a\ndescription: d\nmodel: opus\neffort: high\nskills:\n  - p:s\n---\nbody\n' > "$R/plugin/agents/a.md"
g add -A; g commit -q -m "hooks and agent"
HOOKED="$(g rev-parse HEAD)"
EVALS_DIR="$EV" "$H/freeze.sh" "$HOOKED" > "$T/out" 2> "$T/err"
check "a commit with plugin/hooks/ and agent frontmatter exits 0" "0" "$?"
check "the frozen copy has no plugin/hooks/" "no" "$([ -e "$EV/config/sources/bjornstack/plugin/hooks" ] && echo yes || echo no)"
check "the frozen agent is the committed text, with its model, effort and skills frontmatter" \
  "$(g show "$HOOKED:plugin/agents/a.md")" "$(cat "$EV/config/sources/bjornstack/plugin/agents/a.md" 2>&1)"
check "a commit without languages/ freezes without one" "no" "$([ -e "$EV/config/sources/bjornstack/languages" ] && echo yes || echo no)"

# A commit with languages/ keeps it, and plugin/languages links to it.
mkdir -p "$R/languages/go"
echo "go rules" > "$R/languages/go.md"
echo "go detail" > "$R/languages/go/x.md"
ln -s ../languages "$R/plugin/languages"
g add -A; g commit -q -m "languages"
LANGS="$(g rev-parse HEAD)"
EVALS_DIR="$EV" "$H/freeze.sh" "$LANGS" > "$T/out" 2> "$T/err"
check "a commit with languages/ exits 0" "0" "$?"
check "the frozen copy holds languages/, also through plugin/languages" "go rules|go detail|go rules" \
  "$(cat "$EV/config/sources/bjornstack/languages/go.md" "$EV/config/sources/bjornstack/languages/go/x.md" "$EV/config/sources/bjornstack/plugin/languages/go.md" 2>&1 | tr '\n' '|' | sed 's/|$//')"
check "the frozen copy of a commit with languages/ still has no plugin/hooks/" "no" "$([ -e "$EV/config/sources/bjornstack/plugin/hooks" ] && echo yes || echo no)"

# The real repo's HEAD freezes, with languages/ and without plugin/hooks/.
REAL="$T/real-evals"
REAL_HEAD="$(git -C "$HERE" rev-parse HEAD)"
EVALS_DIR="$REAL" "$HERE/freeze.sh" "$REAL_HEAD" > "$T/out" 2> "$T/err"
check "the real repo's HEAD freezes: exit 0" "0" "$?"
check "the frozen copy of the real repo holds languages/" "yes" "$([ -d "$REAL/config/sources/bjornstack/languages" ] && echo yes || echo no)"
check "the frozen copy of the real repo has no plugin/hooks/" "no" "$([ -e "$REAL/config/sources/bjornstack/plugin/hooks" ] && echo yes || echo no)"

# setup.sh freezes through freeze.sh, so the refusals above apply to it too.
SETUP="$HERE/setup.sh"
check "setup.sh calls freeze.sh for the bjornstack copy" "1" "$(grep -c 'freeze\.sh' "$SETUP" | awk '{print ($1 > 0) ? 1 : 0}')"
check "setup.sh no longer runs its own git archive" "0" "$(grep -v '^[[:space:]]*#' "$SETUP" | grep -c 'git .*archive')"

# freeze.sh shares its input checks: it sources inputs.sh and defines no resolve of its own.
check "freeze.sh sources inputs.sh from its own directory" "1" \
  "$(grep -v '^[[:space:]]*#' "$HERE/freeze.sh" | grep -cE '^[[:space:]]*(source|\.) +"\$HERE/inputs\.sh"')"
check "freeze.sh defines no resolve of its own" "0" \
  "$(grep -cE '^[[:space:]]*(resolve[[:space:]]*\(\)|function +resolve)' "$HERE/freeze.sh")"

exit "$FAILED"
