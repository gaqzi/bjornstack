# Web Page Test Layers: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Why a page needs its own budget

Test Layer Selection sends "behavior as consumers see it" to the
black-box layer. On a page nearly everything is something the consumer
sees, so read plainly it puts every view state and every case in the
browser, and the suite grows to hundreds of slow tests that each
re-prove a case a unit row could show. The browser earns its cost for
two things: proving the pieces are wired together, and showing what
nothing but a browser renders. Everything else a page does is checked
faster and more precisely below it.

### Why a pure view makes view states unit rows

When the view is a pure function of state, what the user sees for a
state is fully decided by that function. A unit row that passes the
state and checks the result covers it, with nothing the browser would
add. The browser test proves only that the page hands the view its
state and passes the user's actions to the code that handles them.

### Why a failure through wiring is a browser step

The black-box budget's unhappy path proves that errors are rendered
and passed on. On a page, the error the server sends reaching the
screen runs wiring the happy path does not: the failed response has to
be handled and passed to the view. That step proves the page handles
it. A failure the page's own code decides without crossing wiring,
such as a rejected field, is tested below the browser. The other
failures through wiring are tested where step 4 places them, most often
as unit rows of the code that handles them, and step 6 gives one a
browser step only if a bug in its wiring escapes.

### Why an escaped bug is not proved in the browser first

testing#escaped-bug-lowest-layer proves an escaped bug with a black-box
test first because the failure's place in the stack is often unknown.
On a page the place is often found by reading which piece decides what
was wrong: the rule, the view, or the wiring between them. A browser
test kept for a bug in a rule would be the second browser run this
strategy's step 4 cuts. This strategy's step 6 still reproduces the
bug in the browser when its place is unclear, but keeps that step only
for wiring or what only a browser shows.

### Where the neighbouring strategies point here

Besides the steps this strategy refines, the neighbouring strategies
point a web page here in the sentences that assume every escaped bug
keeps a black-box test: testing#escaped-bug-lowest-layer itself,
testing#push-tests-down's sentence on an escaped bug's test, Test
Layer Selection's outcome on bug fixes, and
Black Box Integration Testing's outcome on new integration tests and
its Rationale on testing#escaped-bug-lowest-layer. Black Box
Integration Testing's Rationale also points here for a page's feature
boundary, which is each interaction rather than each user flow. For
the server behind the page, all of them hold as written.

### Relationship to the meta-strategy

This sub-strategy refines Test Layer Selection's layer-by-what-you-verify,
budget-each-layer and escaped-bug-lowest-layer, and Black Box
Integration Testing's one-happy-one-unhappy, for a page. The browser
tests are black-box tests: they enter through the page as a user does
and stub everything outside the service boundary
(testing__black-box-integration#real-inside-stub-outside).
testing#start-from-walking-skeleton, testing#adds-something-new and
testing#no-test-logic apply unchanged; testing#push-tests-down applies
but for its sentence on escaped bugs.

### Cross-references

- **Parameterized Test Structure**: the view's states and an
  interaction's cases become rows of one table.
- **Unit Testing**: the unit rows of the view and of the code that
  handles the user's actions follow it.
