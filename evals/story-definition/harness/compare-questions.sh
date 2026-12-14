#!/usr/bin/env bash
# Compare the questions a grader classed with an expected-questions.tsv.
#
# Usage: compare-questions.sh <expected-questions.tsv> <graded.md>
#   expected-questions.tsv  one `class<TAB>reason<TAB>stand-in` line per
#     question, in order; class is `in context`, `hedge` or `owner's call`;
#     stand-in is yes or no
#   graded.md  has a "## Questions put to the owner" section: a line
#     `Needless: <n>` and a table
#     | Question | Class | Reason | Stand-in could answer |
#     (or `none` for no questions)
# Row i must equal expected line i: class and stand-in exactly; reason
# exactly when expected is `none`, else the expected reason is a
# case-insensitive substring of the graded reason. `Needless: <n>` must
# equal the number of graded rows classed in context or hedge, and the row
# counts must be equal.
# Exit 0 and no output: everything agrees.
# Exit 1: one line per mismatch on stdout: `question <i>: expected <what>,
#   graded <what>`, `needless: line says <n>, rows classed in context or
#   hedge: <m>`, `needless: no "Needless:" line in the section`,
#   `needless: "Needless:" line has no number` or
#   `rows: expected <n>, graded <m>`.
# Exit 2: a message on stderr (unreadable file, bad expected line, a graded
#   file without the section).

CLASSES="in context|hedge|owner's call"

die() { echo "compare-questions: $*" >&2; exit 2; }

[ $# -eq 2 ] || die "usage: compare-questions.sh <expected-questions.tsv> <graded.md>"
expected="$1"; graded="$2"
[ -r "$expected" ] || die "cannot read expected file: $expected"
[ -r "$graded" ] || die "cannot read graded file: $graded"
grep -qxF '## Questions put to the owner' "$graded" \
  || die "$graded has no \"## Questions put to the owner\" section"

# The Class, Reason and Stand-in cells of each row of the section's table,
# trimmed, one line per row with the cells joined by a unit separator, so
# an empty cell stays empty (header and rule lines left out).
graded_rows="$(awk -F'|' '
  /^## / { in_q = ($0 == "## Questions put to the owner"); next }
  in_q && /^\|/ {
    c = $3; r = $4; s = $5
    gsub(/^[ \t]+|[ \t]+$/, "", c); gsub(/^[ \t]+|[ \t]+$/, "", r); gsub(/^[ \t]+|[ \t]+$/, "", s)
    if (c == "Class" || c ~ /^-+$/) next
    print c "\037" r "\037" s
  }' "$graded")"

# The section's "Needless:" line, whole, or nothing when it has none.
needless_line="$(awk '
  /^## / { in_q = ($0 == "## Questions put to the owner"); next }
  in_q && /^Needless:/ { print; exit }' "$graded")"
# Its value, trimmed; empty when the line has no number.
graded_needless="$(printf '%s' "$needless_line" | sed -e 's/^Needless:[[:space:]]*//' -e 's/[[:space:]]*$//')"

mismatches=""
n=0
while IFS=$'\037' read -r class reason standin extra || [ -n "$class" ]; do
  n=$((n + 1))
  [ -n "$standin" ] && [ -z "$extra" ] || die "$expected line $n is not class<TAB>reason<TAB>stand-in"
  case "|$CLASSES|" in *"|$class|"*) ;; *) die "$expected line $n: unknown class $class" ;; esac
  case "$standin" in yes|no) ;; *) die "$expected line $n: stand-in is not yes or no: $standin" ;; esac
  [ -n "$reason" ] || die "$expected line $n: empty reason"
  [ "$(printf '%s\n' "$graded_rows" | sed -n "${n}p")" ] || continue
  IFS=$'\037' read -r g_class g_reason g_standin <<<"$(printf '%s\n' "$graded_rows" | sed -n "${n}p")"
  if [ "$g_class" != "$class" ]; then
    mismatches+="question $n: expected class $class, graded class $g_class"$'\n'
  fi
  if [ "$reason" = none ]; then
    [ "$g_reason" = none ] || mismatches+="question $n: expected reason none, graded reason $g_reason"$'\n'
  else
    case "$(printf '%s' "$g_reason" | tr '[:upper:]' '[:lower:]')" in
      *"$(printf '%s' "$reason" | tr '[:upper:]' '[:lower:]')"*) ;;
      *) mismatches+="question $n: expected reason $reason, graded reason $g_reason"$'\n' ;;
    esac
  fi
  if [ "$g_standin" != "$standin" ]; then
    mismatches+="question $n: expected stand-in $standin, graded stand-in $g_standin"$'\n'
  fi
done < <(tr '\t' '\037' < "$expected")

graded_count=0
[ -n "$graded_rows" ] && graded_count="$(printf '%s\n' "$graded_rows" | wc -l | tr -d ' ')"
if [ "$graded_count" != "$n" ]; then
  mismatches+="rows: expected $n, graded $graded_count"$'\n'
fi

want_needless="$(printf '%s' "$graded_rows" | awk -F'\037' '$1 == "in context" || $1 == "hedge"' | grep -c .)"
if [ -z "$needless_line" ]; then
  mismatches+="needless: no \"Needless:\" line in the section"$'\n'
elif [ -z "$graded_needless" ]; then
  mismatches+="needless: \"Needless:\" line has no number"$'\n'
elif [ "$graded_needless" != "$want_needless" ]; then
  mismatches+="needless: line says $graded_needless, rows classed in context or hedge: $want_needless"$'\n'
fi

if [ -n "$mismatches" ]; then printf '%s' "$mismatches"; exit 1; fi
exit 0
