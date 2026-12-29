# Code profile

The roles and formats dispatch uses for a story that lands as code. A
profile for another kind of work replaces these four parts: the
producer, what counts as green, the lenses, and what landing means.

## Roles

| Role | Agent | Default model | Spawned by |
|---|---|---|---|
| Producer | `bjornstack:implementer` | sonnet, medium, in its own isolated worktree | coordinator |
| Red | `bjornstack:test-writer` | sonnet, medium | implementer |
| Green | `bjornstack:green` | sonnet, medium | implementer |
| Arbiter | `bjornstack:arbiter` | opus, high | implementer |
| Lens: spec | `bjornstack:reviewer-spec` | opus, high | coordinator |
| Lens: quality (per feature) | `bjornstack:reviewer-quality` | opus, high | coordinator |
| Lens: security (per feature, when SKILL.md's Feature review says so) | `bjornstack:reviewer-security` | opus, high | coordinator |

Green means: the story's tests pass and the full test command passes.
Landing a story means: the implementer, told "land onto <feature
branch>", rebases it there with the test command run only on what the rebase
left unproven (each fixup was squashed when made); the coordinator fast-forward
merges it there. Landing a feature means: feature
review clean, main unmoved, fixups squashed, fast-forward merged
to main, and main taking the head that passed (checked by step 6, or by
Main landed).

## Brief template

Written by the coordinator to
`.dispatch/<feature-name>/<story-slug>/brief.md`, or for a feature
fix round to `.dispatch/<feature-name>/feature/brief.md`.
Leave out sections the story does not need; never write "N/A".

```
# Brief: <story title>

## Story
<the story verbatim: sentence, why, out of scope, acceptance,
constraints, depends on, notes>

## Epic context
<only what this story needs: shared contracts, decided names, the
verification mechanism, file ownership. Point at the epic for the
rest.>

## Codebase
Entry point: <path or route the story drives>
Existing patterns to follow: <path to a similar feature, test, factory>
Conventions: <path to the project's instructions, if any>
Test command: <the exact command; also lint or typecheck if required>
Worktree: <a story: the feature branch it builds on, and that you
work and commit only in your own worktree, which Claude Code made
when it spawned you; no path before the spawn. A fresh fix
implementer, forked from the story's branch (dispatch SKILL.md, Fork a
fresh implementer): the same, and `onto <H>`, H being the story's base,
the Base commit or the newer base the story ledger records after a
landing failure. A feature fix round:
the feature's worktree under .claude/worktrees/, its branch and the
branch point commit; work and commit only there, by absolute path>
Base: <a story: the feature branch's head, as a commit hash. A fresh
fix implementer: the old implementer's head S1. Your first git step
moves your worktree onto it when HEAD differs>
Per-commit test: <dispatch skill dir>/script/rebase-and-exec-per-commit,
written by the coordinator as an absolute path; run it as
`<path> <onto> '<test command>'` to test every commit of the branch
on <onto>: a story's Base line commit, the commit after `onto` on a
fresh fix implementer's Worktree line, or the branch point. To land onto
a branch, add `--tested <the head you recorded>` before `<onto>`: the
command then runs only on what the rebase left unproven.
Commits: commit to this worktree's branch freely, without asking,
unless the project's instructions say otherwise. Each message gives
the story's why from the Story above, in the user's words. Merging
the branch is the coordinator's.
Spikes: <only for a story whose acceptance runs a spike, kept on the
spikes branch as decision bs-bic says> put the spike's files on the
spikes branch yourself, with the move in the section "Add files
without a spikes checkout" of `git show spikes:REBUILD.md`, and push
nothing. Before the spike's first run, and before the first run of a
variation or input added later, stop with NEEDS_DECISION, asking the
owner to push the spikes commit you name, and list what the push adds:
`git log --oneline origin/spikes..<commit>`. On the owner's yes, the
coordinator runs bs-bic's secret check on that range, pushes that
commit to spikes and resumes you; run only then.
Tracker: the coordinator holds the story's tracker state; claim, close
or update nothing in the tracker, whatever the project's instructions
say about starting work. This brief carries what you need from it.

## Decisions already made
<from the story's notes and the epic, and each project decision
recorded for the story's areas, in full, from where the project keeps
them; the implementer honours these>
In a beads project (a `.beads/` directory at the repo root), a
Memories line: run `bd memories <keyword>`, with the keyword for the
story's subject written in by the coordinator, for project facts that
bear on asking the user.
In a beads project, also a Rulings line: run
`bd list --status closed --label ruling --label asked:<category> --limit 0`, with the category written in by the coordinator
for the question the implementer may meet, for the user's earlier
rulings on a like question (another question takes the nearest value
of: commit-land (commit, land, merge or push), scope (what is in or
out of the work), freeze-text (wording to be frozen), technical (how
to build or fix it), process (how the work is run),
undefined-behaviour (behaviour no text defines), taste-wording (taste,
wording or naming), cost (a cost gate), other (anything else; intent,
why, acceptance and readiness)); a ruling bead is trusted by convention
only, and two that disagree settle nothing (the implementer asks).

## Rulings
<appended by the coordinator as the human decides things>

Pacing: <threshold 0-100, only when it differs from the dispatch default>

## Output
Ledger: <a story or a fresh fix implementer: the literal text
`<your worktree>/.dispatch/ledger.md`,
which you replace with your own worktree's path, recorded at your first
git step; a feature fix round: the Worktree
line's path>/.dispatch/ledger.md
Report: in your hand-back

## Escalation packet
When you stop with NEEDS_DECISION, put this in the report:
  Asked: <what the story requires, one sentence>
  Blocked by: <the fact or conflict, one sentence>
  Options:
    1. <option> — <consequence>
    2. <option> — <consequence>
  Recommendation: <one option and why, two sentences at most>
  Evidence: <file:line, test name, story line>
```

## Report format

Handed back by the implementer after its status line, with the
worktree path and branch it recorded; it writes no report file. The
coordinator writes it with the Write tool to `report.md` in the
story's directory, or `feature/report.md` for a feature fix round,
before any reviewer is spawned. When it has landed, a line
`Landed head: <sha>` under Built: the story branch's head after the
rebase onto the feature branch.

```
# Report: <story title>

Status: DONE | DONE_WITH_CONCERNS | LAND_FAILED | NEEDS_DECISION | BLOCKED

## Built
<what exists now that did not, two to five lines>

## Commits
<subject per line, in order>

## Tried and dropped
<approach, why it failed, what it ruled out. Omit if nothing.>

## Arbiter rulings
<one line each: the test, the claim, the ruling. Omit if none.>

## Concerns
<what smells and where. Omit if nothing.>

## Look here first
<the file or decision a reviewer should start with>

## New data and reach
<one bullet each: what the change newly reads from outside, puts into a
command, query, path or config, or lets a session, caller or device
reach or run; or the line `none`. A text that instructs an agent
counts as what it has the agent do. Always the whole story against its
base, or every round so far of a feature's fix rounds, each bullet
naming its round>

## Escalation
<the packet, only when status is NEEDS_DECISION>
```

## Reviewer prompt

A story's reviewer-spec gets the brief path, the path of `report.md`
in the story's directory, the branch point and head commits, and the
absolute path of the diff, which it reads with the Read tool. A story's
branch point is its Base commit H, its head is
`git rev-parse <story branch>`, and the diff is written to `review.diff`
in the story's directory with the call
`<this skill's dir>/script/save-diff <H> <story branch> <story dir>/review.diff`,
run from the coordinator's own checkout, not inside the story worktree.
`<story dir>` is the story's directory as an absolute path, and
`<ledger dir>` is the absolute path of `.dispatch/<feature-name>/`, as
SKILL.md's Review defines them.
The feature review's reviewers get every story's brief and its
`report.md` in `.dispatch/<feature-name>/<story-slug>/`, and the
absolute path of the feature diff, written with the call
`<this skill's dir>/script/save-diff <recorded head> <feature branch> <ledger dir>/feature/feature.diff`.
On a fix round they get the absolute path of the fix diff, written with
`<this skill's dir>/script/save-diff <recorded head> <new head> <story dir>/fix-<n>.diff`
(`<ledger dir>/feature/fix-<n>.diff` for the feature), and the findings
it fixes; a security reviewer new to the feature gets what SKILL.md's
Feature review names. Add the implementer's
concerns verbatim when there are any. Do not add your own reading of
the diff.

## Finding format

Reviewers return findings as:

```
<file>:<line> [must|should] <lens>
  Says: <the story, rule, or boundary>
  Does: <what the code or test does>
  Do: <the change>
```

Triage records, per finding, one of `selected`, `deferred: <why>`,
`rejected: <why>` in the ledger before the fix round starts.

## Below-bar collector

When the project's tracker is beads, a deferred finding also goes to
the project's below-bar collector: its one unclosed bead labelled
`review:below-bar`, found with
`bd list --label review:below-bar --status deferred`. When there is
none, create it first, adding any labels the project requires on
every bead:
`bd create "Below-bar review findings" -l review:below-bar --status deferred`.
The deferred status keeps it out of `bd ready`. Add the finding as one
comment, `bd comments add <id> "<comment>"`:

```
Finding: <the finding in one line>
Where: <feature or story bead id>, <file>:<line>
Below bar: normal use? <why not>. Abuse? <why not>. Security? No.
  Run or data? None.
Reviewer: <the reviewer that raised it>
Promote when: <the run or data that would show it>
```

A finding deferred because its failure is recorded as accepted, or
needs several unlikely things to line up (SKILL.md, Review), replaces
the "Below bar" line with `Accepted: <the record: a design-notes
section or decision id>` or `Unlikely: <the things that must line
up>`. An `Accepted:` line ends `Security? yes|no`; an `Unlikely:`
line always ends `Security? no`, since a security finding is never
deferred as unlikely. Its "Promote when" names that record changing
(Accepted) or a run or data showing the things lining up (Unlikely),
or the project saying it cannot accept the failure.

For example: "Finding: a latin1-encoded file crashes the parser.
Where: wf-abc.2, parse/reader.py:41. Below bar: normal use? No, the
world uses UTF-8. Abuse? No. Security? No. Run or data? None.
Reviewer: reviewer-quality. Promote when: a customer's latin1 file
crashes it."

A periodic triage turns each finding worth doing into its own bead
and closes the collector; the next deferred finding starts a fresh
one. With any other tracker, the ledger record is the only one.

## Ledger

The directory sits at the project root in the user's own session, and
in the feature worktree for a dispatcher (dispatch SKILL.md, Running
as a dispatcher); `<feature-name>` is `<epic-id>-<short-summary-slug>`.

```
.dispatch/<feature-name>/
  ledger.md          chain: stories in order, each status, the feature
                     branch and its worktree, the main head the feature
                     was made from, pacing state, pause
                     lines, every ruling the user gave
  feature/           never a story slug
    brief.md         a feature fix round's brief: the selected findings
                     in place of the story
    report.md
    ledger.md        feature review: model choice, findings and
                     triage, rounds, leftovers
  <story-slug>/
    brief.md
    report.md
    ledger.md        story: spawns with model and effort, statuses,
                     worktree path, branch and Base (from the Agent
                     result and the brief), the tracker claim, findings
                     and triage, rulings
                     made by agents, rounds, commits landed on the
                     feature branch
```

An implementer writes its ledger in its worktree's `.dispatch/`, never
here, and hands its report back; the coordinator writes each report
here as `report.md` and reads the ledger in the worktree with the Read
tool. Before that worktree is removed, the coordinator appends the
implementer's ledger to the story ledger, or the feature ledger for a
feature fix round, after its own lines, and records the append there
in one line, `appended the implementer ledger of agent-<agentId>`. A
story with a fresh implementer holds two ledgers, appended in order:
the old implementer's when its worktree is removed at the fork, with
its last report copied to `report-<agentId>.md`, then the new one's at
landing.

Append-only, one dated line per event. The coordinator reads it back
after compaction instead of asking the user what happened, and reads
it once more at close-out to raise rulings and promote learnings.
Then it is deleted; nothing in it is the project record.
