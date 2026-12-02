# No Shared Fate
Units that should be independently testable, deployable, or changeable must not couple through shared mutable state — each operates in isolation so that one's failure cannot silently break another.

- Good: no unit reaches state another unit changes except through
  that unit's contract; such as each test creating its own user and scoping all its data under it
  in one shared database, or a service that owns its tables and gives
  others its data only through its API.
- Bad: two services that must be deployed together because one changes
  the schema of a table the other reads.

VIOLATIONS:
- **shared-state-between-tests.** Shared mutable state between tests — tests that pass individually
  but fail when run in parallel because they both read and write the
  same data.
  Examples:
  - Two tests that share a database row — one's write changes the
    other's expected read, producing non-deterministic failures.
- **shared-state-between-services.** Shared mutable state between services — services coupled through
  a shared data store where one team's changes silently break
  another's.
  Examples:
  - Two services sharing a database where one team's migration breaks
    the other's queries.

WHY: Shared mutable state creates invisible coupling — failures become non-deterministic and root causes become untraceable.

---
<!-- Rationale below — read when creating strategies, reviewing, or
questioning the tenet. Not needed for routine application. -->

## Rationale

When independent things share mutable state, they aren't independent anymore.
They just look independent until one of them changes. Then you get the worst
kind of failure: non-deterministic, unreproducible, and untraceable.

### In testing

Tests must run in parallel. Parallel tests are fast, and fast tests are tests
you actually want to run. But parallel execution requires isolation — and
isolation doesn't mean each test gets its own database. It means each test
scopes its data so it can't collide with other tests.

The practical approach: create a unique user (or team, or document — whatever
the natural scope is) for each test case, and scope all operations under that
identity. Each test works in its own slice of the shared infrastructure, just
like production works with multiple tenants on the same system. If you need to
test what happens the second time an operation runs, reuse that test's scoped
identity — that's intentional shared state within a single test, not accidental
shared state between tests.

Tests that scope their data properly work regardless of what else is in the
database — no pristine empty state required, just like production.

### In services

Services that share a database have shared fate. One team's migration can
break another team's queries. One service's write patterns can degrade another
service's read performance. The fix is service boundaries with explicit
communication — each service owns its data and exposes it through an API or
messages. No reaching into another service's tables.

This is a hard line: services communicate through APIs or messages, not through
shared databases. If two services need the same data, one owns it and the
other requests it. This costs more upfront but eliminates an entire class of
coupling failures.

### In deployment

If deploying service A requires also deploying service B, they have shared
fate. Independent deployability is one of the core benefits of service
boundaries. When services share a database schema, you lose this — schema
changes must be coordinated across all dependent services, which means
coordinated deployments, which means shared fate.

### The "but it's easier to share" trap

Sharing state is always easier in the short term. One database is simpler than
two services with an API between them. A shared test fixture is simpler than
per-test factories. Global state is simpler than dependency injection. But
shared state trades short-term simplicity for long-term coupling, and the
coupling cost grows with the number of things sharing the state. The math
always catches up.

### Growing, not breaking

Rich Hickey's distinction between accretion and breakage applies directly.
When you only make additive changes — new endpoints, new fields, new
capabilities — consumers aren't affected. When you remove something, rename
it, or go back on a previously stated fact, you break a dependency. The
language of "growing" is useful because it's visceral: a system that grows
is a system others can depend on. A system that breaks things is one that
teaches its consumers to fear upgrades.

At the API level, this means public contracts only expand. If a breaking
change is genuinely necessary, semantic versioning (major = breaking)
provides the mechanism — a new major version signals that the contract has
changed and consumers must opt in. The Grow Don't Break strategy makes this
operational.

### Blast radius as a design question

At design time, NSF manifests as a blast-radius question: if this component
fails, what else fails with it? If the answer is "too much," the components
have shared fate. This question applies at every level — from test isolation
(one test's failure shouldn't affect another's result) to service boundaries
(one service's outage shouldn't cascade) to deployment (one team's release
shouldn't block another's rollback).

### Shared immutable state is fine

This tenet is about *mutable* state. Shared configuration, constants,
and read-only reference data are not violations — they can't cause one unit's
change to break another because they don't change. The moment the shared state
becomes writable, No Shared Fate applies.

### Cross-references

- **Fail Early and Loud** (complementary): NSF establishes isolation boundaries;
  FEAL ensures that data crossing those boundaries is validated on entry.
  Isolation without validation lets garbage flow through the boundary contract.
  Validation without isolation means the validated data can still be corrupted
  by shared mutable state.
- **Design for Replay** (complementary): a reaction that reads stored
  events, rather than the producer's tables, shares no mutable state with
  the code that produced them; NSF names the coupling, DfR gives a way to
  avoid it inside one system.
