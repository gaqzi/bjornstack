Provisional: agent-drafted, not owner-approved

# Example projects for story-definition

**Still relevant?** Yes. These projects are what the skill is judged
on: cp-4 and cp-5 ran on them (docs/checkpoints/cp-5.md). What is new:
you asked to swap one for standard-drinks (bs-s8z). This page proposes
that swap and lists what is left for you to decide.

## The set

| # | Project | What it tests | Why it is in the set |
|---|---|---|---|
| P1 | briefkasten: mail into an Atom feed, new Go service | first slice of a new project, UTC, act only after storing | the project the skill was first tuned on |
| P2 | vendor stream into an existing Go API (held out) | checking input on entry, store before ack, adding to a public API | held out: the skill is never tuned on its results |
| P4 | clinic SMS reminders at local time, two SMS providers | time zones, the clock in tests, send once, provider errors, rollout flag | the only scheduled side effects; still fails at cp-5 |
| P5 | Go client library: pagination, replace a method | public names, deprecation, error identities | the only library others import |
| P6 | subscription billing from rows to events | existing data, money, erasure, kill switch | the only move of existing data |
| P7 | **standard-drinks, new**: your browser tool comparing the alcohol in drinks and menus | asking your product calls instead of guessing; following a repo's rules file; pure figures apart from the page | your own project; the stand-in answers from your beads, so you are not asked again |

P7 replaces P3, the CSV export:

- P3 passed every run at cp5e and most runs since cp5a, so it no
  longer tells a better skill from a worse one.
- Lost with it: tidy-or-change and earned-abstraction, which only P3
  covered. P7's rules file gives recorded-old-forms a new case.
- P3's files stay; the cp-5 results cite them.

## P7's goals, from your beads

The stand-in sheet (prompts/p7-standard-drinks/standin.md) lists 14
facts, each with its bead: the standard-drink setting, the
one-drink-an-hour estimate, names in a hand-readable export, refusing
what is in use, the Swedish starter strengths, and your corrections
(one save per change, errors next to the control). No local session
of the tool exists to mine; the commits point to claude.ai sessions.

Two gaps:

- Your words say "making a menu"; the beads say "a tasting, an
  evening". The spec names both.
- No source says how drinks are compared beyond each table's figures.

## What you decide

1. Swap P3 for P7 (recommended), or a different project.
2. Correct any of P7's 14 facts that is wrong; silence keeps them.
3. Pass rule: every run, or 2 of 3 (cp-5 shows both).
4. Stand-in runs as the verdict. The epic says never on the held-out
   project; cp-5 used them. Recommended: yes.

The earlier draft's other calls (build-only rules left out of
"covered", 3 runs per arm, agent scorers) ran as agent calls through
cp-5; say if you want one reopened. P7 needs a key before its first
run; that is agent work.

Detail: coverage.md (rule by project), specs/README.md (files per
project).
