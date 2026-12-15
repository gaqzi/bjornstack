#!/usr/bin/env bash
# Publish a graded eval run as one bead that carries the run's context.
#
# Usage: publish.sh <run-dir> --project <project> --arm <arm>
#   run-dir   a run directory with graded.md, plugin-commit.txt, prompt.txt
#             and workdir/stories.md; its basename is the bead title
#   --project the project the run was made on
#   --arm     the arm the run belongs to
# Exit 0: the bead was created, or one with that title exists (a note on
#   stdout says so and nothing is created).
# Exit 1: a message on stderr; the run lacks graded.md, plugin-commit.txt,
#   prompt.txt or workdir/stories.md, graded.md has no Verdicts table, or
#   bd failed.
# Exit 2: a message on stderr (bad usage).

die() { echo "publish: $*" >&2; exit "${2:-1}"; }

usage="usage: publish.sh <run-dir> --project <project> --arm <arm>"
[ $# -eq 5 ] && [ "$2" = --project ] && [ "$4" = --arm ] || die "$usage" 2
run="${1%/}"
project="$3"
arm="$5"
name="$(basename "$run")"

[ -r "$run/graded.md" ] || die "$name has no graded file"
[ -r "$run/plugin-commit.txt" ] || die "$name has no plugin-commit.txt"
[ -r "$run/workdir/stories.md" ] || die "$name has no workdir/stories.md"
[ -r "$run/prompt.txt" ] || die "$name has no prompt.txt"

found="$(bd list --all --label eval-run --title "$name" --json --limit 0)" ||
  die "cannot list eval-run beads for $name"
if jq -e --arg t "$name" 'any(.[]; .title == $t)' <<<"$found" >/dev/null; then
  echo "publish: $name already has a bead; nothing created"
  exit 0
fi

ask="$(sed 's|^/bjornstack:story-definition ||' "$run/prompt.txt")"
commit="$(<"$run/plugin-commit.txt")"
# a fence longer than any backtick run in the file, so nothing inside closes it
fence="$(awk '{ while (match($0, /`+/)) { if (RLENGTH > m) m = RLENGTH; $0 = substr($0, RSTART + RLENGTH) } }
  END { s = "```"; while (length(s) <= m) s = s "`"; print s }' "$run/workdir/stories.md")"
verdicts="$(awk '/^## / { in_v = ($0 == "## Verdicts"); next } in_v && /^\|/' "$run/graded.md")"
[ -n "$verdicts" ] || die "$name has no Verdicts table in graded.md"

{
  printf '## Ask\n\n%s\n\n' "$ask"
  printf '## Project\n\n%s\n\n' "$project"
  printf '## Arm\n\n%s\n\n' "$arm"
  printf '## Plugin commit\n\n%s\n\n' "$commit"
  printf '## Output\n\nworkdir/stories.md\n\n%s\n' "$fence"
  cat "$run/workdir/stories.md"
  # a missing final newline would put the closing fence on the file's last line
  [ -z "$(tail -c1 "$run/workdir/stories.md")" ] || echo
  printf '%s\n\n## Verdicts\n\n%s\n' "$fence" "$verdicts"
} | bd create --title "$name" --labels eval-run,area:plugin --type task --silent --body-file - ||
  die "cannot create the bead for $name"
