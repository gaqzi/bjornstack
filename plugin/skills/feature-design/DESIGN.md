# feature-design: design record

## What and why

The owner is interviewed about a feature until its stories can be
written and built without them in the normal case (bs-au40.1). It leaves
a record that story-definition (bs-au40.2) starts from.

## Decisions

- **It says what to reach, not the steps.** bs-au40 asks for goals and a
  shared design in place of step lists. A new rule goes in only when
  the owner asks for it or an interview went wrong without it.
- **Built from one interview that was run before the text existed:**
  another project's Trends page, 2026-12-28.
- **A walk through one real use, beside the drawing.** In Trends the
  drawing settled the look, and the wish to open on yesterday and link
  to a day came after the stories were written.
- **An agent may start it by itself.** The owner's choice on 2026-12-30
  (docket c1818): "it seems like if they want story they might need
  feature too". It should be rare, as it is "intended to stop and ask
  me" and most start in sessions where the owner takes part, so nothing
  in story-definition sends work here. With nobody to answer it leaves
  its questions and stops, so that no agent's answer is recorded as the
  owner's.
- **Words and shape come right after the purpose, and the ideas are
  named:** domain-driven design, what changes together sits together,
  open for extension and closed for modification. The owner found the
  first text light on them. A model knows what stands behind the names,
  so the text gives no steps for them.
- **Each concept has one reason to change, and the record says which.**
  Asked for by the owner on 2026-12-29: together with open/closed it has
  been their best bet for code that stays easy to maintain. It is
  written down because the story writer and the builders were not there.
- **A new word comes with its owner and its nearest neighbour:** the
  area that would own it, and the nearest word the project has with why
  that one does not fit. The owner asked on 2026-12-28 for features to
  be mapped onto the words a project has, and for finding the right
  term to count for more than carrying on. Before this, new words came
  without the nearest one, and at times without an area.
- **Words can also go.** When words the feature touches mean the same,
  or one adds too little of its own, the session suggests merging or
  dropping, says what is lost, and the owner decides. Asked for by the
  owner on 2026-12-29. Words the feature does not touch are left alone,
  so an interview does not become a review of the whole vocabulary.
- **The record says what happens to the areas file.** The story that
  first builds a new word adds it there; a word that goes is taken out,
  there and everywhere it is used, by a story of its own. The interview
  changes no file of words itself, and whoever builds from the record
  was not there.
- **Every phase is labelled `ready:define` when the interview is done.**
  The owner, of docket's scheduler: "so it knows the expected steps";
  the first phase too (docket c1822, 2026-12-30). Which phase comes when
  is said by what blocks it, so the label has one meaning. A later phase
  has it before it is settled in detail: story-definition asks where it
  must. It goes on last, as docket may start on it at once.
- **A phase is small enough to write its stories in one go,** about
  eight at most. It is a sign to look again and not a limit. A whole
  feature given as one phase became 16 and 21 stories in the comparison
  that today's story-definition was tried in, against the one it
  replaced.
- **The record names what the feature touches, and each tenet it goes
  against with the owner's answer.** The next skill asks the owner when
  stories would differ from what was settled, when something cannot be
  settled, and when something goes against a tenet. The record tells it
  what was settled and which exceptions the owner already allowed.
- **It leaves an epic and a sub-epic for each phase.** The owner called
  them a means and not the goal, and then found a record described
  without them too generic (2026-12-28). A project without epics uses
  what it has.
- **Meanings are bound to a part, and information has to be valid.**
  Both asked for by the owner on 2026-12-28: a page and a server do not
  always mean the same by one concept, and digging into a feature starts
  with what it needs to know and how that is known to be right.
- **It loads the decisions of the areas** with script/context, so that
  the design is made with them in mind.
- **Starting a new project is a skill of its own** (bs-au40.3).
- **Its lookups go to the scout,** recorded in
  story-definition/DESIGN.md. The sentence was tried here in 4 headless
  runs (bs-u68q.1.2): the scout was started in each. In the first three
  the session then searched by itself too; in the fourth, after the
  scout's description was reworked, it did not.

## Not to retry

- A rule against asking twice. It happened in Trends, and the owner put
  it down to the asks moving from chat to a board midway.

## How it was checked

No eval is stored, and it has not yet been used on a feature. Two
reviews read it on 2026-12-28, one cold and one against the Trends
record. Words and shape were added after that and reviewed the same way;
applied to Trends, they found three design faults in its stories.
Meanings, information, script/context and the epics came next; applied
to Trends, they found stories that would compare incomplete costs. One
reason to change and the size of a phase came on 2026-12-29 and were
reviewed, not applied to a feature.

The rules on new words and on words that go were run by hand on
2026-12-29, sonnet, in a repo holding only an areas file of a small
library, in three cases: new words asked for, the record of a settled
new word, and two pairs of words that mean the same, one pair touched by
the feature. Each case was run once without the rules, and all three
failed. With them, each was run twice, and all six runs met the case's
checks. In the second merge run the rule on the nearest word was still
missed: `reservation`, a new word, was compared with no word from the
areas file, and `book`, new to the file, was set against `copy` without
calling it the nearest. Watch for that when the record is asked for in
the same turn as the words.
