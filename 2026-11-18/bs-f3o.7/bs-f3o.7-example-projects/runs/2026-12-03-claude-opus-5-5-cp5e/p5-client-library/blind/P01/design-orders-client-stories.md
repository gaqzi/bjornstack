# Orders client: growing the library without breaking its callers

The orders client is a public Go module. About 300 known importers use
it, and they can only be reached through the release notes and the
changelog. This file is the design document for five epics, followed by
their stories (t83: say-it-once#feature-reasoning-in-design-doc).

The library's source was not available in this session. As the owner
asked (t1), the design describes behaviour and does not name existing
types.

Every decision says who made it:

- **Owner (tN):** the owner's answer to thread tN in the session.
- **`<strategy>#<step>`:** a strategy step that settles it.
- **Prompt:** the owner's first message, quoted.
- **Session's pick:** a builder's choice with no effect on what callers
  can do. "Owner deferred" means the owner handed the decision back.

| Epic | Story sentence |
|------|----------------|
| A. Paged listing | As a developer whose integration lists a large account's orders, I need to fetch the orders a page at a time by cursor, so that I get every order without the call timing out. |
| R. Retiring ListOrders | As the library's maintainer, I need callers moved off ListOrders(ctx) before the next major version, so that I can delete it there. |
| B. Error kinds | As a developer calling the orders API, I need errors I can tell apart by kind in code, so that my program handles each failure the way it needs to. |
| C. Field details | As a developer whose request was refused as invalid, I need every wrong field with its reason, so that I can tell my user what to fix. |
| D. Retry transport | As a developer whose calls get rate-limited, I need those calls retried with backoff, so that they recover without my code handling them. |

What is true once each epic ships (owner, t8):

- **A:** A large account can list every order, page by page, without
  timing out.
- **R:** ListOrders is marked deprecated and points to the paged call.
  The release notes and changelog announce its removal in the September
  major version.
- **B:** Callers can check in code whether an error is not found, rate
  limited or invalid input, and the old strings still match.
- **C:** An invalid-input error gives every wrong field with its reason.
- **D:** A retry-with-backoff transport ships, existing custom
  transports still compile, and callers' tests with the recorded-response
  transport still pass.

Out of scope for every epic (owner, t9):

- New API endpoints or fields.
- Changes to the REST API itself.

---

## Design shared by all epics

### What counts as breaking a caller

| Decision | Decided by |
|----------|------------|
| Before the major version, nothing may break a caller in any of four ways: (a) their code stops compiling, (b) an error string they match on changes, (c) `ListOrders(ctx)` behaves differently, (d) their own transport stops satisfying the interface. | Owner, t7 |
| Every error string the library has shipped is listed in the README. That list is the contract callers' code relies on. | Owner, t7 (call t19) |
| No change happens silently. Every change callers could notice is announced in the release notes and the changelog. | Owner, t7 |
| The `ListOrders(ctx)` removal ships only in the major version planned for next September (September 2027). | Owner, t3, t39 |

### Verification (all epics)

| Decision | Decided by |
|----------|------------|
| The tests that drive the entry point are written in Go. | Prompt: "We publish a Go client library" (t14) |
| The entry point is the library's exported API, called from a test package outside the library's own package. | testing__black-box-integration#enter-through-public-interface (t15) |
| The orders REST API is stubbed as a local HTTP server that each test starts. The library's HTTP transport runs for real. | testing__black-box-integration#real-inside-stub-outside (t16) |
| Each epic has one happy and one unhappy black-box scenario. The unhappy one is the top-ranked failure. | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy; owner approved each pair (t40–t44) |
| Logic that decides something from a response without sending a request is proven in unit tests, not through the entry point. Examples: following the cursor, turning a response into an error kind, reading the wrong fields, working out the wait before a retry. | testing#push-tests-down (t25), testing#layer-by-what-you-verify |
| Unit tests are written in Go. | Prompt: "a Go client library" (t23) |
| Unit tests run under `go test` with the standard `testing` package. | Session's pick: no added dependency (t24) |
| A test checks every string on the README list against the error the library returns for that failure, and a failure blocks the release. | testing__contract#failing-contract-blocks-change (t20) |
| Before each release, the exported API is compared with the last release's API, and an incompatible change blocks the release. | Owner, t7 (call t21) |
| That comparison uses `gorelease`. | Session's pick: built for module compatibility (t22) |
| The README string test and the `gorelease` comparison are both built in story A1. A1 is the first release of this work, and t7 covers every release. | Session's pick, owner deferred (t111, call t112) |
| The API ships in a separate pipeline from the library, so the library has consumer contract tests. | Owner, t29; testing__contract#classify-direction |
| The consumer contract tests cover only the API fields and responses the library reads, and are checked against the API's OpenAPI spec. Each story adds the expectations for the API responses it reads. | Owner, t29 (call t73); testing__contract#identify-what-you-use, testing__contract#validate-against-artifact |
| Every transport the library ships passes one shared compliance suite written beside the transport interface. | compliance-test-suites#two-implementations-one-contract (t17) |
| Each transport supplies its own factory to that suite. | compliance-test-suites#factory-per-implementation (t18) |

### Architecture (all epics)

| Decision | Decided by |
|----------|------------|
| The library has two capabilities: orders (calls on the orders API) and transport (how a request reaches the API). | domain-first-packaging#identify-domains (t46) |
| Each capability keeps the name of its existing package. Renaming a package breaks every importer. | Owner, t7 (call t48) |
| Every new export goes in the package that already holds the client or the transport interface. Nothing that exists today moves. | Owner, t7 (call t47) |
| New export names extend their package's name without repeating it. Each name says everything the export does, and short names appear only where their definition is in sight. | domain-first-packaging#exports-extend-package-name (t49), be-your-name#overloaded-names, be-your-name#short-name-far-from-definition |
| No piece of data is changed by more than one part of the library. Orders and cursors belong to the API, and the library only reads them. | boundary-communication#find-shared-data (t53) |
| The functions that decide things, and the code that coordinates the listing and the retries, stay unexported. | intentionally-public#default-unexported (t74) |
| Each new export answers a need named in the owner's answers t32 to t38. Nothing else is exported. | intentionally-public#promote-on-concrete-need (t75) |
| No feature flag is used. Every change is a new call, a new error kind or a new transport that callers opt into. | flag-your-changes#decide-what-needs-flag (t69) |
| Each story ships as its own change that can be reverted on its own. | many-more-much-smaller-steps#shared-rollback-fate (t71) |
| Each story is either structural or behavioural, never both. | many-more-much-smaller-steps#mixed-structural-behavioral |
| A change's failure signal is the set of release-blocking checks: the README string test, the `gorelease` comparison, the compliance suite and the consumer contract tests. | dont-fly-blind#no-failure-signals (t72) |
| The library keeps nothing between runs and stores no events. The cursor the developer keeps is the only point a listing resumes from. | Owner, t34 (call t56) |
| There is no slice 0. All work is new code behind wiring the library already runs. | thin-vertical-slice#needs-slice-zero (t79) |
| This file holds the design reasoning. Code comments state requirements in a sentence and point here only when more is needed. | say-it-once#feature-reasoning-in-design-doc (t83) |

### Error kinds (shared by A, B, C and D)

| Decision | Decided by |
|----------|------------|
| Not found, rate limited and invalid input each get an identity that callers can check in code. | failure-identity#give-failure-identity (t61); Owner, t35–t37 |
| An expired cursor gets its own error kind. | Owner, t94 (call t98) |
| A failure that is none of these kinds gets no new identity and keeps today's text. | failure-identity#give-failure-identity (t62) |
| Each kind is a Go error type that callers check with `errors.As`, carrying the values they need as data. Sentinels for `errors.Is` were rejected because they carry no data. | failure-identity#compare-identity-not-text (t63) |
| Not found carries the order id. | Owner, t35 |
| Rate limited carries the wait the API asked for, when the API gives one. | Owner, t36 |
| Invalid input carries every wrong field, each with the API's field name and the API's reason text. | Owner, t31, t38 |
| An invalid-input refusal is one error listing every wrong field. | failure-identity#split-by-what-caller-acts-on (t64) |
| Every error whose text the README lists keeps exactly that text, with its kind added alongside. | Owner, t7 (call t65) |
| An API failure is turned into its error kind once, in the client above the transport. Every transport, callers' own included, therefore yields the same kinds. | Session's pick, owner deferred (t86, call t97): callers' own transports produce no kinds |
| Deciding an error kind from an API response is a function of the response alone, kept apart from the code that sends the request. | compute-or-coordinate#logic-apart-from-collaborators (t50) |
| Tests check each error's kind and the facts in its text, never its wording, except the README-listed strings, which are a contract. | failure-identity#test-identity-and-facts |

Because the error kinds are decided in one function, A1, B1, B2, B3 and
C1 all edit it. Those stories run one after another, in the order given
in the dependency summary at the end of this file.

### Time

| Decision | Decided by |
|----------|------------|
| Every instant the library reads, such as a wait the API asks for given as a date, is handled in UTC. | utc-computation#utc-unless-one-zone-matters (t59) |
| Time spent waiting is measured with a monotonic clock. | utc-computation#convert-to-utc-on-entry (t60) |
| Epic A makes no decision that depends on the current time. Cursor expiry is decided by the API, and the library only reads the API's expired-cursor response. | Owner, t94; time-in-tests SKIP WHEN |

---

## Epic A: Paged listing

**Sentence:** As a developer whose integration lists a large account's
orders, I need to fetch the orders a page at a time by cursor, so that I
get every order without the call timing out.

**Out of scope:**

- Changing `ListOrders(ctx)` (epic R deprecates it).
- Listing anything other than orders (owner, t12).

### Verification

The developer processes each order as it arrives and keeps the cursor so
they can resume after a stop (owner, t33, t34).

```gherkin
Scenario: a large account lists every order page by page
  Given account "acct-big" with 250 orders
  And the API serves "acct-big"'s orders in pages of 100
  When the developer lists "acct-big"'s orders page by page from an empty cursor until the next cursor is empty
  Then the developer has received 250 orders
  And each order was received once, in the API's order
  And the API received 3 requests, each for one page

Scenario: a failure on the second page is never the end of the listing
  Given account "acct-big" with 250 orders
  And the API serves "acct-big"'s orders in pages of 100
  And the API fails the request for the second page
  When the developer lists "acct-big"'s orders page by page from an empty cursor
  Then the developer has received the first page's 100 orders
  And the call for the second page returns an error
  And the call for the second page returns no next cursor
```

Unhappy ranking (owner, t40): a shortened list that looks complete is a
wrong result nobody sees. Duplicated orders are a wrong result that is
visible. Slowness only degrades.

Black-box: both scenarios above.

### Architecture

| Decision | Decided by |
|----------|------------|
| The paged listing is one call that takes a cursor and returns one page of orders plus the next cursor. An iterator was rejected because it needs Go 1.23 or later. | Session's pick: works on every Go version (t77) |
| An empty cursor starts at the first page. An empty next cursor means the listing has ended. | Session's pick: common cursor convention (t78) |
| The next cursor is exported to the developer so they can resume. | Owner, t34 |
| Orders are handed over a page at a time. | Owner, t33 |
| The page size is the API's default unless the caller sets one on the paged call. | Owner, t90 |
| A page size of zero means the API's default. Any other size is passed to the API unchecked. | Session's pick: the API owns its limits (t107) |
| Listing changes nothing in the API, and nothing in the API marks an order as handled. Only the developer's cursor records how far they got. | Owner, t91 |
| The library keeps no copy of the orders. It hands over each page and keeps nothing, and a resumed listing fetches again from the kept cursor. | Owner, t92 |
| Loss accepted: an order deleted while a listing is between pages is not returned. In the owner's words: "If an order is deleted mid-listing, it's gone from the account, so not returning it is correct and nobody loses anything they should still have." | Owner, t93 |
| The API does not remove or change orders on its own, and there is no retention purge. | Owner, t94 |
| Loss accepted: an order that is gone when a resumed listing reaches it is not returned. In the owner's words: "An order that's gone when the resumed listing reaches it no longer exists in the account, so leaving it out is the right result." | Owner, t95 |
| Cursors expire after 24 hours, which the API decides. Resuming with an expired cursor gives an error callers can check in code, telling them to start again from an empty cursor. | Owner, t94 |
| The expired-cursor kind belongs to this epic's story because it is part of resuming a listing. | Owner, t94 (call t99) |
| `ListOrders` sends the same request it sends today and is not rebuilt on top of the paged listing. Paging inside it would break callers' recordings. | Owner, t8: "callers' tests with the recorded-response transport still pass" (call t55) |
| Epic A is one slice. | thin-vertical-slice#one-slice-not-split (t80) |
| Epic A is the most wanted, so it goes first. | Owner, t2 |

### Story A1: List a large account's orders a page at a time

Slice 1, the walking skeleton.

As a developer whose integration lists a large account's orders, I need
to fetch the orders a page at a time by cursor, so that I get every order
without the call timing out.

**Out of scope:** changing `ListOrders(ctx)`; error kinds other than an
expired cursor (epic B).

**Acceptance:**

```gherkin
Background:
  Given account "acct-big" with 250 orders
  And the API serves "acct-big"'s orders in pages of 100 by default

Scenario: a large account lists every order page by page
  When the developer lists "acct-big"'s orders page by page from an empty cursor until the next cursor is empty
  Then the developer has received 250 orders
  And each order was received once, in the API's order
  And the API received 3 requests, each for one page

Scenario: a failure on the second page is never the end of the listing
  Given the API fails the request for the second page
  When the developer lists "acct-big"'s orders page by page from an empty cursor
  Then the developer has received the first page's 100 orders
  And the call for the second page returns an error
  And the call for the second page returns no next cursor

Scenario: a listing resumes from a kept cursor
  Given the developer kept the next cursor "c-200" returned with the second page
  When the developer lists "acct-big"'s orders from "c-200"
  Then the developer receives orders 201 to 250
  And the next cursor is empty

Scenario: a listing resumed from an expired cursor is refused
  Given the API reports cursor "c-old" as expired
  When the developer lists "acct-big"'s orders from "c-old"
  Then the error checks as an expired cursor
  And the error's text says to start the listing again from an empty cursor
  And no orders are returned

Scenario Outline: the developer chooses the page size or takes the API's
  When the developer lists the first page of "acct-big"'s orders with page size <page size>
  Then the developer receives <orders received> orders
  And the request the API received asked for <page size asked>

  Examples:
    | page size | orders received | page size asked      |
    | 50        | 50              | a page of 50         |
    | 0         | 100             | no page size         |
```

- A release-blocking test checks each error string the README lists
  against the error the library returns for that failure.
- The release check compares the exported API with the last release and
  fails on an incompatible change.

Black-box: a large account lists every order page by page; a failure on
the second page is never the end of the listing.

**Constraints:**

- The paged call keeps no orders or cursors between calls; each call
  fetches one page and returns it.

**Notes:**

- The two release checks are built here because this is the first
  release of the work, and t7 promises no break in any release (session's
  pick, owner deferred, t112).

**Notes:**

- The cursor, page-size and expired-cursor shapes are defined in the
  API's OpenAPI spec.

---

## Epic R: Retiring ListOrders

**Sentence:** As the library's maintainer, I need callers moved off
ListOrders(ctx) before the next major version, so that I can delete it
there.

**Out of scope:** removing `ListOrders(ctx)`, which happens in the
September 2027 major version and not in this work (owner, t3).

### Verification

The developer who reads the deprecation notice moves their call to the
paged listing (owner, t39). There is no black-box pair. The existing
`ListOrders` tests pass without being changed, and the notice and
announcements are checked as facts you can see (owner, t44).

### Architecture

| Decision | Decided by |
|----------|------------|
| `ListOrders` is marked deprecated, names the paged listing as its replacement, and keeps working until the September major version. | grow-dont-break#deprecate-external-contracts (t67) |
| The removal is announced before the break, with migration guidance. | grow-dont-break#announce-major-break |
| The deprecation notice, the changelog and the release notes all state the September removal, because they are the only ways to reach the roughly 300 importers. | Owner, t44 (call t68) |
| Epic R is one slice. | thin-vertical-slice#one-slice-not-split (t80) |

### Story R1: Tell callers to move off ListOrders before the September major

As the library's maintainer, I need callers moved off ListOrders(ctx)
before the next major version, so that I can delete it there.

**Out of scope:** removing `ListOrders(ctx)`; changing what it does.

**Acceptance:**

- `ListOrders`'s doc comment has a `Deprecated:` paragraph that names the
  paged listing call as its replacement.
- That paragraph says `ListOrders` is removed in the major version
  planned for September 2027, and not before.
- The changelog entry for the release says `ListOrders` is deprecated,
  names the paged listing as its replacement, and states its removal in
  the September 2027 major version.
- The release notes for the release say the same three things.
- The existing `ListOrders` tests pass without being changed.

Black-box: none.

**Constraints:**

- `ListOrders` sends the same request and returns the same result as in
  the last release.

**Depends on:** List a large account's orders a page at a time.

---

## Epic B: Error kinds

**Sentence:** As a developer calling the orders API, I need errors I can
tell apart by kind in code, so that my program handles each failure the
way it needs to.

**Out of scope:** the list of wrong fields on an invalid-input error
(epic C).

### Verification

What the developer does with each kind next (owner, t35–t37):

- **Not found:** treats the order as gone, using the order id.
- **Rate limited:** waits and retries, using the wait the API asked for.
- **Invalid input:** reads which fields are wrong (epic C).

```gherkin
Scenario: a missing order is reported as not found
  Given the account has no order "ord-404"
  When the developer fetches order "ord-404"
  Then the error checks as not found
  And it carries order id "ord-404"
  And its text contains the not-found string the README lists

Scenario: a server failure is none of the error kinds
  Given the API fails fetching order "ord-1" with a server error
  When the developer fetches order "ord-1"
  Then the error checks as none of the library's error kinds
  And its text is the text the library gives that failure today
```

Unhappy ranking (owner, t41): reading a server error as "not found" is a
wrong result, because callers would act as if the order were gone.

Black-box: both scenarios above.

### Architecture

| Decision | Decided by |
|----------|------------|
| Epic B is cut into three vertical slices, one per kind, because each kind is a part callers can use apart. | thin-vertical-slice#one-slice-not-split |
| Rate limited goes first, because the retry transport (epic D) also returns it. Not found is second and invalid input third. | Owner, t96 |

### Story B1: Let callers tell in code that a call was rate limited

Slice 1, the walking skeleton.

As a developer calling the orders API, I need to tell a rate-limited call
apart in code, so that my program can wait and try again.

**Out of scope:** retrying the call (epic D).

**Acceptance:**

```gherkin
Scenario Outline: a rate-limited call is reported as rate limited
  Given the API rate-limits fetching order "ord-1" <asking>
  When the developer fetches order "ord-1"
  Then the error checks as rate limited
  And it carries <carried wait>
  And its text contains the rate-limited string the README lists

  Examples:
    | asking                         | carried wait          |
    | and asks for a wait of 20 seconds | a wait of 20 seconds |
    | without asking for a wait      | no wait               |

Scenario: a server failure is none of the error kinds
  Given the API fails fetching order "ord-1" with a server error
  When the developer fetches order "ord-1"
  Then the error checks as none of the library's error kinds
  And its text is the text the library gives that failure today
```

Black-box: a server failure is none of the error kinds.

**Depends on:** List a large account's orders a page at a time.

**Notes:**

- The form of the API's asked wait follows its OpenAPI spec. A wait given
  as a date is read in UTC.

### Story B2: Let callers tell in code that an order was not found

As a developer calling the orders API, I need to tell a missing order
apart in code, so that my program can treat the order as gone.

**Acceptance:**

```gherkin
Scenario: a missing order is reported as not found
  Given the account has no order "ord-404"
  When the developer fetches order "ord-404"
  Then the error checks as not found
  And it carries order id "ord-404"
  And its text contains the not-found string the README lists
```

- Every call that names one order reports not found with that order's
  id.

Black-box: a missing order is reported as not found.

**Depends on:** Let callers tell in code that a call was rate limited.

### Story B3: Let callers tell in code that a request was refused as invalid

As a developer calling the orders API, I need to tell an invalid-input
refusal apart in code, so that my program can ask for the input to be
fixed.

**Out of scope:** which fields were wrong (epic C).

**Acceptance:**

```gherkin
Scenario: a refused request is reported as invalid input
  Given the API refuses creating an order with quantity 0 as invalid input
  When the developer creates an order with quantity 0
  Then the error checks as invalid input
  And its text contains the invalid-input string the README lists
```

Black-box: none.

**Depends on:** Let callers tell in code that an order was not found.

---

## Epic C: Field details

**Sentence:** As a developer whose request was refused as invalid, I
need every wrong field with its reason, so that I can tell my user what
to fix.

**Out of scope:** checking fields in the library before sending a
request; the API decides what is invalid.

### Verification

The developer shows each reason beside the matching field, so each entry
gives the API's field name and reason text (owner, t38). The API returns
each wrong field as its own entry with a name and a human-readable
message (owner, t31).

```gherkin
Scenario: every wrong field is given with its reason
  Given the API refuses creating an order with field "quantity" "must be at least 1" and field "ship_to" "is required"
  When the developer creates the order
  Then the error checks as invalid input
  And it lists field "quantity" with reason "must be at least 1"
  And it lists field "ship_to" with reason "is required"
  And it lists no other field

Scenario: a refusal with no readable fields is still invalid input
  Given the API refuses creating an order as invalid input with message "request rejected" and a body the library cannot read fields from
  When the developer creates the order
  Then the error checks as invalid input
  And it lists no fields
  And its text contains "request rejected"
```

Black-box: both scenarios above (owner, t42).

### Architecture

| Decision | Decided by |
|----------|------------|
| Epic C is its own epic, built on epic B. | Owner, t5 |
| Epic C is one slice. | thin-vertical-slice#one-slice-not-split (t80) |

### Story C1: Show callers every field the API refused, with its reason

As a developer whose request was refused as invalid, I need every wrong
field with its reason, so that I can tell my user what to fix.

**Acceptance:**

```gherkin
Scenario: every wrong field is given with its reason
  Given the API refuses creating an order with field "quantity" "must be at least 1" and field "ship_to" "is required"
  When the developer creates the order
  Then the error checks as invalid input
  And it lists field "quantity" with reason "must be at least 1"
  And it lists field "ship_to" with reason "is required"
  And it lists no other field

Scenario: a refusal with no readable fields is still invalid input
  Given the API refuses creating an order as invalid input with message "request rejected" and a body the library cannot read fields from
  When the developer creates the order
  Then the error checks as invalid input
  And it lists no fields
  And its text contains "request rejected"
```

Black-box: every wrong field is given with its reason; a refusal with no
readable fields is still invalid input.

**Constraints:**

- Field names are the API's own names, passed through unchanged.

**Depends on:** Let callers tell in code that a request was refused as
invalid.

**Notes:**

- The shape of a field entry is in the API's OpenAPI spec.

---

## Epic D: Retry transport

**Sentence:** As a developer whose calls get rate-limited, I need those
calls retried with backoff, so that they recover without my code
handling them.

**Out of scope:** retrying anything other than a rate-limited response
(owner, t6).

### Verification

```gherkin
Scenario: a rate-limited call recovers on its own
  Given the API rate-limits the first fetch of order "ord-1" without asking for a wait
  And the API serves order "ord-1" on the next attempt
  When the developer fetches order "ord-1" through the retry transport
  Then the developer receives order "ord-1"
  And the API received the second request between 0.5 and 1 second after the first

Scenario: a call still rate-limited after the last retry is reported as rate limited
  Given the API rate-limits every fetch of order "ord-1"
  When the developer fetches order "ord-1" through the retry transport with its default settings
  Then the error checks as rate limited
  And the API received 4 requests
```

Unhappy pick (owner, t43): option (i), because without it a call can
wait forever.

Black-box: both scenarios above.

Time in tests:

| Decision | Decided by |
|----------|------------|
| The black-box tests use a clock that the test controls and moves forward. | time-in-tests#how-tests-get-times, case 3 (t26) |
| That clock is passed in where the retry transport is built. | time-in-tests#controlled-clock-as-collaborator (t27) |
| The wait before each retry is computed from values passed in, with no clock read, and is proven in unit tests. | time-in-tests#clock-in-coordination-only (t28) |

### Architecture

| Decision | Decided by |
|----------|------------|
| Only a rate-limited response is retried. | Owner, t6 (call t57) |
| A rate-limited request is rejected before any processing on every call, so writes may be retried and a retried write cannot be applied twice. | Owner, t30 (call t58) |
| The retry transport wraps any transport: HTTP, recorded-response or a caller's own. | Owner, t85 |
| The new method lets a transport send the same request again, including the body of a write. Only the retry transport calls it, on the transport it wraps. | Owner, t84 |
| If the wrapped transport lacks the method, the retry transport does not retry and returns the rate-limited error at once. | Owner, t84 |
| The new method goes on a new interface that extends the existing one, so existing transports still satisfy the old interface. | grow-dont-break#add-new-alongside-old (t66) |
| The HTTP and recorded-response transports both get the resend method. | Owner, t85 (call t101) |
| The retry transport is opt-in, and the default transport stays as it is. | flag-your-changes#decide-what-needs-flag (t70) |
| It retries 3 times by default, and callers can set the number. | Owner, t87 |
| A retry count of zero means no retries. A negative count is refused when the transport is built. | Session's pick: zero value stays meaningful (t106) |
| When the API gives no wait, the delay starts at 1 second, doubles each time and is capped at 30 seconds, with random jitter so importers don't retry in step. | Owner, t88 |
| Each wait is drawn evenly between half and all of the doubled delay, after the 30-second cap is applied. Adding extra on top was rejected because it breaks the 30-second cap. | Session's pick: keeps 30 seconds a hard ceiling (t102) |
| The random draw is passed into the wait computation as a value. | compute-or-coordinate#logic-apart-from-collaborators (t103) |
| Working out the wait before each retry is kept apart from the transport that sends the request and waits. | compute-or-coordinate#logic-apart-from-collaborators (t51) |
| When the API gives a wait, the transport waits exactly that long. If that wait would end after the caller's context deadline, it returns the rate-limited error at once. | Owner, t89 |
| A computed wait that would end after the caller's context deadline also returns the rate-limited error at once. | Owner, t89 (call t104) |
| A context that ends during a wait returns the context's error at once, with no further request. | Session's pick: Go's context convention (t105) |
| Waits the API asks for count toward the retry limit, like computed ones. | Session's pick: one limit, one rule (t108) |
| The retry transport is handed the transport it wraps and its clock, both ready to use. | testing__unit#collaborators-received-set-up (t52) |
| The retry transport takes its clock as an exported option where it is built. | public-api-surface-testing#unreachable-behavior-is-signal (t76) |
| The retry transport is the third transport, and nothing is extracted from the three. The interface is already their shared contract. | earned-abstraction#evaluate-at-three (t54) |
| Callers who write their own transports can run the compliance suite against them. | Owner, t32 |
| That suite is exported from a new subpackage beside the transport interface's package, named after that package with a `test` suffix. | Session's pick, owner deferred (t32, call t45): Go's `httptest` convention |
| The shared compliance suite is first built, unexported, inside the retry transport's story. | Owner, t17 (call t82) |
| Epic D is cut into vertical slices: retrying when the API gives no wait, then honouring the API's wait, then the suite callers can run. | thin-vertical-slice#one-slice-not-split (t81, t109) |

Size reason for the cut: the retry transport is about 700 changed lines
uncut, against about 500. The case where the API asks for a wait is cut
out of it (t109).

### Story D1: Let rate-limited calls recover on their own

Slice 1, the walking skeleton.

As a developer whose calls get rate-limited, I need those calls retried
with backoff, so that they recover without my code handling them.

**Out of scope:** honouring a wait the API asks for (D2); exporting the
compliance suite (D3).

**Acceptance:**

```gherkin
Scenario: a rate-limited call recovers on its own
  Given the API rate-limits the first fetch of order "ord-1" without asking for a wait
  And the API serves order "ord-1" on the next attempt
  When the developer fetches order "ord-1" through the retry transport
  Then the developer receives order "ord-1"
  And the API received the second request between 0.5 and 1 second after the first

Scenario Outline: retries stop at the retry limit
  Given the retry transport is set to <retry count> retries
  And the API rate-limits the first <rate-limited> fetches of order "ord-1" without asking for a wait
  When the developer fetches order "ord-1" through the retry transport
  Then the developer gets <outcome>
  And the API received <requests> requests

  Examples:
    | retry count | rate-limited | outcome                    | requests |
    | 3 (default) | 3            | order "ord-1"              | 4        |
    | 3 (default) | 4            | an error that checks as rate limited | 4 |
    | 0           | 1            | an error that checks as rate limited | 1 |
    | 5           | 5            | order "ord-1"              | 6        |

Scenario Outline: each wait doubles up to 30 seconds, with jitter
  Given the retry transport is set to 7 retries
  And the API rate-limits every fetch of order "ord-1" without asking for a wait
  When the developer fetches order "ord-1" through the retry transport
  Then the wait before retry <retry> is between <shortest> and <longest>

  Examples:
    | retry | shortest    | longest     |
    | 1     | 0.5 seconds | 1 second    |
    | 2     | 1 second    | 2 seconds   |
    | 3     | 2 seconds   | 4 seconds   |
    | 5     | 8 seconds   | 16 seconds  |
    | 6     | 15 seconds  | 30 seconds  |
    | 7     | 15 seconds  | 30 seconds  |

Scenario: a retried write resends the same body
  Given the API rate-limits the first create of an order with quantity 2
  And the API accepts the next attempt
  When the developer creates an order with quantity 2 through the retry transport
  Then the order is created
  And the second request carried the same body as the first

Scenario: a wait that would outlast the caller's deadline is not taken
  Given the API rate-limits fetching order "ord-1" without asking for a wait
  And the developer's context ends in 0.2 seconds
  When the developer fetches order "ord-1" through the retry transport
  Then the error checks as rate limited
  And the call returns without waiting
  And the API received 1 request

Scenario: a call cancelled during a wait stops at once
  Given the API rate-limits fetching order "ord-1" without asking for a wait
  And the developer's fetch of "ord-1" through the retry transport is waiting to retry
  When the developer cancels the fetch's context
  Then the error is the context's cancellation
  And the API received 1 request

Scenario: a transport that cannot resend is not retried
  Given a caller's own transport without the resend method
  And the API rate-limits fetching order "ord-1"
  When the developer fetches order "ord-1" through the retry transport wrapping that transport
  Then the error checks as rate limited
  And the API received 1 request
```

- The HTTP, recorded-response and retry transports all pass the shared
  compliance suite.
- Building the retry transport with a negative retry count is refused.
- The library's existing recorded-response tests pass without being
  changed.

Black-box: a rate-limited call recovers on its own; the default-settings
row of retries stop at the retry limit, where the call is still rate
limited after the last retry.

**Constraints:**

- The recorded-response transport reads recordings in the same format as
  the last release.

**Depends on:** Let callers tell in code that a call was rate limited.

### Story D2: Wait as long as the API asks before retrying

As a developer whose calls get rate-limited, I need the retry to wait the
time the API asked for, so that the retry is not refused again.

**Acceptance:**

```gherkin
Scenario Outline: the retry waits exactly what the API asks
  Given the API rate-limits the first fetch of order "ord-1" and asks for a wait of <asked> seconds
  And the API serves order "ord-1" on the next attempt
  When the developer fetches order "ord-1" through the retry transport
  Then the developer receives order "ord-1"
  And the API received the second request <asked> seconds after the first

  Examples:
    | asked |
    | 20    |
    | 45    |

Scenario: an asked wait that would outlast the caller's deadline is not taken
  Given the API rate-limits fetching order "ord-1" and asks for a wait of 20 seconds
  And the developer's context ends in 5 seconds
  When the developer fetches order "ord-1" through the retry transport
  Then the error checks as rate limited
  And it carries a wait of 20 seconds
  And the call returns without waiting
  And the API received 1 request
```

Black-box: none.

**Depends on:** Let rate-limited calls recover on their own.

### Story D3: Let callers check their own transport against the library's contract

As a developer who writes my own transport, I need to run the library's
transport contract against it, so that I know it works with the library
before I ship it.

**Acceptance:**

```gherkin
Scenario: a transport that keeps the contract passes
  Given a caller's own transport with the resend method that sends each request to the API unchanged
  When the developer runs the exported compliance suite against it
  Then every check passes

Scenario: a transport that drops a resent body fails
  Given a caller's own transport whose resend drops the request body
  When the developer runs the exported compliance suite against it
  Then the suite fails
  And the failure names the resend check

Scenario: a transport without the resend method passes the checks that apply
  Given a caller's own transport without the resend method that sends each request to the API unchanged
  When the developer runs the exported compliance suite against it
  Then every sending check passes
  And the resend checks are reported as not applying
```

- The library's HTTP, recorded-response and retry transports run the same
  exported suite.

Black-box: a transport that keeps the contract passes; a transport that
drops a resent body fails.

**Depends on:** Let rate-limited calls recover on their own.

---

## Dependency summary

| Story | Depends on |
|-------|------------|
| List a large account's orders a page at a time | none |
| Tell callers to move off ListOrders before the September major | List a large account's orders a page at a time |
| Let callers tell in code that a call was rate limited | List a large account's orders a page at a time |
| Let callers tell in code that an order was not found | Let callers tell in code that a call was rate limited |
| Let callers tell in code that a request was refused as invalid | Let callers tell in code that an order was not found |
| Show callers every field the API refused, with its reason | Let callers tell in code that a request was refused as invalid |
| Let rate-limited calls recover on their own | Let callers tell in code that a call was rate limited |
| Wait as long as the API asks before retrying | Let rate-limited calls recover on their own |
| Let callers check their own transport against the library's contract | Let rate-limited calls recover on their own |

These can run in parallel once their dependency lands:

- The ListOrders story runs alongside the B chain.
- The error-kind chain (B2, B3, then C1) runs alongside D1.
- D2 and D3 run alongside each other.

A1, B1, B2, B3 and C1 run one after another because they all edit the
one function that decides error kinds.
