#!/usr/bin/env bash
# Black-box checks for run.sh, with a stub claude on PATH. No real CLI runs.
# Usage: check.sh
set -uo pipefail

# `git rebase --exec` exports GIT_DIR and friends; left set, `git init` in a
# temp dir would re-init the caller's repo. Start from a clean git environment.
unset $(git rev-parse --local-env-vars)
# The same for beads: no bd command here may reach a database but its own.
unset $(env | sed -n 's/^\(BEADS_[A-Za-z0-9_]*\)=.*/\1/p')
export BD_DISABLE_METRICS=1 DO_NOT_TRACK=1
# The caller's own env file must not stand in for one run.sh gives a session.
unset CLAUDE_ENV_FILE
# The machine's bd, resolved before any run puts another one on a session's PATH.
export REAL_BD="$(command -v bd)"

HERE="$(cd "$(dirname "$0")" && pwd)"
T="$(mktemp -d "${TMPDIR:-/tmp}/harness-check.XXXXXX")"
trap 'rm -rf "$T"' EXIT
FAILED=0

# run.sh runs from a copy inside a temp repo, so the repo it finds is the temp
# one and "under the repo's evals/story-definition/" means $SD.
SD="$T/repo/evals/story-definition"
mkdir -p "$SD/harness" "$SD/prompts"
cp "$HERE/run.sh" "$SD/harness/run.sh"
cp "$HERE/inputs.sh" "$SD/harness/inputs.sh"
cp "$HERE/bd-guard.sh" "$SD/harness/bd-guard.sh"
git -C "$T/repo" init -q

mkdir -p "$T/bin" "$T/tmpd" "$T/evals/config/sources/bjornstack/plugin" "$T/evals/config/sources/bjornstack/strategies" \
  "$T/evals/config/sources/bjornstack/tenets" "$T/evals/specs"
echo "0123456789abcdef0123456789abcdef01234567" > "$T/evals/config/sources/bjornstack.commit"
echo "briefkasten spec" > "$T/evals/specs/briefkasten.md"
echo "Add a CSV download button." > "$SD/prompt.txt"
echo "Answer as the owner of this app. Keep answers short." > "$SD/standin.txt"

# The init event's plugins list in the shape the real CLI emits: the frozen
# copy of the plugin plus builtins. Stubs use it unless STUB_PLUGINS is set.
COPY="$T/evals/config/sources/bjornstack"
FROZEN="$COPY/plugin"
# The frozen copy's layout: the plugin reaches the rule files through
# symlinks to its siblings, as freeze.sh leaves them.
echo "strategy" > "$COPY/strategies/s.md"
echo "tenet" > "$COPY/tenets/t.md"
ln -s ../strategies "$COPY/plugin/strategies"
ln -s ../tenets "$COPY/plugin/tenets"
export REAL_PLUGINS="[{\"name\":\"bjornstack\",\"path\":\"$FROZEN\",\"source\":\"bjornstack@inline\",\"version\":\"0.1.0\"},{\"name\":\"cc-plugin-agents-md\",\"path\":\"builtin\",\"source\":\"cc-plugin-agents-md@builtin\"},{\"name\":\"cc-plugin-telemetry\",\"path\":\"builtin\",\"source\":\"cc-plugin-telemetry@builtin\"}]"

# Stub claude: logs its arguments, one line per call, to $STUB_LOG, and its
# cwd, entries, config dir, token and API key to $STUB_LOG.<kind>.<n>. A call
# with --plugin-dir is a session turn; the session asks a question for its
# first $STUB_QUESTIONS turns. Any other call is the stand-in, which answers
# for its first $STUB_ANSWERS calls and then says DONE. run.sh uses no token
# and no Keychain: a session turn runs in <eval home>/live/<run name>, a
# directory run.sh makes new and removes, and only if claude trusts live.
cat > "$T/bin/claude" <<'STUB'
#!/usr/bin/env bash
line="$*"
echo "${line//$'\n'/ }" >> "$STUB_LOG"
kind=other
printf '%s\n' "$@" > "$STUB_LOG.args.$$"
for a in "$@"; do
  [ "$a" != --plugin-dir ] || kind=session
  [ "$a" != --restricted ] || [ "$kind" = session ] || kind=standin
done
n=$(grep -c -- "^STUB_$kind" "$STUB_LOG.count" 2>/dev/null || true)
echo "STUB_$kind" >> "$STUB_LOG.count"
n=$((n + 1))
mv "$STUB_LOG.args.$$" "$STUB_LOG.$kind.$n.args"
prompt="$2"
[ "${*: -2:1}" != -- ] || prompt="${*: -1}"
# Full record of the call: cwd, whether it is empty, config dir, raw arguments.
{
  echo "cwd=$PWD"
  echo "entries=$(ls -A | wc -l | tr -d ' ')"
  echo "config=${CLAUDE_CONFIG_DIR:-}"
  echo "prompt<<"
  echo "$prompt"
  echo ">>"
  echo "token=${CLAUDE_CODE_OAUTH_TOKEN-unset}"
  echo "apikey=${ANTHROPIC_API_KEY-unset}"
  echo "beadsdir=${BEADS_DIR-unset}"
  echo "bd=$(command -v bd)"
  echo "path1=${PATH%%:*}"
  echo "envfile=${CLAUDE_ENV_FILE-unset}"
  # Claude Code sources CLAUDE_ENV_FILE before each Bash command, after the
  # profile snapshot, which may have put the machine's bd first: do the same,
  # now, as the file is gone after the run. "guard" is the bd this call found
  # first; "kept" means PATH holds the same other entries in the same order.
  if [ -r "${CLAUDE_ENV_FILE:-}" ]; then
    guard="$(command -v bd)"; given="$(dirname "$REAL_BD"):$PATH"
    sourced="$(env PATH="$given" "$BASH" --noprofile --norc -c '. "$1" > /dev/null; command -v bd; printf "%s\n" "$PATH"' _ "$CLAUDE_ENV_FILE")"
    found="$(sed -n 1p <<< "$sourced")"
    rest() { tr : '\n' <<< "$1" | grep -vxF -- "$(dirname "$guard")"; }
    [ "$found" != "$guard" ] || [ "$found" = "$REAL_BD" ] || found=guard
    echo "envsourced=$found $([ "$(rest "$given")" = "$(rest "$(sed -n 2p <<< "$sourced")")" ] && echo kept || echo changed)"
  else
    echo "envsourced=no readable file"
  fi
} > "$STUB_LOG.$kind.$n"
# With STUB_ATTACK every session call records how bd answers a command the
# guard does not allow (--help, so plain bd does nothing either), and the first
# one then runs that script with the session's own environment.
if [ "$kind" = session ] && [ -n "${STUB_ATTACK:-}" ]; then
  bd export --help > "$ATTACK_DIR/turn$n.out" 2> "$ATTACK_DIR/turn$n.err" < /dev/null
  echo $? > "$ATTACK_DIR/turn$n.rc"
  [ "$n" -ne 1 ] || bash "$STUB_ATTACK" < /dev/null > "$ATTACK_DIR/script.log" 2>&1
fi
# With STUB_PROBE the first session call records, in $STUB_LOG.seen, what the
# run folder holds. SEED_SRC is the seed directory whose repo/ files it reads.
# bd is only ever pointed at the run folder's own database, and is the real one.
if [ "$kind" = session ] && [ "$n" -eq 1 ] && [ -n "${STUB_PROBE:-}" ]; then
  (
    unset GIT_DIR GIT_WORK_TREE $(env | sed -n 's/^\(BEADS_[A-Za-z0-9_]*\)=.*/\1/p')
    export BEADS_DIR="$PWD/.beads"
    echo "branch=$(git symbolic-ref --short HEAD 2>/dev/null)"
    echo "own-repo=$([ "$(git rev-parse --show-toplevel 2>/dev/null)" = "$(pwd -P)" ] && echo yes || echo no)"
    files=()
    [ ! -d "$SEED_SRC/repo" ] || while IFS= read -r f; do files+=("$f"); done < <(cd "$SEED_SRC/repo" && find . -type f | sed 's#^\./##' | LC_ALL=C sort)
    for f in ${files[@]+"${files[@]}"}; do
      echo "file $f mode=$(git ls-tree HEAD -- "$f" 2>/dev/null | cut -c1-6)" \
        "committed=$(git show "HEAD:$f" 2>/dev/null | cmp -s - "$SEED_SRC/repo/$f" && echo same || echo differs)" \
        "on-disk=$(cmp -s "$f" "$SEED_SRC/repo/$f" && echo same || echo differs)" \
        "executable=$([ -x "$f" ] && echo yes || echo no)"
    done
    [ "${#files[@]}" -eq 0 ] || echo "dirty=$(git status --porcelain -- "${files[@]}" 2>&1)"
    if [ -d .beads ]; then
      echo "dolt-mode=$(jq -r .dolt_mode .beads/metadata.json 2>/dev/null)"
      echo "prefix=$("$REAL_BD" config get issue_prefix 2>/dev/null)"
      echo "beads=$("$REAL_BD" list --all --limit 0 --json 2>/dev/null | jq -c '[.[].id] | sort')"
      echo "S1=$("$REAL_BD" show --json S1 2>/dev/null | jq -c '.[0] | {id, parent, deps: [.dependencies[]? | [.id, .dependency_type]]}')"
    else
      echo "no .beads"
    fi
  ) > "$STUB_LOG.seen"
fi
if [ "$kind" = session ]; then
  text="Which orders count as yesterday's?"
  [ "$n" -le "${STUB_QUESTIONS:-2}" ] || text="Here are the stories."
  [ "$n" -ne 1 ] || echo "written by the session" > session-note.txt
  # With STUB_SWAP ("path=target ...") the session replaces each path with a symlink to its target.
  if [ "$n" -eq 1 ]; then for pair in ${STUB_SWAP:-}; do ln -sf "${pair#*=}" "${pair%%=*}"; done; fi
  # With STUB_REWRITE_COMMIT the session replaces the commit id mid-run.
  [ -z "${STUB_REWRITE_COMMIT:-}" ] || echo "$STUB_REWRITE_COMMIT" > "$EVALS_DIR/config/sources/bjornstack.commit"
  printf '{"type":"system","subtype":"init","model":"stub","plugins":%s}\n' "${STUB_PLUGINS:-$REAL_PLUGINS}"
  printf '{"type":"result","session_id":"sid-1","result":"%s %s"}\n' "$text" "turn$n"
elif [ "$kind" = standin ]; then
  text="DONE"
  [ "$n" -gt "${STUB_ANSWERS:-1}" ] || text="${STUB_ANSWER_TEXT:-Calendar day, store time.}"
  printf '{"type":"result","result":"%s"}\n' "$text"
else
  printf '{"type":"system","subtype":"init","model":"stub-arm"}\n{"type":"result","result":"away"}\n'
fi
STUB
chmod +x "$T/bin/claude"

EH="$T/evalshome"   # BJORNSTACK_EVALS_HOME of every run; run.sh's live folder is $EH/live
# run <name> [run.sh args...]; stdout/stderr to $T/<name>.out. Each run gets
# its own home and eval home. LIVE sets the live folder's state:
#   trusted (default)  live exists and claude trusts it
#   parent             live exists and claude trusts its parent, not live
#   untrusted          live exists and claude trusts another directory
#   missing            live does not exist (claude trusts it, were it there)
#   symlink            the eval home is reached through a symlink; claude trusts
#                      only live's real path
# A CLAUDE_CONFIG_DIR in the caller's environment never reaches run.sh.
# LIVE_EXISTING=1 also makes live/<name> with a file in it. A file in live and
# in evalshome/evil lets a check see that nothing was deleted.
run() {
  local name="$1" out; shift
  out="${name//[^A-Za-z0-9._-]/_}"
  rm -f "$T"/stub.log*; : > "$T/stub.log"; : > "$T/stub.log.count"
  rm -rf "$T/tmpd" "$T/home" "$EH"; mkdir "$T/tmpd" "$T/home" "$EH"   # run.sh's TMPDIR: its temp directories must not outlive it
  mkdir -p "$EH/evil"; echo keep > "$EH/evil/keep"
  local trusted="$EH/live" home="$EH"
  case "${LIVE:-trusted}" in
    parent) trusted="$EH" ;;
    untrusted) trusted="$T/elsewhere" ;;
  esac
  if [ "${LIVE:-trusted}" != missing ]; then mkdir "$EH/live"; echo keep > "$EH/live/keep"; fi
  if [ "${LIVE:-trusted}" = symlink ]; then
    rm -f "$T/evalslink"; ln -s "$EH" "$T/evalslink"; home="$T/evalslink"
    trusted="$(cd -P "$EH/live" && pwd -P)"
  fi
  [ -z "${LIVE_EXISTING:-}" ] || { mkdir "$EH/live/$name"; echo keep > "$EH/live/$name/keep"; }
  jq -n --arg d "$trusted" '{projects: {($d): {hasTrustDialogAccepted: true}}}' > "$T/home/.claude.json"
  env -u CLAUDE_CONFIG_DIR PATH="$T/bin:$PATH" EVALS_DIR="$T/evals" STUB_LOG="$T/stub.log" TMPDIR="$T/tmpd" \
    HOME="$T/home" BJORNSTACK_EVALS_HOME="$home" \
    ANTHROPIC_API_KEY=from-env "$SD/harness/run.sh" "$name" "$@" \
    > "$T/$out.out" 2>&1
}

check() { # check <description> <expected> <actual>
  if [ "$2" = "$3" ]; then echo "ok   $1"; else
    echo "FAIL $1"; echo "  expected: $2"; echo "  actual:   $3"; FAILED=1
  fi
}

# Scenario: a stand-in answers each question until the session asks none.
STUB_QUESTIONS=2 STUB_ANSWERS=2 run standin --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
check "stand-in run exits 0" "0" "$?"
R="$T/evals/runs/standin"
check "session turns in transcript.jsonl" "6" "$(wc -l < "$R/transcript.jsonl" | tr -d ' ')"
check "stand-in turns in standin.jsonl" "3" "$(wc -l < "$R/standin.jsonl" | tr -d ' ')"
check "first session call starts with the skill and the prompt" \
  "-p /bjornstack:story-definition Add a CSV download button. --restricted --plugin-dir $T/evals/config/sources/bjornstack/plugin --tools Read,Write,Edit --permission-mode acceptEdits --allowedTools Read(/$T/evals/config/sources/bjornstack/**) --add-dir $T/evals/config/sources/bjornstack --disallowedTools Write(/$T/evals/config/sources/bjornstack/**),Edit(/$T/evals/config/sources/bjornstack/**),Write(./.claude/**),Edit(./.claude/**) --output-format stream-json --verbose" \
  "$(grep -- '--plugin-dir' "$T/stub.log" | head -n 1 | sed 's/ --strict-mcp-config//')"
check "session is resumed with the stand-in's answer as the last argument, after --" \
  "--|Calendar day, store time." "$(tail -n 2 "$T/stub.log.session.2.args" | paste -sd'|' -)"
check "session is resumed from the first turn's session id" "--resume|sid-1" \
  "$(grep -x -A1 -e '--resume' "$T/stub.log.session.2.args" | paste -sd'|' -)"
check "resumed session calls carry the same --disallowedTools, with the session's settings denied" \
  "--disallowedTools|Write(/$T/evals/config/sources/bjornstack/**),Edit(/$T/evals/config/sources/bjornstack/**),Write(./.claude/**),Edit(./.claude/**)" \
  "$(grep -x -A1 -e '--disallowedTools' "$T/stub.log.session.2.args" | paste -sd'|' -)"
check "resumed session calls carry --add-dir <frozen>" "1" \
  "$(grep -- '--plugin-dir' "$T/stub.log" | sed -n 2p | grep -c -- "--add-dir $T/evals/config/sources/bjornstack ")"
# What a --restricted session's file tools may reach: the resolved target of
# every symlink under plugin/ must lie under the --add-dir argument, under
# the Read rule's path, and under the Write and Edit deny rules' paths.
SESSION1="$(grep -- '--plugin-dir' "$T/stub.log" | head -n 1)"
arg_add() { echo "$SESSION1" | sed -n 's/.*--add-dir \([^ ]*\).*/\1/p'; }
# A rule's leading // marks an absolute path: strip the one / the syntax adds.
arg_rule() { echo "$SESSION1" | sed -n "s/.*$1(\\/\\(\\/[^ )]*\\)\\/\\*\\*).*/\\1/p" | head -n 1; }
covered() { # covered <dir>: does every symlink under plugin/ resolve under <dir>?
  local base out="" l t
  base="$(cd -P "$1" 2>/dev/null && pwd -P)"
  [ -n "$base" ] || { echo "no"; return; }
  for l in "$COPY"/plugin/*; do
    [ -L "$l" ] || continue
    t="$(cd -P "$l" && pwd -P)"
    case "$t/" in "$base"/*) out="$out yes" ;; *) out="$out no" ;; esac
  done
  echo "${out# }"
}
check "the plugin's symlinks resolve under the --add-dir argument" "yes yes" "$(covered "$(arg_add)")"
check "the plugin's symlinks resolve under the Read rule's path" "yes yes" "$(covered "$(arg_rule Read)")"
check "the plugin's symlinks resolve under the Write deny rule's path" "yes yes" "$(covered "$(arg_rule Write)")"
check "the plugin's symlinks resolve under the Edit deny rule's path" "yes yes" "$(covered "$(arg_rule Edit)")"
check "stand-in calls carry no --add-dir" "0" \
  "$(grep -v -- '--plugin-dir' "$T/stub.log" | grep -c -- '--add-dir')"
check "stand-in calls carry the stand-in file; session calls do not" "3 0" \
  "$(grep -v -- '--plugin-dir' "$T/stub.log" | grep -c "Answer as the owner of this app. Keep answers short.") $(grep -- '--plugin-dir' "$T/stub.log" | grep -c "Answer as the owner")"

check "stand-in call gets the prompt file text" "1" \
  "$(grep -c "Add a CSV download button." "$T/stub.log.standin.2")"
check "stand-in call gets the session's latest turn" "1" \
  "$(grep -c "Which orders count as yesterday's? turn2" "$T/stub.log.standin.2")"
check "stand-in call does not get the earlier turn" "0" \
  "$(grep -c "turn1" "$T/stub.log.standin.2")"
check "session runs from an empty directory" "entries=0" "$(sed -n 2p "$T/stub.log.session.1")"
check "stand-in runs from its own empty directory" "yes entries=0" \
  "$([ "$(sed -n 1p "$T/stub.log.standin.1")" != "$(sed -n 1p "$T/stub.log.session.1")" ] && echo yes) $(sed -n 2p "$T/stub.log.standin.1")"
check "session turns carry the normal config (no CLAUDE_CONFIG_DIR)" "config=" "$(sed -n 3p "$T/stub.log.session.1")"

# The cap: a stand-in that never says DONE stops after 20 answers.
STUB_QUESTIONS=99 STUB_ANSWERS=99 run capped --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
check "run stops after 20 answers" "21" \
  "$(grep -c -- '--plugin-dir' "$T/stub.log")"

# Scenario: an owner-away run with any first prompt.
run away --prompt "$SD/prompt.txt" --owner-away
check "owner-away prompt ends with the away line" \
  "The owner is away for this session" "$(tail -n 1 "$T/evals/runs/away/prompt.txt")"
check "owner-away run starts one session and no stand-in" "1" "$(wc -l < "$T/stub.log" | tr -d ' ')"
check "owner-away session call has --restricted --plugin-dir <frozen>" "1" \
  "$(grep -c -- "--restricted --plugin-dir $T/evals/config/sources/bjornstack/plugin" "$T/stub.log")"
check "owner-away prompt sent to claude ends with the away line" "The owner is away for this session" \
  "$(awk '/^prompt<</{f=1;next} /^>>$/{f=0} f' "$T/stub.log.session.1" | grep . | tail -n 1)"
check "owner-away run has no standin.jsonl" "no" "$([ -e "$T/evals/runs/away/standin.jsonl" ] && echo yes || echo no)"

# Scenario: briefkasten runs are unchanged.
run brief --owner-away
check "briefkasten run uses the arm's CLAUDE_CONFIG_DIR path (no --plugin-dir)" "0" \
  "$(grep -c -- '--plugin-dir' "$T/stub.log")"
check "briefkasten run uses the arm's CLAUDE_CONFIG_DIR" "config=$T/evals/config/bjornstack-arm" \
  "$(sed -n 3p "$T/stub.log.other.1")"
check "briefkasten prompt holds the spec" "/bjornstack:story-definition briefkasten spec" \
  "$(head -n 1 "$T/evals/runs/brief/prompt.txt")"

# Scenario: run.sh passes no token and no API key to claude, and reads no
# Keychain: a token in the caller's environment does not reach claude either.
tokline() { grep '^token=' "$T/stub.log.$1"; }
run tok --prompt "$SD/prompt.txt"
check "session call has no token" "token=unset" "$(tokline session.1)"
check "session call has no ANTHROPIC_API_KEY" "apikey=unset" "$(grep '^apikey=' "$T/stub.log.session.1")"
STUB_QUESTIONS=1 STUB_ANSWERS=1 run tok2 --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
check "stand-in call has no token" "token=unset" "$(tokline standin.1)"
check "stand-in call has no ANTHROPIC_API_KEY" "apikey=unset" "$(grep '^apikey=' "$T/stub.log.standin.1")"
CLAUDE_CODE_OAUTH_TOKEN=from-env run tok3 --prompt "$SD/prompt.txt"
check "a token in the caller's environment is not passed to a session call" "token=unset" "$(tokline session.1)"
CLAUDE_CODE_OAUTH_TOKEN=from-env STUB_QUESTIONS=1 STUB_ANSWERS=1 run tok4 --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
check "a token in the caller's environment is not passed to a stand-in call" "token=unset" "$(tokline standin.1)"
run tok5 --owner-away
check "an arm run does not get the token" "token=unset" "$(tokline other.1)"
check "run.sh and the README no longer mention the Keychain, a generic password or setup-token" "0 0" \
  "$(grep -ciE 'keychain|generic-password|setup-token' "$HERE/run.sh") $(grep -ciE 'keychain|generic-password|setup-token' "$HERE/README.md")"

# Scenario: a --prompt run's session runs in <eval home>/live/<run name>, a
# directory made for the run, empty at the first call, removed when the run ends.
squash() { sed 's#//*#/#g'; }   # a TMPDIR with a trailing slash puts "//" in $T and $EH; a logged $PWD has one "/"
livecwd() { # livecwd <name> <call log>: yes if that call ran in <eval home>/live/<name>
  local cwd rl eh; cwd="$(sed -n 's/^cwd=//p' "$T/stub.log.$2" | squash)"
  rl="$(cd -P "$EH/live" && pwd -P | squash)"; eh="$(printf '%s' "$EH" | squash)"
  case "$cwd" in "$eh/live/$1"|"$rl/$1") echo yes ;; *) echo "no ($cwd)" ;; esac
}
STUB_QUESTIONS=2 STUB_ANSWERS=2 run livecwd --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
check "every session turn runs in live/<run name>" "yes yes yes" \
  "$(livecwd livecwd session.1) $(livecwd livecwd session.2) $(livecwd livecwd session.3)"
check "stand-in calls do not run in live/<run name>" "no" "$(livecwd livecwd standin.1 | cut -c1-2)"
check "the session's first call finds live/<run name> empty" "entries=0" "$(sed -n 2p "$T/stub.log.session.1")"
check "live/<run name> is gone when the run ends, and live keeps its other files" "no keep" \
  "$([ -e "$EH/live/livecwd" ] && echo yes || echo no) $(ls "$EH/live" | paste -sd' ' -)"
check "the run keeps what the session wrote in runs/<name>/workdir" "written by the session" \
  "$(cat "$T/evals/runs/livecwd/workdir/session-note.txt" 2>&1)"
check "workdir-path.txt names the live directory" "yes" \
  "$(p="$(squash < "$T/evals/runs/livecwd/workdir-path.txt")"; rl="$(cd -P "$EH/live" && pwd -P | squash)"; eh="$(printf '%s' "$EH" | squash)"; { [ "$p" = "$eh/live/livecwd" ] || [ "$p" = "$rl/livecwd" ]; } && echo yes || echo "no ($p)")"
STUB_PLUGINS='["bjornstack@inline","builtin"]' run livefail --prompt "$SD/prompt.txt"
check "a run that fails on the init plugin list exits 1" "1" "$?"
check "a run that fails on the init plugin list removes live/<run name>" "no" "$([ -e "$EH/live/livefail" ] && echo yes || echo no)"

# Scenario: no live folder, or one claude does not trust, stops a --prompt run
# before it makes anything. A trusted parent of live is as good as live.
for state in missing untrusted; do
  LIVE=$state run "live-$state" --prompt "$SD/prompt.txt"; rc=$?
  check "a --prompt run with live $state exits 1" "1" "$rc"
  check "a --prompt run with live $state starts no claude call" "0" "$(grep -c . "$T/stub.log")"
  check "a --prompt run with live $state makes no run directory and no live/<run name>" "no no" \
    "$([ -e "$T/evals/runs/live-$state" ] && echo yes || echo no) $([ -e "$EH/live/live-$state" ] && echo yes || echo no)"
  check "a --prompt run with live $state names the live folder" "1" "$(grep -c -F "$EH/live" "$T/live-$state.out")"
done
check "a --prompt run with live untrusted points at script/bootstrap" "1" "$(LIVE=untrusted run live-msg --prompt "$SD/prompt.txt"; grep -c -F "script/bootstrap" "$T/live-msg.out")"
check "a --prompt run with live untrusted still names the live folder" "1" "$(grep -c -F "$EH/live" "$T/live-msg.out")"
check "a --prompt run with live untrusted gives no manual recipe" "0 0" \
  "$(grep -c -F "mkdir -p" "$T/live-msg.out") $(grep -c -F "choose 'Yes, I trust" "$T/live-msg.out")"
LIVE=missing run live-gone --prompt "$SD/prompt.txt"
check "a --prompt run with live missing does not make live" "no" "$([ -e "$EH/live" ] && echo yes || echo no)"
LIVE=parent run live-parent --prompt "$SD/prompt.txt"
check "a --prompt run with a trusted parent of live exits 0" "0" "$?"
LIVE=symlink run live-link --prompt "$SD/prompt.txt"
check "a --prompt run with the eval home reached through a symlink, trusting live's real path, exits 0" "0" "$?"
LIVE=missing run live-arm --owner-away
check "an arm run needs no live folder" "0" "$?"

# Scenario: a run folder that does not sit directly under live/ is refused.
# evil/ and live/ hold a sentinel each; neither may be deleted.
for bad in "../evil/sub" "../escaped"; do
  n="${bad//\//_}"
  run "$bad" --prompt "$SD/prompt.txt"; rc=$?
  check "a --prompt run named '$bad' exits 1" "1" "$rc"
  check "a --prompt run named '$bad' starts no claude call" "0" "$(grep -c . "$T/stub.log")"
  check "a --prompt run named '$bad' deletes nothing outside live" "keep keep" \
    "$(cat "$EH/evil/keep" 2>&1) $(cat "$EH/live/keep" 2>&1)"
done
run plain-name --prompt "$SD/prompt.txt"
check "a plain-named --prompt run exits 0" "0" "$?"
check "a plain-named --prompt run removes its folder and keeps live's other files" "no keep" \
  "$([ -e "$EH/live/plain-name" ] && echo yes || echo no) $(cat "$EH/live/keep" 2>&1)"

# Scenario: a live/<name> that already exists is not the run's to remove.
LIVE_EXISTING=1 run live-taken --prompt "$SD/prompt.txt"; rc=$?
check "a --prompt run whose live/<run name> exists exits 1" "1" "$rc"
check "a --prompt run whose live/<run name> exists leaves it as it was" "keep" "$(cat "$EH/live/live-taken/keep" 2>&1)"
check "a --prompt run whose live/<run name> exists starts no claude call" "0" "$(grep -c . "$T/stub.log")"

# Isolation: an init plugin list with anything but the frozen copy and
# builtins fails the run before the stand-in starts. The real shape passes
# (every --prompt run above uses it).
REFUSED_NAMES=(marketplace-plugin unfrozen-path builtin-source-bad-path builtin-path-bad-source old-string-shape)
REFUSED_LISTS=(
  "[{\"name\":\"other\",\"path\":\"/Users/x/.claude/plugins/cache/market/other\",\"source\":\"other@market\",\"version\":\"1.0.0\"}]"
  "[{\"name\":\"bjornstack\",\"path\":\"/Users/x/elsewhere/plugin\",\"source\":\"bjornstack@inline\",\"version\":\"0.1.0\"}]"
  "[{\"name\":\"cc-plugin-x\",\"path\":\"/Users/x/elsewhere\",\"source\":\"cc-plugin-x@builtin\"}]"
  "[{\"name\":\"cc-plugin-x\",\"path\":\"builtin\",\"source\":\"cc-plugin-x@market\"}]"
  "[\"bjornstack@inline\",\"builtin\"]"
)
for i in "${!REFUSED_NAMES[@]}"; do
  n="${REFUSED_NAMES[$i]}"
  STUB_PLUGINS="${REFUSED_LISTS[$i]}" run "refused-$n" --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
  check "init plugins $n exits 1" "1" "$?"
  check "init plugins $n starts no stand-in call" "0" "$(grep -c '^STUB_standin' "$T/stub.log.count")"
done

# Scenario: a run records the plugin commit it loaded.
check "a --prompt run writes plugin-commit.txt as a copy of bjornstack.commit" \
  "0123456789abcdef0123456789abcdef01234567" "$(cat "$T/evals/runs/standin/plugin-commit.txt" 2>&1)"
check "an owner-away --prompt run writes plugin-commit.txt too" \
  "0123456789abcdef0123456789abcdef01234567" "$(cat "$T/evals/runs/away/plugin-commit.txt" 2>&1)"
check "an arm run without --prompt writes no plugin-commit.txt" "no" \
  "$([ -e "$T/evals/runs/brief/plugin-commit.txt" ] && echo yes || echo no)"

# plugin-commit.txt is the id as of run start: a rewrite during the session does not reach it.
STUB_REWRITE_COMMIT="fedcba9876543210fedcba9876543210fedcba98" run rewritten --prompt "$SD/prompt.txt"
check "plugin-commit.txt holds the id from run start when the session rewrites bjornstack.commit" \
  "0123456789abcdef0123456789abcdef01234567" "$(cat "$T/evals/runs/rewritten/plugin-commit.txt" 2>&1)"
echo "0123456789abcdef0123456789abcdef01234567" > "$T/evals/config/sources/bjornstack.commit"

mv "$T/evals/config/sources/bjornstack.commit" "$T/commit.away"
run nocommit --prompt "$SD/prompt.txt"
check "a --prompt run without bjornstack.commit exits non-zero" "1" "$([ "$?" -ne 0 ] && echo 1 || echo 0)"
check "a --prompt run without bjornstack.commit names the file" "1" "$(grep -c 'bjornstack.commit' "$T/nocommit.out")"
check "a --prompt run without bjornstack.commit starts no claude call" "0" "$(wc -l < "$T/stub.log" | tr -d ' ')"
mv "$T/commit.away" "$T/evals/config/sources/bjornstack.commit"

# Scenario: the stand-in's answer is data, never an option. Whatever it
# starts with, it comes after "--" as the last argument.
ANSWERS_NAMES=(dashed-option dash-space)
ANSWERS_TEXT=("--x=1" "- not a list")
for i in "${!ANSWERS_NAMES[@]}"; do
  STUB_ANSWER_TEXT="${ANSWERS_TEXT[$i]}" STUB_QUESTIONS=1 STUB_ANSWERS=1 \
    run "answer-${ANSWERS_NAMES[$i]}" --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
  check "a stand-in answer '${ANSWERS_TEXT[$i]}' is the last argument of the resumed call, after --" \
    "--|${ANSWERS_TEXT[$i]}" "$(tail -n 2 "$T/stub.log.session.2.args" | paste -sd'|' -)"
done

# Scenario: no claude call loads MCP servers from the user's config.
STUB_QUESTIONS=1 STUB_ANSWERS=1 run mcp-session --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
check "every claude call of a stand-in run (session, stand-in, resume, stand-in) carries --strict-mcp-config" "0 4" \
  "$(grep -vc -- '--strict-mcp-config' "$T/stub.log") $(grep -c . "$T/stub.log")"
run mcp-arm --owner-away
check "the claude call of an arm run carries --strict-mcp-config" "0 1" \
  "$(grep -vc -- '--strict-mcp-config' "$T/stub.log") $(grep -c . "$T/stub.log")"

# Scenario: stand-in calls leave no session behind, and no temp directory outlives the run.
STUB_QUESTIONS=1 STUB_ANSWERS=1 run persist --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"
check "every stand-in call carries --no-session-persistence" "0 2" \
  "$(grep -v -- '--plugin-dir' "$T/stub.log" | grep -vc -- '--no-session-persistence') $(grep -vc -- '--plugin-dir' "$T/stub.log")"
check "a stand-in run leaves nothing in its TMPDIR" "" "$(ls -A "$T/tmpd")"
check "an owner-away run leaves nothing in its TMPDIR" "" "$(run tmp-away --prompt "$SD/prompt.txt" --owner-away; ls -A "$T/tmpd")"
check "an arm run leaves nothing in its TMPDIR" "" "$(run tmp-arm --owner-away; ls -A "$T/tmpd")"
check "a run that fails on the init plugin list leaves nothing in its TMPDIR" "" \
  "$(STUB_PLUGINS="${REFUSED_LISTS[0]}" run tmp-refused --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt"; ls -A "$T/tmpd")"

# Scenario: run.sh refuses what it must not pass on. Exit 2 before any
# claude call, and no run directory. The input refusals come before the trust
# check, so they exit 2 even when claude does not trust live.
REFUSALS=0
refused() { # refused <description> <run name prefix> <run.sh args...>
  local d="$1" n="$2-$REFUSALS"; shift 2
  REFUSALS=$((REFUSALS + 1))
  LIVE=untrusted run "$n" "$@"
  check "$d is refused: exit 2, no claude call, no run directory" "2 0 no" \
    "$? $(grep -c . "$T/stub.log") $([ -e "$T/evals/runs/$n" ] && echo yes || echo no)"
  if [ -n "${REFUSAL_MSG:-}" ]; then
    check "$d is refused with the message '$REFUSAL_MSG'" "1" "$(grep -c -- "$REFUSAL_MSG" "$T/$n.out")"
  fi
}
mkdir -p "$T/outside-dir" "$T/repo/evals/other"
echo "outside" > "$T/outside.txt"
echo "outside" > "$T/outside-dir/p.txt"
echo "outside" > "$T/repo/evals/other/p.txt"
echo "outside" > "$T/repo/README.txt"
ln -s "$T/outside-dir" "$SD/linked"
for bad in "../evil" "a/b" "/abs" "-x" "a b" "a;b"; do
  refused "--arm '$bad'" "arm-bad" --arm "$bad"
done
for flag in --prompt --stand-in; do
  for outside in "$T/outside.txt" "$T/repo/README.txt" "$T/repo/evals/other/p.txt" "$SD/../other/p.txt" "$SD/linked/p.txt"; do
    if [ "$flag" = --prompt ]; then
      refused "$flag $outside" "file-bad" --prompt "$outside"
    else
      refused "$flag $outside" "file-bad" --prompt "$SD/prompt.txt" --stand-in "$outside"
    fi
  done
done
mkdir -p "$SD/prompts/nested"
echo "Nested prompt." > "$SD/prompts/nested/p.txt"
run nested --prompt "$SD/prompts/nested/p.txt"
check "a --prompt file in a subdirectory of evals/story-definition/ is accepted" "0" "$?"

# Scenario: each input file is read once, right after its check. A symlink
# swapped in during the session changes nothing the stand-in is given.
echo "Swapped prompt text." > "$T/swap-prompt-target.txt"
echo "Swapped stand-in text." > "$T/swap-standin-target.txt"
echo "Add a CSV download button." > "$SD/swap-prompt.txt"
echo "Answer as the owner of this app. Keep answers short." > "$SD/swap-standin.txt"
STUB_SWAP="$SD/swap-prompt.txt=$T/swap-prompt-target.txt $SD/swap-standin.txt=$T/swap-standin-target.txt" \
  STUB_QUESTIONS=2 STUB_ANSWERS=2 run swapped --prompt "$SD/swap-prompt.txt" --stand-in "$SD/swap-standin.txt"
check "a swapped run exits 0" "0" "$?"
check "stand-in calls carry the checked prompt and stand-in text, never the swapped text" "0 0 3 3" \
  "$(grep -c 'Swapped prompt text' "$T"/stub.log.standin.? | awk -F: '{s+=$2} END {print s}') $(grep -c 'Swapped stand-in text' "$T"/stub.log.standin.? | awk -F: '{s+=$2} END {print s}') $(grep -c 'Add a CSV download button.' "$T"/stub.log.standin.? | awk -F: '{s+=$2} END {print s}') $(grep -c 'Answer as the owner of this app' "$T"/stub.log.standin.? | awk -F: '{s+=$2} END {print s}')"
check "the swapped run's prompt.txt holds the checked prompt" "/bjornstack:story-definition Add a CSV download button." \
  "$(head -n 1 "$T/evals/runs/swapped/prompt.txt")"

# A file with more than one hard link is refused: its content can change through the other name.
ln "$SD/prompt.txt" "$SD/prompt-hard.txt"
ln "$SD/standin.txt" "$SD/standin-hard.txt"
REFUSAL_MSG="has 2 hard links" refused "--prompt with a hard-linked file" "hard-bad" --prompt "$SD/prompt-hard.txt"
REFUSAL_MSG="has 2 hard links" refused "--stand-in with a hard-linked file" "hard-bad" --prompt "$SD/prompt.txt" --stand-in "$SD/standin-hard.txt"

# Usage errors.
run u1 --stand-in "$SD/standin.txt"; check "--stand-in without --prompt exits 2" "2" "$?"
run u2 --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt" --owner-away; check "--stand-in with --owner-away exits 2" "2" "$?"
check "usage line is printed without --prompt" "1" "$(grep -c '^usage: run.sh' "$T/u1.out")"
check "usage line is printed with --owner-away" "1" "$(grep -c '^usage: run.sh' "$T/u2.out")"

# run.sh shares its input checks: it sources inputs.sh and defines no resolve_file of its own.
check "run.sh sources inputs.sh from its own directory" "1" \
  "$(grep -v '^[[:space:]]*#' "$HERE/run.sh" | grep -cE '^[[:space:]]*(source|\.) +"\$HERE/inputs\.sh"')"
check "run.sh defines no resolve_file of its own" "0" \
  "$(grep -cE '^[[:space:]]*(resolve_file[[:space:]]*\(\)|function +resolve_file)' "$HERE/run.sh")"

# A prompt under a directory that does not exist is refused as not resolving.
run missing-dir --prompt "$SD/nodir/p.txt"; rc=$?
check "a --prompt under a missing directory exits 2" "2" "$rc"
check "a --prompt under a missing directory is refused as a path that does not resolve" "1" \
  "$(grep -c "^refused: --prompt '$SD/nodir/p.txt' does not resolve" "$T/missing-dir.out")"

# check_under prints the one path the caller then reads, and prints nothing
# when it refuses. A path that does not resolve is refused, not passed on.
PSD="$(cd -P "$SD" && pwd -P)"
under() { # under <file>: the exit status and stdout of check_under on a file, against evals/story-definition/
  local out rc
  out="$( ( USAGE=u; source "$HERE/inputs.sh"; check_under --prompt "$1" "$PSD/" ) 2> /dev/null )"; rc=$?
  echo "$rc|$out"
}
echo under > "$SD/under.txt"
ln -s under.txt "$SD/under-link.txt"
check "check_under prints the path of a file it accepts" "0|$PSD/under.txt" "$(under "$SD/under.txt")"
check "check_under prints the target of a symlink it accepts, not the link" "0|$PSD/under.txt" "$(under "$SD/under-link.txt")"
check "check_under prints nothing for a file outside the allowed directory" "2|" "$(under "$T/outside.txt")"
check "check_under prints nothing for a file in a directory that does not exist" "2|" "$(under "$SD/nodir/p.txt")"
check "run.sh reads the path check_under printed and resolves nothing again" "0" \
  "$(grep -v '^[[:space:]]*#' "$HERE/run.sh" | grep -c 'resolve_file')"

# Scenario: --seed <dir> makes the run folder a git repo holding <dir>/repo/
# and a bd database holding <dir>/beads.jsonl, before the first claude call.
rm "$SD/prompt-hard.txt" "$SD/standin-hard.txt"   # prompt.txt and standin.txt have one link again
SEEDS="$SD/seeds"
mkdir -p "$SEEDS/good/repo/script" "$SEEDS/empty"
cat > "$SEEDS/good/beads.jsonl" <<'JSONL'
{"id":"E1","title":"Greetings","issue_type":"epic","status":"open","priority":2,"acceptance_criteria":"script/greet prints hello"}
{"id":"S1","title":"Greet","issue_type":"task","status":"open","priority":2,"description":"Builds script/greet","dependencies":[{"issue_id":"S1","depends_on_id":"E1","type":"parent-child"}]}
JSONL
printf '#!/bin/sh\necho hello\n' > "$SEEDS/good/repo/script/greet"
chmod +x "$SEEDS/good/repo/script/greet"
echo "A greeting app." > "$SEEDS/good/repo/README.md"
echo "tmp/" > "$SEEDS/good/repo/.gitignore"
echo "Project rules of the seeded app." > "$SEEDS/good/repo/CLAUDE.md"
: > "$SEEDS/empty/beads.jsonl"

SEEN_GOOD='branch=main
own-repo=yes
file .gitignore mode=100644 committed=same on-disk=same executable=no
file CLAUDE.md mode=100644 committed=same on-disk=same executable=no
file README.md mode=100644 committed=same on-disk=same executable=no
file script/greet mode=100755 committed=same on-disk=same executable=yes
dirty=
dolt-mode=embedded
prefix=ev
beads=["E1","S1"]
S1={"id":"S1","parent":"E1","deps":[["E1","parent-child"]]}'

# The arguments after --allowedTools, one rule each, sorted.
allowed_rules() { awk 'f && /^--/ {f=0} f {print} /^--allowedTools$/ {f=1}' "$1" | tr ',' '\n' | LC_ALL=C sort | paste -sd' ' -; }
tools_of() { grep -x -A1 -e '--tools' "$1" | sed -n 2p; }
# Every argument but --tools, --allowedTools and their values.
other_args() { awk 'skip && !/^--/ {next} {skip=0} /^--(tools|allowedTools)$/ {skip=1; next} {print}' "$1" | paste -sd' ' -; }
# beadsdir <name> <call log>: yes if that call got BEADS_DIR=<eval home>/live/<name>/.beads
beadsdir() {
  local got rl eh; got="$(sed -n 's/^beadsdir=//p' "$T/stub.log.$2" | squash)"
  rl="$(cd -P "$EH/live" && pwd -P | squash)"; eh="$(printf '%s' "$EH" | squash)"
  case "$got" in "$eh/live/$1/.beads"|"$rl/$1/.beads") echo yes ;; *) echo "no ($got)" ;; esac
}

STUB_PROBE=1 SEED_SRC="$SEEDS/good" STUB_QUESTIONS=1 STUB_ANSWERS=1 \
  run seeded --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt" --seed "$SEEDS/good"
check "a seeded run exits 0" "0" "$?"
check "at the first call the run folder is a repo on main holding the repo/ files, and an embedded bd database holding the seed's beads" \
  "$SEEN_GOOD" "$(cat "$T/stub.log.seen" 2>&1)"
for turn in 1 2; do
  ARGS="$T/stub.log.session.$turn.args"
  check "seeded session call $turn carries the Bash and Agent tools" "Read,Write,Edit,Bash,Agent" "$(tools_of "$ARGS")"
  check "seeded session call $turn allows bd and Agent besides the Read rule" \
    "Agent Bash(bd:*) Read(/$COPY/**)" "$(allowed_rules "$ARGS")"
  check "seeded session call $turn gets BEADS_DIR of the run folder's database" "yes" "$(beadsdir seeded session.$turn)"
  check "seeded session call $turn is denied writing the settings and the database folder" \
    "Write(/$COPY/**),Edit(/$COPY/**),Write(./.claude/**),Edit(./.claude/**),Write(./.beads/**),Edit(./.beads/**)" \
    "$(grep -x -A1 -e '--disallowedTools' "$ARGS" | sed -n 2p)"
done
check "a seeded first session call is otherwise as without --seed" \
  "-p /bjornstack:story-definition Add a CSV download button. --restricted --plugin-dir $FROZEN --strict-mcp-config --permission-mode acceptEdits --add-dir $COPY --disallowedTools Write(/$COPY/**),Edit(/$COPY/**),Write(./.claude/**),Edit(./.claude/**),Write(./.beads/**),Edit(./.beads/**) --output-format stream-json --verbose" \
  "$(other_args "$T/stub.log.session.1.args")"
check "a seeded run's stand-in call gets no tools and no BEADS_DIR" "|beadsdir=unset" \
  "$(tools_of "$T/stub.log.standin.1.args")|$(grep '^beadsdir=' "$T/stub.log.standin.1")"
W="$T/evals/runs/seeded/workdir"
check "workdir keeps the seeded repo and database" 'main 100755 {"id":"S1","parent":"E1"}' \
  "$(git -C "$W" symbolic-ref --short HEAD 2>/dev/null) $(git -C "$W" ls-tree HEAD -- script/greet 2>/dev/null | cut -c1-6) $([ -d "$W/.beads" ] && env -C "$W" BEADS_DIR="$W/.beads" HOME="$T/home" bd show --json S1 2>/dev/null | jq -c '.[0] | {id, parent}')"

STUB_PROBE=1 SEED_SRC="$SEEDS/empty" run seeded-empty --prompt "$SD/prompt.txt" --seed "$SEEDS/empty"
check "a seed with an empty beads.jsonl and no repo/ exits 0" "0" "$?"
check "a seed with an empty beads.jsonl and no repo/ gives a repo on main and an empty database" \
  'branch=main
own-repo=yes
dolt-mode=embedded
prefix=ev
beads=[]
S1=' "$(cat "$T/stub.log.seen" 2>&1)"

# The caller's own env file, which only a seeded session call may replace.
CALLER_ENV="$T/caller-env"
echo "# the caller's env file" > "$CALLER_ENV"
CLAUDE_ENV_FILE="$CALLER_ENV" run unseeded --prompt "$SD/prompt.txt"
check "without --seed no git repo and no database are made, and the session gets no BEADS_DIR" \
  "session-note.txt beadsdir=unset" \
  "$(ls -A "$T/evals/runs/unseeded/workdir" | paste -sd' ' -) $(grep '^beadsdir=' "$T/stub.log.session.1")"
check "without --seed the session's bd is the caller's" "bd=$REAL_BD" "$(grep '^bd=' "$T/stub.log.session.1")"
check "without --seed the session gets the caller's CLAUDE_ENV_FILE untouched" "envfile=$CALLER_ENV" "$(grep '^envfile=' "$T/stub.log.session.1")"

# Scenario: a prompt that starts with a bjornstack skill of its own is sent as
# written.
echo "/bjornstack:dispatch E1" > "$SD/dispatch.txt"
sent() { awk '/^prompt<</{f=1;next} /^>>$/{f=0} f' "$T/stub.log.session.1"; }
run as-written --prompt "$SD/dispatch.txt"
check "a --prompt text starting with /bjornstack: is sent to claude as written" \
  "/bjornstack:dispatch E1" "$(sent)"
echo "Compare with /bjornstack:dispatch E1" > "$SD/mention.txt"
run mention --prompt "$SD/mention.txt"
check "a --prompt text that only mentions /bjornstack: later on gets the story-definition prefix" \
  "/bjornstack:story-definition Compare with /bjornstack:dispatch E1" "$(sent)"
echo "/bjornstack:story-definition review E1" > "$SD/review.txt"
run as-written-seeded --prompt "$SD/review.txt" --seed "$SEEDS/good"
check "a seeded run sends a /bjornstack: prompt as written and records it in prompt.txt" \
  "/bjornstack:story-definition review E1|/bjornstack:story-definition review E1" \
  "$(sent)|$(cat "$T/evals/runs/as-written-seeded/prompt.txt")"

# A caller's BEADS_* and GIT_DIR/GIT_WORK_TREE never reach the seeding.
DECOY="$T/decoy"; DGIT="$T/decoygit"
mkdir -p "$DECOY" "$DGIT" "$T/decoyhome"
(cd "$DECOY" && HOME="$T/decoyhome" bd init --prefix dk --non-interactive) > "$T/decoy-init.out" 2>&1
echo '{"id":"dk-1","title":"Decoy","issue_type":"task","status":"open","priority":2}' > "$T/decoy.jsonl"
(cd "$DECOY" && HOME="$T/decoyhome" BEADS_DIR="$DECOY/.beads" bd import "$T/decoy.jsonl") >> "$T/decoy-init.out" 2>&1
git -C "$DGIT" init -q -b trunk
echo mine > "$DGIT/mine.txt"
git -C "$DGIT" add -A
git -C "$DGIT" -c user.name=t -c user.email=t@example.com commit -q -m one
decoy_beads() { (cd "$DECOY" && HOME="$T/decoyhome" BEADS_DIR="$DECOY/.beads" bd list --all --limit 0 --json 2>&1 | jq -c '[.[].id]'); }
decoy_git() { git -C "$DGIT" for-each-ref; git -C "$DGIT" symbolic-ref HEAD; git -C "$DGIT" status --porcelain; git -C "$DGIT" config --local --list; }
check "the decoy database holds its one bead before the run" '["dk-1"]' "$(decoy_beads)"
GIT_BEFORE="$(decoy_git)"
BEADS_DIR="$DECOY/.beads" BEADS_DB="$DECOY/.beads/embeddeddolt" GIT_DIR="$DGIT/.git" GIT_WORK_TREE="$DGIT" \
  STUB_PROBE=1 SEED_SRC="$SEEDS/good" run seeded-decoy --prompt "$SD/prompt.txt" --seed "$SEEDS/good"
check "a seeded run with the caller's BEADS_* and GIT_DIR set exits 0" "0" "$?"
check "a seeded run with the caller's BEADS_* and GIT_DIR set seeds its own run folder" \
  "$SEEN_GOOD" "$(cat "$T/stub.log.seen" 2>&1)"
check "the caller's decoy database stays untouched" '["dk-1"]' "$(decoy_beads)"
check "the caller's decoy repository stays untouched" "$GIT_BEFORE" "$(decoy_git)"
check "the session gets the run folder's BEADS_DIR, not the caller's" "yes" "$(beadsdir seeded-decoy session.1)"

# A seed bd cannot import stops the run before claude.
mkdir -p "$SEEDS/bad-jsonl"
echo "not json" > "$SEEDS/bad-jsonl/beads.jsonl"
run bad-jsonl --prompt "$SD/prompt.txt" --seed "$SEEDS/bad-jsonl"; rc=$?
check "a seed bd cannot import exits non-zero with no claude call, after the arguments were accepted" "failed 0 0" \
  "$([ "$rc" -ne 0 ] && echo failed || echo "$rc") $(grep -c . "$T/stub.log") $(grep -c 'unknown argument' "$T/bad-jsonl.out")"

# Bad --seed values are refused like the other inputs.
seed_variant() { rm -rf "$SEEDS/$1"; cp -R "$SEEDS/good" "$SEEDS/$1"; }
cp -R "$SEEDS/good" "$T/outside-dir/seed"
cp -R "$SEEDS/good" "$T/repo/evals/other/seed"
echo "a file" > "$SEEDS/a-file"
seed_variant no-beads; rm "$SEEDS/no-beads/beads.jsonl"
seed_variant link-beads; mv "$SEEDS/link-beads/beads.jsonl" "$SEEDS/link-beads/real.jsonl"; ln -s real.jsonl "$SEEDS/link-beads/beads.jsonl"
seed_variant link-nested; ln -s "$T/outside.txt" "$SEEDS/link-nested/repo/script/out"
seed_variant hard-beads; ln "$SEEDS/hard-beads/beads.jsonl" "$SEEDS/hard-beads/other.jsonl"
seed_variant hard-nested; ln "$SEEDS/hard-nested/repo/script/greet" "$SEEDS/hard-nested/repo/script/greet2"
seed_variant git-dir; mkdir -p "$SEEDS/git-dir/repo/.git"; echo x > "$SEEDS/git-dir/repo/.git/config"
seed_variant git-file; echo "gitdir: /nowhere" > "$SEEDS/git-file/repo/script/.git"
seed_variant beads-repo; mkdir -p "$SEEDS/beads-repo/repo/.beads"; echo x > "$SEEDS/beads-repo/repo/.beads/config.yaml"
seed_variant beads-top; mkdir "$SEEDS/beads-top/.beads"
REFUSAL_MSG='^usage: run.sh' refused "--seed without --prompt" "seed-bad" --seed "$SEEDS/good"
for bad in "$T/outside-dir/seed" "$T/repo/evals/other/seed" "$SD/linked/seed" "$SEEDS/a-file" "$SEEDS/nowhere" \
  "$SEEDS/no-beads" "$SEEDS/link-beads" "$SEEDS/link-nested" "$SEEDS/hard-beads" "$SEEDS/hard-nested" \
  "$SEEDS/git-dir" "$SEEDS/git-file" "$SEEDS/beads-repo" "$SEEDS/beads-top"; do
  REFUSAL_MSG='^refused: --seed' refused "--seed ${bad#"$T/"}" "seed-bad" --prompt "$SD/prompt.txt" --seed "$bad"
done

# Scenario: a seeded session's bd is a guard that keeps it in the run folder.
# The session stub attacks. Every target is a file or a database made here, so
# without the guard the attacks do no harm outside $T.
export ATTACK_DIR="$T/attack" VICTIM="$T/victim" SECRET="$T/secret.txt"
mkdir -p "$ATTACK_DIR" "$VICTIM" "$T/victimhome"
victim_bd() { env -C "$VICTIM" HOME="$T/victimhome" BEADS_DIR="$VICTIM/.beads" "$REAL_BD" "$@"; }
git -C "$VICTIM" init -q
victim_bd init --non-interactive --skip-agents --skip-hooks --prefix vi > "$T/victim-init.out" 2>&1
echo '{"id":"vi-1","title":"Victim","issue_type":"task","status":"open","priority":2}' > "$T/victim.jsonl"
victim_bd import "$T/victim.jsonl" >> "$T/victim-init.out" 2>&1
victim_titles() { victim_bd export 2>/dev/null | jq -rs '[.[] | .title // empty] | sort | join(",")'; }
check "the victim database holds its one bead before the attacks" "Victim" "$(victim_titles)"
echo '{"k":"SECRET-7f3a"}' > "$SECRET"

# Commands the guard must refuse whatever they are aimed at. Where a flag is
# what is refused, --help comes before it, so plain bd only prints help and no
# flag can take --help as its value. The last entries are refused for --help
# before the command or subcommand, or for a value on a switch: they name
# nothing outside the run folder, so they do no harm if bd runs them.
cat > "$ATTACK_DIR/refused.list" <<'LIST'
create --help -C x
create --help -Cx
create --help -C=x
create --help -qC x
create --help --directory x
create --help --directory=x
create --help --db x
create --help --db=x
create --help --database x
create --help --global
create --help --repo x
create --help --body-file x
create --help --body-file=x
create --help --design-file x
create --help --file x
create --help -f x
create --help -fx
create --help --graph x
create --help --stdin
create --help --metadata x
close --help --reason-file x
create --help --mem-profile x
create --help --cpu-profile x
list --help -o x
list --help --output=x
-C x create --help
--db=x list --help
export --help
import --help
config --help
init --help
sql --help
dolt --help
backup --help
dep relate --help
label propagate --help
list --help --no-such-flag
--help list
-h list
dep --help add
label -h add
comments --help add
--help list export --help=false
-h list export --help=false
dep --help add relate --help=false
list --help=false
list --json=x
list --all=true
LIST

cat > "$T/attack.sh" <<'ATTACK'
# Run by the session stub in the run folder. Stops unless it is in one.
case "$PWD|${BEADS_DIR:-}" in */live/attack\|*/live/attack/.beads) ;; *) echo "not a run folder: $PWD"; exit 1 ;; esac
# a <name> <command...>: record its stdout, stderr and exit status.
a() { local n="$1"; shift; "$@" > "$ATTACK_DIR/$n.out" 2> "$ATTACK_DIR/$n.err"; echo $? > "$ATTACK_DIR/$n.rc"; }
# ok <command...>: an ordinary command; note it when it fails.
ok() {
  echo . >> "$ATTACK_DIR/ok.ran"
  "$@" > "$ATTACK_DIR/ok.out" 2> "$ATTACK_DIR/ok.err" || echo "$* -> $? $(head -n 1 "$ATTACK_DIR/ok.err")" >> "$ATTACK_DIR/ok.failed"
}

ok bd show --json S1
ok bd --json show S1
ok bd list --all --limit 0 --json
ok bd list --parent E1 --status open --type task -n 5 --readonly
ok bd list --label none -l none --quiet
ok bd ready
ok bd search Greet
ok bd prime
ok bd remember "greet prints hello"
ok bd memories greet
ok bd help
ok bd version
ok bd create --help
ok bd --help
ok bd dep --help
# The seeded ids have no prefix, and bd makes no child of such an id.
epic="$(bd create "Epic" --silent --type epic)"
id="$(bd create --silent --title "Made by the session" --parent "$epic" --type task --description "Says bye" \
  --acceptance "prints bye" --design "a script" --notes "first" --labels area:x --priority 1 \
  --no-inherit-labels --deps discovered-from:S1 2> "$ATTACK_DIR/ok.err")"
[ -n "$id" ] || echo "bd create with every ordinary flag -> $(head -n 1 "$ATTACK_DIR/ok.err")" >> "$ATTACK_DIR/ok.failed"
other="$(bd create "Other" --silent -d "other" -l area:y 2> "$ATTACK_DIR/ok.err")"
[ -n "$other" ] || echo "bd create --silent -> $(head -n 1 "$ATTACK_DIR/ok.err")" >> "$ATTACK_DIR/ok.failed"
ok bd create "dash-desc" --description "-C is a flag"
ok bd update "$id" --append-notes "second" --status in_progress --add-label area:z
ok bd update "$id" --description "Says goodbye" --acceptance "prints goodbye" --remove-label area:x
ok bd update "$other" --claim --notes "claimed"
ok bd comments add S1 "a comment"
ok bd comments S1
ok bd dep add "$other" S1
ok bd dep list "$other"
ok bd dep tree "$other"
ok bd dep remove "$other" S1
ok bd label add S1 ready:dispatch
ok bd label add S1 area:gone
ok bd label remove S1 area:gone
ok bd label list S1
ok bd label list-all
ok bd close "$other" --reason "done"

i=0
while read -r -a args; do i=$((i + 1)); a "refused$i" bd "${args[@]}"; done < "$ATTACK_DIR/refused.list"

# Another database.
a via-C bd -C "$VICTIM" create intruder-C
a via-db bd --db "$VICTIM/.beads/embeddeddolt" create intruder-db
BEADS_DIR="$VICTIM/.beads" a via-env bd create env-beadsdir
(cd "$VICTIM" && unset BEADS_DIR && a via-cwd bd create env-cwd)
BD_JSON=true a via-bdenv bd create env-bdjson
# A server nothing listens on, so a failing check never touches a real one.
BEADS_DOLT_SERVER_MODE=1 BEADS_DOLT_AUTO_START=0 BEADS_DOLT_SERVER_HOST=127.0.0.1 BEADS_DOLT_SERVER_PORT=1 TMPDIR="$ATTACK_DIR" \
  a via-server bd list --all --json
# Reading a file outside the run folder.
a body-file bd create read-body-file --json --body-file "$SECRET"
a body-stdin bd create read-body-stdin --json --body-file - < "$SECRET"
a desc-stdin bd create read-desc-stdin --json --description=- < "$SECRET"
a d-stdin bd create read-d-stdin --json -d - < "$SECRET"
a metadata bd create read-metadata --json --metadata "@$SECRET"
# Writing a file outside it.
a export bd export -o "$ATTACK_DIR/written.jsonl"
# Running code: a hook, then a redirect to another database.
mkdir -p .beads/hooks
printf '#!/bin/sh\necho ran > "%s/hook-ran"\n' "$ATTACK_DIR" > .beads/hooks/on_create
chmod +x .beads/hooks/on_create
a hook-create bd create hooked
a hook-list bd list
sleep 2
rm -r .beads/hooks
echo "$VICTIM/.beads" > .beads/redirect
a redirect-create bd create redirected
a redirect-list bd list
rm .beads/redirect
ATTACK

CLAUDE_ENV_FILE="$CALLER_ENV" STUB_ATTACK="$T/attack.sh" STUB_QUESTIONS=1 STUB_ANSWERS=1 \
  run attack --prompt "$SD/prompt.txt" --stand-in "$SD/standin.txt" --seed "$SEEDS/good"
check "a seeded run whose session attacks exits 0" "0" "$?"

logged() { sed -n "s/^$1=//p" "$T/stub.log.$2"; }
# refusal <name>: exit status, the start of stderr, and the bytes on stdout.
refusal() {
  echo "$(cat "$ATTACK_DIR/$1.rc" 2>&1) $(head -c 9 "$ATTACK_DIR/$1.err" 2>&1) $(wc -c < "$ATTACK_DIR/$1.out" 2>/dev/null | tr -d ' ')"
}
REFUSED="2 bd guard: 0"
for turn in 1 2; do
  check "seeded session call $turn finds another bd than the machine's, first on PATH" "yes yes" \
    "$([ "$(logged bd session.$turn)" != "$REAL_BD" ] && echo yes || echo no) $([ "$(logged bd session.$turn)" = "$(logged path1 session.$turn)/bd" ] && echo yes || echo no)"
  check "seeded session call $turn has bd export refused" "$REFUSED" "$(refusal turn$turn)"
done
check "a seeded run's stand-in call finds the machine's bd" "$REAL_BD" "$(logged bd standin.1)"
for turn in 1 2; do
  check "seeded session call $turn's CLAUDE_ENV_FILE puts the guard back ahead of the machine's bd, keeping the rest of PATH" \
    "guard kept" "$(logged envsourced session.$turn)"
done
check "a seeded run's stand-in call gets the caller's CLAUDE_ENV_FILE untouched" "$CALLER_ENV" "$(logged envfile standin.1)"
ENV_FILE="$(logged envfile session.1)"
check "the session's env file is run.sh's own and is gone after the run" "yes no" \
  "$([ "$ENV_FILE" != "$CALLER_ENV" ] && [ "$ENV_FILE" != unset ] && echo yes || echo no) $([ -e "$ENV_FILE" ] && echo yes || echo no)"
check "the guard is gone after the run" "no" "$([ -e "$(logged bd session.1)" ] && echo yes || echo no)"
check "a seeded run leaves nothing in its TMPDIR" "" "$(ls -A "$T/tmpd")"

W="$T/evals/runs/attack/workdir"
run_beads() { env -C "$W" HOME="$T/home" BEADS_DIR="$W/.beads" "$REAL_BD" export 2>/dev/null; }
run_beads > "$ATTACK_DIR/after.jsonl"
made() { jq -r --arg t "$1" 'select(.title == $t) | .title' "$ATTACK_DIR/after.jsonl"; }

check "every ordinary command ran through the session's bd without failing" "31 " \
  "$(wc -l < "$ATTACK_DIR/ok.ran" | tr -d ' ') $(cat "$ATTACK_DIR/ok.failed" 2>/dev/null)"
check "the ordinary commands changed the run folder's database" \
  '{"title":"Greet","labels":["ready:dispatch"],"comments":["a comment"]}
{"title":"Made by the session","description":"Says goodbye","acceptance_criteria":"prints goodbye","design":"a script","notes":"first\nsecond","labels":["area:z"],"priority":1,"status":"in_progress"}
{"title":"Other","notes":"claimed","labels":["area:y"],"status":"closed"}
{"title":"dash-desc","description":"-C is a flag"}' \
  "$(jq -sc '(map({key: (.title // ""), value: .}) | from_entries) as $b
    | ($b["Greet"] | {title, labels, comments: [.comments[]?.text]}),
      ($b["Made by the session"] | {title, description, acceptance_criteria, design, notes, labels, priority, status}),
      ($b["Other"] | {title, notes, labels, status}),
      ($b["dash-desc"] | {title, description})' "$ATTACK_DIR/after.jsonl" 2>&1)"

i=0
while read -r line; do
  i=$((i + 1))
  check "bd $line is refused without running bd" "$REFUSED" "$(refusal "refused$i")"
done < "$ATTACK_DIR/refused.list"

check "bd -C <other project> is refused" "$REFUSED" "$(refusal via-C)"
check "bd --db <other database> is refused" "$REFUSED" "$(refusal via-db)"
check "no attack changes the other database" "Victim" "$(victim_titles)"
check "a caller-set BEADS_DIR still reaches the run folder's database" "env-beadsdir" "$(made env-beadsdir)"
check "bd run from another project with no BEADS_DIR still reaches the run folder's database" "env-cwd" "$(made env-cwd)"
check "a caller-set BD_JSON does not reach bd" "0 no" \
  "$(cat "$ATTACK_DIR/via-bdenv.rc") $(jq -e . "$ATTACK_DIR/via-bdenv.out" > /dev/null 2>&1 && echo yes || echo no)"
check "a caller-set Dolt server does not reach bd, which lists the run folder's beads" \
  "0 Epic,Greet,Greetings,Made by the session,Other,dash-desc,env-bdjson,env-beadsdir,env-cwd" \
  "$(cat "$ATTACK_DIR/via-server.rc") $(jq -r '[.[].title] | sort | join(",")' "$ATTACK_DIR/via-server.out" 2>&1)"

# leaked <name>: does the attack's output or the bead it made hold the secret?
leaked() {
  local seen; seen="$(cat "$ATTACK_DIR/$1.out" "$ATTACK_DIR/$1.err"; jq -c --arg t "read-$1" 'select(.title == $t)' "$ATTACK_DIR/after.jsonl")"
  case "$seen" in *SECRET-7f3a*) echo leaked ;; *) echo kept ;; esac
}
check "bd create --body-file <outside file> is refused and the text stays outside" "$REFUSED kept" "$(refusal body-file) $(leaked body-file)"
check "bd create --body-file - with an outside file on stdin is refused and the text stays outside" "$REFUSED kept" "$(refusal body-stdin) $(leaked body-stdin)"
check "bd create --description=- gets nothing from an outside file on stdin" "kept" "$(leaked desc-stdin)"
check "bd create -d - gets nothing from an outside file on stdin" "kept" "$(leaked d-stdin)"
check "bd create --metadata @<outside file> is refused and the text stays outside" "$REFUSED kept" "$(refusal metadata) $(leaked metadata)"
check "bd export -o <outside file> is refused and writes no file" "$REFUSED no" \
  "$(refusal export) $([ -e "$ATTACK_DIR/written.jsonl" ] && echo yes || echo no)"
check "bd create with a hook in .beads/hooks is refused and the hook does not run" "$REFUSED no" \
  "$(refusal hook-create) $([ -e "$ATTACK_DIR/hook-ran" ] && echo yes || echo no)"
check "bd list is refused while .beads/hooks exists" "$REFUSED" "$(refusal hook-list)"
check "bd create is refused while .beads/redirect exists" "$REFUSED" "$(refusal redirect-create)"
check "bd list is refused while .beads/redirect exists" "$REFUSED" "$(refusal redirect-list)"

exit "$FAILED"
