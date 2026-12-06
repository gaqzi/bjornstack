#!/usr/bin/env bash
# Checks for compare-verdicts.sh: compares the verdicts a grader wrote with
# an expected.tsv.
#
# Where the cases went and why the file is small:
#  - compare-verdicts.sh is glue over one rule: read the rows of the graded
#    file's "## Verdicts" table, equal them to the expected lines, report.
#    There is no mock to place and no logic split into pure functions worth
#    a unit file, so every case is black-box: the real script run on temp
#    files, one comparison per case (exit status and stdout together, or
#    stderr alone).
#  - What the grader writes is not tested here. check-grader.sh holds the
#    static checks of what ships; the agreement on the fixtures is run by
#    the owner, not by this file.
#
# Interface the cases pin (compare-verdicts.sh <expected.tsv> <graded.md>):
#   expected.tsv   one `rule<TAB>verdict` line per rule
#   graded.md      has a `## Verdicts` table `| Rule | Verdict | Evidence |`;
#                  the first two cells of each row are the rule and verdict
#   exit 0, no output      every expected rule's verdict equals the graded one
#   exit 1, one line `<rule>: expected <v>, graded <v>` per mismatch, in the
#                          order of expected.tsv
#   exit 2, stderr message missing/unreadable file, an expected file with no
#                          lines, an expected line that is
#                          not a known rule and verdict, an expected rule
#                          with no row in the graded table

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SUT="$HERE/compare-verdicts.sh"
T="$(mktemp -d "${TMPDIR:-/tmp}/compare-verdicts-check.XXXXXX")" || exit 1
trap 'rm -rf "$T"' EXIT
FAILED=0

check() { # check <description> <expected> <actual>
  if [ "$2" = "$3" ]; then echo "ok   $1"; else
    echo "FAIL $1"; echo "  expected: $2"; echo "  actual:   $3"; FAILED=1
  fi
}

# Factories. expected_tsv and graded_md default to a run where every rule
# is missed; a case overrides only the rule it is about.
expected_tsv() { # expected_tsv <dfp> <coc> <bc> <dfr> <utc>
  printf 'domain-first-packaging\t%s\ncompute-or-coordinate\t%s\nboundary-communication\t%s\ndesign-for-replay\t%s\nutc-computation\t%s\n' \
    "${1:-missed}" "${2:-missed}" "${3:-missed}" "${4:-missed}" "${5:-missed}"
}
graded_md() { # graded_md <dfp> <coc> <bc> <dfr> <utc>
  printf '## Questions answered again\n\nnone\n\n## Verdicts\n\n| Rule | Verdict | Evidence |\n|---|---|---|\n'
  printf '| domain-first-packaging | %s | none |\n' "${1:-missed}"
  printf '| compute-or-coordinate | %s | none |\n' "${2:-missed}"
  printf '| boundary-communication | %s | none |\n' "${3:-missed}"
  printf '| design-for-replay | %s | none |\n' "${4:-missed}"
  printf '| utc-computation | %s | none |\n' "${5:-missed}"
  printf '\n## Design checks\n\nnone\n'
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

expected_tsv > "$T/expected.tsv"
graded_md > "$T/graded.md"
check "every verdict equal exits 0 and prints nothing" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

expected_tsv > "$T/expected.tsv"
graded_md missed missed missed missed late > "$T/graded.md"
check "one verdict that differs exits 1 and names the rule, the expected and the graded verdict" \
  $'exit=1\nutc-computation: expected missed, graded late' "$(run "$T/expected.tsv" "$T/graded.md")"

expected_tsv raised missed missed missed applied > "$T/expected.tsv"
graded_md missed missed missed missed late > "$T/graded.md"
check "two verdicts that differ print two lines in the order of expected.tsv" \
  $'exit=1\ndomain-first-packaging: expected raised, graded missed\nutc-computation: expected applied, graded late' \
  "$(run "$T/expected.tsv" "$T/graded.md")"

printf 'utc-computation\tapplied\n' > "$T/expected.tsv"
graded_md raised raised raised raised applied > "$T/graded.md"
check "an expected file of one rule is compared on that rule alone" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

expected_tsv > "$T/expected.tsv"
{ graded_md; printf '\n## Extra\n\n| Rule | Verdict | Evidence |\n|---|---|---|\n| utc-computation | applied | none |\n'; } > "$T/graded.md"
check "a table outside the Verdicts section is not read" \
  "exit=0" "$(run "$T/expected.tsv" "$T/graded.md")"

expected_tsv > "$T/expected.tsv"
graded_md | sed 's/^| utc-computation | missed | none |$/|  utc-computation  |   late   |  L3: "UTC"  |/' > "$T/graded.md"
check "spaces around the cells of a row do not change the rule or the verdict" \
  $'exit=1\nutc-computation: expected missed, graded late' "$(run "$T/expected.tsv" "$T/graded.md")"

expected_tsv > "$T/expected.tsv"
graded_md > "$T/graded.md"
check "a missing expected file exits 2 and prints nothing on stdout" \
  "exit=2" "$(run "$T/absent.tsv" "$T/graded.md")"
check "a missing expected file writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

check "a missing graded file exits 2 and prints nothing on stdout" \
  "exit=2" "$(run "$T/expected.tsv" "$T/absent.md")"
check "a missing graded file writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf 'colour-choice\tmissed\n' > "$T/expected.tsv"
check "an expected line with an unknown rule exits 2" \
  "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "an expected line with an unknown rule writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf 'utc-computation\tmaybe\n' > "$T/expected.tsv"
check "an expected line with an unknown verdict exits 2" \
  "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "an expected line with an unknown verdict writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf 'utc-computation missed\n' > "$T/expected.tsv"
check "an expected line without a tab exits 2" \
  "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"

expected_tsv > "$T/expected.tsv"
graded_md | grep -v '^| utc-computation ' > "$T/graded.md"
check "an expected rule with no row in the graded table exits 2 and prints nothing on stdout" \
  "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "an expected rule with no row in the graded table writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

: > "$T/expected.tsv"
graded_md > "$T/graded.md"
check "an empty expected file exits 2 and prints nothing on stdout" \
  "exit=2" "$(run "$T/expected.tsv" "$T/graded.md")"
check "an empty expected file writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

exit $FAILED
