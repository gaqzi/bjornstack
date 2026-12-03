# Orders client: paging, errors by kind, retrying transport

One file for the design and all the stories (owner, t2). The design comes
first, then the three features and their stories, then the dependency
summary. Every design choice says what was decided and who decided it:
a strategy step as `<strategy>#<id>`, the owner's answer by thread
number, the first prompt's words, or "the session's pick" with its reason.
"Owner deferred" marks an item the owner handed back.

The library's source was not available in this session (owner, t1). The
section "To confirm when the code is read" lists every choice that
reading the code would confirm.

## Features

Three features, written in one file and sharing this design section
(owner, t2). Listing comes first, because large accounts are failing
today (owner, t3).

- **Listing.** As a developer whose program imports the orders client,
  I need to read a large account's orders a page at a time, so that my
  program gets all of them without timing out. (owner, t3)
- **Errors.** As a developer whose program imports the orders client, I
  need errors my code can check by kind, so that my program handles not
  found, rate limiting and invalid input each in its own way. (owner,
  t4) The detail of each wrong field is a check on this feature:
  callers show it to their own users so those users know which fields
  to fix.
- **Retrying transport.** As a developer whose program imports the
  orders client, I need a transport that retries rate-limited calls, so
  that my program no longer needs its own retry loop. (owner, t5)

What is true after this ships (owner, t7): large accounts can list all
their orders a page at a time without timing out, callers can check
errors by kind in code, and a retry-with-backoff transport exists. Every
caller's existing code, string matches and recorded-response tests keep
working unchanged.

### Out of scope (owner, t6)

- No change to the REST API itself. The library only uses the cursor
  pagination the API already offers.
- No resources other than orders.
- The HTTP transport does not retry by default.
- `ListOrders` is not removed before the major version planned for next
  September.

### Announcements (owner, t6)

About 300 known importers can only be reached through the release notes
and the changelog, so every change is announced there.

## Design

### Verification

| # | Decision | Decided by |
|---|----------|------------|
| t8 | The tests that drive the entry point are written in Go. | First prompt: "We publish a Go client library" |
| t9 | The entry point is the library's exported API, called from an external test package (`orders_test`) the way an importer calls it. | testing__black-box-integration#enter-through-public-interface |
| t10 | A local HTTP server stands in for the orders REST API, and everything in the module runs for real. | testing__black-box-integration#real-inside-stub-outside |
| t11 | The tests observe what each call returns to the program: orders, cursors and errors. | testing__black-box-integration#enter-through-public-interface |
| t12 | The retry tests also observe how many requests the stand-in API received. | Owner, t5 |
| t13 | Each feature is its own boundary, with one happy and one unhappy black-box scenario. | testing#budget-each-layer |
| t14 | Cursor handling, error classification, per-field error parsing and the backoff delay are proven in unit tests, not through the entry point. | testing#push-tests-down |
| t15 | Unit tests are written in Go. | First prompt: "Go client library" |
| t16 | Unit tests run on the standard `testing` package under `go test`. | The session's pick: the module's own toolchain |
| t17 | The HTTP, recorded-response and retrying transports pass one shared suite, written beside `Transport` and taking a factory. It lands with story C1. | compliance-test-suites#shared-test-function |
| t18 | The backoff delay is computed from the attempt number passed in, and tested with no clock. | time-in-tests#how-tests-get-times (step 1.1) |
| t19 | The black-box retry scenarios run on a clock the test controls. | time-in-tests#how-tests-get-times (step 1.3, a retry schedule) |
| t20 | That clock is passed in where the retrying transport is built, never set through a test setting. | time-in-tests#controlled-clock-as-collaborator |
| t94 | The clock is an unexported field, which the tests set through an `export_test.go` file. Nothing is exported for tests. | intentionally-public#default-unexported (owner deferred, t88) |
| t22 | Every change checks the exported API against the last released version for incompatible changes. | Owner, t7 |
| t23 | Recordings made by the last released version stay in the module's tests and replay unchanged through the recorded-response transport. | Owner, t7 |
| t24 | Every error string the README lists is checked word for word: "order not found", "rate limit exceeded", "invalid input". | Owner, t4 and t38 |
| t39 | The library's contract tests against the orders API cover only the endpoints, fields and statuses the library uses. A separate team builds and deploys the API (owner, t35). | testing__contract#identify-what-you-use |
| t40 | Those contract tests run against the stand-in API. | testing__contract#tests-against-stub |
| t41 | The stand-in API's responses are checked against the API's published OpenAPI spec (owner, t36). | testing__contract#validate-against-artifact |
| t42 | The recordings some larger callers have offered (owner, t37) run against every change. | testing__contract#run-contracts-against-implementation |
| t43 | A change that fails a caller's recording is blocked. | testing__contract#failing-contract-blocks-change |

The check in t22 can use `gorelease` or `apidiff`; that is the
implementer's choice.

The stand-in API sends `Retry-After` in seconds on rate-limited answers,
as the real API does (owner, t33), except in scenarios that say "with no
Retry-After".

**Feature pairs.** testing#budget-each-layer and
testing__black-box-integration#one-happy-one-unhappy set one pair per
feature. The unhappy picks are recorded below each pair.

```gherkin
# Listing: happy (owner, t25)
Scenario: a large account's orders are read a page at a time
  Given account A has 250 orders
  And the orders API returns at most 100 orders per page
  When the program lists A's orders a page at a time to the last page
  Then it has received 250 orders
  And it received each of A's orders once

# Listing: unhappy
Scenario: a page that fails mid-listing reaches the program as an error
  Given account A has 250 orders
  And the orders API returns at most 100 orders per page
  And the orders API answers the request for A's second page with status 503
  When the program lists A's orders a page at a time
  Then it has received 100 orders
  And the call for the second page returns an error

# Errors: happy (owner, t26)
Scenario: a missing order is reported as not found
  Given order "o-404" does not exist
  When the program gets order "o-404"
  Then the error is of kind not found
  And the error's text is "order not found"

# Errors: unhappy
Scenario: an error of no known kind keeps today's text
  Given the orders API answers every request with status 500
  When the program gets order "o-1"
  Then the error is of none of the kinds not found, rate limited or invalid input
  And the error's text is what the last release gives for that answer

# Retrying transport: happy (owner, t29)
Scenario: a rate-limited read succeeds after retrying
  Given order "o-1" exists
  And the orders API rate-limits the first 2 requests for "o-1"
  When the program gets order "o-1" through the retrying transport
  Then it receives order "o-1"
  And the orders API received 3 requests for "o-1"

# Retrying transport: unhappy
Scenario: a create that fails for another reason is sent once
  Given the orders API answers creates with status 503
  When the program creates an order through the retrying transport
  Then the call returns an error
  And the orders API received 1 create request
```

- **Listing unhappy (t21):** a page that fails mid-listing. A silent
  end of the list loses data without the caller knowing, which ranks it
  top; a skipped order is already caught by the happy path. Decided by
  testing__black-box-integration#one-happy-one-unhappy.
- **Errors unhappy (owner, t27):** an error of none of the three kinds
  stays unclassified and keeps today's text.
- **Retrying unhappy (owner, t28):** a create that fails with anything
  other than a rate limit is sent exactly once, so it never creates a
  duplicate order.

**What the actor does with each output next:**

- **A page of orders:** the program handles the page's orders and asks
  for the next page.
- **A cursor:** the program passes it straight back for the next page
  in the same run. It is not kept for a later run. (owner, t30)
- **A not-found error:** the program treats the order as absent. It
  needs nothing more from the error. (owner, t32)
- **A rate-limited error:** the program waits as long as the API says,
  then tries again. The error carries the API's wait when the API gives
  one. (owner, t31)
- **An invalid-input error's fields:** the program shows each field's
  problem to its own users, so they know which fields to fix. (owner,
  t4)

### Architecture

**Packages and names**

| # | Decision | Decided by |
|---|----------|------------|
| t44 | The module stays one `orders` package and gets no new domain package (package name: owner, t81). | domain-first-packaging, SKIP WHEN (a single-purpose library) |
| t95 | The paged method is the client's `ListOrdersPage(ctx, cursor)`, beside `ListOrders`. | The session's pick: reads as ListOrders' sibling |
| t96 | `ListOrdersPage` returns an `orders.Page` with `Orders` and `NextCursor`. The runner-up `orders.OrdersPage` would repeat the package name. | domain-first-packaging#exports-extend-package-name |
| t97 | Callers check an error's kind with `errors.Is` against `orders.ErrNotFound`, `orders.ErrRateLimited` and `orders.ErrInvalidInput`. | failure-identity#compare-identity-not-text |
| t98 | The data rides on `*orders.RateLimitError` (field `RetryAfter`) and `*orders.InvalidInputError` (field `Fields`), read with `errors.As`. Each one matches its kind under `errors.Is`. | failure-identity#compare-identity-not-text |
| t99 | Each wrong field is an `orders.FieldError` with `Field`, `Message` and `Code`. | Owner, t34 |
| t100 | The retrying transport is built with `orders.RetryOnRateLimit(next Transport) Transport`. The runner-up `NewRetryingTransport` would hide that only rate limits are retried. | be-your-name#overloaded-names |

**Listing**

| # | Decision | Decided by |
|---|----------|------------|
| t45 | Paging is a new method beside `ListOrders`. It takes a cursor and returns one page plus the next cursor. | Owner, t30 |
| t46 | No iterator over all pages is exported. | intentionally-public#promote-on-concrete-need |
| t47 | `ListOrdersPage` has no page-size parameter. The API decides the page size. | intentionally-public#promote-on-concrete-need |
| t48 | An empty cursor asks for the first page, and an empty next cursor marks the last page. | The session's pick: zero value means none |
| t49 | `ListOrders` gets a `Deprecated:` doc comment naming `ListOrdersPage`, and keeps working. | grow-dont-break#deprecate-external-contracts |
| t50 | `ListOrders` is not removed before the major version next September. | Owner, t6 |
| t51 | Its removal is announced ahead of time in the release notes and changelog, with migration guidance. | grow-dont-break#announce-major-break |
| t52 | `ListOrders` gets an entry in `.bjornstack/conventions.md`, with the major version as its trigger. | recorded-old-forms#keep-conventions-record |

**Errors**

| # | Decision | Decided by |
|---|----------|------------|
| t53 | Not found, rate limited and invalid input each get an identity callers compare in code. | failure-identity#give-failure-identity |
| t54 | The rate-limited error carries the API's wait, and the invalid-input error carries its fields, both as data. | failure-identity#compare-identity-not-text |
| t55 | Invalid input is one error listing every wrong field with its name, message and code. | failure-identity#split-by-what-caller-acts-on |
| t56 | Every error's text stays exactly what the last release gives. | Owner, t4 |
| t57 | API statuses and error bodies are turned into the library's errors in the client, above every transport, so callers' own transports need no change. | Owner, t7 |
| t58 | Classifying a response into an error kind is a pure function of status, headers and body, kept apart from the code that calls the transport. | compute-or-coordinate#logic-apart-from-collaborators |

t56 keeps the shipped texts even though they do not name the values
involved, which failure-identity#message-for-the-fixer would ask for.
That is the owner's decision (t4): "callers match on them". The values
are on the error as data instead (t54).

**Transports**

| # | Decision | Decided by |
|---|----------|------------|
| t59 | The retrying transport wraps whichever transport the caller gives it, including their own. | Owner, t5: "callers can stop writing their own retry loops" |
| t60 | No method is added to `Transport` (interface name: owner, t81), and the retrying transport implements today's interface. | The session's pick, owner deferred (t5): wrapping needs no new method |
| t61 | If reading the code shows a method is needed after all, it goes on a new interface that embeds `Transport`, and `Transport` stays unchanged. | grow-dont-break#add-new-alongside-old |
| t62 | The retrying transport resends a request only after a rate-limited answer. A rate-limited create is rejected before any processing (owner, t82), so resending it cannot duplicate an order. The API has no idempotency key (owner, t83). | Owner, t5 |
| — | At most 3 retries, then the rate-limited error is returned. | Owner, t84 |
| — | When a wait would pass the caller's deadline, the rate-limited error is returned at once. | Owner, t85 |
| — | Each wait is `Retry-After` when the API gives it. With no usable `Retry-After`, the wait is 1 second, doubling on each retry. | Owner, t31 and t86 |
| t63 | The retrying transport receives the transport it wraps and its clock already built. | testing__unit#collaborators-received-set-up |
| t64 | No shared base is extracted from the three transports. The runner-up, a base transport, doesn't fit: the retrying transport decides when to ask, while the other two answer. | earned-abstraction#evaluate-at-three |
| t65 | The transport compliance suite (t17) stays internal to the module. | intentionally-public#promote-on-concrete-need |

**Data, replay, time**

| # | Decision | Decided by |
|---|----------|------------|
| t70 | The library records nothing between calls, so a stopped listing starts again from the first page. | Owner, t30 |
| — | Listing changes nothing at the API, and nothing marks an order as handled. | Owner, t89 |
| — | The library keeps no copy of any order and reads the API again on every listing. | Owner, t90 |
| — | Loss (a), accepted: "A listing is not a snapshot, so orders created or deleted while it runs may be missed or may show up anyway." | Owner, t91 |
| — | Loss (b): none. "The API never removes or changes orders on its own, and there is no retention or archiving." | Owner, t92 |
| — | Loss (c), accepted: "Once an order has been listed, the library won't notice if it is deleted later. Callers who care can fetch it by id themselves." | Owner, t93 |
| t71 | No data is written by more than one part, so no owner needs choosing. | boundary-communication#find-shared-data |
| t72 | Retry waits are measured as elapsed time on a monotonic clock. | utc-computation#convert-to-utc-on-entry |
| t73 | No time is turned into a date or a time of day, so no time zone is chosen. Order timestamps pass through unread. | utc-computation#utc-unless-one-zone-matters |

**Release and signals**

| # | Decision | Decided by |
|---|----------|------------|
| t66 | Nothing ships behind a flag. The new method, error kinds and transport are opt-in, and the existing texts are unchanged. | flag-your-changes#decide-what-needs-flag |
| t67 | Each feature ships in its own minor release, so it can be withdrawn alone. | many-more-much-smaller-steps#shared-rollback-fate |
| t68 | Each story is either structural or behavioural, never both. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t69 | The checks in t22 to t24 and t41 to t43 are the signals that show a change failing before it is tagged. | dont-fly-blind#no-failure-signals |
| t74 | The feature's reasoning is kept once, in this design section. | say-it-once#feature-reasoning-in-design-doc |

A bad release is withdrawn with a `retract` directive in `go.mod` and a
patch release.

**Slicing**

| # | Decision | Decided by |
|---|----------|------------|
| t75 | There is no slice 0. A new transport is a new implementation behind something already wired. | thin-vertical-slice#needs-slice-zero |
| t76 | The three features are each their own vertical slices. | thin-vertical-slice#one-slice-not-split |
| t77 | Listing comes first. | Owner, t3 |
| t78 | Within listing, the paged method (A1) and the deprecation of `ListOrders` (A2) are two vertical slices. | thin-vertical-slice#one-slice-not-split |
| t79 | Within errors, each kind is its own vertical slice: B1, B2 and B3. | thin-vertical-slice#one-slice-not-split |
| — | Not found ships first among the error kinds. | Owner, t87 |
| t80 | The retrying transport stays one slice (C1). | thin-vertical-slice#one-slice-not-split |

Slice marks: A1, B1 and C1 are each their feature's slice 1, the walking
skeleton. A2, B2 and B3 are vertical. No cut was made for size.

### To confirm when the code is read

- That today's error texts are exactly "order not found", "rate limit
  exceeded" and "invalid input" (README, owner t38), with no prefix.
  This affects B1, B2 and B3.
- The client type's name, and the name of the method that creates an
  order. This affects A1, B3 and C1.
- That a request body can be sent twice. If it can't, t61 applies and
  the new interface carries a method that gives the request again. This
  affects C1.
- That orders have no list calls other than `ListOrders`. This affects
  A1.
- That the transports live in package `orders`. This affects C1.
- That the library exports no error values today that callers compare
  against. This affects B1.
- The status code the API uses for invalid input, and the names of the
  pagination parameters and fields, from the OpenAPI spec. This affects
  A1 and B3.
- How the recorded-response transport matches a request to a
  recording, and that the stories leave every existing method's request
  unchanged. This affects A2 and t23.

## Stories

### A1. Read a large account's orders a page at a time

Slice 1, the walking skeleton of Listing.

As a developer whose program imports the orders client, I need to read a
large account's orders a page at a time, so that my program gets all of
them without timing out.

Out of scope: reading every page in one call, and keeping a cursor to
resume in a later run.

Acceptance:

```gherkin
Background:
  Given account A has 250 orders
  And the orders API returns at most 100 orders per page

Scenario: a large account's orders are read a page at a time
  When the program lists A's orders a page at a time to the last page
  Then it has received 250 orders
  And it received each of A's orders once

Scenario: the last page has no next cursor
  When the program asks for A's third page
  Then it receives 50 orders
  And the page has no next cursor

Scenario: a page that fails mid-listing reaches the program as an error
  Given the orders API answers the request for A's second page with status 503
  When the program lists A's orders a page at a time
  Then it has received 100 orders
  And the call for the second page returns an error
```

- `ListOrdersPage`'s doc comment says three things: an empty cursor asks
  for the first page, an empty next cursor marks the last page, and a
  cursor is only for the next call in the same run.
- The README shows how to list all of an account's orders with
  `ListOrdersPage`.

Black-box: none beyond the feature's pair.

Notes: the API's pagination parameters and fields are in its OpenAPI
spec.

### A2. Point ListOrders callers to the paged listing

Vertical slice of Listing.

As a developer whose program calls `ListOrders`, I need to be told it is
deprecated and what replaces it, so that I can move before the major
version removes it.

Out of scope: removing `ListOrders` or changing what it does.

Acceptance:

- `ListOrders`' doc comment has a `Deprecated:` paragraph that names
  `ListOrdersPage`.
- The README's listing section uses `ListOrdersPage` instead of
  `ListOrders`.
- The release's changelog entry says `ListOrders` is deprecated, names
  `ListOrdersPage`, and says it will be removed in the major version
  planned for next September.
- `.bjornstack/conventions.md` has an entry for `ListOrders`: why it
  stays, and the major version as its trigger.
- A `ListOrders` recording made by the last release replays unchanged
  and returns the same orders.

Black-box: none.

Depends on: A1. Read a large account's orders a page at a time.

### B1. Tell a missing order apart from other failures

Slice 1, the walking skeleton of Errors.

As a developer whose program imports the orders client, I need errors my
code can check by kind, so that my program handles not found, rate
limiting and invalid input each in its own way.

Acceptance:

```gherkin
Scenario: a missing order is reported as not found
  Given order "o-404" does not exist
  When the program gets order "o-404"
  Then the error is of kind not found
  And the error's text is "order not found"

Scenario: an error of no known kind keeps today's text
  Given the orders API answers every request with status 500
  When the program gets order "o-1"
  Then the error is of none of the kinds not found, rate limited or invalid input
  And the error's text is what the last release gives for that answer
```

- Every method that can report not found names `ErrNotFound` in its doc
  comment.
- The README's error section shows checking for not found with
  `errors.Is`, and still lists "order not found", "rate limit exceeded"
  and "invalid input".

Black-box: none beyond the feature's pair.

Constraints:
- Responses are classified in the client, above every transport, so a
  caller's own transport gets the same kinds without changing.

Depends on: A1. Read a large account's orders a page at a time. Both
change the client's request path.

### B2. Tell a rate-limited call apart and know how long to wait

Vertical slice of Errors.

As a developer whose program imports the orders client, I need to tell a
rate-limited call apart from other errors, so that my program waits as
long as the API asks before trying again.

Acceptance:

```gherkin
Scenario: a rate-limited call carries the API's wait
  Given the orders API rate-limits every request with Retry-After 30
  When the program gets order "o-1"
  Then the error is of kind rate limited
  And the error carries a wait of 30 seconds
  And the error's text is "rate limit exceeded"

Scenario: a rate-limited call without a wait carries none
  Given the orders API rate-limits every request with no Retry-After
  When the program gets order "o-1"
  Then the error is of kind rate limited
  And the error carries no wait
```

- The README's error section shows reading the wait with `errors.As`.

Black-box: none.

Depends on: B1. Tell a missing order apart from other failures. Both edit
the same classification function.

### B3. Tell a caller which fields of an invalid request to fix

Vertical slice of Errors.

As a developer whose program imports the orders client, I need every
wrong field of an invalid request, so that my program can tell its own
users which fields to fix.

Acceptance:

```gherkin
Scenario: every wrong field is reported
  Given the orders API refuses a create as invalid input
  And field "quantity" is wrong with message "must be 1 to 100" and code "range"
  And field "currency" is wrong with message "unknown currency" and code "unknown"
  When the program creates an order
  Then the error is of kind invalid input
  And the error carries 2 fields
  And the error carries field "quantity" with message "must be 1 to 100" and code "range"
  And the error carries field "currency" with message "unknown currency" and code "unknown"
  And the error's text is "invalid input"

Scenario: invalid input with no field detail carries no fields
  Given the orders API refuses a create as invalid input with no fields
  When the program creates an order
  Then the error is of kind invalid input
  And the error carries no fields
```

- The README's error section shows reading the fields with `errors.As`.

Black-box: none.

Notes: the field names in the scenarios are examples; the API's status
code for invalid input is in its OpenAPI spec.

Depends on: B2. Tell a rate-limited call apart and know how long to wait.
Both edit the same classification function.

### C1. Retry a rate-limited call until the API lets it through

Slice 1, the walking skeleton of the Retrying transport.

As a developer whose program imports the orders client, I need a
transport that retries rate-limited calls, so that my program no longer
needs its own retry loop.

Out of scope: retrying any failure other than a rate limit, and retrying
by default in the HTTP transport.

Acceptance:

```gherkin
Scenario: a rate-limited read succeeds after retrying
  Given order "o-1" exists
  And the orders API rate-limits the first 2 requests for "o-1"
  When the program gets order "o-1" through the retrying transport
  Then it receives order "o-1"
  And the orders API received 3 requests for "o-1"

Scenario: the third retry is the last one taken
  Given order "o-1" exists
  And the orders API rate-limits the first 3 requests for "o-1"
  When the program gets order "o-1" through the retrying transport
  Then it receives order "o-1"
  And the orders API received 4 requests for "o-1"

Scenario: after the third retry the program gets the rate-limited error
  Given order "o-1" exists
  And the orders API rate-limits every request for "o-1"
  When the program gets order "o-1" through the retrying transport
  Then the error is of kind rate limited
  And the orders API received 4 requests for "o-1"

Scenario: a retry waits as long as the API says
  Given order "o-1" exists
  And the orders API rate-limits the first request for "o-1" with Retry-After 30
  When the program gets order "o-1" through the retrying transport
  Then the second request for "o-1" reaches the API 30 seconds after the first

Scenario: without a wait from the API, the waits double from 1 second
  Given order "o-1" exists
  And the orders API rate-limits every request for "o-1" with no Retry-After
  When the program gets order "o-1" through the retrying transport
  Then the requests for "o-1" reach the API 1, 2 and 4 seconds apart

Scenario: a wait that ends before the deadline is taken
  Given order "o-1" exists
  And the orders API rate-limits the first request for "o-1" with Retry-After 30
  And the program's deadline for the call is 31 seconds away
  When the program gets order "o-1" through the retrying transport
  Then it receives order "o-1"

Scenario: a wait that would pass the deadline is not taken
  Given order "o-1" exists
  And the orders API rate-limits the first request for "o-1" with Retry-After 30
  And the program's deadline for the call is 29 seconds away
  When the program gets order "o-1" through the retrying transport
  Then the error is of kind rate limited
  And the orders API received 1 request for "o-1"
  And no time has passed

Scenario: a rate-limited create is sent again
  Given the orders API rate-limits the first create request
  When the program creates an order through the retrying transport
  Then the order is created
  And the orders API received 2 create requests with the same body

Scenario: a create that fails for another reason is sent once
  Given the orders API answers creates with status 503
  When the program creates an order through the retrying transport
  Then the call returns an error
  And the orders API received 1 create request
```

- `RetryOnRateLimit`'s doc comment says four things: it retries only
  rate-limited answers, at most 3 times, waiting for the `Retry-After`
  value or else 1 second doubling, and it returns the rate-limited error
  at once when a wait would pass the deadline.
- The README has a section on retrying with `RetryOnRateLimit`.

Black-box: none beyond the feature's pair.

Constraints:
- `Transport` is unchanged, and `RetryOnRateLimit` returns a
  `Transport`.
- Waits are measured on a monotonic clock.

Notes:
- The shared transport suite (t17) lands with this story, and the HTTP,
  recorded-response and retrying transports each pass it.
- The tests set the clock through `export_test.go` (t94).
- C1 has nine scenarios, more than the usual five. They are the edges
  of one retry rule, about 450 changed lines, so the story stays whole
  (t80).

Depends on: B2. Tell a rate-limited call apart and know how long to wait.

## Dependencies

- A1. Read a large account's orders a page at a time → A2. Point
  ListOrders callers to the paged listing.
- A1 → B1. Tell a missing order apart from other failures → B2. Tell a
  rate-limited call apart and know how long to wait → B3. Tell a caller
  which fields of an invalid request to fix.
- B2 → C1. Retry a rate-limited call until the API lets it through.

A2 can run alongside B1 to B3 and C1. B3 and C1 can run alongside each
other once B2 lands. The rest is serial: B1, B2 and B3 edit the same
classification function, and A1 and B1 change the same request path.
