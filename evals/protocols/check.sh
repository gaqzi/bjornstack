#!/usr/bin/env bash
# Grade one reader answer against a protocol's key. Prints the ids
# cited, the required ids missed and the ids outside the key, then
# PASS or FAIL; exits 1 on FAIL. A bare id with no "#" that is a
# rule id in languages/go.md counts as its `go.md <id>` citation.
# Usage: evals/protocols/check.sh <protocol> <answer-file>
set -euo pipefail
export LC_ALL=C
here=$(cd "$(dirname "$0")" && pwd)
name=${1:?usage: check.sh <protocol> <answer-file>}
answer=${2:?usage: check.sh <protocol> <answer-file>}
key="$here/$name/key.md"
go_md="$here/../../languages/go.md"

section() {
  awk -v s="## $1" '
    $0 == s { on = 1; next }
    /^## / { on = 0 }
    on && /^- `/ { sub(/^- `/, ""); sub(/`.*/, ""); print }
  ' "$key" | sort -u
}

required=$(section Required)
allowed=$(section Allowed)
go_ids=$(sed -n 's/^\*\*\([a-z0-9-]*\)\.\*\*.*/\1/p' "$go_md")
cited=$(sed -e 's/^[-*[:space:]]*//' -e 's/`//g' -e 's/[[:space:]]*$//' \
  "$answer" | grep -v '^$' | ids="$go_ids" awk '
    BEGIN { n = split(ENVIRON["ids"], a, "\n"); for (i = 1; i <= n; i++) go[a[i]] = 1 }
    $0 !~ /[ #]/ && ($0 in go) { $0 = "go.md " $0 }
    { print }
  ' | sort -u)

missed=$(comm -23 <(echo "$required") <(echo "$cited"))
outside=$(comm -23 <(echo "$cited") <(printf '%s\n%s\n' "$required" "$allowed" | sort -u))

echo "cited: $(echo "$cited" | paste -sd' ' -)"
echo "missed: $(echo "$missed" | paste -sd' ' -)"
echo "outside: $(echo "$outside" | paste -sd' ' -)"
if [ -z "$missed" ] && [ -z "$outside" ]; then echo PASS; else echo FAIL; exit 1; fi
