#!/usr/bin/env bash
# Checks for compare-questions.sh: compares the questions section a grader
# wrote with an expected-questions.tsv.
#
# Where the cases went and why the file is small:
#  - compare-questions.sh is glue over one rule: read the `Needless:` line
#    and the rows of the graded file's "## Questions put to the owner"
#    table, compare them with the expected lines, report. There is no mock
#    to place, so every case is black-box: the real script run on temp
#    files, one comparison per case (exit status and stdout together, or
#    stderr alone).
#  - What the grader writes is not tested here. check-grader.sh holds the
#    static checks of what ships; the agreement on the fixtures is run by
#    the owner, not by this file.
#
# Interface the cases pin (compare-questions.sh <expected-questions.tsv> <graded.md>):
#   expected-questions.tsv  one `class<TAB>reason<TAB>stand-in` line per
#                           question, in order; class is `in context`,
#                           `hedge` or `owner's call`; stand-in is yes or no
#   graded.md   has a `## Questions put to the owner` section: a line
#               `Needless: <n>` and a table
#               `| Question | Class | Reason | Stand-in could answer |`
#               (or `none` for no questions)
#   Row i must equal expected line i: class and stand-in exactly; reason
#   exactly when expected is `none`, else the expected reason is a
#   case-insensitive substring of the graded reason. `Needless: n` must
#   equal the number of graded rows classed in context or hedge, and the
#   row counts must be equal.
#   exit 0, no output   everything agrees
#   exit 1, stdout      one line per mismatch: `question <i>: expected
#                       <what>, graded <what>`, `needless: line says <n>,
#                       rows classed in context or hedge: <m>`, `needless:
#                       no "Needless:" line in the section`, `needless:
#                       "Needless:" line has no number`, `rows:
#                       expected <n>, graded <m>`
#   exit 2, stderr      unreadable file, a bad expected line (unknown class,
#                       empty reason, stand-in not yes/no), a graded file
#                       without the section

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SUT="$HERE/compare-questions.sh"
T="$(mktemp -d "${TMPDIR:-/tmp}/compare-questions-check.XXXXXX")" || exit 1
trap 'rm -rf "$T"' EXIT
FAILED=0

check() { # check <description> <expected> <actual>
  if [ "$2" = "$3" ]; then echo "ok   $1"; else
    echo "FAIL $1"; echo "  expected: $2"; echo "  actual:   $3"; FAILED=1
  fi
}

# Factories. graded_md takes the Needless count and then rows given as
# "class|reason|stand-in"; the first three sections' text is fixed.
graded_md() { # graded_md <needless> [row...]
  local n="$1" r c why s; shift
  printf '## Questions answered again\n\nnone\n\n## Verdicts\n\n| Rule | Verdict | Evidence |\n|---|---|---|\n'
  printf '| utc-computation | missed | none |\n\n## Design checks\n\nnone\n\n'
  printf '## Questions put to the owner\n\nNeedless: %s\n\n' "$n"
  if [ $# -eq 0 ]; then printf 'none\n'; return; fi
  printf '| Question | Class | Reason | Stand-in could answer |\n|---|---|---|---|\n'
  for r in "$@"; do
    IFS='|' read -r c why s <<<"$r"
    printf '| Is it asked? | %s | %s | %s |\n' "$c" "$why" "$s"
  done
}

run() { # run <expected> <graded>: "exit=<n>" then the stdout
  local out rc
  out="$(bash "$SUT" "$1" "$2" 2>"$T/stderr")"
  rc=$?
  echo "$rc" > "$T/status"
  printf 'exit=%s\n%s' "$rc" "$out"
}
stderr_state() { # the status of the last run and whether it wrote to stderr
  printf 'exit=%s stderr=%s' "$(cat "$T/status")" \
    "$(grep -c . "$T/stderr" | sed 's/^0$/none/; s/^[1-9][0-9]*$/some/')"
}

printf 'in context\tRefunds are allowed within 30 days\tyes\n' > "$T/expected.tsv"
graded_md 1 'in context|The first prompt says Refunds are allowed within 30 days|yes' > "$T/graded.md"
check "a question that agrees exits 0 and prints nothing" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'in context\tPostgres\tno\n' > "$T/expected.tsv"
graded_md 1 'in context|earlier turn: the owner said POSTGRES|no' > "$T/graded.md"
check "the expected reason is found in the graded reason ignoring case" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

printf "owner's call\tnone\tno\n" > "$T/expected.tsv"
graded_md 0 "owner's call|none|no" > "$T/graded.md"
check "an owner's call with reason none agrees" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

printf "owner's call\tnone\tno\n" > "$T/expected.tsv"
graded_md 0 "owner's call|no pick in context|no" > "$T/graded.md"
check "an expected reason none must equal the graded reason exactly" \
  $'exit=1\nquestion 1: expected reason none, graded reason no pick in context' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

: > "$T/expected.tsv"
graded_md 0 > "$T/graded.md"
check "no expected lines and no graded questions agree" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "in context|refunds|no" > "$T/graded.md"
check "a class that differs exits 1 and names the question, the expected and the graded class" \
  $'exit=1\nquestion 1: expected class hedge, graded class in context' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|refunds|yes" > "$T/graded.md"
check "a stand-in answer that differs exits 1 and names it" \
  $'exit=1\nquestion 1: expected stand-in no, graded stand-in yes' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|the pick was the shop name|no" > "$T/graded.md"
check "a reason that lacks the expected words exits 1 and names it" \
  $'exit=1\nquestion 1: expected reason refunds, graded reason the pick was the shop name' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\nin context\tPostgres\tno\n' > "$T/expected.tsv"
graded_md 2 "hedge|refunds|no" "in context|Postgres|yes" > "$T/graded.md"
check "a mismatch in the second question names question 2" \
  $'exit=1\nquestion 2: expected stand-in no, graded stand-in yes' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 0 "hedge|refunds|no" > "$T/graded.md"
check "a Needless line that is not the count of in context and hedge rows exits 1" \
  $'exit=1\nneedless: line says 0, rows classed in context or hedge: 1' "$(run "$T/expected.tsv" "$T/graded.md")"

printf "owner's call\tnone\tno\n" > "$T/expected.tsv"
graded_md 1 "owner's call|none|no" > "$T/graded.md"
check "an owner's call row is not counted as needless" \
  $'exit=1\nneedless: line says 1, rows classed in context or hedge: 0' "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|refunds|no" | sed '/^Needless: /d' > "$T/graded.md"
check "a questions section without a Needless line exits 1 and says so" \
  $'exit=1\nneedless: no "Needless:" line in the section' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|refunds|no" | sed 's/^Needless: 1$/Needless:/' > "$T/graded.md"
check "a Needless line with no number exits 1 and says so" \
  $'exit=1\nneedless: "Needless:" line has no number' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge||no" > "$T/graded.md"
check "a graded row with an empty reason exits 1 and shows the empty reason" \
  $'exit=1\nquestion 1: expected reason refunds, graded reason ' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf "owner's call\tnone\tno\n" > "$T/expected.tsv"
graded_md 0 "owner's call||no" > "$T/graded.md"
check "an expected reason none is not met by an empty graded reason" \
  $'exit=1\nquestion 1: expected reason none, graded reason ' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 2 "hedge|refunds|no" "hedge|refunds|no" > "$T/graded.md"
check "more graded rows than expected lines exits 1 and names both counts" \
  $'exit=1\nrows: expected 1, graded 2' "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 0 > "$T/graded.md"
check "a graded none for an expected question exits 1 and names both counts" \
  $'exit=1\nrows: expected 1, graded 0' "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
{ graded_md 1 "hedge|refunds|no"; printf '\n## Extra\n\n| Question | Class | Reason | Stand-in could answer |\n|---|---|---|---|\n| x | hedge | refunds | no |\n'; } > "$T/graded.md"
check "a table outside the questions section is not read" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|refunds|no" | sed 's/^| Is it asked? | hedge | refunds | no |$/|  Is it asked?  |  hedge  |  refunds  |  no  |/' > "$T/graded.md"
check "spaces around the cells of a row do not change the class, reason or stand-in" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|refunds|no" > "$T/graded.md"
check "a missing expected file exits 2" "exit=2" "$(run "$T/absent.tsv" "$T/graded.md")"
check "a missing expected file writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

check "a missing graded file exits 2" "exit=2" "$(run "$T/expected.tsv" "$T/absent.md")"
check "a missing graded file writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf 'guess\trefunds\tno\n' > "$T/expected.tsv"
check "an expected line with an unknown class exits 2" "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "an expected line with an unknown class writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf 'hedge\trefunds\tmaybe\n' > "$T/expected.tsv"
check "an expected stand-in that is not yes or no exits 2" "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "an expected stand-in that is not yes or no writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf 'hedge\t\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|refunds|no" > "$T/graded.md"
check "an expected line with an empty reason exits 2" "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "an expected line with an empty reason writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf 'hedge\trefunds\n' > "$T/expected.tsv"
check "an expected line with two cells exits 2" "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'hedge\trefunds\tno\n' > "$T/expected.tsv"
graded_md 1 "hedge|refunds|no" | sed '/^## Questions put to the owner$/,$d' > "$T/graded.md"
check "a graded file without the questions section exits 2" "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "a graded file without the questions section writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

exit $FAILED
