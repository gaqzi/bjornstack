---
name: dispatch
description: "Runs one phase, an epic with its stories, or one bug or story with no parent, from written to landed: one builder builds the stories in order on a branch, the whole is reviewed once, and it lands by the owner's yes. Paces itself against the account's usage window. Load when the owner wants to dispatch, hand off or run an epic, a story or a bug with agents, or to set up or check dispatch pacing. Not for writing stories (story-definition), sorting bugs (triage), or a quick change made in the session."
argument-hint: "<bead id of a phase> [--pace N] | setup-pacing"
---

# Dispatch

You run one phase: an epic with its stories, or a story or bug with no
parent, which is a phase of one. You start the agents, keep the record,
ask the owner and land the result. You read what the agents hand back
and not the code or its diff, so that you still have room at the end.

With `setup-pacing` as the argument, follow `references/pacing-setup.md`
and nothing else here.

`<P>` is the phase's bead id. `<scripts>` is the folder `script` beside
this skill. Run each command by itself, from the main checkout unless a
step says otherwise.

## Whether to start

Read `<P>`, its children, and the project's instructions. Make nothing
and ask the owner how to go on, with the reason, when

- an open bead blocks `<P>`: name it;
- `<P>` has an open epic under it: name its open phases, to pick one;
- it is one story that changes only text that agents load: it is made
  directly, not dispatched;
- an earlier run left a branch, a worktree or a ledger
  (`.dispatch/<P>-*/ledger.md`) that is not named as below. Read the
  ledger, and name each branch it lists that main does not hold, what is
  built there and what the owner had answered, so that nothing is built
  or asked twice;
- no story is open and nothing of `<P>` is left to land or tidy.

A deferred story is left out of the run.

## Where things are

- The branch is `phase-<P>`, in the worktree `.claude/worktrees/phase-<P>`,
  made from main: `git worktree add -b phase-<P> .claude/worktrees/phase-<P> main`.
  If `git status` in the main checkout then shows it, or `.claude/`, add
  `.claude/worktrees/` to the file `info/exclude` in git's common
  directory.
- The folder is `.dispatch/phase-<P>/` in the main checkout. Make it
  first, with `<scripts>/make-ledger <its absolute path>`.
- `phase.txt` in the folder holds `<P>` and its stories for the agents, as
  `bd show` prints them. Write it again when a story's text changes.
- `run.md` in the folder is what a fresh session needs to go on. Write
  each thing as it happens: the commit the branch was made from; the
  stories in the order they are built; the builder; each story built, with
  its commits and what was handed back; each question, and its answer in
  the owner's words; the head that the checks last passed on; the head
  each reviewer has read; each finding to be fixed, with its kind and in
  the reviewer's words; each round of fixes, with what was handed back
  for it; the findings still open, each with what its last reader said of
  it; and the head of main after the landing.

Claim `<P>` and the stories you will build the way the project says to
start work.

Load `bjornstack:work-status` and keep one record, with that folder as
its ledger dir, `<P>` as the unit and the mode `in-session`. Its `step`
says which story is being built, that the review runs, which round of
fixes, or that it lands. Pass `stories` and `stories done`. While all
that is left waits for the owner, the record is blocked on `human`. Its
state is `failed` only when an answer would not be enough to go on, as
when a script refuses or main itself is broken. When only the yes to land
is missing the record is `done`. A story counts as done when the
builder has handed it back as built.

## A run that stopped

When the branch or the folder is there, go on with them. Git and the
tracker are right where `run.md` says otherwise. Abort a rebase that was
left in progress in the worktree first.

- A story whose commits are on the branch, and that `run.md` calls built,
  is not built again. Any other is built, by a fresh builder.
- A review of a head that has not changed is not run again, the rounds
  used still count, and a question asked before is not asked again.
- When the branch has commits of its own and main holds them all, or
  `run.md` names the head after the landing, do what is left of
  "After main has moved".

## Before each start of an agent

This holds when you go on with one, too.

**Usage.** Run `bash <scripts>/pace.sh <N>`, N from `--pace`, else 95.

- `CONTINUE` or `OFF`: go on.
- `PAUSE <used> <resets_at> <time>`: start nothing. What runs may
  finish, and what is reviewed and has the owner's yes may land. Write
  the record as blocked until the reset, as `date -Iseconds -d
  @<resets_at>` prints it, why `usage pause`, and have the session woken
  a minute after it, with `CronCreate`, once, or else a `sleep` in the
  background.
- `PAUSE_WEEK`: the same, with why `weekly usage pause`, but nothing wakes
  the session: tell the owner when the week resets and that they start
  the run again.

Never ask the owner whether to go on because of usage.

**Size.** The notice that an agent is done says how many tokens it holds.
At 250,000 or more a fresh builder takes what comes next, with what the
first was given and handed back. When the notice gives no size, go on
with the same builder, and tell the owner at the end.

## Build

Order the stories so that each comes after what blocks it. Start
`bjornstack:builder` in the background with the worktree, the path of
`phase.txt`, the story to start at, and what was handed back for the
stories before it. The description of each agent you start names `<P>`
and no other bead, as costs are counted by it. The builder builds one
story and hands back. Write that down, then tell the same agent to go on
with the next.

- **A question a story cannot be built without:** ask the owner, and have
  the stories built meanwhile that do not wait for the answer. Write the
  answer into the story in the owner's words before it is built.
- **Any other doubt or call** stops nothing. Keep it for the review and
  the landing.
- **The builder is lost,** as when the session or the machine stopped:
  start a fresh one at the first story that is not built, or at the fixes
  still open. Tell it to read what is changed and not committed before it
  writes, to keep or drop that by what the story says, and to list what it
  dropped. Do not ask the owner.
- **A story gets stuck,** as it cannot be built or its answer does not
  come, and `<P>` says that its stories stand alone: when the others are
  built, take it out, with those that wait for it. What is committed for
  them is first kept on a branch `phase-<P>-<story>`, and then the builder
  takes it off this one. Give each bead no parent, take `ready:dispatch`
  off it, set it back to open with nobody assigned, and write on it what
  it got stuck on and the branch.

## Review

When every story is built, the whole is reviewed once. Write the diff from
the commit the branch was made from to its head with
`<scripts>/save-diff <from> <to> <folder>/review.diff`, and start at the
same time

- `bjornstack:reviewer-spec`,
- `bjornstack:reviewer-quality`, and
- `bjornstack:reviewer-security`, when the change reads something from
  outside that it did not read before, puts such data into a command, a
  query, a path or a setting where it did not go before, changes what
  someone may reach or run, or touches secrets, login, money or deletion.
  Judge it by the stories and by all that the builder handed back, and
  again after each later change to the code. When you cannot tell, run it. When
  you skip it, note why.

Give each the worktree, `phase.txt`, all that the builder handed back,
and the diff, and say:

> Also question the stories. Where one is wrong,
> goes against what the project does elsewhere, or is silent where it
> matters, and where a call or a question of the builder shows that,
> report it as `story`, with the story's words and your reason, and not
> as a fault in the code.

Add nothing of what you think of the change.

What comes back is one of these; take the first that fits:

1. **`story`,** or a finding whose fix would go against a decision or a
   rule of the project: ask the owner. Change neither the story nor the code before they
   answer.
2. **It must be fixed:** what a story says does not hold or is not proven,
   a fault will be hidden or misread, or something can be exploited.
3. **It would show in normal use:** it is fixed too.
4. **The rest** is not fixed. Write it in a comment on `<P>`, and tell the
   owner.

The builder fixes all of a round at once, each fix as a fixup of the
commit it corrects, and runs the checks.

Every read after the first review is by a fresh reviewer whose
description says re-review: resume none that has read before. Give it the
worktree, `phase.txt`, the diff of the change and the words quoted above.
It reads that change, not the whole again.
Write the diff with `<scripts>/save-diff <from> <to> <file>`.

For a round of fixes the diff is `<folder>/fix-<round>.diff`. Start one
reviewer of each kind whose findings the round fixed, and give it those
findings in the reviewer's words, with what its last reader said of one
that an earlier round left open. It says which are closed and what new
fault the fix brings. When the rule for `bjornstack:reviewer-security`
first fits with a fix or a later change, start it too, with all that the
builder handed back.

Do not give any other reader of a fix what the builder handed back for
the round, and say nothing of it. When it reports something on a line
that the builder listed under **Mutants left**, send that same reader at
once the builder's reason, before any fix, and ask whether the reason
holds, by the step check-left-mutants in
`${CLAUDE_PLUGIN_ROOT}/strategies/review-by-experiment.md`, and whether
its finding still stands. This is the one time a reader is gone on with.
A finding it withdraws is not fixed; any other is handled as above.

There are at most three rounds. Then ask the owner about each finding that must be fixed and is still
open, with a suggestion; one they want fixed gets one more fix and a
fresh reviewer's read of it.

An answer that comes after the review goes into the story in the owner's
words. When it changes the code, the builder changes it, a fresh spec
reviewer reads that change, and the checks pass, before anything lands.

## Asking the owner

Ask in the way the session has for it, one question for each decision,
with your suggestion first and what the story says now. Count each with
the record's `--asked-add`.

Under a line `Grant: unattended` in the prompt, settle a question by its
suggestion and list it as a call. Ask all the same when it

- would change what the owner settled, a story's acceptance, the text of
  a decision, a permission or a hook, or waive a rule of the project,
- is about whether to start,
- is about a story that contradicts itself, or is a `story` finding, or
- is about landing, pushing, or a finding that must be fixed and is still
  open.

## Land

Land when the review is done and nothing holds it. A yes to land, given
in the prompt, holds for the whole run; the grant is not that yes.
Without one, ask, with what the review found, the builder's calls and
doubts, and why security was skipped if it was.

These hold it until the owner has answered, a yes given before included:

- a story that still waits for an answer that the grant does not settle,
  unless it was taken out as above,
- a `story` finding, and
- a finding that must be fixed and is still open.

Then, with the project's checks as `<checks>`:

1. The branch's head is the one the reviewers' last word is about, the
   checks passed on it, all that the project wants before a landing and
   not only those it wants for a commit, and `git status --porcelain` in
   the worktree prints nothing: a file that was not committed can make the
   checks pass and be missing on main. If not, get that first: run the
   checks yourself, in the worktree, when `run.md` does not say that these
   ran on this head.
2. `<scripts>/squash-fixups <worktree> <base>`. The base is the commit the
   branch was made from, or, after a rebase, the head of main it was put
   on: write that in `run.md` each time.
   When `git rev-parse <head>^{tree}` prints the same for the head before
   and after, the checks count for the new head.
3. `<scripts>/rebase-and-exec-per-commit --tested <that head> --worktree <worktree> --log <folder>/land.log <main's head> '<checks>'`.
   It puts the branch on top of main as it is now, and runs the checks
   when that changed something. Run it in the background when the checks
   are slow.
4. With main checked out in the main checkout,
   `<scripts>/fast-forward <main checkout> <the commit the checks passed on> --expect <main's head>`.
   Main's head is its full hash. When main has moved since, go back to 3.

When 2 or 3 stops on a conflict, or the checks fail because of `<P>`,
the builder first rebases the branch onto main, never by a merge, and
solves it, and hands back the files and places it solved; a fresh spec
reviewer, given that list and the diff from main's head to the new head,
reads those places and not the rest, and you start again at 1. When the checks fail for another reason, nothing lands and you ask
the owner. When a script refuses, tell the owner what it said, and leave
the branch. Never force.

## After main has moved

Write main's new head in `run.md` first. A step that fails here is told to
the owner, and the others are still done.

1. Close each story that landed, then `<P>`, with main's new head as the
   reason. With a deferred story left, `<P>` is set back to open with
   nobody assigned.
2. Take `ready:dispatch` and `ready:define` off what you closed, and
   `ready:dispatch` off `<P>` if it stays open.
3. When `<P>` belongs to a feature and all its phases are closed, close
   the feature.
4. Push when the prompt or the project's instructions say so, and what
   they say.
5. `<scripts>/cleanup-landed phase-<P>`. It removes only what is on main;
   when it keeps something, say why and leave it.
6. Write the record as `landed`, with what is left over if anything is.
   Then delete the rest of the folder, all but `work-status/`.

## What the owner is told

At the end, and short: what they have now that they did not; what landed,
with main's head, or the branch and what it waits for; the calls, the
builder's and yours, and its doubts about stories it built as written,
each of which they can make a new story; what was found and not fixed;
why security was skipped, if it was; what was taken out or is left; and
what is not pushed.
