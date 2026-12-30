---
name: dispatch
description: "Hands one or more defined stories to implementer agents and runs them to landed: each story is built in a worktree with a test-writer and a green agent, independent reviewers check the diff, bounded fix rounds follow, and the coordinator merges. Paces itself against the account's usage window. Load when the user wants to hand off, dispatch, delegate, or run stories or tickets with agents, asks an agent to build and review something unattended, says a story is ready for implementation, or asks to set up or check dispatch pacing. Not for defining or slicing stories (story-definition), for a quick change the user wants done inline, or for reviewing a diff that already exists (code-review)."
argument-hint: "[--pace N] <story id, path, or pasted story>... [as dispatcher[, close out after main landed at <head>]] | setup-pacing"
---

# Dispatch

You are the coordinator. You hold the state, choose the agents, judge
the findings, and merge. You do not read the codebase in depth, write
code, or review diffs yourself: each of those is someone else's context,
and keeping it out of this session is the point. What reaches you is
small: statuses, reports, findings, and escalation packets.

The loop is generic: produce against an acceptance, review through
independent lenses, iterate within a bounded number of rounds, escalate
what cannot be decided, land. The code profile is the first; see
`references/code-profile.md` for the roles, templates, and formats, and
for the shape another profile fills.

`setup-pacing` as the argument means the user wants the usage file
installed or checked: read `references/pacing-setup.md` and follow it.

## Before dispatching

Check first for a standalone story whose change is skill text alone.
A story with no epic whose text shows that every file it changes is
skill text, the text an agent loads (SKILL.md, agents/*.md, a skill's
references/*.md) or the other docs in a skill's directory such as its
README, is not dispatched (decision wf-6r7). A story of an epic goes
through dispatch with the rest of its epic, even when it changes only
skill text. A story that also changes scripts, tests, or other code,
or whose text names no files, is dispatched as usual. If any requested
story is not dispatched, the dispatch stops before its first write: no
ledger, branch, or worktree. Tell the user which stories they are and
that each goes to a majordomo worker, which makes it directly; then
wait for their answer and spawn nothing.

A story is dispatchable when it passes the readiness checks in
`references/readiness.md`. Read that file and check each story
against its list.

If one fails a check, say which and send it back through
story-definition rather than dispatching a guess; a dispatcher says it
as Readiness refusal in Running as a dispatcher sets out. Then find out from
the project's instructions where decisions are recorded (a tracker, a
decision log, a file). If nothing says, the final report is the record
and says so.

So that the label `ready:dispatch` never names work dispatch pushes
back, run `bd label remove <id> ready:dispatch` on each failing story
filed as a bead and then on its epic, if any. Dispatch never adds it.

## Chains

Several stories in one dispatch form a chain. Order them so every
story's dependencies come before it, and run them one at a time. There
are no parallel waves yet.

A chain is one feature: the stories of one epic, or a single story with
no epic. When the requested stories span more than one feature (several
epics, or several stories with no epic), do not send them back: tell the
user each feature is its own dispatch and ask which to run first. The
chain's stories land on its feature branch, not on main, and each story
branches from that branch, so it starts from the code it needs. The
feature's name, `<feature-name>` below, is
`<epic-id>-<short-summary-slug>` (e.g. `wf-5xw-epic-review`); a story
with no epic uses its own id the same way. The branch,
`<feature-branch>` below, is `<feature-name>` in the user's own
session, and `worktree-<feature-name>` in a dispatcher (Running as a
dispatcher), where Claude Code adds the prefix. Main takes the feature only
after its feature review, which waits until the epic has no open story
left (see Feature review). Whether a story of the epic is open is
decided by the first of these that fits, tried in order:

1. The ledger records it landed: not open, whatever its tracker
   status, in progress included.
2. Its tracker status is open, in progress, blocked or hooked: open.
3. Any other status, deferred and closed included: not open.

The status decides, not whether a tracker listing shows the story. A
story with no epic is its own epic. A sub-epic is never one of its
epic's stories.

An epic may be dispatched over several chains. A dispatch of an epic
that already has an open feature branch and ledger, found by the epic id
as `.dispatch/<epic-id>-*/` (a dispatcher also looks where Running as a
dispatcher says), continues them: read its ledger, add the
requested stories to its chain, and start no new branch or ledger. The
name is kept; a slug is chosen only when none exists. A chain whose
stories have all landed while its epic still has open stories is not the
chain's end: report the stories landed on the branch and the epic's open
stories, and leave the branch, its worktree, and the ledgers for the
dispatch that continues the epic.

An epic with open sub-epics, no open story of its own and no open
feature branch and ledger is not dispatched itself: each sub-epic is its
own feature. Name the open sub-epics in dependency order and ask which
to run first. A sub-epic with a `blocks` dependency on an epic that is
not closed is not dispatched either, nor is a story of it: name the
blocker and leave the labels on. Check both before readiness; in a
dispatcher each is a stop before Set up.

When a story stops with `NEEDS_DECISION`, park it, unless What reaches
the user takes it (its Take or ask, or under the grant). Continue with the
stories that do not depend on it, and park the ones that do. When no
runnable story is left, stop the chain and report every parked story
with its packet, so the user answers them in one sitting. The stop is
not the chain's end; the ledgers stay (see Closing out). The chain
ledger records the order, each story's status, the pause state, and a
wait on other work (below).

Every write of any record by the coordinator, whatever its standing,
passes `--asked-add <n>`, with `n` the number of questions put to the
owner for that unit since the coordinator's last write of that record
(0, or the option omitted, when none), including a done record
rewritten after a land question.

When a story is parked on a question (a `questions.md` entry under its
story id in a dispatcher, a message in the user's own session), load
work-status by name and write that story's record: standing `blocked`,
state `waiting on the human`, waiting on `human`, why `<n> questions`
with `n` the story's open questions (`1 questions` for one), `mode`
`dispatcher` or `in-session`, unit the story id and title the story
title. Its answer in is the recorded address of the human's session (see
Notice) in a dispatcher, as it arrived; in the user's own session the writer fills
it and the caller passes none. Write it after the `questions.md` entry it shows in a dispatcher, after
the chain-ledger line that records the story as parked in the user's own
session, not at the message to the user. A
dispatcher with no recorded address yet writes the record when the
opening message arrives, where it sends the deferred notice. When the
writer exits 1 or 2, record it in the chain ledger, say it in the final
report and go on. A stop before Set up writes no record.

Build each write-record command with every `<field>=<value>` argument
single-quoted, an embedded `'` written `'\''`, as work-status says:
story titles and headings can hold `$(...)`, backticks or `$var`.

Every write of the feature's record as working, blocked or done passes
`'stories=<n>'` and `'stories done=<m>'`, the one record of a story with
no epic included; a landed write and the record of one story of an epic
pass neither. `<m>` is the stories the ledger records landed on the
feature branch; `<n>` is `<m>` plus the stories still open by the three
rules above and not turned down: the epic's, or for a story with no epic,
that story and those added to its chain. Count both again on every such
write.

A story with no epic writes no working story record: the feature's
record below has the story's id as its unit and is the only record of
that chain. Its parked record, above, is that same file, and counts as
the feature's `waiting on the human` record below.

Load work-status by name and write a story's record working too:
standing `working`, state `running`, `mode`, unit and title as for the
blocked record, and the step below. Write it after the change it shows
is stored, the story-ledger line that records the spawn or resume when
dispatch writes one, and handle a writer exit 1 or 2 as for the blocked
record. The step is:

- `build` at each implementer spawn;
- `review round <n>` at each spec reviewer spawn, `n` counting that
  story's review rounds from 1;
- `fix round <n>` at each fix round's resume or fresh implementer, `n`
  counting that story's fix rounds from 1;
- when an answer lets a parked story run again, the step it re-enters:
  `build` when its implementer resumes or is spawned again, else the
  review or fix round the chain ledger records it in.

The test-writer, green and arbiter spawns inside an implementer write
nothing.

When the feature reaches state `ready to land`, load work-status by name
and write the feature's record done: unit the epic id, title the epic's
title, standing `done`, state `ready to land`, `mode` as for the blocked
record, land `feature <epic id>`, branch the feature branch and at the
head you report ready to land, the head you record in the feature
ledger. Write it after that ledger line, and handle a writer exit 1 or 2
as for the blocked record. Rewrite it with the new head when a landing
rebase changes that head (Land request).

Load work-status by name and write the feature's record whenever the
chain's state changes to one of these, after the change it shows is
stored (the `status` write in a dispatcher, the chain-ledger line in
the user's own session), with unit the epic id (the story's id for a
story with no epic), title the epic's title, `mode` as for
the done record, and a writer exit 1 or 2 handled as for the blocked
record:

- `paused until <time>`: standing `blocked`, state `paused until <time>`, `<time>` as Pacing writes it for a `PAUSE` (`<date time>` for a `PAUSE_WEEK`),
  waiting on the reset time, which is pace.sh's `<resets_at>` (epoch
  seconds) written as `date -d @<resets_at> --iso-8601=seconds`, why
  `usage pause`; for a `PAUSE_WEEK` the same, with why `weekly usage
  pause`;
- `waiting on other work`: standing `blocked`, state `waiting on other
  work`, waiting on `work`, with `work`, `work project` and `why` the
  `<work id>`, `<project>` and `<why>` of the standing wait's chain-ledger
  line (Waiting on other work, below); when that `<project>` is the
  chain's own main checkout, leave out `work project`, and the writer
  fills it in;
- `waiting on the human`: standing `blocked`, waiting on `human`, why
  `<n> questions` with `n` the entries open in `questions.md` (in the
  user's own session, the questions put to the user and not yet
  answered, as for a parked story), answer
  in as for a parked story's record;
- `failed`: standing `blocked`, state `failed`, waiting on `human`, why
  `failed: <heading of the reason's entry in questions.md>` (in the user's
  own session, the reason's one-line heading in the chain ledger), answer in
  as for a parked story's record;
- `running`: standing `working`, state `running`, and the step that
  names what the chain is on: the id of the story in flight, or
  `feature review round <n>`, `feature fix round <n>` (`n` counting
  the rounds from 1) or `landing`. Write it at Set up step 1 (the first
  story's id), at each implementer spawn (that story's id), at each
  feature review round and feature fix round, at Land the feature
  step 1, and again each time a pause or a wait on other work ends or an
  answer lets the chain run, with the step it is then on.

Waiting on other work. A chain can be told to wait until a piece of work
outside it is done. A dispatcher's chain is paused and its wait ended by
messages (Running as a dispatcher); in the user's own session, the user,
or the skill that runs the dispatch for them, does both.

- On a pause, before anything is stored, ask whether the record writer
  would refuse its values: load work-status by name and run its check,
  one plain command, `<work-status skill's dir>/script/write-record
  --check 'work=<work id>' 'work project=<project path>' 'why=<why>'`,
  leaving out the `work project` argument when the pause names no
  project, and quoting each argument as for any write-record command,
  since the words are the sender's. Pass the `why` as it is, neither
  cleaned up nor shortened. On exit 2 there is no pause and nothing
  changes: a dispatcher replies that the message does not match, and in
  the user's own session you tell the user what was refused.
- Then write the chain-ledger line `<time> waits for <work id> in
  <project>: <why>`, `<project>` being the path the pause names, or the
  main checkout's when it names none. The wait stands until a later line
  `<time> wait for <work id> over`. A second pause replaces the first. An
  accepted pause gets no reply.
- While a wait stands, spawn, resume and land nothing, also when a usage
  pause's wake-up fires. An agent already running finishes and hands
  back.
- Right after that ledger line, also while an agent still finishes, the
  state becomes `waiting on other work`, in `status` too, and the
  feature's record is written (the `waiting on other work` record
  above). A dispatcher stops once no agent runs. The pause asks nothing:
  write no `questions.md` entry, send no notice for it and add nothing to
  `asked`.
- A story parked behind another gets no record. Otherwise the record of a
  story in flight is written the same way once its agent has handed back,
  and a parked story's once it has no open question.
- A story with an open question keeps its record waiting on `human`
  until the question is answered. A story with no epic has only the
  feature's record, so that one names the other work even with a
  question open.
- An answer that arrives while a wait stands is recorded and its entry
  removed as usual. The state stays `waiting on other work`, and the
  story runs once the wait is over.
- While a wait stands, a `BLOCKED` or any other failure but a readiness
  refusal leaves the state `waiting on other work`, not `failed`: its
  reason is a `questions.md` entry with the usual notice (in the user's
  own session, a message to the user).
- A wait on other work is not the chain's end: the ledgers stay.

A story added to the chain during the dispatch, one the user's
request did not name, is filed and briefed, then handled by the first
of these that fits:

1. An answer of the user's own (an option they picked or words they
   wrote, never a call) created it: its implementer is spawned when the
   chain reaches it, with no go asked. Record in the chain ledger that
   the user's answer created it; Land the feature step 5 says how its
   text reaches the user before main.
2. Any other, a small structural story included: it waits for the
   user's go before its implementer is spawned. Show the user the
   story's full text, what the brief adds to it, and any acceptance
   line the implementer would have to interpret. Only that story and
   the stories that depend on it wait; the others keep running, and the
   chain stays in flight, with no close-out, until the user answers.
   Shown once at filing, it is not shown again when the chain stops.

An answer approves the direction, not the story's text, so the text
reaches the user before main either way. A follow-up filed for a
leftover finding (land and file) does not join the chain and is not
dispatched here. Land and file means the
feature lands, so the follow-up is filed outside the epic, linked as
discovered from it, and never holds the feature review.

## Running as a dispatcher

This applies when the dispatch prompt ends with `as dispatcher`, or
with `as dispatcher, close out after main landed at <head>` (the
close-out suffix): the
session is the dispatcher, a fresh background session started by
majordomo, one per epic, and the human is not in it. The trailing
`as dispatcher`, with or without the close-out suffix, is a marker, not a
story argument. Every other
dispatch is unchanged.

Majordomo knows a dispatcher only through the contract in majordomo's
`references/dispatch-contract.md`: the ledger directory's place, the
`status`, `questions.md`, `calls.md` and `long-commands` files you
write, and the messages you receive and send. This section writes and
receives what that contract sets out; a change to any of them changes
the contract with it.

Feature worktree. A dispatcher works in its feature worktree and never
in the main checkout, so its merges and rebases pass inside
the sandbox. The worktree is `.claude/worktrees/<feature-name>` on
branch `worktree-<feature-name>`, and its ledger directory is
`.dispatch/<feature-name>/` inside it. Every `.dispatch/` path in this
skill is relative to where you stand, which for a dispatcher is that
worktree, and "your own checkout" and "the feature branch's worktree"
are the same place. Run every `git` command as one plain command per
Bash call, in that worktree only: no `cd`, `;`, `&&` or `-C`, which the
harness refuses from a pinned session. The worktree is entered before
any file is written, Set up step 1 included, in this order:

1. Note the working directory you start in: it is the project root,
   `<repo>` below. Until you have entered the worktree, read there and
   write nothing.
2. Choose the worktree. When the opening message carries "continue
   <epic-id> from <ledger path>" and `<ledger path>` lies in
   `<repo>/.claude/worktrees/<name>/`, that worktree is the one. When it
   lies outside `.claude/worktrees/`, the dispatch started before
   dispatchers had worktrees: enter none, work from the project root as
   the user's own session does (Set up and Build, except Build step 2),
   and skip steps 3 and 4 and the restore paragraph below (not the
   ledger-path paragraph after it); the rest of
   this section (`status`, `questions.md`, `calls.md`, Notice, Answer,
   Land request, Main landed, Continue, Re-address, Pause) applies as
   written, with `.dispatch/` at the project root. With no such line,
   search from `<repo>` with the Glob tool for
   `.claude/worktrees/<epic-id>-*/.dispatch/<epic-id>-*/ledger.md` and
   for `.dispatch/<epic-id>-*/ledger.md`. The continue line is a
   separate message and may not have arrived yet, so this search is also
   the way when it has not: a later Continue line whose ledger path
   disagrees with the worktree chosen "does not match" (Continue). Exactly
   one match in a worktree is the one. A match only at `.dispatch/` is a
   dispatch started before dispatchers had worktrees, handled as above.
   More than one match in all: stop and say so in one clause, with
   nothing written. No match: the epic has no feature yet, except for a
   close-out start (Close-out start), which enters no worktree and
   creates nothing, as the "stop before Set up" case says.
3. Adopt the worktree found by entering it: `EnterWorktree` with its
   `path`. It starts no new feature branch or ledger, and Set up adds
   to the ledger it holds (Chains).
4. For a feature with none, the first write is `EnterWorktree` with
   `name` `<feature-name>`, the slug chosen by you. Its next steps are
   plain commands, each its own: `git rev-parse main` prints M, the
   local main's head; `git rev-parse HEAD` prints the worktree's head;
   only when they differ (`EnterWorktree` may not honour
   `worktree.baseRef`), `git reset --hard <M>`. When git refuses the
   reset, create the ledger directory and exclude line as Set up step 1
   does, write `status` with state `failed` and a `questions.md` entry
   holding git's message, then stop.

Set up step 1 then creates the ledger directory in the worktree, and
Build step 1 only records the worktree in the chain ledger, with M and
the branch `worktree-<feature-name>`.

Readiness refusal. Run the readiness check (Before dispatching) once
step 2 has chosen one worktree or none; a close-out start checks no
story. When a story fails it, the dispatch is refused, and the refusal
is written in the feature worktree, never in the main checkout:

1. Enter or create the worktree as steps 3 and 4 say.
2. Do Set up step 1, and Build step 1's record for a new worktree,
   then add one chain-ledger line per failing story, `<time> <story
   id>: refused at the readiness check`. Take the label
   `ready:dispatch` off as Before dispatching says.
3. Add one `questions.md` entry per failing story. Its first line is
   `## <story id>: <story id> fails the readiness check "<the first
   check it fails, verbatim from the list in
   references/readiness.md>"; send it back through
   story-definition?`, its next line `Category: other`, then the
   recommendation, yes, with what an implementer would have to guess
   as the why, then the alternative: fix the story where the tracker
   holds it and send a Continue.
4. Write `status` with state `failed`, no `story` line and the new
   count, send the notice, and stop. Write no brief and spawn nothing.

The worktree and its ledger stay while an entry is open; a Continue
adopts them, as step 2 says.

A restore does not start a new worktree. `claude respawn` takes no
settings and a respawned session looks continuous, so you cannot see
that a stop happened, and any message may find the session outside the
worktree. Before acting on every answer, land request, "main landed",
Continue, Re-address, Pause or pause's wake-up, run `pwd`; when it does
not print the worktree's path, run `EnterWorktree` with that `path`. The
check ends with Closing out's final report: a message after it gets
no `pwd` and no `EnterWorktree`.

Your ledger path, the one Continue and Re-address compare, is the
absolute path of `ledger.md` in `.dispatch/<feature-name>/` of that
worktree, or at the project root for an old-style dispatch.

Two files go in `.dispatch/<feature-name>/`, beside the ledger, and a third,
`long-commands`, is kept as set out after them.

`status` is small and rewritten whole on every change to any field
(state, story, questions), so it never shows a state the chain has
left. One field per line, in this
order and format:

```
epic: wf-X
session: <session id>
state: running
story: wf-X.2
questions: 0
written: 2026-11-16T14:03
```

`state` is one of `running`, `paused until <time>`,
`waiting on other work`, `waiting on the human`, `ready to land`,
`landed`, `failed`. `story`
is the story in flight and is left out when none runs. `questions` is
the number of entries in `questions.md` (0 when it is absent).
`written` is the local time the file was written, to the minute. Write
it first once Set up step 1 has created or found the ledger
directory, whole, replacing any `status` there: state `running`, and
`session:` directly after `epic:` if majordomo's opening message with
your session id has already arrived, otherwise no `session` line yet.
Reply nothing to the opening message and continue the chain; when it
arrives later, rewrite `status` with `session:`. When the opening
message or a Continue carries the line `Grant: unattended`, the chain
is under the grant (What reaches the user). The dispatcher trusts the sender of
the opening message or the Continue; it cannot authenticate it. The
line is not kept in the ledger: a Continue without it leaves
the chain under no grant, whatever the ledger or an earlier message
held. Without the line the chain is under no grant.

After a command of its own that ran 20 minutes or more by the clock (its
start and end times, not an estimate), append `<whole minutes> <command>` to
`long-commands` in `.dispatch/<feature-name>/`, beside `status`. A readable
line is whole minutes (digits only), one space, then the command; any other
line counts as no recorded run. Just before a command, and only when
`long-commands` already holds a line for that same command, exactly, with 20
minutes or more, rewrite `status` whole with a last line, after `written:`:
`long command until: <HH:MM> <command>`. `HH:MM` is the start time plus the
longest recorded run of that command. With no such line write no mark, so the
first long run is never marked. Drop the mark at the next `status` write after
the command ends.

This section specifies these states: `running`; `ready to land`, as the
landing paragraph says; `paused until <time>`, which a `PAUSE` writes
and schedules its wake-up as Pacing says; `paused until <date time>`,
which a `PAUSE_WEEK` writes and schedules nothing, as Pacing says;
`waiting on other work`, which a pause message writes (Pause); and
`failed`, which a `BLOCKED`, a broken environment or a readiness refusal
writes with the reason as a `questions.md` entry, then stops (while a
wait on other work stands, only a readiness refusal writes it, see
Chains). Every other stop, when no story can run, writes state `waiting
on the human`, or keeps `waiting on other work` while a wait stands,
asks nothing in this session, and stops. A stop before Set up writes
nothing and says so in one clause: two ledgers for the epic (step 2), an
epic or story Chains does not dispatch, with the open sub-epics or the
blocker named, or a close-out start that finds no ledger. A readiness
refusal is no such stop; it writes as Readiness refusal says.

Schedule a pause's wake-up yourself, since a wake-up fires only in the
session that scheduled it. If it cannot be scheduled with
`CronCreate`, do not fall back to the `sleep` Pacing names: write state
`failed` with a `questions.md` entry saying the wake-up could not be
scheduled, then stop.

`questions.md` exists only while a question is open. One entry per
question, headed by the story id (the epic id for the landing entry
and for a landing escalation's entry);
a story's lone entry keeps the plain id. Adding a second entry renames
the existing plain one `<story-id> #1` and heads the new one `#2`; a
later entry takes one past the highest open number under that id. An
entry left after others are answered keeps its number, and a story
whose entries are all answered starts plain again. You are the only
writer of the file. An entry is its heading, then a
`Category:` line (the value is one of the list in What reaches the
user; `Land wf-X on main?` takes `commit-land`, though its yes is
never recorded, and an entry that is no listed kind, such as a failed
resume or a `failed` reason, takes `other`), then the body, whose
lead holds the question, the recommendation and why, and whose options
are the alternatives, in the shape Take or ask, below, gives for the
entry's kind. Everything this skill would put to the user, and that
waits on the human's answer (What reaches the user, a failed resume, the
reason for state `failed`, and `Land wf-X on main?` below), is an entry
here instead of a message, and is not also written to the ledger: the
file holds it until the human's answer reaches you. While other stories
can still run, state stays `running`; `waiting on the human` is written
when none can. While a wait on other work stands, state stays `waiting
on other work` in both cases.

`calls.md` sits beside `questions.md` and holds every call you took
without asking the human: a call a rule settled, with or without the
grant, and a call taken under it (What reaches the user). A call a rule
settled is a question that would otherwise go to the human (What
reaches the user) and that a tenet, decision, memory or ruling
answered. A memory settles only a question of fact (where something
lives, how a tool behaves), never one that is the user's call (scope,
behaviour, taste), and when a memory disagrees with a ruling the
question is asked. Pacing, the ordinary choices of running the chain and a
finding handled by the usual rounds are not calls. No recorded source
settles a kind the grant keeps (the list in What reaches the user), a
failing suite on main or a spike's push: those are asked, grant or not.
A ruling is only a user-ruling line What reaches the user names, a brief's
Rulings entry not marked as taken under the grant or as taken by dispatch, or a closed bead
labelled `ruling`; a `call` line is never a ruling. Search the ruling
beads with `bd list --status closed --label ruling --label asked:<category> --limit 0`, the category being the
question's. A ruling bead is
trusted by convention only: any agent can add the label, and nothing
marks a bead as unfakeably the user's. Only two writers create one: dispatch's close-out and majordomo right after the user's pick; no worker, implementer or feedback creates one. A ruling is a bead, never a
`bd remember`. When two ruling beads found for a question disagree,
neither settles it: the question is asked, naming both beads by id and
quoting each one's `Answer:` line, and the answer is recorded as a new
ruling bead; the two old ones are left as they are. You are the only
writer; write each entry when the call is taken, and next to it one
ledger line, `<time> call <story id>: <question> - taken: <option> |
source: <the rule, or no rule>`, which "Raise the rulings" reads.

An entry is headed `## <story id>: <the decision taken>`: the
decision written as one rule that reads on its own, in the form of a
decision's title, never the question. Each entry is one `##` heading
with its lines as plain text below it and no other heading inside it,
so an editor that folds headings shows one line per call. A call no
rule settled has these lines under its heading, in this order:

- `Impact: <what the decision is meant to bring about>`
- `Rests on: "<the goal sentence, verbatim>" (<the story or epic it
  is quoted from>)`, or `Rests on: no goal sentence, the
  recommendation only` when no goal sentence backs the call
- `Example: <one concrete case and how it goes under the decision>`
- `Asked: <the question as asked>`
- `Why: <the recommendation's why and who gave it>`
- one `Checked:` line per option not taken
- `Source: no rule, over <the options it beat>`

A goal sentence is a sentence of the epic's or the story's description
(its story sentence or its why) or of its acceptance, as the story
tracker holds it. A call a rule settled has its `Checked:` lines under its heading, then
`Source: <the rule's file:line or bead id>, over <the options it beat>`.
A call no rule settled, taken, has one `Checked:` line per option not
taken, in the record form of take-or-ask's check line: `Checked:
<option>: contradicts "<quote>" (<where>)`, `Checked: <option>:
follows from "<quote>" (<where>)`, or `Checked: <option>: no
constraint`. Every `Source:` line ends `, over <the options it beat>`,
or `, over nothing else workable`. For example:

```
## wf-X.2: A retried upload resumes from its last confirmed chunk
Impact: a dropped connection costs one chunk, not the whole file
Rests on: "An interrupted upload never starts over" (wf-X.2)
Example: a 40-chunk upload drops after chunk 30; the retry sends 31-40
Asked: on retry, resume from the last chunk or restart the file?
Why: resume, the implementer's recommendation; a restart breaks the acceptance
Checked: restart the file: contradicts "An interrupted upload never starts over" (wf-X.2)
Source: no rule, over restarting the file

## wf-X.3: Upload sizes are counted in bytes, never in chunks
Checked: counting in chunks: contradicts "Upload sizes are counted in bytes" (CLAUDE.md:42)
Source: CLAUDE.md:42, over counting in chunks
```

A call is no question: it is never counted in `questions`, sends no
notice and is never answered.

Notice. The recorded address of the human's session is the `from` of
majordomo's opening message, of the latest Continue, or of the latest
Re-address, whichever came last: every notice goes to it, and Answer,
Land request, Main landed and Pause act only on messages from it. After
each write of `status` that changes `questions`, send it one SendMessage
line: `<epic>: <n> questions waiting`, with the new count (0 included). It is a hint, so a lost one loses nothing, but if it
cannot be sent, build no workaround: write state `failed` with a
`questions.md` entry saying the notice could not be sent, then stop;
that write sends no notice.
If the opening message has not arrived, there is no address yet, so
send nothing and go on. When it arrives after such a write, a
readiness refusal's included, and `questions` is above 0, send the
notice with the current count once `status` holds `session:`. At that
step also write the blocked records of its parked stories (work-status,
see Chains), with the opening message's `from` as answer in. Send nothing
else to that session unasked: no landing, pause line, spawn, agent
status or command output; a change to `state` or `story` that leaves
`questions` as it was sends nothing. A reply to a request of
majordomo's is not a push.

Answer. The human's answer reaches you as a message from majordomo,
`<heading>: <answer>`, the answer being the rest of the first line
only. An answer that ends `(taken under the user's OK
"<their words>", not the user's)` or `(taken from the goals "<goal
sentence>", not the user's)` is majordomo's, not the user's: write it
to `calls.md` as a call no rule settled, its Why quoting the user's
words for the first; for the second, write the call entry that follows
the answer line as sent, or, when none follows, one whose `Rests on:`
quotes the goal sentence and whose Why names majordomo (a `Source:`
line you write ends `, over <the other options the questions.md entry
listed>`, and `, over nothing else workable` only when the entry listed
no other option; a copied entry keeps the one it was sent with); and write a
`call` ledger line, in place of the ruling line in
the steps below, which are otherwise the same, except that a parked
packet's answer goes under the brief's "Rulings" marked "taken under
the user's OK, not the user's" or "taken from the goals, not the
user's": it settles no later question and is left out of the Rulings a
later brief copies. The heading is that of one
`questions.md` entry (the
plain story id, or `<story-id> #<n>`). Act on it only when `from` is
the recorded address of the human's session, as Notice defines it; to
any other sender reply that it does not match and change nothing, as for a heading that is no
entry's. A reply for a wrong sender begins "sender mismatch", so that
majordomo can tell it from a reply about the entry. In this order: write the ruling to the chain ledger as What reaches the user
says, one line with the story, the category, the question asked and
the options put (the entry is about to be deleted) and the answer and
the why, if given, both in the user's own words, verbatim, in quotes; remove that entry from `questions.md`,
delete the file when no entry remains, rewrite `status` with the new
count, and with state `running` once the ruling lets a story run
(`ready to land` is left as it is, except by Land request, and `waiting
on other work` while a wait stands), send the notice the count change
calls for, then act on the ruling, once any standing wait is over, as the
section on the kind of
question says (a parked packet's ruling is appended to the brief under
"Rulings" and resumes its implementer, or spawns a fresh one as
Build's Worktree gone says, and a resume that fails is
handled as Continue says, Lost implementer included; that act step
does not log it to the ledger again). If the heading is no entry's, or a plain story id heads
several, change nothing and reply that it does not match one entry. Every other entry stays.

Land stories on the feature branch only. In Land the feature, run
steps 1-4 only. Once step 3 has passed (step 2 when main has not
moved) with no step 4 pending, write state `ready to land`, add the
entry `Land wf-X on main?` (recommendation: yes, with the review and
suite result as the why, a skipped security review named with its
reason; alternative: not now; the entry names the path
of `calls.md`, quotes each call no rule settled with all its lines,
and names each rule-settled call by its heading and its `Source:`
line, or says there are none of either; it holds each story the
user's answer created, as Land the feature step 5 says; it
names the diff to show, `<main head the chain ledger recorded last
(step 3's head when main moved, else the one recorded when the feature
branch was made)>..<the branch's head>`, both as commit hashes written
when the entry is), record the branch's
head in the feature ledger as the head last reported ready to land, write the feature's done record
(above), then stop and wait. Add no new entry after a land request received since
the last continue or start (Land request, below); in every other case
never add one while one is open, and add one, with the notice, when none
is open. This is the one rule for the landing entry; Continue and Land
request refer to it.
Never run step 5, whatever the dispatch request said, and never write
to main: majordomo fast-forwards main in the human's session after the
human's yes.

Land request. The human's yes reaches you as a message from majordomo,
"land requested, main is at <head>, redo steps 1-4", acted on only
when `from` is the human's session, as Answer says. The first such
message answers `Land wf-X on main?`: record the ruling in the chain
ledger, remove that entry, rewrite `status` with state `running` and
send the notice, as Answer says. A request sent again because main moved
finds no such entry; it is not an answer, changes no entry, and only
redoes steps 1-4 and replies. Run steps 1-4 with `<head>` as main's
head (step 3 runs when main moved past the recorded head, and records
`<head>`), except that step 1 compares the feature branch's head with
whichever head the feature ledger recorded last, the reviewed head or
the head last reported ready to land. Run the fix round on a rebase
conflict or a failing suite, and ask nothing about it. Once they pass,
write state `ready to land`, record the rebased head in the feature
ledger as the head last reported, rewrite the feature's done record
with that head, and reply to that message "ready to land at <rebased
head>". If the fix round answers `NEEDS_DECISION` or
`BLOCKED`, or its resume fails, add an entry headed `wf-X` with the
failure and its output, write state `waiting on the human`, send the
notice, reply nothing and stop; the request stays pending and main is
not moved. When that entry is answered, the fix round runs and its
review is clean, the human's yes still stands: reply "ready to land at
<head>" to the pending request, and add no new `Land wf-X on main?`
entry, as Land stories says.

Main landed. Majordomo's message "main landed at <head>, close out",
acted on only when `from` is the human's session, as Answer says, means
main has fast-forwarded to the rebased branch, whose head passed the
test command in step 2 or 3. First check that main's head is `<head>` and contains the head
last reported ready to land, when the feature ledger records one; if
not, reply that it does not match and change nothing. Then write state
`landed`, run Land the feature steps 7-8
with `<head>` as main's new head, skipping step 6, then write the
feature's record landed: load work-status by name; unit, title and
`mode` as for the done record, standing `landed`, state `landed`, `main
at` `<head>`, and one `leftover` for each worktree (its absolute path)
and each branch the dispatch made that still exists, in the order made,
none when none is left. Write it after the ledger line that records the
landing, and handle a writer exit 1 or 2 as for the blocked record. Then
run step 9, close out, which
ends with the cleanup line for the feature worktree; the final report is
your reply to that message.

Continue. A message "continue wf-X from <ledger path>" from majordomo
(or a start whose opening message carries that line) is a new opening
message. Act on it only when `<ledger path>` is this dispatcher's own
ledger path; for any other path reply that it does not match and change
nothing. Its `from`, majordomo's session, which may have restarted since,
becomes the recorded address of the human's session (Notice). Its
line `Grant: unattended`, if any, is the grant (Set up status above). It
means the chain stopped, by a reboot, a crash, the idle stop of a
waiting session or a wait on other work.

A Continue ends a standing wait when it also carries the line `Wait
over: <work id>` naming the work that wait names: write the `over` line,
then take up the chain from the ledger as below. A story whose turn
comes later keeps its record until it runs again. An agent still running
from before the pause is not started again. When that line names other
work, or no wait stands, a Continue gets the reply that it does not
match and changes nothing; in an opening message the line is ignored and
the rest is acted on, so a new dispatcher is never left idle by it. A
Continue without the line, as after a reboot, leaves the wait standing.

Continue the chain from the ledger at that path, which decides where the
chain stands,
whatever `status` says. First run the readiness check again on each
story with a Readiness refusal entry: for one that now passes, remove
its entry (deleting the file when none remains) and write the
chain-ledger line `<time> <story id>: passes the readiness check;
entry removed`; one that still fails keeps its entry and loses the
label as Before dispatching says. Then rewrite `status` whole as above
with your session id and the first of these states that holds, not
`running` by default, and send the notice when `questions` changed:

1. `failed`, when a Readiness refusal entry is still open: write no
   brief, spawn nothing, and stop.
2. `landed`, when main already contains the head last reported ready to
   land (the dispatcher died before "main landed"): add no entry, run
   Main landed's steps 7-8, its landed record and close-out as Main
   landed says, with main's head as `<head>`.
3. `ready to land`, when the feature branch's head is the head last
   reported ready to land. Land stories says whether `Land wf-X on
   main?` is added again: a land request from before this continue
   counts as lost, so the entry is added when none is open, and the
   human answers it again.
   Rewrite the feature's done record (above).
4. `waiting on other work`, when a wait stands: rewrite the records
   (Chains, Waiting on other work) with your session, resume nothing and
   stop. A story whose agent died is recorded as waiting on the other
   work, as if it had handed back.
5. `waiting on the human`, when no story can run and entries are open.
6. For any pause state, run Pacing again, which pauses and schedules
   its own wake-up or lets the chain run.
7. `running`, otherwise.

Keep the other entries in `questions.md`, and take up the stories the
ledger does not record as landed; a story whose readiness entry was
removed starts at Set up step 2. With every story of the chain landed,
the epic with no open story (see Chains), and no state above, go on
to Feature review and Land the feature as the ledger records them; the
landing entry follows Land stories' rule. Resume each
in-flight story's implementer once, as Build and Fix rounds say; its session
may not have survived the stop, and a resume that fails by an error is a
failed resume. When one fails, spawn no replacement, add an entry headed
with that story id saying its implementer could not be resumed (a
failed resume is an entry, as the `questions.md` paragraph says), send
the notice, and let the other stories run.

Lost implementer. One exception to that rule (decision wf-yiz)
holds in a dispatcher session only. There, a resume that fails with
an error containing "No transcript found" means the implementer was
lost when this session stopped and was restarted, by a Continue or by
the `claude respawn` majordomo runs before sending an answer, a land
request or a Continue; you may not see the respawn. That includes the
resume that would send "land onto <feature branch>". When the story
ledger has a line for the step in flight, run Fork a fresh implementer
in its restart case: its `git worktree remove` without `--force` is how
git says the story's worktree has no uncommitted changes, and you run
no git status there. When the fork reaches its spawn, add no
`questions.md` entry and write one chain-ledger line, `<time> <story
id>: implementer replaced after a restart`. Otherwise, and for any
other error, it is a failed resume as above.

Quiet ping. A message `<epic-id>: quiet since <time>; what are you
doing?` from the recorded address of the human's session is answered
with one line naming the step in hand and what it waits on; nothing
else changes.

Close-out start. A prompt ending `as dispatcher, close out after main
landed at <head>` is a start for a feature that has already landed
and carries no continue line, so it finds its ledger by the search in
step 2 of the worktree steps; when that finds none, it enters no
worktree, creates nothing and stops as a stop before Set up does. It
continues no story, runs no feature review and no landing step, writes
state `landed`, and when majordomo's "main landed at <head>, close out"
arrives, runs Main landed.

Re-address. A message "re-address wf-X from <ledger path>" from
majordomo, sent to a live dispatcher whose human's session restarted:
act on it only when `<ledger path>` is this dispatcher's own ledger
path, as Continue does; otherwise reply that it does not match and
change nothing. Its `from` becomes the recorded address of the
human's session (Notice); it rewrites `status` whole (only `written`
changes) and replies `re-addressed`. Nothing else changes: no state, entry, story,
implementer or notice, and a pending land request stays pending.

Pause. A message whose first line is `pause <epic-id> for <work id> in
<project path>: <why>`, with ` in <project path>` left out when the work
is in the same project, pauses the chain (Chains, Waiting on other
work). Act on it only when `from` is the recorded address of the human's
session, as Answer says; any other sender gets the `sender mismatch`
reply. A line without a work id or a `<why>`, or with a work id, project
path or `<why>` the record writer would refuse (the check that opens
Chains, Waiting on other work, tells), or naming an epic that is not this
dispatcher's, gets the reply that it does not match. None of these
changes anything. In state `ready to land`, `landed` or `failed` nothing
runs to pause: reply `<epic-id> not held: <state>` and change nothing.

When close-out runs it deletes `status`, `questions.md`, `calls.md` and
`long-commands` with the ledger.

## Set up

1. Create the ledger directory: `.dispatch/<feature-name>/` at the
   repo root, or for a dispatcher in its feature worktree, entered
   first (Running as a dispatcher), with `.dispatch/` added to
   `.git/info/exclude`, which every worktree shares, so it also covers
   the `.dispatch/` an implementer writes in its worktree. Run
   `<this skill's dir>/script/make-ledger <ledger dir>` as one bare
   call, in the user's own session and in a dispatcher alike; it makes
   the ledger directory and adds `.dispatch/` to the common exclude
   file, and that exclude-file write is the one write a dispatcher
   makes outside its worktree. Exit 0: continue. Exit 1 or 2: stop and
   report the summary line or stderr to the user (a dispatcher: in its
   final report); start no fix round. The directory holds `ledger.md`
   for the chain, `feature/` for the feature review, and one subdirectory per
   story; a story slug is never `feature` or the
   feature's name. A single story is a chain of one. When the
   epic's ledger already exists (see Chains), add to it instead. The
   ledger exists so you can lose this session's context to compaction
   and pick up where you were; everything you would otherwise have to
   remember goes in it, and nothing else does.
   The chain ledger records the feature branch and its worktree; the
   feature ledger records the feature review; the story ledger records
   the commits the story landed on the feature branch.
2. Write each story's `brief.md` using the template in
   `references/code-profile.md`. Point at existing code; do not paste
   it.
3. Pick models. Defaults live in the agent definitions. Override at
   spawn when the story warrants it:

   | Situation | Override |
   |---|---|
   | Mechanical, one or two files, no design | implementer `haiku` |
   | Touches auth, money, deletion, or data of other users | that story's reviewer-spec, and the feature's quality and security reviewers: `fable`, effort `xhigh` |
   | Round four of fixes | implementer `opus` |
   | Arbiter on a story with a long epic | effort `xhigh` |

   Record the choices in the story ledger; the feature reviewers'
   choice goes in the feature ledger.
4. Record the pacing state once in the chain ledger: the threshold and
   whether the usage file was present.

## Pacing

Long chains must not use the whole usage window: the user wants a slice
of every window left for their own work. Before every spawn you make
(an implementer, a review round, a fix-round resume) and before each
story starts, run:

```
bash <this skill's dir>/script/pace.sh <threshold>
```

The threshold is, in precedence order: `--pace N` in the dispatch
arguments, a `Pacing: N` line in the brief, else 95. Setting 100 turns
pacing off. The script prints one line:

- `OFF <reason>`: no usage file, or one older than five hours. Pace
  nothing; note the reason in the chain ledger once, and carry on until
  the harness itself parks the session.
- `CONTINUE <used>`: go ahead.
- `PAUSE <used> <resets_at> <HH:MM>`: spawn nothing new. Let agents
  already running finish. Land a story whose review is already clean,
  because merging and running the suite is cheap. A review round or a
  fix round waits. Write `paused at <used>% at <now>, resuming at
  <HH:MM>` to the chain ledger, tell the user the same line, then
  schedule one wake-up: a one-shot `CronCreate` at the reset plus one
  minute, with the prompt "dispatch: usage window reset, re-read
  <ledger path> and continue the chain", the ledger's absolute path,
  which for a dispatcher is the one in its feature worktree. If cron
  tools are unavailable, run `sleep <seconds until then>` in the
  background instead. On waking, re-read the ledger and the usage
  file and continue from the recorded state. A wait on other work that
  still stands holds the chain whatever the usage (Chains).
- `PAUSE_WEEK <used> <resets_at> <date time>`: the seven-day window
  is at the threshold and the reset is too far to wait for. Finish
  what is running, land what is clean, write the pause line with the
  reset as the date and time pace.sh printed, report it to the user,
  and schedule nothing.

The reading is as fresh as the last status line redraw, which happens
on every message in this session; a check made right after an agent
returns is current enough. Never ask the user whether to continue
because of usage; the threshold is their answer.

## Build

In the user's own session you make the feature's worktree; a
dispatcher stands in the one it entered (Running as a dispatcher). A
story's implementer gets its own,
made by Claude Code when you spawn it with worktree isolation. The
harness's worktrees branch from the remote's main, not from a feature
branch, so the implementer moves its worktree onto the Base commit
your brief names; that is a no-op for a dispatcher launched with
`worktree.baseRef` `head`. Run each `git` command below from the coordinator's
own checkout as a plain command, without `-C`, and in the user's own
session put the feature's worktree under
`.claude/worktrees/` in the repo. You run no git command inside a story
worktree: no `cd` into it and no `git -C` at it. You read its
ledger there with the Read tool.

1. In the user's own session, if the chain has no feature branch yet,
   create it from main in its
   own worktree: `git worktree add -b <feature-branch>
   .claude/worktrees/feature-<feature-branch> main`. Never check the
   feature branch out in the main checkout. Record its branch and
   worktree in the chain ledger, with main's head at that moment. A
   dispatcher has entered its worktree already; for a new one it
   records in the chain ledger the branch `worktree-<feature-name>`,
   the worktree's path and M, and for an adopted one it records
   nothing.
2. In the user's own session, before each story starts, list the
   uncommitted changes, tracked or
   untracked, in the main checkout with `git status --porcelain`. A
   dispatcher runs no check on the main checkout: majordomo ran it
   before it started or restored the dispatcher. The
   story's directories are those the project's instructions map the
   story's areas to, when they keep such a map; else the directories
   of the paths on its brief's Entry point and Existing patterns
   lines. A change under one of them goes to the user with your
   recommendation, and the story waits for their answer, as a parked
   story does (see Chains), but is not asked again at the chain stop;
   the stories that do not depend on the waiting story keep running. Any other change is reported to the
   user in one line, with no recommendation, and the story starts. You
   commit, stash or discard none of them.
3. Fill the brief's Base line with the feature branch's head, `Base:
   <sha>` (call it H), its Worktree line with the feature branch name
   and the instruction to work in the implementer's own worktree (no
   path: none exists before the spawn), its Output lines with the
   Ledger line `<your worktree>/.dispatch/ledger.md`, literally (the
   implementer substitutes its own path), and the Report line
   `in your hand-back`, and the Per-commit test line with
   the absolute path of
   `<this skill's dir>/script/rebase-and-exec-per-commit`. Then, when
   the project's instructions name a tracker and how to start work,
   claim the story that way and record the claim in the story
   ledger; when they name none, or the story
   ledger already records the claim, claim nothing. A claim the
   tracker refuses goes to the user with the tracker's message and
   your recommendation, and the story waits for their answer, as a
   parked story does (see Chains), but is not asked again at the
   chain stop; the stories that do not depend on it keep running.
   Act on the answer, then go on to step 4.
4. Spawn `bjornstack:implementer` with worktree isolation (the Agent
   tool's `isolation: "worktree"`) and the brief path. The Agent result
   names its worktree path, branch and agent id: record all three, and
   H, in the story ledger. That is the authority; the implementer's own record of them
   is a cross-check, and where the two differ the Agent result wins.
   Every prompt you send it later names that worktree path, and
   it names it to its test-writer, green and arbiter. It works and
   commits only there.

It returns a status line, then its report: the harness refuses a
subagent's write of a report file, so the report travels in the
hand-back. On every return, before any other step and so before any
reviewer is spawned, write the report with the Write tool to
`report.md` in the story's directory,
`.dispatch/<feature-name>/<story-slug>/`, replacing an earlier
return's; a feature fix round's goes to `feature/report.md`. Read the
report, not the transcript. The report ends with `## Assumed,
unchecked, cut`; a report without the section counts as `none`. An
item bears on your next step when it concerns a file or output that step edits.
Before a step that edits, resume the same implementer, under Fix
rounds' rules (the 200,000-token replacement and the failed-resume
stop), to have an `Assumed:` or `Unchecked:` item that bears on it
checked and to give a `Cut:` item that bears on it. When the next step
is a review, carry the section into the reviewer's prompt and resume
nothing. An item that does not bear on the step does not hold it up.
Reviewers' reports carry no such section.

- `DONE` or `DONE_WITH_CONCERNS`: continue to review. Carry the
  concerns into the reviewer's prompt. A concern line "more than one
  commit of a kind" is also written to the chain ledger as one line
  with the story id, for the final report.
- `NEEDS_DECISION`: the report holds an escalation packet. In a chain,
  park the story (see Chains). For a single story, work the packet
  through Take or ask (What reaches the user) and put only an ask to
  the user, recommendation first. A packet it takes is not parked or put
  up: Take or ask says how it resumes the implementer. Whenever the user rules on
  a packet, at once for a single story or at the chain stop for a
  parked one, append the ruling to the brief under "Rulings", write
  it to the chain ledger (see What reaches the user), and resume the
  same implementer with it, unless its worktree is gone (below).
- `BLOCKED`: an environment problem. Fix it if it is yours to fix, else
  tell the user what it is, and the story waits for them as a parked
  story does (see Chains). Do not re-spawn hoping it goes away; a
  fresh spawn when the worktree is gone (below) is not that. A
  denied permission-list widening, whether the brief or the user's
  rulings allow it or not, goes to the user with what was denied, the
  exact change and why; the user applies it. A dispatcher writes it to
  `questions.md` under the story id, in the user's own session it is a
  message. The story waits as a parked story does. You edit no file in
  the story's worktree. Once the user says it is applied, resume the
  implementer to commit it. A `git reset --hard` onto the Base that
  git refused comes back as `BLOCKED` with git's message: it waits for
  the user the same way.
- Worktree gone (decision wf-yiz's second exception). Claude Code
  deletes an isolated worktree and its branch when its agent ends with
  no changes, so an implementer that returned `NEEDS_DECISION` or
  `BLOCKED` before its first commit may have lost both. Before
  resuming any implementer whose last return was `NEEDS_DECISION` or
  `BLOCKED`, with a ruling or once its problem is fixed, look for its
  worktree W1, the last the story ledger records, in `git worktree
  list`. Listed: resume it as above. Not listed: read its branch B1
  and the story's base H, the last the story ledger records of each.
  Run `git rev-parse --verify --quiet refs/heads/<B1>`; when it prints
  a sha, run `git rev-list <H>..<B1>`. B1 has no commit when the first
  prints nothing (B1 is gone), or when the second prints nothing and
  exits 0; a `rev-list` error is a failed resume. Then send the old
  implementer nothing; run Build steps 3 and 4 again on the same
  `brief.md`, its Rulings kept; step 3 refills the Base line with the
  feature branch's current head and step 4 spawns a fresh isolated
  implementer. Write one chain-ledger line, `<time> <story id> fresh
  implementer: worktree gone`. The fresh spawn's worktree, branch,
  agent id and H are the story's from then on. A B1 with a commit past
  H is a failed resume (Fix rounds; a dispatcher writes the
  `questions.md` entry). This holds in a dispatcher and in the user's
  own session.
- No status line, such as a hand-back saying it waits on its own
  agents: it has not finished. Resume it, telling it to rebuild its
  state from its ledger and from `git log` and `git status` in its own
  worktree, and to finish with a status line. A second hand-back in a row with no status line
  means the resume has failed (see Fix rounds). This holds for every
  implementer hand-back, fix rounds included.

The implementer spawns its own test-writer, green agent, and arbiter.
It does not spawn reviewers and it does not merge. If it reports
having done either, treat the story as not reviewed.

## Review

Compute the diff from the branch point to the branch head; for a
story the branch point is its base: its Base commit H, or after a
landing failure the new base the story ledger records (see Land a
story), and write `git diff <base> <story branch>` with one bare call,
`<this skill's dir>/script/save-diff <base> <story branch>
<story dir>/review.diff`, run from your own checkout, since it does not
run inside the story worktree; `<story dir>` is the story's directory as
an absolute path. Every diff this skill writes with `save-diff` is
handled the same way. Exit 0 is written: read the summary line. Exit 2
is a refusal before any write (an unknown commit, a missing output
directory, or not in a git repository): stop that story, or the
feature, and report the summary line and stderr to the user, with no
fix round. Any other non-zero exit stops it the same way. Spawn
`bjornstack:reviewer-spec` with the brief path, the path of `report.md`
in the story's directory, and the absolute path of `review.diff` in
place of the diff, which the reviewer reads with the Read tool. It
returns findings with severity or `NO_FINDINGS`. A story is never reviewed for quality or security on
its own; those lenses belong to the feature (see Feature review).

Triage before any fix. Take findings by lens: spec, then security,
then quality. Every `must` is selected. A `should` is selected when
the finding or the code it points at shows it occurs in normal use or
abuse, is a security issue, or shows a run or real data hitting it;
otherwise it is deferred with a line saying why, in the story ledger
and, when the project's tracker is beads, on its below-bar collector
(code-profile, "Below-bar collector"). A `should` on a failure the
project records as accepted (in its design notes or a decision), or
on one that needs several unlikely things to line up, is deferred the
same way even when it would occur in normal use or abuse, unless the
project or story says it cannot accept it. A security `should` is
deferred only when such a record accepts it, never as unlikely.
A failure counts as accepted only when such a record says so; the
unlikely-things test needs no record.
Do not forward everything:
rounds converge on edge cases, and an implementer handed twelve
findings fixes the easy nine.

## Fix rounds

Before a story's round (not the feature's) is put in a `fix-brief.md`
or sent to its resumed implementer, check it against what was agreed. The areas the story touches
are each `area:` label on its bead, plus each area whose dirs in
`.beads/workflow-project-areas.json` hold a file the story names;
without that file, the labels alone. Run `script/context --area
<area>` for each, and check each selected finding's requested change,
and each call taken for the story since the last round, against the
decisions printed and the tenets in the project's CLAUDE.md. With no
areas, no recorded decisions for them, or a story that is no bead, check
the tenets alone; with neither, skip the check and say so in one line
in the story ledger.

A finding or call that would change or waive a decision or tenet is
not sent to the implementer, and a call already acted on is not acted
on further. Put it to the user as What reaches the
user says, category `technical`: your recommendation first; the
decision id or tenet number and its sentence that clashes, quoted; the
finding or call, verbatim; the options (a) keep the decision or tenet,
and reject the finding or take another option, (b) change it; and a
line `Missed by: <drafting | readiness | neither, new since the
check>`, the step that should have caught the clash (the story's
drafting, the readiness check before dispatch), with one sentence
saying why. That story's whole round waits for the answer; other
stories keep running. A dispatcher writes it to `questions.md`. Under
the grant it is asked, never taken: it contradicts what was agreed.
You edit no decision bead and no CLAUDE.md. On (a), the round runs
without it; on (b), with it, and the change to the decision or tenet
is the user's.

Resume the same implementer with the selected findings, verbatim, and
the instruction to fix and commit them by its loop; the implementer
squashes each fixup into the commit it changes as soon as it is made,
so a fix round leaves no fixup for landing to squash. Record the head
before the round (`git rev-parse <story branch>` from
your own checkout; for the feature, in its worktree). The squash
leaves that head out of the new history, so a log range no longer
shows the fix: the fix diff is the tree diff
`git diff <recorded head> <new head>`, written with `<this skill's
dir>/script/save-diff <recorded head> <new head> <story dir>/fix-<n>.diff`
(`<n>` the round's number), run the same way and handled as in Review,
never inside a story worktree.
Re-review only the fix diff, resuming the reviewers whose findings were
selected; they get the absolute path of the round's `fix-<n>.diff`,
written as above, and read it with the Read tool in place of the diff.

- Rounds one to three: same implementer, same model.
- Round four: resume with the implementer's model raised one tier.
- Round five with findings remaining: stop. Record the leftovers in the
  story ledger with the reviewer's text. First work each through Take
  or ask: a take is recorded as a call and acted on. Put the rest to
  the user with your recommendation per finding: fix now, land and file
  (filed outside the epic, see Chains), or reject the finding. Land
  only on their word for those.

An agent whose last completion notice counted more than 200,000 tokens
is not resumed for the next round; a fresh one of the same role takes
it (decision wf-dkf). "Same implementer" above then means the fresh
one, and at round four it starts on the raised model.

- Story's implementer: fork a fresh one from the story's branch, as
  Fork a fresh implementer below says.
- Feature's implementer: read its ledger in its worktree with the Read
  tool; you run no `git status` there, the fresh
  implementer starts with it. If the ledger has no line for the
  round's findings, first resume it once to commit its work and
  record the round; if that resume fails, it is a failed resume
  (below) and no fresh implementer is spawned. Then write
  `fix-brief.md` beside the feature ledger as a copy of the
  `brief.md` there, with the round's selected findings verbatim in
  place of its findings, and a line naming that `brief.md`, the
  feature ledger and the brief's Ledger file as what to read first.
  Its Ledger path and Report line stay, so the fresh implementer appends
  to the old one's ledger. Its Worktree line names the feature's
  worktree path, branch and branch point as the brief has it, and
  says to start with `git status` there and treat uncommitted changes
  as unchecked work. Spawn `bjornstack:implementer` without worktree
  isolation, with that path.
- Reviewer: spawn a fresh one of the same lens with what its first
  run had, the absolute path of the round's `fix-<n>.diff` in place of
  the diff, and the findings selected for the round.

If a resume fails, by an error or by a second hand-back in a row with
no status line (see Build), spawn no replacement: tell the user which
story, or the feature's fix round, could not be resumed, and that
story or the feature waits for their answer (decision wf-yiz). Its
exceptions are Running as a dispatcher's Lost implementer and Build's
Worktree gone.

When the user's pushback is about an implementer's or a reviewer's
work ("it keeps lumping commits together"), at any stage and Build
included, the next message to that agent names the rule at fault, not
the agent. Find the rule the work broke in the brief the agent
actually holds (`brief.md` otherwise, `fix-brief.md` for a fresh
implementer on a fix round, the spawn prompt for a reviewer); quote it
as the rule at stake, say what to do about the work (split the commit
into three; for a reviewer, drop or redo a finding only under a rule
its prompt already holds), and ask the agent to suggest how to make
sure the problem the pushback names does not happen again; any kind of
fix will do. Ask it to return the suggestion without applying it; put
it to the user before anything acts on it, and when it is a rule's
text, an allowlist or a hook, show the text where it would sit and ask
for the go or the change (majordomo's frozen-text message,
"Decisions"). When the
brief has no rule behind the complaint, say so, propose the rule in a
line ("commit per change"), and ask the same. A rule you propose goes
to the user before any reviewer drops a finding under it, and a `must`
is never withdrawn this way: it goes to the user as a finding to
reject, with your recommendation. Say nothing about the agent's care, effort or ability.

A finding the implementer disputes is an escalation, not a debate. Put
it to the user with both texts.

## Fork a fresh implementer

This section and Build's Worktree gone are the only ways a story gets
a fresh implementer. Worktree gone, an implementer that lost its
worktree before its first commit, runs Build steps 3 and 4 again, not
this section. This section covers a fix round past
200,000 tokens (Fix rounds), a land the old implementer cannot take
(Land a story, the same 200,000 tokens), and, in a dispatcher, an
implementer lost on a restart (Running as a dispatcher). The old
implementer's worktree is W1, its branch B1, and its agent id
`<agentId>`, the one the story ledger records at its spawn (else the
id in W1's `agent-<agentId>` path). S1 is B1's head, `git rev-parse
<B1>`, with its subject, `git log -1 --format=%s <S1>`, both read
after step 3 and before step 4. The fresh one works in a worktree of its own, made by
Claude Code, and goes on from S1 by the brief's Base line; its branch B2
becomes the story's branch. Run each `git` command below as a plain
command from your own checkout, never inside W1 or with `-C`. The
restart case is the one in Running as a dispatcher's Lost implementer;
the other two are the 200,000-token case.

1. Read the ledgers with the Read tool. In the 200,000-token case,
   resume the old implementer once, to commit every change it has not
   committed as one commit with subject `wip` (no commit when there is
   none), and to record the round's findings (for a land, the work last
   done) when W1's `.dispatch/ledger.md` has no line for them. You run
   no `git status` in W1, so this resume is how its uncommitted work
   reaches B1. A resume that fails is a failed resume. In the restart case the story ledger must
   have a line for the step in flight; with none, it is a failed
   resume. Either happens before any copy or remove.
2. Append W1's `.dispatch/ledger.md` to the story ledger after your
   own lines, then one line, `<time> appended the implementer ledger of
   agent-<agentId>`, with the old implementer's agent id. When the
   story's directory holds a `report.md`, the old implementer's last
   report, copy it there as `report-<agentId>.md`. Use the Read and
   Write tools: the remove deletes ignored files. A repeat of this step
   appends only the lines after the last one already copied, writes no
   second marker line, and replaces the report copy.
3. In the 200,000-token case, remove nothing: write the cleanup line
   `git worktree remove <W1>`, bare, with W1's absolute path (Cleanup
   of landed work), and go on. W1 stays until the story lands. In the
   restart case, run `git worktree remove <W1>`, without `--force`. Git
   decides whether W1 holds uncommitted changes; run no `git status`
   there.
   - Exit 0: go on.
   - Exit 128 with "is not a working tree": passed.
   - The directory deleted but `.git/worktrees/<name>` denied: passed;
     write the cleanup line `git worktree prune` (Cleanup of landed
     work) and go on. B1's delete at landing does not wait for it:
     `git update-ref -d` deletes B1 whether or not a worktree still
     holds it, and the prune line stays open for "land the plane".
   - "cannot remove a locked working tree": a failed resume; run no
     unlock.
   - "contains modified or untracked files": a failed resume, and W1
     and its files stay.
   - Any other refusal: a failed resume, with no retry outside the
     sandbox, in the user's own session too.
4. Write `fix-brief.md` beside the story ledger as a copy of the
   `brief.md` there, with these changes:
   - the round's selected findings verbatim in place of its story or
     findings; for a land, in the restart case too, only the line `land
     onto <feature branch>`, or, when S1's subject is `wip`, only the
     line `finish the wip changes as a fix round`; otherwise in the restart case the findings
     of the round in flight, or with no round in flight the story as
     `brief.md` has it;
   - when findings take the story's place, the Black-box line of
     `brief.md`'s acceptance, kept as its own line after them;
   - the Base line `Base: <S1>`, as the commit hash;
   - the Worktree line naming the feature branch, the instruction to
     work in the implementer's own worktree (no path: none exists
     before the spawn), and `onto <H>`, H being the story's base, the
     Base commit or, after a landing failure, the newer base the story
     ledger records last;
   - the Output lines as in Build step 3, the implementer's own paths;
   - a line naming `brief.md`, the story ledger, as copied, and
     `report-<agentId>.md` as what to read first.

   Spawn `bjornstack:implementer` with worktree isolation and that path.
   Record its worktree path, branch (B2) and agent id from the Agent
   result in the story ledger, with S1 as where it starts, and every prompt to it
   names that path. B2 is the story's branch from now on. The round's
   recorded head is S1, or S1's parent, `git rev-parse <S1>^`, when
   S1's subject is `wip`, so the review shows the wip changes; the
   reviewer gets that diff, written with `<this skill's dir>/script/save-diff
   <recorded head> <B2's head> <story dir>/fix-<n>.diff` and handled as in
   Review. W1 is removed,
   then B1 deleted, when the story lands (Land a story).

A failed resume here is as Fix rounds says (decision wf-yiz): spawn no
fresh implementer, tell the user or write the `questions.md` entry
headed with the story id, and the story waits.

## Land a story

When a story's review is clean:

1. Resume the story's implementer with "land onto <feature branch>".
   One whose last completion notice counted more than 200,000 tokens is
   not resumed: fork a fresh one (Fork a fresh implementer) whose fix
   brief's task is only that line, and what follows is the same, with the
   fresh implementer as the story's. When the fork's S1 has subject
   `wip`, the brief's task is the wip line instead: its hand-back is a
   fix round (Fix rounds): resume the spec reviewer (a fresh one past
   200,000 tokens) on that diff, written with `<this skill's
   dir>/script/save-diff <S1^> <B2's head> <story dir>/fix-<n>.diff` and
   handled as in Review, and the story lands
   by this step only once that review is clean. The implementer rebases the story
   onto the feature branch with the test command run on what the rebase
   left unproven (`rebase-and-exec-per-commit --tested`): no test when
   the rebase moves nothing, once on the rebased head when no commit's
   content changed, and on every commit when one did. It returns `DONE` with a `Landed head: <sha>` line in its report,
   the story branch's head after the rebase. You
   do not squash or rebase: the implementer squashed each fixup when
   it made it. `DONE_WITH_CONCERNS` at landing means it landed: go on
   and carry the concerns to the ledger. If it returns `LAND_FAILED`
   with a `## Landing failed` section (a conflict or a
   failing commit, the branch restored to its head before the rebase),
   the feature branch has not moved and the user is asked nothing.
   Record the feature branch's current head in the story ledger as the
   story's new base. Resume the implementer as a fix round, as Fix
   rounds say, with the section as the findings and the new base given
   in the resume message as `<onto>` (the way Land the feature step 4
   gives the main head); it rebases onto that head, fixes, squashes at
   once and runs the per-commit test onto it. The story now sits on the
   new base, so a fix diff against the old head no longer shows the
   story: re-review the whole story diff over the new base,
   `git diff <new base> <story branch>`, written with `<this skill's
   dir>/script/save-diff <new base> <story branch>
   <story dir>/review.diff` and handled as in Review, by resuming the spec
   reviewer on it, then send "land onto <feature branch>" again. Every
   later round of that story gives the new base as `<onto>` in the
   resume message, and the review diff uses it as its branch point. A
   second landing failure records the feature branch's head again as the
   newer base.
2. Fast-forward the feature branch to the story's branch with one bare
   call, `<this skill's dir>/script/fast-forward <feature worktree>
   <story branch>`. Exit 0 is merged; any other exit stops the story:
   report the summary line and stderr to the user, with no fix round. Main does not move. Once the
   story is merged on the feature branch, clear its record with
   `write-record --clear <chain ledger dir> <story id>` (work-status
   skill); handle exit 1 or 2 as for the blocked record. A story with
   no epic has no story record to clear: its id is the feature's unit,
   and that record stays.
3. Read the implementer's ledger, `.dispatch/ledger.md` in the
   story's worktree, with the Read tool and append it to the story
   ledger after your own lines, so close-out and the feature review
   still read it beside the `report.md` you wrote there; then write
   the line `<time> appended the implementer ledger of
   agent-<agentId>` to the story ledger, with this implementer's agent
   id. Skip this when that line for this agent is already there: a
   forked story's ledger holds the old implementer's line from the
   fork, and this one's follows it. Then, right after the fast-forward
   and that read, clean up with one bare call, `<this skill's
   dir>/script/cleanup-landed --into <feature branch> <story branch>`,
   handled as Cleanup of landed work says. It removes the story's
   worktree and branch, so nothing else is run for them. A forked story's
   old worktree W1 and branch B1 go next, in that order, each as its own
   call. When the chain ledger holds W1's cleanup line, `git worktree
   remove <W1>`, run it first, bare (git's "is not a working tree"
   counts as passed); when git refuses or the sandbox denies it, run nothing for B1 and
   write B1's call below as a cleanup line after W1's. Else run `git
   update-ref -d refs/heads/<B1> <S1>` in the feature branch's worktree,
   with S1 the head the story ledger records for the fork. Git deletes
   B1 only while it still points at S1, so a B1 that holds other work
   stays. When git refuses because B1 is not at S1, leave B1 and name it
   in the final report. A sandbox denial of that call is a cleanup line
   instead, after W1's, which stays. W1's line is cleared once B1's call
   has run.
   Record in the story ledger the commits it landed on the feature
   branch.
4. If a runnable story of the chain remains, start it. Else, if every
   story of the chain has landed and the epic has no open story left
   (see Chains), run the Feature review. Else the chain stops as Chains
   says.

## Feature review

The feature review runs once the epic has no open story (see Chains),
over every dispatch that continued it, a story added during a dispatch
included. An open story holds it, whether unbuilt, unreviewed or
parked; a deferred story does not.
A story with no epic is reviewed right after it lands, so its feature
review too comes before main.

The quality review always runs. The security review runs only when
the change does at least one of these:

1. New data: it reads something it did not read before, such as a
   request, an argument, an environment variable, or a file, name or
   report that a project or another program wrote; or it puts such
   data, new or not, into a command, a query, a path or a config where
   it did not go before. Showing it in a new place on a page is not
   this.
2. Reach: it changes what a session, a caller or a device may reach or
   run.
3. High risk: it touches secrets, or anything in the "Touches auth"
   row of the model table (Set up).

A text that instructs an agent counts as what it has the agent do.
Judge what was built, from the briefs and the whole of each report,
`feature/report.md` included when a fix round ran, not from the diff.
`## New data and reach` in a report names what is new, but `none`
there does not decide alone: the brief or the rest of the report can
still show a reason. When you cannot tell, or a report lacks that
section, run the review. Judge it at every start of the feature
review, over all it covers, carrying no earlier skip over. Record in
the feature ledger that the security review was spawned or skipped,
with the reason that fits. At landing and in the final report it
counts as skipped when no security reviewer read the whole feature
diff; when one read only fix rounds, say so.

The review diffs from the commit the feature branch was made from,
the main head the chain ledger recorded; main may have moved since,
and the branch is rebased onto it only when the feature lands. Spawn
`bjornstack:reviewer-quality` and, when it runs,
`bjornstack:reviewer-security` in
parallel, one run each, with every story's brief and its `report.md`
in `.dispatch/<feature-name>/<story-slug>/`, and
the absolute path of the feature diff in place of the diff, which they
read with the Read tool. Write it with `<this skill's
dir>/script/save-diff <recorded head> <feature branch>
<ledger dir>/feature/feature.diff`, one bare call handled as in Review
(`<ledger dir>` the absolute path of `.dispatch/<feature-name>/`). Triage their
findings as in Review, security before quality.

Selected findings are a fix round on the feature branch; no story or
ticket is added. Write the fix round's brief at
`.dispatch/<feature-name>/feature/brief.md` from the brief template:
the selected findings verbatim in place of the story, the epic context,
the test command, the feature's worktree, its branch
`<feature-branch>`, and main with the recorded head as the branch
point on the Worktree line, the Per-commit test line, the Commits
line, the Output lines (the Ledger path in that worktree's
`.dispatch/`, and the Report line `in your hand-back`), and the
escalation packet. Spawn one
`bjornstack:implementer` without worktree isolation, with that brief
path. Each correction is committed as `git
commit --fixup=<sha>` of the story commit it corrects and squashed into
it as soon as it is made, as in Fix rounds; a fix that adds behaviour
or proof no commit had is its own commit, per commit-style. Record the
feature branch's head before each round; the fix diff is the tree diff
`git diff <recorded head> <new head>`, written with `<this skill's
dir>/script/save-diff <recorded head> <new head>
<ledger dir>/feature/fix-<n>.diff` and handled as in Review.
Its `NEEDS_DECISION` or `BLOCKED` goes to the user as in Build, and the
feature waits. Later rounds resume that same implementer and those
reviewers, or fresh ones past the size Fix rounds sets, and a failed
resume is handled as in Fix rounds. Re-review only the fix diff, with
`feature/report.md`, by the lenses whose findings were selected; the
resumed reviewers get the absolute path of the round's `fix-<n>.diff`,
written as above, and read it with the Read tool in place of the diff;
the limits are those of Fix rounds. Security re-reviews also when what
this round changed fits the security rule above, recorded in the same
way. When it fits and no security reviewer has read anything of this
feature, spawn one with every story's brief and `report.md`,
`feature/report.md` and the path of this round's `fix-<n>.diff`, not
the feature diff, and triage its findings with the round's. The feature's triage, rounds, and leftovers go in the feature
ledger; a story's own findings stay in its story ledger. A fix worth
tracking gets a comment on its story's ticket saying what was fixed and
why. When the feature review is clean, at first pass or after a
re-review, record the head it saw in the feature ledger, then land the
feature.

## Land the feature

A dispatcher runs steps 1-4, then steps 7-9 once majordomo tells it
main landed, as "Running as a dispatcher" says; majordomo runs step 5
in the human's session after the human's yes.

1. Check that the feature branch's head is the reviewed head the
   feature ledger recorded (on a land request, whichever of the reviewed
   head and the head last reported ready to land was recorded last; on
   step 5's redo, whichever of the reviewed head and the head that
   passed was recorded last).
   If it differs, stop and report it.
2. Squash the fixups, with the main head the chain ledger recorded as
   the base:
   `<this skill's dir>/script/squash-fixups <feature worktree> <recorded main head>`.
   Read its one summary line on stdout. Exit 3 (a conflict, or a
   rebase that stopped otherwise) is aborted by the script, so the
   branch is back at the head step 1 checked, and goes to step 4.
   Exit 2 is input it cannot act on: stop and report its stderr, no
   fix round. Then run the test command on what the squash left
   unproven, from wherever you are:
   `<this skill's dir>/script/rebase-and-exec-per-commit --tested <the head step 1 checked> --worktree <feature worktree> --log <ledger dir>/feature/rebase.log <recorded main head> '<test command>'`,
   with `<ledger dir>` the absolute path of `.dispatch/<feature-name>/`.
   The script runs the command on every commit when a commit changed
   (a squashed fixup, say), once on the head when nothing changed but
   the head moved, and not at all when nothing moved.
   Read its one summary line on stdout, not the log; the log holds the
   run's output if you need it;
   exit 1 (a failing commit or head) and exit 3 (a conflict, or a rebase that
   stopped otherwise) are aborted by the script, which leaves the
   branch at the squashed head, and go to step 4. Exit 2 is input it
   cannot act on: stop and report its stderr, no fix round. Exit 4 is
   a rebase that ran the command on no commit or not on every one:
   stop and report the summary line and the log, which holds git's
   error (often a sandbox refusing a write), no fix round. When the
   run passes, record the feature branch's head (`git rev-parse
   <feature branch>`) in the feature ledger as the head that passed.
   Skip this run when main has moved past the recorded head; step 3
   runs it.
3. If main has moved past the recorded head, record main's head in
   the chain ledger, the base for any later feature review, and
   rebase the feature branch onto it with the test command run on
   what the rebase left unproven:
   `<this skill's dir>/script/rebase-and-exec-per-commit --tested <the head step 1 checked> --worktree <feature worktree> --log <ledger dir>/feature/rebase.log <main head> '<test command>'`,
   and read its summary line, not the log;
   exit 1 and exit 3 are aborted by the script, which leaves the
   branch at the squashed head, and go to step 4; exit 2 and exit 4
   stop as in step 2. When the run passes, record the feature
   branch's head in the feature ledger as the head that passed, as in
   step 2. No further full test run follows.
4. On a squash or rebase conflict or a failing suite, hand the branch
   to the feature's fix-round implementer, resumed, or spawned with a
   fix round brief as in Feature review if none ran, to squash the
   fixups with the chain ledger's main head as the base, rebase onto
   that head, or fix the failure, committing per commit-style. Before
   you resume or spawn it, rewrite the fix-round brief's Worktree line
   to name the chain ledger's current main head as the branch point
   (the brief on disk may name an older head), and give that head in
   the resume message. Ask
   the user nothing about the conflict or failure itself. Its
   `NEEDS_DECISION` or `BLOCKED`, or a failed resume, goes to the user
   as in Feature review, and the feature waits. When it is done, run
   the feature review again, and once it is clean, restart landing
   from step 1.
5. In the user's own session, when the chain ledger records a story
   that an answer of the user's own created (Chains), or the dispatch
   request holds the merge back or signs off no landing steps, and the
   user has not already answered yes to `Land wf-X on main?` for this
   feature (this ask or a dispatcher's entry), first put `Land wf-X on
   main?` to the user, in category `commit-land` (recommendation: yes,
   with the review and suite result as the why, a skipped security
   review named with its reason; alternative: not now),
   and leave main at the recorded head until they answer. Otherwise
   that earlier yes, or the dispatch request's sign-off of the landing
   steps, is the approval and nothing is asked. The ask, like a
   dispatcher's `Land wf-X on main?` entry, holds, for each such story,
   the story's full text, what its brief adds to it, and each acceptance line the
   implementer would have to interpret. On "not now", the chain ends
   with the feature unmerged (Closing out). On the yes, if main has
   moved past the recorded head, redo steps 1-4 against main's new
   head (step 1 as its parenthetical says for step 5's redo); the yes
   still stands and is not asked again. Then fast-forward main to the
   feature branch with one bare call,
   `<this skill's dir>/script/fast-forward <main checkout> <feature
   branch> --expect <recorded main head>`. It checks that main still
   points at the recorded head, then merges. Exit 1 means main moved
   or the branch is not ahead: after a yes to `Land wf-X on main?`, when main
   moved, redo steps 1-4 as above with no new ask; otherwise stop and
   report it. Exit 2 or 3
   stops and reports the summary line and stderr to the user, with no
   fix round.
6. Run no test command. Check that the head step 5's fast-forward
   printed is the head that passed, as the feature ledger records it,
   and stop and report when it is not. A dispatcher does not run this
   step: Main landed checks main against the head last reported ready
   to land.
7. Once step 6's check passes, leave each deferred story the ledgers do
   not record landed as it is, and the epic unclosed while a deferred
   story or an unclosed sub-epic is left; when such stories are all the
   epic has unclosed after the closes below, the final report says so,
   names them, and asks whether to review them now. Close every other
   story of the epic the ledgers record landed in the project's tracker,
   then the epic, then its parent when every child of the parent is a
   closed sub-epic, the way the project's instructions say to close
   work, each with a reason naming main's new head. A story with no epic
   is closed alone. Then `bd label remove <id> <label>` takes
   `ready:dispatch` and `ready:define` off each bead you closed, and the
   first off the stories' epic if it stays open; report one that fails
   and carry on. Write a close the tracker refuses to the chain
   ledger as open, leave the epic open if a story's close was refused,
   and carry on landing. A project whose instructions name no tracker
   gets no close.
8. If a fix round ran, append its implementer's ledger,
   `.dispatch/ledger.md` in the feature's worktree, to the feature
   ledger after your own lines and write one line saying so to the
   feature ledger; skip this when that line is already there. Then, from the main checkout, remove the
   feature's worktree and branch with one bare call, `<this skill's
   dir>/script/cleanup-landed <feature branch>`, handled as Cleanup of
   landed work says: all the feature branches landed at once in one call. A dispatcher in a feature
   worktree stands in it, and the script refuses the worktree it runs
   from, so it runs nothing here: Closing out writes the line. Record
   main's new head in the chain ledger.
9. Close out.

A spike's push waits for the user's yes each time, as the brief's Spikes
line says. Push anything else, or open a pull request, only when the
user or the project's instructions say to; a standing instruction is the
go-ahead each time, with nothing asked. Without one, do neither and
never ask to, even where a push needs approval, unless they say to ask.
The final report names what is unpushed.

## Cleanup of landed work

Work provably on main, or on its feature branch, is removed by one
script, `<this skill's dir>/script/cleanup-landed [--into <branch>]
<branch>...`. It runs in the sandbox; a call the sandbox blocks asks
the user at most one yes in a session, as below. It proves each branch
landed before it writes,
removes the branch's worktree, deletes the branch, never forces, and runs
from any worktree. A story's branch is proven against its feature branch
with `--into <feature branch>`; any other branch against main. Run it as
one bare Bash call with nothing chained to it, no `cd`, `;`, `&&`, `|` or
`-C`, since a permission rule matches a call only when every part of
it matches. Never run it from a worktree it removes: it refuses that one
with exit 2. All feature branches landed at once go in one call, with no
`--into`; the story branches of one feature go in one call with that
feature's `--into`, one call per feature.

The remove of a fork in its restart case (Fork a fresh implementer) does
not go through the script: a refusal or denial there, in a dispatcher or in the user's own
session, is a failed resume, with no retry outside the sandbox, since the
fresh implementer needs W1 gone. That is deliberate (the fork's step 3
names the one denial that is passed, with a prune line). A fork past
200,000 tokens removes nothing: W1's remove is a cleanup line, run at
landing (Land a story step 3) or at "land the plane".

The script prints one line per branch, `<status> <branch>`, with details
on stderr. It exits 0 when every branch is removed or gone, 1 when any is
kept, 2 when it refused its input before any write. Handle each line:

- `removed` or `gone`: passes silently. Write nothing and ask nothing.
- `in-use` (a lock holder may be alive): write the exact call for that
  branch as a cleanup line and carry on. "Land the plane" tries it again;
  still `in-use` then, it goes to the user once.
- `blocked` (a directory the cleanup must write is not writable, nothing
  written): a blocked call, handled as below.
- `unproven` or `refused`, or exit 2: carry on, and put the branch to the
  user once, with the script's output. The same call is not run again in
  that session.

A dispatcher has no user to put anything to: its `in-use` line, and each
`unproven`, `refused` or exit 2 branch with the script's output, go into
its final report.

A dispatcher runs the script itself, and so does a coordinator in the
user's own session. A call the sandbox blocks, or one that prints a
`blocked` line, is a blocked call, never put to the user as a refusal.
Handle it by the first of these that fits, tried in order:

1. In a dispatcher: write the call as a cleanup line, which goes into
   its final report with no settings text.
2. The user has said "land the plane" in this session, the message
   you are acting on included, or yes to a cleanup ask (item 4): run
   the same call once outside the sandbox, through the permission
   prompt, with no ask.
3. The user said no to a cleanup ask in this session, or has approved
   no landing in it yet: write the call as a cleanup line and ask
   nothing. Where `Land wf-X on main?` is put (Land the feature step
   5, a dispatcher's entry), only the yes to it approves a landing;
   elsewhere any landing the user approved counts, such as a dispatch
   request that signs off the landing steps.
4. Otherwise ask the user one yes, in category `commit-land`, to remove
   the worktree and branch of each branch the call names, showing no
   command (recommendation: yes, since the script removes only what it
   proves landed; alternative: no, keeping them). On yes, do as item 2 says. On no, write the call as a
   cleanup line and give the user no command to run.

Handle the lines a call run outside the sandbox prints as for any call.
A denied prompt, in the sandbox or out of it, or a call still blocked
outside it, is written as a cleanup line and not run again before "land
the plane". Show the user a command only when they ask for it, except a
line that fails the check below. For the script's branches, try no
other way: no
`git worktree remove`, `git branch -d`, unlock, `cd`, `-C` or force.

A cleanup line is written to the chain ledger: the exact call, bare. The
line that a dispatcher's Closing out leaves goes straight into the final
report, the ledger being deleted by then.

The final report lists every cleanup line in full, in the order written,
as open until "land the plane". When the user says that phrase, check that
the main checkout has main checked out (if not, stop and tell the user),
then run the lines that pass this check, in that order, from there, with
no ask. The coordinator
(majordomo, in the user's session) makes the check before each line runs.
Agents in worktrees can write the ledger and the report's text, so a line
may not be one a coordinator wrote; the check judges the line itself. A
line passes only when it is one bare command, in one of these forms:

- this skill's `script/cleanup-landed`, by its absolute path, which may
  differ from the loaded skill's own only in the plugin version folder
  (a line written under another version still passes; another file of
  that name does not), then an optional `--into <branch>`, then one or
  more branch operands, nothing else;
- `git update-ref -d refs/heads/<B1> <S1>`, with `<B1>` matching
  `worktree-agent-[0-9a-f]+` (the branch Claude Code gives an isolated
  agent's worktree), no `branch refs/heads/<B1>` line in `git worktree
  list --porcelain`, and `<S1>` a 40-hex sha;
- `git worktree remove <W1>`, with no flag, `<W1>` an absolute path
  under the main checkout's `.claude/worktrees/` whose last part
  matches `agent-[0-9a-f]+` (an old fork worktree); git's "is not a
  working tree" counts as run;
- `git worktree prune`, with no operand.

Every operand matches `[A-Za-z0-9._/-]+`, does not start with `-` and
holds no `..`. At "land the plane", every cleanup line is run without
`--into`, so it is proven against main; the check applies to the line as
run. A story not on main comes back `unproven` and is put to the user
once. A line that fails the check is
not run: show the user the line verbatim and why it failed, and run it
only on their yes. Any other refusal from git goes to the user, never to
a force. Remove each line that ran from any ledger that still holds it.

## Settings, once

When a call to a script in this skill's `script` folder or in the
work-status skill's `script` folder, other than `cleanup-landed`, is
blocked or asks for permission, tell the user, once per session, to add
this to their user settings. Do not edit settings yourself. What you do
with the blocked call itself does not change, and it gets no cleanup
line: of these scripts, only a `cleanup-landed` call can, as Cleanup of
landed work says. A dispatcher, which has no one to tell, puts the
text in its final report. Show the complete JSON of the template below, with
`<dispatch scripts>` replaced by the real absolute path of this skill's
`script` folder and `<work-status scripts>` by that
of the work-status skill's `script` folder, the plugin version folder in
each replaced by a literal `*`. The JSON you show holds no `<` and no
placeholder word.

Template:

```json
{"permissions":{"allow":["Bash(<dispatch scripts>/save-diff *)","Bash(<dispatch scripts>/fast-forward *)","Bash(<dispatch scripts>/squash-fixups *)","Bash(<dispatch scripts>/make-ledger *)","Bash(<work-status scripts>/write-record *)","Bash(<work-status scripts>/list-records *)"]}}
```

Take the paths from this skill's folder as it is installed, so the home
folder and marketplace name are the real ones; the work-status skill's
folder is the sibling `work-status` of this skill's folder. Where this
skill's folder has the shape
`/Users/ann/.claude/plugins/cache/acme/bjornstack/1.2.3/skills/dispatch/`,
the text to show is:

```json
{"permissions":{"allow":["Bash(/Users/ann/.claude/plugins/cache/acme/bjornstack/*/skills/dispatch/script/save-diff *)","Bash(/Users/ann/.claude/plugins/cache/acme/bjornstack/*/skills/dispatch/script/fast-forward *)","Bash(/Users/ann/.claude/plugins/cache/acme/bjornstack/*/skills/dispatch/script/squash-fixups *)","Bash(/Users/ann/.claude/plugins/cache/acme/bjornstack/*/skills/dispatch/script/make-ledger *)","Bash(/Users/ann/.claude/plugins/cache/acme/bjornstack/*/skills/work-status/script/write-record *)","Bash(/Users/ann/.claude/plugins/cache/acme/bjornstack/*/skills/work-status/script/list-records *)"]}}
```

A path with no version folder is used as it is. Write every path
absolute, never with `~`: an entry with `~` does not match a call by
absolute path.

## Closing out

The ledgers are scratch state for this delivery and do not outlive it.
The chain ends when the feature has reached main, when the week's pause
closes it, or when the user says they will not rule now on one of: the
parked stories; the feature fix round's `NEEDS_DECISION`, `BLOCKED`,
round-five leftovers or failed resume, a landing fix included. In the
user's own session it also ends on "not now" to `Land wf-X on main?`
(Land the feature step 5). Until then the ledgers stay. A chain stop
that puts parked packets to the user is not an end: the ledgers stay until the user rules or
declines. Nor is a chain whose stories have landed while its epic
still has open stories (see Chains), nor one with a standing wait on
other work (Chains, Waiting on other work). When the chain ends, read every
ledger back, and an implementer's ledger still in a worktree unless
its story or feature ledger records that it was appended, and do
four things, and a fifth when you are a dispatcher.

**Name the unmerged.** A feature that has not reached main when the
chain ends (a parked story, the feature review open, an unfixed
squash conflict or rebase at landing, the week's pause, a "not now"
to `Land wf-X on main?`) is named
in the final report by its branch, with the stories landed on it
named as still in progress until the feature reaches main, and
whether its feature review ran. Its branch and worktree stay; picking
it up later is a new dispatch the user starts.

**Raise the rulings.** Two kinds of decision were made during the
work, and the ledger is the only place either was written. Agents
decided things on the user's behalf: an arbiter ruled a test wrong or
a claim false, you deferred or rejected a finding, the implementer
dropped an approach. The user decided things whenever something in
What reaches the user was put to them; the chain ledger holds every
one of those. List every ruling, agents' and the user's own, with the
story, what was decided, and why. For each, except the user's own
where ruling beads record them (below), suggest the record it
belongs in: a story decision if it only shapes this story, a project
decision if later work must honour it, or none. An agent's ruling also
needs the user's agreement, so name the story's commit on main, or
the feature branch it waits on; one they overrule becomes a follow-up,
or reopens the story if it changed the code. The ledger's `call` lines
are listed with the rulings. A call quoted in the dispatcher's
`Land wf-X on main?` entry or in majordomo's landing summary, and a
rule-settled call named there by its heading and `Source:` line, or
counted in that landing summary, is covered
by the landing yes: ask no separate agreement for it. Majordomo files
the follow-up for one the user overruled with the yes; close-out's
follow-up applies only to a call not shown at landing. Any call taken
under the grant that was not shown needs the agreement as any agent's
ruling does. The user's own rulings
need no agreement and no choice of record: in a project with beads (a
`.beads/` directory at the repo root) each is recorded as a ruling
bead, without asking, as below. Only the user's own rulings become
ruling beads: never a call an agent took (a `call` line or a
`calls.md` entry), an entry taken under the grant, a landing yes with
or without an amendment, an answer to a cleanup ask, or an agent's ruling the user only agreed to. The list goes in the final
report, not in a question before it, so it must carry everything the
record will need once the ledgers are gone. Write an agent's ruling
into the project's decision record only when the user's reply to the
report confirms its record and the ruling; until then the report
proposes and never says a ruling is recorded. In a project without
beads nothing is recorded for the user's own rulings, and the report
suggests a record for each of them as before (a story decision, a
project decision, or none), the user choosing one.
Where the final report is itself the record, say so in it: the report
and the user's reply are the entry, and nothing further is posted.

A ruling bead is type task, made with `bd create` in the project's
beads and closed at once with `bd close`. Its title is the question
as it was asked. Its description holds, in this order: `Question:` the
question as asked; `Options:` each option as put, one per line, when
options were put; `Answer:` the user's words, verbatim, in quotes;
`Picked:` the option answered, quoted as put, only when the answer is
"yes" or a pick; `Why:` the user's why, verbatim, in quotes, or `Why:
not given.`; `Story:` the bead id the question concerned, when there
is one. Its labels are `ruling`, `asked:<category>`, the area labels
of the bead the question concerned (with no such bead, the
`area:<area>` labels of the areas the work touches), and any label
the project's instructions require on every bead. The final report
lists each with its bead id and proposes no record for it. A ruling
bead the tracker refuses (its `bd create` or `bd close` fails) is
listed in the final report with its full text, and nothing is
retried.

User text reaches `bd` through a file, never the shell. Write the
description to the session scratchpad with the Write tool and pass it
as `--body-file`; the answer and the question may hold backticks,
`$(` or quotes that a shell would run or break on. Only the title
goes on the command line, through a quoted heredoc, as feedback does:

```bash
bd create "$(cat <<'__BD_INPUT__'
<title>
__BD_INPUT__
)" \
  --type task --labels '<labels>' \
  --body-file <scratchpad file holding the description>
```

Then `bd close <id>`.

**Promote the learnings, generically.** Keep an entry only if it
changes how later work is done: a constraint discovered, a defect in
the story or the brief, a convention the implementer missed, an
approach ruled out with the reason. Write each as the rule it implies,
not as the incident. "Stories that touch scheduling must name the
clock mechanism" is a learning; "the export story didn't say how to
fake the clock" is evidence, and goes after the rule as one line.
Where the cause is fixable, say where the fix belongs: a story defect
points at story-definition, a wrong test command at the
project's instructions, a missed convention at the conventions file,
a missing brief field at this skill. Put the suggestions in the final
report for the user to act on; do not apply them.

**Delete `.dispatch/<feature-name>/`.** Spawns, models, statuses,
paths, rounds, and findings that were fixed die with it. While the
feature has not reached main, delete everything in it except
`ledger.md`, trimmed to the feature branch, its worktree, the
recorded main head, the stories landed on the feature branch, the
cleanup lines not yet run and the stories the user's answer created, with
what each one's brief adds, so the dispatch that continues the epic finds
them. Once the feature has reached main, the final report alone carries
the cleanup lines. Keep the
directory's `work-status/` whether or not the feature reached main:
it holds the feature's record, which the owner reads.

**Leave the feature worktree to the coordinator (a dispatcher's).** A
dispatcher in its feature worktree, made or adopted, whose feature has
reached main does this last. An old-style dispatcher working from the
project root cleans up in Land the feature step 8 and does nothing
here. It runs once the ledger directory is cleared out, `work-status/` apart, and before the final
report is written and sent, since the report lists the line this step
writes. The dispatcher removes nothing: the script refuses the worktree
it runs from, and the dispatcher stands in that worktree. It writes
`<this skill's dir>/script/cleanup-landed worktree-<feature-name>` as a
cleanup line in the final report, for the coordinator to run (Cleanup of
landed work). A feature that has not reached main keeps its worktree and
its branch (Name the unmerged) and gets no line.

The final report to the user: what reached main with its commits,
the feature's branch if it has not reached main, a security review
that was skipped and why, what is parked and
why, the rulings (the user's own as ruling beads with their ids, with no
record proposed; an agent's ruling with its suggested record, also
awaiting agreement, and a deferred or rejected finding appears here
once, as a ruling), the promoted learnings with their suggested
fixes, the cleanup lines not yet run, each in full, what is unpushed,
any close the tracker refused at landing, and each story that landed as more
than one commit of a kind (structural or behavioural), from its chain
ledger line, with its commits and the implementer's reason any other
cut was too much work (a listed example or its own), a
story-slicing miss flagged as one,
so the user can decide what to do. Such a story lands as usual and asks nothing,
grant or not.

## What reaches the user

Only these, and always with a recommendation first. A decision put to
the user opens with the question, the recommended option and why it
is recommended, then the alternatives with their pros and cons, in
the shape Take or ask, below, gives for its kind:

- An escalation packet from the arbiter or the implementer.
- Leftover findings after round five, or a disputed finding.
- A selected finding or a call that contradicts a decision or tenet
  (see Fix rounds).
- A failing suite on main after merge.
- In the user's own session, an uncommitted change in the main
  checkout under a starting story's directories, and the one line, with
  no recommendation, for any other (see Build). A dispatcher is asked
  none: majordomo asks before it starts or restores one.
- A claim the tracker refuses, with its message (see Build).
- A story added to the chain that no answer of the user's created
  (Chains), before its implementer is spawned.
- In the user's own session, `Land wf-X on main?` (see Land the
  feature step 5), and the one yes to a blocked cleanup (see Cleanup of
  landed work).
- A pause line.
- The closing report.

Every question put to the user on one of these, the closing report
aside, is given a category when it is put, the nearest of these, and
never another:

- `commit-land`: commit, land, merge or push
- `scope`: what is in or out of the work
- `freeze-text`: wording to be frozen
- `technical`: how to build or fix it
- `process`: how the work is run
- `undefined-behaviour`: behaviour no text defines
- `taste-wording`: taste, wording or naming
- `cost`: a cost gate
- `other`: anything else; intent, why, acceptance and readiness
  questions fall here

Every ruling the user gives on one of these goes to
the chain ledger as one line: the story, the category, what was asked,
the options put, what they ruled, and why if they said, the ruling and
the why quoted verbatim. Close-out
reads it from there.

Calls without a dispatcher. A dispatch with no dispatcher writes
every call it takes without the user, a rule-settled one included
("Running as a dispatcher" defines both), into its ledger: the same
entry, in the layout of `calls.md`, and the same `call` line.

Take or ask. Load `bjornstack:take-or-ask` at three points only: an
escalation packet's question, a leftover finding, and a case the
acceptance leaves open. Their asks are take-or-ask's whole ask.
Every other kind above, a failed resume, a `failed` reason
and `Land wf-X on main?` included, runs no procedure: its entry is the
lead and one line per option, `<option>: <its gist>`, with no
constraint list and no `Working` appendix. The landing entry puts its
`calls.md` path, quoted calls, what Land the feature step 5 names for
each story the user's answer created, and diff range after the
options, as lines of their own. Take-or-ask's slots:

- constraints: the goal sentences of the story and its epic as the
  tracker holds them (written by the user through story definition),
  the project's tenets and decisions (the user) and rulings
  (close-out, and the coordinator after the user's pick), each able to
  back an option and to rule one out; a memory, on a question of fact
  only
- strict: yes
- recommendation: the escalation packet's recommendation settles an
  ask only under the unattended grant, never the coordinator's own
- kept: the kinds the grant keeps, listed under The unattended grant
  (the always-asked list), a failing suite on main, a spike's push, and
  fix now on a round-five leftover (it runs past the round-five stop)
- record: `calls.md`, or the ledger with no dispatcher
- rulings: the ruling-bead search in "Running as a dispatcher"

A take is written to the record as a call no rule settled, or as a
rule-settled call when a rule's file:line or bead id is its source, and
no `questions.md` entry is made. A goal sentence that settles the
question is its `Rests on:`. A case the acceptance leaves open that the
story's stated why settles is a take in the same way, listed at landing,
grant or not, unless it is a kind the grant keeps: its `Rests on:`
quotes the story's why. Without the grant, a leftover finding that is
none of the kept kinds and has one option left is a take, and with none
or more left it is asked; under the grant it is treated as The
unattended grant says. A packet that is a take, grant or not, is not parked or put up:
the same implementer resumes with the take appended to its brief under
"Rulings", marked "taken by dispatch from <its source>, not the user's"
(under the grant, with the grant's marking); like a grant entry, it
settles no later question and is left out of the Rulings a later brief
copies. A guess is a call headed
`## <story id>: Guess: <the decision taken>`
whose `Rests on:` reads
`Rests on: no goal sentence, a best guess; unknown: <what was lacking>`. A
`Need:` line goes to the agent that raised the question (the
implementer for a packet or for a case the acceptance leaves open, the
reviewer for a leftover finding), never to the user. A fact or
constraint supplied in answer counts only once you have checked it at
a file:line you can read, or, for a quoted goal sentence or rule,
against the tracker's text. An unchecked one that would rule an option
out makes the question an ask. A call that rests on such a fact names
it and who supplied it in its `Why:`. An ask, where take-or-ask's
step 4 gives one (two or more options left, or none) and the grant
does not settle it, is a `questions.md` entry whose first lines are
its heading and its `Category:` line, its body take-or-ask's ask with
the packet's recommendation as the suggested option. A ruling the user
gives in answer to a `questions.md` entry that states a constraint is added as
one and the check rerun, as take-or-ask's step 6 says.

The unattended grant. A dispatch is under it when the request states
the line `Grant: unattended` (a dispatcher: "Running as a dispatcher"
says where it arrives); the line only carries the grant the user gave,
and majordomo's "Cost and confirmation" defines what it removes and
keeps. Without the line nothing above changes. A call taken under it
is recorded as above, and a dispatcher writes no `questions.md` entry
for it. Under it, an escalation packet or a leftover finding is
treated in these ways, and every other kind above is put to the user as
without the grant:

- An escalation packet that carries a recommendation, when no tenet,
  decision, memory or ruling settles the question and the
  recommended option is none of the kept kinds listed below: the
  implementer resumes with that option under "Rulings" in its brief,
  marked "taken under the grant on <who>'s recommendation, not the
  user's". Such an entry settles no later question and is left out of
  the Rulings a later brief copies.
- A packet with no recommendation is asked. Nothing is taken on the
  coordinator's own pick.
- A leftover finding that is not a `must` takes land and file or
  reject when the reviewer named it, else land and file. A named fix
  now would run past the round-five stop, which waives a rule the
  project holds, so it is asked.
- Any of these whose option is of a kind the grant keeps is asked, as
  without the grant: landing on main, the text of a decision,
  changing a permission or a hook, anything that contradicts
  what was agreed (a story's text or acceptance changed, a rule the
  project holds waived), a story with no why, a finding the implementer
  disputes whatever option its reviewer named (a dispatcher writes its
  `questions.md` entry), or a leftover `must` finding whatever option
  its reviewer named. Majordomo's "Cost and confirmation" defines the
  list; it is stated here because a dispatcher does not load
  majordomo.
- A failing suite on main is asked, grant or not.
- No grant or ruling covers a push: the end of Land the feature says
  when to push and when to ask.

Everything else is yours to decide and record in the ledger. A
question to the user that you could have answered from the ledger, the
brief, or the project's instructions is a defect in this skill; note it
in the ledger so the closing report can suggest the fix.
