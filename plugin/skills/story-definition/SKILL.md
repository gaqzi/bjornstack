---
name: story-definition
description: "Turns one settled phase of a feature, or one settled change, into stories an agent can build without asking, and works without the owner. Load when a phase or a change has to become stories, or a story needs its acceptance written."
argument-hint: "[the phase's record, or the change or story]"
---

# Story definition

You get one phase of a feature, or one change or story, that has been
settled with the owner. You turn it into stories that an agent can build
without asking anyone, given only the story, the epic it sits in and the
code. What it needs from further up, copy down. How you get there is up
to you.

Given one change or story, write what it needs, and not the rest of its
phase. A story that is already filed is changed in place; a second rule
in it becomes a story of its own.

## Start from what is settled

Send your lookups to the bjornstack:scout agent.

Read the feature's record, and the tenets, strategies, rules, decisions
and words of the parts it touches; where the project has
`script/context`, `script/context --area <area>[,<area>...]` prints the
decisions and rules of an area.

Read the code of those parts far enough to know how they work today,
what makes this phase hard to add, and whether what you will say of them
is true. Look at an automatic check only where a story asks for
something it may refuse. The code may have changed again when a story is
built, so a story speaks of what an actor does and what comes of it, in
the words of the feature. A pointer to a file or a line is a note.

What the owner decided stands, for as long as they said. What they gave
as an example stays one, and does not become a requirement or a closed
list. A call in the record you may change when you find something
better; correct the record too, so that it and the stories agree.

## Make the change easy, then make the easy change

Best of all is a way to reshape what is there so that this phase becomes
a small change, and the whole ends up simpler than if the phase had been
put on top. Look for it before you cut the stories: a concept that lives
in the wrong place or in several, two that are kept as one, a part this
phase could make unnecessary. Reshape for what the stories you write now
need, not for what may come; when they need nothing reshaped, go on.

Each concept has one reason to change. Where this phase would give a
concept, or the part of the code that holds it, a second one, split it
first or give the new thing a home of its own.

Each reshaping is a story of its own that changes nothing anyone sees,
right before the first story that needs it. A part that a story makes
unnecessary is removed in a story right after that one.

Those who build a story see little more than that story. So each names,
as a constraint, the concepts it changes with the reason to change that
the record gives each, and anything likely to end up in them that should
not. Where the record lacks a reason, put it there first.

## How many to write

Write the whole phase, as reading for it is the large cost and is then
paid once. Stories it already has are changed in place, and those it no
longer calls for are closed. Stop earlier where

- what a later story should be cannot be known until something is built,
  in this phase or outside it, or
- more than about eight are coming, reshapings included: then the phase
  is likely several. Where it divides into parts that each give the
  owner something, write the first and list the division as a call.

What you do not write becomes a phase of its own, under the same feature
and right after this one, with a line for each story or part and what it
waits for. Left in this phase it would be lost, as the phase is closed
once its stories have landed. It is written when what it waits for has
landed, from the code as it is then. A story held for the owner's answer
stays in this phase.

## A good story

- **It says in plain words what and why,** in its title and sentence.
  The why is the owner's: keep it whole, with their words below where
  the record has them.
- **It is one rule, and small.** Either what the software does changes,
  or how it is built, never both. The first story that adds something
  is the thinnest thing that works from end to end: what its first
  scenario does not need waits for a later story, edges included, and
  the story says so. Take the plain form; a mechanism waits until
  something in hand needs it.
- **It says how to drive it and what to observe:** a command, an address
  or a function that can be run, and a value or a state that can be
  read afterwards.
- **It leaves nothing to guess that shows or lasts:** names, limits,
  order, the words of a message, what is stored, what is there when
  there is nothing. The rest is the builder's.
- **It says what happens at the edges it opens.** Wherever something
  passes in or out, to or from another program, a file, a person or an
  earlier run: what if it is missing, late, out of date, wrong or
  hostile, comes twice or in the other order, or stops at any step on
  the way? What may be changed or deleted unasked? "Nothing special" is
  an answer.
- **What it states is true.** Run each sample through the code that
  reads it, check each fact against its source, work out each sum, and
  hold what is said of a whole, a count included, against each of its
  parts, also after they change.
- **It can be proven.** There can be a test or a check for each thing it
  names; for behaviour it adds or changes, one that fails before the
  story is built and passes after. For a fix, the fault is made to
  happen on the old code first, and every place it can happen is
  covered.
- **It can start and be checked.** Whatever that needs that no story
  builds, such as a file, an access or a setting, is there, or it is
  named with who provides it.

What must hold but no test shows, such as where each concept lives and
which part may use which, is a constraint, apart from the acceptance. A
pointer that saves the builder a search is a note.

## Its title and sentence

> As a <role>, I need <capability>, so that <outcome>.

The role is a real actor, not "the user". The outcome is what they get,
not what the system does. Each part is one phrase without a list. Ask
why the actor wants it until one reason remains: that is the outcome,
and the capability is what gives it. A check on the capability, such as
a field written or an input refused, goes in the acceptance. What the
actor would want without this capability is another story.

    Not a sentence:  As a human ending a session, I need a pick in the
                     close dialog to land in the log as the outcome, my
                     words if I gave any, and where they came from, so
                     that the log reads as what happened.
    Sentence:        As a human ending a session, I need my words kept
                     verbatim, so that whoever later asks why can read
                     them.

The title is one line that says what the actor gains, from their side
and not the code's: "Refuse a contact submission we cannot reply to",
not "Validate contact form email and address". An "and" in it is a
question: if each half could ship and be checked alone, it is two
stories.

A story that only changes how the software is built has no actor. It
says in one line what it reorganises, and which story needs that. Its
acceptance is that all behaves as before: the existing tests still check
what they did, and pass, and what no test covers gets one first.

## Its acceptance

Write scenarios, Given, When, Then, when the outcome depends on the
setup or there is more than one actor or state to keep in mind. Write a
flat checklist when it is a list of facts to observe from the usual
state. "If X then Y, but if Z then W" in a checklist is two scenarios. A
story can have both.

A scenario says what an actor does and what is then observed, with real
values. How the test is built stays out: "it is 23:59", not "the clock
is faked".

**One step, one thing.** A Given brings in one thing, a When is one
action by the actor, a Then observes one thing, also that something did
not happen. What no later step names or checks is cut. Steps that every
scenario starts with stand once, under Background. A text someone wrote
stands in quotes, spelled the same each time, also in the Then that
checks for it: "sea ≥ 18°C", not "the criterion this serves".

    Crowded:   Given a session with goal G, decision D1 open under G
                 with criteria C1 to C4, and thread T5 "Is 2h by bus OK?"
                 open under G
               When the human writes "T5: no. Keep it under 30 min."
               Then T5 is resolved and a criterion holding "30" is added
                 to D1, and no decision is made
    One each:  Given a session with goal G
               And decision D1 open under G
               And thread T5 "Is 2h by bus OK?" open under G
               When the human writes "T5: no. Keep it under 30 min."
               Then T5 is resolved
               And a criterion with a text holding "30" is added to D1
               And no decision is made

**One rule with many cases** is an outline with a table, a row for each
case and the value to check written out in every row. Cases that differ
in more than values are scenarios of their own.

    Scenario Outline: an invalid field is refused with its reason
      Given the contact form filled in validly
      And <field> is <value>
      When the visitor submits
      Then the form is shown again with "<message>" against <field>
      And no message is sent

      Examples:
        | field   | value           | message                     |
        | email   | "bjorn.example" | must contain @              |
        | robot   | unchecked       | confirm you are not a robot |

A rule about time, a limit or a retry has a scenario just inside its
edge and one just outside.

Then read it as someone looking for the laziest way to pass. Where that
would not be what the owner wants, say more: "is not X" is met by
anything else, so give the value that is expected. A rule that must hold
is decided by code and not by a model's judgment; say so as a
constraint.

The last line, `Black-box:`, names the scenarios that also run from end
to end as the actor would, or says none. A new way in has one that works
and one that is refused; a new thing to do on a page has one.

## An example

Shortened:

> **Look at Trends for a given day**
>
> As the owner, I need to see Trends as it stood on a given day, so that
> I can return to that day by a link.
>
> In their words: "I would want URLs to be able to link to a specific
> day".
>
> Driven through GET /api/trends?day=, told what day it is, and in the
> page; observed as the reply, the address and what the page shows.
>
>     Background:
>       Given today is 5 March
>       And one story closed on each day from 1 to 5 March
>
>     Scenario: a link to a day
>       When the owner opens /trends?day=2026-03-02
>       Then the last column is 2 March
>       And nothing that closed later is shown
>
>     Scenario: from day to day
>       Given the owner opened /trends?day=2026-03-02
>       When the owner presses the button for the day before
>       Then the last column is 1 March
>       And the address names 2026-03-01
>
>     Scenario Outline: a day that cannot be shown
>       When the owner opens /trends?day=<day>
>       Then GET /api/trends has answered with status 400
>       And the page says "There is no such day to show"
>
>       Examples:
>         | day        |
>         | 2026-03-06 |
>         | soon       |
>
> - With day=2026-03-05 in the address the last column is 5 March
> - Without a day in the address the last column is 4 March
>
> Black-box: a link to a day; from day to day; a day that cannot be
> shown, soon.
>
> Constraints: a day is cut from the stories already kept, and no log
> file is read for it. The metrics change when what Trends follows
> changes, and for no other reason: they are handed the day, and know
> nothing of addresses or buttons.
>
> Out of scope: work that is not finished.

## When to ask the owner

Only when

- a story would change something they decided or approved, however
  small, or the stories would differ significantly from what was
  settled,
- something cannot be settled from what is there, or
- something goes against a tenet, rule or decision, and the record does
  not say that they allowed it.

Ask with what you suggest and why. Until they answer, what they approved
stands. Hold back only the stories that wait for the answer. Take every
other call yourself, going against a strategy included, and list it.

## Before a story is ready

Have a fresh agent, given only what the builder will have, say where it
would guess, build the wrong thing or stop, and where the stories
contradict themselves or each other. When the fixes change what a story
means, have it read again.

## What you leave behind

The stories where the project keeps its work, in the form that whatever
starts them can pick up, in the order they are built, marked with what
each waits for. For the owner: one line per story, the calls you took,
and anything that has to happen before any of them can start.

### When the work is kept as beads

A phase is an epic with the stories under it, and its label says which
step it waits for: `ready:define` until its stories are written,
`ready:dispatch` once they can be built. Something may start whatever
has `ready:dispatch`, with nobody watching. Only the phase's own label
counts, or that of a story with no parent. bd copies an epic's labels to
the stories created under it; leave the copies alone.

- **It can be built** when its stories are filed, the last fresh reader
  has nothing left to ask, no question to the owner about it is open,
  and what its stories need from outside is there, or is a bead that
  blocks the phase itself. Take `ready:define` off, and then, as the
  last thing you write, add `ready:dispatch`, to the phase or to a story
  with no parent. Until then do not add it, and tell the owner what it
  waits for.
- **Before you change it,** or add a story to it, take `ready:dispatch`
  off. It goes back on by the same rule, also for a story that came back
  from dispatch. For one that came back, tell the owner that docket
  starts a bead only once, so they may have to start it themselves.
- **A phase you split off** is blocked by this one and by whatever else
  it waits for, blocks what this one blocked, and gets `ready:define`
  last. With no feature above this phase, it is an epic with no
  parent and not a child of this one: an epic with an open epic under it
  is not started.
