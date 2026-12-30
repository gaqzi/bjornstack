# story-definition: design record

## What and why

One settled phase becomes stories that can be built without asking, so
that the owner is asked only what is theirs to decide (bs-au40.2).

It replaced an older skill of the same name by the owner's choice on
2026-12-30, after a build comparison: two builds from its stories had no
wrong behaviour, where two builds from the older skill's single story
had 3 each (bs-au40.5). "The old skill" below is that one; its text and
design record are in git, before the commit that removed it.

## Decisions

- **Written fresh, not cut down.** The owner chose it on 2026-12-28.
  Much of the old text ran the interview, which is feature-design's now.
- **General sentences that hold many cases.** 29 mistakes from open
  beads, listed by kind in the notes of bs-au40.2, are the cases it is
  read against. A sentence is added only when a case or a review shows
  that the text fails without it.
- **The craft of the sentence and of the scenarios is kept,** shortened,
  with the old text's best examples. The first draft had dropped it; the
  owner: "that's a big part of what I loved".
- **The last line of the acceptance is called `Black-box:`** because the
  agents that build and review a story look for it by that name.
- **It asks the owner in three cases:** a change to something they
  approved, or a significant difference from what was settled, something that cannot be settled, something against
  a tenet, rule or decision that they have not allowed. Strategies are
  references: going against one is a call to list. Any change to what
  the owner approved was added on 2026-12-30 (docket c1816): stories
  written again for a landed feature had decided two cases differently,
  without asking, as neither difference was significant.
- **The owner sees the calls, not every story.**
- **It labels the phase, and nothing else keeps a story's label.** The
  owner (docket c1816): "we keep it on the epic and then it just builds
  the stories under it". bd copies the labels to the stories, and they
  are left there: "don't work against the grain with beads". The label
  goes on last and comes off before a change, as docket starts what has
  it by itself. What is not written yet becomes a phase of its own,
  because dispatch closes a phase when its stories have landed.
- **A fresh read before a story is ready.** On another project's
  Trends page it found gaps in every page story.
- **An agent may start it by itself.** The owner's choice on 2026-12-30
  (docket c1818), because the old skill is gone and other skills tell a
  session to load one. It runs unattended: "story-definition was
  intended to have all the info it needed to run unattended". So it has
  no check up front that stops it or sends it to feature-design. One was
  tried the same day and taken out, as "When to ask the owner" already
  covers a real gap and holds back only the stories that wait for it.
- **It says what one change or story gets,** because a review found that
  it would have written a whole phase again for one story sent back.
- **It reads the code, and its stories speak of outcomes.** Asked by the
  owner whether it must (2026-12-29). In the comparison below three of
  the six serious faults of the old skill came from not knowing how the
  code behaves after a restart or what it records. The code can change
  before a story is built, so the story does not lean on places in it.
  Automatic checks are looked at only when a story may run into one.
- **Reshaping comes right before the story that needs it, and each
  concept has one reason to change.**
  The owner calls finding the change that makes the feature easy "the
  highest praise for the skill" (2026-12-29), so that the software does
  not become "a tall house of cards". The one reason stands in each
  story as a constraint, because its builders see little else and
  reviewers check constraints.
- **A phase at a time, unless there is something to learn first.**
  Reading is paid for once a phase, so writing three stories at a time
  would pay it several times. About eight is a sign that the phase is
  several, not a limit.

## Left out on purpose

- How a script is asked without writing (bs-q1fx): rare, and cost one
  fix round.
- What a prompt inside a story may say (bs-zdnm): only for stories that
  hold a prompt or a check's message.

## How it was checked

Three reviewers read it on 2026-12-28, one of them against the 29
mistakes, again after each rewrite.

Then it was compared with the old skill the same day: another
project's feature, already built, given as its owner had settled it, two
runs of each on claude-opus-5-6. A judge read the four results without
knowing which was which.

| | the old skill | this one |
|---|---|---|
| Serious faults, in the two runs | 3 and 3 | 1 and 0 |
| Owner's decisions gone against | 1 and 1 | 1 and 0 |
| Stories | 8 and 6 | 16 and 21 |
| Tokens written | 93k and 102k | 84k and 96k |

The judge ranked this one's runs first and second. It missed two of the
three pass marks set before: one run went against a decision, and it did
not use 25% fewer tokens. Not known: what the stories cost to build, and
whether so many small ones are worth landing one by one.

The compared text is not quite this one: reshaping first, one reason to
change, how many to write and reading automatic checks only when needed
came on 2026-12-29, after it. A reviewer applied them on paper to the
same feature: 8 stories now, three of them reshapings, the rest as one
line each. The earlier text had written 21 stories and no reshaping. It
also showed that "all reshaping first" would hold the owner's first
result back, so each now stands right before the story that needs it.

The example comes from another project's Trends page, so that feature
must not be used to compare it with another version.
