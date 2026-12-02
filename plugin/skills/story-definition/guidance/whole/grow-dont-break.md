# Grow Don't Break
TENET: No Shared Fate

1. **classify-additive-or-subtractive.** Classify the change to a public contract as additive or subtractive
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
2. **apply-additive-directly.** Apply additive changes directly — they cannot break existing consumers.
   A consumer that doesn't know about a new field ignores it; a consumer
   that doesn't call a new endpoint never notices it.
3. **add-new-alongside-old.** When a change appears subtractive, add the new version alongside the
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
4. **grow-then-prune-internal.** For internal contracts (you control all consumers): grow then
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
5. **deprecate-external-contracts.** For external contracts (library consumers, API clients you don't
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
6. **announce-major-break.** For planned major versions: announce the timeline before the break,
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
