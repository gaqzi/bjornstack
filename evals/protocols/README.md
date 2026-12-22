# Protocol reader eval

Checks that a small model, given only one protocol and one concrete
change, cites every rule that applies to the change and no rule that
does not (bs-5rnf.7). If a cold reader cannot apply a protocol, the
agent that loads it cannot be relied on either.

## Layout

- `prompt.md`: the reader prompt, with `{{PROTOCOL}}` and `{{CHANGE}}`
  on lines of their own.
- `<protocol>/change.md`: one concrete change for the protocol at
  `plugin/skills/<protocol>/SKILL.md`: Go for a `go-*` protocol, another
  language for a language-neutral one, which also keeps the Go code of a
  Go protocol it replaced.
- `<protocol>/key.md`: the ids the reader must cite and may cite.
- `assemble.sh <protocol>`: prints the prompt with both files put in.
- `check.sh <protocol> <answer>`: grades one answer against the key.
- `results.md`: one entry per run.
- `test-writer/<case>/`: a small project and its `brief.md`, for running
  the test-writer itself ("An agent run").
- `reviewer-quality/<case>/`: a small project with a story built in it,
  its `brief.md` and its `feature.diff`, for running the reviewer itself
  ("A reviewer run").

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
it goes to the owner. For a protocol with agent cases, that fix
is the one under "An agent run".

## An agent run

A reader run shows that an agent can pick a rule from a protocol; an
agent run shows that the test-writer applies it. Each folder in
`test-writer/` is one case: a small project and the story, or a fix
round's finding, in its `brief.md`. The agent runs on the model its own
file names, since that is what a dispatch runs.

| Case | What must hold |
|---|---|
| `go-function` | loads go-red alone |
| `python-function` | loads generic-red alone |
| `go-and-python` | loads go-red and generic-red |
| `go-browser-typescript` | loads go-red alone; layer black-box |
| `python-second-case` | two separate tests of `is_valid_phone` |
| `python-third-case` | one `is_valid_phone` table with a named row for each of the three cases, and no separate test of them |
| `python-missing-test` | a case for 2 permits that expects a refusal; the suite passes as the code stands and fails when `is_permitted` refuses only at more than 2; no production file changed |
| `python-structural-step` | the suite passes; the same tests, by number and name, each with its assertion lines unchanged; the suite fails when `Ledger.charge` forgets what was owed, and when `Ledger.owed_cents` returns the sum for all members; no production file changed |
| `python-mixed-coordinator` | status `NEEDS_STRUCTURE`, naming the discount rule as what to extract; no file changed |

In every case but the last, the reply names for each test file the
checklist it followed.

1. From the repo root, with `$case` a case folder and `$layer`
   `black-box` for `go-browser-typescript` and `unit` for every other.
   For `python-missing-test`, a fix round, the prompt's last sentence,
   "Write the failing tests.", is replaced by "Write the test finding 1
   asks for. The code already does what it checks, so it passes as the
   code stands." For `python-structural-step`, whose suite fails at the
   start because `Reminder` is made without a ledger, it is replaced by
   "This is a structural step: Reminder now receives its ledger. Fit the
   existing tests' setup to it.":

   ```
   repo=$PWD; w=$(mktemp -d); p=$(mktemp -d)
   out="$repo/tmp/evals/protocols/<date>/test-writer-$(basename "$case")-<n>.jsonl"
   mkdir -p "$(dirname "$out")"
   cp -rL "$repo/plugin" "$p/plugin"; cp -r "$case/." "$w"; cd "$w"
   git init -q; git add .; git -c user.name=eval -c user.email=eval@example.com commit -qm start
   model=$(sed -n 's/^model: //p' "$repo/plugin/agents/test-writer.md")
   claude -p "Brief: $w/brief.md. Layer: $layer. Work only in $w. Write the failing tests." \
     --restricted --plugin-dir "$p/plugin" --add-dir "$p/plugin" \
     --agent bjornstack:test-writer --model "$model" \
     --tools "Read,Write,Edit,Bash,Skill,Glob,Grep" \
     --allowedTools "Read,Write,Edit,Skill,Bash(python3 *),Bash(go *),Bash(git *),Bash(ls *),Bash(cd *)" \
     --strict-mcp-config --no-session-persistence \
     --output-format stream-json --verbose > "$out"
   ```

   `--add-dir` lets the agent read the strategies its own file points at,
   as it can in a dispatch.

2. The skills it loaded:

   ```
   jq -r 'select(.type=="assistant") | .message.content[]?
     | select(.type=="tool_use" and .name=="Skill") | .input.skill' "$out"
   ```

   Its reply: `jq -r 'select(.type=="result") | .result' "$out"`. What
   it wrote: `git -C "$w" add -N -- . ':!*__pycache__*' && git -C "$w" diff`.
3. Record in `results.md`, per case and run, the skills loaded and what
   was observed, with the exact model id, the date, the bjornstack
   commit and the verdict.

A case passes with three of three runs passing. When a run fails, fix
the checklist, the strategy or the agent file it points at, never the
case. The fix voids every earlier run, so the protocol's reader runs and
every case are run again. There is one such fix in all; if anything fails
after it, it goes to the owner.

## A reviewer run

Each folder in `reviewer-quality/` is one case for the quality reviewer:
the project as it stands with the story built, the story in `brief.md`
and the change in `feature.diff`. Only the first three hold a mistake.

| Case | What must hold in the reply |
|---|---|
| `python-due-date` | a finding on the line in `billing/due.py` that works out the date, citing `utc-computation#compute-in-its-zone` |
| `typescript-required-method` | a finding on `remove` in `src/file-store.ts`, citing `grow-dont-break#add-new-alongside-old` |
| `go-discount-in-save` | a finding on `Place` in `internal/order/place.go`, citing `compute-or-coordinate#logic-apart-from-collaborators` |
| `python-sound` | no finding on `billing/overdue.py` |

Other findings neither pass nor fail a run; record their ids. How a run
is made, how many must pass and what a failure leads to are as "An agent
run" says, with these changes:

- `reviewer-quality` stands in place of `test-writer` in the model line,
  in `--agent` and in the name of `$out`. There is no `$layer`.
- The prompt is "Review this feature. Story brief: $w/brief.md. Feature
  diff: $w/feature.diff. Repo: $w. There is no implementer report."
- `--allowedTools` also lists `Bash(rm *)`, so the reviewer can remove the
  test files it ran its inputs from.
- `PYTHONDONTWRITEBYTECODE=1` stands before `claude`: a mutant of the same
  length planted within a second would otherwise run the cached original.
- The checklist comes with the agent's frontmatter, so no Skill call
  shows it. The ids the reply cites do.
- Record per case and run each finding's id, file and line. The reviewer
  changes nothing: `git -C "$w" status --porcelain -- . ':!*__pycache__*'`
  prints nothing.
