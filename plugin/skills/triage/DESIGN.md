# triage: design record

## What and why

Sorts the bugs and small changes that wait into what is built together
(bs-3gy6). A phase is built by one builder, so what shares code shares the
cost of reading it, and what does not only waits for the others.

## Decisions

- **A skill of its own.** The owner's choice on 2026-12-30 (docket
  c1832): triage is done in bulk and decides which work belongs together;
  story-definition decides how one piece is written. A rule in each
  project's CLAUDE.md would be read in every session, and a session that
  finds one bug does not see the others.
- **By cause or code, about eight at most, urgent ones alone.** The
  owner's choice (docket c1828).
- **Built from one triage done by hand** of docket's 20 open bugs, 14 of
  them about tests. What it taught is in the text: read what was fixed
  lately, as that showed the cause; read the code, as grouping by title
  was wrong for two bugs; split a bug of which one part holds up the
  rest; check that a bug is still there.
- **It says what to reach, not the steps,** as feature-design does.
- **It hands over with ready:define and never ready:dispatch,** so
  nothing is built before its stories are written and read afresh.
- **Its lookups go to the scout,** recorded in
  story-definition/DESIGN.md. The sentence was not tried here; with
  feature-design, in 4 runs, the session started the scout in each, and
  only in the fourth did it not then search by itself too
  (bs-u68q.1.2).

## Left out on purpose

- **Feedback items.** They have a review of their own, outside this
  plugin.
- **Evals.** None was run; it is proven by review and by use.
