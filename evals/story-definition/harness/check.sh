#!/usr/bin/env bash
# Black-box checks for run.sh, with a stub claude on PATH. No real CLI runs.
# Usage: check.sh
set -uo pipefail

# `git rebase --exec` exports GIT_DIR and friends; left set, `git init` in a
# temp dir would re-init the caller's repo. Start from a clean git environment.
unset $(git rev-parse --local-env-vars)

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
} > "$STUB_LOG.$kind.$n"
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

exit "$FAILED"
