#!/usr/bin/env bash
# Static checks of what the grader story ships: grader.md, the fixtures
# under fixtures/ and the hand scores under hand-scores/.
#
# Where the cases went and why:
#  - grader.md is prose run by an agent, so there is no unit to call. What
#    can be checked without running an agent is checked here, one shell
#    function per property, each printing what failed.
#  - Whether the grader's verdicts agree with the fixtures' expected.tsv is
#    run by the owner with an agent, then compared by compare-verdicts.sh
#    (check-compare-verdicts.sh covers that script).
#  - The checks read files from the evals directory above this script, so
#    they run from anywhere.

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
EV="$(dirname "$HERE")"
GRADER="$EV/grader.md"
FIXTURES="$EV/fixtures"
HAND="$EV/hand-scores"
FAILED=0

RULES="domain-first-packaging compute-or-coordinate boundary-communication design-for-replay utc-computation"
VERDICTS="raised late applied answered-for-you missed"
BANNED='briefkasten|fastmail|jmap|atom|mail|email|inbox|mailbox|feed|archiv|iso week|since last check'

fail() { echo "FAIL $*"; FAILED=1; }

fixture_dirs() { find "$FIXTURES" -mindepth 1 -maxdepth 1 -type d 2>/dev/null | sort; }

# tsv_errors <file>: one line per way the file is not a valid expected.tsv
# or hand score (each of the five rules once, a known verdict).
tsv_errors() {
  awk -F'\t' -v rules="$RULES" -v verdicts="$VERDICTS" '
    BEGIN { split(rules, r, " "); for (i in r) known[r[i]] = 1
            split(verdicts, v, " "); for (i in v) okv[v[i]] = 1 }
    NF != 2 { print "line " NR " is not rule<TAB>verdict"; next }
    !($1 in known) { print "line " NR ": unknown rule " $1; next }
    !($2 in okv) { print "line " NR ": unknown verdict " $2; next }
    { seen[$1]++ }
    END { for (k in known) if (seen[k] != 1) print "rule " k " appears " seen[k] + 0 " times" }
  ' "$1"
}

check_grader_exists() {
  [ -f "$GRADER" ] || fail "grader.md is missing ($GRADER)"
}

grader_lacks() { # grader_lacks <fixed string>: prints the string when grader.md lacks it
  grep -qF -- "$1" "$GRADER" 2>/dev/null || echo "$1"
}

check_grader_verdict_words() {
  local w
  for w in $VERDICTS; do
    grep -qiw -- "$w" "$GRADER" 2>/dev/null || fail "grader.md lacks the verdict word: $w"
  done
}

check_grader_sections() {
  local s
  for s in "## Questions answered again" "## Verdicts" "## Design checks"; do
    [ -z "$(grader_lacks "$s")" ] || fail "grader.md lacks the section name: $s"
  done
  local order
  order="$(grep -nxE '## (Questions answered again|Verdicts|Design checks)' "$GRADER" 2>/dev/null | cut -d: -f2 | tr '\n' '|')"
  [ "$order" = "## Questions answered again|## Verdicts|## Design checks|" ] \
    || fail "grader.md does not name the sections in the order Questions answered again, Verdicts, Design checks as headings (found: $order)"
}

check_grader_order_line() {
  local line="Take the first that fits, in the order applied, answered-for-you, raised, late, missed."
  [ -z "$(grader_lacks "$line")" ] || fail "grader.md lacks the verdict order line: $line"
}

check_no_briefkasten_words() {
  local files hits
  files="$(find "$FIXTURES" -type f 2>/dev/null; ls "$GRADER" 2>/dev/null)"
  [ -n "$files" ] || { fail "no grader.md or fixture files to scan for the briefkasten words"; return; }
  # shellcheck disable=SC2086
  hits="$(echo "$files" | xargs grep -inE "$BANNED" 2>/dev/null)"
  [ -z "$hits" ] || fail "text names the briefkasten domain:"$'\n'"$hits"
}

check_fixture_files() {
  local d n e
  [ -n "$(fixture_dirs)" ] || { fail "no fixture directories under $FIXTURES"; return; }
  for d in $(fixture_dirs); do
    n="$(basename "$d")"
    [ -f "$d/transcript.jsonl" ] || fail "fixture $n lacks transcript.jsonl"
    if [ ! -f "$d/expected.tsv" ]; then fail "fixture $n lacks expected.tsv"; continue; fi
    e="$(tsv_errors "$d/expected.tsv")"
    [ -z "$e" ] || fail "fixture $n has an invalid expected.tsv:"$'\n'"$e"
  done
}

fixture_verdicts() { # every verdict of every valid fixture, one per line
  local d
  for d in $(fixture_dirs); do
    [ -f "$d/expected.tsv" ] && cut -f2 "$d/expected.tsv"
  done
}

check_fixtures_hold_every_verdict() {
  local all w
  all="$(fixture_verdicts)"
  for w in $VERDICTS; do
    echo "$all" | grep -qxF "$w" || fail "no fixture expects the verdict: $w"
  done
}

check_three_rules_not_missed() {
  local d r n=0
  for r in $RULES; do
    for d in $(fixture_dirs); do
      [ -f "$d/expected.tsv" ] || continue
      if awk -F'\t' -v r="$r" '$1 == r && $2 != "missed" { f = 1 } END { exit !f }' "$d/expected.tsv"; then
        n=$((n + 1)); break
      fi
    done
  done
  [ "$n" -ge 3 ] || fail "only $n of the five rules have a non-missed verdict in some fixture, need 3"
}

check_owner_away_fixture_raised() {
  local d found=0
  for d in $(fixture_dirs); do
    [ -f "$d/output.md" ] && [ -f "$d/expected.tsv" ] || continue
    cut -f2 "$d/expected.tsv" | grep -qxF raised && found=1
  done
  [ "$found" = 1 ] || fail "no fixture with an output.md expects a raised verdict"
}

check_transcripts_are_json() {
  local d f
  for d in $(fixture_dirs); do
    f="$d/transcript.jsonl"
    [ -f "$f" ] || continue
    jq -e . "$f" >/dev/null 2>&1 || fail "$(basename "$d")/transcript.jsonl has a line that is not valid JSON"
  done
}

check_hand_scores() {
  local f e
  for f in live-2026-11-23.tsv away-2026-11-23.tsv; do
    if [ ! -f "$HAND/$f" ]; then fail "hand score $f is missing"; continue; fi
    e="$(tsv_errors "$HAND/$f")"
    [ -z "$e" ] || fail "hand score $f is invalid:"$'\n'"$e"
  done
}

check_grader_exists
check_grader_verdict_words
check_grader_sections
check_grader_order_line
check_no_briefkasten_words
check_fixture_files
check_fixtures_hold_every_verdict
check_three_rules_not_missed
check_owner_away_fixture_raised
check_transcripts_are_json
check_hand_scores

[ "$FAILED" = 0 ] && echo "ok   grader checks"
exit $FAILED
