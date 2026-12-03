# Orders Go client: pagination, checkable errors, retry transport

Three epics for the public Go client library of the orders REST API.
The owner asked for all three. They are filed here in the order they
are wanted: listing first, because large accounts are failing today
(t1, t77).

Each design choice below says what was decided and who decided it:
- a strategy step, cited as `<strategy>#<id>`;
- the owner's answer, cited by its thread (tN);
- the owner's request, quoted;
- "the session's pick", for a builder's choice the owner may correct;
- "the session's pick, owner deferred", for an item the owner handed
  back.

## Assumptions made in the user's absence

The library's source was not available in this session (t8). These
facts are assumed. If one is wrong, the stories it names need another
look.

- A1. The transport interface is `orders.Transport`. It has one method
  that sends a request and returns a response. Affects T1.
- A2. `ListOrders(ctx)` is the only list method. Affects L1 and L2.
- A3. The API pages with a `cursor` request parameter. Each response
  carries a next cursor, which is empty on the last page. Affects L1
  and L2.
- A4. An API error response carries a code and a message. For invalid
  input it also carries a list of fields, each with a message. Today
  the library passes the message on as a plain string. Affects E1, E2
  and E3.
- A5. The recorded-response transport replays responses from files
  saved by the current release, matching each one by method and path.
  Affects L2 and T1.
- A6. The library follows semantic versioning, and the planned major
  version is the next major. Affects every epic's release (t55).
- A7. The root package is `orders` and the client type is
  `orders.Client`. Affects every export name.
- A8. The HTTP and recorded transports live in package `orders` and are
  safe for concurrent use. Affects T1.
- A9. The README lists these error strings: "order not found", "rate
  limit exceeded" and "invalid input". Affects E1, E2 and E3.
- A10. The API answers a cursor it no longer accepts with invalid input
  on the field `cursor`. Affects L1.

## Open decisions for the user

None. Every thread was answered or handed back.

## Shared across the three epics

### Who the library serves, and what "trust" means

- About 300 importers use the library. They can be reached only through
  the release notes and the changelog (t4).
- Nothing breaks without a major version. Every deprecation and change
  is announced in the release notes and the changelog (t4).
- The error strings listed in the README keep working until the major
  version (t4).
- `ListOrders(ctx)` stays until the major version, which is next
  September at the earliest (t1, t4).

### Verification shared by all three epics

| Decision | Source |
|---|---|
| Black-box tests call the library's exported Go API from an external test package (`package orders_test`). | testing__black-box-integration#enter-through-public-interface (t9) |
| The orders REST API is stood in for by a local HTTP server in those tests. Everything in the library runs for real. | testing__black-box-integration#real-inside-stub-outside (t10) |
| Black-box tests are written in Go. | "We publish a Go client library" (t11) |
| Unit tests are written in Go and run under `go test`. | "We publish a Go client library" (t12) |
| Unit tests prove error-body-to-kind mapping, wrong-field parsing, cursor following and backoff delays. No story lists unit tests. | testing#push-tests-down, testing#layer-by-what-you-verify (t13) |
| One black-box happy path and one unhappy path per epic boundary. | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| Another team builds the orders API on its own pipeline (owner, t21). So consumer-side contract tests cover the endpoints and fields the library reads. | testing__contract#identify-what-you-use, testing__contract#tests-against-stub; owner (t21) |
| Those contract tests are checked against the API's published OpenAPI spec. | testing__contract#validate-against-artifact; owner (t22) |
| Each story adds the contract expectations for the API fields it reads. | testing__contract#validate-against-artifact (t66) |
| A provider-side contract test checks that the README error strings come back unchanged. A failure blocks the release. | testing__contract#failing-contract-blocks-change (t15) |
| A provider-side contract test checks that a custom transport written against today's `Transport` compiles unchanged. | testing__contract#run-contracts-against-implementation (t16) |
| A provider-side contract test checks that recordings made by the current release replay unchanged under the new one. | testing__contract#run-contracts-against-implementation (t17) |
| The HTTP, recorded and retry transports all pass one shared transport compliance suite, parameterized by a factory. | compliance-test-suites#two-implementations-one-contract, compliance-test-suites#shared-test-function (t14) |
| CI runs `gorelease` against the last release and fails on any incompatible API change. | dont-fly-blind#no-failure-signals (t57) |

### Architecture shared by all three epics

| Decision | Source |
|---|---|
| No new package is added. The library is one domain. | guidance/whole/domain-first-packaging.md, SKIP WHEN "a single-purpose library" (t34) |
| Each epic ships in its own minor release. | many-more-much-smaller-steps#shared-rollback-fate (t55) |
| No feature flag is used. Every new capability is opt-in: a new call, new error identities, a new transport. | flag-your-changes#decide-what-needs-flag (t56) |
| A new export exists only where a caller uses it. Backoff base, cap and jitter stay unexported. | intentionally-public#default-unexported (t58) |
| Black-box tests reach the test clock through `export_test.go`, not through an export. | intentionally-public#unexported-need-is-signal (t59) |
| The library keeps nothing between calls. A stopped listing resumes from the cursor the caller stored. | owner (t23); recorded as t50 |
| Nothing in the orders API is changed by any of this work, and nothing there marks an order as handled. So no acknowledgement, no-copy or losses question applies. | owner (t78, t79) |
| No computation turns a time into a date, so no zone is involved. | utc-computation#utc-unless-one-zone-matters |
| Feature reasoning is kept once, in this document. | say-it-once#feature-reasoning-in-design-doc (t67) |
| There is no slice 0. Every path runs on what the library already runs. | thin-vertical-slice#needs-slice-zero (t68) |

Note: domain-first-packaging has no id on its SKIP WHEN section.

### Order of work and dependencies

- Lane L: L1, then L2.
- Lane E: E1, then E2, then E3. These run in series because all three
  change the one place where the client turns an API error response
  into an error.
- T1 starts after E2 lands.
- Lanes L and E can run in parallel. Both touch the client's response
  handling. To avoid collisions, lane L must not edit the error
  translation. Lane L's errors go through whatever translation exists
  at the time.

---

# Epic L: list a large account's orders page by page

As a developer whose account holds many orders, I need to fetch my
orders page by page, so that I can get all of them without the call
timing out.

Out of scope:
- A caller choosing the page size. The API's default is used for now
  (t72).
- Removing `ListOrders(ctx)`. That waits for the major version, next
  September at the earliest (t1).
- Retrying a failed page inside the listing. Callers who want retries
  use the retry transport (Epic T).
- List calls other than orders (A2).

Exit test (owner, t5): an account of any size can list all its orders
page by page without timing out, and `ListOrders` is marked deprecated
with a pointer to the new way.

## Verification

- Entry point: `Client.ListOrdersPage` and `Client.AllOrders`, called
  from an external test package.
- Observed: the orders and errors the developer receives, and the
  requests the stood-in API received.
- Stubbed: the orders REST API, by a local HTTP server.
- What the developer does next with each output:
  - With the next cursor, they pass it back for the next page,
    sometimes from another process. So it is an opaque string they can
    store (owner, t23).
  - With each order, they process or display it in their own system.
    So it is the same `Order` type with the same fields that
    `ListOrders` returns, and callers switch without changing their
    handling code (owner, t84).
- The unhappy path is chosen by ranking the failures a developer can
  hit (testing__black-box-integration#one-happy-one-unhappy, t20):
  - A later page fails and the partial list reads as complete. This is
    a wrong result, and it ranks top.
  - A slow listing. This is degraded experience.

```gherkin
Background:
  Given account A with 250 orders
  And the orders API serves 100 orders per page

Scenario: a large account lists all its orders page by page
  When the developer lists all of A's orders page by page
  Then the developer has received 250 orders
  And each of A's orders was received once

Scenario: a later page failing ends the listing with an error
  Given the orders API answers A's second page with a server error
  When the developer lists all of A's orders page by page
  Then the listing ends with an error
  And the developer has received 100 orders
```

Approved by the owner (t31).

## Architecture

| Decision | Source |
|---|---|
| The page call is `Client.ListOrdersPage(ctx, cursor)`, returning `orders.Page` with `Orders []orders.Order` and `NextCursor string`. An empty cursor asks for the first page. An empty `NextCursor` means the last page. | domain-first-packaging#exports-extend-package-name (t60); A3 |
| The cursor is an opaque string the caller can store and pass back later, from any process. | owner (t23) |
| Pages hold the same `orders.Order` type `ListOrders` returns. | owner (t84) |
| `Client.AllOrders(ctx)` walks every page for the caller as a scanner-style iterator (`Next`, `Order`, `Err`) that works on any Go version. | owner (t71) |
| The deprecation note on `ListOrders` points at `AllOrders`. | owner (t71) |
| `ListOrders` is marked with a standard `// Deprecated:` doc paragraph, and the change is announced in the changelog and release notes. | owner (t73) |
| `ListOrders(ctx)` keeps sending exactly the request it sends today. | owner's exit test (t7); recorded as t42 |
| Reading a page's next cursor is a pure function. Following cursors is coordination. | compute-or-coordinate#logic-apart-from-collaborators (t45) |
| Two vertical slices: L1 `ListOrdersPage` first, then L2 `AllOrders` together with the deprecation. | thin-vertical-slice#one-slice-not-split, case 1 (t83) |
| Slice marks: L1 vertical, slice 1, the walking skeleton. L2 vertical. | thin-vertical-slice#one-slice-not-split |

Why `ListOrders` keeps today's request (t42): the callers' recorded
responses (A5) hold only today's single request. A paging `ListOrders`
would send requests those recordings lack, and their tests would fail,
which t7 rules out.

## Story L1: Fetch my orders one page at a time

Slice 1, the walking skeleton.

As a developer whose account holds many orders, I need to fetch my
orders one page at a time, so that no single call has to carry them
all.

Out of scope: a call that walks every page for me (L2).

Acceptance:

```gherkin
Background:
  Given account A with 250 orders
  And the orders API serves 100 orders per page

Scenario: a large account lists all its orders page by page
  When the developer lists all of A's orders page by page
  Then the developer has received 250 orders
  And each of A's orders was received once

Scenario: the first page comes with a cursor to the next
  When the developer asks for a page of A's orders with no cursor
  Then the page holds 100 orders
  And the page has a next cursor

Scenario: a stored cursor continues from another client
  Given the developer stored the next cursor of A's second page
  When a new client asks for a page of A's orders with that cursor
  Then the page holds A's orders 201 to 250
  And the page has no next cursor

Scenario: a cursor the API no longer accepts is refused
  Given the orders API refuses the cursor "c-expired"
  When the developer asks for a page of A's orders with cursor "c-expired"
  Then the developer receives no page
  And the error's message is "invalid input"
```

- A page's orders are of the type `orders.Order`, the type `ListOrders`
  returns.
- The changelog and release notes announce `ListOrdersPage`.

Black-box: a large account lists all its orders page by page.

Notes: The consumer contract test for the cursor parameter and the next
cursor field is checked against the API's OpenAPI spec.

## Story L2: List every order of a large account in one call

As a developer moving off `ListOrders`, I need one call that walks
every page for me, so that I get all my orders without a timeout and
without writing the paging loop.

Out of scope: removing `ListOrders` (major version).

Depends on: L1.

Acceptance:

```gherkin
Background:
  Given account A with 250 orders
  And the orders API serves 100 orders per page

Scenario: every order arrives once
  When the developer reads A's orders through AllOrders to the end
  Then the developer has received 250 orders
  And each of A's orders was received once
  And the iteration ends with no error

Scenario: a later page failing ends the listing with an error
  Given the orders API answers A's second page with a server error
  When the developer reads A's orders through AllOrders to the end
  Then the developer has received 100 orders
  And the iteration ends with an error

Scenario: an account with no orders
  Given account B with no orders
  When the developer reads B's orders through AllOrders to the end
  Then the developer has received 0 orders
  And the iteration ends with no error

Scenario: stopping early fetches no further page
  When the developer reads 10 of A's orders through AllOrders and stops
  Then the orders API received 1 request for A's orders
```

- `ListOrders`'s doc comment has a `Deprecated:` paragraph that names
  `AllOrders` as its replacement.
- A recording of `ListOrders` made with the current release replays
  unchanged and returns the same orders.
- The changelog and release notes announce `AllOrders`. They also
  announce that `ListOrders` is deprecated and will be removed no
  earlier than the major version next September.
- The README's listing section shows `AllOrders` and `ListOrdersPage`.

Black-box: a later page failing ends the listing with an error.

---

# Epic E: errors callers can check in code

As a developer calling the orders API, I need errors my code can check
by kind, so that my program handles not-found, rate-limited and invalid
input differently without matching strings.

Out of scope:
- Identities for any failure other than the three kinds (t39).
- Changing any README error string (t40).
- Removing string matching. That waits for the major version.

Exit test (owner, t6): callers can check not-found, rate-limited and
invalid-input errors in code, see every wrong field on invalid input,
and still match on the README error strings.

## Verification

- Entry point: any client call that returns an error, called from an
  external test package.
- Observed: the error's kind, its data, and its message.
- Stubbed: the orders REST API, by a local HTTP server.
- What the developer does next with each kind:
  - Not-found: they treat the order as absent, so the kind is all they
    need (owner, t26).
  - Rate-limited: they wait and try again, so the error carries
    Retry-After when the API sends one (owner, t24).
  - Each wrong field: they show its message beside their own form
    field, so each entry carries the field name as the API spells it
    and the API's message (owner, t25).
- The unhappy path is a README string changing, so that an existing
  importer's string match silently misses (owner, t27). The owner
  picked it over an unknown error being reported as one of the three
  kinds.

```gherkin
Scenario: a missing order is told apart in code
  Given no order "ord_404" exists
  When the developer gets order "ord_404"
  Then the error is of the not-found kind
  And the error's message is "order not found"

Scenario: an invalid request keeps its README message
  When the developer creates an order with quantity 0 and no customer
  Then the error is of the invalid-input kind
  And the error's message is "invalid input"
```

Approved by the owner (t32, t81).

Retry-After sent as a date is a decision over the current time. It is
tested in a unit test with "now" passed in, not through a clock
(time-in-tests#how-tests-get-times, t18).

## Architecture

| Decision | Source |
|---|---|
| Not-found, rate-limited and invalid input each get an identity. Callers asked to handle them differently. | failure-identity#give-failure-identity (t35) |
| Callers compare identities with `errors.Is`, and read the wait and the wrong fields as data with `errors.As`. | failure-identity#compare-identity-not-text (t36) |
| The client turns each API error response into its identity where it reads the response, the same for every transport. | failure-identity#translate-at-entry (t37) |
| An invalid request is one failure that lists every wrong field. | failure-identity#split-by-what-caller-acts-on (t38) |
| An API error of none of the three kinds gets no identity and keeps today's message. | failure-identity#give-failure-identity (t39) |
| Each error's message stays exactly today's README string. | owner (t4); recorded as t40 |
| The README tells callers to use `errors.Is` and `errors.As`, and marks string matching as deprecated until the major version. | grow-dont-break#deprecate-external-contracts (t41) |
| Not-found is `orders.ErrNotFound`. | domain-first-packaging#exports-extend-package-name (t61) |
| Rate-limited is `orders.ErrRateLimited`, with the type `*orders.RateLimitedError` carrying `RetryAfter time.Duration`, which is zero when the API sent none. | domain-first-packaging#exports-extend-package-name (t62); owner (t24) |
| Invalid input is `orders.ErrInvalidInput`, with the type `*orders.InvalidInputError` whose `Fields` holds `orders.FieldError{Field, Message}`. | domain-first-packaging#exports-extend-package-name (t63); owner (t25) |
| A Retry-After sent as a date is converted to UTC where it is read. The wait is that instant minus now, and zero if it has passed. | utc-computation#convert-to-utc-on-entry (t53) |
| Turning an error body into its kind is a pure function. | compute-or-coordinate#logic-apart-from-collaborators (t45) |
| One vertical slice per kind, in this order: not-found, rate-limited, invalid input. | thin-vertical-slice#one-slice-not-split, case 1 (t69); owner's order (t77) |
| Slice marks: E1 vertical, slice 1, the walking skeleton. E2 vertical. E3 vertical. | thin-vertical-slice#one-slice-not-split |

Deviation recorded: failure-identity#test-identity-and-facts says to
test facts, never a message's wording. Here the README strings are
tested word for word, because they are a published promise. Owner's
reason (t27): "Our ~300 importers match on the README strings, and we
can only reach them through release notes."

## Story E1: Tell a missing order apart in code

Slice 1, the walking skeleton.

As a developer calling the orders API, I need a missing order reported
as a kind I can check, so that my code treats the order as absent
without matching a string.

Out of scope: the rate-limited and invalid-input kinds (E2, E3).

Acceptance:

```gherkin
Scenario: a missing order is told apart in code
  Given no order "ord_404" exists
  When the developer gets order "ord_404"
  Then the error is of the not-found kind
  And the error's message is "order not found"

Scenario: an error of no known kind keeps its message
  Given the orders API answers order "ord_1" with a server error "upstream unavailable"
  When the developer gets order "ord_1"
  Then the error is not of the not-found kind
  And the error's message is "upstream unavailable"
```

- The README's errors section shows `errors.Is(err, orders.ErrNotFound)`.
  It says that matching on the listed strings is deprecated, and that
  the strings keep working until the major version.
- The changelog and release notes announce `orders.ErrNotFound` and the
  deprecation of string matching.

Black-box: a missing order is told apart in code.

## Story E2: Tell a rate-limited call apart, with the wait the API asked for

As a developer whose calls get rate limited, I need a rate-limited
error I can check and read the wait from, so that my code waits as
long as the API asked before trying again.

Depends on: E1.

Acceptance:

```gherkin
Scenario Outline: a rate-limited call carries the API's wait
  Given the orders API answers order "ord_1" with rate limited and Retry-After <header>
  When the developer gets order "ord_1"
  Then the error is of the rate-limited kind
  And the error's wait is <wait>
  And the error's message is "rate limit exceeded"

  Examples:
    | header | wait |
    | "30"   | 30s  |
    | "0"    | 0s   |
    | absent | 0s   |

Scenario: a Retry-After date gives the time until it
  Given it is 2026-10-21T07:27:30Z
  And the orders API answers order "ord_1" with rate limited and Retry-After "Wed, 21 Oct 2026 07:28:00 GMT"
  When the developer gets order "ord_1"
  Then the error's wait is 30s

Scenario: a Retry-After date already past gives no wait
  Given it is 2026-10-21T07:29:00Z
  And the orders API answers order "ord_1" with rate limited and Retry-After "Wed, 21 Oct 2026 07:28:00 GMT"
  When the developer gets order "ord_1"
  Then the error's wait is 0s
```

- The README's errors section shows `orders.ErrRateLimited` and reading
  `RetryAfter` through `*orders.RateLimitedError`.
- The changelog and release notes announce the rate-limited kind.

Black-box: none.

Notes: The consumer contract test for the 429 status and the
Retry-After header is checked against the API's OpenAPI spec.

## Story E3: See every wrong field of an invalid request

As a developer submitting orders, I need every wrong field of an
invalid request, so that I can show each message beside the field it
belongs to.

Depends on: E2.

Acceptance:

```gherkin
Scenario: an invalid request keeps its README message
  When the developer creates an order with quantity 0 and no customer
  Then the error is of the invalid-input kind
  And the error's message is "invalid input"

Scenario: every wrong field is listed as the API spells it
  Given the orders API refuses a create-order request with field "quantity" "must be at least 1" and field "customer" "is required"
  When the developer creates an order with quantity 0 and no customer
  Then the error's fields hold "quantity" with "must be at least 1"
  And the error's fields hold "customer" with "is required"
  And the error's fields hold nothing else

Scenario: a nested field keeps the API's spelling
  Given the orders API refuses a create-order request with field "shipping_address.postcode" "is not a valid postcode"
  When the developer creates an order with shipping postcode "x"
  Then the error's fields hold "shipping_address.postcode" with "is not a valid postcode"
```

- The README's errors section shows `orders.ErrInvalidInput` and
  reading `Fields` through `*orders.InvalidInputError`.
- The changelog and release notes announce the invalid-input kind and
  its field list.

Black-box: an invalid request keeps its README message.

Notes: The consumer contract test for the field list in the API's error
body is checked against the API's OpenAPI spec.

---

# Epic T: a transport that retries rate-limited calls

As a developer whose calls get rate limited, I need a transport that
retries with backoff, so that my calls succeed without me writing retry
logic.

Out of scope:
- Retrying anything other than 429 rate limited (t28).
- Changing the existing `orders.Transport` interface (t43).
- Metrics or hooks reporting retries.

Exit test (owner, t7): callers can use a retry-with-backoff transport,
and their existing custom transports and recorded-response tests still
compile and pass unchanged.

## Verification

- Entry point: a client built with `orders.NewRetryTransport`, called
  from an external test package.
- Observed: the order or error the developer receives, the requests the
  stood-in API received, and when each one arrived.
- Stubbed: the orders REST API, by a local HTTP server.
- Time: the retry sequence is behaviour that unfolds as time passes. It
  is tested on a clock the test controls, passed in when the retry
  transport is built, and reached through `export_test.go`
  (time-in-tests#how-tests-get-times step 1.3,
  time-in-tests#controlled-clock-as-collaborator; t19, t59).
- Backoff delays are tested as a computation over the attempt number,
  the API's answer and a random value passed in
  (time-in-tests#how-tests-get-times step 1.1, t18).
- What the developer does next: with a successful response, the same as
  without retries. With the rate-limited error, the same as in E2.
- The unhappy path: with only 429 retried (owner, t28), a duplicated
  order create is ruled out. The top remaining failure is retries
  running out.

```gherkin
Scenario: a rate-limited call succeeds on retry
  Given the developer's client uses the retry transport
  And the orders API answers the first request for order "ord_1" with rate limited
  When the developer gets order "ord_1"
  Then the developer receives order "ord_1"
  And the orders API received 2 requests for "ord_1"

Scenario: retries run out on a rate-limited call
  Given the developer's client uses the retry transport
  And the orders API answers every request for order "ord_1" with rate limited
  When the developer gets order "ord_1"
  Then the error is of the rate-limited kind
  And the orders API received 4 requests for "ord_1"
```

Approved by the owner (t33, t81).

## Architecture

| Decision | Source |
|---|---|
| Only 429 rate limited is retried. The API never acted on such a request, so no retry repeats an order create. | owner (t28); recorded as t51 |
| 3 retries by default. The caller can change the number with `orders.WithMaxRetries(n)`. | owner (t29); name from domain-first-packaging#exports-extend-package-name (t64) |
| Retry-After is used when sent. Otherwise exponential backoff with jitter, starting at 1s and capped at 30s. The cap applies to backoff only. | owner (t30); recorded as t54 |
| Each backoff wait is a random time between half and all of 1s·2^(n−1), capped at 30s. | the session's pick: jitter without dropping below half (t65) |
| When the wait would run past the caller's context deadline, the rate-limited error is returned at once. | owner (t76) |
| The retry transport is built with `orders.NewRetryTransport(inner, opts...)` and wraps any transport the caller passes it. Not a retrying HTTP transport, because recorded tests couldn't retry with one. | earned-abstraction#extract-shared-part (t49); name from domain-first-packaging#exports-extend-package-name (t64) |
| No shared base is extracted from the HTTP, recorded and retry transports. The retry one varies at a different point: it waits and resends, it doesn't send. | earned-abstraction#evaluate-at-three (t48) |
| The new method goes on a new interface, `orders.ResendTransport`, which embeds the unchanged `orders.Transport` and adds `Resend(ctx, req)`. `Resend` sends again a request the transport has already sent. | grow-dont-break#add-new-alongside-old (t43); method chosen as the session's pick, owner deferred (t74 → t82): only the sending transport can rebuild a body |
| The HTTP transport implements `Resend` from the buffered body. The recorded transport implements it by serving the next recording for the same request. | the session's pick, owner deferred (t82) |
| Through a `ResendTransport`, any rate-limited request is retried. Through a plain `Transport`, only requests with no body are retried. | owner (t75 (b)) |
| The recorded-response transport owns the recording format. Existing recordings replay unchanged. | boundary-communication#single-owner (t47); owner (t7) |
| The retry transport receives the transport it wraps, a clock and a random source already set up. | testing__unit#collaborators-received-set-up (t46) |
| The backoff delay is a pure function. The retry loop is coordination. | compute-or-coordinate#logic-apart-from-collaborators (t45) |
| The retry wait is measured on a monotonic clock. | utc-computation#convert-to-utc-on-entry (t52) |
| One slice. The work is an estimated 450 changed lines with its tests and the compliance suite, under the limit. | thin-vertical-slice#one-slice-not-split, case 4 (t70) |

## Story T1: Get past a rate limit without writing my own retries

Slice 1, the walking skeleton.

As a developer whose calls get rate limited, I need a transport that
retries with backoff, so that my calls succeed without me writing retry
logic.

Depends on: E2 (the retry transport returns the rate-limited error when
retries run out).

Acceptance:

```gherkin
Background:
  Given the developer's client uses the retry transport

Scenario: a rate-limited call succeeds on retry
  Given the orders API answers the first request for order "ord_1" with rate limited
  When the developer gets order "ord_1"
  Then the developer receives order "ord_1"
  And the orders API received 2 requests for "ord_1"

Scenario Outline: retries stop at the retry limit
  Given the retry transport allows <retries> retries
  And the orders API answers the first <limited> requests for order "ord_1" with rate limited
  When the developer gets order "ord_1"
  Then the outcome is <outcome>
  And the orders API received <requests> requests for "ord_1"

  Examples:
    | retries | limited | outcome                 | requests |
    | 3       | 3       | order "ord_1"           | 4        |
    | 3       | 4       | a rate-limited error    | 4        |
    | 0       | 1       | a rate-limited error    | 1        |

Scenario: the API's Retry-After sets the wait
  Given the orders API answers the first request for order "ord_1" with rate limited and Retry-After "5"
  When the developer gets order "ord_1"
  Then the second request for "ord_1" arrives 5s after the first

Scenario: a failure other than rate limited is not retried
  Given the orders API answers order "ord_1" with a server error "upstream unavailable"
  When the developer gets order "ord_1"
  Then the error's message is "upstream unavailable"
  And the orders API received 1 request for "ord_1"

Scenario: a wait past the caller's deadline is not taken
  Given the developer's deadline is 2s away
  And the orders API answers order "ord_1" with rate limited and Retry-After "10"
  When the developer gets order "ord_1"
  Then the error is of the rate-limited kind
  And the orders API received 1 request for "ord_1"

Scenario Outline: a body is resent only through a transport that can resend it
  Given the retry transport wraps <inner>
  And the orders API answers the first create-order request with rate limited
  When the developer creates an order with quantity 2 for customer "cus_1"
  Then the outcome is <outcome>
  And the orders API received <requests> create-order requests

  Examples:
    | inner                                  | outcome              | requests |
    | the HTTP transport                     | the created order    | 2        |
    | a custom transport without Resend      | a rate-limited error | 1        |

Scenario Outline: backoff without Retry-After grows and is capped
  Given the orders API sends no Retry-After
  When retry <n> waits
  Then the wait is between <low> and <high>

  Examples:
    | n | low  | high |
    | 1 | 0.5s | 1s   |
    | 2 | 1s   | 2s   |
    | 3 | 2s   | 4s   |
    | 6 | 16s  | 30s  |
    | 7 | 30s  | 30s  |
```

- A custom transport written against today's `orders.Transport`
  compiles unchanged and works as the client's transport.
- A recording made with the current release replays unchanged through
  the recorded-response transport.
- A recording of a rate-limited answer followed by a success replays in
  that order through the retry transport over the recorded transport.
- The README's transport section shows `orders.NewRetryTransport`,
  `orders.WithMaxRetries` and `orders.ResendTransport`. It says that
  only rate-limited requests are retried, and that bodies are resent
  only through a `ResendTransport`.
- The changelog and release notes announce the retry transport and
  `orders.ResendTransport`.

Black-box: a rate-limited call succeeds on retry; retries run out on a
rate-limited call (the outline's second row).

Constraints:
- The retry transport is safe for concurrent use by many goroutines, as
  the HTTP and recorded transports are (A8).
- Waits are measured on a monotonic clock, never as the difference
  between two readings of the system time.

Notes: The story is one scenario past the five-scenario smell. It stays
one story because every scenario shows the one rule of when a
rate-limited request is sent again.

---

## Dependency summary

| Story | Title | Depends on | Can run alongside |
|---|---|---|---|
| L1 | Fetch my orders one page at a time | none | E1, E2, E3 |
| L2 | List every order of a large account in one call | L1 | E1, E2, E3, T1 |
| E1 | Tell a missing order apart in code | none | L1, L2 |
| E2 | Tell a rate-limited call apart, with the wait the API asked for | E1 | L1, L2 |
| E3 | See every wrong field of an invalid request | E2 | L1, L2, T1 |
| T1 | Get past a rate limit without writing my own retries | E2 | L2, E3 |

Collision rules:
- E1, E2 and E3 are serial because each one changes the client's error
  translation.
- L1 and L2 must not edit the error translation.
- T1 adds `Resend` to the HTTP and recorded transports. No other story
  edits those transports.
