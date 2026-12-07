#!/usr/bin/env bash
# Status line wrapper for dispatch pacing. Writes the rate-limit block
# from the status line input to ~/.claude/usage.json, then hands the
# same input to the original status line command given as $1. With no
# original command it prints the usage block itself.
#
#   "statusLine": {"type": "command",
#                  "command": "bash ~/.claude/usage-tee.sh 'bash ~/.claude/statusline.sh'"}
input=$(cat)
mkdir -p "$HOME/.claude"
printf '%s' "$input" | jq -c '.rate_limits // {}' > "$HOME/.claude/usage.json" 2>/dev/null
if [ $# -gt 0 ] && [ -n "$1" ]; then
  printf '%s' "$input" | sh -c "$1"
  exit $?
fi
used=$(printf '%s' "$input" | jq -r '.rate_limits.five_hour.used_percentage // empty')
reset=$(printf '%s' "$input" | jq -r '.rate_limits.five_hour.resets_at // empty')
if [ -n "$used" ]; then
  case "$(uname)" in Darwin) at=$(date -r "$reset" +%H%M) ;; *) at=$(date -d "@$reset" +%H%M) ;; esac
  printf '[usage:%s%% reset:%s]' "${used%.*}" "$at"
fi
