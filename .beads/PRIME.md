<!-- workflow:project-setup -->
## Starting work

```bash
bd ready                         # open, unblocked work
script/context <id> --claim      # claim it, and print what you need to start
script/context --area <area>     # read-only; no bead yet: decisions, rules
```
If `script/context` finds an unlisted `area:`, tell the human first; don't relabel.

## Where things go

- Unfinished work of your bead, or a cost that will come back (a flaky test, a
  rule that misled you): a bead.
- A one-off: fix it now if quick and in scope, else name it in the handoff.
- An idea the human wants kept, with no settled acceptance: a bead labelled `triage`.
- A bead to postpone: set what brings it back in bd, never only in a note. A date:
  `bd defer <id> --until=<date>`. "Not now": `bd defer <id> --reason "…"`. Another
  bead here, or one you file for another repo, a release or the human's second look
  (postponed too if it must wait): `bd dep add <id> --blocked-by <blocker>`, `<id>`
  open and unassigned (`bd undefer` if deferred undated).
- Landed work that only the human's use can confirm: leave its bead open, with
  the label `awaiting-use` and a note line `To try: <what to do and see>`. When
  the human says it works, take the label off and close it.
- A choice without which an agent on another bead would go wrong months from now:
  a decision bead, or a rule in CLAUDE.md or `.claude/rules/` when every session
  needs it. Only the human makes these: propose one, never record it unasked.
- A fact nobody chose that would trip an agent in any area (a gotcha, a
  workaround, where something lives): a memory, which you file yourself when you
  hit it. A correction of how you worked is not one.
- What only this bead needs: its design field. Only this session: the handoff.

## Beads

```bash
bd create --title "…" --description "what and why" --type task|feature|bug|chore \
  --parent <epic> --labels area:<area> --acceptance "…"
bd update <id> --design "how" | --append-notes "what we learned"
bd comments add <id> "what happened, as it happens"
```
An area label names what the work changes or builds on, not every file it reads.
Before creating any bead, check each `area:` label against
`.beads/workflow-project-areas.json`; with no file, no check. For an unknown
area, show the human a proposed entry (key, loads, rules, dirs). After a yes, add
it to the file, then file the bead; on a no, ask which existing area fits.

A decision bead's title is one rule that reads alone; two rules are two beads.
Its description has `## Context`, `## Decision`, `## Rationale` and
`## Alternatives Considered`; its notes say how it was decided. Open means still
to decide; closed with reason "accepted" means in force. Replace one with
`bd supersede <old> --with <new>`.

## Memories

```bash
bd memories <keyword>                               # search before filing
bd recall <key>                                     # read one in full
bd remember "<fact>. Why: <evidence>" --key <slug>  # reuse a found key to update
bd forget <key>                                     # remove one that is wrong
```
End one that will stop being true with `Delete when: <condition>`. Never use the
harness's auto-memory.

## Landing and pushing

The project's instructions, its CLAUDE.md files and the user's own words this
session, decide both. A standing instruction from either ("push after every
landing") is the go-ahead each time it applies: do not confirm it again.

- Commit on a branch made for the work without asking, unless they say otherwise.
- Land on the main branch, or commit on it, only on a go-ahead.
- Push only on a go-ahead. Never ask to push or propose it, even where a push
  needs approval, unless they say to ask.
- A go-ahead to push covers `git push` and, once it succeeds, `bd dolt push`; skip
  the second when `bd dolt remote list` shows no remote.

## Ending a session

File beads for what is left, close finished ones, update those in progress.
Hand off changes, validation, bead status, what is not landed or pushed, next goal.
<!-- /workflow:project-setup -->
