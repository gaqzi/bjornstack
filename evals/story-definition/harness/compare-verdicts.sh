#!/usr/bin/env bash
# Compare the verdicts a grader wrote with an expected.tsv.
#
# Usage: compare-verdicts.sh <expected.tsv> <graded.md>
#   expected.tsv  one `rule<TAB>verdict` line per rule
#   graded.md     has a "## Verdicts" table: | Rule | Verdict | Evidence |
# Exit 0 and no output: every expected verdict equals the graded one.
# Exit 1: one line `<rule>: expected <v>, graded <v>` per mismatch, in the
#   order of expected.tsv.
# Exit 2: a message on stderr (unreadable file, an expected file with no
#   lines, bad expected line, an expected rule with no row in the graded
#   table).

RULES="domain-first-packaging compute-or-coordinate boundary-communication design-for-replay utc-computation"
VERDICTS="raised late applied answered-for-you missed"

die() { echo "compare-verdicts: $*" >&2; exit 2; }
has_word() { case " $2 " in *" $1 "*) return 0 ;; esac; return 1; }

[ $# -eq 2 ] || die "usage: compare-verdicts.sh <expected.tsv> <graded.md>"
expected="$1"; graded="$2"
[ -r "$expected" ] || die "cannot read expected file: $expected"
[ -r "$graded" ] || die "cannot read graded file: $graded"

# The first two cells of each row of the Verdicts section's table, trimmed.
graded_rows="$(awk -F'|' '
  /^## / { in_v = ($0 == "## Verdicts"); next }
  in_v && /^\|/ {
    r = $2; v = $3
    gsub(/^[ \t]+|[ \t]+$/, "", r); gsub(/^[ \t]+|[ \t]+$/, "", v)
    print r "\t" v
  }' "$graded")"

[ -s "$expected" ] || die "expected file has no lines: $expected"

mismatches=""
n=0
while IFS=$'\t' read -r rule verdict extra || [ -n "$rule" ]; do
  n=$((n + 1))
  [ -n "$verdict" ] && [ -z "$extra" ] || die "$expected line $n is not rule<TAB>verdict"
  has_word "$rule" "$RULES" || die "$expected line $n: unknown rule $rule"
  has_word "$verdict" "$VERDICTS" || die "$expected line $n: unknown verdict $verdict for $rule"
  got="$(printf '%s\n' "$graded_rows" | awk -F'\t' -v r="$rule" '$1 == r { print $2; exit }')"
  [ -n "$got" ] || die "$graded has no row for $rule in its Verdicts table"
  if [ "$got" != "$verdict" ]; then
    mismatches+="$rule: expected $verdict, graded $got"$'\n'
  fi
done < "$expected"

if [ -n "$mismatches" ]; then printf '%s' "$mismatches"; exit 1; fi
exit 0
