---
name: review-retro
description: Writes the report of what the reviewers of this machine's sessions keep finding and which of it a program could catch, commits it on a branch and asks to land it. Load when the owner, or what starts their sessions, asks for the review findings report or a review retro. Not for reviewing a change (quality-review) or for running a phase (dispatch).
---

# Review retro

One prompt runs the whole of it, also with nobody there. Ask nothing
until the report is committed. `bs-review-retro` computes every number
and writes the report; you only run it and hand its batches to the
sorter. Run its commands from the project the report is for, and do not
read the files it writes yourself.

If `bs-review-retro` is not found, say so and that it comes with
bjornstack's flake package (`packages.<system>.default` of
`github:gaqzi/bjornstack`), and stop.

## 1. Collect

Run `bs-review-retro collect`. Add `--name <folder>` for each folder the
prompt asks to name ("also name <folder>"), and `--projects <dir>` when
the prompt says where the transcripts are.

When it fails, say what it said and stop. What it prints names paths of
other projects: never copy one into a file that is committed, or into a
commit message.

## 2. Sort

1. Run `bs-review-retro next`. When it says `nothing left to sort`, go
   to 3.
2. Start one `bjornstack:finding-sorter` with the `batch`, `answer` and
   `groups` paths it printed, and the `not taken` line when there is
   one. Wait for it to end before anything else: each sorter uses the
   groups of those before it.
3. Run `next` again. When it names the same `answer` as before, start
   one more sorter for it, once, with its `not taken` line. When it
   names it a third time, stop: say what `not taken` says, and that no
   report was written.

Batches answered by a run that stopped part way are not named again.

## 3. Report

Run `bs-review-retro report`. When it says runs were not sorted, go back
to 2 once; when it then fails again, or fails for any other reason, say
what it said and stop.

It prints the report's name, its branch and its worktree, and leaves the
main checkout alone.

## 4. Commit and ask

In the worktree, commit the two files of the report, and nothing else:

    git -C <worktree> add docs/review-findings
    git -C <worktree> commit -m "Add the review findings of <name>"

Then ask to land the branch, in the way the session has for asking; with
no other way, end your last message with the question. Never merge or
push.
