#!/usr/bin/env bash
# Export the verdicts on reviewed eval runs to the hand-scores TSV.
#
# Usage: export-verdicts.sh
# Reads every eval-run bead in the beads of the current directory. A
# closed bead is a reviewed run: its newest note line of the form
# "Verdict: <score> <comment>" is its verdict. An open bead is left out.
# Writes ../hand-scores/reviews.tsv, one row per reviewed run, no header,
# tab-separated: run name, score, comment. The file is rewritten whole,
# so a run exported twice has one row and a re-review replaces its row.
# Exit 0: the file was written.
# Exit 1: a message on stderr, and the file is unchanged; a closed run has
#   no Verdict line or a score other than pass or fail, or bd failed.
# Exit 2: a message on stderr (bad usage).

die() { echo "export-verdicts: $*" >&2; exit "${2:-1}"; }

[ $# -eq 0 ] || die "usage: export-verdicts.sh" 2

out="$(dirname "$0")/../hand-scores/reviews.tsv"

beads="$(bd list --all --label eval-run --json --limit 0)" ||
  die "cannot list eval-run beads"

# a tab or CR would split the TSV row, so gsub turns them into spaces
# one line per closed run: title, tab, its last Verdict line (empty if none)
closed="$(jq -r '
  .[] | select(.status == "closed")
  | .title + "\t" + (
      [(.notes // "") | split("\n")[] | select(startswith("Verdict:"))]
      | last // "" | gsub("[\t\r]"; " "))
' <<<"$beads")" || die "cannot read the eval-run beads"

rows=""
while IFS=$'\t' read -r name line; do
  # <<< of an empty string yields one blank line
  [ -n "$name" ] || continue
  [ -n "$line" ] || die "$name is closed with no Verdict line"
  rest="${line#Verdict:}"
  rest="${rest# }"
  score="${rest%% *}"
  comment=""
  [ "$score" = "$rest" ] || comment="${rest#* }"
  case "$score" in
  pass | fail) ;;
  *) die "$name has score '$score', not pass or fail" ;;
  esac
  rows+="$name"$'\t'"$score"$'\t'"$comment"$'\n'
done < <(sort <<<"$closed")

printf '%s' "$rows" >"$out" || die "cannot write $out"
