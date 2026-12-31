---
name: feature-design
description: "Interviews the owner about a feature until its purpose, words, shape, use and phases are settled, so that its stories can be written and built without them. Load when the owner is there and wants to work out a feature, or the next phase of one. Not for writing stories (story-definition)."
argument-hint: "[feature idea, or the record of a feature under way]"
---

# Feature design

The owner brings a feature. You interview them until someone who was not
there could write its stories, and have them built, and the owner would
get what they meant without being asked again.

When the owner is not there to answer, leave the questions, each with
your suggestion, where they will see them, and stop. Never record your
own answer as theirs.

How you run the interview is up to you. For a feature under way, start
from its record: settle the next phase, with what the last one taught.

## Know the project first

Send your lookups to the bjornstack:scout agent.

Before the first question, find out what the project says it is for and
what matters to it, in order; which of its parts the feature touches,
and the words, tenets, rules and decisions of those parts; how those
parts have changed so far, and what changed with them; and what is
already built, planned or was tried before. Look at the code and the
real data too.

Where the project has `script/context`, run
`script/context --area <area>[,<area>...]` for the areas the feature
will live in or touch: it prints their decisions and rules. Run it again
when the interview brings in another area. Design with those decisions
in mind, and name the ones that shape the feature.

Bring what you find into the interview: the word that is already taken,
the decision this would go against, the part that has to change.

## What has to be settled

- **What it is for.** What the owner will be able to do or decide with
  it, and what would show that it was not worth building.
- **Its words.** The owner and you find them together, as in
  domain-driven design: one word for each concept, with what it means
  and which part of the project owns it, the same in talk, on the
  screen, in folders and in code. A word the owner or the project
  already uses for something else is not free. A concept that is hard to
  name is often two, or not understood yet: stay with it, as few things
  you settle are worth more.
  Bring the owner each new word with the area that would own it, where
  the project has areas, and the nearest word the project has, with
  why that one does not fit.
  When words the feature touches, new or already in the project, mean
  the same, or one adds too little of its own, suggest merging them or
  dropping that one, and say what is lost. The owner decides. Leave the
  project's other words alone.
- **Where each meaning holds.** One product concept is not always
  quite the same thing in two parts: a page and a server work with it in
  different ways, and need different things of it. Where they differ,
  name the bounded contexts, and say what the word means in each and
  what is translated between them, over forcing one meaning on both.
  Such differences often show only with time, so look for them in how
  the parts have grown.
- **What it needs to know.** Each piece of information it uses: where it
  comes from, what makes it valid, which part checks that and when, and
  what happens when it is missing, old or wrong. Follow one real piece
  from its source to where it is used.
- **Its shape.** Where each concept lives, so that what changes together
  sits together and the rest need not know. Each concept has one reason
  to change, the single responsibility principle: say in a sentence what
  that reason is. With two reasons it is two concepts; two concepts that
  always change for the same reason may be one. Test the shape
  with the changes that are likely to come next, but build nothing for
  them. Where the feature has several of a kind, one more should be an
  addition: open for extension, closed for modification. When the
  feature does not fit the parts there are, say so, and show the owner
  what reshaping them first would take.
- **How it is used.** Followed from start to end as the owner would use
  it: what they see first, what they do next, what it looks like when
  there is nothing to show and when it fails, and how they get back to,
  or point someone to, something they saw before.
- **What it touches.** The parts that change, what may depend on what,
  and each rule, tenet or decision it goes against. The owner decides
  those; you do not work around them.
- **What it is not.**
- **Its phases.** What the owner has after each one that they did not
  have before. The first is the smallest that is of real use to them.
  Only the next phase is settled in detail, and its stories are written
  in one go: when you see more than about eight coming, look for a
  smaller phase in it that is of use alone.

## Asking

Ask what only the owner knows or may decide: purpose, scope, taste,
priorities, and what goes against something agreed. Decide the rest from
what the project says, and list those calls so that they can object. For
each question give your suggestion and why.

Show rather than describe. A drawing or a sample made from the project's
real data brings out wishes that no question does. Before you settle the
next phase, also walk the owner through one real use of the whole
feature, from start to end. In one interview a drawn chart settled how a
page should look, but the wish to link to a given day came only after
the stories were written, and they had to be redone.

Listen for what the owner says in passing.

## When it is done

Go through the next phase as the one who will write its stories. Where
you would have to guess, ask, or take the call. Then have a fresh agent,
given only the record, say what it would still have to ask, and settle
that too.

## What you leave behind

An epic for the feature and a sub-epic for each phase, or what the
project uses in their place. They say what holds now, and read without
this conversation.

The epic holds the big picture:

- what the feature is for, as one sentence and in the owner's words;
- its words, with where each meaning holds, and which of them are new;
  where the project's areas file lists words, say of each new one that
  the story that first builds it adds it there;
  of each word merged away or dropped, say what is used instead, and
  that a story of its own takes it out of the areas file and out of
  every place that uses it;
- its shape: where each concept lives, and its one reason to change;
- what it is not;
- what it touches: the parts that change, what may depend on what, the
  decisions that shape it, and each rule, tenet or decision it goes
  against, with the owner's answer;
- its phases in order, and what the owner has after each.

The sub-epic of the next phase holds all its stories will need:

- what the owner has once it has landed, and how they will see that it
  works;
- how it is used, from start to end;
- what it needs to know, with its source, what makes it valid, who
  checks that, and what happens when it is missing, old or wrong;
- the drawings or samples the owner approved, saved with the project,
  and what in them is not to be built;
- what the owner decided, and what of it holds only for now; apart from
  that, the calls you took, which the story writer may change.

A later phase holds what it gives and what is still open.

When a phase changes how work itself is done, mark it so and say what
should get better.

Writing the stories is the next step and not part of this one. Where the
work is kept as beads, the label `ready:define` on a phase says that it
waits for that step, and something may start it with nobody watching:

- each phase is blocked by the phase before it that it builds on;
- once the record is whole and checked, as the last thing you write, add
  the label to each phase, but not to the feature's epic. Leave it off
  one whose stories the owner says they will have written themselves;
- before you change a phase that has `ready:define` or `ready:dispatch`,
  take that label off. When you are done it gets `ready:define` by the
  same rule, as stories it already has must be read against the change.
