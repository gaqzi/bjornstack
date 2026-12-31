# bjornstack Workflow

How to work with the four-layer system: creating tenets, strategies,
protocols, and guards, and how the editor skills connect them.

## The four layers

```
Tenet        → WHY     "Tests must not contain conditional logic"
Strategy     → HOW     Data-Driven Test Cases (the abstract technique)
Protocol     → WHAT    Go design protocol: table-driven tests with t.Run subtests
Guard        → CHECK   testnoifs linter: rejects if in test bodies
```

Each layer has a different purpose:

- **Tenets** (WHY) — High-level, language-agnostic constraints. One
  sentence, optional Good and Bad cases, violations, a why. They
  encode *why* something matters.
- **Strategies** (HOW) — Abstract, language-agnostic techniques. Numbered
  steps, observable outcomes, misapplications. They bridge a tenet
  to actionable technique without referencing any language.
- **Protocols** (WHAT) — Stage-based workflows that compose tenets and
  strategies into step-by-step decision trees for design, implementation,
  and review. Generated from the layers above plus language configuration.
  Deviate at your own risk.
- **Guards** (CHECK) — Mechanical checks with zero judgment. Linter rules,
  CI gates. They reject, they don't advise.

Not everything moves through all four layers. Some tenets stay
tenets because they require judgment. Some protocol steps never become
guards because the check can't be mechanized.

## Design theory: procedures, boundaries and examples

The system is built on a guiding theory we're testing: state the
constraint or procedure first, mark its boundary with what's wrong, and
illustrate it with cases that teach a property rather than a shape to
copy.

**Four components work together:**

- **Constraints and procedures** — the core. A tenet states one
  constraint; a strategy step states a procedure, a way to find the
  cases rather than a list of them. Readers treat a list of examples as
  the complete set, so examples never stand in for the procedure.
- **Good and Bad cases** — the illustration. A tenet or a strategy step
  may carry them. A Good case names the property that makes it good and
  shows it in two contrasting forms, so the reader learns the property,
  not one way to reach it. Bad cases show the other side of the line.
- **Violations / misapplications** — the boundary. Tenets list failure
  modes (VIOLATIONS) and strategies list misuse patterns
  (MISAPPLICATIONS). Each must be a distinct failure mode. When a failure
  mode benefits from concrete instances, sub-bullets under an `Examples:`
  label make it recognizable without being exhaustive.
- **WHY mechanism** — the generalization. Encodes the causal reasoning so
  agents can apply the tenet to situations no case anticipated. Cases
  calibrate the boundary; WHY generalizes beyond it.

Strategy steps and protocol decision trees prescribe the technique, not
the artifact. An agent following "identify variations, extract to data,
write one body, iterate" will arrive at different implementations
depending on language and context. An agent that finds a novel approach
violating no tenets is free to take it.

**Why Good cases name a property, in two forms.** When blind readers
applied tenets and strategies to concrete cases, a Good case that named
a single form narrowed them: they took that form as the only valid
answer and doubted other valid ones. A Good case that named the property
and showed two contrasting forms never ruled out a valid answer, and
readers decided as many cases or more. Readers often copy a Good form
outright, so two forms that differ keep the copy within the property.
On tenets, readers given only violations guessed more often: a list of
what's wrong doesn't say that a nearby choice is fine. On strategies,
the procedure carried most of the weight and cases changed little. The
samples were small; the evaluation is recorded in bead bs-b39.

**Why "misapplications" in strategies, not "violations"?** You *violate* a
tenet — you broke a constraint. You *misapply* a strategy — you used a
technique badly or in the wrong context. The terms reflect the different
relationship: tenets are laws, strategies are tools. The format is
consistent (both use bulleted lists); the naming is deliberately different.

This is a theory, not proven truth. Protocols haven't been generated yet —
strategy steps and outcomes currently carry the technique. If
we discover the theory doesn't hold, the format evolves.

## How protocols work

Protocols are **generated artifacts**, compiled from tenets, strategies,
and language configuration. They are not hand-maintained documents. When an
input changes — a strategy is refined, a tenet is added, a language
config is updated — the protocols are regenerated.

This matters for scale. With 9 tenets, 18 strategies, and multiple
target languages, hand-maintaining per-strategy documents per language
creates a combinatorial maintenance burden. Generated protocols keep the
intellectual work in the input layers (tenets and strategies) where it
belongs.

### Three stage protocols

Protocols are organized by **workflow stage**, not by strategy. Instead of
a separate document for each strategy in each language, protocols compose
multiple strategies into a coherent workflow for each stage of development:

- **Design protocol** — Collaborative discovery. The agent facilitates, asks
  questions, and applies tenets in sequence to identify domains, classify
  components, name concepts, and plan increments. Strategies provide
  acceptance criteria for the design, not execution steps.
- **Implementation protocol** — Execution against a design. The agent follows
  the agreed design, writes code, and applies strategies as concrete steps.
  Language configuration provides tooling preferences.
- **Review protocol** — Evaluation against criteria. The agent checks work
  against strategy outcomes and identifies guard candidates.

Each stage has distinct **agent behavior expectations**:

| Stage          | Agent behavior     | Content loaded                            |
|----------------|--------------------|-------------------------------------------|
| Design         | Facilitate, ask    | Tenets (as questions), strategy rationale |
| Implementation | Execute, follow    | Strategy steps, language config           |
| Review         | Evaluate, check    | Strategy outcomes, guard candidates       |

### Coordinator and subagent pattern

Protocols use a **coordinator + subagent** architecture:

- The **coordinator** (the agent the human interacts with) holds the
  protocol — the ordering, the questions to ask, the decision tree. It does
  not load tenet or strategy content directly. Its job is orchestration
  and synthesis.
- **Subagents** are spawned for deep analysis. Each subagent is loaded with
  a specific tenet and its relevant strategies, focused on one analytical
  task. Results flow back to the coordinator for synthesis and presentation
  to the human.

Why this separation:

- **Mode enforcement is structural.** The coordinator can't drift into
  delivery mode because it doesn't have detailed content loaded — its job is
  to direct, not to produce.
- **Context stays clean.** The human-facing conversation isn't polluted with
  thousands of tokens of tenet and strategy text. The coordinator
  presents synthesized findings.
- **Each subagent gets focused context.** A subagent loaded with one
  tenet and two strategies has ideal conditions for deep analysis.

The delegation pattern varies by stage:

- **Design**: Mostly sequential — each tenet's output feeds the next.
  The coordinator facilitates discussion between each subagent's analysis.
- **Implementation**: More parallel — multiple strategies can be applied to
  independent parts of the codebase simultaneously.
- **Review**: Heavily parallel — multiple tenets can be evaluated against
  the code at the same time, with results aggregated into a single review.

### Tenet ordering in design

Tenets have a natural dependency sequence for design work. Each
tenet's output feeds the next:

1. **Structure Is Intent** — identify domains from what the system does
2. **Compute or Coordinate** — classify each piece as logic or wiring
3. **Be Your Name** — name everything so qualified names communicate behavior
4. **Many More Much Smaller Steps** — slice into smallest coherent increments
5. **Fail Early and Loud** — design error paths as first-class concerns

The design protocol applies tenets in this order. Not all tenets
appear in every design — the protocol includes decision points for which
tenets are relevant to the current task.

### "Ask before proposing" in design

Design mode uses a specific technique: **extract the user's mental model
before building your own.** The person who described the requirements already
has a mental model. Extracting it ("what domains do you see here?") is
faster and more accurate than building one from scratch and iterating on the
delta. This is built into the design protocol as step 1 — before any
tenet is applied, the coordinator asks the user what they see.

### Strategies as reference material

Strategies serve two roles:

1. **Generation input** — consumed when generating protocols. The generation
   process reads strategies to produce the concrete protocol steps.
2. **Runtime reference** — available when the generated protocol isn't clear
   enough for a specific situation. An implementer can request the full
   strategy ("can I see the full Compute or Coordinate strategy?") or the
   strategy rationale to resolve ambiguity. This should be rare — if it
   happens frequently, it signals the protocol needs improvement.

Strategies are not loaded by default during execution. They are pulled in
on demand, either by the protocol when disambiguation is needed, or by the
human when they want to understand the reasoning behind a protocol step.

### Language configuration

Each target language has a configuration that captures tooling preferences
and ecosystem conventions. This configuration is an input to protocol
generation — the same strategy produces different protocol steps depending
on the language config.

Language config captures two types of information:

- **Design patterns** — how the language's type system, module system, and
  idioms map to abstract concepts (e.g., Go interfaces for contracts,
  Python protocols for structural typing).
- **Tooling preferences** — specific libraries and conventions
  (e.g., testify for assertions in Go, table-driven test style, t.Helper()
  for test helpers).

Each language's configuration lives in `languages/<lang>.md`, built
from the source tables in `languages/<lang>/decisions/`.

### Validation

Generated protocols need test cases: known-good inputs (spec + tenets +
strategies) paired with known-good designs and implementations. These detect
regressions when inputs change. Not needed for the initial prototype but
critical as the system grows.

## File organization

```
tenets/
  FORMAT.md                          # How to write tenets
  <tenet-name>.md                    # Individual tenet files

strategies/
  FORMAT.md                          # How to write strategies
  <strategy-name>.md                 # Individual strategy files

languages/
  <lang>.md                          # Language configuration, e.g. go.md
  <lang>/decisions/                  # Source tables the configuration is built from

guards/
  <lang>/                            # e.g. go/, typescript/
    <guard-name>.md                  # Guard design documents

script/
  audit-tenets                       # Scans for gaps (planned)
```

Filenames use kebab-case: `no-conditional-test-logic.md`,
`data-driven-test-cases.md`.

## Project records

A project that uses the method keeps the method's records about it in
one `.bjornstack/` directory at the project root, so it is clear they
belong to this way of working. It holds six files. Two are written by
`/bjornstack:project-setup`, and the other four are each created when
their first entry is needed:

- `.bjornstack/project-areas.json`: the areas the project's work is
  about, for each the other areas it loads, its rules files and its
  directories. Every bead and decision carries an `area:<name>` label,
  and `script/context` and `script/decisions` read the file.
- `.bjornstack/project-setup.json`: which release of the project-setup
  convention the project is on, and a hash of each thing that release
  shipped. Only its installer writes it.
- `.bjornstack/conventions.md`: the project's standing choices where
  it departs from the method or fills in what the method leaves open,
  such as a package kept on an old library version, the contract and
  end-to-end test layers it adopts, or how many records a rejection
  reports. Each entry says what the project does, why, and what would
  trigger a move. Recorded Old Forms step 3 reviews it.
- `.bjornstack/patterns.md`: the project's pattern families, their
  names, and why the members are kept separate. A family with fewer
  than three cases is an abstraction deferred on purpose. Earned
  Abstraction reads and updates it.
- `.bjornstack/checks.toml`: the files a shared check of `bs-fmt`
  leaves alone, because they are rightly different. `bs-fmt` reads it.
  Each entry has a `path` from the repository's root, the `checks` that
  skip it (`markdown`, `size` or both) and `why`:

  ```toml
  [[exempt]]
  path = "testdata/recorded/**"
  checks = ["markdown", "size"]
  why = "recorded output, compared byte for byte"
  ```

  In `path`, `*` matches within one folder and `**` across any number
  of folders, none included; every other character stands for itself.
  An entry that lacks one of the three, an unknown key or check, or a
  file that is not TOML stops the run with exit 2 before any file
  changes.

  A generated file needs no entry for `size`: the size check already
  leaves it alone when it bears one of two marks or is a known lock
  file. The marks are a line, among the first five, that after any
  characters that are neither letters nor digits starts with
  `Generated by`, or starts with `Code generated` and holds
  `DO NOT EDIT` later on the same line, with upper and lower case told
  apart. The known lock files, in any folder, are `Cargo.lock`,
  `Gemfile.lock`, `Pipfile.lock`, `bun.lock`, `composer.lock`,
  `flake.lock`, `go.sum`, `npm-shrinkwrap.json`, `package-lock.json`,
  `pnpm-lock.yaml`, `poetry.lock`, `uv.lock` and `yarn.lock`. The
  markdown check still formats a generated file that is not listed.
- `.bjornstack/test-limits.toml`: how long each suite of `script/test`
  may take. `bs-test` reads it. Each table is named for a suite and has
  `warn` and `fail`, in seconds:

  ```toml
  [go]
  warn = 20
  fail = 35
  ```

  A limit is a number above 0, and `warn` is not above `fail`. Another
  key, an entry that is not a table, or a file that is not TOML stops the
  run with exit 2 before anything runs. A suite without both limits gets
  30 and 45, and every run prints an `Error:` line for it, as it does for
  an entry that names no suite; neither fails the run.

## Supported languages

| Language   | Status      |
|------------|-------------|
| Go         | In progress |

Tenets and strategies are shared across all languages. Protocols and
guards are language-specific.

### Adding a new language

1. Write the language configuration in `languages/<lang>.md`.
2. Generate protocols for the language using the protocol generation skill.
3. Review the generated protocols for language-specific accuracy.
4. Add the language to the table above and in `README.md`.
5. Run the audit script to check for gaps.

## The editor skills

Three editor skills handle the authoring layers. Each is a separate Claude
Code skill that can be invoked independently.

| Skill              | Layer      | Invocation         |
|--------------------|------------|--------------------|
| tenet-editor       | Tenets     | `/tenet-editor`    |
| strategy-editor    | Strategies | `/strategy-editor` |
| guard-designer     | Guards     | `/guard-designer`  |

A fourth skill generates protocols from the authored content. This skill is
planned but not yet built.

### Separate skills, optional handoff

The editors are **not** a wizard or pipeline. They can each be invoked
independently. After completing work in one layer, the skill **offers** to hand
off to the next layer. The user can accept, decline, or note it for later.

Why separate:

- **Single responsibility.** Each skill does one thing well. The quality
  checks, format rules, and mental model are different per layer.
- **Batch workflows.** You might define five tenets in a session, then
  come back for strategies later. A mandatory pipeline blocks that.
- **Quality.** Creating a good tenet demands focus. Forcing an immediate
  pivot to strategy mode risks half-baked strategies.

### How work flows between skills

#### tenet-editor → strategy-editor

**When:** After creating or reviewing a tenet, if the tenet needs a
non-obvious technique to follow.

**Signals:**

- The tenet says "don't do X" and the natural response is "so what do I do
  instead?" — the answer is a strategy.
- The layer check caught a strategy disguised as a tenet. After extracting
  the real tenet, the technique becomes a strategy.

**Offer:** *"This tenet could benefit from a strategy. Want to create one?"*

If accepted, invoke strategy-editor with the tenet name pre-filled.

#### strategy-editor → protocol regeneration

**When:** After creating or updating a strategy, if the change affects
generated protocols.

**Signal:** The strategy's steps or outcomes changed in a way that would
alter the generated protocol steps for one or more languages.

**Offer:** *"This strategy change may affect generated protocols. Want me
to create a bead to track regeneration?"*

If protocols have been generated, create a bead to track regeneration for
affected languages, noting what changed and why.

### How strategies are discovered

Strategies emerge from three entry points:

1. **During tenet creation.** The tenet-editor's layer check may catch
   a strategy disguised as a tenet, or the tenet may naturally suggest
   "how do I follow this?" — both lead to strategy work.

2. **Explicit request.** The user directly invokes the strategy-editor with a
   tenet name or technique description.

3. **During protocol review.** When reviewing a generated protocol, the
   reviewer discovers that the abstract technique hasn't been documented as a
   strategy yet. It suggests creating the strategy first.

## The audit script

`script/audit-tenets` scans the file system for gaps. It checks:

1. **Missing strategies.** Every tenet that would benefit from a strategy
   has one in `strategies/`.
2. **Stale protocols.** Generated protocols are older than their input
   strategies or tenets (compares modification times).
3. **Missing language coverage.** Every supported language has generated
   protocols.

The audit reports gaps clearly and can optionally create beads issues for them.

## Guard candidates

Guard candidates are identified from strategy outcomes and language-specific
patterns in generated protocols. A step is a **guard candidate** when:

- The check is binary — it passes or fails with no judgment required.
- The check can be mechanized — a linter, CI gate, or script can detect it.
- False positives are rare enough that `// nolint` escapes stay exceptional.

Guard candidates are tracked as beads issues. When someone picks up a guard
candidate bead, they invoke guard-designer, which designs the full guard:
tool selection, rejection/acceptance patterns, false positive assessment,
escape hatch, and implementation plan.

## Judgment-only tenets

Some tenets require human judgment and will never become guards. That's
legitimate. The test is **actionability**, not **mechanizability**:

- Can someone look at code and recognize a violation, or tell a Good case
  from a Bad one? → Actionable.
- Can they describe what should have been done differently? → Actionable.
- Does following it require omniscience or predicting the future? → Not a
  tenet, decompose it.

Judgment-only tenets stay in the tenets layer. They may have
strategies that inform protocol steps, but those steps won't produce guards.

## Not-applicable handling

Not every tenet applies to every language. When a tenet is genuinely
not applicable to a language:

- The language configuration documents which tenets don't apply and why.
- The audit script skips known not-applicable combinations.
- Generated protocols omit steps for non-applicable tenets.
