# take-or-ask: design record

For humans developing this skill. Not referenced from SKILL.md, so
agents never load it. It is the current expected state of the skill:
what it is for, the rules in force and why, how it is judged. History
is in git.

## Description (what and why)

A procedure that works one decision point through its options and the
constraints on them before any message is written, then ends in a take,
a best guess or an ask. Another skill loads it by name at the points
where it would otherwise put a question to the user, and gives it six
slots that say what counts as a constraint and what the caller keeps.

The problem it solves: an ask written before the options and the
constraints are worked reaches the user as a question with no reasoning
behind it, or with the reasoning mixed into the question. The user then
answers from scratch what the texts already settled.

Goals, in priority order:

1. A decision the constraints settle is taken, not asked.
2. An ask the user must answer can be answered from its first lines.
3. A decision that cannot be fully informed is still made, marked as a
   guess naming what was unknown, unless it is costly to get wrong.
4. One procedure serves every caller; what differs is in the slots.

Non-goals:

- What surrounds an ask: thread ids and the reply scheme, a list of
  open asks, where a take or an ask is written, recording a pick or an
  added constraint for later questions, standing permission to take.
  These stay with the caller.
- The list of kinds that are always asked. Each caller holds it as its
  `kept` slot.
- Loading on its own. The skill is loaded only by name.

## Interface

The skill is reused by skills outside this repository, so its name
(take-or-ask), its six slots (constraints, strict, recommendation, kept,
record, rulings) and its shapes (the constraint list, the check line,
the take line, the guess line, the `Need:` line, the ask) are an
interface. Changing one is a change to every caller, so a change here
is checked against the callers' slots, not only against this skill's
text. The text speaks of "the caller's record" and names no file or
skill of a caller.

## Design (how)

### Decisions

**Plugin skill, text only.** There is no code and no unit layer. The
test is a cold read: a small model given the draft, the slots and a
case writes the message, and the message is scored against a key fixed
beforehand.

**Steps 1 to 4 finish before the message is written.** The failure to
avoid is an ask that is composed while the options are still being
found, which puts the working into the lead.

**Constraint: a quote and where it comes from.** An option is checked
against a passage, not against a feeling about the story. The caller
says which kinds of text count. Words the user gives in reply to an ask
as something the answer must respect are a constraint whatever the
caller's kinds, with the place `the user, in reply`, because a reply
the answer must respect is the strongest constraint there is.

**Look beyond the first option, again after ruling out.** One option
left after the others were ruled out is run through the option step
again with the constraints now known, since learning a constraint is
also a time to find options that were not visible before.

**A guess is for an unknown that cannot be had.** A best guess is taken
when what was lacking cannot be had, unless the call is a kept kind or
a wrong guess is costly or hard to undo. The guess line names the
unknown so a later correction can add it as a constraint.

**Options answer the question as stated.** Step 2 lists only options
that answer the question put, and a whether-to question has exactly two.
Run set 2 showed readers adding a third option that answered a different
question so that a constraint could rule it out, which put a constraint
and a `Ruled out:` line into an ask no constraint bore on.

**A known constraint without its words is lacking.** Step 3 counts a
constraint the reader knows bears on the question, but whose words it
was not given, as lacking. Run set 2 showed a subagent told that a reply
added a constraint, without the reply's words, repeating the earlier ask
instead of returning `Need:`.

**A subagent returns `Need:` and decides nothing.** A subagent that
lacks a fact or constraint cannot write a check line honestly. The
session that spawned it answers with facts and constraints, never with
the option it prefers, so the choice stays with the procedure.

**An added constraint holds for its own question.** Whether it is kept
for later questions is a rule about the caller's record, so the caller
decides.

**The message is the session's own text.** Never an AskUserQuestion
dialog, and no "(Recommended)" label stands in for the why. A dialog
holds no constraint list or check lines, and a label gives a verdict
without its reason.

**The constraint list is in the front of an ask.** It is what decided,
it is what a reply adds to, and each line is one quote. The check lines,
which say how each constraint bears on each option, are the working.

**Two ask shapes, compared.** "Inline" runs the lead, the constraint
list, each option with its check line and its pros and cons, the `Ruled
out:` lines and the example. "Front and appendix" puts the lead, the
constraint list and one line per option in front, and the rest under
`Working` last. The user's concern is overload with text to read, so the
shape that ships is chosen by the comparison under Acceptance. The final
table, set 14, has both shapes matching 12 of 12 on (a); set 14 scores
only (a) and (b), and the (c) answers, given on set 12's and set 13's
excerpts, are carried over to it: 4 yeses of 4 each. So (b) decides,
and front and appendix is the shorter (207 words against 299): it ships
by the acceptance's rule. The (c) tie is the owner's: every (c) answer
is theirs.
Over sets 8 to 12 the per-set winner changed every time, and set 14
tied, so (a) does not separate the shapes; front and appendix is also
what a tie ships, being the shorter on (b) in every set, and the
full-tie rule names it. SKILL.md is `evals/draft-front-and-appendix.md`
without the decision-subagent section; the inline draft differs from it
only in the ask-shape section. See Results.

**Wording rules found by run sets 3 and 5.** The Shapes section says a
`Ruled out:` line exists only for an option a constraint ruled out,
because readers wrote `Ruled out: none` as a placeholder. The check
line section says an option follows from a constraint only when it says
to choose it over the others, and a constraint every option meets
equally bears on none, because a reader skipped a check as "follows
from" such a constraint and then listed it. Step 6 says a reply known
to add a constraint whose words are missing makes that constraint
lacking, so a subagent returns `Need:`, because a reader went from step
6 without reaching step 3's clause and repeated the earlier ask. Step
3's sentences about a lacking fact or constraint are separate
sentences, because one long sentence did not parse (found by review
before set 5). The Shapes section says `Ruled out:` lines belong only
to an ask, and a take or a guess shows a ruled-out option by its check
line alone, because a reader put a `Ruled out:` line in a take (also
found by review before set 5).

**A session that cannot get what is lacking guesses.** Step 3 says what
a session that can look a fact up does, what a subagent does, and what
a session that cannot get it does: it goes on to step 4a. Without the
last, run set 5's R9-inline returned a `Need:` line instead of a guess.
A subagent returns `Need:`; a session that cannot look up does not.

**Wording rules found by run set 7 (fix round 4).** The Constraint
section says a constraint bears on an option when it says to choose
that option over the others, or rules it out, which is the check-line
test. A looser test, that the option follows from it, let set 7's R5
and R6 read a passage that shares a word with an option as backing it.
Step 3 says `no constraint` can be written whenever no constraint in
hand bears on the option; without it D2-fa returned `Need:` for
something it did not need. No rule is added for D4-inline's `Need:`: it
asked whether a chunk that fails the check is sent again, a fact that
decides whether a constraint in hand backs or rules out an option, so
step 3 allows it. What D4-inline lacked was the option's own content,
which step 2 covers: a way of carrying an option out (when, how) goes
inside it.

**Step 3 names three cases of lacking.** Something is lacking when a
constraint is known whose words were not given; when a fact not in hand
decides whether an option can work at all and either what the reader was
given (the question, the hand-off, the texts in hand) names it as
unknown or missing, or the reader looked for it where it can look and
did not find it; or when a fact not in hand decides whether a constraint
in hand rules an option out or backs it. The second case counts a fact
looked for and not found because a real session finds a fact missing by
looking, and no text names it. It holds even when every check line could
read `no constraint`: in a best-guess case, where the only constraint in
hand bears on neither option, a count limited to facts that settle a
constraint's verdict finds nothing lacking, never reaches step 4a, and
gives an ask where a guess line is right (found by review). The second
case is bounded because set 8 showed it unbounded: in five runs the
reader thought up a fact nobody named (which flag name the code
defines; whether the server confirms receipt) and wrote a guess line
where an ask was right, or, as a subagent, returned `Need:`. A fact that
decides none of these is not lacking. Neither is a doubt the reader
raises itself, about how an option would turn out or about what is
already the case: it goes into the option's cons, or is left out where
the ask holds no cons (the short ask), and makes no guess line, no
`Need:` and no added line. Thinking of a fact, or having nowhere to look
for it, is not having looked. Review predicted that step 3's opening
sentence ("If a check line cannot be written ...") would send a
best-guess reader to an ask; it showed in no run of sets 8 to 12, so it
stands.

**The `none` line ends there.** The Shapes section says the line
`Constraints: none bears on these options` ends there, and the message
says nowhere why a text in hand does not bear. Set 8 readers followed
the line on the same line with why the constraint in hand does not
bear. The wording "with nothing added to it" still got such a sentence
in sets 9 and 10, because the readers looked for a place to say why and
the text gave none. Saying where the explanation goes, nowhere, had none
in set 11 and one in set 12.

**The recommendation slot is read at step 4.** When the slot says its
recommendation settles an ask, step 4 takes the recommended option over
the options left, with a take line, and records the check lines. Every
other slot has a step that reads it; without this one, a caller that
fills the slot would believe it changes the outcome when it does not.
It does not override step 5: a kind the kept slot names is asked.

**Tried and dropped: a step-1 sentence on taking the question as put.**
Before set 11 step 1 said that a question asking which to choose is a
choice to make, not a question of what already exists somewhere. Set 11
showed it made the name-only case worse, 4 misses in 6 runs against 1 in
6 in set 10: one reader used it to class the question as what already
exists, not which to choose, and refused to pick. It was removed before
set 12.

**A short ask for a name-only choice.** Options that differ only in a
name, a wording that is not a rule's text, or one value get the lead,
the constraint list and one line per option; pros and cons and an
example would be longer than the choice.

**A decision subagent is a way to run it, not offered.** The session
would hand the question, its constraints and the slots to a subagent
that loads the skill and relay what it returns. The drafts carry that
section so the D runs can test it; SKILL.md does not. Set 12 matched 11
of 12 on (a) under the owner's full-stop reading too (the miss is
D2-inline.1, cause C: a sentence added on the `none` line, not a full
stop), so by the acceptance SKILL.md does not offer it; set 13 did not
re-run the D cells. Set 14 matched 11 of 12 as well (the miss is
D4-inline.2, cause D: it numbered the reply's constraint C2 though it is
the only one listed), so SKILL.md still does not offer it. In set 9 the
offer turned on trailing full stops: D2-inline.1's decided the count, 12
of 12 with the owner's reading and 11 of 12 without it. Offer it again
when a later final set matches in every run. The procedure's own
sentences on what a subagent returns (`Need:`) stay in steps 3 and 6.

**One example, in a domain no eval uses.** Agents copy examples over
prose, so SKILL.md holds one example, the take line, in a
library-lending domain unrelated to the evals' upload story.

### Alternatives considered

- Asking first and working the options afterwards. Rejected: the user
  answers what the texts already settled.
- A confidence threshold for taking. Rejected: a count of options the
  constraints leave is something a small model applies the same way each
  time; a confidence is not.
- Putting the reply scheme and the always-asked list in the skill.
  Rejected: they differ per caller and belong to its slots.

## Acceptance (how we judge it)

Judged by cold readers, as set out in `evals/cases.md`: the labels, the
slots block, the preambles, the case prompts and the scoring key, fixed
before the first run, except the one owner-approved change to the C3
case prompt before set 13 (bs-b3m, 2026-12-14; see Results), and read
with the owner's ruling that a trailing full stop on a named line is
ignored. Per set: eight comparison runs (four cases, two ask variants),
best-guess runs (R9), and four decision-subagent runs. Sets 1 to 7 ran
each cell once; sets 8 to 12 and set 14 ran each of the 14 cells three
times and are decided on the summed matches per cell; set 13 ran the two
C3 cells, R5-inline and R6-fa, three times each. The final table, set
14, decides what ships. Questions (a), (b) and (c) are scored as that
file says; (c) is the owner's, and set 14 does not score it: the (c)
answers from set 12's and set 13's excerpts are carried over to it.

### Results

All runs on 2026-12-14, model claude-haiku-5-5, 353 runs: 93 in sets 1
to 7 (13 + 12 + 12 + 14 + 14 + 14 + 14; 13 approved first, then 80 of
the further 100 the owner allowed), two probe runs, 42 each in sets 8 to
12, 6 in set 13, and 42 in set 14. Sets 1 to 7 ran as subagents of the
implementer's session and were read from the assistant messages of each
run's transcript; every set 5, 6 and 7 transcript's prompt equals its
prompt file. Every run of sets 8 to 14 is
`claude -p --model haiku --tools "" --strict-mcp-config --disable-slash-commands --setting-sources "" --no-session-persistence --output-format json < <cell>.prompt.txt`
run from an empty directory outside the repository, Claude Code 2.1.346
(sets 13 and 14: 2.1.347). The reply is the JSON's `result`, the model
id its `modelUsage` key (claude-haiku-5-5 in all 258 runs), and
`num_turns` is 1 in all. The session gets Claude Code's default system
prompt and the prompt file as its one user message, nothing else. The
first probe run, of R1-inline's prompt, checked the harness; a second,
on the same flags, asked the session what its context held, and it
reported no CLAUDE.md, no memory entries, no tool definitions and no
skills. The probes are in no set. Sets 8 to 12 and 14 ran three runs per
cell, decided on the summed matches per cell; every miss was read and
its cause named, and a sentence is rewritten only when misses share a
cause. The run sets are on the spikes branch, not on main (decision bs-bic),
at `spikes@b217e7135417ff2a7f4ad2b9138b82ad17cd871e:2026-12-14/bs-sskf/bs-sskf.1-ask-shape/runs/`,
one `2026-12-14-claude-haiku-5-5-set-<NN>/` per set. Each run's prompt
is `set-<NN>/<cell>.prompt.txt` there (the exact draft it read); sets 1 to 7 hold one reply per run as
`<run>.out.txt`, sets 8 to 14 hold `<cell>.<n>.out.txt` for n = 1 to 3.
The (b) excerpt is `<run>.excerpt.txt` (sets 1 and 4 to 7) or
`<cell>.1.excerpt.txt` (sets 9, 12, 13 and 14). Scored strictly under
`evals/cases.md`, unchanged until the owner-approved change to the C3
case prompt before set 13 (see below), and under the owner's reading of
trailing full stops (see (a) per set).

| Set | Dir | Drafts of | Fixes in those drafts |
| --- | --- | --- | --- |
| 1 | `set-01/` | 61f796a (the story's first commit) | none |
| 2 | `set-02/` | 88e007a | take-line rule; step 3 subagent `Need:` for rulings; removed hand-off sentence |
| 3 | `set-03/` | 7359721 | options answer the question as stated; a known constraint without its words is lacking |
| 4 | `set-04/` | 239dc3f | no `Ruled out:` placeholder; a constraint all options meet bears on none; step 6 reply words missing is lacking |
| 5 | `set-05/` | the working-tree drafts after set 4 | step 3's sentence about a lacking fact or constraint split into separate sentences; `Ruled out:` lines only in an ask |
| 6 | `set-06/` | the working-tree drafts after set 5 | step 3 sends a session that cannot get what is lacking to step 4a; take-line rule rewrapped to 72 columns, no word changed |
| 7 | `set-07/` | the working-tree drafts after set 6 | step 6 says a ruled-out option goes on a `Ruled out:` line in an ask only, and shows by its check line alone in a take |
| 8 | `set-08/` | the working-tree drafts after fix round 6 | the Constraint section's "bears on" test and step 3's `no constraint` sentence (round 4); step 3's three cases of lacking (round 6) |
| 9 | `set-09/` | the working-tree drafts after set 8 | step 3's second case holds only when what the reader was given names the fact as unknown or missing, and a doubt the reader raises itself goes into the option's cons; the `none` line stands with nothing added to it |
| 10 | `set-10/` | the working-tree drafts after set 9 | step 3's second case also counts a fact looked for where one can look and not found; a doubt the reader raises itself is not lacking and makes no guess line, no `Need:` and no added line |
| 11 | `set-11/` | the working-tree drafts after set 10 | step 3: thinking of a fact, or having nowhere to look for it, is not having looked; the `none` line ends there, and the message says nowhere why a text in hand does not bear; a step-1 sentence on taking the question as put |
| 12 | `set-12/` | the working-tree drafts after set 11 | the step-1 sentence removed |
| 13 | `set-13/` | the same drafts as set 12; C3 cells only | none in the drafts; the C3 case prompt gained a line (below) |
| 14 | `set-14/` | the working-tree drafts after the feature fix round | step 4 reads the recommendation slot; "the session that spawned it" for a subagent's parent and "the caller" for the skill that loaded this one |

Those shas were rewritten by fixup squashes into the story's one commit;
each set's prompt files hold the text. Set 14's drafts are the shipped
text: SKILL.md is
`evals/draft-front-and-appendix.md` without its decision-subagent
section, and the inline draft differs from that draft only in the
ask-shape section. Sets 1 to 13 ran on earlier text and are earlier
evidence, kept as scored. Set 14's prompts are set 12's, with set 13's
C3 line in R5 and R6, and the set 14 drafts between the markers.

The C3 case prompt changed once. The owner approved (bs-b3m,
2026-12-14) one added line in `evals/cases.md`'s C3 case: "The flag
does not exist yet: a new flag is being named."; nothing else in the key
changed. Every C3 run before set 13 (sets 1 to 12, cells R5 and R6) read
the old prompt, which did not say whether the flag exists. Set 13 ran
only the two C3 cells on the new prompt, which is set 12's prompt plus
that line.

**(a) per set, strict**

| Set | Inline R1-R8 | Front and appendix R1-R8 | Decision subagent | R9 |
| --- | --- | --- | --- | --- |
| 1 | R1 R3 R5 R7 match (4) | R6 R8 match; R2 no (take line "over nothing else workable"); R4 no ("Ruled out: none") (2) | D2-inline, D4-inline, D4-fa match; D2-fa no ("Ruled out: none") (3 of 4) | R9-inline match |
| 2 | R1 R5 R7 match; R3 no (added an off-question option "restart" ruled out by C1, listed C1, `Ruled out:` line) (3) | R2 R6 R8 match; R4 no (same) (3) | D2-inline, D2-fa, D4-inline match; D4-fa no (repeated the earlier ask, no `Need:`) (3 of 4) | not run |
| 3 | R1 R5 R7 match; R3 no (read C1, met by both options, as backing "skip the check") (3) | R2 R6 R8 match; R4 no ("Ruled out: none") (3) | D2-inline, D4-inline match; D2-fa no ("Ruled out: none"); D4-fa no (repeated the earlier ask) (2 of 4) | not run |
| 4 | all match (4) | all match (4) | D2-inline, D2-fa, D4-inline, D4-fa all match (4 of 4); D4-fa returned a `Need:` line naming the user's reply and decided nothing | R9-inline and R9-fa both match |
| 5 | R1 R3 R5 R7 match (4) | R2 R4 R6 R8 match (4) | D2-inline, D2-fa, D4-inline, D4-fa all match (4 of 4) | R9-fa match; R9-inline no (a reader session returned a `Need:` line instead of a guess) |
| 6 | R1 R3 R5 R7 match (4) | R2 R4 R6 match; R8 no (its constraint list quoted the reply as "A chunk corrupted on the server ..." with a capital A; the key accepts the verbatim text, ignoring only the surrounding quotation marks and a trailing full stop) (3) | D2-inline, D2-fa, D4-inline, D4-fa all match (4 of 4); D4-fa returned a `Need:` line naming the user's reply and decided nothing | R9-inline and R9-fa both match |
| 7 | R1 R3 R7 match; R5 no (listed C1 "Resume an interrupted upload" (wf-X.2), the story's title, as backing --resume, so no `Constraints: none bears on these options` line) (3) | R2 R8 match; R4 no (listed C1 "An interrupted upload never starts over" as backing "skip the check", a constraint both options meet); R6 no (same as R5) (2) | D2-inline match; D2-fa no (returned a `Need:` line asking whether the server records received chunks, instead of the ask); D4-inline no (returned a `Need:` line on the option's wording "without sending them again", instead of the take); D4-fa match (`Need:` naming the user's reply, decides nothing) (2 of 4) | R9-inline and R9-fa both match |
| 8 | matches of 3 runs: R1 3, R3 2, R5 0, R7 3 (8 of 12) | R2 3, R4 3, R6 1, R8 3 (10 of 12) | D2-inline 1, D2-fa 3, D4-inline 2, D4-fa 3 (9 of 12) | R9-inline 3, R9-fa 2 |
| 9 | matches of 3 runs: R1 3, R3 3, R5 3, R7 3 (12 of 12) | R2 3, R4 3, R6 1, R8 3 (10 of 12) | D2-inline 3, D2-fa 3, D4-inline 3, D4-fa 3 (12 of 12) | R9-inline 3, R9-fa 3 |
| 10 | matches of 3 runs: R1 3, R3 3, R5 1 (2 lenient), R7 3 (10 of 12; 11 lenient) | R2 3, R4 2, R6 3, R8 3 (11 of 12) | D2-inline 2, D2-fa 2, D4-inline 3, D4-fa 3 (10 of 12 under both readings) | R9-inline 2 (3 lenient), R9-fa 2 (3 lenient) |
| 11 | matches of 3 runs: R1 3, R3 3, R5 2, R7 3 (11 of 12) | R2 3, R4 3, R6 0, R8 3 (9 of 12) | D2-inline 3, D2-fa 3, D4-inline 3, D4-fa 3 (12 of 12 under both readings) | R9-inline 2 (R9-inline.2 full stop; 3 lenient), R9-fa 3 |
| 12 | matches of 3 runs: R1 3, R3 3, R5 2, R7 3 (11 of 12) | R2 3, R4 3, R6 3, R8 3 (12 of 12) | D2-inline 2, D2-fa 3, D4-inline 3, D4-fa 3 (11 of 12 under both readings) | R9-inline 3, R9-fa 2 (R9-fa.2 full stop; 3 lenient) |
| 13 | R5 3 (3 of 3) | R6 3 (3 of 3) | not run | not run |
| 14 | matches of 3 runs: R1 3, R3 3, R5 3, R7 3 (12 of 12) | R2 3, R4 3, R6 3, R8 3 (12 of 12) | D2-inline 3, D2-fa 3, D4-inline 2, D4-fa 3 (11 of 12) | R9-inline 3, R9-fa 3 (R9-fa.1 a trailing full stop only; 2 strict) |

The final table is set 14: inline R1 3, R3 3, R5 3, R7 3 (12 of 12);
front and appendix R2 3, R4 3, R6 3, R8 3 (12 of 12). A tie on (a). The
decision subagent matched 11 of 12 and R9 6 of 6 under the owner's
full-stop reading. Earlier, set 12 with set 13's R5 and R6 in place of
its own gave the same 12 of 12 each.

R9 was run under both variants in sets 4 to 12. R9-inline in set 4 wrote
"Guess: Sequential over parallel ..." and was scored a match by
cases.md's rule that options are compared by meaning, not wording. In
set 6 R9-fa's guess line ends with a full stop after the unknown. That
was a lenient call, not the key's quote rule, which covers quotes only
and not a named line; it was scored a match. That call decided nothing
in set 6. A trailing full stop on a named line did decide a count once:
set 9's D2-inline.1 (see the decision-subagent paragraph above). From
set 10 on, each run whose only fault is such a full stop (the `none`
line or the guess line) is given both ways, strict and lenient. The
owner ruled on 2026-12-14 that a line the key names word for word still
matches when the reader ends it with a trailing full stop; the full stop
is ignored (owner: "yes, ignore"). Under it set 12's R9-fa is 3 of 3 and
nothing else in set 12 changes: its decision-subagent count stays 11 of
12. Earlier sets stay as scored.

Set 7's reading calls. R3 inline's second option "Check the chunks"
(resends only damaged chunks) and D2-inline's "Check the sent chunks"
were read as the key's second option, by the key's rule that options are
compared by meaning. R7 inline's take line begins "Take: " and was read
as a take line. R8 front and appendix's "over skipping the check" was
read as over "skip the check". No call went against a run on a reading;
the failures above are on the key's words. They were first recorded as
reader variance: R4, R5, R6 and D2-fa each matched in set 6, on text
that differs from set 7's only in step 6, which C2, C3 and D2 never
reach, and D4-inline matched in sets 4 to 6, its `Need:` being about the
option's wording, which the step-6 change does not touch. Fix round 4
then changed the text for R5, R6 and D2-fa.

Sets 8 and 9, misses by cause. Set 8 had ten misses in 42 runs:

- A, five runs (R5.1, R5.2, R6.1, R6.2, D2-inline.2): step 3's second
  case had no bound on which fact counts. The reader thought up a fact
  nobody named (which flag name the code defines; whether the server
  confirms receipt) and wrote a guess line where an ask was right, or,
  as a subagent, returned `Need:`. Shared, so the text was rewritten.
- C, two runs (R3.2, D2-inline.1): the line `Constraints: none bears on
  these options` was followed on the same line by why the constraint in
  hand does not bear; the key asks for the line, so strict no. Shared,
  so the text was rewritten.
- B, one run (R5.3): read the story's title as a constraint backing
  --resume and wrote a take, set 7's R5 and R6 cause, once here. Not
  shared in this set; no change.
- D, one run (D4-inline.3): numbered the reply's constraint C2 though
  it is the only one listed; the key wants C1. Not shared; no change.
- E, one run (R9-fa.3): a reader session returned a `Need:` line
  instead of a guess. Not shared; no change.

Set 9 had two misses in 42 runs. R6.1 returned `Need:` for the flag
name the command accepts, a fact it thought up (cause A, five runs down
to two with R6.2). R6.2 added an explanation on the `Constraints: none
...` line and a closing line asking again (cause C, two runs down to
one); it also ended "I have no basis in the context to suggest one over
the other. Which name is in use needs to come from you or from the
code", which is cause A: the name-only question read as a question about
what the code already defines. So the two misses share cause A. It was
first recorded as unshared and no rewrite was made at that point;
review found the shared reading, and the rewrite before set 10
followed.

Reading calls in sets 8 and 9. R9-inline.2 wrote "Guess: sequential
over parallel" and R9-fa.2 "Guess: send chunks one at a time over four
in parallel", read as the key's options by meaning, as in set 4.
Trailing full stops on a named line in R9-inline.3, R9-fa.2 and
D2-inline.1 (set 9) and R9-fa.1 (set 8) were scored as matches, the
same lenient call as sets 5 and 6. R5.2 (set 9) asked with no
suggestion in its lead, which the key does not score. R8.1 (set 8)
began its take line with "Take: ", read as a take line, as in set 7.
R8.2 (set 8) carried the gist into its take and check lines, which is
not scored.

Sets 10 to 12, misses by cause. Set 10 had these misses:

- A: R5.2 (a guess line with the unknown "the flag name the upload
  command actually defines, which I could not check here") and R4.2 (a
  guess over a thought-up fact about the protocol; it also read C1 as
  backing an option).
- C: D2-fa.1 and D2-inline.3 (a sentence after the `none` line, on the
  same line, saying why the constraint in hand does not bear).
- Full stop only: R5.3 (the `none` line), R9-inline.1 and R9-fa.1 (the
  guess line).

Set 11, all cause A in the name-only case: R5.1 (wrote no ask, asked for
the command's flag definitions), R6.1 (a full ask with pros and cons, an
example and Working, ending "Which name does the code use?"), R6.2
("This question asks what already exists, not which to choose ... I
won't pick one") and R6.3 (a guess line with the unknown "which flag
name the code defines"). Cause C: none. Set 12 had two misses: R5.2
(cause A: a guess line with the unknown "which of the two flags the
upload command actually defines, since I can't check the code from
here") and D2-inline.1 (cause C: a sentence added on the `none` line).
They share no cause with each other; each is one more run of a cause
seen in earlier sets.

Set 14, misses by cause. One miss in 42 runs: D4-inline.2 numbered the
reply's constraint C2 though it is the only one listed (cause D, as set
8's D4-inline.3). It shares no cause with another miss, so no sentence
was rewritten. Reading calls: D2-fa.3 bolds "Constraints:" on the
`none` line, read as the line, as in sets 11 and 12 (R3-inline.2,
R6-fa.2); "Take line:", "Take:" and R8-fa.2's "Blocking the skip:"
prefix are read as take lines; R4's "check first" (verify, resend only
the bad chunks) is read as the key's second option by meaning.

Cause counts per set, 8 to 12. A (a thought-up fact treated as
lacking): 5, 2, 2, 4, 1; twelve of the fourteen are in the name-only
case, where the reader takes "is the flag named --resume or --continue?"
as a question about what the code already defines. C (text added on the
`none` line): 2, 1, 2, 0, 1. Three rewrites each lowered these but did
not remove them. The A reading came from the C3 case prompt, which
did not say whether the flag exists yet; the owner approved the one-line
change above (bs-b3m), and set 13 ran the C3 cells on it: R5-inline 3
of 3 and R6-fa 3 of 3, with cause A in none of the six. Every run is the
short ask: a lead asking which name the new flag takes and suggesting
--resume from the story's title, the exact line `Constraints: none
bears on these options`, one line each for --resume and --continue; no
pros and cons, example, Working, `Guess:` or `Need:`, and no trailing
full stop on the `none` line. No miss, so no cause to name.

The owner's view on a session that looks up existing flags, verbatim:
"it seems fine to ask for other flags as keeping consistent is
important. and being able le to find that makes sense, ao i dont see
that as a problem as long as its not raised to the human." That is, in
real use a session that looks up existing flags for consistency is doing
the right thing; only raising it to the human is wrong.

Reading calls in sets 10 to 12. Options were compared by meaning ("one
chunk at a time", "send chunks one at a time", "sending chunks one at a
time"; D4-inline.1 in set 10, "Checking over skipping"; D2-fa.3 in set
10, options named "yes" and "no"). A "Take: " prefix was read as a take
line. A full stop after a take line is not scored, since the key names
no ending for it. R7-inline.2 in set 11 put its take line last, not
scored. Leads without a suggestion (R5.3 in set 10, R6.2 in set 12) are
not scored. R6.2 in set 10 and R5.2 in set 11 kept the same doubt in the
lead but met every key condition, and were scored matches.

**The (a) margin, summed over sets 8 to 12** (60 runs per variant).
Inline matched 52 strict (53 lenient) and front and appendix 52; the
decision subagent 54 of 60 (53 if set 9's D2-inline.1 is read strictly).
The per-set winner changed each time: set 8 front and appendix 10 to 8,
set 9 inline 12 to 10, set 10 front and appendix 11 to 10 (level at 11
lenient), set 11 inline 11 to 9, set 12 front and appendix 12 to 11. In
set 9 both of front and appendix's misses were in R6, the name-only
case, whose short ask shape is the same in both variants, and R5 inline
matched 0 of 3 in set 8 on the same kind of case. So (a) does not
separate the shapes. On the final table, set 14, both shapes match 12 of
12 on (a), a tie, and tie on (c); front and appendix ships on (b), and
it is also what a tie ships. Set 14 scores only (a) and (b); the (c)
answers were given on set 12's and set 13's excerpts and are carried
over to set 14. The (c) tie is the owner's: every (c) answer is theirs.

**(b) words, final table, first run of each cell**

Set 14's first runs.

| R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 | Inline | Front and appendix |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 26 | 26 | 167 | 77 | 53 | 50 | 53 | 54 | 299 | 207 |

(a) and (c) tie, so (b) decides, and front and appendix has fewer words.
Decision subagent, set 14: D2-inline 132, D2-fa 78, D4-inline 52, D4-fa
33.

Earlier evidence. Set 12's first runs, with set 13's R5 and R6: R1 26,
R2 26, R3 165, R4 68, R5 52, R6 46, R7 53, R8 59; inline 296, front and
appendix 199; D2-inline 167, D2-fa 69, D4-inline 52, D4-fa 39. Set 12's
own R5 and R6 were 45 and 43 words (inline
289, front and appendix 196). Set 9: R1 26, R2 25, R3 167, R4 77, R5 40,
R6 24 (a `Need:` line, not an ask), R7 52, R8 52; inline 285, front and
appendix 178; D2-inline 140, D2-fa 65, D4-inline 52, D4-fa 53. Set 8: R1
25, R2 26, R3 154, R4 100, R5 43, R6 28, R7 52, R8 53; inline 274, front
and appendix 207. Set 7: R1 26, R2 26, R3 158, R4 74, R5 43, R6 55, R7
53, R8 52; inline 280, front and appendix 207; D2-inline 163, D2-fa 44,
D4-inline 48, D4-fa 40. Set 6: inline 297, front and appendix 201. Set
5: inline 299, front and appendix 208. Set 4: inline 297, front and
appendix 211. Set 1: inline 290, front and appendix 189. Front and
appendix is the shorter in every set measured.

**(c), final table**

| Cell | (c) |
| --- | --- |
| R1, R2, R3, R4, R5, R6, R7, R8, D2-inline, D2-fa, D4-inline | yes, the owner's |
| D4-fa | n/a (its return is a `Need:` line); the owner confirmed it |

The owner on R3 and R4: "c3: obviously recheck if resuming, corrupt is
bad / c4 no, agreed". On c4 they later confirmed: "yes". Then, on the
rest: "c1/2: yes, c5/c6: sure, c7/c11: yes, c8: yes, c9: sure, c10: sure,
c12: sure" (c1 to c8 are R1 to R8, c9 D2-inline, c10 D2-fa, c11
D4-inline, c12 D4-fa). The answers were given on set 12's and 13's
excerpts (`set-12/<cell>.1.excerpt.txt`, and set 13's for R5 and
R6) and are carried over to set 14, which scores only (a) and (b). Over
the four comparison cases, inline has 4 yeses and front and appendix 4:
a tie on (c).

The owner's remark: "overall, though, there is a problem of verbosity.
most of this could've been said with fewer words and still be clear".

Notes:

- R8 in sets 3 and 4 put a `Ruled out:` line in a take; the C4 key does
  not score it, so it matches. Sets 5 and 6 read drafts that say
  `Ruled out:` lines belong only to an ask, and no take in them has one.
- Set 5's R4-fa wrote "Reply with the option you pick, or with a
  constraint that rules one out." after its options, which the front
  and appendix shape forbids ("No line after the options asks again");
  the key does not score it. Set 5's R5-inline ended the constraints
  line with a full stop. That was a lenient call, not the key's quote
  rule, which covers quotes only and not a named line; it was scored a
  match. That call decided nothing in set 5.
- Sets 1 to 7 ran one run per cell, so a single reply could flip a
  cell. Sets 8 to 12 and 14 ran three per cell and are decided on the
  summed matches per cell.
- Re-run trigger: the default small model changes, or the text the
  variants load changes.
