#!/bin/sh
# Refuses test-file edits when the acting agent is bjornstack:green.
# Reads the PreToolUse JSON on stdin; exit 2 blocks the call and the
# message on stderr is shown to the agent.
input=$(cat)
agent=$(printf '%s' "$input" | jq -r '.agent_type // empty')
[ "$agent" = "bjornstack:green" ] || exit 0
path=$(printf '%s' "$input" | jq -r '.tool_input.file_path // .tool_input.notebook_path // empty')
[ -n "$path" ] || exit 0
case "$path" in
  *_test.go|*/test_*.py|*_test.py|*conftest.py|*.test.*|*.spec.*|\
  */tests/*|*/test/*|*/__tests__/*|*/spec/*|*/testdata/*|*/fixtures/*|*/factories/*)
    echo "green may not edit test files ($path). Return BLOCKED_ON_TEST with your claim instead." >&2
    exit 2
    ;;
esac
exit 0
