#!/usr/bin/env bash
# Throwaway runner for spike bs-09g.1: one approach on one case, once.
# Usage: run.sh <approach: floor|front|W|A|triage> <case id> <run number>
# Output: runs/<approach>/<case>/r<n>/ with prompt.txt, transcript.jsonl,
#         stderr.log, result.md, reads.txt and summary.json.
# Needs out/ from extract.py, and the Keychain item bjornstack-evals (as
# for evals/story-definition/harness/run.sh --prompt).
set -euo pipefail
APPR="${1:?approach}"; CASE="${2:?case}"; N="${3:?run number}"
MODEL="${SPIKE_MODEL:-claude-opus-5-5}"
HERE="$(cd "$(dirname "$0")" && pwd)"
PY="/usr/bin/python3 -I"
[ -f "$HERE/cases/$CASE.md" ] || { echo "no case $CASE" >&2; exit 2; }
[ -f "$HERE/prompts/$APPR.md" ] || { echo "no approach $APPR" >&2; exit 2; }
[ -d "$HERE/out" ] || { echo "run extract.py first" >&2; exit 2; }
OUT="$HERE/runs/$APPR/$CASE/r$N"
[ ! -e "$OUT" ] || { echo "$OUT exists" >&2; exit 1; }
# Working directory and materials outside any repo, so no CLAUDE.md or beads load.
WORK="$(mktemp -d "${TMPDIR:-/tmp}/bs09g-work.XXXXXX")"
MAT="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/bs09g-mat.XXXXXX")" && pwd -P)"
trap 'rm -rf "$WORK" "$MAT"' EXIT
case "$APPR" in
  floor) ;;
  front) cp -R "$HERE/out/tenets" "$HERE/out/rationale" "$MAT/" ;;
  W) cp -R "$HERE/out/index-w.md" "$HERE/out/whole" "$HERE/out/tenets" "$HERE/out/rationale" "$MAT/" ;;
  A) cp -R "$HERE/out/index.md" "$HERE/out/steps" "$HERE/out/tenets" "$HERE/out/rationale" "$MAT/" ;;
  triage) cp -R "$HERE/out/triage.md" "$HERE/out/steps" "$HERE/out/tenets" "$HERE/out/rationale" "$MAT/" ;;
esac
TOKEN="$(security find-generic-password -a "${USER:-$(id -un)}" -s bjornstack-evals -w 2>/dev/null)" || TOKEN=""
[ -n "$TOKEN" ] || { echo "no token in the Keychain for service bjornstack-evals" >&2; exit 1; }
mkdir -p "$OUT"
$PY "$HERE/compose.py" "$HERE" "$APPR" "$CASE" "$MAT" > "$OUT/prompt.txt"
cd "$WORK"
env -u ANTHROPIC_API_KEY "CLAUDE_CODE_OAUTH_TOKEN=$TOKEN" claude -p --model "$MODEL" \
  --restricted --strict-mcp-config --no-session-persistence \
  --tools "Read" --allowedTools "Read(/$MAT/**)" --add-dir "$MAT" \
  --output-format stream-json --verbose \
  < "$OUT/prompt.txt" > "$OUT/transcript.jsonl" 2> "$OUT/stderr.log"
$PY "$HERE/summarize.py" "$OUT" "$MAT"
