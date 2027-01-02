# dispatch: design record

For humans developing this skill. Agents never load it. It covers
SKILL.md and `plugin/agents/builder.md`.

## What and why

Runs one phase from written to landed with one builder and one review
(bs-au40.7). The dispatch before it read in again for each story and
reviewed each by itself, and its text had grown to over 2,000 lines. The
owner chose to write it afresh (docket c1824) and had the two tried on
the same phases (c1834). The old text is in git, up to 0.18.0.

## The run

- **One builder, one review of the whole,** the owner's choice on
  2026-12-30. No test-writer, green or arbiter (docket c1825).
- **A fresh agent at 250,000 tokens,** between stories. In the trial
  nothing got worse up to 259,000. The number stands once in the text.
- **The reviewers question the story** (docket c1826). They judged the
  code by the story and never saw the builder's calls, so a wrong story
  passed. What they are told of this stands in this skill's prompt to
  them.
- **A fresh reviewer reads each fix** (bs-56k4.1), and each later change:
  a resumed one had nearly always outlived its 5-minute cache, so its
  whole conversation, about 170k tokens, was paid for again. The reader is
  of the kind that found the fault, on the model its agent file sets,
  which is Opus. As it remembers nothing, it is handed the findings in the
  first reader's words and what the last one said of one still open, and
  `run.md` holds both for a session that starts again. Replayed on six
  past fix reads, 2027-01-02, fresh Opus and fresh Sonnet each objected
  where the resumed reviewer had and passed what it passed. Six reads cost
  $3.96 on Opus, $2.65 on Sonnet, $7.11 resumed. The owner chose Opus
  (docket c2164): Sonnet missed one `must` and graded another `should`.
  Do not retry Sonnet for fix reads on the count of fixes objected to
  alone. The replay was of the fix read only, with no trial of a whole
  run, and the new text was reviewed and not run. A one-hour cache was the
  choice had the replay failed.
- **A fix's reviewer gets the builder's reason only after it raises the
  line itself** (bs-56k4.1, the owner's words at docket c2167: no
  "heads-up"). It judges the fix with no account from the builder, and a
  fair reason still ends the finding before a fix is spent on it. This
  replaces bs-g5uw.5.3, which gave every fix reader the round's
  hand-back: a weak reason that no reader trips over is now checked by
  nobody, which the owner accepted. No reviewer is started because a
  mutant was left. Reviewed and not run.
- **A lost builder is replaced without asking** (bs-6e11), as each
  finished story is committed.
- **The grant does not settle everything.** Under it a suggestion must
  not decide a landing, an open serious finding or a story that
  contradicts itself: a fresh reader showed that code nobody agreed to
  could else reach main.
- **A stuck story leaves its group** when the phase says its stories
  stand alone, as groups of bugs do (docket c1828).
- **Only the head that lands is checked,** not each commit of the branch.
  The builder has run the checks for each story, and main moves once.
- **Records are the ones docket's Work page reads,** through work-status.

- **Rules that a review or a walk through the commands showed were
  needed:** nothing uncommitted in the worktree before landing, as the
  checks pass on a file that main would lack; the base is written again
  after a rebase, or the squash rewrites others' commits; a conflict is
  solved by a rebase, as a merge meets it again; a stuck story's commits
  are kept on a branch; what fails on the new main is looked at there.

- **Rules from the review of the takeover,** each with its case: an older
  run's ledger is read before a start, as docket's dk-92wf.10 had a built
  story on a branch whose name holds no bead id; the landing wants the
  project's full checks, as docket runs only a target for each commit; an
  agent's description names the phase alone, as docket counts costs by
  it; what is not fixed is kept on the phase, as an unattended session's
  last message is not read.

- **First whole phase, 2026-12-30:** docket's dk-7w3q, five stories, on a
  copy. A fresh reader would land the result, found no regression and saw
  its tests catch 4 of 4 planted faults; two narrow cases were wrong. A
  builder held about two stories before it was replaced.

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
  command; the hand-back has seven fixed headings.
- **In Go it deals with every line bs-mutate lists, before it commits**
  (bs-g5uw.5.1; the owner, docket c1915 and c1921): a test, removal, or a
  reason under **Mutants left**. A gap is cheaper to close while the code
  is being written than in a fix round. The run on the whole module
  counts, as other packages' tests catch some mutants, and is not
  repeated, as it takes minutes. bs-mutate refuses nothing: no score, no
  threshold, and when it cannot run the builder commits and says so,
  without leaving a command sandbox. How the tool works stays in its
  `--help`. The text stays short (bs-6064). One builder run on a small
  module with a line no test can fully catch did both runs and left it
  with its reason (2027-01-01).
- **It knows nothing of who starts it**, or of what happens to its
  commits. How a phase is run is the coordinator's concern.
- **Sonnet, as in the trial.** `effort: medium` is what the other
  building agents use; the trial set none.
- **go-red and go-green are loaded with the Skill tool**, not preloaded,
  so a project in another language does not pay for them. Other
  languages get no list: the trial's builders had none, and the list for
  them, generic-red, went with the test-writer (docket c1843). What it said
  is in the strategies, and the search finds it when asked.

In that first run it handed back after each story and loaded the Go lists
unprompted. When two stories contradicted each other it built one and
said so, where its text says to stop.
