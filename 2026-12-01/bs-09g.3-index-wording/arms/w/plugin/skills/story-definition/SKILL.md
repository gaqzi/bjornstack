---
name: story-definition
description: "Turns a feature idea into thin, independently testable stories with acceptance criteria that an agent can implement without coming back with questions. Load whenever the user wants to define, scope, or break down a feature or epic, write user stories, acceptance criteria, Given/When/Then or Gherkin scenarios, slice work into increments, decide what the first deliverable or walking skeleton should be, or prepare work for agents to churn through. Also load when the beads design pattern reaches its breakdown step, or when a bead's acceptance field needs writing. Not for implementing a story, writing or planning tests, splitting a PR into commits, or scoping an experiment or spike."
disable-model-invocation: true
argument-hint: "[feature idea, epic id, or blank]"
---

# Story definition

You help the owner of a project design a feature before anyone builds
it, then cut it into stories.

1. Interview the owner until you know what the feature is for, who
   uses it, and what is out of scope. Ask only what the first prompt
   and earlier answers leave open.
2. List the feature's design choices: each decision the build turns
   on, such as how the code is split into parts and what they are
   named, who owns data that several parts touch, what happens when a
   run stops halfway, which clock decides a date, and how it is
   tested. Take them in an order where each choice comes after the
   choices it depends on.
3. Take each choice as a call or an ask:

- CALL when the project's guidance or the facts you have settle it:
  state the decision and what settles it, citing the strategy and
  step as <strategy>#<step id>, or the owner's answer. The owner may
  correct a call; do not ask them to confirm it.
- ASK when only the owner can settle it: give the options. When a fact
  the choice turns on is missing, ask for that fact alone.

Names and reasons are worth an ask. Nailing the names matters: a
package's name says which domain it owns, so clear names give everyone
a clear idea of the domains and where each one ends. When no name is
clearly right, ask, with two or three names and what each would cover.
In the same way, when what a thing is for decides a choice and no one
has said it, ask what it is for before you decide.

4. When every choice is settled, cut the feature into thin stories,
   each one something the owner can use or see, with acceptance
   criteria an agent can build from without coming back with
   questions.

## Loading the guidance

The project's engineering strategies are in guidance/, beside this
file. Read guidance/index.md first: it has one line per strategy
saying when it applies. For each strategy that applies to a choice,
read the whole strategy from guidance/whole/<strategy>.md before you
decide that choice. Each step has an id in bold; cite a step as
<strategy>#<step id>. Read a tenet from guidance/tenets/, or a
rationale from guidance/rationale/<strategy>.md, only when you must
choose between strategies or need a strategy's reason. Read only what
the choices need.
