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

The project's engineering strategies are in guidance/whole/, beside
this file. Each serves a tenet, named after it below. Two tenets are
written out in guidance/tenets/. Before your first question, read
every strategy and both tenet files whole:

- guidance/whole/boundary-communication.md (TENET: No Shared Fate)
- guidance/whole/compliance-test-suites.md (TENET: No Shared Fate)
- guidance/whole/domain-first-packaging.md (TENET: Structure Is Intent)
- guidance/whole/earned-abstraction.md (TENET: Earned Abstraction)
- guidance/whole/failure-identity.md (TENET: Fail Early and Loud)
- guidance/whole/flag-your-changes.md (TENET: Many More Much Smaller Steps)
- guidance/whole/grow-dont-break.md (TENET: No Shared Fate)
- guidance/whole/intentionally-public.md (TENET: Structure Is Intent)
- guidance/whole/isolated-test-execution.md (TENET: No Shared Fate)
- guidance/whole/parameterized-test-structure.md (TENET: Highlight the Difference)
- guidance/whole/public-api-surface-testing.md (TENET: Be Your Name)
- guidance/whole/recorded-old-forms.md (TENET: Consistent Beats Correct)
- guidance/whole/say-it-once.md (TENET: Be Your Name)
- guidance/whole/scrub-on-entry.md (TENET: Fail Early and Loud)
- guidance/whole/test-data-builders.md (TENET: Highlight the Difference)
- guidance/whole/testing.md (TENET: Don't Fly Blind)
- guidance/whole/testing__black-box-integration.md (TENET: Don't Fly Blind)
- guidance/whole/testing__contract.md (TENET: No Shared Fate)
- guidance/whole/testing__outside-in-loop.md (TENET: Many More Much Smaller Steps)
- guidance/whole/testing__unit.md (TENET: Compute or Coordinate)
- guidance/whole/testing__web-ui.md (TENET: Don't Fly Blind)
- guidance/whole/thin-vertical-slice.md (TENET: Many More Much Smaller Steps)
- guidance/whole/tidy-or-change.md (TENET: Many More Much Smaller Steps)
- guidance/whole/time-in-tests.md (TENET: Compute or Coordinate)
- guidance/whole/utc-computation.md (TENET: Consistent Beats Correct)
- guidance/whole/whole-object-assertion.md (TENET: Fail Early and Loud)
- guidance/tenets/design-for-replay.md: Design for Replay
- guidance/tenets/compute-or-coordinate.md: Compute or Coordinate

Each step has an id in bold; cite a step as <strategy>#<step id>, the
strategy being its file name without .md. Read a rationale from
guidance/rationale/<strategy>.md only when you must choose between
strategies or need a strategy's reason.
