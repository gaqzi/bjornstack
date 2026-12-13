#!/usr/bin/env bash
# Freeze the bjornstack plugin from one commit into the eval home: the copy
# a run.sh --prompt run loads, and the file naming the commit it came from.
#
# Usage: freeze.sh <commit>
# Env:
#   EVALS_DIR   the eval home (default <repo>/tmp/evals)
# Replaces config/sources/bjornstack (.claude-plugin, plugin/, strategies/,
# tenets/ and, when the commit has it, languages/: plugin/ links to the last
# three) and writes config/sources/bjornstack.commit with the full commit id.
# plugin/hooks/ is left out of the copy: its hooks guard a build, not an eval
# session. Nothing else in the eval home is touched. A commit that does not
# resolve changes nothing.
# A symlink, to a file or a directory, that is dangling or whose target lies
# outside the copy refuses the freeze. So does a plugin/ that holds
# .mcp.json or .lsp.json, or whose plugin/.claude-plugin/plugin.json has a
# hooks, mcpServers or lspServers key: the copy would run code in a session
# that only means to read rules. So does any *.md in the copy (any case of
# the extension, found through symlinks) whose frontmatter is not plain
# "key: value" lines with the keys name, description, argument-hint,
# disable-model-invocation, model, effort and skills (a quoted key, a
# backslash, a brace or the word hooks refuses it), or whose text holds an
# exclamation mark followed by a backtick (a command the session would run).
# The refusal exits 1 and names the file.
set -euo pipefail

USAGE="usage: freeze.sh <commit>"
[ $# -eq 1 ] || { echo "$USAGE" >&2; exit 2; }
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(git -C "$HERE" rev-parse --show-toplevel)"
E="${EVALS_DIR:-$REPO/tmp/evals}"
SRC="$E/config/sources"
source "$HERE/inputs.sh"

FULL="$(git -C "$REPO" rev-parse --verify --quiet "$1^{commit}")" \
  || { echo "$1 is not a commit of $REPO" >&2; exit 1; }

# Build the new copy beside the old one, so a failure leaves the old one.
mkdir -p "$SRC"
STAGE="$(mktemp -d "$SRC/.bjornstack.new.XXXXXX")"
trap 'rm -rf "$STAGE"' EXIT
PATHS=(.claude-plugin plugin strategies tenets)
git -C "$REPO" cat-file -e "$FULL:languages" 2> /dev/null && PATHS+=(languages)
git -C "$REPO" archive "$FULL" -- "${PATHS[@]}" ':(exclude)plugin/hooks' | tar -x -C "$STAGE"

# Every symlink in the copy must resolve inside it, or a session reading
# through it finds nothing or leaves the copy. A file link is resolved by its
# own target (following chains), not by the directory it sits in.
ROOT="$(cd -P "$STAGE" && pwd -P)"
while IFS= read -r L; do
  [ -e "$L" ] || { echo "dangling symlink in the frozen copy: ${L#$STAGE/}" >&2; exit 1; }
  T="$(resolve "$L")"
  case "$T/" in "$ROOT"/*) ;; *) echo "symlink leaves the frozen copy: ${L#$STAGE/} -> $T" >&2; exit 1 ;; esac
done < <(find "$STAGE" -type l)

# A plugin that runs code (MCP or LSP servers, manifest hooks) is not frozen.
for F in .mcp.json .lsp.json; do
  [ ! -e "$STAGE/plugin/$F" ] || { echo "plugin/$F in the frozen copy would run code in an eval session; refusing $FULL" >&2; exit 1; }
done
MANIFEST="$STAGE/plugin/.claude-plugin/plugin.json"
if [ -f "$MANIFEST" ]; then
  BAD=$(jq -r '[("hooks", "mcpServers", "lspServers") as $k | select(has($k)) | $k] | join(", ")' "$MANIFEST") \
    || { echo "plugin/.claude-plugin/plugin.json is unreadable or not a JSON object; refusing the freeze" >&2; exit 1; }
  [ -z "$BAD" ] || { echo "plugin/.claude-plugin/plugin.json has $BAD, which would run code in an eval session; refusing the freeze" >&2; exit 1; }
fi

# Every markdown file in the copy, reached through symlinks too (the links
# were checked above), whatever the case of its extension. CRs are dropped
# first, so CRLF text reads as LF text. A frontmatter runs from a first line
# of --- to the next --- line, or to the end. It is an allow-list: every line
# is a plain "key: value" whose key is one of the keys the plugin's markdown
# files use today (name, description, argument-hint, disable-model-invocation,
# model, effort, skills),
# or a continuation (a blank line, or one that starts with a space or tab).
# Any other key, a quoted key, a backslash, a "{" or the word hooks anywhere
# in the frontmatter refuses the freeze: YAML has more ways to spell a key
# than a deny-list can name.
FM_OK='^(name|description|argument-hint|disable-model-invocation|model|effort|skills):|^[ \t]|^$'
while IFS= read -r -d '' F; do
  if tr -d '\r' < "$F" | LC_ALL=C awk -v ok="$FM_OK" 'NR == 1 { if (substr($0, 1, 3) == "\357\273\277") $0 = substr($0, 4); if ($0 !~ /^---[ \t]*$/) exit; next } /^---[ \t]*$/ { exit } $0 !~ ok || $0 ~ /[{\\]/ || tolower($0) ~ /hooks/ { found = 1 } END { exit !found }'; then
    echo "${F#$STAGE/} has a frontmatter line that is not a plain key from the allowed list, or holds a backslash, a brace or the word hooks; it would run code in an eval session; refusing $FULL" >&2; exit 1
  fi
  if grep -qF '!`' "$F"; then
    echo "${F#$STAGE/} holds a command (exclamation mark, backtick), which would run code in an eval session; refusing $FULL" >&2; exit 1
  fi
done < <(find -L "$STAGE" -type f -iname '*.md' -print0)

rm -rf "$SRC/bjornstack"
mv "$STAGE" "$SRC/bjornstack"
echo "$FULL" > "$SRC/bjornstack.commit"
