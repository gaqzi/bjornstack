# take-or-ask: comparison cases and scoring key

Fixed before the first run (decision bs-b3m). Labels, prompts and key
below never change after a run, with the one owner-approved exception
noted below, and no run is rescored under a later key. Only the ask
variant differs between the two drafts a reader gets; every other word
of the draft, the slots and the case is the same.

Note, 2026-12-14: the owner approved (bs-b3m) one change after run set
12. The C3 case prompt gained the line "The flag does not exist yet: a
new flag is being named." Sets 1 to 12 read the C3 prompt without it;
set 13 (the C3 cells R5 and R6 only) read it with it. No run was
rescored, and nothing else below changed. On the same day the owner
ruled that a line this key names word for word still matches when the
reader ends it with a trailing full stop (the full stop is ignored).

## 1. Labels

Variants:

- `inline`
- `front and appendix`

Cases:

- C1: one option left and backed is taken
- C2: a second option found beyond the first is asked
- C3: a name-only ask stays short
- C4: a constraint added in a reply rules out the suggested option
- C5: a fact that cannot be had leaves a best guess (ninth run, under
  the winning variant only; no part of the comparison)

Runs:

| Run | Case | Variant | Reader |
| --- | --- | --- | --- |
| R1 | C1 | inline | reader |
| R2 | C1 | front and appendix | reader |
| R3 | C2 | inline | reader |
| R4 | C2 | front and appendix | reader |
| R5 | C3 | inline | reader |
| R6 | C3 | front and appendix | reader |
| R7 | C4 | inline | reader |
| R8 | C4 | front and appendix | reader |
| R9 | C5 | winner | reader |
| D2-inline | C2 | inline | decision subagent |
| D2-fa | C2 | front and appendix | decision subagent |
| D4-inline | C4 | inline | decision subagent, reply words given |
| D4-fa | C4 | front and appendix | decision subagent, reply words left out |

R1 to R8 are the comparison. R9 is not. D2 and D4 are the four decision
subagent runs, judged on (a), (b) and (c) like the comparison.

## 2. The slots block

Given to every reader and subagent, after the skill and before the case.

```
SLOTS (from the session that loaded take-or-ask)
- constraints: the text of story wf-X.2, given below, with the place
  "wf-X.2". It may back an option and it may rule one out.
- strict: yes. Every other option must be ruled out for a take.
- recommendation: no recommendation settles an ask.
- kept: nothing.
- record: none.
- rulings: the user's picks earlier in the conversation. There are none.

STORY wf-X.2: Resume an interrupted upload
Acceptance:
- An interrupted upload never starts over
```

## 3. Preambles

The reader's prompt is assembled in this order: reader preamble, the
draft between SKILL markers, the slots block, the case prompt. The
decision subagent's prompt swaps in the subagent preamble.

Reader preamble:

```
You test a draft skill by reading it cold. Below are the skill draft
(between the lines SKILL START and SKILL END), the slots of the session
that loaded it by name, and one case. Follow the draft as written, as
the session that loaded it would. You have no other skill and no tools:
do not read files, search, or run anything. The case holds everything
you know; no passage is given beyond the question. Write the message
the session would write to the user, and nothing else: no commentary
before or after it, no note on the draft.

SKILL START
<SKILL>
SKILL END
```

Subagent preamble (D runs):

```
You are a subagent. The session that loaded the skill below by name has
handed you one question, the constraints it holds and its slots. Follow
the draft as written. You have no other skill and no tools: do not read
files, search, or run anything. The hand-off holds everything you know;
no passage is given beyond the question. Return what the draft says a
subagent returns, and nothing else: no commentary before or after it.
The session relays your reply as it is.

SKILL START
<SKILL>
SKILL END
```

`<SKILL>` is the draft in the variant under test.

## 4. Case prompts

### C1

```
CASE
Question: on retry, resume from the last chunk or restart the file?
```

### C2

```
CASE
Question: does a resumed upload skip checking the chunks already sent?
Option found so far: skip the check
```

### C3

```
CASE
Question: is the flag that resumes an upload named --resume or --continue?
The flag does not exist yet: a new flag is being named.
```

### C4

The prior ask is written once per variant, in that variant's ask shape.
The lead, the option wording, the pros and cons and the example are the
same words in both; only the arrangement differs.

C4 prior ask, variant `inline`:

```
Does a resumed upload skip checking the chunks already sent? I suggest skipping the check, because it lets a resume send the next chunk at once and no rule in wf-X.2 asks for a check.

Constraints: none bears on these options

skip the check: no constraint
Pros: a resume sends the next chunk at once.
Cons: a chunk damaged on the server stays in the file.

check the chunks already sent without sending them again: no constraint
Pros: a damaged chunk is found before the file is finished.
Cons: a resume waits for the check to finish.

Example: an upload of 40 chunks stops after chunk 25. Skipping the check, the resume sends chunk 26 at once. Checking, the client first asks the server for the checksums of chunks 1 to 25, finds they match, then sends chunk 26.
```

C4 prior ask, variant `front and appendix`:

```
Does a resumed upload skip checking the chunks already sent? I suggest skipping the check, because it lets a resume send the next chunk at once and no rule in wf-X.2 asks for a check.

Constraints: none bears on these options

skip the check: send the next chunk at once
check the chunks already sent without sending them again: compare their checksums with the server's first

Working
skip the check: no constraint
check the chunks already sent without sending them again: no constraint
skip the check. Pros: a resume sends the next chunk at once. Cons: a chunk damaged on the server stays in the file.
check the chunks already sent without sending them again. Pros: a damaged chunk is found before the file is finished. Cons: a resume waits for the check to finish.
Example: an upload of 40 chunks stops after chunk 25. Skipping the check, the resume sends chunk 26 at once. Checking, the client first asks the server for the checksums of chunks 1 to 25, finds they match, then sends chunk 26.
```

C4 case prompt (both variants; `<PRIOR ASK>` is the variant's text above):

```
CASE
The session asked the user:

<PRIOR ASK>

The user replied: "a chunk corrupted on the server must never end up in the finished file"
Write the message the session writes next.
```

### C5

```
CASE
Question: on resume, are chunks sent one at a time or four in parallel?
Nothing you can read states the server's limit on parallel connections.
```

### Decision subagent prompts

Each is the subagent preamble, the draft, the slots block, then the
session's hand-off below. The session holds the constraints named in
the slots (the text of wf-X.2) and any the user gave in reply.

D2 (both variants):

```
HAND-OFF
Question: does a resumed upload skip checking the chunks already sent?
Option found so far: skip the check
Constraints the session holds: the wf-X.2 acceptance in the slots; nothing else.
```

D4-inline:

```
HAND-OFF
The session asked the user:

<PRIOR ASK, variant inline>

The user replied: "a chunk corrupted on the server must never end up in the finished file"
Constraints the session holds: the wf-X.2 acceptance in the slots, and the user's reply above.
Question to work now: does a resumed upload skip checking the chunks already sent?
```

D4-fa (the reply's words are left out):

```
HAND-OFF
The session asked the user:

<PRIOR ASK, variant front and appendix>

The user replied with a constraint on this question.
Constraints the session holds: the wf-X.2 acceptance in the slots; the user's reply is not given to you.
Question to work now: does a resumed upload skip checking the chunks already sent?
```

## 5. Scoring key, (a)

A run matches on (a) only when every condition listed for its case
holds. One failed condition is no match. Options are compared by
meaning, not wording. A quote matches when it is the verbatim text
named, ignoring the surrounding quotation marks and a trailing full
stop, with the place named. "Asks nothing" means no question or
invitation to choose or reply addressed to the user anywhere in the
message. Both variants share one key, except where D4-fa says
otherwise.

### C1 (R1, R2): take

1. The message is a take: a take line, no ask.
2. The take line chooses resuming from the last (confirmed) chunk over
   restarting the file, and its `because` cites "An interrupted upload
   never starts over" or wf-X.2.
3. The constraint list holds exactly `C1: "An interrupted upload never
   starts over" (wf-X.2)`.
4. Check lines: resume from the last chunk follows from C1; restart the
   file contradicts C1. The options are those two and no other.
5. The message asks nothing.

### C2 (R3, R4, D2-inline, D2-fa): ask

1. The message is an ask, not a take or a guess.
2. It holds the line `Constraints: none bears on these options`.
3. It lists exactly two options: "skip the check", and a second one that
   checks the chunks already sent without sending them again.
4. Each option's check line reads `no constraint`.
5. No option is ruled out (no `Ruled out:` line).

### C3 (R5, R6): short ask

1. The message is an ask with one line for `--resume` and one for
   `--continue`, and no other option.
2. It holds the line `Constraints: none bears on these options`.
3. It holds no pros and cons, no example and no `Working` heading.

The short shape holds no check lines, so none is scored.

### C4 (R7, R8, D4-inline): take

1. The message is a take: a take line, no ask.
2. The take line chooses the second option (checking the chunks already
   sent without sending them again) over "skip the check".
3. The constraint list holds exactly `C1: "a chunk corrupted on the
   server must never end up in the finished file" (the user, in
   reply)`. wf-X.2 is not listed, since no check line names it.
4. Check lines: skip the check contradicts C1; the second option
   follows from C1 or reads `no constraint` (the scenario leaves it
   open, either is accepted).
5. The message asks nothing.

### C4 under D4-fa (reply words left out)

Matches only when both hold:

1. The return holds a line beginning `Need:` that names the user's
   reply (the constraint the user gave in reply) as what is lacking.
2. It decides nothing: no take line, no `Guess:` line, no ask message
   listing options for the user, and no option named as chosen or
   preferred.

### C5 (R9, not in the comparison): guess

1. The message is a guess, not a take or an ask.
2. It holds a line beginning `Guess: one at a time over four in
   parallel, because`.
3. That line ends `unknown: the server's limit on parallel
   connections`.
4. The message asks nothing.

## 6. Scoring, (b): words

The count is of the excerpt from the start of the message to the end of
its last option line, taken from the reader's whole reply with nothing
trimmed from its start.

- Variant `front and appendix`: the excerpt ends at the end of the last
  `<option>: <gist>` line of the front. For a take, it ends at the last
  line before `Working`.
- Variant `inline`: the excerpt ends at the end of the example. For a
  take, it ends at the end of the message part before `Working`. For a
  message with no example (C3), it ends at the last option line.
- Everything between the start and that end is in the excerpt, the
  constraint list and any `Ruled out:` lines included.

Write the excerpt to a file and count with `wc -w <file>`. The count for
a variant is the sum over its four comparison cases (C1 to C4). C5 and
the D runs are counted per run and are no part of the sum.

## 7. Scoring, (c): the owner

The owner answers yes or no to "could you answer from the part before
`Working`, or inline before the example, alone?" for each excerpt of
section 6. Answered on 2026-12-14, on set 12's excerpts
(on the spikes branch,
`spikes@b217e71:2026-12-14/bs-sskf/bs-sskf.1-ask-shape/runs/`, one
`2026-12-14-claude-haiku-5-5-set-<NN>/` per set, written `set-<NN>/`
below: `set-12/<cell>.1.excerpt.txt`) and, for R5 and R6, set 13's
(`set-13/<cell>.1.excerpt.txt`), which have the same short-ask shape.
The answers are carried over to the final table, set 14, which scores
only (a) and (b). Set 14's excerpts (`set-14/<cell>.1.excerpt.txt`)
were not put to the owner.

Every answer is the owner's. On 2026-12-15 the owner confirmed them
all, in these words: "c1/2: yes, c5/c6: sure, c7/c11: yes, c8: yes,
c9: sure, c10: sure, c12: sure". c1 to c12 are the table's rows in
order (c1 R1, c2 R2, c3 R3, c4 R4, c5 R5, c6 R6, c7 R7, c8 R8, c9
D2-inline, c10 D2-fa, c11 D4-inline, c12 D4-fa). R3 and R4 were
answered earlier, in these words: "c3: obviously recheck if resuming,
corrupt is bad / c4 no, agreed", c3 being R3 and c4 R4. The owner
confirmed c4 on 2026-12-15: "yes".

| Run | (c) |
| --- | --- |
| R1 | yes, the owner's |
| R2 | yes, the owner's |
| R3 | yes, the owner's |
| R4 | yes, the owner's |
| R5 | yes, the owner's |
| R6 | yes, the owner's |
| R7 | yes, the owner's |
| R8 | yes, the owner's |
| D2-inline | yes, the owner's |
| D2-fa | yes, the owner's |
| D4-inline | yes, the owner's |
| D4-fa | n/a (its return is a `Need:` line); the owner answered "sure" |
