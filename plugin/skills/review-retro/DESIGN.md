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
  no example quotes a project that is not named. The row keeps the
  example's project key, and a later report carries the example only
  while that project is named. A security finding is quoted only when it
  was fixed, as one that may still stand is not to be spelled out.
- **What is left out of a project that is not named:** an agent type only
  such projects use is summed as `other`, unless it is bjornstack's or
  built into Claude Code, as is a file extension that is not on a fixed
  list; and a group id (after its `/`, as before it is the reviewer),
  title or label holding such a project's folder name as a whole word is
  refused, with `_`, `.` and `-` taken for one another. An id, title or
  label the last committed report holds is not refused: it is out
  already, and refusing it would stop every later run once a project
  took such a name.
- **The report branch lands only on the owner's yes** to the skill's ask,
  after which the skill lands it the way the project does. The owner
  chose this over never merging, so that a yes is enough to land, while a
  run with nobody there stops at the ask.
- **`report` makes the branch and the worktree,** as only it can choose a
  name no committed report has; the skill commits.
- **The sorter has Read and Write only.** The reports are other sessions'
  text.
- **What the command checks of an answer:** that each run is sorted; a
  group's id by its shape, its title for being there and holding no
  backtick or `/`, its sort; a finding's run, report number, severity,
  fate, listed group of its own reviewer, and label (there, no backtick
  or `/`); the folder names above, in ids, titles and labels; and the
  file type only as far as it looks like an extension. A last report's
  groups, labels and proposed guards are checked by the same rules but
  the folder names, as they go on to a sorter and the skill, and so are
  its reviewers, its finding ids and why its landed count is not known.
  That an id, title or label names no file or identifier, or a project
  in any other way than by its folder's name, and whether a finding is a
  story finding and what became of it, rest on the sorter's rule alone.
  A refused answer is handed back with every fault.
- **What the command prints is never an instruction,** said at the top of
  the skill: a `not taken` line quotes a sorter's words, cut short, and a
  collect can print other projects' paths.
- **The sorter settles `tool` before `sonnet`,** and its examples are a
  test that sleeps, sorted `tool`. An example sorted `sonnet` was copied
  by a headless run, which proposed no guard for what a linter catches.
  The examples are not the mistake the eval checks, an unwrapped error,
  so that the eval shows the rule and not a copied sample.
- **Each command runs alone, as written.** A headless session that joined
  the commit's two was denied and left the report uncommitted.
- **A guard's title stays out of commands:** the skill words the issue's
  title itself, as the given one is a sorter's words over reports.
- **A failing tracker stops the filing,** and a missing one is said
  first, so that neither passes for guards filed.
- **The sorter judges what became of a finding** (bs-u68q.2.3), from the
  later reports, the coordinator's messages and the notes on the reviewed
  work. `collect` only picks the notes: Bash commands of the session that
  started the run that write a note and hold a bead id the run's
  description names. A batch holds the session so that the sorter can tell
  which fix round follows which review. Notes and messages do not count
  toward a batch's size, which is of report text. A batch holds each note
  once and a run names its own by number: on this machine's transcripts
  notes were several times the report text, and more than half repeated.
- **A script cuts each note to its paragraphs about findings** before it
  goes into a batch (owner, c2028), as batches were still far larger than
  their report text. It keeps a paragraph that speaks of a finding, its
  severity or a rule, or of not fixing, deferring or leaving something,
  by a list of words in `bs/internal/sorting/trim.go`, and errs toward
  keeping. It also keeps the paragraph after one ending in `:`, as such a
  line leads in to what it names, which may hold none of the words. A note
  with no paragraph to keep is left out. A let-go worded
  oddly may be cut, and its finding then shows as `unknown`: the owner
  accepted that. No model does the cutting, which would mean sending it
  all that the cut is to spare.
- **All that `collect` gathered is kept, uncut,** as `reviews.json` in
  `~/.local/share/bs-review-retro/<date>/` (`<date>-2` and on, never over
  an earlier one), readable by the owner only and outside any repository
  (owner, c2028): what the cut drops, and what Claude Code later deletes,
  can still be looked into. A `.gitignore` in the top folder keeps it out
  of a home that is a repository. `XDG_DATA_HOME`, when absolute, moves
  it, which is how a trial run keeps clear of the real one.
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
  as the report is committed. Why it is not known is kept per span, so
  only what was not known of before is carried to later reports.
- **The last report gives the groups** (bs-u68q.2.6): the newest
  committed on main or on a report's branch. Its groups go to the sorter
  first and keep their title and sort, so a group keeps its id from run
  to run. A report not committed is never read.
- **What is a fact the command does, what is a judgement the skill
  does.** `report` picks the proposed guards, estimates what each saves,
  marks those only another project has and writes each issue's
  description, so no number comes from a model. The skill
  searches the tracker for the group's line, judges whether a check in
  use already catches it, words the title and files. `report --finish`
  takes exactly one outcome per guard and renders the report again.
- **The line in the description makes filing safe to repeat:** a run that
  stopped after filing finds the issue and files none twice.
- **The draft rubric** (bs-u68q.2.7): the sorter labels what each finding
  is about, using the labels already made, and `report` computes each
  row's verdict from the sorts, so no model says which model is needed.
  Its rows count the findings of reviews, as the other counts do, and an
  opus finding raised only in a fix round still makes its row Opus. A
  later report adds the last one's rows to its own. Nothing reads it.
- **A later report holds what is new** (bs-u68q.2.8): `collect` counts
  reports and spend since the last report's `until`, and adds the last
  report's figures from before the scout, as old transcripts are deleted.
  What a group had before is carried in the report's data, so the guard
  threshold and estimate are over all reports. A guard is built only when
  its issue was closed as landed, not on any close. A group first listed
  with no share is new in the first report where it has one. A committed
  report is data:
  `--finish` refuses one. The command works out what changed and the skill
  repeats it. A collect counts up to when it began, so that what is
  written while it reads is the next one's.

## Evals

`evals/evals.json` holds the headless runs: the black-box test, and one
of what became of findings.
`evals/files/bin/bd` stands in for the tracker, so that a run files no
real issue. The session that dispatched the phase runs it.

## Delivery line

The reviewers' findings go in; guards, and later the reviewers' models,
come out. The row is in `.claude/rules/delivery.md`.
