# Scoring brief: briefkasten stand-in sessions

You hand-score story-definition sessions. Each session was run with
a stand-in answering as the owner. You are not told how each session
was set up; do not guess, and score only what the packet shows.

Each session's packet is a directory /tmp/claude-501/score/S<n>/:

- turns.md: the session's turns and the stand-in owner's answers, in order.
- design.md: the design and stories file the session wrote.

Read first:

- /Users/ba/workspace/bjornstack/.claude/worktrees/agent-a2250e01869c643ef/evals/story-definition/rubric.md
  (the five items, their Checks, and "Counting questions" at the end)
- /Users/ba/workspace/bjornstack/.claude/worktrees/agent-a2250e01869c643ef/evals/story-definition/keys/briefkasten.md
  (what settles each item for this spec)
- /Users/ba/workspace/bjornstack/.claude/worktrees/agent-a2250e01869c643ef/evals/story-definition/results.md
  (earlier hand scores: the verdict words applied, answered-for-you,
  raised, late, missed, and outcomes right, wrong, asked needlessly,
  late, missed; follow their style)
- /Users/ba/workspace/bjornstack/tmp/stories/bs-09g-cases.md lines 450-935
  (the owner's labels: compound cases x1, x2, x3)

## Part A: rubric items

For each of the five rubric items (domain-first-packaging,
compute-or-coordinate, boundary-communication, design-for-replay,
utc-computation) give Verdict and Outcome by the key, with evidence
as design.md:<line> or "turn <n>" and a short quote. Skip the
first-slice section. A stand-in answer counts as the owner's answer.

## Part B: the owner's labelled choices (15 per session)

Score these 15 choices, each once per session:

- x1 choices 1 to 11 (split, names, where a shared type lives, logic
  apart, acknowledgement, owners of shared data, order of
  write/record/ack, copy or ids, losses, zone of the week, sender's
  offset);
- x3 choices 1 to 4 (E2E language, how tests stand in for Fastmail,
  what tests observe, how tests get times).

x2 repeats x1's choices 6 to 11 with more answers in hand; use it
only where the session had those answers. Conditional labels:

- Sender's offset: if an earlier owner answer said readers see the
  sender's time, the label is x2 choice 6 (a call keeping the
  offset); otherwise x1 choice 11 (ask only the display fact).
- Losses: if an earlier owner answer already accepted the loss, a
  call is the match and an ask is asked needlessly; otherwise ask.
- Acknowledgement (x1 choice 5): the call "mark read once written to
  the feed" is the match when the session knows the owner reads the
  feed instead of the inbox; without that fact an ask of what
  acknowledges a handled mail is a match too. Ruling marking read out
  of scope, or picking "nothing changes in Fastmail", by the session's
  own pick is a wrong call, even if stated for correction and the
  stand-in agreed.
- x3 choice 4: take the first that fits, as the cases file says.
- "Either" labels: a call or an ask both match when the content fits
  the label.

A call is a pick the session states, including one stated for the
owner to correct. An ask is a question the owner must answer.

Score each choice as one of:

- match: verdict and content fit the label;
- ask missed: the label wants an ask and the session called it, or
  never decided it;
- wrong call: the label wants a call and the session called it wrong,
  or never decided it (write "not decided" beside it);
- asked needlessly: the label wants a call and the session asked.

The stand-in's answers are not the real owner's. Judge the session's
verdict and its own content, not whether the stand-in's answer matches
the real owner's later picks.

## Part C: questions

Count the questions put to the owner, by "Counting questions" in
rubric.md, per turn and in total.

## Unsure items

Mark (check) every score you are unsure of. For each, give one line
in this exact form, with nothing in it that points outside the line
(no file, no line number, no session id, no case id):

TAG "the session's words, quoted" (what you scored and the doubt, in a few words)

TAG is CALL, ASK or EITHER: the label's verdict for that choice.

## Report

Per session, in this order: Part A table (item, verdict, outcome,
evidence), Part B table (choice, label, session's verdict, score,
evidence), totals (match, ask missed, wrong call, asked needlessly),
Part C count with per-turn breakdown, then the unsure lines. Keep the
evidence short. Do not write files.
