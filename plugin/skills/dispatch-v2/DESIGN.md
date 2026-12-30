# dispatch-v2: design record

For humans developing this skill. Agents never load it. It covers
SKILL.md and `plugin/agents/builder.md`.

## What and why

Runs one phase from written to landed with one builder and one review
(bs-au40.7). The old dispatch reads in again for each story and reviews
each by itself, and its text had grown to over 2,000 lines. The owner
chose to write this one afresh beside it (docket c1824), and a trial
decides which stays.

## The run

- **One builder, one review of the whole,** the owner's choice on
  2026-12-30. No test-writer, green or arbiter (docket c1825).
- **A fresh agent at 250,000 tokens,** between stories. In the trial
  nothing got worse up to 259,000. The number stands once in the text.
- **The reviewers question the story** (docket c1826). They judged the
  code by the story and never saw the builder's calls, so a wrong story
  passed. What they are told of this stands in this skill's prompt to
  them; their own texts are unchanged, so the old dispatch reviews as
  before.
- **A lost builder is replaced without asking** (bs-6e11), as each
  finished story is committed.
- **The grant does not settle everything.** Under it a suggestion must
  not decide a landing, an open serious finding or a story that
  contradicts itself: a fresh reader showed that code nobody agreed to
  could else reach main.
- **A stuck story leaves its group** when the phase says its stories
  stand alone, as groups of bugs do (docket c1828).
- **Only the head that lands is checked,** not each commit of the branch.
  The old dispatch runs the checks on every commit after a squash. The
  builder has run them for each story, and main moves once.
- **The scripts are the old dispatch's,** used from its folder. They move
  here when it is retired.
- **Records are the ones docket's Work page reads,** through work-status.

- **Rules that a review or a walk through the commands showed were
  needed:** nothing uncommitted in the worktree before landing, as the
  checks pass on a file that main would lack; the base is written again
  after a rebase, or the squash rewrites others' commits; a conflict is
  solved by a rebase, as a merge meets it again; a stuck story's commits
  are kept on a branch; what fails on the new main is looked at there.

## Left out on purpose

- Running under another coordinator, forks, chains of several features,
  ruling beads and model tables. Each comes back only when a case shows
  that it is missed.

## The builder

One agent builds a phase's stories in order, so that what it read for one
story is there for the next. In the build trial (bs-au40.5) reading in
took most of the first story's context and each later story added
little.

Rules in force, and why:

- **One story per hand-back, then it waits.** Whoever started it decides
  when it goes on. It chooses nothing about when it is replaced.
- **It reads all the stories before the first test**, so a contradiction
  or a missing access comes up before work rests on it.
- **The story's words win.** It builds what they say and asks. Stories
  that contradict themselves or each other stop it.
- **The way of working is the trial's** (`6-words-win.md`): the plan
  questions, one rule at a time, a failing test first, the least code,
  tidy. With clear stories both trial builds passed all 531 hidden tests,
  with 0 of 41 and 1 of 43 conditions untested. A change to it is a
  change to what was tried.
- **What differs from the trial's text:** it takes several stories and
  hands back after each; one plan file per story; the search is the
  plugin's `script/guidance-search`; in Go it also loads go-red and
  go-green; the project's own checks and commit rules replace the trial's
  command; the hand-back has five fixed headings.
- **It knows nothing of who starts it**, or of what happens to its
  commits. How a phase is run is the coordinator's concern.
- **Sonnet, as in the trial.** `effort: medium` is what the other
  building agents use; the trial set none.
- **go-red and go-green are loaded with the Skill tool**, not preloaded,
  so a project in another language does not pay for them. Other
  languages get no list: the trial's builders had none.

Not proven by any run: that the agent hands back between stories, stops
on a contradiction, and loads the Go lists unprompted. The epic's trial
is what shows it.
