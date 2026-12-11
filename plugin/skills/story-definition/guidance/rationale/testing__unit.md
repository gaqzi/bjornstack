# Unit Testing: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Foundation vocabulary

This strategy establishes the compute/coordinate testing vocabulary that
downstream strategies reference. The classification descends from Jay
Fields' solitary vs. sociable unit tests (*Working Effectively with Unit
Tests*) via Justin Searls' compute-or-collaborate framing — which we adopt
because it names what the code *does* rather than how the test *behaves*.
"Isolated Test Execution" assumes you've already classified code to know
what to isolate. "Public API Surface Testing" assumes you know which side
of the split you're testing. "Earned Abstraction" uses collaborator count
as an extraction signal. Changes to the vocabulary here propagate
everywhere — hold this strategy to a higher coherence bar than most.

### Why all-or-none serves Consistent Beats Correct

Step 3.3's all-or-none rule exists because mixing mocked and real
collaborators makes failures uninterpretable — a failure could be a
wiring problem *or* a behavior change in the real dependency. The
all-or-none rule eliminates that ambiguity: every coordinator test
failure means wiring, every computation test failure means logic.
The consistency makes failures interpretable without investigation.
This is also why it's listed as a MISAPPLICATION above — it's the
most common way the strategy goes wrong in practice.

### Why a plain function first

Step 3.3 keeps each interface small so a plain function can stand in
for it. A test whose doubles are a few lines shows the coordinator
under test; one whose mock setup fills the screen hides it. Where a
plain function falls short, a fake written once keeps each test short;
a mock earns its place only where that fake costs more setup than
the tests it serves.

### The trivial-transform edge case

A coordinator that does `result := svc.Get(id); name := toUpper(result.Name);
svc2.Save(name)` — is `toUpper` computation? Is it a hidden collaborator?

Neither. A trivial inline transform (one operation or a short chain of
them) is still coordination. Its effect is checked where its result goes:
in a call the next collaborator's double was set up for, or in the result
it returns, which the test compares as a whole (step 3.6). If `toUpper`
disappeared or was wrong, the double for `svc2`, set up for the exact
name, would refuse the call — the test already covers this behavior
without separate logic tests. Whether `Save` happened at all is the
question step 3.6 answers.

A transform is computation when checking it needs test cases of its own:
coordinator tests that vary the input only to see what the transform makes
of it. Then it's computation hiding inside coordination: extract it and
name it. The usual causes are branches, error cases, and values combined by
a rule the domain defines, such as a total from quantity, price and tax.
Less obvious ones count too: converting a price to cents needs rounding
cases, and a lookup table needs a case for the missing key. Forcing
extraction of every inline transform violates Practicality Beats Purity: a
chain of operations that needs no cases of its own, such as trimming a name
and lower-casing it, or joining a first and last name, is still a trivial
transform, whether nested in one expression or split across statements:
leave it.

### Coordinators that scrub

A coordinator's collaborator may be responsible for scrubbing — an HTTP
handler that calls a mapper to convert raw input into domain types is
coordinating validation, not performing it. The handler receives a request,
calls a collaborator to scrub it into domain types, then calls services
with clean data. The scrubbing collaborator is tested separately as
computation. The handler's test mocks the scrubber like any other
collaborator and verifies the wiring: raw input goes in, and the
services' doubles are set up for the scrubbed data only.

### Signatures that say what they work on

A signature is what every caller and every test spells out, so it
should say what the function works on. For computation that is its
values: a long list says it in pieces nobody has named, a god object
doesn't say it at all, and a one-call wrapper says it twice — once in
the wrapper and again in the object its fields came from.

Which concept to name depends on what is being built. Pairs of x and
y values might become points, or points might become richer shapes;
that is seldom clear up front, and the name should follow the domain
as it grows rather than be settled in one go.

A coordinator's work is calling collaborators, so its signature should
be its collaborators and the input it acts on. Take a coordinator
that copies new records from a source into a store:
`Sync(source, store, tenant, batchSize, runID)`. Sync acts on the
records the source returns; none of the three values is among them.
The tenant and batch size only say whom to fetch for and how many at
a time, and the run ID only labels what the store writes, so Sync
does nothing with them but hand them on. Built into the source and
the store, they leave `Sync(source, store)`: calls, and checks on
what they return. The tests shrink with it: each builds its doubles
already set up instead of repeating five arguments.

A coordinator may build a value inside one call only to fit that
call's data to an interface it doesn't own, such as adapting what it
reads so the reading stops when the call is cancelled. That value is
part of the call's work, not a collaborator, when all of these hold:

- it holds nothing chosen while setting up the work;
- nothing keeps it after the call returns;
- it does no I/O beyond calling what it adapts;
- it decides nothing beyond fitting the call's data, so the
  coordinator's tests need one case for it, such as the one that
  cancels the call, checked through what the collaborator it is
  handed to sees.

Failing any of these, it is a hidden collaborator (step 3.2), or
computation to extract if it decides more than fitting the call's
data, such as whether to drop a byte-order mark (step 3.5).

### Why N+1

Each collaborator error path is independent — the coordinator's job is
to present a consistent error interface to its callers, not to recover
from failures. One test per call that can fail proves the coordinator
handles it and that callers don't need to know which collaborator
failed. The happy path proves the wiring works when nothing fails. If
you find yourself needing significantly more tests, the coordinator
likely contains decision logic that should be computation.

N+1 is guidance because it counts calls, and a call that cannot fail
or whose result does not change the path adds no test. Mapping
failures to a status, retrying a call and falling back to another
source each branch on which failure came back, which needs a test per
branch; in a unit of their own those tests stay with that unit, and
the coordinator keeps one call.

This consistent error interface is what makes one unhappy path
integration test enough at the layer above (see Outside-In Development
Loop). Because each coordinator's N+1 error tests verify consistent
handling per call that can fail, the integration test only needs to
prove the error path is wired end-to-end — it doesn't re-test each
call's failure.

### Relationship to the meta-strategy

This sub-strategy provides the technique for the meta-strategy's step 3
bullet: "Logic and computation → unit test." The meta-strategy selects when
to use unit tests; this strategy explains how to write them by classifying
code as computation or coordination. The meta-strategy's SKIP WHEN also
delegates directly here — when no integration boundaries exist, unit tests
are the only layer and this strategy covers it.

### Cross-references

- **Be Your Name**: The signature checks in steps 2.1 and 3.2 apply
  BYN's test that understanding comes from reading signatures — a
  signature should say what its function works on.
- **Domain-First Packaging**: Where domain types live between compute and
  coordinate modules. Coordinators pass domain types between collaborators
  — those types should live at the domain boundary, not be owned by either
  side.
- **Scrub on Entry**: See "Coordinators that scrub" above. A coordinator
  delegates scrubbing to a collaborator rather than performing it inline.
  The boundary validation is computation; the coordinator just wires it.
- **Isolated Test Execution**: ITE governs test state setup when tests
  share real infrastructure. Computation tests (no external state) and
  coordinator tests (all collaborators mocked) don't need it — integration
  tests that hit real databases or caches do.
- **Earned Abstraction**: EA's configuration bloat check (step 4) is a
  complementary detection signal — when an abstraction requires callers to
  configure which behavior path to follow, the coordinator is mixing
  computation into coordination. Collaborator count (step 3.1 here) and
  configuration bloat (EA step 4) detect the same problem from different
  angles.
- **Public API Surface Testing**: PAST determines testing posture — test
  through the public surface. UT classifies code as computation or
  coordination; PAST says to exercise it through the public API. The two
  compose: classify, then test through the public surface.
- **Compliance Test Suites**: CTS verifies interface implementations
  using the boundary interfaces that UT's compute/coordinate classification
  creates. The trust chain runs through UT's stateful test doubles.
- **Parameterized Test Structure**: PTS provides the table-driven
  structure for computation tests. UT classifies code as computation; PTS
  structures the resulting test cases into input/expected/assertion rows.
- **Outside-In Development Loop**: Determines the order in which
  coordinator and computation tests are written. Coordinator tests come
  first (defining interfaces via mocks), computation tests second
  (satisfying them). The consistent error interface from step 3.4 is
  what makes one unhappy path integration test sufficient.
- **Whole-Object Assertion**: Step 3.6's comparison is WOA step 1
  applied to a coordinator: one comparison of the whole output, with
  an expected value built as WOA step 3 says, and, where the compared
  value is built from builders, a first test that proves the default
  (WOA step 4), which for a coordinator is its success path test, not
  one more test beside it.
