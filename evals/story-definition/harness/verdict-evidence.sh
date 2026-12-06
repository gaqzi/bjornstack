#!/usr/bin/env bash
# Check that the Evidence cell of each row of a graded file's Verdicts table
# fits its verdict.
#
# Usage: verdict-evidence.sh <graded.md>
#   graded.md   has a "## Verdicts" table: | Rule | Verdict | Evidence |
# Exit 0 and no output: a missed verdict has Evidence exactly `none`; any
#   other verdict has Evidence that starts with a quote, `L<n>: "..."` or
#   `<file>:<n>: "..."` (file is a name with an extension).
# Exit 1: one line `<rule>: <reason>` per offending row, in table order.
# Exit 2: a message on stderr (unreadable file, no Verdicts table).

die() { echo "verdict-evidence: $*" >&2; exit 2; }

[ $# -eq 1 ] || die "usage: verdict-evidence.sh <graded.md>"
graded="$1"
[ -r "$graded" ] || die "cannot read graded file: $graded"

# The first three cells of each row of the Verdicts section's table, trimmed.
rows="$(awk -F'|' '
  /^## / { in_v = ($0 == "## Verdicts"); next }
  in_v && /^\|/ {
    r = $2; v = $3; e = $4
    gsub(/^[ \t]+|[ \t]+$/, "", r); gsub(/^[ \t]+|[ \t]+$/, "", v); gsub(/^[ \t]+|[ \t]+$/, "", e)
    if (r == "Rule" || r ~ /^-+$/) next
    print r "\t" v "\t" e
  }' "$graded")"
[ -n "$rows" ] || die "$graded has no Verdicts table with rows"

quote_start='^(L[0-9]+|[^[:space:]:]+\.[^[:space:]:]+:[0-9]+): "'

offenders=""
while IFS=$'\t' read -r rule verdict evidence; do
  if [ "$verdict" = "missed" ]; then
    [ "$evidence" = "none" ] || offenders+="$rule: a missed verdict needs evidence none, got: $evidence"$'\n'
  elif ! [[ "$evidence" =~ $quote_start ]]; then
    offenders+="$rule: a $verdict verdict needs evidence starting with L<n>: \"...\" or <file>:<n>: \"...\", got: $evidence"$'\n'
  fi
done <<< "$rows"

if [ -n "$offenders" ]; then printf '%s' "$offenders"; exit 1; fi
exit 0
