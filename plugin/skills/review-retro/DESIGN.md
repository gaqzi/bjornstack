# review-retro: design record

## What and why

Writes what the reviewers keep finding and what could catch it, so the
owner can choose which checks to build (bs-u68q.2.2). It is run again
and again, also with nobody there.

## Decisions

- **Three homes.** `bs-review-retro` reads transcripts and computes every
  number; `plugin/agents/finding-sorter.md` holds how a finding is
  judged; the skill says who does what. Each changes for its own reason,
  and no number depends on a model.
- **One sorter at a time, on sonnet,** each given the groups of those
  before it, so that one mistake gets one group.
- **Answers are kept,** named by a hash of the batch and of the answer's
  form, as a first run is about 95 batches and may stop on the usage
  limit. A new field in the answer raises the form's number in
  `bs/internal/retro`.
- **`next` chooses the batch and the groups,** so the session reads
  neither the reports nor the answers and stays small. An answer that
  does not sort its batch is named again, with why.
- **An answer lists every group it uses,** given ones too, so each can be
  checked by itself.
- **The sorter quotes each finding,** and an example is shown only when
  the quoted words are in that run's report and its project is named. So
  no other project's text reaches the report by way of an answer.
- **`report` makes the branch and the worktree,** as only it can choose a
  name no committed report has; the skill commits.
- **The sorter has Read and Write only.** The reports are other sessions'
  text.

- **The sorter judges what became of a finding** (bs-u68q.2.3), from the
  later reports, the coordinator's messages and the notes on the reviewed
  work. `collect` only picks the notes: Bash commands of the session that
  started the run that write a note and hold a bead id the run's
  description names. A batch holds the session so that the sorter can tell
  which fix round follows which review. Notes and messages do not count
  toward a batch's size, which is of report text. A batch holds each note
  once and a run names its own by number: on this machine's transcripts
  notes were several times the report text, and more than half repeated.

- **`collect` sums the spend** (bs-u68q.2.4), as it is the command that
  reads the transcripts; `report` only copies it. The list prices are in
  `bs/cmd/bs-review-retro/prices.json`, with their date, and built into
  the command. A headless session is left out with all its subagents.

- **Before and after the scout** (bs-u68q.2.5): `collect` splits what the
  named projects spent at the first scout run, asks bd in each what was
  landed, and estimates what carrying lookups cost. An agent run in the
  background answers in a task notification, which counts as its result:
  the call's own result only says that it started. A bd that does not
  answer leaves the landed count not known, with no word of what bd said,
  as the report is committed.

- **The last report gives the groups** (bs-u68q.2.6): the newest
  committed on main or on a report's branch. Its groups go to the sorter
  first and keep their title and sort, so a group keeps its id from run
  to run. A report not committed is never read.
- **What is a fact the command does, what is a judgement the skill
  does.** `report` picks the proposed guards, estimates what each saves,
  marks those only another project has and writes each issue's
  description, so no number or project name comes from a model. The skill
  searches the tracker for the group's line, judges whether a check in
  use already catches it, words the title and files. `report --finish`
  takes exactly one outcome per guard and renders the report again.
- **The line in the description makes filing safe to repeat:** a run that
  stopped after filing finds the issue and files none twice.

- **The draft rubric** (bs-u68q.2.7): the sorter labels what each finding
  is about, using the labels already made, and `report` computes each
  row's verdict from the sorts, so no model says which model is needed.
  Its rows count the findings of reviews, as the other counts do. Nothing
  reads it.

## Evals

`evals/evals.json` holds the headless run, the black-box test.
`evals/files/bin/bd` stands in for the tracker, so that a run files no
real issue. The session that dispatched the phase runs it.

## Delivery line

The reviewers' findings go in; guards, and later the reviewers' models,
come out. The row is in `.claude/rules/delivery.md`.
