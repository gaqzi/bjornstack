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
