#!/usr/bin/env bash
# Run bjornstack:story-definition once on the briefkasten spec.
#
# Usage: run.sh <run-name> [--owner-away] [--arm <arm>] [--prompt <file> [--stand-in <file>] [--seed <dir>]]
#   --owner-away   append "The owner is away for this session"
#   --arm          config dir under tmp/evals/config/ (default bjornstack-arm);
#                  a plain name of letters, digits, '.', '_' and '-', not
#                  starting with '-'; ignored with --prompt
#   --prompt       run any first prompt as claude -p --restricted --plugin-dir
#                  <frozen copy> on the normal config, in <eval home>/live/<run
#                  name>. The file's text is sent as
#                  `/bjornstack:story-definition <text>`, or as written when
#                  it starts with /bjornstack:
#   --stand-in     with --prompt: a second claude -p answers each question
#                  as the owner, from this file's instruction, until DONE or 20
#                  The --prompt and --stand-in files must resolve (pwd -P)
#                  under the repo's evals/story-definition/ and have one hard
#                  link; anything else is refused with exit 2. Each file is
#                  read once, through its resolved path, right after that check. Every claude call runs with
#                  --strict-mcp-config, and stand-in calls with
#                  --no-session-persistence. The temp working directories
#                  are removed when run.sh ends.
#   --seed         with --prompt: before the first claude call, make the run
#                  folder a git repo on main with an embedded bd database
#                  (prefix ev) holding <dir>/beads.jsonl, and commit
#                  <dir>/repo/ in it. Session calls also get the Bash and Agent
#                  tools, may run bd, and get BEADS_DIR of that database. <dir>
#                  must resolve under evals/story-definition/ and pass
#                  check_seed (inputs.sh), else exit 2. Needs bd on PATH.
#                  The session is unattended and must not reach outside its
#                  run folder, so its bd is a guard (bd-guard.sh), first on
#                  its PATH (also through CLAUDE_ENV_FILE, over a profile's
#                  PATH): it runs the commands and flags it lists on the run
#                  folder's database, none of them naming a file, directory,
#                  database or repo, and refuses the rest, and every command
#                  while .beads/hooks or .beads/redirect exists. The session's
#                  Write and Edit are denied on .beads/.
# BEADS_* and git's local environment variables of the caller are unset.
# Output: tmp/evals/runs/<run-name>/ with transcript.jsonl, stderr.log,
#         prompt.txt, model.txt, workdir/ and workdir-path.txt, and
#         standin.jsonl with --stand-in and plugin-commit.txt (a copy of
#         config/sources/bjornstack.commit) with --prompt.
# Needs setup.sh first, and `claude auth login` for the arm without --prompt.
# With --prompt, claude runs on the machine's own login (ANTHROPIC_API_KEY and
# CLAUDE_CODE_OAUTH_TOKEN are removed from run.sh's claude calls), and
# <eval home>/live (the eval home is $BJORNSTACK_EVALS_HOME, default
# ~/workspace/bjornstack-evals) must exist and be trusted by claude, or run.sh
# exits 1 naming it.
# Working directory: with --prompt, the new directory <eval home>/live/<run
# name> (exit 1 if it exists; removed when run.sh ends); an arm run uses an
# empty temp directory outside any repo.
set -euo pipefail

# The caller's database and repository must not reach any git or bd call.
unset $(git rev-parse --local-env-vars) ${!BEADS_@}

USAGE="usage: run.sh <run-name> [--owner-away] [--arm <arm>] [--prompt <file> [--stand-in <file>] [--seed <dir>]]"
NAME="${1:?$USAGE}"
shift
AWAY=0
ARM=bjornstack-arm
PROMPT_FILE=
STAND_IN_FILE=
SEED_DIR=
while [ $# -gt 0 ]; do
  case "$1" in
    --owner-away) AWAY=1 ;;
    --arm) ARM="${2:?--arm needs a value}"; shift ;;
    --prompt) PROMPT_FILE="${2:?--prompt needs a file}"; shift ;;
    --stand-in) STAND_IN_FILE="${2:?--stand-in needs a file}"; shift ;;
    --seed) SEED_DIR="${2:?--seed needs a directory}"; shift ;;
    *) echo "unknown argument: $1" >&2; exit 2 ;;
  esac
  shift
done
if [ -n "$STAND_IN_FILE" ] && { [ -z "$PROMPT_FILE" ] || [ "$AWAY" = 1 ]; }; then
  echo "$USAGE" >&2
  echo "--stand-in needs --prompt and cannot go with --owner-away" >&2
  exit 2
fi
if [ -n "$SEED_DIR" ] && [ -z "$PROMPT_FILE" ]; then
  echo "$USAGE" >&2
  echo "--seed needs --prompt" >&2
  exit 2
fi

HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(git -C "$HERE" rev-parse --show-toplevel)"
source "$HERE/inputs.sh"

# --arm is a plain name: it becomes a path under config/. --prompt and
# --stand-in files and the --seed directory must resolve under
# evals/story-definition/.
check_arm "$ARM"
ALLOWED="$(cd -P "$REPO" && pwd -P)/evals/story-definition/"
PROMPT_TEXT=
STAND_IN_TEXT=
if [ -n "$PROMPT_FILE" ]; then
  PROMPT_PATH="$(check_under --prompt "$PROMPT_FILE" "$ALLOWED")" || exit $?
  PROMPT_TEXT="$(cat "$PROMPT_PATH" 2>/dev/null)" || { echo "cannot read $PROMPT_FILE" >&2; exit 1; }
fi
if [ -n "$STAND_IN_FILE" ]; then
  STAND_IN_PATH="$(check_under --stand-in "$STAND_IN_FILE" "$ALLOWED")" || exit $?
  STAND_IN_TEXT="$(cat "$STAND_IN_PATH" 2>/dev/null)" || { echo "cannot read $STAND_IN_FILE" >&2; exit 1; }
fi

SEED_PATH=
if [ -n "$SEED_DIR" ]; then
  SEED_PATH="$(check_seed "$SEED_DIR" "$ALLOWED")" || exit $?
fi

E="${EVALS_DIR:-$REPO/tmp/evals}"
OUT="$E/runs/$NAME"
[ ! -e "$OUT" ] || { echo "$OUT exists; pick a new run name" >&2; exit 1; }

# WORK is set only once the run has made its directory, so the trap never
# removes one the run did not make.
WORK=
STAND_WORK=
GUARD_DIR=
trap 'rm -rf ${WORK:+"$WORK"} ${STAND_WORK:+"$STAND_WORK"} ${GUARD_DIR:+"$GUARD_DIR"}' EXIT

if [ -n "$PROMPT_FILE" ]; then
  # Any first prompt: claude -p --restricted on the owner's normal config,
  # loading only the frozen bjornstack plugin. Unattended runs use the
  # machine's own claude login, never an API key or a token from the caller.
  COPY="$E/config/sources/bjornstack"
  FROZEN="$COPY/plugin"
  # Claude Code asks whether to trust a new working directory, and a dialog
  # nobody answers stops the run: the owner trusts live once.
  LIVE_HOME="${BJORNSTACK_EVALS_HOME:-$HOME/workspace/bjornstack-evals}/live"
  live_trusted "$LIVE_HOME" || {
    echo "run.sh: Claude Code does not trust $LIVE_HOME, so the session would stop at the trust dialog. Run script/bootstrap, which creates and trusts it, then run again." >&2
    exit 1
  }
  COMMIT_FILE="$E/config/sources/bjornstack.commit"
  [ -r "$COMMIT_FILE" ] || { echo "no $COMMIT_FILE; run freeze.sh or setup.sh first" >&2; exit 1; }
  [ -d "$FROZEN" ] || { echo "no frozen plugin at $FROZEN; run setup.sh first" >&2; exit 1; }
  mkdir "$LIVE_HOME/$NAME" || { echo "cannot make $LIVE_HOME/$NAME; pick a new run name" >&2; exit 1; }
  MADE="$LIVE_HOME/$NAME"
  # The run folder must sit directly under live/, or the session would load
  # another folder's rules and write there.
  if [ "$(dirname "$(cd -P "$MADE" && pwd -P)")" != "$(cd -P "$LIVE_HOME" && pwd -P)" ]; then
    rmdir "$MADE"
    echo "run.sh: $MADE is not directly under $LIVE_HOME; pick a plain run name" >&2
    exit 1
  fi
  WORK="$MADE"
  mkdir -p "$OUT"
  cp "$COMMIT_FILE" "$OUT/plugin-commit.txt"
  cd "$WORK"

  # seed_run_folder <seed dir>: make the current directory a git repo and a bd
  # database holding the seed. repo/ is copied after bd init, so the seed's
  # files win over bd's, and is added with -f, so no ignore rule drops one.
  seed_run_folder() {
    local -x BEADS_DIR="$PWD/.beads"
    git init -q -b main
    bd init --non-interactive --skip-agents --skip-hooks --prefix ev > /dev/null
    bd import "$1/beads.jsonl" > /dev/null
    if [ -d "$1/repo" ]; then
      cp -R "$1/repo/." .
      git --work-tree="$1/repo" add -f -- .
    fi
    git add -A
    git -c user.name=eval -c user.email=eval@example.com -c commit.gpgsign=false -c core.hooksPath=/dev/null \
      commit -q --allow-empty -m "Seed the run folder"
  }
  # make_bd_guard <dir>: write <dir>/bd, which runs bd-guard.sh with the real
  # bd and the run folder written into it, so the session's environment can
  # change neither.
  make_bd_guard() {
    local real_bd
    real_bd="$(command -v bd)"
    printf '#!/usr/bin/env bash\nexec bash %q %q %q "$@"\n' "$HERE/bd-guard.sh" "$real_bd" "$WORK" > "$1/bd"
    chmod +x "$1/bd"
    # Claude Code sources CLAUDE_ENV_FILE before each Bash command, after its
    # profile snapshot, which may have put the real bd first on PATH.
    printf 'export PATH=%q:"$PATH"\n' "$1" > "$1/env"
  }
  TOOLS="Read,Write,Edit"
  TOOL_RULES="Read(/$COPY/**)"
  DENY_RULES="Write(/$COPY/**),Edit(/$COPY/**),Write(./.claude/**),Edit(./.claude/**)"
  if [ -n "$SEED_PATH" ]; then
    seed_run_folder "$SEED_PATH"
    GUARD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/story-eval-bd.XXXXXX")"
    make_bd_guard "$GUARD_DIR"
    TOOLS="$TOOLS,Bash,Agent"
    TOOL_RULES="$TOOL_RULES,Bash(bd:*),Agent"
    DENY_RULES="$DENY_RULES,Write(./.beads/**),Edit(./.beads/**)"
  fi

  case "$PROMPT_TEXT" in
    /bjornstack:*) PROMPT="$PROMPT_TEXT" ;;
    *) PROMPT="/bjornstack:story-definition $PROMPT_TEXT" ;;
  esac
  if [ "$AWAY" = 1 ]; then
    PROMPT="$PROMPT

The owner is away for this session"
  fi
  printf '%s\n' "$PROMPT" > "$OUT/prompt.txt"

  # Read on the whole frozen copy, not only plugin/: plugin/ links to the
  # copy's strategies/ and tenets/ (a rule's // prefix marks an absolute
  # path). The copy is added as a working directory because --restricted
  # confines file tools to them; Write and Edit are denied there, so
  # they stay in the working directory. Only plugin/ is loaded as the plugin.
  # No API key or token from the caller reaches a call: the machine's own
  # login is used.
  claude_login() { env -u ANTHROPIC_API_KEY -u CLAUDE_CODE_OAUTH_TOKEN claude "$@"; }
  # session first <prompt> | session resume <session id> <answer>. An answer
  # comes last, after "--", so it is never read as an option.
  session() {
    local BEFORE=() AFTER=()
    if [ -n "$SEED_PATH" ]; then
      local -x BEADS_DIR="$WORK/.beads" PATH="$GUARD_DIR:$PATH" CLAUDE_ENV_FILE="$GUARD_DIR/env"
    fi
    case "$1" in
      first) BEFORE=("$2") ;;
      resume) BEFORE=(--resume "$2"); AFTER=(-- "$3") ;;
    esac
    claude_login -p "${BEFORE[@]}" --restricted --plugin-dir "$FROZEN" --strict-mcp-config \
      --tools "$TOOLS" --permission-mode acceptEdits \
      --allowedTools "$TOOL_RULES" \
      --add-dir "$COPY" \
      --disallowedTools "$DENY_RULES" \
      --output-format stream-json --verbose ${AFTER[@]+"${AFTER[@]}"}
  }
  # The session's last turn: the text of the final result event.
  last_text() { jq -rs '[.[] | select(.type=="result")] | last | .result // ""' "$1"; }

  TURN="$OUT/turn.tmp"
  session first "$PROMPT" > "$TURN" 2>> "$OUT/stderr.log"
  cat "$TURN" > "$OUT/transcript.jsonl"

  # Only builtins and the frozen plugin may be loaded. An entry is an object
  # that is either the frozen bjornstack@inline plugin (by source and path) or
  # a builtin (path "builtin", source ending "@builtin").
  if ! jq -e --arg frozen "$FROZEN" 'select(.type=="system" and .subtype=="init")
      | [.plugins[]
         | select((type=="object"
             and ((.source == "bjornstack@inline" and .path == $frozen)
               or (.path == "builtin" and ((.source // "") | type=="string" and endswith("@builtin"))))) | not)]
        | length == 0' \
      "$OUT/transcript.jsonl" > /dev/null; then
    echo "init event lists a plugin besides bjornstack@inline and builtins" >&2
    exit 1
  fi

  if [ -n "$STAND_IN_FILE" ]; then
    : > "$OUT/standin.jsonl"
    STAND_WORK="$(mktemp -d "${TMPDIR:-/tmp}/story-eval-standin.XXXXXX")"
    SID="$(jq -rs '[.[] | select(.type=="result")] | last | .session_id' "$TURN")"
    ANSWERS=0
    while [ "$ANSWERS" -lt 20 ]; do
      ASK="$STAND_IN_TEXT

You answer a Claude session's questions as the owner. Reply with only your
answer. If the session's last turn asks the owner nothing, reply with the
single word DONE.

The prompt the session started from:
$PROMPT_TEXT

The session's last turn:
$(last_text "$TURN")"
      # The stand-in sees only the above: no tools, its own empty directory,
      # not the session's (which holds what the session wrote).
      (cd "$STAND_WORK" && claude_login -p "$ASK" --restricted --strict-mcp-config --no-session-persistence --tools "" \
        --output-format stream-json --verbose) \
        > "$OUT/standin.turn" 2>> "$OUT/stderr.log"
      cat "$OUT/standin.turn" >> "$OUT/standin.jsonl"
      ANSWER="$(last_text "$OUT/standin.turn")"
      [ "$(printf '%s' "$ANSWER" | tr -d '[:space:]')" != DONE ] || break
      ANSWERS=$((ANSWERS + 1))
      session resume "$SID" "$ANSWER" > "$TURN" 2>> "$OUT/stderr.log"
      cat "$TURN" >> "$OUT/transcript.jsonl"
    done
    rm -f "$OUT/standin.turn"
  fi
  rm -f "$TURN"
else
  # Empty working directory outside any repo, so no CLAUDE.md or beads load.
  WORK="$(mktemp -d "${TMPDIR:-/tmp}/story-eval.XXXXXX")"
  mkdir -p "$OUT"
  export CLAUDE_CONFIG_DIR="$E/config/$ARM"
  cd "$WORK"

  PROMPT="/bjornstack:story-definition $(cat "$E/specs/briefkasten.md")"
  if [ "$AWAY" = 1 ]; then
    PROMPT="$PROMPT

The owner is away for this session"
  fi
  printf '%s\n' "$PROMPT" > "$OUT/prompt.txt"

  # Read is allowed on the frozen plugin copies only; Bash stays denied.
  claude -p "$PROMPT" --strict-mcp-config \
    --output-format stream-json --verbose \
    --permission-mode acceptEdits \
    --allowedTools "Read($E/config/sources/**)" \
    > "$OUT/transcript.jsonl" 2> "$OUT/stderr.log"
fi

# The model the CLI picked by default, from the init event.
jq -r 'select(.type=="system" and .subtype=="init") | .model' \
  "$OUT/transcript.jsonl" | head -n 1 > "$OUT/model.txt"

# Keep whatever the session wrote in its working directory.
cp -R "$WORK" "$OUT/workdir"
echo "$WORK" > "$OUT/workdir-path.txt"
