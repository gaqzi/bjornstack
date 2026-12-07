#!/usr/bin/env bash
# Decides whether dispatch may start new work, from the usage file the
# status line writes. Prints one line and exits 0 (go on) or 10 (pause).
#
#   pace.sh [threshold] [file]
#
# The usage file is the second argument, else $DISPATCH_USAGE_FILE,
# else ~/.claude/usage.json.
#
#   OFF <reason>                   no pacing: file missing or stale
#   CONTINUE <used%>               below the threshold
#   PAUSE <used%> <resets_at> <HH:MM>   five-hour window at or over it
#   PAUSE_WEEK <used%> <resets_at> <YYYY-MM-DD HH:MM>   seven-day window
#
# A threshold of 100 turns pacing off. A file older than five hours
# counts as missing. A fresh file with no five_hour block means the
# window just reset: Claude Code drops a window once its reset passes.
set -u
threshold=${1:-95}
file=${2:-${DISPATCH_USAGE_FILE:-$HOME/.claude/usage.json}}
now=$(date +%s)

if [ "$threshold" -ge 100 ]; then echo "OFF threshold"; exit 0; fi
if [ ! -f "$file" ]; then echo "OFF missing"; exit 0; fi
case "$(uname)" in
  Darwin) mtime=$(stat -f %m "$file") ;;
  *) mtime=$(stat -c %Y "$file") ;;
esac
if [ $((now - mtime)) -gt 18000 ]; then echo "OFF stale"; exit 0; fi

fmt() { # epoch -> local time
  case "$(uname)" in
    Darwin) date -r "$1" +"$2" ;;
    *) date -d "@$1" +"$2" ;;
  esac
}

week=$(jq -r '.seven_day.used_percentage // empty' "$file")
week_reset=$(jq -r '.seven_day.resets_at // empty' "$file")
if [ -n "$week" ] && [ "${week%.*}" -ge "$threshold" ] && [ -n "$week_reset" ] && [ "$week_reset" -gt "$now" ]; then
  echo "PAUSE_WEEK ${week%.*} $week_reset $(fmt "$week_reset" '%Y-%m-%d %H:%M')"; exit 10
fi

used=$(jq -r '.five_hour.used_percentage // empty' "$file")
reset=$(jq -r '.five_hour.resets_at // empty' "$file")
if [ -z "$used" ] || [ -z "$reset" ] || [ "$reset" -le "$now" ]; then
  echo "CONTINUE 0"; exit 0
fi
if [ "${used%.*}" -ge "$threshold" ]; then
  echo "PAUSE ${used%.*} $reset $(fmt "$reset" '%H:%M')"; exit 10
fi
echo "CONTINUE ${used%.*}"; exit 0
