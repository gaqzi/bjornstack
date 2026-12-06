Provisional: agent-drafted, not owner-approved

# Example projects for story-definition

**Still relevant?** Yes. These projects are what the skill is judged
on: cp-4 and cp-5 ran on them (docs/checkpoints/cp-5.md). What is new:
you asked to swap one for standard-drinks (bs-s8z), and on 2026-12-06
you agreed the swap and the rules below. P7's goals are still open.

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
- Lost with it: tidy-or-change, earned-abstraction and
  recorded-old-forms, which only P3 covered (coverage.md).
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
  evening". Answered in decision 2: a tasting and an evening are
  examples of a menu.
- No source says how drinks are compared beyond each table's figures.

## Decided, 2026-12-06

Your answers, verbatim:

1. Swap P3 for P7: "swap".
2. P7's goals: first "I don't see the fact, they should've been
   included here so I could see them when I was asked to respond to
   them". Asked again with the facts inline; every line was kept
   (silence keeps a line), and the one answer was "making a menu, a
   tasting, or an evening are examples of menus in context". The
   goals:
   - A standard drink is 12 g, as in Sweden; it can be changed, with
     UK 8, AU/NZ/IE 10 and US 14 explained (t-9f2).
   - Time until sober is one standard drink an hour, shown as an
     average-person estimate; no weight, sex or blood alcohol (t-9f2).
   - A drink is made of liquids only; a large beer is a one-liquid
     drink (t-9f2).
   - Changing a liquid's % changes every drink and list using it
     (t-9f2).
   - The export is readable and fixable by hand (t-9f2).
   - An import with a missing liquid or drink is refused whole,
     naming it (t-9f2).
   - Removing something in use is refused, naming the users; a rename
     carries to them (t-9f2).
   - Names are unique per kind; case and spaces don't count (t-9f2).
   - Starter liquids at Swedish strengths, Campari 25 (t-9f2.5).
   - A refusal shows next to what you clicked (t-xsc).
   - Fixing a mistake: remove a part or entry, rename or remove a
     drink or list, change an amount in place (t-09o, t-0nd, t-vmc).
   - One change is saved once (t-bv4).
   - You compare by reading the drinks and lists tables. My
     inference: no source says more.
   - A menu is what you make; a tasting and an evening are examples
     of a menu. Your words: "making a menu, a tasting, or an
     evening are examples of menus in context".
3. Pass rule: "what do you suggest,do that. it's the same as all other
   runs." Taken: a project passes when 2 of its 3 runs pass, under
   each scorer. Why: on near-identical skills, pass counts moved by
   one or two runs between cp-5 rounds, so "every run" fails on noise.
4. Stand-in runs as the verdict, the held-out project included:
   "sure".

The earlier draft's other calls (build-only rules left out of
"covered", 3 runs per arm, agent scorers) ran as agent calls through
cp-5; say if you want one reopened.

Detail: coverage.md (rule by project), specs/README.md (files per
project).
