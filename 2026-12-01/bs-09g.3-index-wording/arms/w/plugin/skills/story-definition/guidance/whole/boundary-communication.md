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
