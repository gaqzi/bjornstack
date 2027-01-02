---
paths:
  - "plugin/skills/feature-design/**"
  - "plugin/skills/triage/**"
  - "plugin/skills/story-definition/**"
  - "plugin/skills/dispatch/**"
  - "plugin/skills/go-red/**"
  - "plugin/skills/go-green/**"
  - "plugin/skills/quality-review/**"
  - "plugin/skills/review-retro/**"
  - "plugin/agents/**"
---

# Changing a step of the delivery line

Work passes through these steps, from a feature the owner has settled,
or bugs that wait, to code on main: feature design or triage, story definition, docket's scheduler,
dispatch, the builder, the reviewers. Together they are the line. A
change to one moves work to or from the others.

1. **name-the-neighbours.** Say in the change's bead which other steps it
   affects, and what work it moves to or from each. Look in the table
   below. A change that affects no other step needs no entry. A change
   that the scheduler needs is filed in docket's repo.
2. **one-home.** A check is made in one step. To add it to a second,
   remove it from the first, or say in the bead why both need it.
3. **judge-the-line.** Judge the change on the whole line, by the decision
   bs-16dt: behaviour, then code that is easy to change, then total
   tokens and time. When the change adds or moves a rule, ask the owner
   for a trial from settled feature to reviewed code, with the number of
   runs. Without one, do not call the change better. A change of wording
   needs none.
4. **steps-in-use.** In a trial, every step that is not being changed is
   the version in use now. Steps changed together may be tried together.

The table describes the line as it is; it sets no rules.
When a step changes what it hands on, change its row here too.

| From | To | What the next step relies on | When it changes |
|---|---|---|---|
| Feature design | Story definition | What the owner settled, in their words, and what is still open | Less settled means more questions to the owner later |
| Triage | Story definition | Bugs that share a cause or the same code are one phase, and the others stories with no parent. Both have the label `ready:define` while something is still to be written | Looser groups make phases whose stories share nothing to read, and wait for each other |
| Feature design | Scheduler | The label `ready:define` on each phase that waits for its stories, blocked by the phase before it. Docket does not read it yet (dk-hh9d in its repo) | A phase without the label waits for the owner to start it |
| Story definition | Builder | The story's words are right and cover its cases | Clearer stories leave the builder fewer calls; thinner ones leave more |
| Story definition | Reviewers | The same story, as what the code is judged against | A wrong story passes review unless the reviewer is told to question it |
| Story definition | Scheduler | The label `ready:dispatch` on what is to be run, with nothing blocking it: an epic with open stories and no open epic under it, or a story with no parent. It means that no question about it is open. A copy of the label on a story under an epic means nothing | Without the label it is never started |
| Scheduler | Dispatch | One run is one epic, or one story with no parent. Its prompt names dispatch and gives the owner's yes to land and push. A bead is never started twice | What a run is decides what is built and reviewed together; a failed run is the owner's to pick up |
| Dispatch | Builder and reviewers | How many stories one builder and one review take | Each hand-over costs reading in again, so smaller stories make this matter more |
| Builder | Reviewers | The diff with its tests, and what the builder hands back: what it built, its calls and questions, the checks it ran, which mutants it left and why, what it did not check, and new data and reach. A fix is read by a fresh reviewer, which is handed the stories, the findings and the fix's diff, and the builder's reason for a left mutant only when it raises that line | The more the builder proves, the less a review repeats |
| Reviewers | Guards, and later the reviewers' models, by way of bjornstack:review-retro | Their findings, read from their transcripts: text that says `must`, `should` or `NO_FINDINGS` | A report worded otherwise is not read, and the findings behind the guards and models chosen are fewer |

What the scheduler starts is decided in docket's repo, in
`internal/backlog/scheduler`. Read it there before relying on its rows.
