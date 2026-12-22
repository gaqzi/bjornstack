#!/usr/bin/env bash
# Print the reader prompt for one protocol: prompt.md with the
# protocol's SKILL.md and its change.md put in.
# Usage: evals/protocols/assemble.sh <go-red|generic-red|go-green|quality-review>
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
name=${1:?usage: assemble.sh <protocol>}
protocol="$root/plugin/skills/$name/SKILL.md"
change="$here/$name/change.md"
[ -f "$protocol" ] || { echo "no protocol: $protocol" >&2; exit 1; }
[ -f "$change" ] || { echo "no change: $change" >&2; exit 1; }
awk -v p="$protocol" -v c="$change" '
  $0 == "{{PROTOCOL}}" { while ((getline l < p) > 0) print l; next }
  $0 == "{{CHANGE}}" { while ((getline l < c) > 0) print l; next }
  { print }
' "$here/prompt.md"
