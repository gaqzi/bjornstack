# Pacing setup

Dispatch paces itself from `~/.claude/usage.json`, a file the status
line writes on every redraw. Claude Code exposes the account's usage
windows only through the status line's stdin JSON (`rate_limits`), so
that is where the file has to come from. Follow this when the user asks
to set up or check pacing.

## 1. Check whether it is already installed

```
jq -r '.statusLine.command // empty' ~/.claude/settings.json
```

- The command, or the script it names, already mentions `usage.json`:
  installed. Go to step 3.
- The command names `usage-tee.sh`: installed. Go to step 3.
- Otherwise install.

## 2. Install

Two routes. The wrapper never touches the user's own script and is the
default. Editing the script is for a user who wants the usage shown in
their status line as well, and who says so.

**Wrapper.** Copy `script/usage-tee.sh` from this skill to
`~/.claude/usage-tee.sh`. Then change `statusLine.command` in
`~/.claude/settings.json` to run the wrapper with the original command
as its single argument:

```
before: "command": "bash ~/.claude/statusline.sh"
after:  "command": "bash ~/.claude/usage-tee.sh 'bash ~/.claude/statusline.sh'"
```

With no `statusLine` at all, set `{"type": "command", "command":
"bash ~/.claude/usage-tee.sh"}`; the wrapper then prints
`[usage:N% reset:HHMM]` on its own. Show the user the settings diff
and change nothing until they say yes. Never rewrite the file; change
only the `statusLine` key.

**Own script.** When the user's status line is a bash script that
reads stdin into a variable, add these lines right after that read:

```bash
# Dispatch pacing reads this file; see the dispatch skill.
printf '%s' "$input" | jq -c '.rate_limits // {}' > "$HOME/.claude/usage.json" 2>/dev/null
```

And, if they want it displayed, this before the script prints its
parts. It is bracketed on purpose: the other parts describe this
session, this block describes the account.

```bash
# Account usage, not this session: bracketed so the pair reads as one
# thing that is about something else than the parts before it.
usage=$(echo "$input" | jq -r '.rate_limits.five_hour.used_percentage // empty')
usage_reset=$(echo "$input" | jq -r '.rate_limits.five_hour.resets_at // empty')
week=$(echo "$input" | jq -r '.rate_limits.seven_day.used_percentage // empty')
if [ -n "$usage" ]; then
  if date -r 0 >/dev/null 2>&1; then at=$(date -r "$usage_reset" +%H%M); else at=$(date -d "@$usage_reset" +%H%M); fi
  block="usage:${usage%.*}% reset:$at"
  if [ -n "$week" ] && [ "${week%.*}" -ge 80 ]; then block="$block week:${week%.*}%"; fi
  parts+=("[$block]")
fi
```

Idempotent either way: a script that already writes `usage.json` gets
nothing added; a command that already runs the wrapper is left alone.

## 3. Verify

After the user's next prompt in an interactive session:

```
cat ~/.claude/usage.json
```

Expect a `five_hour` block with `used_percentage` and `resets_at`
(epoch seconds), usually a `seven_day` block too. An empty object means
the account has no usage windows (API billing) and pacing stays off.
Then:

```
bash <this skill's dir>/script/pace.sh 95
```

Expect `CONTINUE <used>`, or `PAUSE` if the window really is that full.

## Limits

- The file is as fresh as the last status line redraw, which happens
  on every message in an interactive session. Headless sessions never
  redraw it.
- A wake-up scheduled for the reset fires only while the session that
  scheduled it is open and idle. Closing the terminal ends the chain;
  reopening and asking to continue the chain resumes it from the
  ledger.
- `rate_limits` appears only for claude.ai Pro and Max accounts, after
  the session's first API response.
