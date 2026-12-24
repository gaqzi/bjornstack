#!/usr/bin/env bash
# Start run.sh in a new rex tab and wait for it. The one way an agent
# session starts a harness run: it runs only run.sh, freeze.sh and replay.sh.
#
# Usage: rex-run.sh <run-name> [run.sh options]   (the arguments of run.sh)
#        rex-run.sh --freeze <commit>
#        rex-run.sh --replay <run-name> <transcript>
# Opens a tab named bjornstack-evals in the rex session $REX_SESSION, runs run.sh there from the
# eval home with exactly these arguments and EVALS_DIR set to the eval home,
# and waits until it ends.
# The eval home is ~/workspace/bjornstack-evals, or $BJORNSTACK_EVALS_HOME. It
# holds every run's output; the owner makes it, nothing here creates it, and a
# caller's EVALS_DIR is ignored.
# Prints the run directory (<eval home>/runs/<run-name>) and
# exits with run.sh's exit status. After a successful --replay, when
# $RUN_DIR/unsettled.txt exists, its content follows the run directory line. The tab closes when run.sh ends. When
# run.sh fails, rex-run.sh first prints the tab's last 20 lines of output
# and the status message to stderr. Nothing else is saved: this script
# writes no file of its own, and the run directory holds what the run needs.
# If rex names no window, the tab is left open and a message says so.
# run.sh's options are checked before rex is called, with exit 2: --arm a plain
# name (letters, digits, '.', '_' and '-', not starting with '-'), and --prompt
# and --stand-in files that resolve (pwd -P) under the repo's evals/story-definition/,
# and a --seed directory that check_seed in inputs.sh accepts.
# --replay accepts only a transcript that, once resolved, is exactly
# <eval home>/runs/<plain name>/transcript.jsonl or
# ~/.claude/projects/<slug>/<uuid>.jsonl (uuid: 8-4-4-4-12 hex digits);
# anything else is refused with exit 2. --prompt and --stand-in files with
# more than one hard link are refused too.
# --freeze <commit> runs freeze.sh the same way instead, in the harness
# directory, with the full id of a commit of the repo holding this script
# (anything else is refused with exit 2 before rex is called), and prints
# that id when it succeeds. freeze.sh replaces the frozen plugin a --prompt
# run loads; run it before a run of new plugin text.
set -euo pipefail

USAGE="usage: rex-run.sh <run-name> [run.sh options]"
FREEZE_USAGE="usage: rex-run.sh --freeze <commit>"
HERE="$(cd "$(dirname "$0")" && pwd)"
FREEZING=0
REPLAYING=0
REPLAY_USAGE="usage: rex-run.sh --replay <run-name> <transcript>"
if [ "${1:-}" = "--replay" ]; then
  REPLAYING=1
  shift
  # Two arguments: a plain run name, then a readable transcript with an owner message.
  [ $# -eq 2 ] || { echo "$REPLAY_USAGE" >&2; echo "refused: --replay takes a run name and a transcript" >&2; exit 2; }
  case "$1" in
    "" | -* | */* | *[!A-Za-z0-9._-]*) echo "$REPLAY_USAGE" >&2; echo "refused: run name '$1' is not a plain name" >&2; exit 2 ;;
  esac
  [ -f "$2" ] && [ -r "$2" ] || { echo "$REPLAY_USAGE" >&2; echo "refused: transcript '$2' is not a readable file" >&2; exit 2; }
  jq -s -e "include \"replay\" {search: \"$HERE\"}; owner_messages | length > 0" "$2" > /dev/null 2>&1 \
    || { echo "$REPLAY_USAGE" >&2; echo "refused: transcript '$2' holds no owner message" >&2; exit 2; }
  case "$2" in
    /*) TRANSCRIPT="$2" ;;
    *) TRANSCRIPT="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")" ;;
  esac
  set -- "$1" "$TRANSCRIPT"
elif [ "${1:-}" = "--freeze" ]; then
  FREEZING=1
  shift
  # One argument that names a commit of this repo; "-x" or a tree or blob is not one.
  COMMIT=
  if [ $# -eq 1 ]; then
    case "$1" in
      -*) ;;
      *) COMMIT="$(git -C "$HERE" rev-parse --verify --quiet "$1^{commit}")" || COMMIT= ;;
    esac
  fi
  [ -n "$COMMIT" ] || { echo "$FREEZE_USAGE" >&2; echo "refused: --freeze takes one commit of the repo holding rex-run.sh" >&2; exit 2; }
  set -- freeze "$COMMIT"
fi
# The first word is run.sh's run name, never a command or a path.
case "${1:-}" in
  "" | -* | */* | *[!A-Za-z0-9._-]*) echo "$USAGE" >&2; echo "refused: rex-run.sh runs only run.sh, freeze.sh and replay.sh" >&2; exit 2 ;;
esac

source "$HERE/inputs.sh"

# run.sh's options: refuse what run.sh would refuse, before rex is called.
if [ "$FREEZING" = 0 ] && [ "$REPLAYING" = 0 ]; then
  ALLOWED_SD="$(cd -P "$(git -C "$HERE" rev-parse --show-toplevel)" && pwd -P)/evals/story-definition/"
  shift_args=("${@:2}")   # the run name comes first
  i=0
  while [ "$i" -lt "${#shift_args[@]}" ]; do
    OPT="${shift_args[$i]}"
    VAL="${shift_args[$((i + 1))]:-}"
    case "$OPT" in
      --arm)
        check_arm "$VAL"
        i=$((i + 1)) ;;
      --prompt | --stand-in)
        check_under "$OPT" "$VAL" "$ALLOWED_SD" > /dev/null
        i=$((i + 1)) ;;
      --seed)
        check_seed "$VAL" "$ALLOWED_SD" > /dev/null
        i=$((i + 1)) ;;
    esac
    i=$((i + 1))
  done
fi
: "${REX_SESSION:?REX_SESSION is not set}"

E="${BJORNSTACK_EVALS_HOME:-$HOME/workspace/bjornstack-evals}"
[ -d "$E" ] || { echo "eval home $E does not exist; the owner makes it (see the harness README)" >&2; exit 1; }
NAME="$1"
if [ "$REPLAYING" = 1 ]; then
  RESOLVED="$(resolve_file "$2")" || RESOLVED=
  EVAL_RUNS="$(cd -P "$E" && pwd -P)/runs/"
  CLAUDE_PROJECTS="$(cd -P "$HOME/.claude/projects" 2>/dev/null && pwd -P || echo /nonexistent)/"
  UUID='[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}'
  REL=
  case "$RESOLVED" in
    "$EVAL_RUNS"*) REL="${RESOLVED#"$EVAL_RUNS"}"
      [[ "$REL" =~ ^[A-Za-z0-9._-]+/transcript\.jsonl$ ]] || REL= ;;
    "$CLAUDE_PROJECTS"*) REL="${RESOLVED#"$CLAUDE_PROJECTS"}"
      [[ "$REL" =~ ^[A-Za-z0-9._-]+/$UUID\.jsonl$ ]] || REL= ;;
  esac
  case "$REL" in
    ?*) ;;
    *) echo "$REPLAY_USAGE" >&2; echo "refused: transcript '$2' is not under $EVAL_RUNS or ~/.claude/projects/" >&2; exit 2 ;;
  esac
fi
if [ "$REPLAYING" = 1 ] && { [ -e "$E/runs/$NAME" ] || [ -e "$E/live/$NAME" ]; }; then
  echo "$REPLAY_USAGE" >&2
  echo "refused: run name '$NAME' already exists under $E/runs or $E/live" >&2
  exit 2
fi

# The command is fixed. --shell=none starts it directly, so rex joins no
# words for a shell to read; each argument stays one word. EVALS_DIR travels
# with the command, set to the eval home. PATH and HOME travel too: a
# tab started directly has no login shell to supply them, and claude finds the
# normal config through HOME. The tab does not take focus.
RUN_DIR="$E/runs/$NAME"
REPLAY_ENV=()
if [ "$FREEZING" = 1 ]; then
  SCRIPT="$HERE/freeze.sh"; TAB_DIR="$HERE"; shift   # freeze.sh takes the commit id only
elif [ "$REPLAYING" = 1 ]; then
  SCRIPT="$HERE/replay.sh"; TAB_DIR="$E"; REPLAY_ENV=("REX_SESSION=$REX_SESSION")
else
  SCRIPT="$HERE/run.sh"; TAB_DIR="$E"
fi
if ! CREATED="$(rex window new bjornstack-evals --keep-open --json --focus=false --shell=none -s "$REX_SESSION" -c "$TAB_DIR" -- \
    env "EVALS_DIR=$E" "PATH=$PATH" "HOME=$HOME" ${REPLAY_ENV[@]+"${REPLAY_ENV[@]}"} "$SCRIPT" "$@")"; then
  echo "rex window new failed; no tab was started" >&2
  exit 1
fi
BLOCK="$(printf '%s' "$CREATED" | jq -r '.block_ids[0] // empty' | head -n 1)"
[ -n "$BLOCK" ] || { echo "rex window new failed; it named no block" >&2; exit 1; }
WINDOW="$(printf '%s' "$CREATED" | jq -r '.window_id // empty' | head -n 1)"

# Wait for run.sh with no time limit: a run takes minutes, and rex wait
# gives the child's exit status even though the tab stays open.
set +e
rex wait -s "$REX_SESSION" "$BLOCK"
STATUS=$?
set -e

if [ "$STATUS" -ne 0 ]; then
  RAN="$(basename "$SCRIPT")"
  rex capture -s "$REX_SESSION" -b "$BLOCK" --trim | tail -n 20 >&2 || true
  if [ "$STATUS" -eq 1 ]; then
    echo "$RAN exited 1 (or rex could not tell: rex wait gives 1 then)" >&2
  else
    echo "$RAN exited $STATUS" >&2
  fi
fi

# rex resolves a target by ID suffix, so an empty target must never reach it.
if [ -z "$WINDOW" ]; then
  echo "could not close the tab bjornstack-evals: rex named no window" >&2
else
  rex window close -s "$REX_SESSION" "$WINDOW" \
    || echo "could not close the tab bjornstack-evals ($WINDOW)" >&2
fi

[ "$STATUS" -eq 0 ] || exit "$STATUS"
if [ "$FREEZING" = 1 ]; then echo "$COMMIT"; else echo "$RUN_DIR"; fi
if [ "$REPLAYING" = 1 ] && [ -f "$RUN_DIR/unsettled.txt" ]; then cat "$RUN_DIR/unsettled.txt"; fi
