# Protocol reader eval

Checks that a small model, given only one Go protocol and one concrete
change, cites every rule that applies to the change and no rule that
does not (bs-5rnf.7). If a cold reader cannot apply a protocol, the
agent that loads it cannot be relied on either.

## Layout

- `prompt.md`: the reader prompt, with `{{PROTOCOL}}` and `{{CHANGE}}`
  on lines of their own.
- `<protocol>/change.md`: one concrete Go change for the protocol at
  `plugin/skills/<protocol>/SKILL.md`.
- `<protocol>/key.md`: the ids the reader must cite and may cite.
- `assemble.sh <protocol>`: prints the prompt with both files put in.
- `check.sh <protocol> <answer>`: grades one answer against the key.
- `results.md`: one entry per run.

## Keys

A key has two lists of citations, written as the protocol writes them
(`go.md test-pkg`, `testing#adds-something-new`):

- Required: every rule that applies to the change, from generic to
  specific. Where rules exclude each other, such as go-red's
  computation and coordinator sections, only the one that fits.
- Allowed: rules that arguably apply, including a prohibition the
  change has no reason to break, such as "Never `import .`". Citing
  one neither passes nor fails the run.

"Not in the key" lists the protocol's other citations, for the
reader of the key; citing one fails the run. A key starts as a draft.
The owner approves each key before its first run. A key the owner
changes after a run is graded only on fresh runs: no earlier run is
scored under it. The same holds for `check.sh`: a run is graded by the
script as it stood when the run was made.

## A run

1. From an empty directory outside the repo, so no CLAUDE.md, skill,
   tenet, strategy or go.md is in reach, with `$repo` the repo root:

   ```
   cd "$(mktemp -d)"
   "$repo/evals/protocols/assemble.sh" go-red \
     | claude -p --safe-mode --model <small model> --tools "" \
       --disable-slash-commands --strict-mcp-config \
       --no-session-persistence --output-format json \
     > "$repo/tmp/evals/protocols/<date>/go-red-<n>.json"
   ```

   `--safe-mode` keeps the login but loads no CLAUDE.md, skill, plugin
   or hook; `--bare` skips them too but reads no login. The JSON holds
   the answer in `result` and the exact model id in `modelUsage`.

   Isolation was verified by a captured request on 2026-12-13, with
   claude 2.1.346: a logging proxy set through `ANTHROPIC_BASE_URL`
   saw the request of one go-red run made as above. Its system prompt
   and messages held no CLAUDE.md, memory, skill, plugin, MCP or go.md
   text beyond the prompt `assemble.sh` prints (bs-2pob). A captured
   request holds the account's email address and any other account
   identifier; replace each with `<redacted>` before saving the
   capture under `tmp/`.

2. Grade it: `jq -r .result` into a file, then
   `evals/protocols/check.sh go-red <that file>`.
3. Record it in `results.md`: the ids cited, the required ids missed,
   the ids outside the key, the exact model id, the date and the
   bjornstack commit.

A protocol passes with three of three runs passing. A protocol that
fails gets one fix to its text and three new runs; if it still fails,
it goes to the owner.
