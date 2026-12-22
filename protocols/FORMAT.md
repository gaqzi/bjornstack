# How to Write Protocols

Protocols are the WHAT layer: the short list of steps one agent role
follows, in one language or in any. A protocol is compiled, for now by
hand, from the tenets, the strategies and, for a protocol of one
language, the language file, such as `languages/go.md`. It states no
rule of its own: each step applies one rule and cites it, so an agent
opens the rule only when a step is unclear.

A protocol that is not for one language is language-neutral, such as
`generic-red`, which covers each language with no protocol of its own
for the role. Its steps name no language and no tool of one, such as a
test framework, and cite only strategies and tenets.

## Format

A protocol is a plugin skill at `plugin/skills/<name>/SKILL.md`. A Go
protocol's name is `go-<role>`; a language-neutral one's does not start
with `go-`, since `script/protocol-coverage` reads each `go-*` skill as
a Go protocol.

How an agent loads its protocol:

- The test-writer has one protocol for Go and one for other languages.
  It loads the one it needs with the Skill tool once it has read its
  brief, by the language of the test file it writes. The list in
  `plugin/agents/test-writer.md` says which; a protocol for one more
  language adds a line there, before the last.
- The green and reviewer-quality agents each have one protocol and load
  it through their `skills:` frontmatter.

```
---
name: <name>
description: [The role's task, as an instruction.] Load only in the [role] agent.
---

## When [the situation the steps below apply to]

1. [One action.] (go.md <id>)
2. [One action.] (<strategy-stem>#<id>)

## When [another situation]

1. [One action.] (<strategy-stem> step N)

## Guard list

- go.md <id>

## Not a step

- go.md <id>: [why the role takes no step for it]
```

### Limits

- The file is at most 100 lines, frontmatter included.
- A step is at most 3 lines of at most 80 characters.
- Both limits (100 lines per file, 80 characters per line) are starting
  guesses to keep protocols focused, to be reviewed after the first
  real project (bs-rfcd).
- The description names the one role that loads the protocol, to ask
  other sessions not to load it; nothing enforces this. Leave out
  `disable-model-invocation: true`: neither an agent's `skills:`
  frontmatter nor the Skill tool loads a skill that sets it.

### Task sections

Each section covers one task of the role. Its heading is the trigger
that says when the section applies: `## When <the situation>`. An
agent reads the headings to find the steps for the change in front of
it. Steps are numbered from 1 in each section. The two closing lists
keep their own headings.

### Citations

Each step ends with exactly one rule citation, in one of these forms:

- `(go.md <id>)`: a rule in `languages/go.md`, such as
  `(go.md test-pkg)`.
- `(<strategy-stem>#<id>)`: a strategy step by its id, such as
  `(testing#push-tests-down)`.
- `(<tenet-stem>#<id>)`: a tenet's violation by its id, such as
  `(design-for-replay#act-only-after-stored)`. Use it only where no
  strategy step states the rule.
- `(<strategy-stem> step N)`: a strategy step by its number. Use it
  only for a step with no id yet: numbers move when steps are added.

When one action falls under two rules, cite the rule that decides
it; a rule that asks for a separate action gets its own step.

### Closing lists

- **Guard list**: the rule ids checked by a guard that already runs.
  No step repeats them, since the guard already rejects the violation.
  A rule whose guard does not run yet is not on this list: it is a
  step, or it goes under Not a step.
- **Not a step**: the language file's rule ids that no protocol takes
  a step for, one per line, each with its reason. List each id in one
  protocol only: `script/protocol-coverage` fails a rule that no
  protocol cites or lists, and one that two protocols cite or list.
  A language-neutral protocol has no language file, so its list holds
  `- none`.

Both lists are required; an empty one holds the line `- none`. Both
use the citation forms without the parentheses.

## Example

```
---
name: go-red
description: Write failing Go tests. Load only in the test-writer agent.
---
## When the story has no test yet
1. Write one black-box test that enters through the public interface
   and fails (testing#start-from-walking-skeleton).
2. Put it in its own package, one file per feature (go.md bb-package).
## When the story's logic is a calculation
1. Test it with a unit test (testing#layer-by-what-you-verify).
## Guard list
- none
## Not a step
- go.md go-conventions: standard Go, which every role already follows
```
