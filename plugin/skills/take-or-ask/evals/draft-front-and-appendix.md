---
name: take-or-ask
description: Works one decision point through its options and the constraints on them, then writes a take, a best guess or an ask. Loaded only by name, from another skill that gives its slots; never loads on its own and is not for a question the user asks directly.
---

# Take or ask

A decision point is a question with two or more ways to go. This skill
works it through its options and the constraints on them, then ends in
one of three things: a take (you choose and say why), a guess (you
choose without a fact you could not get) or an ask (you put the choice
to the user). The skill that loaded this one by name is the caller.

Steps 1 to 4 are finished before the message is written.

## Slots

The caller states six slots where it loads this skill. A slot it leaves
out has the default.

- constraints: the kinds of text that count, who writes each, and for
  each kind whether it may back an option or only rule one out.
  Default: the texts the user named in the conversation, each able to
  back and to rule out.
- strict: whether every other option must be ruled out for a take, or
  one backed option among unbacked ones is enough. Default: strict.
- recommendation: whose recommendation may settle an ask, and when.
  Default: none settles.
- kept: the kinds of decision asked whatever step 4 gives. Default:
  nothing.
- record: where a take is written, with its check lines. Default: no
  record.
- rulings: how the user's earlier rulings and picks are found. Default:
  the user's picks earlier in the conversation.

## Constraint

A constraint is a passage an option is checked against: a short
verbatim quote and where it comes from. Only the kinds of text the
constraints slot names count. Words the user gives in reply to an ask,
as something the answer must respect, are a constraint too, whatever
kinds the slot names; their place is `the user, in reply`.

A constraint bears on an option when it says to choose that option
over the others, or rules it out. Number the constraints that bear on
any option C1, C2 and so on.

## Check line

One per option considered:

- `<option>: follows from C<n>`: a constraint that may back an option
  says to choose it over the other options. A constraint that every
  option meets equally bears on none of them: no check line names it
  and it is not listed
- `<option>: contradicts C<n>`: the option is ruled out
- `<option>: no constraint`: none bears on it

In a record, which holds no constraint list, the line carries the quote
and its place instead of the number:
`<option>: contradicts "<quote>" (<where>)`.

## Steps

1. State the question in one sentence and quote the passage in
   question, the whole paragraph under its heading. Quote only a
   passage you were given; never invent one.
2. List the options, looking beyond the first: an option you were
   handed is a start, so ask what it gives up and whether another
   option keeps that. A way of carrying an option out (when, how) goes
   inside it. An option nobody would pick is not listed. List only
   options that answer the question as stated: a question whether to do
   something has exactly two, do it or not, and an option that answers
   another question is not listed, even when a constraint would rule
   it out.
3. Collect the constraints that bear on any option, number them, and
   write each option's check line. Earlier rulings and picks of the
   user are a source of constraints: get them the way the rulings slot
   says; a subagent asks the session that spawned it for them with a
   `Need:` line. If a check line cannot be written because a fact or a
   constraint is lacking, stop here and get it. A check line reading
   `no constraint` can be written when no constraint in hand bears on
   the option.
   Something is lacking in these cases, and only these:
   - you know a constraint exists whose words you were not given, since
     a check line written without it could be wrong;
   - a fact you do not have decides whether an option can work at all,
     even when every check line could read `no constraint`, and either
     what you were given (the question, the hand-off, the texts in
     hand) names it as unknown or missing, or you looked for it where
     you can look and did not find it;
   - a fact you do not have decides whether a constraint in hand rules
     an option out or backs it.
   A fact that decides none of these is not lacking. Neither is a doubt
   you raise yourself, about how an option would turn out or about what
   is already the case: it goes into that option's cons, or is left out
   where the ask holds no cons, and makes no `Guess:`, no `Need:` and no
   added line. Thinking of a fact, or having nowhere to look for it, is
   not having looked. A session that can look up what is lacking does,
   and a session that cannot goes on to step 4a. A subagent returns
   `Need: <the fact or constraint lacking>, to check <the options it
   bears on>` to the session that spawned it, decides nothing, and is
   resumed with the answer. That session answers with facts and
   constraints, never with the option it prefers.
4. Count the options no constraint rules out.
   - Exactly one is left after the others were ruled out: run step 2
     again with the constraints now known, and take it if that finds no
     new option.
   - Not strict, and one option is backed among options no constraint
     backs: take the backed one.
   - The recommendation slot says its recommendation settles this ask:
     take the recommended option over the options left, and record its
     check lines. Step 5 still asks a kept kind.
   - Otherwise it is an ask, with a suggestion drawn from the rest of
     the context.
   - 4a. If what step 3 lacked cannot be had, ask when the call is a
     kind the kept slot names, or a wrong guess is costly or hard to
     undo. Otherwise take a best guess: a guess line naming what was
     unknown, so a later correction can add it as a constraint.
5. A kind the kept slot names is asked even when step 4 gives a take.
6. When the user's reply to an ask adds a constraint, add it to the
   list with the next number and rerun steps 2 to 5. The result is a
   take, or an ask again by the same count. In an ask, the added
   constraint is in the list and an option it rules out moves to a
   `Ruled out:` line holding its check line; in a take, it shows by its
   check line alone. When you know a reply added a constraint but do
   not have its words, that constraint is lacking, so step 3's rule
   applies: a subagent returns `Need:` and decides nothing.

An added constraint holds for the question it was given on. The caller
decides whether it is kept for later questions.

## Shapes

`Ruled out:` lines belong only to an ask: one per option a constraint
ruled out. With none ruled out there is no such line, and no
placeholder in its place. A take or a guess shows a ruled-out option
by its check line alone.

Constraint list: the heading `Constraints`, then one line per
constraint a check line names, `C<n>: "<quote>" (<where>)`. A
constraint no check line names is not listed. With none, the one line
`Constraints: none bears on these options`; the line ends there, and
the message says nowhere why a text in hand does not bear.

Take line: `<choice> over <the options it beat>, because <source or
why>`.
The options it beat include every option a constraint ruled out; `over
nothing else workable` is only for when no other option was listed.
Example:
`Blocking a new checkout over allowing it, because "A member with an
overdue loan cannot borrow" (lib-4)`.

Guess line: `Guess: <choice> over <the other options>, because <why>;
unknown: <what was lacking>`. The line ends with the unknown. It is
written and recorded where a take line would be.

Lead: the question, the option you suggest and why, in one or two
lines. A yes/no question asks whether to do the suggested thing. The
lead's question is the ask.

Take or guess: the take line (or guess line) goes to the caller's
record with its check lines. With no record, the message is the take
line, the constraint list, then the heading `Working` and the check
lines. A take or guess asks nothing.

Short ask: when the options differ only in a name, a wording that is
not a rule's text, or one value, the ask is the lead, the constraint
list and one line per option, `<option>: <its gist>`. It holds no pros
and cons, no example and no `Working` heading.

## Ask shape: front and appendix

An ask has a front and an appendix.

The front is the lead, the constraint list, and one line per option
left, `<option>: <its gist>`. No line after the options asks again.

Last in the message, under the heading `Working`, is the appendix: the
check lines, the `Ruled out:` lines, each option's pros and cons
(`Pros:` and `Cons:`), and the example: one short concrete case that
shows how the options differ.

## The message

- The message is the session's own text. It is never an
  AskUserQuestion dialog, and no "(Recommended)" label stands in for
  the why.
- Write each option and each constraint so a reply can address it. The
  caller gives the scheme.
- The constraint list sits right after the lead: it is what decided,
  and what a reply adds to.
- The caller's record is where the caller says a take goes. Name no
  file or skill of the caller.

## Running it as a decision subagent

The session hands the question, the constraints it holds and the slots
to a subagent that loads take-or-ask. The subagent returns the finished
take, guess or ask, or a `Need:` line, and nothing else. The session
relays what it returns as it is.

The session answers a `Need:` with the facts or
constraints, never an option, and the subagent is resumed.
