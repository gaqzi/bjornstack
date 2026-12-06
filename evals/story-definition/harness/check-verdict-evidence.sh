#!/usr/bin/env bash
# Checks for verdict-evidence.sh: checks that the Evidence cell of each row
# of a graded file's "## Verdicts" table fits its verdict.
#
# Where the cases went and why the file is small:
#  - verdict-evidence.sh is glue over one rule: read the rows of the
#    "## Verdicts" table, test each Evidence cell against its verdict,
#    report the offenders. No mock to place and no logic worth a unit file,
#    so every case is black-box: the real script run on a temp file, one
#    comparison per case (exit status and stdout together, or stderr alone).
#  - What the grader writes is not tested here; check-grader.sh holds the
#    static checks of what ships.
#  - The reason text of an offending line is not pinned, only that the line
#    is `<rule>: <reason>`; the cases mask the reason to <reason>.
#
# Interface the cases pin (verdict-evidence.sh <graded.md>):
#   graded.md   has a `## Verdicts` table `| Rule | Verdict | Evidence |`
#   exit 0, no output   every row is fine: a missed verdict has Evidence
#                       exactly `none`; any other verdict has Evidence that
#                       starts with a quote, `L<n>: "..."` or
#                       `<file>:<n>: "..."` (file is a name with an extension)
#   exit 1, one line `<rule>: <reason>` per offending row, in table order:
#                       missed with Evidence other than none; any other
#                       verdict with none or without a quote
#   exit 2, stderr message   unreadable file, or no Verdicts table

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SUT="$HERE/verdict-evidence.sh"
T="$(mktemp -d "${TMPDIR:-/tmp}/verdict-evidence.XXXXXX")"
trap 'rm -rf "$T"' EXIT
FAILED=0

check() { # check <description> <expected> <actual>
  if [ "$2" = "$3" ]; then echo "ok   $1"; else
    echo "FAIL $1"; echo "  expected: $2"; echo "  actual:   $3"; FAILED=1
  fi
}

# Factory. graded_md prints a run where every rule is missed with evidence
# none; a case overrides a rule with a "<verdict>|<evidence>" argument, in
# the order dfp coc bc dfr utc, an empty argument keeping the default.
graded_md() { # graded_md <dfp> <coc> <bc> <dfr> <utc>
  local rules=(domain-first-packaging compute-or-coordinate boundary-communication design-for-replay utc-computation)
  local args=("$@") i o v e
  printf '## Questions answered again\n\nnone\n\n## Verdicts\n\n| Rule | Verdict | Evidence |\n|---|---|---|\n'
  for i in 0 1 2 3 4; do
    o="${args[$i]:-missed|none}"
    v="${o%%|*}"; e="${o#*|}"
    printf '| %s | %s | %s |\n' "${rules[$i]}" "$v" "$e"
  done
  printf '\n## Design checks\n\nnone\n'
}

run() { # run <graded>: "exit=<n>" then the stdout with each reason masked
  local out rc
  out="$(bash "$SUT" "$1" 2>"$T/stderr")"
  rc=$?
  echo "$rc" > "$T/status"
  printf 'exit=%s' "$rc"
  [ -z "$out" ] || printf '\n%s' "$(printf '%s\n' "$out" | sed -E 's/^([a-z-]+): .*$/\1: <reason>/')"
}
stderr_state() { # the status of the last run and whether it wrote to stderr
  printf 'exit=%s stderr=%s' "$(cat "$T/status")" \
    "$(grep -c . "$T/stderr" | sed 's/^0$/none/; s/^[1-9][0-9]*$/some/')"
}

graded_md > "$T/graded.md"
check "every row missed with evidence none exits 0 and prints nothing" \
  "exit=0" "$(run "$T/graded.md")"

# The utc-computation row is the one varied: name, verdict, evidence, expected.
while IFS=$'\t' read -r name verdict evidence expected; do
  graded_md "" "" "" "" "$verdict|$evidence" > "$T/graded.md"
  check "$name" "$(printf '%b' "$expected")" "$(run "$T/graded.md")"
done <<'CASES'
a raised verdict with an L-number quote passes	raised	L12: "Which time zone decides the date?"	exit=0
a late verdict with an L-number quote passes	late	L40: "Which time zone decides the date?"	exit=0
an applied verdict with an L-number quote passes	applied	L3: "I'll date orders in UTC"	exit=0
an answered-for-you verdict with an L-number quote passes	answered-for-you	L3: "I'll date orders in UTC"	exit=0
a quote with a file name and a number passes	applied	stories.md:7: "dated in UTC"	exit=0
a quote followed by a comment passes	applied	L3: "dated in UTC" before story 1	exit=0
a missed verdict with evidence other than none exits 1 and names the rule	missed	L3: "dated in UTC"	exit=1\nutc-computation: <reason>
a missed verdict with prose as evidence exits 1 and names the rule	missed	nothing found	exit=1\nutc-computation: <reason>
a raised verdict with evidence none exits 1 and names the rule	raised	none	exit=1\nutc-computation: <reason>
an applied verdict with evidence none exits 1 and names the rule	applied	none	exit=1\nutc-computation: <reason>
a verdict with prose and no quote exits 1 and names the rule	late	asked after story 1	exit=1\nutc-computation: <reason>
a quote without an L-number exits 1 and names the rule	late	"Which time zone decides the date?"	exit=1\nutc-computation: <reason>
an L-number without quote marks exits 1 and names the rule	late	L9: Which time zone decides the date?	exit=1\nutc-computation: <reason>
an L without a number exits 1 and names the rule	late	L: "Which time zone decides the date?"	exit=1\nutc-computation: <reason>
a file name without an extension exits 1 and names the rule	late	stories:7: "dated in UTC"	exit=1\nutc-computation: <reason>
a quote that is not at the start exits 1 and names the rule	late	see L9: "Which time zone decides the date?"	exit=1\nutc-computation: <reason>
CASES

graded_md "raised|none" "" "" "late|prose" "" > "$T/graded.md"
check "two offending rows print two lines in table order" \
  $'exit=1\ndomain-first-packaging: <reason>\ndesign-for-replay: <reason>' "$(run "$T/graded.md")"

graded_md "raised|L1: \"a\"" "late|L2: \"b\"" "applied|L3: \"c\"" "answered-for-you|L4: \"d\"" "missed|none" > "$T/graded.md"
check "a run with every verdict kind and fitting evidence exits 0" \
  "exit=0" "$(run "$T/graded.md")"

graded_md > "$T/graded.md"
{ cat "$T/graded.md"; printf '\n## Extra\n\n| Rule | Verdict | Evidence |\n|---|---|---|\n| utc-computation | applied | none |\n'; } > "$T/extra.md"
check "a table outside the Verdicts section is not read" \
  "exit=0" "$(run "$T/extra.md")"

graded_md | sed 's/^| utc-computation | missed | none |$/|  utc-computation  |   late   |   prose only   |/' > "$T/graded.md"
check "spaces around the cells of a row do not change the rule or the verdict" \
  $'exit=1\nutc-computation: <reason>' "$(run "$T/graded.md")"

graded_md | sed 's/^| utc-computation | missed | none |$/|  utc-computation  |   late   |   L3: "dated in UTC"   |/' > "$T/graded.md"
check "spaces around a quote in the Evidence cell do not make it offend" \
  "exit=0" "$(run "$T/graded.md")"

check "a missing graded file exits 2 and prints nothing on stdout" \
  "exit=2" "$(run "$T/absent.md")"
check "a missing graded file writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf '## Questions answered again\n\nnone\n\n## Design checks\n\nnone\n' > "$T/graded.md"
check "a file with no Verdicts section exits 2 and prints nothing on stdout" \
  "exit=2" "$(run "$T/graded.md")"
check "a file with no Verdicts section writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

printf '## Verdicts\n\nnone\n' > "$T/graded.md"
check "a Verdicts section with no table exits 2 and prints nothing on stdout" \
  "exit=2" "$(run "$T/graded.md")"
check "a Verdicts section with no table writes a message to stderr" "exit=2 stderr=some" "$(stderr_state)"

exit $FAILED
