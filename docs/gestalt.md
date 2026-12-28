# bjornstack

bjornstack holds how I want software designed and built. What must hold,
a machine checks. The rest is there to look up: well thought-out
references an agent finds when it has a choice to make, so that it avoids
the common pitfalls and works out the design for itself.

## Outcomes

- An agent about to design something, from a feature down to one unit
  test, asks for what applies and gets a short list of preferred
  references and constraints.
- A codebase that uses bjornstack has limits that hold on their own:
  formatting, lint, structure, size, tests.
- I can see whether a design gets better or worse over time, and what to
  read to improve it.
- The next change is as cheap as the last one, because most of the code
  does not have to change for it.

## What matters, in order

1. **A machine checks it, or it is advice.** Advice may be weighed and
   set aside. A limit may not.
2. **Little, and when it is needed.** An agent finds what it needs for
   this choice; nothing is loaded in advance.
3. **What is not used goes.** A reference stays while it is found and
   changes choices.
4. **It works in any project, whatever runs the work.**

## What it holds

One set of preferences, used in two ways:

| Way | What | How it is used |
|---|---|---|
| Checked | Guards, formatters, linters, size and structure checks, the test runner | They run, and refuse |
| Looked up | Tenets (what matters and why), strategies (a known good way) | An agent searches, reads and decides |

And what tells whether they work:

- **Measures of the code:** its size, its connections, what changes
  together, and how that moves over time, read against the app's own
  gestalt.
- **Use of the references:** what was searched for, what was found, and
  what decided a choice. Found often and never used: fold it in or
  rewrite it. Searched for and not found: something is missing.

## What it does not hold

Managing work in progress.

## Where it is going

- One search over all tenets and strategies, down to the single step.
- Fewer step lists for agents: they look up the constraints and derive
  the steps.

## Bets, and what would prove them wrong

- **Agents look things up when they need them.** Wrong if they seldom do,
  or choose no better than agents given nothing.
- **Guards and a shared design are enough without step lists.** Wrong if
  the lean setup breaks more, or the second bead of a pair costs more.
- **An agent shown how it did against others gives better ideas for
  improvement.** Wrong if its ideas, once tried, move the numbers no more
  than those of an agent that was not shown.
- **Rewarding good concepts, and packages that change together, gives
  stable and more intuitive designs, not a big ball of mud.** Wrong if
  changes go on opening as many existing modules as before.
