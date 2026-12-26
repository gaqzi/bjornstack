---
name: story-definition
description: "Turns a feature idea into thin, independently testable stories with acceptance criteria that an agent can implement without coming back with questions. Load whenever the user wants to define, scope, or break down a feature or epic, write user stories, acceptance criteria, Given/When/Then or Gherkin scenarios, slice work into increments, decide what the first deliverable or walking skeleton should be, or prepare work for agents to churn through. Also load when the beads design pattern reaches its breakdown step, or when a bead's acceptance field needs writing. Not for implementing a story, writing or planning tests, splitting a PR into commits, or scoping an experiment or spike."
argument-hint: "[feature idea, epic id, review <bead id>, or blank]"
---

# Story definition

`review <bead id>` as the argument means the user wants filed stories
checked, not defined: follow [Review mode](#review-mode-review-bead-id)
and none of the definition phases. A prompt that calls stories approved
and asks to file them means [Approved stories](#approved-stories), and
none of the definition phases either. A prompt that spells out an edit
to a filed story or epic means
[Editing a filed story or epic](#editing-a-filed-story-or-epic), and none of
them either.

A story is done when an agent can pick it up and finish it with only the
story, the epic, and the codebase. Every question the implementer would
have to ask is a defect in the story, and the point of this session is
to find those questions now, while the person who can answer them is in
the room. The only questions allowed to survive are decisions the user
has not made, and those are written down as open, not guessed.

Gherkin is used here for its shape, not its tooling. No step
definitions, no runner: a scenario is a readable spec that the
implementer transcribes into an integration test.

## Before starting

**Ask for intent, look up facts.** The user holds the mental model of
what the feature is for; extracting it is faster than building your own
and iterating on the delta. The codebase holds the facts: entry points,
existing patterns, what is already wired. Read the code before asking
anything the code can answer. An agent that asks the user which endpoint
to drive when the router is one grep away has wasted the user's time.

A question the code can answer is settled in this session, never
filed as a story: read the code for what shapes the story (entry
points, nouns, wiring), not to remove Then lines that already hold.
When the user is present, say what you are checking, so they can
answer it or stop you. When the code does not settle it and the user
is away, it is an assumption under the heading below, and the story
is written as if it holds. A question that needs a proof of concept
to settle is a spike; this skill does not write spikes, so name it
and stop.

**Starting from an epic or bead:** read its description, design, and
acceptance first. Ask only about the gaps. Writing to it follows
[Editing a filed story or epic](#editing-a-filed-story-or-epic).

**When the user cannot answer**: the user is away only when the
first prompt or the user says so. Otherwise they are present, even
when the session runs one turn at a time or has no tool for asking:
end the turn with your numbered questions and wait for the answer.
While they are away, sort each question by what would answer it. A
fact
the code does not settle but the user's setup or docs would is
recorded with the assumption you made under a heading "Assumptions
made in the user's absence". What the system should do in a case the
request did not cover, such as an upload in a file format the request
never named, is a decision the user has not made: write it as a
question under a heading "Open decisions for the user", not as an
assumption and not only as an out-of-scope line, which would decide
it. A detail left to the session is the exception, when
case 2 of references/session.md, "Technical choices the design
points to", makes it a call. Each entry says which stories it
affects; continue. Stop only when an assumption or an open decision
would change the feature's goal, not merely its shape, when a story
assumes a capability no story provides, as The story says, or when
the question is a spike, as above.

**Short path.** For a bug, or filling one acceptance field, skip to
[The story](#the-story) and the handoff checklist. A structural change
or a single story that builds code is not short: phase 3,
Architecture, in `references/session.md`, runs before it is drafted,
even when nothing needs slicing. Work that builds no code skips phase
3, as "Whether the architecture phase runs" below says. The other
phases are for a feature that needs slicing. Filling a field of a filed
bead follows [Editing a filed story or epic](#editing-a-filed-story-or-epic).

## Numbered threads

With the owner present, everything you put to them carries a thread
number: t1, t2, and so on, one sequence for the whole session, questions
and calls alike. A number is never reused or renumbered. The owner
answers with "t4: ..." and can give direction on any thread, a call
included, not only answer a question. There are two kinds of thread:

- **A question** is a decision the first prompt, the code and the rules
  leave open, other than a detail left to the session that
  references/session.md makes a call ("Technical choices the design
  points to", case 2). Give it its number, the options you see and the
  one you would pick, and ask for an answer. Never say or imply that no
  answer, or silence, accepts your pick. Several questions in one
  message each have their own number and each is asked for. A question
  never carries its own fallback and never says what happens without an
  answer, such as "if not, my pick stands" or "I'd treat that as
  settled; say if not": a pick with a fallback is a call hidden in a
  question.
- **A call** is a decision the prompt, the code or a rule settles, a
  technical choice that they point to, and a detail left to the
  session (references/session.md, "Technical choices the design
  points to"). A domain choice is a
  call only when the prompt, the code or a rule settles it, or when it
  is a detail left to the session (case 2 there, which says
  what is never one). A thread
  settles it only when the owner's answer there states that choice.
  State a call, never ask it, and never ask the owner to confirm it.
  Every call is one sentence of this form and nothing else, with no
  second "because", no list inside a call except the `; not` options,
  and no sizes or counts beyond the source. One call per line, with
  or without a list marker, is fine:
  `t<n> (call): <choice>, because <source>.`
  When there were other options a reader could expect, name them, at
  most four, with one reason they lost:
  `t<n> (call): <choice>, because <source>; not <option>, <option>: <at most six words>.`
  A name or package-structure call goes further in the design: a
  capability's name or an export's name, how the feature splits into
  capabilities, which part owns shared data, and which part
  coordinates the others. There each such call with a real contender,
  one no rule entry it cites rules out, is followed by its options,
  the pick included, each on its own line as
  `<letter>. <option>: <what it stresses or keeps together>` (a
  name's line also says where it misleads), and on each line but the
  pick's `; loses: <why the pick is better>`. Those lines are not part
  of the call. With the owner present, the message states such a call
  in the one-line form above; the owner asks why if they want it, and
  overrides it by its number and the option they want. A file, binary
  or module name is not such a call.
  Every name, a role's, a session's or a script's too, says what the
  thing does in the words the workflow already uses (a dispatcher runs
  dispatch), never an outside metaphor; a script that wraps a command
  names it (`rebase-and-exec-per-commit`).
  The source is one of: the prompt's words in quotes, `<file>:<line>`
  of the code, `<file>#<id>`, `<file>, <section>` for a rule entry
  with no id, a thread number, or, only for a builder's choice or a
  detail left to the session (references/session.md,
  "Technical choices the design points to"),
  `the session's pick: <reason>`. Your own understanding of how
  something works is not a source. A choice with several parts is one
  call per part. Example:
  `t7 (call): Ties sort by id, because t5 made ids the shown key; not by name: names repeat.`
  "t<n>: ..." from the owner rejects or reworks it; until then it
  stands on its source, not on their silence. Some items are asked
  even when a rule seems to settle them, and are questions, never
  calls; references/session.md, "Technical choices the design points
  to", lists them and says when each is asked. A call never rests on
  an open thread: state it after the answer, or make it a question.

An item that comes up while drafting is one of these two before the
draft relies on it: a call, stated with a number and a source, or a
question answered before any draft that rests on it is shown. Never
show a draft that rests on an open thread.

That covers the Goal questions, the Goal's exit test, the
verification asks, a draft you ask them to approve and the file name
you ask for: each is a numbered question. An answer to a thread is the
owner's words under that number. A question
the owner left unanswered is still open: ask it again under its own
number before any story, design line or other thread relies on it, and
never record an answer to it as the owner's. An unanswered exit test is
asked again, never paraphrased from another answer. Only the owner's own words
handing it back make it "the session's pick, owner deferred". The next
new thread takes the next number after every one used so far.

While the owner is away nothing is asked: open decisions are listed
under "Open decisions for the user". The Goal sentence, an
exit test, the approval of a draft and the name of the file are
questions only with the owner present; while away they are no open
decision and are listed nowhere.

## Loading the guidance

The project's strategies and tenets are in guidance/, beside this
file. Read guidance/index.md before the first design choice: it has
one entry per strategy saying when it applies, or when to skip it. For
each strategy that applies to a choice, read the whole strategy from
guidance/whole/<strategy>.md before you settle that choice. Each step
has its id in bold, `**<id>.**`; cite a step as `<strategy>#<id>`.
Read a tenet from guidance/tenets/<tenet>.md when an entry this skill
names is in it, or when you must choose between strategies. Read a
strategy's rationale from guidance/rationale/<strategy>.md only when
you must choose between strategies or need its reason. Read only what
the choices need. A path in this skill such as
`strategies/time-in-tests.md` or `tenets/practicality-beats-purity.md`
names that strategy's or tenet's copy in guidance/.

## The session

Five phases, each with a question and an exit test. Don't move on until
the exit test passes: every later phase builds on the one before, and
the usual failure of breakdown sessions is slicing before the goal and
the verification are pinned, then finding the slices don't add up.
Goal is below. Verification, Architecture, Skeleton, and Slices are in
`references/session.md`; read that file when the Goal exit test
passes, before asking anything about verification or slicing.

### 1. Goal

Ask what the feature lets someone do that they cannot do today, who
that someone is, and why they want it. Write the answer as a story
sentence:

> As a <role>, I need <capability>, so that <outcome>.

The role is a real actor, not "the user". The outcome is what they get,
not what the system does. Each clause is one phrase with no list in it.
Ask why the actor wants this until the answer is a single reason; that
is the outcome. If two reasons remain, it is two sentences: keep either
one here and the other becomes a second feature. The capability is what
gives them the reason kept. A kind, case or trigger of the same
capability, such as another export format or another reminder, is a
part of this feature, never a second feature. Each other thing the
draft mentioned is one of two kinds: a check on that capability (a field written, a place it is
shown, an input refused), which goes in the acceptance; or something the
actor would still want without this capability, which is a second
feature. A sentence that carries the checks reads as a paragraph.
A second feature that the prompt or the owner asks for stays in this
session as its own epic, filed with this one, with its own sentence,
black-box pair, design answers and stories. Only a second feature
nobody asked for goes out of scope.

**A phase is the smallest delivery worth landing.** It holds the fewest
stories that are useful to the actor once they are on main, usually two
to four. A feature that needs more is cut into phases in dependency
order, each useful with only the earlier ones landed. The feature is
one epic, and each phase is a sub-epic under it with its own sentence,
dispatched and landed by itself. A feature of one phase has no
sub-epics. Never merge or cut a story to reach the number.

  Not a sentence:  As a human ending a session, I need a pick in the
                   close dialog to land in the log as the outcome, my
                   words if I gave any, and where they came from, so
                   that the log reads as what happened and what I said,
                   nothing repeated and nothing Claude wrote.
  Sentence:        As a human ending a session, I need my words kept
                   verbatim, so that whoever later asks why can read
                   them.

Asking why: the log should read as what I said because someone will
later ask why. The capability that gives that is the words kept
verbatim. The source and the no-repeat rule are checks on it. The pick
landing as the outcome is wanted even when no words were given, so it
is a second feature, with its own epic filed beside this one.
Keeping "what happened" instead, with the pick as the capability and
the words as the second feature, would have been as valid.

Then write what is explicitly out of scope. Agents fill silence with
assumptions, and an unstated boundary is where they wander. Three or
four lines of "not this" prevent more questions than any amount of
"this".

An out-of-scope line must not settle a question the architecture
phase asks (phase 3), such as whether the system changes anything in
a system it does not own, or what marks an input as handled. Such a
question waits for phase 3, where it is answered from the prompt or a
rule, asked of the owner, or listed under "Open decisions for the
user". Do not propose a line that says the system does not do it, and
do not offer one as "strike or keep". Lines that settle no such
question are written and offered.

**Exit test:** the user can say, in one sentence, what is true after the
feature ships that is not true today. Ask it as a numbered question and
use only the owner's answer to it.

### Whether the architecture phase runs

Decide this right after the Goal exit test, before any question of
phase 2 or of the architecture phase (phase 3). Work builds code when
it changes anything a program reads: source, configuration,
infrastructure definitions, or text a program reads. Take the first of
these that fits:

1. Any part of the work builds code: phase 3 runs.
2. The work plainly changes nothing a program reads, such as a guide,
   a plan for writing, or a change to how people work: phase 3 is
   skipped. Say so to the owner in one line, its thread number and then
   exactly: "Skipping the architecture phase: this builds no code."
   Then go on.
3. It is unclear whether the work changes anything a program reads,
   such as rewording text a program might send. With the owner
   present, ask that as the next question, before any question of
   phase 2 or 3: "Does this work change anything a program reads?"
   Then take 1 or 2 by the answer. While the owner is away, decide it
   yourself, list it under "Open decisions for the user" as whether
   the work changes anything a program reads, with your call, and take
   1 or 2 by that call, saying the skip line when the call is that the
   work builds no code. This open decision never stops the session,
   whatever else does: go on by your call. It is listed only in this
   case; in cases 1 and 2 nothing is listed.

Now read `references/session.md` for phases 2 to 5. The rest of this
file is the story shape, the handoff checklist, and filing, which the
phases refer to.

## The story

Write each story in this shape. Leave out fields the story doesn't
need; don't fill them with "N/A".

```
Title: <what the actor gains, one line>

As a <role>, I need <capability>, so that <outcome>.

Out of scope: <what this story deliberately does not do>

Acceptance:
  <scenarios, a checklist, or scenarios with a line or two of checks>

Constraints: <a requirement neither a test nor a thing to observe
  proves, so a reviewer checks it, if any>

Depends on: <story that must land first, if any>

Notes: <a reminder, a pointer, or the verification mechanism and run
  count when there is no epic, if any>
```

The mechanism the verification needs and the run count go in the epic's
verification, or in Notes when the story has no epic. Any other drafted
line is sorted by who would catch it missing. A test proves it:
acceptance; a line that restates what a scenario's steps already say
is cut. A thing to deliver, a README section or a docstring, is proven
by observing it, so it is acceptance too, a checklist item written as
the fact that is observed. Neither a test nor a thing to
observe proves it, and a reviewer checks it: a constraint. The
cross-functional requirements, concurrency, performance, migration of
existing data, compatibility, permissions, where a thing is stored, are
usually constraints; one that a test of this story proves is acceptance.
None of these, because the implementer would find it anyway: a note when
it saves a search, a pointer into the code or a reminder of a step, or
nothing when the story already names the file or step it would point to.
Each constraint and each note is one sentence.

  As drafted:  Acceptance:
               Scenario: a third visitor permit is refused
                 Given resident R with two active visitor permits
                 When R issues a visitor permit for "KLM456"
                 Then the response is refused with reason "resident
                   already has two active visitor permits"
                 And no event is appended to the audit log

               Black-box: the third-permit refusal.

               Notes:
               - A refused request appends nothing to the audit log.
               - README Permits section: describe the two-permit
                 limit.
               - The count of active permits and the insert run in
                 one database transaction, so two requests at once
                 cannot both take the last slot.
               - The audit log's append is in app/audit.py.
               - The black-box scenario runs through the replay tool
                 under tests/replays, as one recorded session with
                 its expected audit log.
  Sorted:      Acceptance:
               (the scenario, unchanged)
               - The README's Permits section says a resident holds
                 at most two active visitor permits

               Black-box: the third-permit refusal.

               Constraints:
               - The count of active permits and the insert run in
                 one database transaction, so two requests at once
                 cannot both take the last slot.

               Notes:
               - The audit log's append is in app/audit.py.
               - The black-box scenario runs through the replay tool
                 under tests/replays, as one recorded session with
                 its expected audit log.

Taking it apart: this story has no epic, so the fifth note, the
mechanism the verification needs, stays in Notes. The first note
restates the scenario's last And, so it is cut. The second names a
thing to deliver, the README section, so it is acceptance, a
checklist item written as the fact that is observed. The third is a
requirement no test of this story proves, the scenario has one request
and a test sending two at once passes or fails by timing, and no thing
to observe proves it either; a reviewer reading the code checks that
the count and the insert cannot interleave, so it is a constraint, one
sentence. The fourth is something the implementer would find anyway,
where the audit log is appended; it is a pointer into the code that
saves a search, so it stays a note.

The title names the capability from the actor's side, not the
mechanism from the code's. It is the line someone scans in a story
tracker months later, so it should say why the behaviour exists. One
line that fits the list without wrapping; no fixed length. Verbs like
"refuse", "keep", and "tell" face the actor; "implement" and "add"
face the code and belong in the commit subject.

  Story:  Refuse a contact submission we cannot reply to
  Commit: Validate contact form email and address

An "and" in a title is a signal to stop and ask, not a ban: could
each half ship and be checked without the other? If both could, they
are two rules and two stories. This sorts titles of stories you
draft; it never splits a slice that phase 3's cut made. If one half is only seen through the
other, or both halves name one reason from two sides, it is one
behaviour and the "and" stays.

  Two rules:  Pin a note and share it with a colleague
  Split:      Keep a note at the top of my list while it is pinned
              Share a note with a colleague
  One rule:   Pin a note and see it first in my list

Taking it apart: the first title has an "and", so ask of each half
whether it could ship and be checked without the other. Pinning could,
checked by the pinned note coming first in the list, with nothing
shared; sharing could, checked by the colleague reading the note, with
nothing pinned. Both could, so they are two rules and two stories,
each titled by what its half gains. The last title has an "and" too,
so ask the same. Pinning could not be checked without the second
half: a pin is only seen through the note coming first, and seeing a
note first shows nothing without a pin. The first half is only seen
through the other, so it is one behaviour and the "and" stays. It is the same
rule as the first Split title, and either title will do.

The sentence follows the method in Goal: ask why until one reason
remains, name the capability that gives it, put the checks in the
acceptance. Something the actor would want without this capability is
a second story.

A story describes the end state of the behaviour its one rule
governs, as its actor's actions exercise it, not the difference from
today. In an existing system some of the story's Then lines already
hold; they stay, because the story is the requirement and the
implementer reads the code to find what is left to build. What those
actions do not touch is outside the story even when the implementer
would find it missing: a capability the story assumes, which the
system lacks and no story in the set provides, is a gap. Raise it to
the user as a decision; in their absence it is the assumption that
changes the goal, so stop, as Before starting says.

A structural story has no actor outcome: it reorganises code that
exists, with no behaviour change. Replace the sentence with one line
saying what it reorganises and which behavioural story needs it. A
missing capability is not structural work; it is a gap, as above.

### Scenarios or checklist

Use scenarios when the outcome depends on the setup, or when there is
more than one actor or system state the reader must hold in their head.
Use a flat checklist when there is one actor, the precondition is the
skeleton's default state, and the outcome is a list of observable facts.
Mixing is fine: a story with two scenarios and one checked fact is
normal.

The switch signal: a checklist item that starts to read "if X then Y,
but if Z then W" has become two scenarios. Write them as scenarios. A
bug fix with a trigger condition gets one scenario; a bug fix in the
default state gets a checklist.

A scenario says what an actor does through the entry point and what
is then observed, a response or the state the verification names,
with concrete values. How the test is built stays out of it: the
layer it runs in, a fake or fixture, how many runs must pass, the name
of a test, an eval, or a function other than the entry point. Each is
replaced by what it stands for, or moved out as a test decision. A
fake or fixture stands for an action or a state, and the scenario says
that in the domain's terms: "it is 23:59", not "the clock is faked".
The mechanism that provides it and the run count go in the epic's
verification, or the story's Notes when there is no epic; the layer
goes in the one black-box line at the end of the acceptance; a name
goes nowhere, because the implementer names tests and functions. A
checklist item is held to the same rule: it states a fact that is
observed, not a test that passes.

  Not a scenario:  Scenario: a bare pick of Failed is answered in chat
                     (black-box: eval close-dialog-bare-failed)
                   Given a recorded transcript where the close dialog
                     was answered G1: Failed, no note
                   And the human's next message is "the venue fell
                     through and nothing else fits the dates"
                   When Claude records the goal
                   Then the log has GoalFailed{goal: G1, source: chat,
                     reason: "the venue fell through and nothing else
                     fits the dates"}
                   Guardrail: 5 of 5 runs.
  Scenario:        Scenario: a bare pick of Failed is answered in chat
                   Given a session with open goal G1
                   And the human answered the close dialog with Failed
                     and no note
                   When the human writes "the venue fell through and
                     nothing else fits the dates"
                   Then the log has GoalFailed{goal: G1, source: chat,
                     reason: "the venue fell through and nothing else
                     fits the dates"}

                   Black-box: the bare pick of Failed.

Taking it apart: "black-box" is the layer and "eval
close-dialog-bare-failed" the name of a test, so both leave the title;
the layer goes to the black-box line, the name nowhere. "A recorded
transcript where the close dialog was answered" is a fixture that
stands in for the human answering the dialog, so it becomes that
action, the human answered the close dialog with Failed and no note.
Replaying a recorded transcript is the mechanism, so it goes to the
epic's verification. "5 of 5 runs" is how many runs must pass, so it
goes to the epic's verification. "Claude records the goal" is the
system's step, not something the actor does, so it cannot be the When;
the actor's action is writing the message, so the message moves from
the And to the When. The transcript also carried the open goal G1, a
state, so it becomes a Given in the domain's terms: a session with
open goal G1. Left are the state, one action, and the one thing
observed.

One step, one thing. A handle (G, D1, T5) marks a thing; what follows
a handle without a new handle of its own is that thing's attributes,
including a handle the step refers back to, G in "D1 open under G".
An actor's name, Claude or the human, is not a handle. A Given
introduces one thing, with the attributes it is created with; a When
is one action; a Then observes one thing, an event with the fields
checked on it, a response field, or a state, an absence included. A
step with a second new
handle, a second action or a second observation is that many steps,
each after the first an `And` on its own line, so the reader sees
where every fact enters. A thing no later step names or checks is
cut, because it is setup the implementer must build with nothing to
check it against. When a story has two or more scenarios and they
open with the same Given steps, write those steps once under
`Background:` above the scenarios; a scenario that needs one of those
steps different or absent takes that step out of the Background, back
into every scenario's own Givens.

  Crowded:   Given a session with goal G, decision D1 open under G with
               criteria C1 to C4, and thread T5 "Best Greek pick is 2h
               by bus from the airport. OK?" open under G, asked by
               Claude
             When the human writes "T5: no, two hours with the kids is
               a no. Keep transfers under 30 min."
             Then ThreadResolved{thread: T5} is appended and
               CriterionAdded{on: D1, origin: T5} with a text holding
               "30", and no DecisionMade is appended
  One each:  Given a session with goal G
             And decision D1 open under G
             And thread T5 "Best Greek pick is 2h by bus from the
               airport. OK?" open under G, asked by Claude
             When the human writes "T5: no, two hours with the kids
               is a no. Keep transfers under 30 min."
             Then ThreadResolved{thread: T5} is appended
             And CriterionAdded{on: D1, origin: T5} is appended with a
               text holding "30"
             And no DecisionMade is appended

Taking it apart: the Crowded Given introduces the new handles G, D1,
C1 to C4 and T5, so it is that many things, one step each. No later
step names or checks C1 to C4, so the criteria are cut. D1's step
names G, the Then names D1, and the When and the Then name T5, so
those three stay, each with the attributes it is created with: T5's
question, the G it refers back to and its asker stay on T5's line.
The Then observes three things, two events appended and one not, so
it is three steps, each carrying the verb they shared. The story has
one scenario, so there is no Background.

Quote texts, bare the handles. A text is something someone wrote: a
message, a thread's question, a criterion's wording, a field's
contents. A text is written in double quotes, exactly as it is, and
spelled the same in every step that carries it; so is a fragment of a
text a step checks, "30" above. A number or a pick from a fixed set
(120.00, Failed, unchecked) has one spelling and stays bare; a number
inside someone's words is part of the text. A handle such as G, D1 or
T5 stays bare, and its text may follow it in quotes. A Then that
checks for a text an earlier step wrote, in a Given, the When or a
column an earlier step reads, carries that text in quotes, not a
description of it and not its handle. A Then that checks for no such
text either writes the words it checks for, as the outline's messages
below do, or describes the text and leaves the words to the
implementer. In an Examples
table the quotes sit in the cell or around the placeholder in the
step, either will do, never both.

  Inferred:  Given a session with goal G
             And decision D1 open under G with criteria C1 Europe
               and C2 sea ≥ 18°C
             When the human writes "D1: the water has to be warm"
             Then Claude's last message names the criterion this
               serves
  Verbatim:  Given a session with goal G
             And decision D1 open under G
             And criterion C2 "sea ≥ 18°C" on D1
             When the human writes "D1: the water has to be warm"
             Then Claude's last message names "sea ≥ 18°C" as the
               criterion this serves

Taking it apart: the Then checks that Claude names the criterion
warm water serves, and that criterion is C2, so the Then checks for
a text the Given wrote, C2's wording. It carries that text in quotes,
spelled as the Given spells it, rather than only describing it as
"the criterion this serves" or only naming C2. The criteria's
wordings are texts, so the Given quotes them too. By the rule above,
D1, C1 and C2 are one step each, and C1, which no later step names or
checks, is cut. C2 and D1 are handles and stay bare. The human's
message was already quoted.



When one rule has many instances (validation rules, thresholds, a
calculation over cases), write a Scenario Outline with an Examples
table: one row per instance, every row a requirement. The outline
counts as one scenario however long the table is. Say in one line,
the last line of the acceptance, which scenarios run through the
black-box layer, or that none do. It comes after every scenario
and every checklist item, as in the sorted example under The story,
and outside the gherkin fence when there is one.
A web page's browser scenarios follow `strategies/testing__web-ui.md`
instead of the boundary rule below: a page story adds a browser
scenario for an interaction the page did not have, and only for that
(`testing__web-ui#story-adds-interaction`). A new rule, case or view
state of an existing interaction adds none. The exception is a case
that `testing__web-ui#story-adds-interaction` puts in the browser, such
as one only a browser shows: it adds no new browser scenario, and the
black-box line names it as a named step of that interaction's browser
scenario. For every other black-box scenario, a story adds none unless
its rule is reached through a boundary the epic has no black-box pair
for, and then adds that boundary's pair; a story with no epic carries
that pair itself, one scenario per side of its rule. The rest are pinned
in unit tests of the function that holds the rule; the story names
neither the function nor the tests. The story keeps the whole
requirement visible, and the test suite stays proportionate. Don't push
the table down into the epic or a comment: a rule the user can't see in
the story is a rule the user can't correct.

A column that a Then step reads holds the value the reader checks,
written out in every row, even when the same value sits in a column
an earlier step reads: the cell says `"no venue fits"`, not `reason`.
A field name is a fine cell when the name is what is checked, as
`<field>` is below; it is a defect when it stands in for the value,
because that is a check the implementer has to invent.

A table is for instances that differ only in values. When cases differ
in shape, a different Given, a different kind of Then, write them out
as separate scenarios: three scenarios that each read as a sentence are
more expressive than one outline whose columns strain to hold them. A
story with two or three written-out scenarios on each side of its rule
is normal, not a smell.

**Outline example** (one rule, three instances, no black-box row:
the submit is an interaction the page already has,
`testing__web-ui#story-adds-interaction`):

```
Scenario Outline: an invalid field is refused with its reason
  Given the contact form filled in validly
  And <field> is <value>
  When the visitor submits
  Then the form is shown again with "<message>" against <field>
  And no message is sent

  Examples:
    | field   | value           | message                     |
    | email   | "bjorn.example" | must contain @              |
    | address | "Oslo, Norway"  | must be in Sweden           |
    | robot   | unchecked       | confirm you are not a robot |
```

followed, outside the fence, by the acceptance's last line,
`Black-box: none.`

**Scenario example:**

```
Scenario: a recorded ledger entry cannot be removed
  Given a ledger with one posted entry of 120.00 to account 4000
  When the accountant requests its deletion
  Then the entry is still present
  And a reversal entry of -120.00 is appended referencing it
```

**Checklist example** (the story's default state is a ledger with one
entry):

```
Acceptance:
  - GET /ledger/{id} returns 200 with the entry's amount, account, and recorded_at
  - The response is byte-identical on repeated calls
  - An unknown id returns 404 with an empty body
```

## Handoff checklist

Run this per story before filing, then once across the set, except on
[Approved stories](#approved-stories). For each item, the fix is to put
the answer in the story, move the decision to the epic, or split the
story. Never leave it for the implementer to guess.

Per story:

- Does it pass each of dispatch's readiness checks in
  `references/readiness.md`? A story that fails one is refused by
  dispatch, so the reviewer at the end of this checklist runs them
  again.
- What would an agent have to ask the user to implement this? Answer
  it, or record it as an open decision for the user.
- Does any line turn a case the owner gave as an example (of a risk, a
  remedy, or what is allowed) into a requirement, the preferred fix or
  a closed list? Keep it an example unless they said it is the only one
  allowed; when their words leave that open, ask.
- Does the story, the skeleton included, build only what its one rule
  needs? Each mechanism, file or deliverable it builds is needed for
  that rule's scenarios to pass, or is a fact its checklist observes
  about that rule, like the README section stating the permit limit.
  A part another rule needs goes to that rule's story, whatever
  acceptance line could be written for it here; a step the repo's
  conventions ask of every change, a design record or a manifest, is
  listed in no story.
- Is every noun in the scenarios defined in the story, the epic, or the
  codebase? Check the codebase, don't assume.
- Does any scenario or checklist item say how the test is built (a
  layer tag, a fake, a run count, a test name) instead of what the
  actor does and what is then observed? The black-box line at the end
  of the acceptance is the one place a layer belongs.
- Does any step hold a second new handle, action or observation, or
  set up a thing no later step names or checks?
- Does any Then describe, or name by its handle, a text an earlier
  step wrote?
- Could it be implemented in a way that passes its acceptance but is
  not what the user wants? Read each scenario as an adversary looking
  for the laziest passing implementation. If one exists, the acceptance
  is too loose. The usual leaks: an assertion of the form "is not X",
  which anything else satisfies, so state the expected value; a rule
  left to a model's judgment where a model drives the system, which
  passes every scenario and can be talked out of the rule, so a
  constraint says that code decides it on the value the model
  extracted; and a story wholly true today or once another story
  lands, which has
  nothing of its own to build; its lines belong in the story whose
  rule they show.
- Does every rule about time, limits, or retries have a scenario at
  its edge? Just inside and just outside the window, the first run
  with no history, the attempt after the last retry. Without the edge
  the implementer picks one and the user discovers it in production.
- When a failure is handled, does the story say which failures: what
  counts as transient and is retried, what is permanent and is not?
- Does the story cover concurrency, permissions, performance,
  migration of existing data, compatibility, and where a thing is
  stored, where they apply, in Acceptance when a test proves it and in
  Constraints when none does? These hide behind a well-defined entry
  point.
- Does any constraint state what a test of this story or a thing to
  observe proves, or any note other than the verification mechanism
  and run count state a requirement? The first is acceptance; the
  second is a constraint, or acceptance when a test of this story or a
  thing to observe proves it.
- If the verification needs a mechanism (a controllable clock, expiring
  a key, a captured outbound message), does the epic, or the story's
  Notes when there is no epic, say which one? "Fake the clock" is not
  an instruction when the expiry lives in Redis. When a rule depends
  on the time, is the approach to time decided first, citing
  strategies/time-in-tests.md, before a clock mechanism is named?
- Does the verification ask for an eval, a model run against a prompt
  or skill an agent loads? Does it name the scenario or checklist item
  the eval proves, one whose behaviour no script check could catch?
  That item's Then steps or fact are what the eval asserts; the
  prompt it runs goes with the mechanism and run count. With no such
  item, drop the eval, tell the user in one line, and let a script
  check prove what it would have.
- Does a mechanism it names (a command, flag, file, field, label or
  agent) clash with a decision or with a tenet in the project's
  CLAUDE.md? Run `script/context --area <area>` for each area the
  story touches: each `area:` label on the bead, plus each area whose
  dirs in `.beads/workflow-project-areas.json` hold a file the story
  names (no areas file: the labels alone). Without `script/context`,
  read the decisions
  `bd list --type decision --label area:<area> --status closed` lists.
  With no decisions for those areas, or no bead, check the tenets
  alone; with neither decisions nor tenets, skip the check and say so
  in one line. Remove a
  clashing mechanism, or name the decision by id (a tenet by its
  number) and say which wins. A story that would win goes under "Open
  decisions for the user"; never settle it yourself.
- Does it hand an agent a judgment (settling a question, taking a
  call, choosing an option)? It names every input the agent may settle
  it from, and who may write each.
- When an acceptance item has an agent decide a case, is the agent
  given the text the story changes and the texts that text points to?
  Does the case state each fact its expected answer turns on that
  those texts leave open when the case is silent?

Across the set:

- Do any two stories disagree on a shared contract: an error shape, an
  id format, a field name? Move the contract to the epic.
- Does any story's scenario contradict the epic's design or
  verification section? The epic wins, so fix the story or change the
  epic deliberately.
- Does the dependency graph say what can run in parallel, and has
  every shared resource the parallel stories touch been settled in the
  epic?

Then have a reviewer who did not write the stories run the readiness
checks; their author reads them knowing what was meant, and dispatch
will not. Spawn one fresh subagent with none of this session's
context, on a middle-tier model: checking text against a list needs
no stronger one. Give it the absolute path of
`references/readiness.md`, the repository's path so it can confirm
that a named entry point exists or is one this story or an earlier
story in the set builds, and the epic and every story in full as they
will be filed: sentence, scenarios or checklist, constraints, notes
and `Depends on` lines. Ask it to run every check on each story, the
dependency check across the set, to change nothing, and to return one
line per failure, `<story>: "<the check, verbatim>": <the
passage that fails it>; <what an implementer would have to guess>`,
or the single word `ready`.

Fix each flag as you fix a checklist item. When the reviewer misread
the story, rewrite it so it cannot be misread that way; a flag is
never dismissed with the text left as it was. When the fix needs a
decision the user has not made, record it under "Open decisions for
the user" instead. Then spawn a fresh reviewer the same way over the
whole set, told which flags became open decisions so it does not
raise them again. After the second round, show any flag still open to
the user with the stories, the reviewer's line quoted. Where no
subagent can be spawned, run the checks yourself and say so in one
line in the message that shows the stories.

Before showing the stories, load workflow:feedback and run it over this
session. Its counts line for story-definition goes in the message that
shows them.

Then show the stories to the user before filing. They are the ones who
will see what the session missed.

## Filing

When stories are stored as beads, load the beads-workflow skill and
follow its create checklist. The mapping is:

- In a feature cut into phases, "the epic" below is the story's sub-epic
  and "the feature" its phase, so the sub-epic holds its phase's
  sentence and everything its stories need; what two phases need is in
  both. For a boundary an earlier phase has a black-box pair for, it
  names that pair by the earlier sub-epic's id and adds none. The
  feature's epic holds only the feature's sentence and out-of-scope
  lines. Each sub-epic takes a `blocks` dependency on each earlier one
  it needs.
- The feature's story sentence and out-of-scope lines go in the epic's
  `--description`, followed by its assumptions and open decisions
  under their headings; a story with no epic carries them in its own.
- The verification decisions from the Verification phase (entry point,
  observed state, stubs, the feature-level happy and unhappy scenarios)
  go in the epic's `--acceptance`. That is the evaluation protocol,
  which beads-workflow places in acceptance, not design.
- When the Architecture phase ran, its answers, each with its source,
  and its open decisions, under a heading "Architecture", with shared
  contracts, the language and harness the unit tests run in
  (or that the feature is all glue), and anything parallel agents
  would collide on go in the epic's `--design`; for a lone story with
  no epic, they go in that story's own `--design`. No list of unit
  tests goes anywhere: the implementer writes them for every rule
  whether or not a story names them.
- Each story's sentence and out-of-scope lines go in `--description`,
  with its notes at the end of it. Its scenarios or checklist go in
  `--acceptance`, its constraints in `--design`, which beads-workflow
  defines as how the thing is built, and each story takes
  `--parent <epic>`. Stories don't repeat the epic; the parent link is
  the one hop back. `bd create --parent` copies the parent's labels to
  the child, so before creating a child under an epic that carries
  `ready:dispatch`, run `bd label remove <epic> ready:dispatch`; the
  review that Filing ends with puts it back when every open child
  passes.
- Scenarios, in the epic's acceptance and in a story's, go inside one
  fenced ```gherkin block holding the Background, the scenarios and
  any Examples table. The other verification decisions, checklist
  items and the black-box line stay outside it as plain lines, the
  black-box line last. `bd
  show` renders the field as markdown and drops the indentation of
  plain lines; the fence keeps it. A field holding backticks is
  passed through a quoted heredoc, with the terminator on its own
  line:

  ```
  bd create "<title>" --acceptance "$(cat <<'EOF'
  <the acceptance>
  EOF
  )"
  ```
- `Depends on` becomes a `blocks` dependency. No dependency, no edge.
- Once filed, any line of the epic or a story names a story by its
  bead id, never by its place in the list ("story 3"), because a
  place changes when stories are reordered and an id does not. While
  drafting, a number may stand in: renumber every reference whenever
  drafts are reordered, and once every story has its id, replace each
  number with the id of the story it stands for. `bd update` replaces
  a whole field, so resend the whole field, through the heredoc above
  when it holds backticks.

Filing is writing the new beads, before the review below: taking
`ready:dispatch` off their epic, creating each, adding its own
`Depends on` edges, in `bd create` or after it, and replacing numbers
with ids. Every other change to a filed bead, one filed in this session
too, follows
[Editing a filed story or epic](#editing-a-filed-story-or-epic).

Once filing is done, dependencies and id references included, run
[Review mode](#review-mode-review-bead-id) in this session on each epic
you filed stories into, and on each story you filed that has no epic,
as `review <bead id>` would, without being asked. Label from that run's
result alone: the handoff checklist's earlier reviewer rounds set no
label. Stories not filed as beads are not reviewed.

When the session cannot file the stories itself, it gives the stories
and the exact commands in its message, or in the stories file. It
never writes a script or any other file than the story and design
output.

Without beads, the same shape goes in one file the user names, asked
for as a numbered question, epic
section first, stories after, with the dependency summary at the end.
A story there names another by its title.

### Approved stories

When the owner's prompt calls stories approved, such as "The stories in
<file> are approved; file them.", file them as written. Before filing,
run no [Handoff checklist](#handoff-checklist) and no reviewer round,
and do not show the stories again. The review after filing judges them,
so a story that would fail it is still filed, and then reported.

## Editing a filed story or epic

Every change to the description, acceptance, design, notes or blocking
dependencies of a filed story or epic follows this, in a definition
session too; [Filing](#filing) says which writes are filing instead.
The `ready:dispatch` label lets an unattended run pick a story up, so
it comes off what is being changed:

- A labelled story: take it off the story and off its epic.
- An epic: take it off the epic and off every open child, as [Review
  mode](#review-mode-review-bead-id) step 2 counts them; with no open
  child, do the same for each open sub-epic.
- An unlabelled story: change no label, not on it, its epic or a sibling.

Remove it with `bd label remove <id> ready:dispatch`, before the write
that makes the edit or in the same command ahead of it, never after.

Write an edit the owner's prompt spells out as asked, with no second
showing: before the write, show no draft, ask for no approval, and run
no handoff checklist or reviewer.

An edit is not a filing. After it, run no review and add no label back;
the review that [Filing](#filing) ends with follows filing only.

## Review mode (`review <bead id>`)

Tells the user which filed stories dispatch would refuse, and labels
`ready:dispatch` what dispatch will take. It takes one reviewer round
and changes no field other than the `ready:dispatch` label: run no
other `bd` command that writes, fix no story and spawn no second
reviewer. The rest of the handoff checklist is not run.

1. Read the bead with `bd show <id> --json`. An epic is reviewed as
   every open child of it or, when it has none, as each open sub-epic in
   turn; a story is reviewed alone. Either way the reviewer also gets
   the epic's text, when there is an epic.
2. `bd list --parent <epic> --all --limit 0 --json` lists the epic's
   children; a sub-epic is not counted as one, but is an epic of its
   own. A child is open when its status is open, in progress, blocked or
   hooked. "This chain", in the dependency check, is the epic's open
   children in dependency order, for a one-story review too. A story
   with no epic is its own chain.
3. Spawn the reviewer as the last part of the
   [Handoff checklist](#handoff-checklist), from "Then have a
   reviewer", says to spawn and ask it, up to its one line per failure
   or `ready`; its "Where no subagent can be spawned" sentence applies
   too, with that line in the report. These things differ:
   - The stories are already filed. Say so, and that what
     `references/readiness.md` says about stories not yet filed does
     not apply.
   - Give it the epic and each story as `bd show <id> --json` holds
     them: title, description, acceptance, design, notes and blocking
     dependencies, each dependency with its id, status and epic, and no
     comments.
   - Give it the chain's ids in order. The repository's path lets it
     check whether a dependency outside the chain has landed.
   - For a one-story review, also give it the chain's stories before
     that one, as context, and ask it to check only that one.
   - Also give it, as context, each story of every sub-epic that blocks
     the reviewed stories' sub-epic, directly or through another, and
     say that an entry point such a story builds counts as built by an
     earlier story in the set.
   - It names each story by its bead id.
   - Nothing is fixed afterwards.
4. Set the labels from the reviewer's return yourself, with
   `bd label add <id> ready:dispatch` and
   `bd label remove <id> ready:dispatch`; the reviewer changes nothing.
   A review you ran yourself labels what passes, like any other, from
   your own checks.
   - A reviewed story that passed every check gets the label; one that
     failed loses it.
   - After an epic review, the epic gets it when it has at least one
     open child and every open child passed; otherwise it loses it.
   - After a one-story review, never add it to the epic. Remove it from
     the epic when the story failed or another open child has no
     `ready:dispatch` label.
   - Change the label on no other bead.
5. Report each failing story by bead id with each check it fails,
   verbatim from `references/readiness.md`, the passage that fails it
   and what an implementer would have to guess. A story the reviewer
   flagged is failing: report the flag as given and never list the
   story as passed. Then list by bead id the stories that passed. Give
   a story you did not review, such as a child that is not open or a
   one-story review's sibling, no line of its own, not even to say it
   was left out. A failing story's passage may name its blocker.

## Relation to test design

A scenario is an integration test at lower resolution: Given is the
state with its overrides, When is the driver, and the Then steps are
the comparisons on what that one action produced. The test-writer
follows the protocol for the test file's language (go-red for Go,
generic-red for a language without its own), transcribes the black-box
scenarios and rows into that layer, and turns each Examples table into
a table test of the pure function that holds the rule. Unit tests are
written for every rule whether or not the story names them; a story
lists none. A row proven in a solitary test is not re-proven in the
black-box layer. The skeleton story is the invariant test at system
scale, and every later story is an override on it. If a scenario cannot
be expressed as one state, one action and the observations that follow
from it, the story is asking for two things.

## Install / Update (`/story-definition install`)

When the user runs `/story-definition install` or
`/story-definition update`, read `references/install.md` and follow it.
It manages the `## STORY DEFINITION` section of the project's CLAUDE.md.
