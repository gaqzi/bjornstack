#!/usr/bin/env bash
# arm.sh <arm> <commit> <short>: freeze the arm, run its three sessions in parallel
set -uo pipefail
R=/home/ba/workspace/bjornstack/.claude/worktrees/agent-ad7e32668d4d4fe17
H=$R/evals/story-definition/harness
P=$R/evals/story-definition/prompts/bs-09g.2
export REX_SESSION=52093a
cd "$R"
"$H/rex-run.sh" --freeze "$2" || exit 1
pids=()
for n in 1 2 3; do
  "$H/rex-run.sh" "jc8k1-$3-$n" --prompt "$P/briefkasten.txt" --stand-in "$P/standin.txt" > "tmp/jc8k/$3-$n.log" 2>&1 &
  pids+=($!)
done
rc=0
for p in "${pids[@]}"; do wait "$p" || rc=1; done
tail -n 3 tmp/jc8k/$3-?.log
exit $rc
