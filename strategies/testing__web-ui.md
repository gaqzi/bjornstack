# Web Page Test Layers
TENET: Don't Fly Blind

1. **list-interactions.** List what the page offers and what it shows.
   An interaction is one thing a user does on the page that the page
   answers, such as submitting a form, dragging a card to another
   column, or opening a dialog. A view state is one state the page can
   be in that the user sees differently, such as an empty list, or a
   form showing an error. This strategy covers the page as the browser
   runs it. The server behind the page keeps its own tests, entered at
   the server's own interface, under Test Layer Selection and Black Box
   Integration Testing as written.
2. **browser-test-per-interaction.** Give each interaction one test in
   a real browser, even where unit tests pin its rules; a page that
   offers no interaction gets one browser test that opens it. The test
   proves wiring: the user's action reaches the code that handles it,
   any request reaches the server, and the result reaches the screen.
   Each case of the interaction that needs the browser is a named step
   of that one test: the run end to end, each case only a browser
   shows (focus, scroll, layout and computed CSS, what persists across
   a reload or restart), and the failure of step 3. A named step
   states its case and fails under that name; cases run one after
   another without names are a plain merge, which this step never
   makes.
   - Good: each browser case of the interaction is a named step of its
     one test; such as a wiring step "card lands in the column" in a
     drag test, or a browser-only step "focus returns to the name
     field" in a submit test.
   - Bad: a second browser test of the same drag that only drops the
     card on a different column.
3. **page-shown-failure-step.** When an interaction can fail in a way
   that reaches the screen through wiring its happy path does not run,
   such as the error the server sends back for a submit, drive one
   such failure as a named step of its browser test, because that
   step proves the page handles it. When there are several, drive the
   one a user would be hurt most by missing
   (testing__black-box-integration#one-happy-one-unhappy ranks them).
   That step is the interaction's unhappy path. Every other failure,
   including one the page's own code decides without crossing wiring,
   such as an empty required field, is tested where step 4 places it,
   most often as a unit row; an interaction with no failure through
   wiring has its unhappy path as a unit row. Either way, each
   interaction keeps one happy and one unhappy path at some layer.
4. **rest-as-unit-rows.** Test everything else about the page as unit
   rows: named cases of a unit test, in one table where they share a
   body (parameterized-test-structure). Each state of a view that is a
   pure function of state is a row of the view: given the state, what
   the user sees. Each rule and case of an interaction, such as
   validation, sorting or what the user's action does to the state, is
   a row of the code that holds it. A view that is not a pure function
   of state is tested at the cheapest layer that renders it
   (testing#push-tests-down); where that is the browser, each such
   state is a named step of the browser test of the interaction that
   reaches it. Cut a browser test that is a second browser run of an
   interaction already run end to end, or that tests a rule and adds
   no wiring; its case becomes a unit row.
   - Good: the browser suite holds the interactions, the unit rows hold
     the cases; such as six view states as six rows of one view test,
     or the rules of a discount field as rows of the function that
     applies them.
   - Bad: a browser test per view state, each loading the page and
     checking what it shows.
5. **story-adds-interaction.** When a story changes a page that has
   tests, take the first that fits:
   1. The story adds an interaction the page did not have: add its
      browser test, per steps 2 and 3; it replaces a test that only
      opens the page.
   2. The story adds to an existing interaction a case that steps 2 to
      4 put in the browser: add it as a named step of that
      interaction's browser test.
   3. Any other change, such as an existing interaction's rules, cases
      or pure view states: add or change unit rows, and nothing in the
      browser beyond changing a browser test whose wiring the story
      changes.
6. **escaped-bug-where-it-lived.** On a page, when a bug escapes the
   tests, give it its test where it lived. Take the first that fits:
   1. It is not clear where the bug lived: reproduce it as a step of
      the interaction's browser test to find out, then take the first
      case below that fits; the step stays only under case 2.
   2. A bug in the wiring, or in what only a browser shows: a named
      step of the browser test of the interaction it broke.
   3. A bug in the page's own rules or view: a test where step 4
      places it; for a pure view or a rule, the unit row that should
      have caught it, and nothing in the browser.
   4. A bug in the server behind the page: testing#escaped-bug-lowest-layer,
      its black-box test entering at the server's interface.

   This takes the place of testing#escaped-bug-lowest-layer for the
   page; everywhere else that step applies as written.
   - Good: the test sits where the bug was; such as a unit row of the
     table's view for rows shown in the wrong order, or a browser step
     for a button whose click reached no handler.
   - Bad: a new browser test that loads the table and checks its order.

OUTCOMES:
- The page's browser suite has one test per interaction, or one that
  opens a page with none, and no more.
- Each browser-only case, and the one failure through wiring that step
  3 picks, is a named step of its interaction's browser test.
- Every state of a pure view, and every rule and case of an interaction
  that a browser does not need to show, has a unit row.
- Each interaction has one happy and one unhappy path, at some layer.
- A story that adds no interaction adds no browser test.
- An escaped bug's test sits where it lived: a browser step for wiring
  or what only a browser shows, a unit row for a pure view or a rule, a
  black-box test at the server's interface for the server.

MISAPPLICATIONS:
- A browser test per acceptance case, because the case is "what the
  user sees" — a slow suite that re-proves in the browser what the
  view's unit rows already show.
- Browser tests cut down by merging cases into one test without naming
  them — the count drops, but a failure no longer says which case broke.
- An interaction left with no browser test because unit tests pin all
  its rules — the rules hold, but nothing proves the user's action
  reaches them.
- A browser-only case, such as where focus goes, tested as a unit row
  against a stand-in for the browser — the row passes while the real
  browser does something else.

SKIP WHEN: The interface is not a web page, such as a command-line tool
or a desktop application; Test Layer Selection and Black Box Integration
Testing apply as written.

---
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
