# All strategies

<!-- strategy file name: boundary-communication -->
# Boundary Communication
TENET: No Shared Fate

1. **find-shared-data.** Find the shared data — look for data that more than one unit reads,
   writes, or changes. A database table two services query. A struct two
   packages modify. A global variable read across module boundaries. Each
   instance is a boundary that needs a clear owner. Shared constants and
   read-only configuration don't count — this is about data that at least
   one unit can change.
2. **single-owner.** Assign a single owner — one unit owns the data: it decides what values
   are valid, accepts changes, and is the source of truth.
   - When ownership is obvious (one unit validates and changes the data,
     others only read): assign it.
   - When both units validate the data: check whether they enforce
     different rules — if so, they own different data that shares a name,
     and each gets its own version with conversion when data crosses
     between them. The pricing service says prices can't be negative; the
     admin service allows negative overrides — they own different data
     called "price."
   - When the rules genuinely overlap: present the finding — these units
     enforce identical rules on the same data and likely belong in one
     package.
3. **explicit-contract.** Make the contract explicit — the owner exposes data through a public
   interface: exported functions and types at the package level, API
   endpoints or event schemas at the service level. Everything behind the
   contract is private. The contract should describe what the owner
   provides, not how it works inside.
   - Good: the owner decides what crosses the boundary and nothing behind
     it is reachable; such as exported functions and types at the package
     level, or an API endpoint or event schema the owner publishes at the
     service level.
4. **remove-back-doors.** Remove every back door — any path that bypasses the public contract is
   shared fate waiting to happen. Importing another package's internal
   types, querying another service's database, reading shared mutable
   globals — all the same pattern. Replace each with a call through the
   contract. If the back door accesses data the contract doesn't expose,
   either extend the contract or determine the consumer doesn't need it.
   "Just reading" another unit's internals is still a back door: an
   internal change in the owner will break the reader.
   - Good: the consumer's need is met through the contract or dropped;
     such as the owner adding the missing data to its contract, or
     finding the consumer doesn't need the data and removing the access.
   - Bad: a reporting service that "just reads" another service's
     database tables because it only queries and never writes.
5. **verify-independence.** Verify independence — change something behind the contract: a private
   function, an internal data structure, how data is stored. If any
   consumer would notice, the boundary leaks — something private is being
   depended on directly. The contract types themselves (exported structs,
   API schemas) are meant to be depended on; changes to those are
   additive, not breaking — Grow Don't Break governs how contracts evolve.

OUTCOMES:
- Each piece of shared data has exactly one unit that owns it.
- Units interact only through public contracts — no unit reads or writes
  another's internal state.
- An owner can change its internals (private functions, storage schema,
  internal structure) without any consumer noticing.
- A failure or change in one unit cannot silently corrupt data in another.

MISAPPLICATIONS:
- Build-time coupling disguised as separation — separate databases
  but shared type definitions or ORM models between services. The
  coupling moved from runtime to build time.
- Over-splitting — every piece of data in its own service, creating
  network overhead and complexity for data that belongs together.
- Paper-only contracts — a public API exists but consumers still
  import internal types "for convenience," coupling through the back
  door the contract was supposed to close.
SKIP WHEN: The units genuinely belong together — they validate the same
data with the same rules and always change in lockstep. That's one unit,
not two. Domain-First Packaging determines whether things belong together;
this strategy governs how they communicate once they don't.


<!-- strategy file name: compliance-test-suites -->
# Compliance Test Suites
TENET: No Shared Fate

1. **step-1.** Check the trigger: a boundary interface has two or more
   implementations that must honor the same behavioral contract.
   - Multiple production implementations are the strongest case —
     Redis vs. SQS vs. RabbitMQ as message queues, Postgres vs.
     SQLite as stores. The suite is written once; each
     implementation proves compliance.
   - A stateful test double (per Test Data Builders step 2) also
     counts — without shared verification, coordinator tests have
     shared fate with the double's fidelity. Spies and stubs that
     only record calls or return fixed values don't count.
   - One implementation, no stateful test double → test directly per
     Unit Testing strategy.
   - Two or more → continue at step 2.
2. **step-2.** Write a shared test function alongside the interface definition,
   parameterized by a factory. The factory creates a ready-to-use
   implementation with isolated state per call. The test function
   exercises the interface's behavioral contract — what the interface
   promises, not how any implementation fulfills it.
   - Good: no call sees or changes state any other call writes; such
     as a fresh in-memory instance per call, or a shared database
     scoped to a namespace unique to that call.
3. **step-3.** Structure scenarios around the interface's operations. For each
   operation the interface declares:
   - One success path exercising the core behavior.
   - Each error condition the interface contract specifies (not-found,
     duplicate, invalid input — whatever the types and documentation
     declare).
   - Boundary behavior the contract implies, such as idempotent
     re-calls. Unusual input values — empty collections, zero values
     — come from the builders' edge cases (step 4).
   - Mutation scenarios verifying the implementation returns
     independent copies, not references to stored state.
   - When the boundary between contract behavior and implementation
     detail is unclear: if it's visible through the interface's types
     and return values, it's contract; if it requires knowing the
     underlying mechanism, it's implementation. If still ambiguous,
     the interface contract is underspecified — flag for review.
   Use builders (per Test Data Builders) to construct scenario inputs
   and expected outputs — the compliance suite delegates object
   construction, it doesn't own it. When a scenario needs one specific
   edge case, use the builder's named variant for it, so the same
   value is also in the collection every other suite iterates.
4. **step-4.** Iterate over the edge cases declared for every type this interface
   takes or returns (per Test Data Builders step 6), not only the
   realistic defaults. Run each case through the operations that take
   it and, where the interface accepts it, read it back. Decide what
   this interface promises: accept it, reject it, normalize it, or
   record that it doesn't apply. What an edge case should produce is
   the contract's decision, not the type's.
   - Record the decision for each case by name in the suite,
     including "doesn't apply". A case the suite has no decision for
     fails, so a newly declared edge case stays red in every suite
     until someone decides how that contract handles it.
   - Assert what comes back, not just that the operation succeeded,
     and not just equality. Equality can hide the exact difference an
     edge case exists to show — the same instant in two different
     time zones compares equal — so assert the properties the
     contract cares about.
     - Good: the assertion checks the property the contract promises
       for that case; such as the zone a timestamp comes back in, when
       the contract keeps zones, or the order of a list, when the
       contract promises an order.
   - When a type can hold something the realistic default never holds
     and nothing declares it yet, add the edge case where that type's
     edge cases are declared, not to the suite. Values the contract
     never pinned down are where two implementations are free to
     differ, and eventually will.
     - Bad: a millisecond timestamp, which no builder declares yet,
       written inline in one suite's scenario; no other suite whose
       interface takes that type ever sees it.
5. **step-5.** Each implementation provides its own factory and invokes the shared
   test function. The factory handles infrastructure setup, data
   scoping (per Isolated Test Execution), and cleanup.
6. **step-6.** Test implementation-specific behavior separately. Behavior beyond
   the interface contract — performance characteristics, storage-
   specific behavior, migration compatibility — lives in the
   implementation's own test file, not the compliance suite. If a
   consumer can observe it through the interface, it is contract even
   when storage causes it: a reordered list or truncated precision
   belongs in the compliance suite.

OUTCOMES:
- Every implementation of a boundary interface passes the same
  behavioral test suite — behavioral divergence between
  implementations is caught automatically.
- Adding a new implementation requires only providing a factory —
  test scenarios already exist.
- Interface contract changes surface as failures across all
  implementations simultaneously — no implementation silently
  inherits assumptions from an older version.
- The compliance suite contains no implementation-specific logic —
  it tests what the interface promises, not how.
- The suite iterates the edge cases of every type the interface takes
  or returns and states what each should produce — every
  implementation is held to the same answer for values a happy-path
  fixture never reaches.
- Stateful test doubles used in coordinator tests pass the same suite
  as production implementations — coordinator test results don't
  depend on double fidelity.

MISAPPLICATIONS:
- Testing storage details instead of behavioral contract — row
  counts, query plans, cache hit rates. The suite tests what goes
  in and what comes out, not how.
- A compliance suite for a single-implementation interface with no
  stateful test double — the technique earns its keep through shared
  verification.
- A suite so exhaustive it duplicates tests that belong in the
  implementation's own file — implementation-specific behavior
  tested in the compliance suite couples all implementations to
  one's details.
- Every fixture a well-formed happy-path value — the same whole-second
  timestamp, the same already-sorted list, in every scenario. The
  suite is blind on every axis its fixtures hold constant.
  Examples:
  - A suite whose only list fixture holds one element. An
    implementation that sorts on write and one that preserves
    insertion order both pass.
- Marking edge cases "doesn't apply" to turn the suite green.
  The decision exists to force an explicit, considered judgment
  about what the contract promises; a blanket dismissal leaves the
  contract as unexamined as recording no decision at all.
SKIP WHEN: Only one implementation exists with no stateful test double
and no concrete second implementation planned. The Unit Testing
strategy covers direct testing without the indirection of a shared
suite.


<!-- strategy file name: domain-first-packaging -->
# Domain-First Packaging
TENET: Structure Is Intent

1. **identify-domains.** Identify the domains the system owns — each cohesive business concept or capability is a candidate package. The test: can you describe what this package *does* using a business noun, not a technical role?
   - Bad: top-level packages named `http`, `database`, and `cache` — they describe how the system is built, not what it does.
2. **name-for-domain.** Name each package for the domain it owns — a noun that describes what the package is responsible for, not what it contains technically.
3. **type-where-invariants-enforced.** Place types where their invariants are enforced — ask: which package validates, constrains, or transforms this type? That package owns it. When ownership is unclear, analyze the usage and mutation patterns, group the collaborating types, propose a domain concept that names the grouping, and present the options to a human. "These three types are always used together around pricing logic — I'd call this a `pricing` boundary" is actionable; "where should this type go?" is not.
   - Good: the type lives with what enforces its invariants; such as one domain that owns it while others import it, a small contract package scoped to one boundary for an event no single domain owns, or a separate type per domain, translated at the boundary, when each domain has its own rules.
   - Bad: a `models` or `types` package that collects every shared type without asking which of these cases applies.
4. **exports-extend-package-name.** Name exports to extend the package name, not echo it — the qualified path already provides context, so the export adds what's new. `mail.Message` over `mail.Mail`; `cart.Item` over `cart.CartItem`. Repetition in the qualified name is a signal the export isn't pulling its weight.
5. **no-sibling-domain-imports.** Point imports inward, not sideways — domain packages depend on foundational or shared-contract packages, never on sibling domains directly. When two domains need to communicate, they share an interface or a coordinating layer mediates.
   - Good: sibling domains never import each other; such as a coordinating service that imports both and orchestrates between them, or a shared interface both domains implement against.
   - Bad: the cart package importing the pricing package directly to compute a total.
6. **wrap-external-at-boundary.** Wrap external dependencies at the boundary — third-party types don't appear in domain interfaces. The wrapping package translates external types into domain types so that internal code depends on your model, not theirs.

OUTCOMES:
- The directory tree reads as a map of what the system does, not how it's built.
- No package exists whose name describes a technical role (utils, helpers, common, models, controllers).
- Each type's qualified name (package.Type) reads naturally without repetition.
- External library types don't appear in domain package signatures.
- The import graph between domain packages reflects actual business domain dependencies.

MISAPPLICATIONS:
- Over-packaging — splitting into so many domain packages that each
  contains only one or two files, fragmenting cohesive logic across
  boundaries that exist on paper but not in the code.
- Org-chart packaging — creating domain packages that mirror team
  structure rather than the system's actual concept boundaries.
SKIP WHEN: The system genuinely has one domain (a small CLI tool, a single-purpose library). Forcing domain decomposition on a single-concept codebase adds structure that communicates nothing.


<!-- strategy file name: earned-abstraction -->
# Earned Abstraction
TENET: Earned Abstraction

1. **step-1.** Before implementing, search for existing solutions to the same
   problem.
   - Describe the abstract pattern your solution follows — what it
     does, not how.
   - If `.bjornstack/patterns.md` exists, consult it — is this
     pattern family already represented? If not, search the code
     directly.
   - Search using the vocabulary's established terms, or by purpose
     if no vocabulary exists.
   - Count the distinct cases found — implementations that solve a
     similar problem, not call sites using the same implementation.
     With one case, you can't distinguish pattern from accident.
     With two, you might overfit to what they share.
   - Bad: counting five call sites of one helper as five cases.
2. **step-2.** With fewer than three cases, keep the duplication.
   - Name the implementation for the business problem it solves —
     that happens regardless of case count.
   - When the pattern is a plausible building block — something
     likely to recur across domains — register the pattern family
     in `.bjornstack/patterns.md` and annotate the implementation
     so the vocabulary's terms appear in searchable code. This is the
     signal that lets future implementations discover they're
     case #3. If the file doesn't exist yet, create it.
3. **step-3.** At three or more cases, evaluate whether they share a genuine
   shared part. Identify what's stable across all cases and what
   varies. The stable part is the candidate abstraction; the varying
   parts are its extension points, not its parameters. If the
   analysis reveals a genuine shared part, proceed to step 4.
   - When the boundary is unclear, list the operations each case
     performs, diff them, and group: operations in all cases are
     stable; operations in some cases are varying. Present the
     grouping with the proposed boundary.
   - When cases vary at fundamentally different points — same
     mechanics but different reasons and different axes of change —
     there is no shared part worth extracting. Give them names
     that reflect their distinct purposes, group them as a pattern
     family in the vocabulary, and document why they're separate
     despite the mechanical similarity. Re-evaluate when new cases
     join the family — a new case may reveal a shared part that
     wasn't visible before.
4. **step-4.** Extract: the shared part becomes shared code; each varying
   behavior becomes a named collaborator — any unit of code the
   shared part delegates to, selected through composition rather
   than configuration.
   - Good: a caller selects behavior by which collaborator it supplies,
     never by a setting; such as email, webhook, and SMS dispatchers
     behind one "send notification" interface, or a plain function the
     shared part calls for the step that varies.
   - Bad: a config struct with fifteen fields where each caller sets a
     different three.
   - Before extracting, verify the design doesn't require callers
     to configure which behavior path to follow. Boolean
     parameters, enum switches, large config structs where each
     caller uses a different subset, or conditionals that select
     between fundamentally different behaviors all mean varying
     parts are still in the shared part. Each distinct path is a
     use case that needs its own collaborator, not another config
     field.
   - Name each concrete case for the business problem it solves,
     not its relationship to the shared part. Update the
     vocabulary to reflect the extraction.
   - When accommodating a new case would require existing callers
     to change, or would add configuration that existing callers
     must explicitly opt out of, the abstraction is no longer
     earned for this case. Copy the implementation out, make it
     independent, and document in the vocabulary why it diverged.

OUTCOMES:
- Every abstraction traces to three or more concrete cases that
  share a genuine shared part — not just mechanical similarity.
- No abstraction requires callers to configure which behavior
  path to follow — varying behavior is encapsulated in named
  collaborators, not booleans, enums, or caller-specific config.
- Non-abstracted cases remain duplicated with names that reflect
  their distinct purposes and documented reasoning in the
  vocabulary for why they're separate.
- Pattern families are registered in the vocabulary with consistent
  terms — search by those terms finds all members and any
  documented reasons for intentional separation.

MISAPPLICATIONS:
- Mechanical similarity as extraction trigger — treating three cases
  that look alike as an automatic extraction without evaluating
  whether they share a genuine shared part.
- Rigid rule of three — ignoring obvious patterns from two
  well-understood cases when a third is clearly imminent.
- Configuration bloat disguised as extraction — a type hierarchy
  that doesn't clarify what varies and what's shared, just adds
  indirection.
- Vocabulary as gatekeeping — using `.bjornstack/patterns.md` to
  decide what must exist rather than what does exist. It's a
  discovery aid, not a governance mechanism.
SKIP WHEN: Local helpers within a single file. Extracting repetition
to a file-scoped helper has one consumer, costs nothing to undo, and
serves Highlight the Difference — it's not the kind of cross-consumer
abstraction this strategy governs.


<!-- strategy file name: failure-identity -->
# Failure Identity
TENET: Fail Early and Loud

1. **step-1.** Give a failure an identity, something a caller can compare rather
   than read, only when some caller handles it differently from other
   failures: retries it, creates the missing thing, asks the user to
   fix their input, answers with a specific status. Logging it doesn't
   count, whether or not the caller carries on.
   - Good: an identity where a caller handles it differently, such as
     "order not found", which the handler answers with 404, or "syntax
     error at line N" from a parsing library whose callers aren't
     known: the input is the caller's to fix.
   - Good: no identity where no caller handles it differently, such as
     "config file is not valid JSON", which the only caller prints
     before exiting, or a failed cache refresh that a background job
     logs before carrying on.
   - Bad: an identity for "not valid JSON" added only so a test can
     check it.
2. **step-2.** Make the identity something the caller compares, never text it
   searches. Put the values the caller needs in it as data, and
   document it with the operation that reports it.
   - Good: the caller compares the identity and reads the values as
     data, such as a `NotFound` failure carrying order ID `order-42`,
     or a result whose status field, separate from its message, is
     `not_found` and whose `orderId` field is `order-42`.
   - Bad: the caller checks whether the message contains "not found",
     or reads the order ID back out of the text.
3. **step-3.** Translate where a failure enters your code from outside. The unit
   that reads the file, queries the database or calls the service
   reports its own identities and never passes the outside one on.
   Every unit above it adds what it was doing to the message and
   passes the failure on unchanged, unless handling that failure is
   the unit's whole job, like a retry wrapper or a handler choosing a
   status.
   - Good: the unit that calls outside keeps the outside message but
     not its identity, and reports its own identity if it has one,
     such as the order store turning "file does not exist" into
     `NotFound`, or the client for a shipping service turning its
     HTTP 404 into `NotFound`.
   - Good: a unit above adds what it was doing and passes the failure
     on unchanged, or handles it as its whole job, such as the
     coordinator returning `fulfil order "order-42": ` followed by the
     store's failure, or the handler answering 404 for `NotFound`.
   - Bad: the store wraps "file does not exist" so its callers can
     match it, and moving the store to a database breaks them.
   - Bad: a coordinator switches on its collaborators' failures to
     retry one and rename another. Retrying belongs in a unit that
     wraps the collaborator.
4. **step-4.** When one operation reports several problems at once, ask what the
   caller acts on. If it acts on the whole, report one failure. If it
   acts on each part, report one failure per part.
   - Good: the failures follow what the caller acts on, such as one
     "invalid input" failure listing every problem with a submitted
     form, which the caller rejects as a whole, or a batch of ten
     orders reporting each order's failure on its own, which the
     caller handles order by order.
   - Bad: ten orders' failures merged into one, so a caller checking
     for "not found" treats the whole batch as not found.
5. **step-5.** Write the message for the human who must fix the problem: what
   failed, the values involved, and what was expected.
   - Good: the message names what failed, the values and what was
     expected, such as `read order "order-42": parse
     /data/order-42.json: line 3: want "}", got end of file`, or
     `set quantity of order "order-42": 250, want 1 to 100`.
   - Bad: `read failed`.
6. **step-6.** Test the identity where there is one, and the facts in the message
   always, never its wording.
   - Good: the test compares the identity, if any, and checks facts,
     not wording, such as the failure being `NotFound` for order ID
     `order-42` with a message that mentions `order-42`, or a corrupt
     order file failing and not being `NotFound`.
   - Bad: the message contains "could not be found".

OUTCOMES:
- No caller reads message text to decide what to do.
- Every identity has a caller that branches on it, or documentation
  that promises it.
- No outside system's identity is visible above the unit that calls
  that system.
- Rewording a message, keeping its facts, breaks no caller and no
  test.
- Every message names the values involved, so a human can act on it
  without reading the code.

MISAPPLICATIONS:
- A full catalogue of identities for a boundary whose callers only log
  and stop. Every one is contract to maintain, and none is checked.
- A unit that talks to an outside system wrapping the outside failure
  so its identity survives.
  Examples:
  - A web handler answers 404 because the database driver reported
    "no rows", two layers down.
- Identity carried in the text: codes, prefixes or fixed phrases that
  callers or tests match on. It is still message parsing.
- A combined failure checked for one cause, so that one cause decides
  how the caller handles all the others.

SKIP WHEN: The failure never leaves the unit that reports it: it is
handled there, and nothing outside ever sees it.


<!-- strategy file name: flag-your-changes -->
# Flag Your Changes
TENET: Many More Much Smaller Steps

1. **step-1.** Decide during design what — if anything — needs a flag.
   - Prefer designs that grow the system over designs that flag it.
     A new endpoint, a new API version (whether /v2 or content-type
     negotiation), a new capability — these are inherently opt-in.
     Consumers choose when to adopt. No flag needed. This is Grow
     Don't Break's "add alongside" applied at the feature level.
   - When access must be controlled, prefer gating at the UI layer —
     access controls, feature visibility — over code-level flags. UI
     gating keeps conditional paths out of the backend.
     - Good: when the design can isolate the change, no backend code
       path branches on a flag; such as a new endpoint consumers opt
       into, or a feature shown only to users that access controls let
       in.
     - Bad: a code-level flag around a new endpoint that nothing calls
       until a consumer opts in.
   - Code-level flags create optionality — the ability to verify
     progressively and reverse quickly — for changes to existing
     behavior that are uncertain or risky. When the change is a known
     fix (the old behavior was never correct), ship directly — there's
     nothing worth rolling back to. Either way, the decision is
     explicit in the design.
   - When flagging: each independent behavior change is its own flag;
     avoid nesting flags within flags.
   - When unsure: state what the change affects and whether existing
     users would notice, then recommend.
2. **step-2.** Name and classify the flag before creating it.
   - The name describes what `true` activates — readable by an operator
     during an incident without additional context.
     - Good: `true` means the named action is happening; such as
       `payments_swish` (swish payments are active), or
       `disable_online_payments` (online payments are off).
   - Track the flag's lifecycle in the flag system's config, not in
     the name — flags can legitimately change lifecycle. Each flag
     entry carries its state (active, deprecated, retired) and
     retirement metadata (when, why, owner). Retired names cannot be
     reused — lingering config from a previous flag with the same
     name can cause unintended activation.
     - Bad: a name like `payments_swish_rollout` — the flag may become
       a targeting flag, and the name would then be wrong.
   - Rollout flag: temporary. Will this flag still be meaningful after
     100% activation? If no, it's a rollout flag. Capture the removal
     condition in code alongside the flag — a dated annotation, expiry
     marker, or metadata that tooling can discover and escalate when
     the deadline passes. The commitment lives with the code too, not
     only in the flag system.
   - Targeting flag: long-lived. Different behavior for different deploy
     targets or customer segments. Treat as first-class configuration.
3. **step-3.** Wire the code behind the flag, defaulting to OFF. The new path is
   deployed but inert — integrated on main, buildable by the team,
   but no behavior changes until explicitly enabled. Both flag states
   need coverage: the same test exercised with the flag on and off,
   with assertions appropriate to each state — the OFF path proves
   prod safety, the ON path proves the new behavior is correct.
4. **step-4.** Activate progressively — start with the narrowest useful scope
   (specific users, single environment, canary percentage), widen as
   signals confirm the new path is healthy.
5. **step-5.** For rollout flags: remove the flag and its dead code path once fully
   rolled out. The removal is its own changeset — ideally mechanical,
   driven by tooling that strips the OFF path from production code
   and tests.

OUTCOMES:
- Code integrates to main before behavior is active — the team builds
  on new domain design immediately without waiting for feature completion.
- Each activation widening (off → canary → full) is an independently
  reversible step — rollback is a flag flip, not a redeployment.
- Rollout flags have a defined end-of-life captured in code — tooling
  can discover and surface overdue flags without human memory.

MISAPPLICATIONS:
- Flagging what could be grown — a code-level flag for behavior that
  could have been a new endpoint, version, or UI-gated feature.
  Adding conditional paths when the design could provide isolation.
- Wrapping structure alongside behavior — a flag that covers
  structural foundation and behavioral change together, making
  removal require restructuring instead of just deleting the dead
  path.
- Immortal rollout flags — rollout flags that never get removed
  because "done" was never defined or no one committed to full
  rollout. If both paths must exist permanently, reclassify as
  targeting and engineer accordingly.
SKIP WHEN: The change is trivially small and low-risk — a one-line fix
doesn't need progressive rollout. Also: purely structural changes (Tidy
or Change) — structural changes don't alter behavior and don't need a
flag to be safe.


<!-- strategy file name: grow-dont-break -->
# Grow Don't Break
TENET: No Shared Fate

1. **step-1.** Classify the change to a public contract as additive or subtractive
   by how it behaves, not by how it looks. Consumers include code that
   implements the contract as well as code that calls it.
   - Additive: new fields, new endpoints, new enum values, new optional
     parameters — when every existing consumer that relies only on what
     the contract promises keeps working unchanged.
   - Subtractive: removing, renaming, narrowing types, changing the
     meaning of what exists — including adding a field that alters the
     behavior of existing ones, or adding something existing consumers
     must now supply: a required input for callers, or a member for
     implementers.
   - Bad: calling a new `priority` field additive when it changes how
     the existing `status` transitions work — no field was removed, but
     the meaning of an existing one changed.
2. **step-2.** Apply additive changes directly — they cannot break existing consumers.
   A consumer that doesn't know about a new field ignores it; a consumer
   that doesn't call a new endpoint never notices it.
3. **step-3.** When a change appears subtractive, add the new version alongside the
   old. The old version continues to work — for now.
   - A rename becomes a new field plus deprecation of the old.
   - A behavior change becomes a new endpoint with the new behavior.
   - A type narrowing becomes a new stricter type alongside the original.
   - A member every implementer must supply goes on a new contract that
     extends the old; existing implementers keep satisfying the old one.
   - Good: consumers of the old version notice nothing while the new one
     exists; such as a renamed field added beside the old one, or a v1
     endpoint kept as a thin wrapper that calls v2 and maps the response
     back to v1's shape.
4. **step-4.** For internal contracts (you control all consumers): grow then
   subtract — migrate every consumer to the new version, then remove
   the old.
   - Ordering matters: add new, migrate consumers, remove old — never
     remove before all consumers have moved. This is the Tidy or Change
     pattern: structural addition and behavioral migration as separate
     steps.
   - No deprecation period needed because you can change both sides.
   - When migration spans multiple PRs, track the phases explicitly so
     the old version isn't forgotten.
   - Good: the old version is removed only after its last consumer has
     moved; such as add, migrate, and remove within one PR, or the new
     version behind a flag, made the default once every consumer uses it,
     then the flag removed along with the old path.
5. **step-5.** For external contracts (library consumers, API clients you don't
   control): deprecate rather than break. Mark the old version as
   deprecated, document its replacement, and let it continue to function.
   - When the deprecated field isn't load-bearing for consumers, the wire
     contract can hold — a field that returns empty data isn't broken at
     the protocol level, even though the business meaning changed.
   - When consumers depend on the field's value for display or logic,
     step 3 applies instead: add a new field with the new meaning, keep
     the old field returning its documented value.
   - Accumulate deprecations until the maintenance cost justifies a major
     version that batches the removals.
   - Security vulnerabilities require urgent action — contact affected
     consumers, coordinate a timeline, and prepare to break. Most
     security issues aren't immediate shutdowns but "fix as quickly as
     possible so we don't have to shut down." Act in conjunction with
     those who depend on you, not unilaterally.
6. **step-6.** For planned major versions: announce the timeline before the break,
   provide migration guidance, and give consumers enough runway to move.
   A single deprecation rarely justifies a major version — batch when
   the accumulated maintenance cost exceeds the migration cost consumers
   will pay.

OUTCOMES:
- Additive changes never break existing consumers — internal or external.
- Internal subtractive changes follow grow-then-subtract: the new version
  is available before the old is removed, and removal happens promptly
  after migration.
- External subtractive changes only appear at major version boundaries,
  where consumers explicitly choose to upgrade — except security fixes,
  which are coordinated urgently with affected consumers.
- Deprecated elements have a documented replacement and a removal timeline
  before they disappear.

MISAPPLICATIONS:
- Treating internal callers as external consumers — deprecation
  periods and version management for code you control. Internal
  contracts use grow-then-subtract: add, migrate, remove.
- Treating external consumers as internal — "we'll just tell them
  to update" — breaking consumers without a version boundary.
- Accumulating deprecated features forever without a removal plan —
  growth without pruning becomes bloat.
SKIP WHEN: Early prototyping before any consumer depends on the contract —
internal or external. Once a consumer exists, the contract is a promise.
Also: purely internal changes within a single package with no callers
or implementers beyond it — there's no contract to grow or break.


<!-- strategy file name: intentionally-public -->
# Intentionally Public
TENET: Structure Is Intent

1. **step-1.** Default to unexported — new code starts without public access.
2. **step-2.** Promote to public only when a consumer outside the package has a concrete, current need.
3. **step-3.** Before exporting, evaluate the boundary: does this symbol belong in the package's contract, or is a caller reaching into an implementation detail?
4. **step-4.** When a caller needs an unexported detail, treat it as a design signal — restructure the boundary or introduce an internal package rather than promoting the detail to the public contract.
   - Good: the caller gets what it needs while the detail stays out of the public contract; such as an internal sub-package your own code and tests can import, or a reshaped boundary where the caller uses a public operation instead of the detail.
   - Bad: exporting an internal helper as-is because one caller asked for it, without asking whether it belongs in the contract.
5. **step-5.** Shape the exports into a coherent surface — the public API should read as a description of what the package does, not a grab-bag of what callers happened to need.
   - Bad: a package exporting `ParseHeader`, `ValidateChecksum`, and `WriteAuditLog` because three different callers each needed one function.
6. **step-6.** When a consumer is removed or refactored, check whether exports can be demoted back to private.

OUTCOMES:
- The package's exported symbols, read as a list, describe its purpose.
- No exported symbol exists without a current external caller.
- Adding internal functionality does not change the public surface.

MISAPPLICATIONS:
- Minimality without coherence — making everything private and
  exporting piecemeal on demand, without shaping the surface. Five
  unrelated functions that happen to be needed, rather than an API
  that communicates what the package is for. This is step 2 without
  step 5.
SKIP WHEN: The package is a leaf with a single consumer that will always
need most of what's inside. Also during early prototyping when boundaries
are still being discovered — but revisit before the design stabilizes.


<!-- strategy file name: isolated-test-execution -->
# Isolated Test Execution
TENET: No Shared Fate

1. **step-1.** Scope each test's state under a unique identity. Create a fresh user,
   tenant, or document — whatever the system naturally partitions by — and
   run all test operations within that scope. When no natural scoping
   identity exists (global configuration, system-level settings), use a
   unique namespace or key prefix.
   - Good: everything the test reads or writes sits under its own
     identity; such as a fresh tenant whose documents only that test
     queries, or a unique key prefix on a global setting.
   - When the natural scope isn't obvious: list the entities the test
     creates or modifies, identify which entity other operations are
     queried through, and scope under that entity.
2. **step-2.** Use factories for test setup, not fixtures or shared state. Each test
   calls a factory that creates its scoped identity and any required
   state. Factories are invoked per-test — no package-level mutable
   variables, no suite-level setup, no test-file-level initialization
   that produces mutable state shared between tests. (Package-level
   constants and read-only configuration are fine — shared immutable
   state doesn't create coupling.)
   - Bad: a user created once in suite setup that several tests
     modify.
3. **step-3.** Default factories to deterministic, production-realistic data. Given
   the same scoped identity, the factory should produce the same state
   every time — realistic field values, correct relationships,
   production-appropriate defaults. Not zero values, not random data,
   not placeholder strings. When a test needs a specific value, it
   overrides that field explicitly — the override is the only thing
   that differs from the factory default, making the test's intent
   visible at a glance. Secondary unique fields (emails, slugs) should
   incorporate the scoped identity from step 1 to prevent collisions
   across tests.
   - Bad: every user gets `Name: "test"`; two properly scoped tests
     still collide on a unique email.
4. **step-4.** Validate parallel safety. Tests must pass when run concurrently with
   arbitrary other tests, on a database containing arbitrary other test
   data. If a test fails only when run alone (requires a clean database)
   or only when run with specific other tests (data collision), the
   scoping from step 1 is incomplete.
   - When a parallel failure occurs: identify which data the failing test
     reads or writes that isn't scoped under its unique identity, and
     scope it.
   - Clearing the database before a test run is fine — it resets
     accumulated data without affecting per-test isolation. Do not clear
     between individual tests or after a run — inter-test clearing is
     infrastructure isolation (not data scoping), and post-run data is
     valuable for debugging failures.

OUTCOMES:
- Each test operates within its own scoped slice of shared infrastructure
  — no test can observe or affect another test's data.
- Given the same scoped identity, test factories produce the same state
  on every call — test-specific overrides are explicit and visible in
  the test.
- No package-level mutable variables exist in test files.
- Tests pass regardless of execution order, in parallel, on a database
  with existing data.

MISAPPLICATIONS:
- Infrastructure isolation instead of data scoping — a factory that
  creates "isolated" state but relies on a clean database to avoid
  collisions. The isolation is through infrastructure (empty DB per
  test), not data scoping (unique identity on shared infrastructure).
- Random data for variation — non-deterministic factory data
  introduces non-deterministic failures, and every debugging session
  starts with "what data did the factory produce this time?" instead
  of "what did my code change?"
SKIP WHEN: Tests that don't share mutable infrastructure. Computation
tests have no external state; coordinator tests replace all collaborators
with per-test doubles (see Unit Testing strategy). This strategy applies
when tests share real infrastructure — databases, caches, queues — and
need data-level isolation.


<!-- strategy file name: parameterized-test-structure -->
# Parameterized Test Structure
TENET: Highlight the Difference

1. **step-1.** Prefer individual tests for 1-2 cases. When 3+ cases exercise the
   same operation with different inputs, parameterize.
   - The test: could a single test body handle every case without
     conditionals? If cases need fundamentally different setup or
     execution, they're separate tests, not one table.
2. **step-2.** Define every field in every case — inputs, expected values, and a
   case name that describes the situation and expected outcome. No
   implicit defaults, no omitted fields. The cases form a scannable
   grid where differences between cases jump out.
   - Case names describe the situation and expected outcome — they
     read as sentences and serve as specifications. "expired token
     returns authentication error" not "test3" or "error case."
   - Bad: a case that leaves out `expectedError` because it is empty;
     it looks like a case that set it empty on purpose.
3. **step-3.** When assertion logic varies between cases, encode the difference
   as an assertion function — each case carries its own assertion
   and the test body calls it uniformly.
   - When it's unclear whether assertion differences warrant a
     function: if the assertion can be parameterized as expected
     values (step 2), prefer that. If the assertion needs different
     logic (error check vs value comparison vs side-effect
     verification), use an assertion function. When still unclear,
     ask: would removing the assertion difference make two cases
     identical? If yes, the difference belongs in an assertion
     function.
   - Success and error cases can share a table when they share the
     same input structure. The assertion function is what varies,
     not the shape of the case.
4. **step-4.** Write a single test body that executes identically for every case.
   No conditionals. The body is a template; the cases are the data.

OUTCOMES:
- Case names read as specifications — scanning the case list reveals
  what behaviors are tested.
- All fields are visible in every case — a reviewer sees what differs
  without scanning boilerplate.
- The test body contains no branching logic.
- Each case failure is independently identifiable by its scenario name.
- Adding a new case requires only adding data, not changing code.

MISAPPLICATIONS:
- Conditional logic in the test body — a table where the body still
  branches on case fields. `if tc.expectError` or `switch tc.mode`
  hiding which path executed.
- Cramming dissimilar cases into one table — cases with
  fundamentally different setup forced into shared structure, hiding
  complexity instead of highlighting differences.
- Omitted fields via language defaults — cases that look identical
  when they differ because zero-value defaults hide meaningful
  distinctions.
SKIP WHEN: 1-2 cases — individual test functions are clearer. Cases
that don't share a single code path — they're separate tests.
Coordinator tests where each case tests a different collaborator's
failure — the Unit Testing strategy's N+1 pattern gives these their
own structure.


<!-- strategy file name: public-api-surface-testing -->
# Public API Surface Testing
TENET: Be Your Name

1. **step-1.** Position tests outside the package boundary — they interact through
   exported symbols only, the same way external consumers would.
   - Good: the test reaches the package only as a caller can; such as
     passing real values to an exported function and checking what it
     returns, or handing test doubles to a coordinator through the
     constructor a real caller uses.
   - Bad: a test that calls an unexported helper to check its result.
2. **step-2.** When a test can't exercise behavior through the public surface,
   classify what it needs to reach:
   - The behavior belongs in the package's contract but isn't exported →
     the surface is too narrow. Widen it.
   - State setup with no public path → add a construction or
     configuration entry point.
   - Complex internal algorithm → extract to an internal sub-module with
     its own testable surface.
   - When unclear → catalog what the test reaches for, separate behavior
     from mechanism, present the classification for review.

OUTCOMES:
- Tests compile without importing unexported symbols — the boundary is
  enforced mechanically, not by convention.
- Tests depend on what the package declares (its exports), not how it
  works internally — renaming private functions or reorganizing internals
  doesn't break any test.
- When tests couldn't reach behavior through the public surface, the
  resolution was a design change — not a test-only export.
- Tests exercise the package's behavior without reaching past its
  exports — the surface is sufficient to validate what the package does.

MISAPPLICATIONS:
- Exporting internals solely for tests — `ExportedForTest` functions
  or test-only flags that pollute the public surface to route around
  API gaps.
- Refusing the internal sub-module escape hatch — when complex
  internals genuinely need direct testing, forcing circuitous tests
  that exercise them through awkward public paths instead of
  extracting a testable sub-module.
SKIP WHEN: The package is itself an internal sub-module — it exists
specifically to be directly testable by its parent's tests.


<!-- strategy file name: recorded-old-forms -->
# Recorded Old Forms
TENET: Consistent Beats Correct

1. **step-1.** Keep one conventions record for the codebase, in
   `.bjornstack/conventions.md`, and in it an entry for each old form
   the code stays on deliberately while a better one exists: what the
   code uses, why, and what would trigger the move. For example:
   "serializer v1, not v2: v2 changes wire output; move when we do a
   full pass."
2. **step-2.** When work meets an old form, take the first case that fits:
   1. The record has an entry for it: follow the entry, hold new code
      to it, and suggest no migration, in delivery and in review, even
      if the form is at odds with another tenet.
   2. There is no entry: keep using the old form unless it breaks
      another tenet, add the entry, naming any tenet the form breaks,
      and ask the owner once whether to keep it or move; for a form
      that breaks another tenet, suggest fixing it everywhere. A
      reviewer asks the author to add the entry.
3. **step-3.** In a periodic review of the codebase or system, go through the
   record and raise each entry whose trigger has fired, or, for an old
   form, where the better form is now worth migrating to in one go,
   with what the move changes. A migration moves every use and removes
   the entry.

OUTCOMES:
- Every old form the code stays on deliberately has an entry naming
  what, why and the trigger.
- Delivery reports and reviews of single changes suggest no migration
  for a form that has an entry.
- Each migration proposed covers every use of the old form, states
  what the move changes, and comes from the periodic review or from
  the owner's answer to a new entry.

MISAPPLICATIONS:
- Treating an entry as a to-do: an agent working on a feature
  migrates the package it touches because the record says a better
  form exists.

SKIP WHEN: The better form is adopted across the whole codebase in the
change that introduces it, so no old form remains to record.


<!-- strategy file name: say-it-once -->
# Say It Once
TENET: Be Your Name

1. **step-1.** Leave alone what a public name's documentation tells its callers —
   what it does, takes, returns, and how it fails — even when it repeats
   the name. Callers read it instead of the code. A precondition the
   caller must meet is a rule, and a sentence about internals the caller
   can't observe isn't for callers: sort both. Sort everything else, in
   comments and in design documents, one claim at a time, taking the first
   bullet that fits:
   - A rule the code relies on but doesn't check — the caller holds a
     lock, a value is already normalised, another component never does X,
     a field stays because old clients still read it. This includes rules
     written in a caller's documentation: continue at step 4.
   - History that no longer explains the code, or a plan — what it
     replaced, what's left to do: move history to the commit message and
     plans to the issue tracker.
   - Reasoning that would survive a rewrite with the same behaviour — what
     the feature must do and why: continue at step 2.
   - Anything else is about this implementation — why this structure, this
     value, this order: continue at step 3.
2. **step-2.** Feature reasoning: keep it once, in the feature's design document, and
   keep the document to that. Code that exists because of a requirement
   states it in a sentence where it matters; point to the document only
   when a reader needs more than that sentence.
   - Good: reasoning that survives a rewrite with the same behaviour;
     such as "typing must not lag on files of a few hundred kilobytes",
     or "one loop owns every open document; nothing else touches one
     directly".
   - Bad: the design document says the gap grows by doubling, at least
     64 slots.
3. **step-3.** Implementation reasoning: keep it in the code, where the reader is when
   they need it.
   1. Delete what the code already says. If the code can't be read without
      it, rename until the name says it.
   2. Say the rest in a sentence at the point of use: why this value, why
      this line is written the non-obvious way, which obvious alternative
      was rejected and why that still holds.
      - Good: the why, in one sentence where the reader needs it; such
        as "doubling keeps inserts cheap; 64 stops small files
        regrowing every few keystrokes" on a constant, or a sentence
        naming the rejected rope and why it still loses for edits in
        one place.
   3. When it takes more than a sentence, several places share it, or it
      is about the whole unit (why this data structure), write it once in
      the nearest overview that covers all of them — the function, then
      the type, then the file, then the module. A picture of how the parts
      relate goes there. An algorithm's parts may take short names when an
      overview of a function, type or file defines them and only that
      scope uses them. An overview of internals goes where people changing
      the code read it, not in the documentation callers read.
4. **step-4.** A rule the code relies on:
   1. Make the code enforce it if you can — a type that can't hold a bad
      value, built where the data enters; a check that fails loudly;
      taking the lock inside instead of asking the caller to. Then delete
      the comment. This changes behaviour: make it its own change, with a
      test that the check fires.
   2. When this code can't enforce it, write it where the person who must
      keep it will read it — the caller's documentation for a rule callers
      follow, the code itself for one it relies on internally — saying what
      must hold and what breaks if it doesn't. When the rule spans
      components, each states it where it relies on it, and the feature's
      design document states the decision they all rely on. Where a test
      can catch the rule breaking, write that test.
      - Good: the rule where its keeper reads it, with what breaks;
        such as "takes no locks; two callers at once corrupt the text"
        in a type's documentation for callers, or "kept for v1 clients,
        which still read it" beside a field the code itself keeps.

OUTCOMES:
- Design documents hold only reasoning that would survive a rewrite with
  the same behaviour; nothing in them describes this implementation.
- A reader learns why a value, a structure or a non-obvious line is so
  without leaving the code: from a sentence at that line, or from the
  nearest overview.
- Every short name for an algorithm's parts is defined in an overview
  whose scope holds all its uses.
- Every rule a comment says the code relies on is enforced by the code, or
  is written where whoever must keep it reads, with what breaks — and a
  test catches it breaking where one can.
- No comment repeats the implementation or tells the story of a change.

MISAPPLICATIONS:
- A pointer where a sentence would do — the reader leaves the code for
  something one line could have said.
  Examples:
  - "Why 64: see the design doc, Growth" on a constant, when the reason is
    "doubling keeps inserts cheap; 64 stops small files regrowing every
    few keystrokes".
- A design document that walks through the implementation — the data
  structure, its constants, the order of operations — and goes stale on
  the next refactor.
- An overview that restates every function below it — a second copy of
  the code instead of the picture that ties it together.
- Deleting a rule that still holds — the next person to edit the line can
  no longer see it.
  Examples:
  - Removing "the caller holds the lock" when nothing inside takes it.
  - Moving "kept for v1 clients" to the commit message as history while
    v1 clients still exist.
- Stopping at step 4.2 when 4.1 was possible — the comment says "always
  UTC" or "never empty" and nothing in the code makes it so. A reader
  trusts the comment and the bug sits right next to it.

SKIP WHEN: The code isn't part of the change you're making — this is
tidying done where you work, not a sweep. Also skip instructions to a tool
(license header, lint or compiler directive) and documents written for the
feature's users rather than for the people changing the code.


<!-- strategy file name: scrub-on-entry -->
# Scrub on Entry
TENET: Fail Early and Loud

1. **step-1.** Identify the system boundary — where does external data cross into your domain?
2. **step-2.** Classify each incoming field: acted-on (your code branches on it, computes with it, or stores it as a fact) vs. not-acted-on.
   - Good: the code depends on the value; such as a status it branches
     on, or an amount it stores as a fact.
3. **step-3.** For every acted-on field, define what values are valid — including relationships between fields. The constraints are whatever your domain logic assumes to be true.
   - Good: each assumption the domain makes, written down; such as a
     quantity above zero, or an end date after the start date.
4. **step-4.** Validate all acted-on fields at the boundary. Check each record in full and report every violation, naming the fields it involves, so the caller can fix them all in one round. A failure of the system rather than the input, such as a refused connection, is not a violation: stop checking at once and report only that failure, not the violations found so far.
   - When the input holds many records, report at most 20 of the records in error, or the number the project records in `.bjornstack/conventions.md` to suit who reads the rejection; a project may also stop checking early, between records. Each reported record still lists every violation in it, and a capped rejection must say how many errors it found after checking how many records, and how many it shows, such as "1,200 errors in 5,000 rows; first 20 rows shown" or "25 errors in the first 400 rows, all shown; stopped checking".
   - By default a rejection covers the whole input: no record in it is saved. What is saved, a passing input or the chosen valid records, is saved so that a failure part way leaves none of it saved, such as in one transaction. When an input can hold more than one record, and neither the feature's design document nor `.bjornstack/conventions.md` records the choice, ask the owner whether to save the valid ones and reject the rest, and record the answer in the feature's design document, or in `.bjornstack/conventions.md` when it holds for the whole project; when it is chosen, the reply names the records saved.
   - Bad: an operational failure collected as a violation; such as a
     lookup service refusing the connection while checking row 12's
     product code, the failure recorded against row 12, and every later
     row calling the service again and recording the same failure.
5. **step-5.** Discard fields you don't act on. They aren't part of your domain — don't model what you don't use.
6. **step-6.** Construct a domain object from validated data. After this point, domain logic never questions whether its inputs are valid.

OUTCOMES:
- Domain logic contains no defensive nil-checks, type coercions, or "just in case" defaults for external data.
- Each reported record names every invalid field and the constraint it violated; a capped rejection states how many errors it found after checking how many records, and how many it shows.
- A rejected input saves nothing, unless saving its valid records was chosen and recorded.
- Fields you don't act on are excluded from validation — rejections only fire on things that would actually cause failures.

MISAPPLICATIONS:
- Validating everything — including fields you don't use, turning
  the boundary into a brittle schema check that breaks whenever
  upstream adds a field.
- Scrubbing but using the dirty version — validating at the boundary
  but then passing the raw input to domain logic instead of the
  constructed domain object.
- Re-validating deep inside domain logic "just to be safe" — if
  domain code contains defensive checks for data that crossed a
  boundary, the boundary isn't trusted and hasn't actually scrubbed.
SKIP WHEN: Data you validated on entry to this service and haven't re-read from an external source since. Also skip when your code genuinely doesn't act on any field in the payload — but if you act on even one, scrub it.


<!-- strategy file name: test-data-builders -->
# Test Data Builders
TENET: Highlight the Difference

1. **step-1.** Define a builder per domain type that produces a complete, valid
   instance with production-realistic defaults for every field — not
   zero values, not random data, not placeholder strings. This
   baseline is what all tests deviate from.
   - Bad: a builder whose user has an empty name, so every test sets
     one before use.
   - Each builder instantiation creates new, independent state.
     Nested structures — collections, maps, embedded objects — are
     fresh. No test can mutate another test's data through shared
     references.
   - When the domain type evolves (a field is added, a constraint
     tightens), the builder is the single place where the default
     is updated. Tests that don't care about the change continue
     to work.
2. **step-2.** Organize all builders under a single, well-named entry point per
   project. The entry point provides discoverability — all available
   builders in one place — and the composition reads as a sentence
   describing the test's data: "a user, persisted, with email X."
   - Test doubles (Unit Testing step 3.3) stay in their test file.
     Each consumer depends only on the operations it calls, so its
     double is a few lines, often a single function. Copying one is
     fine.
   - The exception is a stateful double: one for a collaborator the
     code under test calls more than once, where a later call's
     result depends on an earlier one (marks a message read, then
     fetches unread). Fetching, then marking what was fetched, is not
     stateful: no call's result depends on another.
   - A stateful double implements the interface the real
     implementation provides, and lives under the same entry point
     once a second test file in that interface's domain needs it, or
     from the first test outside that domain. It moves only once it
     passes that interface's compliance suite (per Compliance Test
     Suites), since tests in other domains rely on it without
     reading it.
   - Before writing a stateful double, look under the entry point,
     then search the test files for a double standing in for the
     same real implementation. One found in another test file moves
     now; don't copy it.
3. **step-3.** When a builder constructs a related domain object, delegate to
   that object's builder. An order builder that needs a user uses
   the user builder, not inline construction. Defaults stay
   consistent across the dependency chain, and a change to the
   user's defaults propagates automatically.
   - Tests customize composed objects by passing pre-built instances
     as overrides (step 4): "an order, with user (a user, with
     email X)."
   - At build time, the builder resolves relationships between
     composed objects — cross-references, identifiers, and any
     mechanical wiring the domain requires. Tests don't manually
     wire foreign keys.
4. **step-4.** Provide named modifiers for single-field overrides and a
   general-purpose mutation mechanism for one-off adjustments.
   - Each named modifier sets one field to a caller-specified
     value. Tests compose modifiers to express their scenario —
     the combination of modifiers IS the test's intent.
   - When a test needs a field combination that doesn't recur, use
     a mutation function rather than a dedicated modifier. This
     prevents the builder API from growing unbounded with
     single-use methods.
   - Good: the overrides say what the test is about; such as
     `a.User(withEmail("x"))` composing named modifiers, or a mutation
     function for a one-off field combination.
5. **step-5.** Extract named state methods for recurring multi-field overrides.
   When multiple tests need the same cluster of field changes,
   extract a method that applies all related fields together.
   Common categories include lifecycle states ("Persisted",
   "Expired") and business-case states ("Grandfathered",
   "OverLimit") — but name the state for what it represents in the
   domain, not for which category it falls into. State methods
   compose with each other and with single-field modifiers.
6. **step-6.** Declare the builder's edge cases: everything that isn't the happy
   path — invalid, unexpected, or merely quirky values a consumer has
   to handle, or at least be aware of. "Edge cases" is the one name
   for all of them.
   - Each edge case is a named variant built with the modifiers and
     state methods above. A test that needs one specific case calls
     the variant directly.
   - The builder also returns every edge case as a collection of name
     and fresh builder, for tests that must be robust to all of them:
     a `NoEmail` variant shows up as `NoEmail: <the builder NoEmail()
     returns>`. The collection is a convenience for iterating, not a
     second place to define cases. Returning builders lets the caller
     add its own overrides, such as a unique identifier, before
     building.
   - Find them by walking every field and asking what it can hold
     that the realistic default never does. A missing required
     field, empty and absent collections, timestamps in two different
     time zones, data as an older version stored it — these
     illustrate what the walk turns up, not a list to copy.
   - A type with no builder, such as a bare timestamp, still declares
     its edge cases under the entry point, as a collection of name
     and value, once an interface with a compliance suite takes or
     returns it.
7. **step-7.** Use builders for both test input and expected values. The same
   builder that creates setup data constructs the expected object
   for assertions. When a test overrides one field, the expected
   value uses the same builder with the same overrides — making the
   assertion highlight exactly what the operation should have
   changed.

OUTCOMES:
- Each test's setup shows only the fields relevant to its scenario,
  and builder composition reads as a sentence describing the test
  data — everything else is the builder's default.
- A bare builder call with no overrides produces a complete,
  production-realistic instance — each call creates a new,
  independent object, and overrides represent intentional deviations,
  not compensations for incomplete defaults.
- When a domain type gains a new field, one builder update absorbs
  the change — no test shows additional setup noise for fields it
  doesn't care about.
- Named state methods describe domain concepts ("Persisted",
  "Expired", "Grandfathered"), not field combinations — reading a
  test reveals intent, not mechanics.
- Every builder declares its edge cases by name, and its collection
  of them always matches the named variants — a test reaches every
  known edge case through one call.
- Assertions use the same builders as setup, making each assertion
  highlight exactly what the operation changed.
- No test file holds a copy of another file's stateful test double —
  one used by a second test file in its interface's domain, or
  outside that domain, lives under the entry point and passes its
  compliance suite.

MISAPPLICATIONS:
- Incomplete defaults — a builder that requires callers to set most
  fields before use because the defaults aren't realistic enough to
  stand alone. Every test still specifies five fields, just through
  a different API.
- Premature extraction — a builder for a type used in only one test
  within the same domain, adding indirection without earning the
  "highlight the difference" benefit.
- Test-specific state methods instead of domain states —
  "ForTestUserCreation" instead of "Persisted." State methods should
  name what the domain recognizes, not what a specific test needs.
SKIP WHEN: Types with few fields where inline construction already
highlights the difference (a coordinate with x and y). Or a type
constructed in only one test file within the same domain — until a
second file needs it or it's needed cross-domain, inline construction
is sufficient.


<!-- strategy file name: testing -->
# Test Layer Selection
TENET: Don't Fly Blind

1. **start-from-walking-skeleton.** Start from the walking skeleton. The first test for a new feature or
   boundary proves the path works end-to-end — a request enters through
   its public interface, passes through coordination, and produces a
   result. This is a black box integration test.
   - Good: the test enters through the public interface and reaches a
     result through the real wiring; such as an HTTP request to an API,
     or a command run against a CLI.
2. **push-tests-down.** Push tests down to the cheapest layer that catches the failure. Unit
   tests are fast and precise — if a bug can be caught by testing a
   function in isolation, don't test it through an integration test.
   Integration tests are slow and broad — reserve them for behavior that
   unit tests can't see.
   - Good: the test sits at the cheapest layer that sees the failure;
     such as a unit test for a rounding error in a price calculation,
     or an integration test for a handler that is wired to the wrong
     collaborator.
   - Bad: an integration test for every input variation of a pure
     calculation.
3. **layer-by-what-you-verify.** Select the layer by what you're verifying. Unit tests and black box
   integration tests apply to nearly every project. Contract and
   end-to-end tests are adopted per-project based on need; decide at
   setup which ones the project adopts, and record that choice in
   `.bjornstack/conventions.md`.
   - Logic and computation → unit test (per Unit Testing strategy).
   - Behavior as consumers see it → black box integration test. Test
     through the public interface (HTTP for an API, browser for a UI,
     commands for a CLI). Everything outside the service boundary is stubbed —
     this verifies our behavior, not theirs.
   - Agreements with external parties → contract test. Either validate
     a contract provided by an external party, or provide consumer-driven
     contract tests for what we depend on. If we provide something for
     others, validate our integration per their contracts as well.
   - Full flows with all real dependencies → end-to-end test. Nothing
     stubbed — the system talks to real services, real databases, real
     third-party APIs. Runs against production or a non-prod environment
     that mirrors production's dependency graph.
4. **budget-each-layer.** Budget each layer differently. Black box integration tests: one happy
   path and one unhappy path per boundary — they're slow, so each must
   earn its place. Contract tests: cover what we actually use and depend
   on. End-to-end tests: major flows and areas with the most risk. The
   balance requires judgment — when unclear, ask what failure would be
   most expensive to miss, and test that path.
5. **escaped-bug-lowest-layer.** When a bug escapes to a higher layer, add a test at the lowest layer
   that would have caught it. A production bug that a unit test could
   catch becomes a unit test, not another integration test. If no lower
   layer could catch it, the bug is genuinely about integration — add
   the test where it's visible.
   - Bad: a production bug in a pure function fixed with another
     integration test.

OUTCOMES:
- Every new feature has at least one black box integration test proving
  the path works before unit tests are written underneath.
- Each test exists at the cheapest layer that can catch its failure class.
- Black box integration tests stub everything outside the service boundary.
- Bug fixes include a test at the lowest layer that would have caught
  the bug.

MISAPPLICATIONS:
- Unit tests only, no black box integration test proving the wiring —
  all the parts work in isolation but the system doesn't work.
- BB integration tests for everything because "it's more realistic" —
  a slow, brittle suite where failures don't localize and every
  investigation starts with "which layer broke?"
SKIP WHEN: The code is a pure library with no integration boundaries —
unit tests are the only layer that applies, and the Unit Testing strategy
covers it directly.


<!-- strategy file name: testing__black-box-integration -->
# Black Box Integration Testing
TENET: Don't Fly Blind

1. **enter-through-public-interface.** Enter through the public interface. Identify how consumers interact with
   the system — HTTP endpoints, browser interactions, CLI commands. The test
   sends a request through that interface and asserts on what comes back. No
   calling internal functions or importing internal packages.
   - Good: the test reaches the system only as a consumer does; such
     as an HTTP request to the orders endpoint, or a CLI command run
     and its output read.
   - Bad: seeding an order through the repository package before
     calling the endpoint.
2. **real-inside-stub-outside.** Run real internal components, stub everything outside the service
   boundary. The service's database, cache, sidecar workers, and
   background processors run for real. Other services, third-party APIs,
   and managed infrastructure are stubbed or replaced with local
   equivalents. The line: if it deploys as part of this service, it's
   real; if it's across a service boundary, it's stubbed.
   - Good: real if it deploys with this service; such as the
     service's own database and workers running for real, or a queue
     replaced by a local equivalent like localstack.
   - Bad: the suite needs another service running because the same
     team owns it, though it deploys separately.
3. **scope-data-per-test.** Scope each test's data for parallel execution. Each test creates its
   own isolated slice and operates entirely within it. Tests must not
   assume an empty database or depend on data from other tests. The
   Isolated Test Execution strategy provides the full technique.
   - The natural scope is usually a user, tenant, or document — whatever
     the system already partitions by.
   - When no natural scoping identity exists (global configuration,
     system-level settings), use a unique namespace or key prefix per test.
4. **organize-by-feature.** Organize tests by feature, not by implementation. Each test file or
   group maps to a user-visible capability ("checkout," "user
   registration"), not to an internal module.
   - When grouping is unclear: list the endpoints or commands involved,
     look for shared nouns (the resource or concept they operate on), and
     name the group after that concept.
   - Present the grouping for review if the concept isn't obvious.
5. **one-happy-one-unhappy.** Budget one happy path and one unhappy path per feature boundary. The
   happy path proves the full stack works for the core scenario. The
   unhappy path proves the system handles the most important failure mode
   a consumer would hit.
   - When unclear which failure to test: list the failure modes a consumer
     could hit at this boundary, rank by blast radius (data loss > wrong
     result > degraded experience > cosmetic), and test the top one.
   - If ranking is ambiguous, present the top two candidates with their
     blast radius reasoning for review.

OUTCOMES:
- Every feature boundary has at least one test that exercises the full
  path through the public interface with real infrastructure.
- External services are stubbed — test failures indicate our system is
  wrong, not that an external service is down.
- Tests produce reliable signal under parallel execution — no false
  failures from data collisions between tests.
- Tests survive internal refactoring — reorganizing packages or renaming
  internal functions doesn't break tests that only touch the public
  interface.
- New integration tests are justified by a new feature boundary or a bug
  that no lower layer could catch — not by new internal complexity.

MISAPPLICATIONS:
- Testing every code path through BB integration tests because "it's
  more realistic" — a slow, brittle suite where failures don't
  localize.
- Importing internal packages to set up state — coupling the test to
  implementation structure and losing the black box constraint.
- Stubbing the database to "make tests faster" — losing the signal
  that queries, migrations, and constraints actually work.
SKIP WHEN: The code is a pure library with no integration boundaries —
unit tests via the Unit Testing strategy are the only layer that applies.


<!-- strategy file name: testing__contract -->
# Contract Testing
TENET: No Shared Fate

1. **step-1.** Classify the direction: are you consuming an external party's service,
   or providing a service that others consume? Both directions can apply
   to the same boundary.
   - Consuming: continue at step 2.
   - Providing: continue at step 3.
   - Bad: one suite that mixes your assumptions about a service you
     consume with another service's assumptions about you.
2. **step-2.** Consumer-side (we depend on them):
   1. Identify what you actually use — the specific endpoints, fields,
      and behaviors your code relies on. Not the full API surface.
      - Good: the expectations start from your code's actual calls, not
        from their docs; such as the two fields your handler reads from
        a response, or an error status your code retries on.
      - Bad: a test for every endpoint in the provider's documentation,
        including ones your code never calls.
   2. Encode those expectations as tests that run against a stub of the
      external service. These tests verify your assumptions, not their
      implementation.
   3. When the external party publishes a contract artifact (schema,
      spec), validate your expectations against it. When they don't,
      your consumer tests serve as the living spec — drift surfaces
      when integration or production signals show a mismatch.
3. **step-3.** Provider-side (they depend on us):
   1. Collect contracts from consumers — the expectations they've
      encoded about your service's behavior.
   2. Run those contracts against your actual implementation as part
      of your test suite.
   3. A failing consumer contract blocks the change — you're about
      to break a consumer.

OUTCOMES:
- External dependencies are tested without requiring the external service
  to be running.
- Contract test failures identify which party's expectations changed,
  not just that "something is broken."
- Provider-side changes that would break consumers are caught before
  release.

MISAPPLICATIONS:
- Mirroring the external service's full API surface instead of
  covering only what you actually use — a maintenance burden that
  tracks their API evolution, not your needs.
- Treating contracts as a substitute for BB integration tests —
  contracts verify agreements hold, not that your code handles the
  responses correctly.
SKIP WHEN: The external dependency is fully under your control (same
team, same deploy pipeline) — a black box integration test covers the
boundary directly without needing a contract layer.


<!-- strategy file name: testing__outside-in-loop -->
# Outside-In Development Loop
TENET: Many More Much Smaller Steps

1. **step-1.** Write the happy path integration test. Before any implementation
   exists, write a black box integration test that exercises the
   feature's success path through its public interface. This test
   fails — the feature doesn't exist yet. The failing test defines
   "done."
   - Good: the test enters where a user would, through the feature's
     entry point; such as an HTTP request to the handler, or a message
     published to the consumer's queue.
2. **step-2.** Write coordinator tests. The integration test implies a top-level
   coordinator. Write unit tests for it first, mocking every
   collaborator. Each mocked collaborator is a contract: "I need
   something that does this." Interfaces emerge from the coordinator's
   needs, not from speculation about what computation will be required.
3. **step-3.** Implement the computation that collaborators demand. Write unit tests
   for each computation node, then implement it. Computation only
   exists because a coordinator wants to collaborate with it. Errors
   propagate mechanically — every error is returned, never ignored, but
   no effort goes into user-facing messages or graceful degradation.
   - Bad: a node that catches a collaborator's error and
     turns it into a friendly message during the happy path.
4. **step-4.** Run all tests after each unit is complete, including the outer
   integration test. The integration test may still fail, but the
   failure message changes as more pieces connect. A changing failure
   message is progress signal. When the integration test goes green,
   the happy path is done.
5. **step-5.** Design the unhappy path. Review the feature for failure scenarios
   that need intentional handling — user-facing error messages, graceful
   degradation, designed error responses. If the mechanical propagation
   from the happy path is acceptable, the feature is done. If a failure
   scenario needs designed behavior, write one integration test that
   proves errors reach the user through the full stack, then run steps
   2–4 again.
   When an existing test already covers the same failure scenario,
   prefer reusing it over adding a new one.
   - Good: the failure scenario gets one integration test, not one per
     cause; such as a new test that the user sees a designed error when
     the fraud service is unreachable, or an existing failure test
     whose data is tightened to sit just outside a new boundary.
   - If the "error handling" introduces new business logic (new
     thresholds, fallback behaviors, alternative flows), it's a
     separate feature — give it its own loop from step 1.
   - Bad: adding "let payments under $5 through when the fraud service
     is down" as the payment feature's error handling.

OUTCOMES:
- The integration test exists before any implementation code.
- Coordinator tests are written before computation tests — interfaces
  emerge from what coordinators need, not from bottom-up guessing.
- Computation nodes exist only because a coordinator requires them as
  collaborators — no speculative code.
- No error is silently dropped in happy path code — every error is
  returned, even when the response isn't yet user-facing.
- The unhappy path adds intentional error handling as a distinct
  development pass — user-facing messages, graceful degradation, and
  recovery logic are features, not afterthoughts.
- One unhappy path integration test per feature boundary — the
  coordinator's unit tests cover consistent error handling across
  collaborators.

MISAPPLICATIONS:
- Write-then-forget — writing the BB integration test, then building
  the entire feature in one pass, then running the integration test
  at the end. The loop's value is the frequent check against the
  outer test, not just writing it first.
- Bottom-up construction — starting from the computation leaves and
  building up, forcing you to guess at interfaces rather than
  discovering them from what the coordinator needs.
- Skipping the unit test layer — the BB integration test defines
  what needs to exist, then implementation jumps straight to making
  it green without coordinator and computation tests driving the
  internal design.
SKIP WHEN: The change is a bug fix where the failing test already exists
(a regression test) or a pure refactoring where existing tests define
the contract. The loop applies to new feature development, not to all
test-driven work.


<!-- strategy file name: testing__unit -->
# Unit Testing
TENET: Compute or Coordinate

1. **step-1.** Classify the code under test: does it call other objects and pass data
   between them? If classification is unclear, the code is likely mixing
   concerns — refactor until it classifies cleanly.
2. **step-2.** Computation (no collaborators):
   1. Test with real inputs and outputs — no mocks, no test doubles,
      even for other pure functions it calls. The function's
      signature and types define the test surface.
      Every test spells that signature out, so check its values are
      cohesive. Three or four are fine; past that, they usually
      describe something in the domain worth naming — pass that. The
      number prompts the question; it is not a limit. Pass what the
      function works on: nothing much bigger than it uses, and nothing
      invented for this one call.
   2. Cover the meaningful input space: valid cases, boundary conditions,
      and error cases. Each test verifies a return value or side effect
      directly.
3. **step-3.** Coordination (calls collaborators):
   1. List the direct collaborators — the objects the coordinator calls
      directly, including what starts its work, such as a timer or a
      queue it waits on. Ignore their transitive dependencies. If a
      coordinator has more than four, look for domain concepts hiding
      in the collaboration — two or more objects often form a cohesive
      whole that could become a single dependency.
   2. **collaborators-received-set-up.** Verify every collaborator is received fully set up, not created.
      If the coordinator constructs its own dependencies, reads
      global state, or calls package functions that do real work —
      I/O, or domain logic with branches — those are hidden
      collaborators: they can't be replaced in tests. A value built
      inside one call only to fit its data to an interface the
      coordinator doesn't own may not be one; Rationale, "Signatures
      that say what they work on", says when. Diagnostic logging
      and metrics, unlike audit records the work requires, are
      another accepted exception: passing them through every call
      costs more than it gives, so they are not collaborators and
      stay out of the count, the doubles and the N+1 tests.
      For each data value in its signature, ask what it is for. One
      the coordinator acts on — a request, a message, an order its
      caller loaded, and anything that comes with it, such as a
      format the user picked — is its input. One fixed before the
      call that only says how or for whom to do the work — which
      tenant it serves, how many items to fetch at a time — is chosen
      while setting up the work: build it into the collaborator that
      uses it, so the coordinator never hands it on. Where a value
      travels, as its own argument or inside the
      request, does not change which kind it is. Values one
      collaborator returns and the coordinator passes to another are
      its work, not its signature.
   3. Replace every direct collaborator with a test double. All of them,
      never a subset. Where a double lives, and when to reuse one,
      follows Test Data Builders step 2.
   4. Write N+1 tests: one error-path test per collaborator that can
      fail, plus one happy-path test where all collaborators succeed.
      Each error-path test verifies that this coordinator's own error
      interface is consistent — callers should not need to know which
      internal collaborator failed. User-facing coordinators deliver
      errors appropriately for their context (HTTP status codes,
      user-safe messages), either directly or via a formatting
      collaborator.
   5. If the test count significantly exceeds N+1, or the coordinator
      contains conditionals beyond error checks or a transform that
      needs test cases of its own, it's likely mixing computation into
      coordination — extract the logic.

OUTCOMES:
- Computation tests use real values only — no test doubles.
- Every coordinator's direct collaborators are received as dependencies
  and replaced with test doubles — no real implementations, no hidden
  construction.
- Coordinator test count approximates N+1: one error path per failable
  collaborator plus one success path.
- Coordinator test failures indicate wiring problems, not logic problems.
- Coordinators with more than four direct collaborators are rare, and
  each has been checked for a domain concept that would combine some
  of them.
- Every signature says what its function works on — not much more
  than it uses, and no wrapper made for one call.
- Besides its collaborators, a coordinator takes only the input it
  acts on — no value chosen while setting up the work passes through
  it to reach a collaborator.

MISAPPLICATIONS:
- Mocking transitive dependencies — replacing a collaborator's own
  dependencies instead of only direct ones, creating brittle tests
  coupled to internal wiring two layers deep.
- Mixing mocked and real collaborators — replacing some but not all
  direct collaborators with test doubles, making failures
  uninterpretable (wiring problem vs. logic change in the real
  dependency).
- Splitting a coordinator to hit the collaborator-count heuristic
  when no cohesive domain concept unifies a subset — if all
  collaborators serve the same purpose, bundling them under an
  artificial boundary just moves wiring around without clarifying
  anything.
- Passing more than the function uses — one large value in place of
  the few things the function reads, so the signature no longer says
  what it uses and every caller must build all of it; at its worst, a
  god object. As a rule of thumb, pass a whole object when the
  function reads about half its fields or needs the object itself,
  such as to attach it to another; otherwise pass the fields it
  reads, or what a method it would call returns.
  Examples:
  - `Summarize(state)`, where `state` carries every record the
    program holds.
  - `Invoice(order, customer)`, where the invoice reads the
    customer's name out of fifteen fields and calls
    `customer.BillingAddress()` — pass the name and the address.
- A wrapper made for one call — a type that exists only to carry one
  function's arguments, often repeating fields of a real domain
  object.
  Examples:
  - `Price(PriceParams{Base, Discount, TaxRate, Shipping, Qty})`, when
    callers already hold the quote those values came from.
  - `Rename(RenameFields{ID, Name})` — two values that need no
    wrapper.
  - `Notify(user, message, NotifyOptions{Channel, Urgent})` — flags
    that choose which behavior runs are the problem Earned
    Abstraction step 4 covers; wrapping them only hides it.
- Turning a coordinator's input into a collaborator — what it acts on
  is its input, not part of setting up the work; wrapping it in a
  provider object to keep the signature collaborator-only hides what
  the call is about. A queue the coordinator already waits on is a
  collaborator; a wrapper built to hand over one value is not.

SKIP WHEN: The code is a thin wrapper or trivial accessor where
classification adds ceremony without insight — the test is obvious from
reading the function signature.


<!-- strategy file name: thin-vertical-slice -->
# Thin Vertical Slice
TENET: Many More Much Smaller Steps

1. **needs-slice-zero.** Decide whether the feature needs a slice 0:
   technical groundwork done before any business work starts. Ask
   whether the feature's path needs infrastructure, a runtime or a
   deploy path the codebase has never run, such as a new process, a
   message broker, a new kind of store or a scheduler. A new service
   or project counts: it is a deploy path the codebase has never run.
   When the path needs any of these, plan a slice 0 for what is new.
   A new implementation behind something already wired is ordinary
   new code: there is no slice 0, and the first story is slice 1, the
   feature's walking skeleton. Record the decision in the feature's
   design, and who made it.
   - Good: a slice 0 only for something the codebase has never run;
     such as the first cache server, a kind of store the codebase has
     not used before, or the first scheduled job.
   - Bad: a slice 0 for a new database table. The table is new; the
     database it lives in is already wired.
2. **slice-zero-wires-only.** Limit slice 0 to proving the new thing is
   wired end to end. It is done when it shows the new path working end
   to end, in a way someone can see; how it shows that is open. It
   does no business work: the work the feature exists for starts in
   slice 1.
   - Good: the new path carries something and nothing more; such as a
     message that is sent, received and logged by a worker that does
     nothing else with it, or a new project that builds, deploys and
     answers a health check.
   - Bad: since the message already reaches the worker, slice 0's
     worker also does the first part of the real job.
3. **one-slice-not-split.** Decide how the business work is cut into
   slices. A slice is one story that delivers one thing of value.
   Slice 0 (step 1) and a cut by layer (case 3) are the exceptions,
   each used only when its own condition holds. A vertical slice
   crosses every layer the feature touches; a horizontal slice is one
   layer. Ask of the whole feature, then again of each slice a case
   makes, and take the first case that fits:
   1. It has parts someone can use apart, such as kinds, cases or
      triggers: each part is its own vertical slice, the most wanted
      first.
   2. It is too large to review, and the user does it in several
      actions or it covers many of something: cut it along what the
      user does (ask, wait, receive) or by how much it covers (one
      tenant, then all).
      Each slice still crosses every layer and stops at a point the
      user can see, like a page saying it will reload when the result
      is ready.
   3. It is too large to review and no such cut is left: cut it by
      layer, behind a flag. Nothing reaches the user until the last
      of these slices lands.
   4. Otherwise it stays one slice; for the whole feature, that is
      slice 1.

   Too large to review depends on the work: about 500 changed lines
   for ordinary application code with its tests; about half that for
   code that handles money, security or concurrency; more for
   generated code or test data. When a slice mixes kinds, use the
   smallest; judge other kinds against these. Record the cut in the
   feature's design, and who made it. When the feature is split, mark
   each slice as slice 0, vertical or horizontal, and for each cut
   made because something was too large to review, say why.
   - Good: each slice crosses every layer and ends where the user sees
     something; such as refunds cut into full, partial and exchange,
     with full refunds first, or a slow report cut into asking for it
     and receiving it.
   - Bad: the CSV export of yesterday's orders split into an endpoint
     that returns an empty file and a later slice that fills it. It
     is one part and small enough to review, so it is one slice.
4. **slice-one-useful-sooner.** When step 3 splits the feature, make
   slice 1 the first thing someone can use: the most wanted part, or
   the first thing the user does in that part. It shows use, not just
   wiring, and stops at a point the user can see, even though it does
   less than was wanted.
   It lands sooner than the whole feature would, so you see what works
   before building the rest. When slice 1 is cut by layer, its
   layers are slice 1a, 1b and so on, the practical exception to one
   story per slice, and the last of them is the one that shows use.
   Later slices each add the next thing the user does, or the next part.
   - Good: slice 1 is usable and leaves the rest out; such as reports
     for three kinds of account where slice 1 covers one kind, or a
     report request that ends on a page saying it will reload when the
     report is built, before anything builds it.
   - Bad: slice 1 is only the storage for the feature, and nothing
     anyone can use. This is about the slice, not the changes inside
     it: landing the storage as its own change within a slice, or as
     a horizontal slice when step 3 cuts by layer, is still a valid
     small step.

OUTCOMES:
- A slice 0 exists only for a feature whose path needs infrastructure,
  a runtime or a deploy path the codebase has never run, and it
  contains no business work.
- The feature's design records whether it has a slice 0 and how it
  is cut, and who made each decision. A split marks each slice as
  slice 0, vertical or horizontal, and says why each cut made because
  something was too large to review was needed.
- Slice 0, when there is one, shows its new path working end to end in
  a way someone can see.
- A feature that one slice delivers lands as one slice.
- When a feature has more than one slice, slice 1 is usable by someone
  it was built for, stops at a point they can see, and slice 1, with
  any layers under it, lands before the rest of the feature.

MISAPPLICATIONS:
- A slice 0 in front of ordinary work. The feature follows paths the
  codebase already has, but a setup story comes first anyway, and it
  delivers nothing the next story couldn't have built for itself.
- A slice 0 that grows past wiring.
  Examples:
  - The first piece of business work rides along because the path is
    already there.
  - Every layer is set up in full, with routes, settings and helpers
    that nothing passes through yet.
- A feature that one slice delivers, split anyway. Each piece is too
  small to use, and the split only adds stories to review and land.
- A missing split. The request has parts someone could use apart, or
  one part too large to review, and slice 1 carries all of it, so
  nothing is seen working until all of it is done.
- A cut by layer where a cut by part, by what the user does or by
  coverage would do. Each slice is one layer, and nobody can use any
  of it until the last lands.
- A slice 1 cut so thin that nobody can use it: a part that only
  makes sense once the next slice lands, or a first thing the user does
  that ends where they see nothing.

SKIP WHEN: The change is not a feature someone will use, such as a
bug fix or a structural change. Tidy or Change covers how to sequence
a structural change.


<!-- strategy file name: tidy-or-change -->
# Tidy or Change
TENET: Many More Much Smaller Steps

1. **step-1.** Start with the goal — what behavioral change is needed?
2. **step-2.** Read the code that will change. Identify structural obstacles to this
   specific goal — places where the current shape makes the behavioral
   change hard to write, review, or understand in a diff.
   - Good: each obstacle stands in the way of this goal; such as a
     rename that makes the pagination diff clearer, or a function
     extracted so the new behavior has one place to go.
   - Bad: "while I'm here, this other module could use cleanup."
3. **step-3.** Plan the sequence: a tidy changeset for each structural obstacle,
   followed by a behavioral changeset for the actual change. Alternatively,
   change first when you won't know what tidying helps until the new
   behavior reveals the shape.
4. **step-4.** Execute each changeset separately and sequentially — commit one before
   starting the next.
5. **step-5.** In a structural changeset, confirm tests pass without modification — if
   a test needs updating, behavior changed.
   - Good: the test logic stays the same; such as tests that pass
     untouched, or tests whose only edits are references renamed along
     with the type they name.
   - Bad: a tidy changeset that changes an assertion or a test's setup.
6. **step-6.** In a behavioral changeset, limit structural changes to the minimum the
   new behavior requires — any structural diff beyond that should have been
   a separate tidy changeset.

OUTCOMES:
- Before coding starts, the work is decomposed into a sequence of
  structural and behavioral changesets.
- Each changeset is classifiable as purely structural or purely behavioral.
- Reviewers can evaluate structural changes without considering behavioral
  correctness, and vice versa.
- Rolling back a behavioral change does not undo a structural improvement,
  and vice versa.

MISAPPLICATIONS:
- Sneaking behavior into a structural changeset — a "tidy" PR that
  includes a behavioral fix "while I'm in here."
- Burying behavior under structure — a behavioral PR with extensive
  renaming that makes the actual change invisible in the diff.
- The refactoring trap — planning so many tidy steps that the
  sequence becomes a refactoring project that delays the actual
  goal.
SKIP WHEN: The change is trivially small — a one-line behavioral fix that
needs no structural preparation and no structural cleanup. Splitting would
produce two changesets with less clarity than one.


<!-- strategy file name: time-in-tests -->
# Time in Tests
TENET: Compute or Coordinate

1. **how-tests-get-times.** Name what the test must show about time, then pick how the test
   gets its times. Take the first that fits:
   1. The test shows a decision that depends on the time, such as
      whether a trial has ended or which billing period a charge falls
      in. The
      decision is a computation: pass the current time and the other
      times in as data and test it there, with no clock.
   2. The test shows the system acting on data of some age, such as an
      expired coupon refused at checkout. The age comes from data the
      test supplies: an input's own timestamp, or stored state the test
      builds before the system starts. Build that data with fixed
      times and let the system read the real clock.
   3. The test shows behaviour that unfolds as time passes, such as an
      insurance policy across its whole term, a retry schedule, or a
      session expiring while it is open. Control the clock: the test
      sets it and moves it forward.
2. **clock-in-coordination-only.** Read the clock in coordination only. The code reads the current
   time once per piece of work, such as per request, per message or
   per pass of a loop, and passes that instant to every computation
   that needs it, so every decision can be tested as step 1.1 says.
   - Good: computations take the current time as an argument; such as
     a function that picks the overdue invoices given the invoices and
     "now", or a request handler that reads the clock once
     and hands the instant to pricing and to the audit record.
   - Bad: a computation reads the clock itself, so its tests need a
     controlled clock to see one boundary.
3. **fixed-times-far-from-boundaries.** Keep fixed times far from every boundary the outcome depends on,
   and assert on what the age decides, not on values worked out from
   today. When two boundaries sit too close together for a safe
   margin, test that decision under step 1.1 and keep the end-to-end
   test to what fixed data can show.
   - Good: the outcome cannot change whatever day the test runs; such
     as an order from years back checked to show as overdue, or a
     token that expires decades from now checked to be accepted.
   - Bad: a charge made two days ago checked to be in this month's
     statement, which fails on the first and second of each month.
4. **controlled-clock-as-collaborator.** When step 1 sends a test to a controlled clock, the clock enters
   the code as any collaborator does: passed in where the coordination
   is built. A black-box test of time passing builds the program in
   the test, or starts it, with a clock the test controls. A date the
   domain itself defines, such as "run billing as of" or a policy's
   effective date, is input, not a test setting. Nothing in the
   shipped program reads a test setting to change the current time.
   - Bad: an environment variable that the service reads to override
     "now", present in production builds so that end-to-end tests can
     set it.

OUTCOMES:
- Every decision that depends on the time has tests that pass the
  times in as data, with no clock to set.
- No test of data of some age sets the clock; the age comes from the
  data it supplies.
- A clock that tests move forward appears only in tests whose subject
  is time passing, and enters as a collaborator passed in.
- No shipped code path reads the current time from a test setting.

MISAPPLICATIONS:
- A controlled clock or a "now" override added so that a test can see
  one old item, when stored data or an input dated years back would
  show the same thing.
- Fixed data for behaviour whose subject is time passing.
  Examples:
  - A policy's renewal tested with one snapshot per state, so no test
    sees the states follow each other in order.
  - A retry schedule tested by checking each delay alone, never that
    the retries happen in sequence.
- Fixed times close to today, such as "yesterday" or "this week", so a
  test changes outcome depending on the day or hour it runs.

SKIP WHEN: The code makes no decision that depends on the current
time.


<!-- strategy file name: utc-computation -->
# UTC Computation
TENET: Consistent Beats Correct

1. **utc-unless-one-zone-matters.** Every computation that turns a time into a date or a time of day
   uses UTC, unless its result is read against one person's or one
   place's clock, so that someone in another zone would need a
   different answer. Then that zone is an input of the computation,
   times set by that clock are kept as local date and time plus the
   zone's name, and the feature's design document says once which
   zone and why.
   - Good: UTC wherever no one zone's clock is the point; such as log
     files rotating by UTC day for programs and on-call staff in
     several zones, or a daily quota that resets at UTC midnight for
     users all over the world.
   - Good: one clock that matters becomes an input, with the reason
     written once; such as opening hours that follow the shop's zone,
     so "is the shop open now?" takes `Pacific/Auckland` as an
     argument, or a clock fixed by a contract or a law: settlement days
     follow the exchange's city because its rules say so, and invoices
     are dated by the seller country's calendar because its tax law
     does.
   - Good: a time set by a clock is kept as local date and time plus
     the zone's name; such as a meeting set for 09:00 in Auckland next
     March, or a reminder every morning at 08:00, each occurrence
     converted to UTC when it is needed.
   - Bad: the server's own zone decides the date because that is where
     it runs.
2a. **convert-to-utc-on-entry.** Convert every instant to UTC where it enters your code: parsed
   input, values read back from storage, and the clock. Asking the
   clock for the time is reading an input. Values that step 1 keeps
   as local time plus a zone name stay as they are. An input can
   carry when something happened at its source, a different instant
   from when it reached the system; when a feature uses the source's
   time, the design document says which of the two it keeps. Elapsed
   time and timeouts within one process are measured with a monotonic
   clock, one that setting the system time does not move, and its
   readings are not instants and are never converted. A deadline that
   is stored or sent to another process is an instant.
   - Good: every instant is UTC from the moment it enters, whatever its
     source; such as a command that reads the clock, converts the
     result to UTC and passes that on, or `2026-03-02T01:30:00+02:00`
     from a request that becomes `2026-03-01T23:30:00Z` when it is
     parsed.
   - Bad: timestamps are converted to UTC when written to storage, but
     the current time is passed on in the machine's zone.
2b. **keep-offset-people-read.** When a feature shows people, or a rule the design document names
   judges, when something happened on its source's clock, keep the
   offset that time arrived with as a value of its own beside the UTC
   instant, and say once in the design document which times keep it
   and why. Offsets nobody reads that way, such as those on logs from
   servers in several regions, are dropped.
   - Good: an offset people read the time by is kept beside the
     instant; such as a photo's capture time from the camera stored as
     `2026-03-02T07:00:00Z` with `+02:00`, so the album shows it was
     taken at 09:00 where it was taken, or a chat message stamped by
     the sender's phone, so a reader sees it was written at 03:00 on
     the sender's clock.
3. **compute-in-its-zone.** Inside each computation, convert every value into the
   computation's zone before turning it into a date or a time of day:
   UTC, the zone step 1 made an input, for a value kept local the
   zone stored with it, or for a rule step 2 names, the offset kept
   with that value, at that value's own instant only. Never rely on
   the zone a value happens to carry.
   - Good: the computation converts into its own zone itself; such as
     a week-grouping function that converts each entry and the current
     time to UTC, then works out their weeks, or "is the shop open
     now?" converting the current time into the zone it was passed.
   - Bad: the week-grouping function trusts its callers to have
     converted, so the one caller that forgets mixes two zones.
4. **local-time-only-for-people.** Show local time only to people, converted as the last step before
   output, into the viewer's zone passed in, or into the offset step 2
   kept for a time shown on its source's clock. Output that programs
   read is UTC with the offset written out, the instant written in
   the offset step 2 kept, or local time with its zone
   name for values step 1 keeps local.
   - Good: only people see local time without its zone; such as a page
     that shows each entry in the reader's zone while the file behind
     it stores `2026-03-01T23:30:00Z`, or a calendar export that writes
     the Auckland meeting as `2027-03-10T09:00` with
     `Pacific/Auckland`.
   - Bad: a local time is written to a file without its zone and later
     parsed back to compute with.
5. **test-east-and-west.** Test every computation that turns a time into a date or a time of
   day with values from a zone east of the computation's zone and one
   west of it, each at a moment that falls on different dates in the
   two zones.
   - Good: each test's moment falls on different dates in its zone and
     the computation's; such as a week-grouping test in UTC where the
     current time is 00:30 on a Monday at UTC+2, still Sunday in UTC,
     and another at 21:00 on a Sunday at UTC-5, already Monday in UTC,
     or an invoice-dating test in the seller's Stockholm zone with
     `2026-12-31T23:30:00Z`, already the new year there, and
     `2027-01-01T00:30:00+03:00`, still the old year there.
   - Bad: every test builds its times in UTC, so a computation that
     relies on the values' own zone passes.
6. **run-tests-in-other-zones.** Run the tests of every code path that reads the clock and turns
   the result into a date or a time of day with the machine's zone
   set east of UTC and again west of it.
   - Good: the real clock is read under a machine zone on each side of
     UTC; such as the whole suite run twice, with the machine's zone set
     to UTC+2 and to UTC-5, or each clock-reading test setting the
     process's zone to each side before it runs, so a path that leaves
     the clock in the machine's zone fails on the cases step 5 put on
     that side.
   - Bad: the tests and the machine are both set to UTC, so a path
     that never converts the clock passes.

OUTCOMES:
- Every computation that turns a time into a date or a time of day
  uses UTC, or a zone it takes as an input with the reason written
  down once, or, for a rule the design document names, a value's
  kept offset at its own instant.
- Every instant is UTC from the point it enters the code, the current
  time included, unless step 1 keeps it local with its zone name.
  An offset kept beside an instant is a value of its own, kept only
  where the design document says people read the time by it or a
  named rule judges it.
  Durations within one process come from a monotonic clock.
- Changing the zone the inputs carry, or the zone the machine is set
  to, changes no stored value and no computed result, apart from
  values step 1 keeps local, offsets step 2 keeps and the results a
  named rule reads in them, and output for people.
- Local time without its zone name appears only in output for people.
- Every computation that turns a time into a date or a time of day
  has tests on both sides of its zone, and every path that reads the
  clock for one runs under a machine zone east and west of UTC.

MISAPPLICATIONS:
- Converting some entry points and not others. Values from storage
  agree with each other and the clock does not, so the code is wrong
  for a few hours on either side of every boundary and right the rest
  of the time.
- Keeping UTC for a computation whose meaning is local.
  Examples:
  - A "daily" report cut at UTC midnight for users who all live in one
    city nine hours away, so their day ends in the middle of their
    afternoon.
  - A future appointment set by local clock time stored only as UTC.
    If the zone's rules change before the appointment, the stored
    instant no longer matches the time the person chose.
- Dropping an offset people read the time by, such as a photo's
  capture time stored as UTC alone, so the album shows a time the
  camera's clock never read.
- Using a kept offset as a zone, such as adding a day to a time in its
  kept offset to get "the same time tomorrow", which is an hour off
  across a daylight saving change.
- A calendar date with no time, such as a birthday or an invoice date,
  turned into midnight UTC. Shown west of UTC it becomes the day
  before. A date with no time is not an instant and stays a date.
- Durations and timeouts measured as the difference between two
  readings of the system time, in UTC or any zone: elapsed time has
  no zone, and such readings jump when the system time is set.

SKIP WHEN: The code never turns an instant into a date or a time of
day and measures no elapsed time: it only handles calendar dates
that have no time, or passes a timestamp on without reading it.


<!-- strategy file name: whole-object-assertion -->
# Whole-Object Assertion
TENET: Fail Early and Loud

1. **step-1.** Assert against the complete expected object, not selected fields.
   When an operation returns or modifies a structure, compare the full
   result to a fully-specified expected value — every unchecked field
   is a silent failure waiting to happen.
   - Good: every field is either checked or explicitly accounted for;
     such as an exact comparison against a fully specified expected
     value, or a full comparison where a generated ID was captured,
     verified, and substituted (step 2).
   - Bad: asserting only the status and total of an order that has ten
     fields.
2. **step-2.** Make every field in the result deterministic so whole-object
   comparison is possible. Prefer approaches higher in this hierarchy:
   - **Inject a controlled source**: replace the non-deterministic
     source (clock, UUID generator) with one the test controls. The
     expected value uses the same deterministic value. Strongest
     coverage — the exact value is checked.
   - **Capture and verify**: when injection isn't feasible, let the
     real source run. Capture the value from the actual result, verify
     it meets expectations (non-zero, changed from input, within valid
     range), then substitute it into the expected object for
     whole-object comparison. This checks that the value was produced
     correctly *and* that all other fields match.
   - **Zero both sides**: when neither injection nor meaningful
     verification is possible, zero the field on both actual and
     expected before comparison. Assert the field is populated
     separately. Weakest — a bug that produces the wrong value passes
     silently.
   - Can the non-deterministic source be passed as a parameter? If
     yes, inject it. If unclear, check whether the source is created
     inside code you own (inject) or inside a third-party dependency
     (capture or zero). If still unclear, present the tradeoff:
     injection checks the exact value, capture-and-verify checks
     validity, zeroing only checks presence.
   - The test should make the chosen approach explicit. A helper that
     captures, validates, and substitutes in one step prevents the
     "forgot to check it actually changed" failure mode.
3. **step-3.** Construct the expected value with the same builder that created the
   test input (Test Data Builders step 7). Apply only the overrides
   that represent the operation's intended effect — unchanged fields
   carry the builder's defaults.
   - When no builder exists, construct the expected value inline with
     all fields specified. If repeating every field across multiple
     tests creates noise, that's the signal to extract a builder (see
     Test Data Builders).

OUTCOMES:
- Every field is either fully checked or explicitly accounted for — no
  field is silently ignored.
- Non-deterministic values don't prevent whole-object comparison —
  they're controlled at their source or explicitly excluded.
- Deviations between expected and actual are visible whether they occur
  in intended changes or in fields the operation shouldn't have touched.

MISAPPLICATIONS:
- Whole-object assertion on a type with volatile metadata (database
  row versions, system-generated timestamps) without injecting,
  capturing, or zeroing those fields — the assertion is flaky, not
  thorough.
- Asserting on serialized representations (JSON string comparison)
  when the language provides structural comparison — field ordering
  and formatting differences create false failures.
SKIP WHEN: The output shares no structural relationship with the
input — the operation is a transformation between unrelated types, not
a mutation, and field-by-field assertion of the transformed properties
is clearer. Or when only 1-2 fields exist on the type — there's
nothing to silently miss.

