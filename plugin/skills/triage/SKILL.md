---
name: triage
description: "Sorts the bugs and small changes that wait in a project: drops what is already fixed, finds shared causes, and groups what is best built together. Load when the owner wants to triage or group open bugs, or asks which of them to take first. Not for writing the stories (story-definition), a new feature (feature-design), or one bug the owner wants fixed now."
argument-hint: "[beads or an area to look at; none for all that wait]"
---

# Triage

The owner has a pile of bugs and small changes. You find out which of
them belong together, so that a builder reads the same code once and a
shared cause is fixed once, and the rest are not held up. How you get
there is up to you.

## What to look at

The open bugs in the project's tracker, and the small changes that wait
and whose scope is settled. Leave out ideas, what someone is building,
what sits under an open epic, and what is labelled `feedback`, which is
reviewed in another way. You may propose to add a bug to a group that is
there.

Also read the bugs of the same kind that were fixed lately, with what
fixed them. A kind that keeps coming back has a cause that no fix has
taken away, and the open bugs alone do not show it.

## What to find out

Send your lookups to the bjornstack:scout agent.

- **Is it still there?** The code may have changed since it was written
  down. Say what fixed it, or what is left.
- **Is it one bug?** Two that say the same are one. One that holds
  several is split when a part would hold the others up; the first keeps
  every part that no new one takes.
- **What is behind it?** Read the code; a title says where it was seen,
  not why. Say what is shown by a log, a fix or a run, and what you
  infer.
- **Why was it possible?** Look for a rule, a check or a shared helper
  that would have stopped the whole kind, and prefer what makes the wrong
  way impossible, or refused, over a rule to remember.

## What goes together

Take the first that fits:

1. An urgent one, P0 or P1 where the project has priorities, stands
   alone, and so does whatever it waits for. When it shares its cause with
   others, it takes the cause away, and their group waits for it.
2. Those with the same cause are a group. What takes the cause away is
   its first story, and the others hold only what is then left.
3. Those in the same code are a group, when whoever builds one has to
   read what the others need.
4. The rest stand alone.

A group has about eight stories at most. Divide a larger one, and have
the others wait for the group that takes the cause away. Being of the
same kind, or found on the same day, is no reason to group. A link
between two bugs says that one cannot be built before the other, not
that one is better first.

## Show it before you change it

Put it to the owner, in the way the project has for asking them. For
each group say what they get, its cause with how sure you are, its bugs
in order, and what is new in it. Then list what stands alone, with the
urgent ones first, and what you would close, each with why. Change
nothing before they have answered, and then only what they agreed to.

## What you leave behind

When the work is kept as beads:

- A group is an epic with no parent, and its bugs are moved under it. Its
  text gives the goal, the cause with what shows it, what is still to be
  written or checked, and whether its stories stand alone, so that one
  that gets stuck need not hold the rest.
- A new story in it holds a line on what it is for. Writing it out is
  story-definition's.
- The epic gets the label `ready:define`, last. Never add
  `ready:dispatch`: something may start what has it, with nobody
  watching. bd copies labels to what is created under an epic; leave the
  copies alone.
- Before you change or move a bug, take `ready:dispatch` off it, so that
  nothing starts it meanwhile. Before you add one to a group that is
  there, take it off the group's epic, and give that `ready:define`.
- One that stands alone has no parent, also when its epic is closed. It
  keeps its labels if you did not change it; taking it out from under an
  epic is a change. If you did, or if it has yet to be written out, it
  gets `ready:define`, in place of `triage` if it has that.
- What is closed says what fixed it, or which bug holds it now.

Look again at whether a bug, or the group it would join, is being built
right before you move it, and leave it when it is. Tell the owner what
moved, and what now waits for its stories.
