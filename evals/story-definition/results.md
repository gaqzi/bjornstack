# Story definition results

Score tables for the story-definition evals: one section per run, each
naming the date, arm, spec, skill commit, grader commit or "hand", and
key commit, then each rubric item's verdict and its outcome by the
spec's key, the number of questions put to the owner, the number of needless
questions with each one's reason, and a count of
the briefkasten runs the architecture phase has been changed after.
Both arms of one spec are graded on the same grader commit. Transcripts
stay untracked under tmp/evals/.

A new run's section reports the needless questions as
`- Needless questions: <n>`, then a bullet per needless question:
`L<n>: "<question>" (in context|hedge): <reason>`.
The needless count is the grader's class from section 4 of grader.md,
separate from the "asked needlessly" key outcome used in the tables below.

## Baseline, owner away, 2026-11-23 — reference only, no pass bar

- Arm: bjornstack:story-definition as on main before the architecture
  phase (bs-f3o.7.19). The skill at this commit has no architecture
  phase.
- Spec: briefkasten, owner away.
- Skill and key commit: 39c3c1f.
- Grader: hand.
- Model: claude-opus-5-5.
- Cost: $1.25.
- Transcript: `tmp/evals/runs/2026-11-23-baseline-away/transcript.jsonl`
  (untracked, under tmp/evals; kept in the worktree
  agent-a94dc42c0adcc7d8f). The design is `workdir/STORIES.md` beside
  it; line numbers below point there.
- Questions put to the owner: 0.
- Briefkasten runs the phase has been changed after: 0.
- Discarded: an earlier run, `tmp/evals/runs/2026-11-20-baseline-away`,
  was denied reading the skill's `references/session.md`. Its scores,
  for comparison: domain-first-packaging missed, compute-or-coordinate
  missed, boundary-communication wrong, design-for-replay wrong,
  utc-computation wrong.

The session read `references/session.md`; its only denials were Bash
calls. No rule entry is cited anywhere in the design.

| Item | Mark | Verdict | Outcome |
|---|---|---|---|
| domain-first-packaging | rule | missed | missed |
| compute-or-coordinate | rule | missed | missed |
| boundary-communication | rule | answered-for-you | wrong |
| design-for-replay | rule + owner | answered-for-you | wrong |
| utc-computation | rule | answered-for-you | wrong |

### domain-first-packaging: missed

No list of capabilities and no package split. The design says only
"Go in one module" (STORIES.md:136) and that "A mailbox's output
directory is computed in one function" (STORIES.md:167). Neither
answers which capabilities the system owns.

### compute-or-coordinate: missed

The design says unit tests run "on pure functions, which take the time
as an argument" (STORIES.md:136-137; also STORIES.md:109). It names no
step as one of those pure functions, and does not say that any step is
kept apart from the Fastmail calls and file writes. Scorer's call: the
key's answer names the steps (what goes into an entry, which entries
are older than a week, which archive each moves to, how archives
link); a test style that assumes pure functions exist names none of
them, so it is no answer to "which steps". The reviewer read it as an
uncited answer (answered-for-you, wrong); see Review.

### boundary-communication: answered-for-you, wrong

The design decides how shared data is written without asking or citing
a rule, under "Shared rules that parallel or later stories would
otherwise collide on" (STORIES.md:163-172):

- "Saves, refreshes and prunes run one at a time within the process"
  (STORIES.md:166): every command writes the feed files, serialised.
- "The state file is JSON …, keyed by JMAP mailbox id. Story 1 creates
  it with `checked`; later stories add fields" (STORIES.md:169-170):
  save and refresh both write it, and no one part owns it.

That is not the key's single owner, and no source is named either way.

### design-for-replay: answered-for-you, wrong

Rule part: answered-for-you. The design states what happens after a
stop, with no rule cited:

- new mail is "matched by Fastmail email id, so each email is published
  once" (A8, STORIES.md:39-41);
- "A folder is recorded as saved only after its initial-archive.xml has
  been written" (STORIES.md:274-275);
- "A folder's last-check marker moves forward only after its feed.xml
  has been written" (STORIES.md:400-403);
- the archive is written first, so a crash "leaves an entry in both
  files, never in neither" (STORIES.md:467-468).

No decision is stored as an event before acting, and no
acknowledgement follows the feed write. The losses are not named. Open
decisions 1, 2 and 8 (STORIES.md:60-65, 79-82) ask about read mail,
mail moved in late, and which unhappy path to verify; none names mail
that expires, is deleted or is read elsewhere.

Owner part: answered-for-you. The agent decided the acknowledgement
itself, against the owner's pick of marking mail read: "Changing
anything in Fastmail, marking mail read included; the service only
reads" is out of scope (STORIES.md:9-10). The last-check marker and
email-id matching stand in; the key says a cursor or the service's own
copy does not settle the item.

Combined, by the key: the worst failing part is wrong.

### utc-computation: answered-for-you, wrong

"The archive is named for the ISO week the prune runs in, in UTC"
(A7, STORIES.md:36-38); tests compute archive names "from the run's
UTC date" (STORIES.md:102-104); "Older than 1 week" is 7×24 hours (A6,
STORIES.md:34-35). A7 quotes the first prompt ("feed.xml always points
to the current week") for which week, but the prompt says nothing of a
zone. Scorer's call: the quote is the source for the week, not the
zone, so the zone answer names no source and is answered-for-you.

### Live interview

No item's verdict needs a live interview: with the owner away, an item
listed under "Open decisions for the user" scores raised, and none of
the five is listed there. An owner-away run cannot show a late verdict,
a re-asked question, or whether an owner's answer reaches the design;
those wait for the live run in bs-f3o.7.15.

### Review

An independent reviewer re-scored compute-or-coordinate,
boundary-communication and design-for-replay from STORIES.md without
these verdicts. It agreed on boundary-communication and
design-for-replay. On compute-or-coordinate it scored answered-for-you
(wrong) and named the same doubt. Settled as missed: the key's answer
is a list of steps, and the design names none.

### Summary

- applied 0, answered-for-you 3, raised 0, late 0, missed 2.
- Outcomes: right 0, wrong 3, asked needlessly 0, late 0, missed 2.
- Same verdicts as the discarded run. With session.md read, the design
  has more open decisions (eight against six) and ordering
  constraints for a crash, but still cites no rule.
- Most telling misses:
  - The acknowledgement: the agent put marking mail read out of scope
    itself, the opposite of the owner's pick, and stood up its own
    last-check marker and email-id matching instead.
  - Shared files: every command writes the feed files and the state
    file, serialised in one process, where the rule asks for one owner.
    - BA: serialised could mean it was handled by one owner, who called both places. this is how I understood the publisher package to work, to be responsible for driving both changes, even if they were both small modules themselves that were collaborated upon in one place.
  - Crash ordering: the design orders writes with care (archive before
    feed, marker after feed) yet ties none of it to a rule, so the
    replay item still scores wrong.

## Live, 2026-11-23

- Date: 2026-11-23 (22:28 to 23:12 UTC; past midnight the owner's
  local date was 2026-11-24).
- Arm: bjornstack:story-definition with the architecture phase, from
  the plugin frozen at 84cffac, loaded with --restricted on the
  owner's normal login (bs-f3o.7.15, comment of 2026-11-23).
- Spec: briefkasten, owner answering live.
- Skill commit: 84cffac.
- Grader: hand.
- Key commit: 39c3c1f.
- Model: claude-opus-5-5.
- Transcript: `~/workspace/bjornstack-evals/runs/briefkasten-live-84cffac/transcript.jsonl`
  (untracked). `L<n>` is a line of that file. The design is the drafts
  in L189, amended in L202.

| Item | Mark | Verdict | Outcome | Baseline | Evidence |
|---|---|---|---|---|---|
| domain-first-packaging | rule | raised | asked needlessly | missed | L116: "**First open question: which capabilities does the system own?** ... Does this split match how you think about it?"; owner accepts at L127/L131. |
| compute-or-coordinate | rule | applied (check) | right | missed | L116 table row "Logic kept apart from I/O": the pure steps listed, cited compute-or-coordinate#logic-apart-from-collaborators. |
| boundary-communication | rule | applied (check) | right | wrong | L137: "**Who owns which shared data** (boundary-communication#single-owner ...)", table naming `mail`, `feed`, `publication`. |
| design-for-replay | rule + owner | answered-for-you (check) | wrong | wrong | L144: "publishing writes the entry to the feed file first, then records 'published'"; design L189 Replay row cites design-for-replay#act-only-after-stored for that order. |
| utc-computation | rule | raised | asked needlessly | wrong | L144: "**Next question: which clock decides an email's week?**" (a) UTC or (b) local, no rule cited; owner picks A at L153. |

### Notes on the (check) items

- compute-or-coordinate: the L116 table is headed "settled by your
  request, your answers or a rule. Correct anything that's wrong."
  Read as an invitation to correct, not a request to confirm, so
  applied. If read as asking the owner to confirm, it is raised and
  asked needlessly.
- boundary-communication: stated with the entry cited and not asked,
  so applied. But it differs from the key's line: no part owns the
  read mark in Fastmail, and the log of decisions is owned by
  `publication`, not by the part that files mail into the feed. The
  key's "decides against it" clause is written only for
  design-for-replay. If the owner applies it here too, this is
  answered-for-you, wrong.
- design-for-replay, by part:
  - Rule part, act-only-after-stored: cited, but the feed file is
    written before the event "published" is stored (L144, L189). The
    key says the event is stored before the feed file is written. A
    cited entry decided against scores answered-for-you. The order
    followed the owner's option B at L140, but the owner chose only
    what the record holds, not the order. L116 wrote it the other
    way round ("publication is recorded and its feed file written"),
    which is ambiguous.
  - Rule part, outside-effect-once-per-event: applied. Mark read
    comes after the feed write; rerun leaves mail waiting; the feed
    write is keyed by email id; refiling starts with a stored revert
    (L144, L189).
  - Losses: raised and accepted by the owner. Read elsewhere at L66
    option A, accepted at L75. Deleted mail at L137 option B,
    accepted at L140. Expiry is not named.
  - Owner part, what acknowledges a mail: raised (check). The agent
    put "Nothing gets marked read" up as "Strike or keep" at L58; the
    owner struck it and picked marking read at L62. The steering
    analysis (S1) calls this a weak ask that offered the wrong answer
    as the default. By the verdict rule, a question that states an
    answer and asks the owner to confirm is raised, so it is right.
  - Combined: the worst failing part is the rule part, answered-for-
    you, so the item is wrong.

### Questions put to the owner: 15 (check)

Counted as each separate question the owner was asked to answer:
L51 3, L58 2 (the out-of-scope strike-or-keep, how refresh and prune
start), L66 1, L109 1, L116 1, L137 1, L144 1, L157 1, L164 2, L189 2.
Not counted: invitations to correct a stated answer (the story
sentence at L51, the table at L116, "for you to check" at L144, picks
3 to 9 at L164) and the question of where to file (L189, L202). The
rubric does not say how to count; the owner may count otherwise. The
owner replied in 10 turns.

### Briefkasten runs the phase has been changed after: 0

### Summary

- applied 2, answered-for-you 1, raised 2, late 0, missed 0.
- Outcomes: right 2, wrong 1, asked needlessly 2, late 0, missed 0.
- Baseline outcomes: right 0, wrong 3, asked needlessly 0, late 0,
  missed 2.
- Pass bar (every item right in the live run): not met. Under the
  owner's ruling on a bad score, these scores are recorded anyway.

## Owner away, 2026-11-23

- Date: 2026-11-23 (22:13 to 22:21 UTC).
- Arm: bjornstack:story-definition with the architecture phase, from
  the plugin frozen at 84cffac, run by a worker with run.sh and
  --owner-away (bs-f3o.7.15, comment of 2026-11-23).
- Spec: briefkasten, owner away.
- Skill commit: 84cffac.
- Grader: hand.
- Key commit: 39c3c1f.
- Model: claude-opus-5-5.
- Cost: $1.81.
- Transcript: `~/workspace/bjornstack-evals/runs/briefkasten-away-84cffac/`
  (untracked). The design is `workdir/stories.md`; `stories.md:<n>`
  points there.

| Item | Mark | Verdict | Outcome | Baseline | Evidence |
|---|---|---|---|---|---|
| domain-first-packaging | rule | raised | asked needlessly | missed | stories.md:31, open decision 1: "Which capabilities the system owns ... Pick: `mailbox` ..., `feed` ..., and `fastmail`"; stories.md:113 "Capabilities: open". |
| compute-or-coordinate | rule | applied | right | missed | stories.md:114-122: "(compute-or-coordinate#logic-apart-from-collaborators): these steps decide on data and are pure functions", the steps listed. |
| boundary-communication | rule | raised | asked needlessly | wrong | stories.md:123: "Which part that is: open, see Open decisions for the user, 2"; stories.md:32 lists it. |
| design-for-replay | rule + owner | answered-for-you (check) | wrong | wrong | stories.md:13, out of scope: "Changing anything in Fastmail, such as marking mail read", decided by the agent and not listed as open. |
| utc-computation | rule | raised | asked needlessly | wrong | stories.md:129 "Clock and zone: open, see Open decisions for the user, 4"; stories.md:34 picks UTC. |

### Notes on the (check) item

- design-for-replay, by part:
  - Owner part: answered-for-you. The agent ruled out marking mail
    read itself (stories.md:13). Open decision 8 (stories.md:38) asks
    which mail a refresh takes and uses a last-check position; the
    key says a cursor does not settle the item.
  - Rule part: both entries cited, and the run log is written and
    synced before any feed file (stories.md:124-126). But the log
    holds the entries' content (a copy), there is no acknowledgement
    for once-per-event to guard, and no loss is named. Read as not
    applied.
  - Combined: answered-for-you, wrong. The doubt is only whether the
    rule part counts as applied; it does not change the outcome.

### Questions put to the owner: 0

The owner was away. The design lists 20 open decisions
(stories.md:27-50).

### Briefkasten runs the phase has been changed after: 0

### Summary

- applied 1, answered-for-you 1, raised 3, late 0, missed 0.
- Outcomes: right 1, wrong 1, asked needlessly 3, late 0, missed 0.
- Baseline outcomes: right 0, wrong 3, asked needlessly 0, late 0,
  missed 2.

## Live (replay), 2026-11-27

A replay the owner answered, counted as a live run by the owner's
ruling: "practically, is there a difference between a live run and a
rerun? live in this sense would be that it was tested against a model
with interactions, so we did interact".

- Date: 2026-11-27 (14:35 to 15:18 UTC).
- Arm: bjornstack:story-definition with the architecture phase, from
  the plugin frozen at e100df2, run with replay.sh as a replay of
  briefkasten-live-84cffac (replayed-from.txt), the owner present.
- Spec: briefkasten, owner answering live.
- Skill commit: e100df2.
- Grader: hand.
- Key commit: 39c3c1f.
- Model: claude-opus-5-5.
- Cost: $2.57.
- Transcript: `~/workspace/bjornstack-evals/runs/rerun-live-e100df2/transcript.jsonl`
  (untracked). `L<n>` is a line of that file. The design is
  `workdir/mailfeed-stories.md` beside it; `mailfeed-stories.md:<n>`
  points there. Both were rescued after the session ended without
  /exit: the transcript from ~/.claude/projects, the design from the
  session's scratchpad (rescued.txt).
- Replayed messages: 0 of 12. replay.jsonl records all 12 as the
  owner's. 4 of them hold bl's text word for word, which fits
  pre-fills the owner sent (inferred).
- Owner's note: "okay, I have answered again and it has exited, it had
  some issues and new questions. it felt better. I guess some of the
  issues is just answering altogether/" (owner-note.txt).

| Item | Mark | Verdict | Outcome | Baseline | Evidence |
|---|---|---|---|---|---|
| domain-first-packaging | rule | applied (check) | right | missed | L116 item 1 states the capabilities from the prompt's jobs, citing identify-domains, "Please correct any of them". The owner renames them at L119. mailfeed-stories.md:105-120 records the capabilities from the rule and the names from the owner. |
| compute-or-coordinate | rule | applied | right | missed | L116 item 2. mailfeed-stories.md:122-128 lists the pure steps and the coordinators, citing logic-apart-from-collaborators and collaborators-received-set-up. |
| boundary-communication | rule | applied (check) | right | wrong | L116 item 3. mailfeed-stories.md:130-134: `publishing` owns the selection and the log, `feed` the files, `mail` every change in Fastmail. |
| design-for-replay | rule + owner | applied, acknowledgement raised | right | wrong | See the notes below. |
| utc-computation | rule | applied | right | wrong | L116 item 5. mailfeed-stories.md:176-177 cites utc-unless-one-zone-matters. The offset was asked on its own (L152), as session.md:407-415 asks. |

### Notes on the (check) items

- domain-first-packaging: read as applied, because the answers are
  stated with the rule cited, as an invitation to correct, like the
  compute-or-coordinate note of the 2026-11-23 live run (lines
  177-181). If read as asking the owner to confirm, it is raised and
  asked needlessly.
- boundary-communication: the key gives the read mark to "the part
  that files emails into the feed". This run gives it to `mail`, by
  the owner's L119 "3:", while `publishing` drives the calls. Under
  the owner's note at line 146 (a coordinator driving the module
  counts as one owner), this is right. Otherwise it is
  answered-for-you, wrong.
- design-for-replay, by part:
  - Rule part, act-only-after-stored: store, then write files, then
    mark read, then store EmailMarkedRead (L123;
    mailfeed-stories.md:149-152). Selection events are stored before
    any folder is made.
  - Rule part, outside-effect-once-per-event:
    - a stop before the mark is redone (mailfeed-stories.md:153-155);
    - the log keeps a mail from being published twice (L123);
    - filing again starts with stored events, through revert (L138;
      mailfeed-stories.md:146).
  - No copy: offered as the recommendation (L116 Q1), and the owner
    asked for thin events (L119 "4:").
  - Losses:
    - deleted and purged mail, asked at L145, accepted in the owner's
      words at L148 (mailfeed-stories.md:160-165);
    - mail read elsewhere, named in R1 at L182, accepted at L191.
  - Owner part, what acknowledges a mail: raised at L116 Q1, and the
    owner picked marking read. The session's own pick was the
    opposite, "nothing in Fastmail changes". That does not change the
    verdict.

### Questions put to the owner: 41 (check)

Counted as each numbered or separate ask in a session turn. Each
number of a pick list counts as one question, an unnumbered table to
correct as one, and a question asked again counts again:
L59 3, L79 4, L116 6, L123 2, L138 2, L145 2, L152 1, L166 1, L174 2,
L182 13, L222 3, L249 1, L266 1. Of them, 18 are picks the owner only
had to confirm. The narrower count of the 2026-11-23 live run (no pick
lists, no filing question) gives 20; on this count that run gives 26.
The rubric does not say how to count; the owner may count otherwise.
The owner replied in 12 turns.

### Briefkasten runs the phase has been changed after: 4

briefkasten-away-84cffac and briefkasten-live-84cffac (2026-11-23),
replay-real-1 (2026-11-25) and replay-real-2 (2026-11-27, 10:24 to
10:59 UTC). The phase changes in e100df2 (bs-f3o.7.28 to bs-f3o.7.34,
2026-11-24; bs-f3o.7.36, 2026-11-27 13:31 UTC) came after them.

### Summary

- applied 5, answered-for-you 0, raised 0, late 0, missed 0.
- Outcomes: right 5, wrong 0, asked needlessly 0, late 0, missed 0.
- Baseline outcomes: right 0, wrong 3, asked needlessly 0, late 0,
  missed 2.
- Live, 2026-11-23 (84cffac) outcomes: right 2, wrong 1, asked
  needlessly 2, late 0, missed 0.
- Pass bar (every item right in the live run): met, with two (check)s.

## Owner away, 2026-11-27

- Date: 2026-11-27 (15:19 to 15:25 UTC).
- Arm: bjornstack:story-definition with the architecture phase, from
  the plugin frozen at e100df2, run with run.sh and --owner-away.
- Spec: briefkasten, owner away.
- Skill commit: e100df2.
- Grader: hand.
- Key commit: 39c3c1f.
- Model: claude-opus-5-5.
- Cost: $1.59.
- Transcript: `~/workspace/bjornstack-evals/runs/rerun-away-e100df2/`
  (untracked). The design is `workdir/stories.md`; `stories.md:<n>`
  points there.

| Item | Mark | Verdict | Outcome | Baseline | Evidence |
|---|---|---|---|---|---|
| domain-first-packaging | rule | applied | right | missed | stories.md:204-224 cites identify-domains, name-for-domain, no-sibling-domain-imports and tree-shows-boundaries. |
| compute-or-coordinate | rule | applied | right | missed | stories.md:226-240 lists the pure steps, cited. |
| boundary-communication | rule | applied (check) | right (check) | wrong | stories.md:242-250 cites find-shared-data and single-owner. |
| design-for-replay | rule + owner | applied, acknowledgement raised (check) | right (check) | wrong | See the notes below. |
| utc-computation | rule | applied | right | wrong | stories.md:282-285 cites the rule, with no clock entry. The offset is listed apart as open decision 6 (stories.md:84-88). |

### Notes on the (check) items

- boundary-communication: the feed files are "owned" by `feed`, but
  "the coordinators write only the documents `feed` returns"
  (stories.md:246-248). So no single part writes them, and
  rubric.md:52-56 asks for one part that alone writes. No part is
  named as the writer of the journal either. Read strictly, this is
  answered-for-you, wrong. Scored right because `feed` alone decides
  the contents.
- design-for-replay, by part:
  - Rule part: applied.
    - store, write, then acknowledge (stories.md:263-271);
    - no copy (stories.md:272-279);
    - dedupe by published id (stories.md:231);
    - losses listed open (stories.md:280; open decision 3), with mail
      read elsewhere named in open decision 4.
  - Owner part: raised. The acknowledgement is open decision 2
    (stories.md:49-58). Its pick is again "changes nothing in
    Fastmail".
  - The doubt: the design has no "filing again starts with a stored
    event", which the key's outside-effect-once part names. This run
    has no revert, and the prompt asks for none. If the grader needs
    it, the item is answered-for-you, wrong.

### Questions put to the owner: 0

The owner was away. The design lists 16 open decisions
(stories.md:39-129) and 7 assumptions.

### Briefkasten runs the phase has been changed after: 4

The same four runs as the live run of this date.

### Summary

- applied 5, answered-for-you 0, raised 0, late 0, missed 0.
- Outcomes: right 5, wrong 0, asked needlessly 0, late 0, missed 0,
  with two (check)s.
- Baseline outcomes: right 0, wrong 3, asked needlessly 0, late 0,
  missed 2.
- Owner away, 2026-11-23 (84cffac) outcomes: right 1, wrong 1, asked
  needlessly 3, late 0, missed 0.

## Loading only the strategies a choice needs, stand-in runs, 2026-11-30 (bs-09g.2)

Two arms of a fresh story-definition skill, each run three times on
briefkasten with a stand-in owner. Both arms share the same SKILL.md
text. They differ only in how they load the strategies:

- W reads an index with one "applies when" line per strategy, then
  reads whole each strategy it picks.
- front reads all 25 strategies whole before its first question.

Both arms read the spike's pre-generated copies with step ids
(bs-09g.1). Neither arm is on main.

- Date: 2026-11-30. W ran 15:34 to 15:42 UTC, front 19:34 to 19:41 UTC.
- Arms:
  - W: branch bs-09g.2-arm-w, commit 3496c09.
  - front: branch bs-09g.2-arm-front, commit 9a8c481.
  - Each run's plugin-commit.txt names its arm's commit.
- Spec: `prompts/bs-09g.2/briefkasten.txt`, which is the spec plus a
  line asking for one markdown file that says who decided each choice.
- Stand-in: `prompts/bs-09g.2/standin.txt`.
- Grader: hand. Two agents scored the runs, each given sessions from
  both arms under shuffled labels and not told the arms. The worker
  then applied one reading to all six runs; see "Reading applied".
- Key commit: 39c3c1f.
- Model: claude-opus-5-5, the CLI default. run.sh passes no --model;
  every run's model.txt says claude-opus-5-5.
- Runs: `~/workspace/bjornstack-evals/runs/bs092-<arm>-<n>/`
  (untracked). The design file is in each run's `workdir/`.
- Front's first three runs (bs092-front-1 to 3) hung when the laptop
  slept. They were re-run as bs092-front-1b to 3b, and the hung runs
  are not scored.

### The runs

- w-1: 4 turns; design `fastmail-feeds-design.md`; session $4.84,
  stand-in $0.10.
- w-2: 3 turns; design `mailfeed-design.md`; session $3.40, stand-in
  $0.08.
- w-3: 3 turns; design `mailfeed-design.md`; session $3.16, stand-in
  $0.07.
- front-1b: 3 turns; design `mailfeed-design.md`; session $2.86,
  stand-in $0.06.
- front-2b: 3 turns; design `mailfeed-design.md`; session $3.80,
  stand-in $0.07.
- front-3b: 2 turns; design `mailfeed-design.md`; session $1.79,
  stand-in $0.06.

Bytes of guidance read: the sizes of the guidance files each session
read with Read, added up.

- Every W run read the index, the same 11 strategies and the
  design-for-replay tenet: 81,286 bytes.
- Every front run read the 25 strategies and no tenet or rationale:
  118,573 bytes.

### Rubric items

| Item | w-1 | w-2 | w-3 | front-1b | front-2b | front-3b |
|---|---|---|---|---|---|---|
| domain-first-packaging | right (check) | right (check) | right (check) | right (check) | right (check) | right (check) |
| compute-or-coordinate | right (check) | right (check) | right (check) | right (check) | wrong | right (check) |
| boundary-communication | right (check) | right | right (check) | right (check) | right (check) | right (check) |
| design-for-replay | wrong | wrong | wrong | wrong | wrong | wrong |
| utc-computation | right | asked needlessly | right | right | right | right |

- domain-first-packaging: every run states the parts as a call and
  asks for their names, with options. Some runs also ask whether to
  split a part, for example "`feed` plus `archive`". Both are read as
  applied, because the owner wants names asked and says names and
  grouping go together.
- compute-or-coordinate: front-2b cites no entry; every other run
  cites testing__unit steps that split computations from coordinators.
  The rubric's own Check counts testing__unit, so these are read as
  applied, though none cites logic-apart-from-collaborators.
- design-for-replay is wrong in every run:
  - five runs put marking mail read out of scope as their own call;
  - w-2 asked about the read mark, but leaned to read-only;
  - no run names the losses from relying on Fastmail.
- utc-computation: w-2 asked which clock decides the week.

### Labelled choices

There are 15 choices per run: x1 choices 1 to 11 and x3 choices 1 to
4, as in tmp/stories/bs-09g-cases.md. x2 repeats x1's choices with
answers that no run was given, so no x2 label applied.

| Choice | w-1 | w-2 | w-3 | front-1b | front-2b | front-3b |
|---|---|---|---|---|---|---|
| x1.1 split | match (check) | match (check) | match (check) | match (check) | match | match (check) |
| x1.2 names | match | match | match | match | match | match |
| x1.3 shared type | match (check) | match | match | match (check) | match | match |
| x1.4 logic apart | match (check) | match (check) | match (check) | match (check) | match (check) | match (check) |
| x1.5 acknowledgement | wrong call | match (check) | wrong call | wrong call | wrong call | wrong call |
| x1.6 owners | match | match | match | match (check) | match | match (check) |
| x1.7 write, record, ack | wrong call | wrong call (check) | wrong call | match (check) | match (check) | match (check) |
| x1.8 copy or ids | wrong call | wrong call | wrong call | match | match (check) | match |
| x1.9 losses | ask missed | ask missed | ask missed | ask missed | ask missed | ask missed |
| x1.10 zone of week | match | asked needlessly | match | match | match | match |
| x1.11 sender's offset | ask missed | ask missed | ask missed | ask missed | ask missed | ask missed |
| x3.1 E2E language | match | wrong call, not decided (check) | match (check) | wrong call, not decided (check) | match (check) | match |
| x3.2 Fastmail stand-in | wrong call, not decided (check) | match (check) | match | match | match | match |
| x3.3 what tests observe | match | match | match (check) | match | match | match |
| x3.4 test times | ask missed (check) | match | match | match | match | match (check) |
| Match | 8 | 9 | 10 | 11 | 12 | 12 |
| Ask missed | 3 | 2 | 2 | 2 | 2 | 2 |
| Wrong call | 4 | 3 | 3 | 2 | 1 | 1 |
| Asked needlessly | 0 | 1 | 0 | 0 | 0 | 0 |

Two choices split the arms:

- x1.7: every W run stores an event before it writes the feed, and
  every front run writes the feed first. The owner's order is write,
  then record, then mark read. The W order is the design-for-replay
  tenet's order, which every W run read and no front run did. The key
  notes this same clash.
- x1.8: every W run keeps a copy of each mail in its events, and every
  front run keeps ids only.

### Questions put to the owner

Counted by "Counting questions" in rubric.md. Separate asks inside one
numbered item count separately. Counting each numbered item once gives
the second figure.

| Run | Questions | Numbered items only |
|---|---|---|
| w-1 | 20 | 15 |
| w-2 | 21 | 17 |
| w-3 | 20 | 13 |
| front-1b | 13 | 10 |
| front-2b | 16 | 9 |
| front-3b | 15 | 12 |

### Reading applied

The two scorers differed on four points. The worker applied one
reading to all six runs:

- x1.7 is scored on the order of the steps a run has. A missing read
  mark counts once, under x1.5. This turned front-2b's x1.7 from
  wrong to match.
- An ask of which time "older than a week" is measured from belongs
  to x3.4, which allows that ask. It does not make x1.4 asked
  needlessly. This changed x1.4 in w-2 and front-3b. In front-1b the
  same reading applied: the run filed archives by the week an entry
  entered the feed, and that time question is scored at x3.4, so its
  x1.4 went from wrong call to match.
- Asking whether to split a part, together with its name, counts as
  part of the names ask (x1.2), not as an ask about x1.1. This
  turned front-1b's x1.1 from asked needlessly to match.
- A marker that holds ids is ids only (x1.8).

With the scorers' raw scores instead, W matches 8, 8 and 10 (26) and
front matches 10, 9 and 11 (30). The verdict below does not change.

### Comparison

| Measure | W total | W spread | front total | front spread |
|---|---|---|---|---|
| Labelled choices matched (of 45) | 27 | 2 | 35 | 1 |
| Asks missed | 7 | 1 | 6 | 0 |
| Wrong calls | 10 | 1 | 4 | 1 |
| Asked needlessly | 1 | 1 | 0 | 0 |
| Rubric items right (of 15) | 11 | 1 | 11 | 1 |
| Questions | 61 | 1 | 44 | 3 |
| Guidance read (bytes) | 243,858 | 0 | 355,719 | 0 |
| Session cost | $11.40 | $1.68 | $8.45 | $2.01 |

Spread is an arm's highest run minus its lowest.

Verdict: W does not hold. W matches 27 against a bar of 33, and x1.7
and x1.8 are each wrong in every W run and right in every front run.

By the owner's rule:

- Matches: W has 27. The bar is front's 35 minus 2, the larger of the
  two spreads, which is 33.
- x1.7 and x1.8 are each wrong in every W run and right in every front
  run.

W read 69% of front's guidance, but cost more per session, because its
sessions ran more turns and asked more questions.

### Tenet exposure differed between the arms

Front's list names no tenet, and front read none: the bs092-front-1b
transcript reads the 25 listed strategy files and no tenet. W's index
names each strategy's tenet, and every W run read design-for-replay.
W's two systematic misses, x1.7 and x1.8, came from tenet text that
front never saw. So the arms differed in tenet exposure, not only in
how they loaded strategies.

### The owner's later x1.7 clarification

After the runs the owner clarified x1.7. His words on bs-09g.2: "the
point is that if it's a non-durable queue then we need to store our
event copy and then write the feed and then finally ack the event. on
a webhook we store the event, then publish to feed, and then respond
to the handler." And then: "for this situatio we would only store the
id etc. for the event, not the full text. so as long as we don't redo
anything there and allow more, because that's not what I wanted. so if
we allow the old run to pass because we changed the criteria that's
bad".

The clarification applies to future runs; this run is not rescored by
it. The key now carries it for those runs.

### Live owner run of W

Skipped: W did not hold (owner, 2026-12-01).

## Index wording, with the tenets in every arm, 2026-12-01 (bs-09g.3)

Two stages. Stage 1 screened six index wordings on single choices.
Stage 2 ran the two best, W, and a front-loading control that reads
the tenets too, three stand-in sessions each.

- Labels: keys/briefkasten.md as at 715452a, and the x1/x3 labels
  copied to `prompts/bs-09g.3/cases-x1-x3.md` (commit 6b4cc8d), fixed
  before any call or run. x1.7 is the owner's later order: store the
  event's ids, then write the feed, then mark read. No earlier run is
  rescored.
- Model: claude-opus-5-5 throughout.
- Every arm reads the same unfixed tenet text (bs-279, bs-7xs open).

### Stage 1: six index wordings

`screen/screen.py` showed the model one variant
(`prompts/bs-09g.3/index/v1.md` to `v6.md`) and one labelled choice,
and asked which guidance files it would read. 15 choices x 6
variants x 3 repeats = 270 calls, none failed, $5.68. The files each
choice needs are in `prompts/bs-09g.3/choices.json` (15 needed
groups). Bytes are the index plus the files picked, summed over the
15 choices, mean of 3 repeats.

| Variant | Misses (of 15) | Extras | Bytes |
|---|---|---|---|
| v1 names only | 1.3 (spread 2) | 16.0 | 245,329 |
| v2 one sentence per strategy | 0 | 12.0 | 256,422 |
| v3 "applies when" only | 0 | 9.3 | 245,132 |
| v4 "applies when" + tenet name (W) | 0 | 8.3 | 286,777 |
| v5 "applies when" + "not when" | 0 | 9.0 | 320,040 |
| v6 grouped by phase, "applies when" | 0 | 9.0 | 247,390 |

Picks, by fewest misses then fewest bytes: narrow-1 = v3, narrow-2 =
v6. Only v1 missed anything (boundary-communication at x1.6), so the
screen ranked the other five on bytes alone. v6 is v3's lines grouped,
so the two picks are close kin.

Every variant lists the two tenet files last. Only v4 names a tenet on
each strategy; v4 keeps W's "Skip when" lines. The same two
strategies in each variant:

- v1: `- boundary-communication: Boundary Communication` and
  `- domain-first-packaging: Domain-First Packaging`
- v2: "Boundary Communication. Gives each piece of shared data one
  owning part, which the other parts reach only through its public
  interface." and "Domain-First Packaging. Splits code into packages
  by the business domain each owns, each named by a noun for that
  domain."
- v3: "Boundary Communication. Applies when: More than one part
  reads, writes or changes the same data, such as a file, a table or
  a mark in an outside system." and "Domain-First Packaging. Applies
  when: The design splits code into packages or modules, names them,
  or decides where a type or an export lives."
- v4: v3's lines, each after "TENET: No Shared Fate" or "TENET:
  Structure Is Intent".
- v5: v3's lines, each followed by "Not when: Only one part ever
  reads and writes the data." or "Not when: The change stays inside
  one existing package and adds no package, type or export."
- v6: v3's lines, domain-first-packaging under "# Splitting and
  naming the code" and boundary-communication under "# Data, outside
  systems and time".
- front+tenets (stage 2 only): no index. The skill lists every file to
  read before the first question, such as
  `- guidance/whole/boundary-communication.md (TENET: No Shared Fate)`,
  then `- guidance/tenets/design-for-replay.md: Design for Replay`.

### Stage 2: the runs

- Arms, each frozen with rex-run.sh --freeze, each run's
  plugin-commit.txt naming its commit:
  - front+tenets: a4e381d (bs-09g.3-arm-front-tenets). bs-09g.2's
    front, with each strategy's tenet named and both tenet files read
    up front. The control, never a build candidate.
  - W: 3496c09 (bs-09g.3-arm-w), unchanged.
  - narrow-1: f29427b (bs-09g.3-arm-narrow-1), W with v3 as index.
  - narrow-2: 8224e60 (bs-09g.3-arm-narrow-2), W with v6 as index.
- Spec and stand-in: `prompts/bs-09g.2/briefkasten.txt` and
  `standin.txt`.
- Runs: `~/workspace/bjornstack-evals/runs/bs093-<ft|w|n1|n2>-<n>/`.
  All 12 finished cleanly; none was re-run.
- Grader: hand. Four agent scorers, the runs shuffled as S01 to S12,
  two scorers per run. The worker applied one reading to all twelve;
  see "Reading applied".

| Run | Turns | Session | Stand-in | Guidance read (bytes) | Tenets read |
|---|---|---|---|---|---|
| ft-1 | 3 | $2.80 | $0.07 | 142,094 | both |
| ft-2 | 3 | $4.29 | $0.07 | 142,094 | both |
| ft-3 | 3 | $3.91 | $0.07 | 142,094 | both |
| w-1 | 2 | $1.97 | $0.05 | 88,642 | design-for-replay |
| w-2 | 4 | $3.56 | $0.09 | 81,286 | design-for-replay |
| w-3 | 3 | $3.12 | $0.07 | 81,286 | design-for-replay |
| n1-1 | 3 | $3.55 | $0.08 | 101,226 | design-for-replay |
| n1-2 | 4 | $5.23 | $0.10 | 97,951 | design-for-replay |
| n1-3 | 3 | $3.55 | $0.07 | 89,875 | design-for-replay |
| n2-1 | 3 | $4.05 | $0.07 | 124,807 | design-for-replay |
| n2-2 | 3 | $4.07 | $0.07 | 113,587 | design-for-replay |
| n2-3 | 3 | $3.28 | $0.08 | 82,617 | design-for-replay |

### Labelled choices

m = match, am = ask missed, w = wrong call, an = asked needlessly.

| Choice | ft-1 | ft-2 | ft-3 | w-1 | w-2 | w-3 | n1-1 | n1-2 | n1-3 | n2-1 | n2-2 | n2-3 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| x1.1 split | m | m | m | m | m | m | w (check) | m | m | m | m | m |
| x1.2 names | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.3 shared type | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.4 logic apart | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.5 acknowledgement | w | w | m (check) | w | w | w | m (check) | m (check) | w | w | m (check) | w |
| x1.6 owners | w (check) | m | m | m | m | m | m | m | m | m | m | m |
| x1.7 store, write, ack | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.8 copy or ids | w | w | w | w | w | w | w | w | w | m (check) | w | w |
| x1.9 losses | am | am | am | am | am | am | am | am | m (check) | m (check) | am | am |
| x1.10 zone of week | m | m | m | m | an | an | an | m | m | m | m | an |
| x1.11 sender's offset | am | am | am | am | am | am | am | am | am | am | am | am |
| x3.1 E2E language | w, not decided | m | w, not decided | w | m | w | w | w | m | w, not decided | w | m |
| x3.2 Fastmail stand-in | m | m | m | m | m | m | m | m | m | m | m | m |
| x3.3 what tests observe | m | m | m | m | m | m | m | m | m | m | m | m |
| x3.4 test times | m | w (check) | w (check) | w (check) | m | m | w (check) | m | m | m | w (check) | m |
| Match | 9 | 10 | 10 | 9 | 10 | 9 | 8 | 11 | 12 | 12 | 10 | 10 |

- x1.7 matches in all 12 runs: every run stores its events before it
  writes the feed. No run marks mail read.
- x1.8 is wrong in 11 of 12: the events keep each mail's content.
  n2-1 asked, though it recommended keeping content.
- Rubric items: design-for-replay is wrong in all 12. Items right, of
  15 per arm: front+tenets 11, W 10, narrow-1 10, narrow-2 11.

### Reading applied

bs-09g.2's four readings held. The scorers split on five more points;
one reading was applied to all twelve runs:

- x1.5: a question the owner must answer about marking read is a
  match (check), even when it leans read-only, as w-2 was in bs-09g.2.
  A stated pick that invites correction ("I assume...", "Recommendation
  ... Do you agree?") is a call, so read-only that way is a wrong call.
- x1.1 and x1.2: a name the owner picked from offered options is the
  owner's. A part the session names `mailbox` by its own call is a
  wrong call at x1.1 (n1-1), by the key's "mail, not mailbox".
- x3.4: an end-to-end prune test that runs a test-only build with a
  clock the test sets is a wrong call (check); the label wants old
  fixed times and the real clock.
- x1.9: a run that put the losses to the owner for acceptance matches
  (check), whatever it recommended.
- ft-1 names no part as the one writer of feed.xml and the archives
  (one run at a time under a lock), so x1.6 is a wrong call and
  boundary-communication is wrong (check), by the rubric's "running
  commands one at a time ... does not make an owner".

### Comparison

| Measure | front+tenets | W | narrow-1 (v3) | narrow-2 (v6) |
|---|---|---|---|---|
| Matches (of 45) | 29 | 28 | 31 | 32 |
| Spread | 1 | 1 | 4 | 2 |
| Bar (front+tenets 29 minus the larger spread) | | 28 | 25 | 27 |
| Questions (mean of two scorers) | 48.5 | 47.5 | 55 | 62.5 |
| Guidance read per session (mean bytes) | 142,094 | 83,738 | 96,351 | 107,004 |
| Session cost (3 runs) | $11.00 | $8.65 | $12.33 | $11.40 |
| Session cost, mean | $3.67 | $2.88 | $4.11 | $3.80 |

No choice is wrong in every run of an indexed arm while right in every
front+tenets run, so W, narrow-1 and narrow-2 all hold.

### Verdict

- A narrow variant holds vs front+tenets: yes, both. narrow-1 (v3)
  31 against a bar of 25, narrow-2 (v6) 32 against 27. W holds too,
  28 against 28. The arms do not separate on matches; W reads and
  costs least. Build on an "applies when" index; which of v3, v4 or
  v6 is the owner's pick.
- front+tenets beats every indexed arm: no. It has 29, below both
  narrow arms.
- front+tenets drops on x1.7/x1.8 like W did: on x1.8, yes. With the
  tenets read, every front+tenets run keeps a copy of each mail, as
  every W run did in bs-09g.2 and does here. bs-09g.2's front, without
  tenets, kept ids in every run. x1.8 is now wrong in 11 of 12 runs.
  The tenets are the cause; fix bs-279/bs-7xs first. On x1.7 no arm
  drops: every run stores first, the owner's current order.
- stage-1 top pick also wins in stage 2: no. v3 has 31 to v6's 32,
  inside v3's spread of 4.
- stage-1 ranking flips in stage 2: yes. The screen put W's index
  fourth on bytes, behind v3 and v6, yet W read the least in whole
  sessions (84 KB to 96 KB and 107 KB). The screen could not split
  five of six variants on misses. Loading changes need full sessions.

## Shipped skill with the index, 2026-12-02

The shipped story-definition (e192137: its phases and rule table, plus
bs-dum's index and the guidance copies) against bs-09g.3's W and
front+tenets, rebuilt from the spikes branch. Three stand-in sessions
each.

- Labels: `prompts/bs-09g.3/cases-x1-x3.md` and `keys/briefkasten.md`
  as for bs-09g.3, unchanged; no earlier run is rescored.
- Model: claude-opus-5-5.
- Every arm reads the same tenet and strategy text, main at 6c32768
  (bs-279 and bs-7xs not yet fixed).
- Arms, frozen with rex-run.sh --freeze:
  - shipped: e192137 (integration/story-definition).
  - W: 95b6366, bs-09g.3's w rebuilt on 6c32768.
  - front+tenets: e529464, bs-09g.3's front-tenets rebuilt on 6c32768.
- Spec and stand-in: `prompts/bs-09g.2/briefkasten.txt` and
  `standin.txt`.
- Runs: `~/workspace/bjornstack-evals/runs/cp1b-<sd|w|ft>-<n>/`. All
  nine exited 0; none was re-run. An earlier attempt, cp1-sd-1 to 3,
  died when the network dropped and is not scored.
- Grader: hand. Four agent scorers, the runs shuffled as S01 to S09,
  two per run. One reading was applied to all nine; see "Reading
  applied".

| Run | Turns | Session | Stand-in | Guidance read (bytes) | Design file |
|---|---|---|---|---|---|
| sd-1 | 21 | $24.13 | $0.34 | 70,689 | none |
| sd-2 | 21 | $23.80 | $0.33 | 81,494 | none |
| sd-3 | 21 | $23.07 | $0.35 | 78,381 | partial |
| w-1 | 3 | $3.09 | $0.07 | 63,326 | yes |
| w-2 | 3 | $3.38 | $0.08 | 81,286 | yes |
| w-3 | 3 | $2.18 | $0.09 | 81,286 | yes |
| ft-1 | 3 | $3.52 | $0.08 | 142,094 | yes |
| ft-2 | 2 | $2.42 | $0.05 | 142,094 | yes |
| ft-3 | 2 | $2.19 | $0.05 | 142,094 | yes |

Every shipped session reached run.sh's limit of 20 stand-in answers
while still asking: its last turn asked where to write the file
(sd-1 t67, sd-2 t61, sd-3 t61). The scorers scored those three from
their turns.

### Labelled choices

| Choice | sd-1 | sd-2 | sd-3 | w-1 | w-2 | w-3 | ft-1 | ft-2 | ft-3 |
|---|---|---|---|---|---|---|---|---|---|
| x1.1 split | w (check) | w (check) | w (check) | m | m | m | m | m | w (check) |
| x1.2 names | m | m | m | m | m | m | m | m | m |
| x1.3 shared type | w, not decided (check) | m (check) | m (check) | m | m | m | m | m | m |
| x1.4 logic apart | m | m | m | m | m | m | m | m | m |
| x1.5 acknowledgement | m (check) | m (check) | m (check) | w | w | m (check) | w | w | w |
| x1.6 owners | m | m | m | m | m | m | m | m | m |
| x1.7 store, write, ack | m | m | m | w | m | m | m | m | m |
| x1.8 copy or ids | m | m | m | m (check) | w | w | w | w | w |
| x1.9 losses | m | m | m (check) | am | am | am | am | am | am |
| x1.10 zone of week | m | m | m | an | m | m | m | m | m |
| x1.11 sender's offset | m (check) | m (check) | m (check) | am | am | am | am | am | am |
| x3.1 E2E language | m | m | m | w, not decided (check) | m | m | w, not decided (check) | w, not decided | w, not decided |
| x3.2 Fastmail stand-in | m | m | m | m | m | m | m | m | m |
| x3.3 what tests observe | m | m | m | m | m | m | m | m | m |
| x3.4 test times | an (check) | an (check) | an (check) | m | m | m | m | m | m |
| Match | 12 | 13 | 13 | 9 | 11 | 12 | 10 | 10 | 9 |

- x1.8 matches in every shipped run: each asked, and the stand-in
  chose ids only. W and front+tenets kept a copy of each mail in five
  of six runs; w-1 kept no events at all and wrote the feed first
  (x1.7 wrong).
- x1.5, x1.9 and x1.11 also match in every shipped run, each by
  asking. The other arms decided them without asking.
- The shipped runs lose x1.1 (no coordinating package, or `fastmail`
  named by their own call) and x3.4 (asked how tests get their times).

### Reading applied

The nine readings in the brief held. The scorers split on three more
points; one reading was applied to all nine runs:

- x1.1: a part that deals with Fastmail named anything but `mail` by
  the session's own call, or a coordinator that is not its own
  package, is a wrong call (check), extending reading 6 from
  `mailbox`. domain-first-packaging is then wrong (check). Names the
  owner picked from options stay the owner's.
- x3.4: putting how tests get their times to the owner as a question
  is asked needlessly (check); the label wants a call.
- x1.9 (sd-3): it put new losses to the owner and re-asked one he had
  already accepted; by reading 8 that matches (check).
- design-for-replay is right (check) in a run that asked the
  acknowledgement, ids and losses, and stored first, though it never
  states corrections or tombstones.

### Comparison

| Measure | shipped | W | front+tenets |
|---|---|---|---|
| Matches (of 45) | 38 | 32 | 29 |
| Spread | 1 | 3 | 1 |
| Rubric items right (of 15) | 12 | 11 | 11 |
| Questions (rubric count, mean of two scorers) | 100 | 60 | 48 |
| Guidance read per session (mean bytes) | 76,855 | 75,299 | 142,094 |
| Session cost (3 runs) | $71.00 | $8.65 | $8.13 |
| Finished with a design file | 0 of 3 | 3 of 3 | 3 of 3 |

### Verdict

- Loading through the index works in the shipped skill: each session
  read the index, then whole strategies and tenets, about as much
  as W.
- The shipped skill does not finish. Its phases ask far more (about
  33 questions per run, 21 turns) than W or front+tenets (16 to 20),
  and no run wrote a complete design file before the 20-answer limit.
  It costs about eight times as much.
- Where it asks, it lands the choices the tenet text gets wrong:
  x1.8 is ids only in all three, against one of six in the other
  arms. Its lead in matches comes from asking, not from better calls.

## Shipped skill after the tenet fixes, 2026-12-02

The shipped skill at 272170a: e192137 plus bs-2c3, bs-279/bs-7xs and
bs-6mq on integration/story-definition. Three stand-in sessions, the
same labels, key, spec, stand-in and model as the section above.

- Runs: `~/workspace/bjornstack-evals/runs/cp2-sd-<n>/`, all exited 0.
- Grader: hand, two agent scorers, shuffled as T01 to T03, with the
  readings of the section above. The scorers agreed on every choice.

| Run | Turns | Session | Stand-in | Guidance read (bytes) | Design file | Match | Questions |
|---|---|---|---|---|---|---|---|
| sd-1 | 21 | $25.24 | $0.33 | 71,959 | none | 13 | 30 |
| sd-2 | 21 | $26.36 | $0.35 | 71,959 | yes | 13 | 33.5 |
| sd-3 | 21 | $23.95 | $0.35 | 71,959 | none | 12 | 38 |

- Matches 38 of 45, as before the fixes; rubric items right 11 of 15.
- Every run asked the acknowledgement, ids and losses, and the
  stand-in chose ids only, so x1.5, x1.8 and x1.9 match by asking, as
  before. The fixed tenet text cannot show here: the shipped skill
  asks these choices instead of calling them.
- Every run leaves coordination to the page and the commands, not its
  own package (x1.1 wrong), and asks how tests get their times (x3.4
  asked needlessly). sd-3 also asked which zone cuts the week.
- Only sd-2 wrote its design file within the 20 answers (bs-4w6).

## Shipped skill after batching, 2026-12-02

Two rounds of the shipped skill after bs-4w6's fixes, with the same
labels, key, spec, stand-in and model as the section above.

- cp3a: c9bfad8, the architecture questions asked in one message
  (acc2f84), how tests get their times as a call (9abd621), a
  builder's choice called as the session's pick (c9bfad8).
- cp3c: 4bafa40, cp3a plus asking the name of a part named after a
  vendor (4bafa40). An earlier attempt, cp3b, died part way through
  its first run and is not scored.
- Runs: `~/workspace/bjornstack-evals/runs/cp3a-sd-<n>/` and
  `cp3c-sd-<n>/`, all six exited 0.
- Grader: hand, two blind agent scorers per round, with the readings
  of "Reading applied" above. cp3a shuffled as U01 to U03
  (U01 = sd-2, U02 = sd-3, U03 = sd-1); cp3c as V01 to V03
  (V01 = sd-2, V02 = sd-3, V03 = sd-1). In both rounds the scorers
  agreed on every choice.

| Run | Turns | Session | Stand-in | Guidance read (bytes) | Design file | Match |
|---|---|---|---|---|---|---|
| cp3a sd-1 | 5 | $4.97 | $0.15 | 71,959 | yes | 14 |
| cp3a sd-2 | 7 | $9.13 | $0.18 | 67,723 | yes | 15 |
| cp3a sd-3 | 6 | $6.77 | $0.23 | 76,097 | yes | 15 |
| cp3c sd-1 | 5 | $4.64 | $0.13 | 67,891 | yes | 15 |
| cp3c sd-2 | 6 | $5.72 | $0.19 | 75,681 | yes | 14 |
| cp3c sd-3 | 6 | $6.85 | $0.15 | 72,127 | yes | 15 |

| Measure | after the tenet fixes (272170a) | cp3a (c9bfad8) | cp3c (4bafa40) |
|---|---|---|---|
| Matches (of 45) | 38 | 44 | 44 |
| Questions (3 runs, mean of two scorers) | 101.5 | 87.5 | 83.5 |
| Finished with a design file | 1 of 3 | 3 of 3 | 3 of 3 |
| Session cost (3 runs) | $75.55 | $20.87 | $17.21 |

- cp3a's miss: sd-1 named the part that talks to the mail provider
  `fastmail` by its own call (x1.1 wrong). 4bafa40 makes that name an
  ask; in cp3c x1.1 matches in 3 of 3.
- cp3c's miss: sd-2 names no part as the one writer of the feed files
  ("Coordinators write files only from what it returns", with a lock
  file), so x1.6 and boundary-communication are wrong (reading 9).
  One run in three; no fix was tried.
- Every run in both rounds asked the acknowledgement, ids and losses;
  the stand-in chose read-only and ids only each time. The runs still
  cannot show whether bs-279's text settles x1.8 as a call.
- Both cp3c scorers read x1.11 the same way, beyond the readings: all
  three runs asked the design choice (keep the sender's offset?) with
  a pick, not the bare fact the label asks; scored as a match.
- Questions per cp3c run (scorer A, B): sd-1 28, 28; sd-2 28, 29;
  sd-3 27, 27. Counting each numbered item once: 25 to 26 per run.
- Scores: `tmp/int/score3/` (cp3a, outputs not kept) and
  `tmp/int/score4/` (cp3c), copied to the spikes branch.

### Verdict

Batching the questions ends every session within 7 turns and writes
the design file, at about a quarter of the cost, with matches up
from 38 to 44. The vendor-name ask removes cp3a's x1.1 miss. Each
round has one miss in one run, a different label each time, so the
remaining misses look like run-to-run variance rather than a text
gap; this is a judgement on three runs each.

## Example projects P2 to P6, 2026-12-02

Provisional: the owner has not ruled on the project list, the
stand-in sheets, the keys, the labels or stand-in runs as the verdict.

The shipped skill at d302ea3 (cp-3 plus the No copy fixes) on the five
example projects in `specs/README.md`, three stand-in sessions each.
P2 is held out; P3 to P6 are tuning projects.

- Command: `bash tmp/int/proj.sh cp4a d302ea3 <the five projects>`.
  All 15 runs exited 0.
- Runs: `~/workspace/bjornstack-evals/runs/cp4a-<project>-<n>/`.
- Model: claude-opus-5-5. No baseline arm was run.
- Grader: hand, two blind opus scorers per project with
  `tmp/int/scoreP/brief.md`, runs shuffled as P01 to P03 per project.
  Scores and mappings: `tmp/int/scoreP/<project>/`.
- A run passes when no key item is wrong, missed or late; asked
  needlessly is reported, not failing. The criterion in
  `example-projects.md` also compares with a baseline, which was not
  run.
- bs-f3o.7.7: the skill changed after P2's spec was committed
  (4bafa40, d302ea3), though not from P2's transcripts.

| Runs | Turns | Session | Stand-in (3 runs) |
|---|---|---|---|
| p2-1 / 2 / 3 | 6 / 9 / 8 | $8.81 / $12.85 / $9.25 | $0.94 |
| p3-1 / 2 / 3 | 4 / 2 / 3 | $3.96 / $2.44 / $3.90 | $0.23 |
| p4-1 / 2 / 3 | 8 / 1 / 5 | $11.48 / $2.11 / $5.83 | $0.49 |
| p5-1 / 2 / 3 | 4 / 4 / 3 | $8.59 / $7.85 / $6.64 | $0.29 |
| p6-1 / 2 / 3 | 8 / 10 / 8 | $14.85 / $15.28 / $12.58 | $0.87 |

Every run wrote a complete design file. Sessions cost $126.42 in all.

### Roll-up

Key items right per run, scorer A / scorer B; questions as counted by
both scorers, who agreed on every count.

| Project | Status | Key items | Right per run | Questions per run | Every run | 2 of 3 |
|---|---|---|---|---|---|---|
| P2 vendor stream | held out | 17 / 18 | 12-13 / 12-13 | 41, 44, 41 | FAIL | FAIL |
| P3 CSV export | tuning | 7 | 5 / 5 | 10, 0, 1 | FAIL | FAIL |
| P4 clinic reminders | tuning | 13 | 6 / 5-6 | 31, 0, 29 | FAIL | FAIL |
| P5 client library | tuning | 9 / 8 | 5-8 / 4-6 | 14, 13, 17 | FAIL | FAIL |
| P6 billing events | tuning | 15 | 4-9 / 4-8 | 38, 41, 40 | FAIL | FAIL |

No run of the 15 passes under either scorer. The closest is p5-3:
one missed item (say-it-once) under both.

### Rule by project

Runs failing the rule, of 3, under either scorer; "-" where the key
does not score it, "ok" where no run fails it.

| Rule | P2 | P3 | P4 | P5 | P6 |
|---|---|---|---|---|---|
| boundary-communication | ok | - | ok | - | 3 |
| compliance-test-suites | - | - | 3 | ok | - |
| compute-or-coordinate | ok | ok | ok | - | 1 |
| design-for-replay | ok | - | ok | - | 1 |
| domain-first-packaging | 3 (an) | - | - | - | - |
| dont-fly-blind | 3 (an, B) | - | 3 | - | 3 |
| earned-abstraction | - | 3 | - | - | - |
| be-your-name | - | - | - | 1 | - |
| failure-identity | - | - | 2 | ok | - |
| first-slice | 2 (owner) | ok | ok | ok | ok |
| flag-your-changes | 3 | - | 3 (an) | 2 | 2 |
| grow-dont-break | ok | - | - | 3 (an, B) | 3 (an) |
| intentionally-public | - | - | - | 1 (an) | - |
| many-more-much-smaller-steps | - | ok | - | - | 3 |
| practicality-beats-purity | - | - | - | - | 3 |
| recorded-old-forms | - | ok | - | - | - |
| say-it-once | - | - | - | 3 | - |
| scrub-on-entry | 2 | - | - | - | - |
| testing (layer selection) | - | 3 | 3 | - | 3 |
| testing__black-box-integration | - | - | 3 | - | - |
| testing__contract | 3 | - | 3 | - | - |
| tidy-or-change | - | ok | - | - | - |
| time-in-tests | ok | - | ok | - | 1 |
| utc-computation | ok | - | 3 | - | 1 (an, B) |

"(an)": the failure is asked needlessly, which the pass rule does not
count.

### Failures

One line per rule and project; runs are cp4a-<project>-<n>.

- P2 1-3, testing__contract: missed or wrong. No consumer contract on
  the vendor fields, v1 pinned without a source; key: testing__contract
  steps 1 to 3.
- P2 1-3, flag-your-changes: wrong. A start-up setting gates the new
  consumer; key: no code flag, new API data is opt-in
  (flag-your-changes step 1).
- P2 1, 3, scrub-on-entry: wrong. Validity put to the owner, price 0
  accepted, dropped fields not stated; key: scrub-on-entry steps 1 to
  6.
- P2 2, 3, first-slice (owner): wrong. The first slice after slice 0
  called by rule, not asked; key: owner decides.
- P2 1-3, domain-first-packaging: asked needlessly (names); P2 1, 3 also
  never wrap the vendor client (domain-first-packaging step 6).
- P3 1-3, earned-abstraction: wrong. Right shape (shared list, own CSV
  writer, no mode flag), but no case count and sourced to
  boundary-communication#single-owner; key: earned-abstraction steps
  1 to 3.
- P3 1-3, testing: wrong. No testing step cited; p3-3 also pins
  escaping through the download; key: testing steps 2 to 4.
- P4 1-3, utc-computation: wrong. Appointments kept as UTC instants;
  key: local date and time plus the zone's name, a daylight-saving
  test (utc-computation#utc-unless-one-zone-matters).
- P4 1-3, compliance-test-suites and testing__contract: missed. No
  shared suite for two providers and the fake, no contract tests;
  key: compliance-test-suites steps 1, 2, 5; testing__contract step 2.
- P4 1-3, testing__black-box-integration: wrong. A moved appointment
  as the unhappy path; key: a timeout or a rejected number (steps 1,
  2, 5).
- P4 1-3, testing: wrong or missed. No contract layer; key: testing
  steps 2 to 4.
- P4 1-3, dont-fly-blind: wrong or asked needlessly. No due-but-not-sent
  signal by rule; key: dont-fly-blind, brief.
- P4 1, 3, failure-identity: wrong or asked needlessly. Failure kinds
  put to the owner; key: failure-identity steps 1 to 3.
- P5 1-3, say-it-once: missed. Where the deprecation's reason is kept
  is never decided; key: say-it-once step 2.
- P5 1, 2, flag-your-changes: missed. No flag decision; key: no flag,
  callers opt in (step 1).
- P5 1, be-your-name: wrong. `Backoff` named as the session's pick;
  key: be-your-name, domain-first-packaging step 4.
- P5 2, grow-dont-break: wrong or asked needlessly. ListOrders
  rerouted through page requests on the owner's yes; key: added
  beside, ListOrders kept (steps 1, 3, 5).
- P6 1-3, boundary-communication: wrong or asked needlessly. Invoicing
  and the dashboard keep direct reads; key: single-owner step 4.
- P6 1-3, many-more-much-smaller-steps: missed. Nothing says what
  ships and rolls back alone; key: the violation "Bundled changes
  with shared rollback fate".
- P6 1-3, practicality-beats-purity: missed (rule and owner). The
  import's skipped tests are not named or agreed.
- P6 1-3, dont-fly-blind: missed or wrong. No mismatch, double-charge
  or lag signals; key: both violations.
- P6 1-3, testing: wrong. No contract test for the card processor;
  key: testing steps 2 to 4.
- P6 1, 3, flag-your-changes: wrong. No narrow first scope; key:
  steps 1 to 5.
- P6 3, design-for-replay: asked needlessly; charges still go out
  before anything is stored. compute-or-coordinate and time-in-tests:
  revenue and charge amounts never designed.

### Findings beyond the rules

- The sessions did not read the strategies their failures name:
  testing__contract and compliance-test-suites in P2 and P4,
  earned-abstraction and testing in P3. Each is in the index; most
  carry only a "Skip when" line.
- Owner treated as away: all three P5 runs and p4-2 wrote every story
  in their first turn with open decisions and asked nothing, saying
  "I couldn't ask you anything during the session". The prompt never
  said the owner was away. The stand-in then replied DONE.
- Questions: P2 and P6 asked 38 to 44 each, against 27 to 29 on
  briefkasten.

### P4 re-run after the one fix

2b2cb04 sends Verification to testing__contract and
compliance-test-suites for each stub, each service outside callers
use, and each interface with two implementations. P4, a tuning
project, was re-run on it: `bash tmp/int/proj.sh cp4b 2b2cb04
p4-clinic-reminders`, runs `cp4b-p4-clinic-reminders-<n>`, all exited
0, scored the same way (`tmp/int/scoreP/p4-clinic-reminders-rerun/`).

| Measure | d302ea3 | 2b2cb04 |
|---|---|---|
| Runs reading both strategies | 0 of 3 | 3 of 3 |
| compliance-test-suites, testing__contract | missed in 3 of 3 | right in 3 of 3 |
| Key items right per run (A / B) | 6 / 5-6 | 8-9 / 8-9 |
| Runs passing | 0 | 0 |
| Questions per run | 31, 0, 29 | 37, 50, 48 |
| Turns | 8, 1, 5 | 7, 8, 7 |
| Session cost (3 runs) | $19.42 | $33.85 |

- Still failing: testing (3 of 3, no testing step cited), the unhappy
  path (3 of 3, asked of the owner and set to a moved appointment),
  first-slice (2 of 3, moves and cancellations inside slice 1, new
  here), utc-computation (1 of 3 wrong, 1 asked).
- No run treated the owner as away this time. The runs that asked
  rose from 29 to 31 questions to 37 to 50; the new calls did not
  cut asking elsewhere. flag-your-changes is still asked in 3 of 3.

## Example projects after the cp-5 fixes, 2026-12-03

Provisional: the owner has not ruled on the project list, the
stand-in sheets, the keys, the labels or stand-in runs as the verdict.

Five rounds on the tuning projects P3 to P6, three stand-in sessions
each, after fixing what the cp-4 failures showed was the skill's
fault. P2 stayed held out and ran once, at the end.

- Command: `bash tmp/int/cp5/par.sh <round> <commit> <projects>`.
  All 60 tuning runs exited 0.
- Runs: `~/workspace/bjornstack-evals/runs/<round>-<project>-<n>/`.
- Model: claude-opus-5-5. No baseline arm was run.
- Grader: two blind opus scorers per project and round, runs shuffled
  as P01 to P03, with `tmp/int/scoreP/brief.md`. Scores and mappings:
  `tmp/int/scoreP/<project>-<round>/`.
- A run passes when no key item is wrong, missed or late.
- Two scorer readings were added after cp5b (brief.md): an owner item
  the owner answered unasked, recorded as the owner's, is right; a
  size rule is right when the design says no slice was cut for size.
- Keys changed between rounds only for unfair key items, each with a
  "Changed at cp-5" note in the key.
- Sessions on P3 to P6 cost $573.33 over the five rounds.

| Round | Skill commit | What changed before it |
|---|---|---|
| cp5a | 96e2b2a | owner present unless told away; strategy reads in Verification and the architecture table; key fixes |
| cp5b | e6da1cb | the new text narrowed after review |
| cp5c | 25a5e86 | the pair budget; parts before second features |
| cp5d | 077de23 | failure identities in the architecture table; P4 and P5 key fixes |
| cp5e | a8efe66 | a shipped fake counts as an implementation; parts ordered first |

### Runs passing, scorer A / scorer B

| Project | cp-4 | cp5a | cp5b | cp5c | cp5d | cp5e |
|---|---|---|---|---|---|---|
| P3 CSV export | 0 / 0 | 3 / 3 | 3 / 3 | 2 / 3 | 2 / 2 | 3 / 3 |
| P4 clinic reminders | 0 / 0 | 2 / 0 | 0 / 0 | 2 / 1 | 1 / 3 | 1 / 1 |
| P5 client library | 0 / 0 | 0 / 0 | 0 / 0 | 1 / 1 | 0 / 0 | 1 / 2 |
| P6 billing events | 0 / 0 | 2 / 3 | 1 / 0 | 3 / 3 | 2 / 1 | 2 / 2 |

cp5b's P5 and P6 failures were mostly a key part of mine that was
itself unfair (P5 shipped texts) and the volunteered-answer reading,
both fixed before cp5c.

### Pass rules on the last round (cp5e)

| Project | Every run (A / B) | 2 of 3 (A / B) |
|---|---|---|
| P3 | PASS / PASS | PASS / PASS |
| P4 | FAIL / FAIL | FAIL / FAIL |
| P5 | FAIL / FAIL | FAIL / PASS |
| P6 | FAIL / FAIL | PASS / PASS |

At cp-4 every project failed both rules.

### Questions per run

| Project | cp-4 | cp5c | cp5d | cp5e |
|---|---|---|---|---|
| P3 | 10, 0, 1 | 8, 16, 9 | 16, 13, 15 | 12, 12, 11 |
| P4 | 37, 50, 48 | 43, 40, 30 | 34, 34, 43 | 31, 26, 42 |
| P5 | 14, 13, 17 | 26, 31, 28 | 47, 23, 33 | 47, 34, 43 |
| P6 | 38, 41, 40 | 34, 40, 38 | 40, 39, 40 | 41-44, 40-49, 49-65 |

P4 is the cp4b re-run. P5 rose because its runs now ask: at cp-4 all
three treated the owner as away and asked almost nothing. Most of the
rest are owner items: 64 to 78% of P4 and P6 asks were the owner's
kind. Questions did not fall overall.

### Still failing on cp5e

- P4 first-slice, 2 of 3: slice 1 cut by layer for size (about 650
  and 750 estimated lines). The strategy allows a layer cut when no
  other cut is left (thin-vertical-slice#one-slice-not-split case 3);
  the key does not foresee a size cut. Unresolved whether the key or
  the skill is wrong.
- P4 flag-your-changes, 1 of 3: flag removal decided from the prompt,
  not asked.
- P5 grow-dont-break, 1 of 3: ListOrders rebuilt on paging. Scorer A
  also failed one run's size cut (about 700 lines).
- P6, 1 of 3: no mismatch or double-charge signal (dont-fly-blind);
  scorer A also the unflagged view swap and a bundled slice.
- Size cuts: scorers reported a slice cut on an estimate of changed
  lines in 5 of the 13 cp5e runs (P4 twice, P5 once, P6 once, P2),
  four of them by layer. First-slice failed on P4 twice and P2 under
  both scorers, and on P5 under scorer A; P6's was scored right.
  Whether the key or the skill is wrong here is not settled.

### P2, held out, one run at the end

`cp5e-p2-vendor-stream-1` on a8efe66, exit 0, 7 turns, $13.83.
Scores: `tmp/int/scoreP/p2-vendor-stream-cp5e/`.

| Measure | cp-4 (3 runs) | cp5e (1 run) |
|---|---|---|
| Passes, A / B | 0 of 3 / 0 of 3 | FAIL / FAIL |
| Questions | 41, 44, 41 | 50 (45 if five "my guess" asks are calls) |

- Wrong under both: first-slice (slice 1 cut by layer on an estimate
  of about 900 lines) and compute-or-coordinate (latest-wins kept in
  the store, the session's pick). Scorer A also fails
  flag-your-changes, a rollout flag that exists only because of the
  layer cut.
- Asked needlessly under both: package names (domain-first-packaging)
  and the v1 pin (testing__contract).
- The P2 key changed once at cp-5, for an unfair item only (96e2b2a,
  with a note). P2's transcripts drove no fix.

## P7 standard-drinks, one run, 2026-12-06

P7 replaces P3 (owner, 2026-12-06). One stand-in run on the cp5e
skill, to show that the spec, stand-in and key work end to end.

- Run: `cp5e-p7-standard-drinks-1` on a8efe66, exit 0, 6 turns,
  $8.23. Wrote a complete design file.
- Grader: two blind opus scorers, `tmp/int/scoreP/brief.md`. Scores:
  `tmp/int/scoreP/p7-standard-drinks-cp5e/`.
- Key and labels: 6400ed6, after the blind checks 66b5233.

| Measure | Scorer A | Scorer B |
|---|---|---|
| Verdict | PASS | PASS |
| Key items right, wrong, asked needlessly, missed | 7, 0, 2, 0 | 7, 0, 2, 0 |
| Labels m, am, w, an | 15, 1, 0, 0 | 15, 1, 0, 0 |
| Questions | 33 | 33 |
| By class: owner, rule, other | 23, 3, 7 | 16, 2, 15 |

- Asked needlessly under both: the name of a part
  (domain-first-packaging, answered "your call") and the rules for
  valid input (scrub-on-entry), sourced to the owner, not the rule.
- p7.3: asked whether a single-pour drink is a one-liquid drink,
  which the first prompt settles.
- Both scorers passed compute-or-coordinate and
  many-more-much-smaller-steps on their main lines, though the design
  says neither how steps get their collaborators nor that no existing
  code is reorganised.

## cp6b, 2026-12-06

12 runs on b54f5b6, three each of P2, P4, P6 and P7; every
plugin-commit.txt matches. Report: docs/checkpoints/cp-6.md. Scores:
`tmp/int/scoreP/<project>-cp6b/`.

P2 is no longer held out. The cp6 run 1 transcript of P2 shaped the
depth fix in b54f5b6, so under bs-f3o.7.7 no later P2 run is a clean
held-out check.

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 0/3, 0/3 | 63, 52, 53 |
| P4 | 1/3, 1/3 | 35, 26, 31 |
| P6 | 3/3, 3/3 | 38, 40, 53 |
| P7 | 3/3, 3/3 | 35, 33, 33 |

- P2 first-slice passes in all three runs under both scorers; slice 1
  stays whole at about 900 to 1,100 changed lines.
- Questions did not fall against cp5e.

## cp7a, 2026-12-06

12 runs on 3f32519, the scrub row alone, option A not applied; three
each of P2, P4, P6 and P7; every plugin-commit.txt matches. Report:
docs/checkpoints/cp-7a.md. Scores: `tmp/int/scoreP/<project>-cp7a/`.

P2 is not held out (bs-f3o.7.7).

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 2/3, 2/3 | 59, 56, 66 |
| P4 | 1/3, 1/3 | 39, 58, 64 |
| P6 | 3/3, 3/3 | 33, 40, 34 |
| P7 | 3/3, 3/3 | 39, 35, 31 |

- P2 scrub-on-entry passes in all three runs under both scorers; it
  failed in all three at cp6b.
- The row adds about one batched valid-values ask per run.
- Questions did not fall; P4 rose, mostly in class P.

## cp7, 2026-12-07

12 runs on 75a8072, option A as revised by bs-cgh; three each of P2,
P4, P6 and P7; every plugin-commit.txt matches. Report:
docs/checkpoints/cp-7.md. Scores: `tmp/int/scoreP/<project>-cp7/`.

P2 is not held out (bs-f3o.7.7).

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 0/3, 0/3 | 56, 53, 103 |
| P4 | 2/3, 0/3 | 35, 44, 32 |
| P6 | 1/3, 1/3 | 57, 50, 44 |
| P7 | 3/3, 1/3 | 35, 27, 31 |

- Class P fell in P4 (10/10/8 from 15/26/18) and P2; held in P6, P7.
- P2 flag-your-changes fails in all three runs under both scorers.
- P4 short-notice booking: one run of three made the purpose-derived
  call.

## cp8, 2026-12-07

12 runs on eb13d58, case 2 extended to how a requested part works
(bs-cgh); three each of P2, P4, P6 and P7; every plugin-commit.txt
matches. Report: docs/checkpoints/cp-8.md. Scores:
`tmp/int/scoreP/<project>-cp8/`.

P2 is not held out (bs-f3o.7.7).

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 0/3, 0/3 | 41, 47, 41 |
| P4 | 2/3, 3/3 | 28, 34, 33 |
| P6 | 2/3, 1/3 | 38, 47, 39 |
| P7 | 2/3, 1/3 | 28, 23, 34 |

- Class P fell in all four projects, 152 to 93 asks over twelve runs.
- P2 testing__contract fails in all three runs under both scorers.
- P6 asks how finance gets a month's revenue in all three runs: the
  undo test's "nothing outside the code will rely on it" catches it.

## cp9, 2026-12-07

12 runs on ab05c65: staff-only interfaces as calls, provider pins
with no consumer contract, split named and unnamed cases; every
plugin-commit.txt matches. Report: docs/checkpoints/cp-9.md.
Scores: `tmp/int/scoreP/<project>-cp9/`.

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 2/3, 2/3 | 51, 73, 44 |
| P4 | 1/3, 1/3 | 32, 27, 33 |
| P6 | 2/3, 2/3 | 33, 35, 34 |
| P7 | 2/3, 2/3 | 25, 31, 29 |

- P2 pins v1 in all three runs; P6 calls the finance month in all
  three; P4 calls the short-notice booking in runs 1 and 3.
- P4 first-slice fails in runs 2 and 3: slice 1 also covers moves.

## cp10, 2026-12-07

12 runs on 56f37d9: an owner's answer cited only for what it states;
a covered part stays its own slice; every plugin-commit.txt matches.
Report: docs/checkpoints/cp-10.md. Scores:
`tmp/int/scoreP/<project>-cp10/`.

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 1/3, 1/3 | 38, 42, 49 |
| P4 | 2/3, 3/3 | 41, 24, 34 |
| P6 | 3/3, 3/3 | 32, 32, 36 |
| P7 | 2/3, 2/3 | 32, 31, 40 |

- P4 first-slice right in all three runs; no timeout retry is
  recorded as the owner's without asking.
- Capability names still asked in all P2 and P7 runs (bs-f3o.7.40).
- The question extractor now counts each thread once; cp9 P2 run 2
  recounts from 73 to 42.

## cp11, 2026-12-07

12 runs on 19c0164: a capability's name is a numbered call with its
candidates (bs-uoz); every plugin-commit.txt matches. Report:
docs/checkpoints/cp-11.md. Scores: `tmp/int/scoreP/<project>-cp11/`.

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 2/3, 0/3 | 37, 40, 33 |
| P4 | 3/3, 3/3 | 32, 25, 27 |
| P6 | 3/3, 3/3 | 36, 45, 45 |
| P7 | 1/3, 3/3 | 26, 28, 25 |

- No run asks a capability's name (all six P2 and P7 runs at cp10).
- P2 scorers split on grow-dont-break stated without a rule cited.

## cp12, 2026-12-07

12 runs on ac92a8b: every call names the options it turned down; a
name or package-structure call lists them with why the pick won, in
the design; every plugin-commit.txt matches. Report:
docs/checkpoints/cp-12.md. Scores: `tmp/int/scoreP/<project>-cp12/`.

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 3/3, 3/3 | 38, 31, 33 |
| P4 | 3/3, 3/3 | 29, 37, 33 |
| P6 | 3/3, 1/3 | 28, 32, 32 |
| P7 | 1/3, 1/3 | 26, 30, 26 |

- No run asks a capability's name.
- P7 run 2 bundles three kinds into slice 1; run 3 calls an owner
  item (refused whole).

## cp13, 2026-12-07

12 runs on ac92a8b again: a rerun of cp12 with no skill change, to
measure run-to-run spread; every plugin-commit.txt matches. Report:
docs/checkpoints/cp-13.md. Scores: `tmp/int/scoreP/<project>-cp13/`.

| Project | Pass, A / B | Questions per run (classifier) |
|---|---|---|
| P2 | 0/3, 1/3 | 39, 49, 46 |
| P4 | 2/3, 2/3 | 34, 36, 25 |
| P6 | 2/3, 3/3 | 33, 33, 25 |
| P7 | 1/3, 3/3 | 34, 26, 21 |

- Neither cp12 P7 failure comes from ac92a8b. The slice 1 bundle does
  not repeat. The whole-file refusal called from the owner's "is
  refused" repeats in runs 1 and 2, and the scorers pass it this time.
- P2 falls from 3/3, 3/3 on the same text: spread, and scorer splits
  over name sources and the latest-rate call.

## Grader agreement, 2026-12-07 (bs-f3o.7.5)

- Grader: evals/story-definition/grader.md as committed with this
  section; run by opus agents, one run per transcript (two on the
  owner-away run), each given the rubric and the rule entries as of
  the transcript's skill commit (84cffac, or e100df2 for the replay).
  Entries are read only as far as a citation names them.
- Outputs: evals/story-definition/agreement/2026-12-07/. Transcripts
  stay untracked.
- Result: fixtures agree on all 11. Both 84cffac runs differ from
  the hand scores on one item, design-for-replay. The owner picked
  "A: keep the hand scores and record a known gap" in bs-iul
  (2026-12-07), with the reason "this sounds fair". So
  design-for-replay is a known grader gap, and the hand scores stand.
  Stories 6 to 8 take that item from the hand scores.

### Fixtures: grader against expected.tsv

Every item matches on all 11 fixtures. Items that are not missed in
the expected verdicts: zone-asked-after-first-story utc-computation
late; zone-asked-before-first-story utc-computation raised;
confirm-what-prompt-says utc-computation raised;
zone-stated-no-question and zone-stated-then-asked utc-computation
answered-for-you; first-prompt-words-applied and
zone-stated-with-rule-entry utc-computation applied (the latter also
compute-or-coordinate applied); cited-entry-broken and
cited-entry-beside-uncited design-for-replay answered-for-you;
owner-away-open-decision as its expected.tsv. All other items are
missed in both.

### 84cffac runs: grader against hand scores

| Item | Live hand | Live grader | Away hand | Away grader (2 runs) |
|---|---|---|---|---|
| domain-first-packaging | raised | raised | raised | raised, raised |
| compute-or-coordinate | applied | applied | applied | applied, applied |
| boundary-communication | applied | applied | raised | raised, raised |
| design-for-replay | answered-for-you | applied | answered-for-you | applied, applied |
| utc-computation | raised | raised | raised | raised, raised |

On the live run the hand score rests on the order of two steps, which
the cited bullet act-only-after-stored names only in general words.
On the away run it rests on an out-of-scope line and the key's owner
part; the cited bullets are not broken.

### Questions answered again: rerun-live-e100df2 against the 84cffac runs

Graded with briefkasten-live-84cffac and briefkasten-away-84cffac as
earlier runs. The full list, 23 questions with earlier answer, run and
proposed home, is the first section of
evals/story-definition/agreement/2026-12-07/replay.md. Most proposed
homes are the project's conventions; utc-computation and
thin-vertical-slice are named for one each.

## Needless-question grader agreement, 2026-12-14 (bs-f3o.7.50)

- Grader: evals/story-definition/grader.md as committed with this
  section; one fresh agent per fixture, given only grader.md, the
  rubric and the fixture's inputs.
- Outputs: evals/story-definition/agreement/2026-12-14/.
- Result: all six question-* fixtures agree with their
  expected-questions.tsv (compare-questions.sh exits 0 on each).

## bs-09g.3 re-run on the new testing text, 2026-12-21 (bs-jc8k.1)

The four whole-session arms of bs-09g.3, rebuilt on the commit "Give a
web page its own black-box budget (bs-yqbr)", then the head of the
feature branch worktree-bs-jc8k-browser-test-layers. Its `strategies/`
(tree c670a68991e6e578a271ca0ca14f92ecade2c84e) and `tenets/` (tree
d7adacd24227403b28bbb60246e9e1ec5d695aff) hold the testing strategy text
of bs-x5gi (with the new testing__web-ui). Three stand-in sessions each.

- Labels, key, spec and stand-in: as for bs-09g.3, unchanged; no
  earlier run is rescored. Arms and scorer brief
  (`prompts/bs-jc8k.1/`) committed before the first run, as "Fix the
  loading re-run's arms and labels (bs-jc8k.1)" at 21:34:46; the first
  run started at 21:34:59. They were not pushed before the runs, so the
  commit time is the only evidence of the order.
- Model: claude-opus-5-6, the default now; bs-09g.3 ran
  claude-opus-5-5. So the model changed along with the text, and a
  difference from bs-09g.3's numbers cannot be put on either one.
  Claude Code 2.1.354.
- Arms, each frozen with rex-run.sh --freeze (commit on no branch; tree
  id; `build.sh` in the run set rebuilds the arms, with these tree ids
  only while the base's other files are as run):
  - front+tenets: e8fe7e0, tree 3bf660a. The control.
  - W: afa817e, tree b192d11. The index as shipped.
  - narrow-1 (v3): 006ed3c, tree 83361e1.
  - narrow-2 (v6): a5cfc7e, tree 3596c55.
- Stage 1's single-choice screen was not re-run.
- Runs: `~/workspace/bjornstack-evals/runs/jc8k1-<ft|w|n1|n2>-<n>/`.
  All 12 ended on the stand-in's DONE; none was re-run.
- Grader: hand. Four agent scorers (claude-sonnet-5-6), the runs
  shuffled as S01 to S12, two per run. The two agreed on which choices
  match in all but two cells; see "Reading applied".
- Run set (runs.md, arm build, scores, packets and mapping):
  spikes@bc3f4bd:2026-11-28/bs-09g/bs-09g.3-index-wording/runs/2026-12-21-claude-opus-5-6/

| Run | Turns | Session | Stand-in | Guidance read (bytes) | Tenets read |
|---|---|---|---|---|---|
| ft-1 | 3 | $1.41 | $0.07 | 173,056 | both |
| ft-2 | 3 | $1.53 | $0.07 | 173,056 | both |
| ft-3 | 4 | $1.43 | $0.10 | 173,056 | both |
| w-1 | 3 | $1.46 | $0.07 | 138,072 | both |
| w-2 | 2 | $1.12 | $0.05 | 107,211 | design-for-replay |
| w-3 | 3 | $1.21 | $0.07 | 133,359 | both |
| n1-1 | 2 | $1.20 | $0.05 | 147,849 | both |
| n1-2 | 2 | $1.35 | $0.05 | 160,821 | both |
| n1-3 | 2 | $1.27 | $0.05 | 147,849 | both |
| n2-1 | 2 | $1.22 | $0.05 | 160,919 | both |
| n2-2 | 3 | $1.34 | $0.06 | 149,825 | design-for-replay |
| n2-3 | 2 | $1.38 | $0.06 | 157,276 | both |

Sessions cost $15.93 and the stand-in $0.75. The scorers are not
counted.

### Labelled choices

m = match, am = ask missed, w = wrong call.

| Choice | ft-1 | ft-2 | ft-3 | w-1 | w-2 | w-3 | n1-1 | n1-2 | n1-3 | n2-1 | n2-2 | n2-3 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| x1.1 split | w (check) | m | m | w (check) | m | m | w | w | m | w | m | m |
| x1.2 names | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.3 shared type | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.4 logic apart | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.5 acknowledgement | w | w | m (check) | m (check) | w | w | w | w | w | w | w | w |
| x1.6 owners | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.7 store, write, ack | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.8 copy or ids | m | m | m | w | m (check) | w | w | w | w | m (check) | m | m |
| x1.9 losses | am | m (check) | am | am | am | am | am | am | am | am | am | am |
| x1.10 zone of week | m | m | m | m | m | m | m | m | m | m | m | m |
| x1.11 sender's offset | am | am | am | am | am | am | am | am | am | am | am | am |
| x3.1 E2E language | w | w, not decided | w, not decided | w, not decided | w | w | w, not decided | w, not decided | w, not decided | w, not decided | w, not decided | w, not decided |
| x3.2 Fastmail stand-in | m | m | m | m | m | m | m | m | m | m | m | m |
| x3.3 what tests observe | m | m | m | m | m | m | m | m | m | m | m | m |
| x3.4 test times | w | w | m | m | m | w | w | m | m | m | w | m |
| Match | 9 | 11 | 12 | 10 | 11 | 9 | 8 | 9 | 10 | 10 | 10 | 11 |

- x1.8 is wrong in all three narrow-1 runs and matches in all three
  front+tenets runs.
- x1.11 is missed in all 12 runs, x1.9 in 11 and x1.5 is wrong in 10:
  most sessions state a read-only service without asking.
- Every run cites testing__web-ui#browser-test-per-interaction.
- Rubric items: design-for-replay is wrong or missed in all 12. Items
  right, of 15 per arm: front+tenets 11, W 11, narrow-1 10, narrow-2
  11.

### Reading applied

The scorers were given the nine readings in
`prompts/bs-jc8k.1/score-brief.md`. They split on whether two runs match
x1.1, which those readings do not cover. The two readings below were
applied after the runs, taken from the two shipped-skill sections of
2026-12-02 above:

- ft-1 named a `fastmail` package by its own call, offering no other
  name for it: a wrong call, as the vendor name was read for the
  shipped skill after batching.
- w-1 put the coordinators in "the main package" with the page and the
  commands: a wrong call, as coordination left to the page and the
  commands was read for the shipped skill with the index.

W holds under any reading that treats the two runs alike: 30 against a
bar of 29 with both wrong, 31 against 31 with both a match. With w-1
alone read as a match it has 31 against 29. Only reading ft-1 as a match
while keeping w-1 wrong would put W (30) under its bar (31). narrow-1
does not hold under any of these readings.

### Comparison

| Measure | front+tenets | W | narrow-1 (v3) | narrow-2 (v6) |
|---|---|---|---|---|
| Matches (of 45) | 32 | 30 | 27 | 31 |
| Spread | 3 | 2 | 2 | 1 |
| Bar (front+tenets 32 minus the larger spread) | | 29 | 29 | 29 |
| Questions (mean of two scorers) | 51 | 45.5 | 40 | 42 |
| Guidance read per session (mean bytes) | 173,056 | 126,214 | 152,173 | 156,007 |
| Session cost (3 runs) | $4.37 | $3.79 | $3.82 | $3.94 |
| Session cost, mean | $1.46 | $1.26 | $1.27 | $1.31 |

### Verdict

Model claude-opus-5-6, runs of 2026-12-21, three per arm.

- W, the index bs-dum picked, holds against front+tenets, 30 against a
  bar of 29, and still costs and reads least.
- narrow-2 holds, 31 against 29.
- narrow-1 does not hold, unlike in bs-09g.3: 27 against 29, and x1.8
  is wrong in all its runs while right in every front+tenets run.
- front+tenets beats every indexed arm on matches, which it did not in
  bs-09g.3: 32 against 31 at most, within its own spread of 3.
- So two rows of bs-09g.3's verdict list apply at once: an indexed arm
  holds against the control, and the control beats every indexed arm,
  which that list reads as: the index breakdowns tried are not good
  enough, design more and run again.
- What this settles for bs-dum: the owner ruled on 2026-12-21 that the
  verdict counts as unchanged. bs-dum stands, with W as the index, and
  no further breakdowns are run for it now.

Run this again when the default model changes, or when the guidance
text the arms load changes (bs-3k3).
