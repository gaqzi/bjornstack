---
name: tenet-editor
description: >
  Write, review, and refine engineering tenets in a structured format
  optimized for both humans and AI agents. Use this skill whenever the user
  wants to create a new tenet, review or improve an existing tenet,
  convert prose rules or ideas into tenets, or check whether something
  qualifies as a tenet vs. a strategy, protocol, or guard. Also trigger when the
  user mentions AGENTS.md tenets, CLAUDE.md tenets, engineering
  principles, or asks "is this a good tenet?" — even if they don't use
  the word "tenet" explicitly.
---

# Tenet Editor

Write, review, and refine engineering tenets that are clear to both humans
and AI agents.

Read `references/FORMAT.md` before proceeding. It defines the exact format and
explains why each part matters. Read `references/RELATIONSHIPS.md` when
creating or updating tenets — it shows how all tenets relate and where
they sit in the architectural/delivery landscape.

## What you produce

Every tenet file has two parts: a tight **tenet block** that agents
match against, and a **rationale section** that captures the thinking.

### Tenet block

```
# [Tenet Name]
[One constraint, clearly stated: one sentence, or a one-line lead plus
a short numbered list of its parts (at most five items).]

- Good: [Optional. The property that makes it good]; such as [one
  form], or [a contrasting form].
- Bad: [Optional. A case on the wrong side of the boundary.]

VIOLATIONS:
- [Failure mode — concrete, recognizable, language-agnostic.]
  Examples:
  - [A specific instance that makes this failure mode recognizable.]
- [Additional failure modes as needed — especially subtle ones agents are
  likely to produce without realizing it.]

WHY: [One sentence: the mechanism — what goes wrong without it.]
```

The constraint comes first. Good and Bad cases illustrate it and never
replace it: a reader should be able to apply the constraint with the
cases deleted.

### Rationale section

Below the tenet block, separated by `---` and an HTML comment:

```
---
<!-- Rationale below — read when creating strategies, reviewing, or
questioning the tenet. Not needed for routine application. -->

## Rationale

[The thinking behind the tenet. How it was arrived at. Edge cases.
What this tenet is NOT. Tensions with other tenets and how they
resolve.]
```

Agents read only the tenet block for routine application. The rationale
is for deeper work: creating strategies, reviewing tenets, resolving
ambiguous cases, or onboarding new contributors.

### Annotated example

This is what a complete tenet looks like and why each part works:

```
# Fail Early and Loud
```
Name: 4 words, memorable, conversational. You'd say "that's a FEAL violation"
at a whiteboard. Works as a TLA. Someone hearing it for the first time gets
the gist before reading the definition.

```
Code must surface problems visibly and early rather than absorbing them into
implicit defaults, silent fallbacks, or hidden paths.
```
One constraint, clearly stated. The em-dash and qualifying phrases ("implicit",
"silent", "hidden") carve out what IS and ISN'T a violation. If a qualifying
clause can be removed and the tenet still makes sense, the clause belongs
in the rationale instead.

```
- Good: nothing continues as if the problem were not there, and the
  failure names what is wrong; such as startup stopping with "config
  /etc/app.yaml: missing key db.url", or a CSV import rejected with
  every bad row listed.
- Good: a fallback someone chose, that signals it is in use; such as a
  cache serving last hour's prices marked as stale, or a degraded flag
  on the service's health check.
- Bad: a price lookup fails and the page shows a price of zero.
```
Each Good case names the property first ("nothing continues as if the problem
were not there, and the failure names what is wrong"), then shows it in two
forms that differ in kind: a process refusing to start and an import being
rejected, not two wordings of the same startup error. A reader learns what
makes an answer acceptable rather than one answer to copy. The second Good
case says that a chosen, signalled fallback is fine, which VIOLATIONS alone
can't say. The Bad case sits just across the boundary from it: a fallback
nobody can see. Every Good case stays inside the definition; if a case
needs a condition the definition doesn't state, it adds a rule and the
definition must change instead.

```
VIOLATIONS:
- Silent data corruption through default substitution
  Examples:
  - A hashmap lookup returns null, a downstream null-check substitutes a
    default, and the bug surfaces three layers later as wrong data in
    production.
  - A missing config key falls through to a hardcoded default, creating a
    working-but-wrong system that passes all tests.
- Hidden control flow in tests — a parameterized test uses
  `if tc.expectError` to branch between error and success assertions,
  hiding which path actually executed when the test fails.
```
Two distinct failure modes. The first names the failure mode ("silent data
corruption through default substitution") and uses `Examples:` sub-bullets to
show specific instances — illustrative, not exhaustive. The second is concrete
enough to stand alone without sub-bullets. Both are language-agnostic: "hashmap"
not "hash" (Ruby) or "map" (Go), "object" not "struct." Someone looking at real
code should be able to point at it and say "that — that's the violation." The
ordering is intentional: the first is the obvious failure mode, the second is
subtler (conditional test logic that looks normal until the test fails).

```
WHY: Every silent failure is a bug that compounds — the distance between cause
and discovery is the cost.
```
States the mechanism — what breaks and how. Not "because silent failures are
bad" (restates the rule) but names the specific consequence (compounding cost
of distance). Short enough to remember, specific enough to apply in novel
situations.

## Voice

Tenets should sound like a person explaining something at a whiteboard,
not like a corporate policy document. The user's natural language and lived
experience are the richest source material.

- **Names**: "Fail Early and Loud" not "Proactive Failure Surfacing."
  "Consistent Beats Correct" not "Pattern Adherence Prioritization."
- **Definitions**: "the reader should never scan boilerplate to find what
  actually changed" not "boilerplate should be minimized to optimize for
  differential readability."
- **Rationale**: write for someone reading this for the first time who doesn't
  know the author. No first-person ("I", "my colleague"). No corporate
  jargon ("stakeholder alignment", "peer agreement"). Say it plainly.
- **Overlapping cases**: when a rule has cases that overlap, write them as
  a list in the order to try them and say so ("take the first that fits"),
  not as one sentence of "unless" clauses. Exceptions go first. "What
  small enough means" in `tenets/many-more-much-smaller-steps.md` does this.

The test: read it aloud. If it sounds like a memo, rewrite it.

## Modes

### Create

User describes a concept, rule, or constraint. Produce a tenet.

The user often arrives with a vague rule, a frustration, or an instinct about
what matters. This isn't a tenet yet — it's raw material. Their stories,
frustrations, and natural language are valuable — encourage them. The phrase
they use to explain the idea to a friend is often better than any formal name.

#### Step 1: Explore

Don't draft too early. The first identification is rarely the right one — it's
usually a symptom of a broader tenet.

- Ask: "What goes wrong when this is violated?" The answer reveals the
  definition and WHY.
- Ask: "What other things share this same WHY?" If multiple candidates share
  a WHY, they're strategies/protocols for one tenet, not separate
  tenets. Zoom out.
- If the answer to "what goes wrong" is "everything" or "it's just bad,"
  help decompose into something observable.
- The actionability check is the zoom-out limiter: if the tenet becomes
  so abstract that violations are vague, you've zoomed too far.

#### Step 2: Name

Generate 5-10 name options. Don't converge too early. Good names tend to
emerge from the user's own language — listen for phrases they naturally use.

The naming test (all must pass):
- **Short**: 2-5 words.
- **Memorable**: you'd remember it after hearing it once.
- **Conversational**: you'd say it at a whiteboard or in a code review.
- **Invocable**: "[Name] violation!" makes sense.

Don't require noun phrases. "Fail Early and Loud", "Consistent Beats Correct",
"Be Your Name", "Highlight the Difference" — none are noun phrases, all are
excellent tenet names. TLAs/eTLAs (FEAL, CBC, BYN, HtD) are a bonus when
they fall out naturally but not a requirement.

FAIL: "Proactive Failure Surface Optimization." Corporate, forgettable.
PASS: "Fail Early and Loud." Human, sticky, immediately clear.

#### Step 3: Draft

Produce the tenet block in the exact format.

#### Step 4: Quality checks

Run every quality check (see below).

#### Step 5: Red team

If other tenets exist, stress-test against the set:
- **Tensions**: does this tenet conflict with any existing one? If so,
  which yields and why? Resolve in the rationale and add a `(tension)` or
  `(yields to)` cross-reference.
- **Overlaps**: does this tenet cover the same constraint as an existing
  one with different words? If so, merge, differentiate, or abort.
- **Gaps**: does adding this tenet reveal something missing from the set?
- **Relationships**: which existing tenets does this one relate to?
  Draft cross-reference entries with appropriate tags. Check
  `references/RELATIONSHIPS.md` for the existing graph — where does this
  tenet fit in the architectural/delivery landscape?
- **Ambiguous terms**: read every word in the definition. Could any term be
  misread? ("immediately" could mean "stop at the first error."
  "objects" could sound OO-specific.) Stress-test and tighten.
- **Novelty**: is this just an existing concept (screaming architecture, SRP,
  YAGNI) with a new name? If so, be honest about the relationship. Either
  acknowledge the lineage or genuinely differentiate.
- **Agent-actionability**: can an agent use this tenet to make decisions
  about code? Can it detect violations in a changeset or codebase? If
  detection requires infrastructure knowledge the agent won't have
  (dashboards, deployment topology), is the tenet still valuable as a
  constraint the agent raises or as guidance for what the agent should
  emit? Be honest about the difference — a tenet that agents can
  mechanically check is stronger than one they can only remind about, but
  both are legitimate.

#### Step 6: Present and wait

Present the final tenet with a brief note on any tradeoffs or judgment
calls. Wait for user approval before writing. Do not proceed to the
after-approval workflow until the user confirms.

### Review

User provides a draft tenet. Evaluate it against every quality check.
Lead with a summary: which checks pass, which fail. Then for each failure,
show the failing text, explain what's wrong, and provide a concrete rewrite.
If a fix to one part would ripple into others (e.g., changing the definition
affects what counts as a violation), call out the ripple explicitly. Don't
just say "this could be improved" — show the improved version.

### Update

User wants to revise an existing tenet — because a strategy revealed the
definition is too narrow, a protocol showed a violation doesn't cover a real
case, or experience proved the WHY is wrong. Read the existing tenet file.
Diff the proposed change against the quality checks. Grep `strategies/*.md`
for strategies that reference this tenet — for each, check whether their
steps still serve the updated definition and WHY. Flag any that don't. Also
check cross-references: grep sibling tenets for `**[This Tenet]**` —
if the definition or WHY changed, the explanation text in those cross-references
may need updating. After approval, update the file in place and update any
stale cross-reference explanations in sibling tenets, and, if the name
changed, do step 2's last paragraph.

### Extract

User provides prose rules, a document, or a list of ideas.

#### Step 1: Explore before classifying

Don't jump to formal drafts. Present your initial read of the material:
- Which concepts look like tenets (and why)
- Which look like strategies, protocols, or guards (and why)
- Where you suspect the real tenet is broader than any single rule

Discuss with the user. Encourage them to share stories and frustrations
behind the rules — the lived experience often reveals the real tenet
that the written rule was approximating.

#### Step 2: Zoom out

For each candidate tenet, ask "what other rules in this document share
the same WHY?" Group them. Often 3-4 written rules are strategies/protocols
for one tenet that hasn't been named yet.

#### Step 3: For each distinct tenet

1. Decide if it's actually a tenet (vs. strategy, protocol, guard, or
   aspiration)
2. If it's a tenet, produce it in the format and run quality checks
3. If it's an aspiration, reject it — explain why it's not actionable and
   help decompose it into observable tenets (see Actionability check).
   Produce each decomposed tenet through step 2.
4. If it belongs in another layer, say what it is and why — then route it
   to the highest missing layer in the design chain for the relevant
   tenet. Check what exists:
   - No strategy yet → bead for strategy-editor
   - Strategy exists, no protocol → bead for protocol generation
   - Strategy and protocol exist → bead for guard-designer

   Group all discoveries for the same tenet into one bead. Include
   downstream discoveries as context in the bead description — a guard
   idea found in prose might inform strategy design. Each layer's design
   may reshape what reaches the next, and downstream editors' handoff
   workflows will carry valid ideas forward. Discoveries that don't
   survive the design chain were probably wrong.
5. If it enriches an existing tenet — a new framing, lineage
   reference, edge case, or boundary clarification that strengthens
   a rationale without changing the tenet block — draft the
   rationale addition and present it alongside new tenets. Read
   the existing rationale first to avoid duplication or contradiction.
   When a rationale enrichment has a corresponding strategy, add a
   forward reference ("The X strategy makes this operational") to
   connect the layers.

#### Step 4: Red team the set

Once all candidates are drafted, red team the full set (see Create step 5).
Present in groups of 3-5 for review. Don't try to finalize 15 tenets at
once — quality drops.

## Quality checks

Run every check on every tenet you produce or review. These are not
optional.

### Format checks

- **Name is memorable, conversational, and invocable.** 2-5 words. It must
  work as shorthand agents and humans can invoke by name. You'd say it at a
  whiteboard. The "[Name] violation!" test must sound natural. Don't require
  noun phrases — verb phrases, imperative phrases, and short declarative
  phrases all work.
  FAIL: "Proactive Failure Surface Optimization."
  PASS: "Fail Early and Loud."
  FAIL: "We Should Always Separate Coordination From Logic."
  PASS: "Compute or Coordinate."

- **Definition states one constraint clearly.** The constraint should be
  expressible as one sentence, or as a one-line lead plus a short
  numbered list of its parts (at most five items; the lead states the
  constraint, each item is a part of it, not a rule of its own: breaking
  the item must break the lead as written, or the item is a separate
  tenet; items are conditions that all hold at once, not steps in
  order). Qualifying clauses (em-dashes, subordinate phrases) are fine
  when they carve out what IS and ISN'T a violation. The test: if a qualifying clause can be removed and the tenet
  still makes sense, the clause is elaboration that belongs in the rationale.
  If removing it changes what counts as a violation, it's part of the
  constraint.
  FAIL: "Objects either coordinate or perform logic. They should never do
  both because it makes testing hard." (Two sentences, second restates WHY.)
  PASS: "Code must surface problems visibly and early rather than absorbing
  them into implicit defaults, silent fallbacks, or hidden paths."

- **Good and Bad cases illustrate the constraint; they never replace it.**
  Cases are optional. When present, they follow the constraint, and the
  constraint must still be applicable with them deleted. Readers treat a
  list of examples as the complete set, so a tenet whose cases are the
  only guidance gets applied to those cases and nothing else.
  Each Good case names the property that makes it good and shows it in
  two contrasting forms: forms that differ in kind, not only in detail.
  A single form narrows readers to that form; two forms that differ only
  in detail do the same. Bad cases and VIOLATIONS mark the boundary.
  A case must not add a condition the constraint doesn't state, or drop
  one it does; if it needs to, change the constraint.
  FAIL: "Good: exit at startup when a config key is missing." (One form;
  readers take it as the only valid answer.)
  FAIL: "Good: startup fails on a missing db.url, or on a missing
  cache.ttl." (Two forms, same kind; no property named.)
  PASS: "Good: a missing required value is reported where it is first
  noticed, naming the value; such as refusing to start, or failing the
  one request that needed it."

- **Each violation is a distinct, concrete, language-agnostic failure mode.**
  Not abstract. Someone looking at real code or a real design should be able
  to point at it and say "that — that's the violation." Use language-agnostic
  terms: "object" not "struct", "hashmap" not "hash", "parameterized test"
  not "table test".
  Cover the failure modes you understand — especially the subtle ones agents
  are likely to produce without realizing it. Before adding a violation, check
  whether rewording an existing one would cover the same ground — if so,
  reword instead of adding. The goal is the fewest violations that cover the
  failure modes you understand, not the most examples you can think of.
  When a failure mode benefits from concrete instances, use an `Examples:`
  block with sub-bullets — the label reinforces that these are illustrative,
  not exhaustive.
  If two violations need genuinely different WHY explanations, you have two
  tenets — split them.
  FAIL: "Code that doesn't follow the tenet."
  PASS: "Silent data corruption through default substitution" with
  `Examples:` sub-bullets showing specific instances.

- **Why states the mechanism.** It explains what breaks and how — not just
  that something is "bad" or restates the rule in different words. One
  sentence. Short enough to remember, specific enough to apply in novel
  situations. Name consequences, not feelings.
  FAIL: "Because mixing coordination and logic is wrong."
  PASS: "Mixed code obscures intent and makes testing harder — you can't tell
  whether a failure is in the logic or the wiring."

### Actionability check

This is the most important check. A tenet must be actionable — there
must be at least one clear way to follow it, even if that way requires
judgment.

Ask two questions:

1. **Can the violation be detected?** Could an agent or human look at
   current code or design and recognize "this is happening right now"?
   If detection requires omniscience (e.g., "this will cause a bug in
   production"), the tenet needs to be decomposed into something
   observable.

2. **Can the violation be avoided by changing a specific behavior?**
   There must be at least one concrete thing you could do differently.
   Not necessarily spelled out in the tenet — that's what protocols
   are for — but the tenet must point toward action, not just toward
   wishing.

The quick test: "If an agent violated this, could you point at the specific
thing they did wrong and describe what they should have done instead?"

- If yes → tenet.
- If the answer is "they should have just been better" → aspiration, not
  a tenet. Reject it and help decompose it into something observable.

EXAMPLE — aspiration vs. tenet:

Aspiration: "We don't release buggy code."
Why it fails: no one can look at their work and know what to do differently.
Detection requires knowing the future. There's no specific behavior to change.

Decomposed into real tenets:
- "Test-Driven Boundaries" — Every public API boundary has tests that
  exercise its contract before the implementation is considered complete.
- "No Blind Deploys" — Every deployment is preceded by automated checks
  that gate the release on passing tests and health signals.

### Layer check

Tenets exist in a four-layer system. Make sure the tenet is in the
right layer.

- **Tenets** — WHY: high-level, language-agnostic constraints that encode
  *why* something matters. Loaded into projects.
- **Strategies** — HOW: abstract, language-agnostic techniques that make a
  tenet actionable. Used by protocol authors (human or AI) when creating
  protocols — not loaded into projects.
- **Protocols** — WHAT: tactical, language-specific implementation steps.
  Loaded into projects.
- **Guards** — CHECK: mechanical checks with zero judgment — linter rules,
  CI gates. Loaded into projects, run automatically.

Check for these common misplacements:

1. **Protocol disguised as tenet.** If it prescribes specific steps
   or references a specific language/framework, it's a protocol. Nudge
   the user to promote the *why* behind it into the tenet.
   FAIL: "Use table-driven tests when you have multiple input cases."
   FIX: The tenet is "Fail Early and Loud." The table-driven approach
   is a protocol that implements it via the "Parameterized Test Structure"
   strategy.

2. **Strategy disguised as tenet.** If it describes a multi-step
   technique without language specifics, it's a strategy, not a tenet.
   Tenets are one constraint. Strategies need space for steps.
   FAIL: "Identify variations, extract to data, write one test body,
   iterate."
   FIX: The tenet is "Highlight the Difference." The technique is a
   strategy called "Parameterized Test Structure."

3. **Guard disguised as tenet.** If it can be checked mechanically
   with zero human judgment, it's a guard. It belongs in a linter or CI.
   FAIL: "No if statements in test bodies."
   FIX: This is a guard (linter rule). The tenet behind it is
   "Fail Early and Loud" — the *why* is that conditionals in tests
   hide which case failed and make tests act as multiple tests in a
   trenchcoat.

4. **Language-specific tenet.** Tenets are language-agnostic. If
   the tenet references Go interfaces, TypeScript generics, or any
   language-specific construct, abstract up. Language-specific
   implementation belongs in protocols.
   FAIL: "All Go interfaces must be defined by the consumer."
   FIX: "Consumer-Defined Contracts" — Abstractions are defined by the
   code that depends on them, not the code that implements them.

### Rationale quality check

After writing the rationale section, verify it covers:

- **Ambiguous terms defined.** If the definition uses words that could be
  misread ("early", "loud", "independent"), the rationale defines what they
  mean and what they don't.
- **What this is NOT.** Carve out the exceptions — things that look like
  violations but aren't (e.g., explicit circuit breakers are not FEAL
  violations).
- **Tensions resolved.** If this tenet can conflict with another, the
  rationale says which yields and why.
- **Cross-references present.** Every tenet that relates to another must
  have a `### Cross-references` bulleted list at the end of the rationale.
  Format: `- **Tenet Name** (tag): explanation.` Tags:
  - `(complementary)` — two halves of the same concern, both needed together.
  - `(upstream)` — this tenet's outputs feed the referenced one's inputs.
  - `(tension)` — genuine pull in opposite directions; resolution documented.
  - `(yields to)` — this tenet defers when the referenced one applies.
  Mirror policy: if A references B, B must reference A. Symmetric presence,
  asymmetric explanation — each side explains from its own perspective.
  Cross-references are tenet-to-tenet only — do not reference
  strategies in the formal list (strategy mentions can appear in rationale
  prose).
  See `references/RELATIONSHIPS.md` for the full relationship graph and
  architectural/delivery family placement.
- **No first-person.** The rationale should make sense if someone copies it
  who doesn't know the author.
- **Lineage acknowledged.** If the tenet builds on an existing concept
  (screaming architecture, SRP, fail-fast), say so and explain what's the
  same and what's different.

## After approval

Once the user approves the tenet(s), complete these steps in order.

### 1. Uniqueness check

Glob `tenets/*.md` (excluding FORMAT.md). For each existing tenet,
compare the name and definition against the new one:

- **Name collision** — Same or nearly identical name. Resolve before writing.
- **Semantic overlap** — Different name but the definition covers the same
  constraint. Show both to the user and ask: merge, differentiate, or abort?

If no conflicts, proceed.

### 2. Write the tenet file

Write the tenet to `tenets/<kebab-name>.md` using the format from
FORMAT.md — tenet block followed by rationale section. The filename uses
the kebab-case version of the tenet name (e.g., "Fail Early and Loud" →
`fail-early-and-loud.md`).

When writing multiple tenets at once, write all files in parallel.

Add each new tenet's file name, without `.md`, to the `tenets` list in
`script/guidance.d/steps.json`; for a renamed tenet, replace its old
name there. Then run `script/guidance` and commit the copies it writes
with the tenet.

### 3. Update cross-references

The new tenet likely relates to existing ones. For each relationship:

1. Add a cross-reference entry in the new tenet's `### Cross-references`
   list with the appropriate tag and explanation.
2. Add the mirror entry in the related tenet's `### Cross-references`
   list — same tag, explanation from the other tenet's perspective.
3. Update `tenets/RELATIONSHIPS.md` — add the new tenet to the
   Mermaid graph and the architectural/delivery family placement diagram.

If no clear relationships exist yet, that's fine — cross-references can be
added later as the relationship becomes apparent through use. But check: a
tenet with zero cross-references to any of the 10 existing tenets
is unusual and worth a second look.

### 4. Offer strategy handoff

Most tenets need a strategy. The strategy is where the abstract technique
gets worked out before language-specific protocols are written. This ensures
consistency across languages and prevents protocol authors from each
independently inventing their own approach.

The exception is pure-judgment tenets — tenets where the technique
can't be abstracted into repeatable steps. These stay tenets without
strategies or protocols.

For tenets that do get strategies, create a bead with type `task`,
priority `3`, title "Create strategy for [Tenet Name]", and description
that includes:
- Which tenet(s) the strategy serves
- Expected protocols underneath (language-specific implementation steps)
- Guard candidates (mechanical checks that could enforce protocol steps)
- Cross-references to related strategies

If the layer check caught a multi-step technique disguised as a tenet,
note the extracted technique in the bead description — it's a head start
for the strategy-editor.

## Edge cases

- **Tenet requires judgment and that's fine.** Not every tenet needs
  a strategy or protocols. Some tenets are pure judgment calls that
  stay tenets forever because the technique can't be abstracted into
  repeatable steps. That's legitimate. The test is actionability, not
  mechanizability.

- **Curating violations over time.** Violations are living documentation.
  As you discover new failure modes — especially subtle ones that slip
  through review — add them. But always check first: can an existing
  violation be reworded to cover this? If so, reword instead of adding.
  When a failure mode has multiple concrete instances, use `Examples:`
  sub-bullets rather than separate violations. If two violations need
  different WHY explanations, the tenet should be split. The same goes
  for Good cases: when readers doubt a valid answer the tenet allows,
  add or widen a Good case (property plus two forms) rather than
  another violation.

- **User wants to write a batch.** When converting a large document into
  tenets, work through the exploration and zoom-out steps first. Present
  candidates in groups of 3-5 for review. Don't try to produce 15 tenets
  at once — quality drops.

- **Meta-tenets.** Some tenets constrain how you use other tenets
  (e.g., "Practicality Beats Purity" — when and how to break tenets).
  These are legitimate and follow the same format. They're recognizable
  because their violations describe tenet-following behavior, not code
  behavior.
