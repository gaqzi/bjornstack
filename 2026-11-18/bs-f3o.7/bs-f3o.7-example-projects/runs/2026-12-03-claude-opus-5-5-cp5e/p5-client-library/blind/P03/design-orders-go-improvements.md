# orders-go: paging, error kinds, a retrying transport, transport checks

Design and stories for `github.com/<our-org>/orders-go`, package `orders`.
Each decision says what was decided and who decided it. The source is one of:

- the strategy step, as `<strategy>#<step>`;
- the owner's answer, as the thread number where it was given, such as `t23`;
- the first prompt's words, in quotes;
- "the session's pick", for a builder's choice;
- "the session's pick, owner deferred", for a choice the owner handed back.

## Shared across all epics

### Checks on every epic (owner: t6, t7)
- Code and tests that callers wrote against today's release keep compiling and passing.
- The shipped error strings keep matching exactly:
  - `orders: order not found`
  - `orders: rate limit exceeded`
  - `orders: invalid input`
  - `orders: unauthorized`

  (t22)
- Every change gets a changelog entry and goes out with release notes. These are the only ways the project reaches its roughly 300 importers (t6, t26). This is a convention for every change, so no story lists it.
- `ListOrders(ctx)` is deprecated, points to the paging call, and is removed in the major version in September 2027, not before (t3, t23).

### What will be true after all of this ships (owner, t7)
Large accounts can list all their orders, callers can branch on error kinds in code, and a retrying transport exists, all without breaking any caller's existing code or tests.

### Verification shared by every epic
| Decision | Source |
|---|---|
| The tests that drive the entry point are written in Go | t8, "We publish a Go client library" |
| The entry point is the library's exported API, called from a test package outside `orders` (`orders_test`) | t9, testing__black-box-integration#enter-through-public-interface |
| The orders REST API is stood in for by an HTTP server started in the test. The library's client and transports run for real | t10, testing__black-box-integration#real-inside-stub-outside |
| Unit tests run under `go test` with the standard `testing` package | t11, the session's pick: standard, no new dependency |
| Turning an API response into an error kind is proven in unit tests | t12, testing#push-tests-down |
| Reading the per-field problems out of an invalid-input response is proven in unit tests | t13, testing#push-tests-down |
| The black-box budget is one happy and one unhappy scenario per epic boundary. Every other scenario is proven in unit tests | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| Consumer contract tests cover only the endpoints and fields the library reads from the orders API | t16, testing__contract#identify-what-you-use |
| Those contract tests run against the stand-in API | t17, testing__contract#tests-against-stub |
| Those expectations are validated against the published OpenAPI 3 spec | t63 (fact from t25c), testing__contract#validate-against-artifact |
| CI blocks a change that `gorelease` reports as incompatible with the latest v1 release. The runner-up was `apidiff` alone, which ignores `go.mod` | t61, testing__contract#failing-contract-blocks-change; the owner handed the choice back in t26 |
| A test module written as an importer runs in CI against every change. It uses today's exported API and recordings made with today's release | t62, testing__contract#run-contracts-against-implementation; the owner handed the choice back in t26 |
| These CI checks are the failure signals each release must pass | t64, dont-fly-blind#no-failure-signals |

Why t61 and t62 stand in for consumer contracts (asked in t26). The owner ruled out collecting contracts from importers (t26), so the two checks cover it between them:

- `gorelease` catches any change to the exported API's signatures.
- The importer module catches the behaviour importers rely on: the exact README strings, `ListOrders` results, and old recordings still replaying.

A list kept by hand would drift without anyone noticing.

### Architecture shared by every epic
| Decision | Source |
|---|---|
| The library owns one capability, orders, in package `orders` | t31, "call our public REST API for orders"; t70 |
| No data is shared that needs an owner. The library stores nothing between calls | t55, "call our public REST API for orders" |
| The library records nothing. A call that stops is sent again by the caller | t56, "Outside developers import it to call our public REST API" |
| No time becomes a date, so no zone enters the design | t50, utc-computation#utc-unless-one-zone-matters |
| Anything this design does not name as exported stays unexported | t35, intentionally-public#default-unexported |
| Each epic goes out in its own minor v1 release | t57, many-more-much-smaller-steps#shared-rollback-fate |
| Structural moves land as their own commits, apart from behaviour | t58, many-more-much-smaller-steps#mixed-structural-behavioral |
| No feature flag: the new call, kinds, transport and checks are opt-in | t59, flag-your-changes#decide-what-needs-flag |
| The design's reasoning is kept once, in this file | t65, say-it-once#feature-reasoning-in-design-doc |
| There is no slice 0. Nothing in the path is new to run | t66, thin-vertical-slice#needs-slice-zero |
| `orders.Transport` stays exactly as it is, with only `Do(ctx, *http.Request) (*http.Response, error)`, until v2 | owner, t100. This cancels t44 (a new interface for `Idempotent`): t79 makes every 429 safe to resend, so nothing would call that method |
| `Client` and every transport this work adds are safe for concurrent use | t70 (fact), t96 |
| The lowest supported Go version stays 1.21. No new code uses a newer API | t70 (fact), t97 |

### Facts the owner gave (no code was available)
- Module `github.com/<our-org>/orders-go`, package `orders` (t70).
- `orders.Transport` has one method, `Do`. The shipped transports are `HTTPTransport` and `RecordedTransport` (t70, t102).
- `RecordedTransport` matches a recording by method plus the full URL, including the query. The body is not compared (t71).
- With no `cursor` and no `page_size`, `GET /orders` returns every order. Sending either parameter switches it to pages of 100 by default. The next cursor comes back in `next_cursor`, which is empty on the last page (t72).
- A walk never sees an order twice. An order created during a walk may or may not appear (t72).
- A rate-limited response is a 429 with `Retry-After` in seconds. The API rejects it before any processing, so sending a write again is safe (t25, t79).
- An invalid-input response gives a field name and a message for each wrong field (t25).

---

## Epic A: List all orders of a large account

As an outside developer with a large account, I need to walk my orders one cursor page at a time, so that listing all my orders finishes. (owner, t2)

Out of scope:
- A Go iterator over pages.
- Letting the caller choose the page size (owner, t74).
- List calls for anything but orders. Orders are the only list (owner, t73).
- Retrying a failed page.

### Verification
- **Happy path** (owner approved, t30):
  ```gherkin
  Scenario: a large account lists every order
    Given account A with 250 orders on the orders API
    And the API returns at most 100 orders per page
    When the developer calls ListPage from an empty cursor, then with each Next, until Next is empty
    Then the developer has received 250 orders
    And each order is received once, in the order the API returned them
  ```
- **Unhappy path:** a page fails partway and must not look like the end of the list (t20, testing__black-box-integration#one-happy-one-unhappy). A skipped order ranked as the runner-up, but a stand-in API cannot cause one.
- **What the developer does with each order next:** processes it, for example storing or displaying it. Nothing more is asked of the library (owner, t29a).

### Architecture
| Decision | Source |
|---|---|
| The paging call takes a cursor and returns one page with the next cursor. The runner-up was an iterator, which hides the cursor | t32, "List calls support the API's cursor pagination" |
| It is `orders.Client.ListPage(ctx, cursor string) (orders.Page, error)`. `ListOrdersPage` was rejected because it repeats the package name | t83, domain-first-packaging#exports-extend-package-name (owner deferred, t75) |
| `orders.Page` holds `Orders` and `Next`. `Next` is empty on the last page | t33 domain-first-packaging#exports-extend-package-name; t86, t72 |
| Every paged request sends `page_size=100`, and also `cursor` on every page after the first | t87, t72 |
| Neither call removes duplicate orders | t88, t72 |
| `ListOrders(ctx)` keeps its signature and walks every page through `ListPage` | owner, t23; t36 |
| `ListOrders` returns no orders and the error when any page fails | t37, "returns every order at once" |
| `ListOrders` gets a `Deprecated:` doc comment naming `ListPage` and its removal in v2 in September 2027 | owner, t3; t38 |
| `RecordedTransport` gets a fallback: a request with `cursor` or `page_size` that has no recording of its own replays the recording of the same URL without those two parameters, read as the only page | owner, t101 |
| The changelog and release notes say that the URL changed, for callers whose own fake transport matches full URLs | owner, t101 |
| The `ListOrders` rebuild ships without a flag, as a known fix for timeouts | t60, flag-your-changes#decide-what-needs-flag |
| Epic A is cut into `ListPage` first (vertical), then the `ListOrders` rebuild (vertical). Paging is the most wanted part | t67, thin-vertical-slice#one-slice-not-split; owner, t2 |

---

## Epic B: Tell failures apart in code

As an outside developer, I need to check in code whether a call failed as not found, rate limited, or invalid input, so that my program can respond to each failure correctly. (owner, t4)

Out of scope:
- Kinds for server failures or network errors.
- Any change to the text of an error.

### Verification
- **Happy path** (owner approved, t30):
  ```gherkin
  Scenario: a missing order is told apart in code
    Given no order "O-404" on the orders API
    When the developer fetches order "O-404"
    Then the error matches ErrNotFound
    And the error's text is "orders: order not found"
  ```
- **Unhappy path:** a server failure is not reported as any kind, and its text is unchanged (owner, t24a).
- **What the developer does next** (owner, t29):
  - With a not-found error, they treat the order as missing.
  - With a rate-limited error, they wait the time it carries, then try again.
  - With an invalid-input error, they show each field's problem to their own user.

### Architecture
| Decision | Source |
|---|---|
| The kinds are exported sentinel errors that callers check with `errors.Is`: `ErrNotFound`, `ErrRateLimited`, `ErrInvalidInput`, `ErrUnauthorized` | t39, failure-identity#compare-identity-not-text |
| Unauthorized gets a kind too, because callers match on its string | t40, t22 |
| A rate-limited error is a `*orders.RateLimitError` with `RetryAfter time.Duration`, read with `errors.As`, and it matches `ErrRateLimited` | t41, owner t29c |
| An invalid-input error is a single `*orders.InvalidInputError` with `Fields []orders.FieldError`, where each `FieldError` has `Field` and `Message`. It matches `ErrInvalidInput` | t42, failure-identity#split-by-what-caller-acts-on; owner t4 |
| Each kind's `Error()` text is exactly its README string | t43, owner t22 |
| The client turns each API response into a kind in one place, whichever transport returned it. This is a pure function, separate from the call | t89, failure-identity#translate-at-entry; compute-or-coordinate#logic-apart-from-collaborators |
| Each response that produces a README string today keeps producing that string | t90, t22 |
| Epic B is cut by kind into not found (vertical, slice 1), rate limited, invalid input and unauthorized (each vertical) | t68, thin-vertical-slice#one-slice-not-split |

A rule is held back here. failure-identity#message-for-the-fixer would put values such as the order id into error text. The owner keeps that text exact (t22), so those values are available as data on the error instead.

---

## Epic C: Get through rate limiting without a retry loop of my own

As an outside developer, I need a transport that retries with backoff when the API rate-limits me, so that my calls get through without my own retry loop. (owner, t5)

Out of scope:
- Retrying server failures, timeouts or network errors.
- Any change to `orders.Transport` (owner, t100).

### Verification
- **Happy path** (owner approved, t30):
  ```gherkin
  Scenario: a rate-limited call gets through
    Given the API answers the first two requests for order "O-7" as rate limited with Retry-After "2"
    And then answers with order "O-7"
    When the developer fetches order "O-7" through a RetryTransport
    Then the developer receives order "O-7"
    And the API has received 3 requests
  ```
- **Unhappy path:** rate limiting that outlasts every retry (t21, testing__black-box-integration#one-happy-one-unhappy).
- **How the tests get their times:**
  - The retry sequence is tested with a clock the test controls (t15, time-in-tests#how-tests-get-times).
  - That clock is passed in where the transport is built (time-in-tests#controlled-clock-as-collaborator).
  - The clock is an unexported field, which the black-box test sets through `export_test.go` (t51, intentionally-public#default-unexported).
- **The wait decision** is tested with the attempt, the `Retry-After` and the limits passed in as data (t14, time-in-tests#how-tests-get-times).
- **Shared checks:** `RetryTransport` runs the `transporttest` checks through its own factory (t18, t19, compliance-test-suites#shared-test-function, compliance-test-suites#factory-per-implementation).

### Architecture
| Decision | Source |
|---|---|
| `orders.RetryTransport`, built by `orders.NewRetryTransport(next orders.Transport, opts...)`, wraps a transport the caller passes in | t45 failure-identity#translate-at-entry; t91, t70 |
| The options are `WithMaxRetries`, `WithMaxWait` and `WithRetryObserver(func(attempt int, wait time.Duration))` | t92, the session's pick: one option per setting; owner t27, t80 |
| The defaults are 3 retries and at most 30s per wait. The caller's context always wins | owner, t27 |
| It retries only rate-limited responses | t46, "retries with backoff when it hits rate limits" |
| Writes are retried too | t93, owner t79 |
| It waits the `Retry-After` seconds when the response has them | t47, t25 |
| With no `Retry-After` it waits 1s, then 2s, then 4s | t48, the session's pick: plain doubling, under the cap |
| A `Retry-After` of exactly 30s is waited out. 31s or more gives up at once with the rate-limited error carrying that wait | t94, owner t77 |
| When the context ends during a wait, it returns a rate-limited error that also matches the context's error | t95, owner t78 |
| Waits are durations on Go's monotonic clock | t49, utc-computation#convert-to-utc-on-entry |
| The wrapped transport, the clock and the limits are fixed when it is built | t52, testing__unit#collaborators-received-set-up |
| Choosing the next wait, or giving up, is a pure function | t53, compute-or-coordinate#logic-apart-from-collaborators |
| The three transports share no extracted code | t54, earned-abstraction#evaluate-at-three |
| Epic C is one slice | t98, thin-vertical-slice#one-slice-not-split |

---

## Epic D: Check my own transport against the library

As a developer who writes their own transport, I need to run the library's transport checks against it, so that I know it works with the library. (owner, t81; its own epic, t69, t28)

After D ships, a developer who wrote their own transport can prove it works with the library by running the library's own checks, instead of finding out from a broken production call. (owner, t81)

Out of scope: checks for anything beyond `Do`.

### Verification
- **Happy path:** a caller's own transport passes the checks (owner approved, t82).
- **Unhappy path:** a transport that answers a rate-limited response as a success fails the checks (owner, t82).
- **How the unhappy path is observed:** the test runs `go test` on a fixture package holding the broken transport, then reads the exit status and the output.

### Architecture
| Decision | Source |
|---|---|
| The checks are exported, so callers can run them against their own transports | owner, t28 |
| They live in sub-package `transporttest`, which imports `orders`, and nothing in `orders` imports it. `orderstest` was rejected because it suggests general test helpers | t34 domain-first-packaging#no-sibling-domain-imports; t84 domain-first-packaging#name-for-domain (owner deferred, t76) |
| They run as `transporttest.Run(t, factory)`. The factory receives the checks' stand-in API as an `http.Handler` and returns a transport wired to it | t84; t85, the session's pick: works for network and recorded transports |
| The checks exercise what `Do` promises, and each transport runs them through its own factory | t18, t19, compliance-test-suites#shared-test-function, compliance-test-suites#factory-per-implementation |
| Epic D is one slice | t99, thin-vertical-slice#one-slice-not-split |

---

## Stories

### Walk a large account's orders one page at a time
Epic A. Slice 1, the walking skeleton.

As an outside developer with a large account, I need to walk my orders one cursor page at a time, so that listing all my orders finishes.

Out of scope: `ListOrders`, which the next story covers.

Acceptance:
```gherkin
Scenario: a large account lists every order
  Given account A with 250 orders on the orders API
  And the API returns at most 100 orders per page
  When the developer calls ListPage from an empty cursor, then with each Next, until Next is empty
  Then the developer has received 250 orders
  And each order is received once, in the order the API returned them

Scenario: a page that fails does not look like the end of the list
  Given account A with 250 orders on the orders API
  And the API answers the second page with a server failure
  When the developer calls ListPage from an empty cursor, then with each Next
  Then the second ListPage call returns an error
  And the developer has received 100 orders

Scenario: an account with no orders
  Given account B with no orders on the orders API
  When the developer calls ListPage with an empty cursor
  Then the page holds no orders
  And its Next is empty
```
- Every request `ListPage` sends carries `page_size=100`. Every request after the first also carries the cursor it was given.
- `ListPage`'s doc comment says that an empty cursor starts at the first page and an empty `Next` marks the last page.

Black-box: the large account lists every order; a page that fails.

Notes: This story adds the `gorelease` check to CI (t61).

### Keep ListOrders working for large accounts until v2
Epic A.

As an outside developer who calls `ListOrders` today, I need it to return every order of a large account, so that my code keeps working until I move to `ListPage`.

Acceptance:
```gherkin
Scenario: ListOrders returns every order of a large account
  Given account A with 250 orders on the orders API
  And the API returns at most 100 orders per page
  When the developer calls ListOrders
  Then the developer receives 250 orders
  And each order is received once, in the order the API returned them

Scenario: ListOrders returns nothing when a page fails
  Given account A with 250 orders on the orders API
  And the API answers the second page with a server failure
  When the developer calls ListOrders
  Then the call returns no orders
  And it returns an error

Scenario: a recording made before paging still replays
  Given a RecordedTransport holding a recording of GET /orders answering orders "O-1" and "O-2"
  When the developer calls ListOrders through it
  Then the developer receives orders "O-1" and "O-2"

Scenario: a paged recording wins over the unpaged one
  Given a RecordedTransport holding a recording of GET /orders?page_size=100 answering order "O-3" with an empty next_cursor
  And a recording of GET /orders answering orders "O-1" and "O-2"
  When the developer calls ListOrders through it
  Then the developer receives order "O-3"
```
- `ListOrders`'s doc comment has a `Deprecated: Use ListPage.` paragraph that says the method is removed in v2 in September 2027.
- The README's Deprecations section says `ListOrders` is removed in v2 in September 2027 and points to `ListPage`.
- The changelog entry and the release notes say that `ListOrders` now requests `/orders?page_size=100`. They also say that a caller's own transport that matches full URLs must match the new URL.

Black-box: none.

Constraints: The fallback applies only to requests that carry `cursor` or `page_size`, so every request today's release sends matches exactly as it does today.

Depends on: Walk a large account's orders one page at a time.

Notes: The two recording scenarios run in the importer module (t62), which this story creates.

### Tell a missing order apart in code
Epic B. Slice 1, the walking skeleton.

As an outside developer, I need to check in code that an order was not found, so that my program can treat it as missing.

Acceptance:
```gherkin
Scenario: a missing order is told apart in code
  Given no order "O-404" on the orders API
  When the developer fetches order "O-404"
  Then the error matches ErrNotFound
  And the error's text is "orders: order not found"

Scenario: a server failure is not reported as a missing order
  Given the API answers order "O-500" with a server failure
  When the developer fetches order "O-500"
  Then the error does not match ErrNotFound
  And the error's text is the one today's release gives for that response
```
- The README's Errors section shows `errors.Is(err, orders.ErrNotFound)`.

Black-box: the missing order; the server failure.

### Know I'm rate limited and how long to wait
Epic B.

As an outside developer, I need to check in code that a call was rate limited and read the wait the API asked for, so that my program can wait that long before trying again.

Acceptance:
```gherkin
Scenario Outline: a rate-limited call carries the wait the API asked for
  Given the API answers order "O-7" as rate limited with Retry-After <header>
  When the developer fetches order "O-7"
  Then the error matches ErrRateLimited
  And errors.As gives a RateLimitError whose RetryAfter is <wait>
  And the error's text is "orders: rate limit exceeded"

  Examples:
    | header | wait |
    | "12"   | 12s  |
    | "0"    | 0s   |
    | absent | 0s   |
```
Black-box: none.

Depends on: Tell a missing order apart in code.

### See every field that made a request invalid
Epic B.

As an outside developer, I need every wrong field of a refused request as data, so that I can show my own user what to fix.

Acceptance:
```gherkin
Scenario: several wrong fields are all reported
  Given the API refuses order request R as invalid input, with field "customer_id" "is required" and field "quantity" "must be at least 1"
  When the developer sends R
  Then the error matches ErrInvalidInput
  And errors.As gives an InvalidInputError whose Fields are "customer_id" "is required", then "quantity" "must be at least 1"
  And the error's text is "orders: invalid input"

Scenario: an invalid-input answer that names no field
  Given the API refuses order request R as invalid input with no fields listed
  When the developer sends R
  Then the error matches ErrInvalidInput
  And its Fields are empty
```
Black-box: none.

Depends on: Know I'm rate limited and how long to wait. Both stories change the single place where responses become kinds.

### Tell an unauthorized call apart in code
Epic B.

As an outside developer, I need to check in code that my credentials were refused, so that my program can ask for new ones instead of retrying.

Acceptance:
```gherkin
Scenario: refused credentials are told apart in code
  Given the API refuses the developer's credentials
  When the developer fetches order "O-1"
  Then the error matches ErrUnauthorized
  And the error's text is "orders: unauthorized"
```
Black-box: none.

Depends on: See every field that made a request invalid. Both stories change the single place where responses become kinds.

### Get through rate limiting without writing my own retry loop
Epic C. One slice. The owner kept all nine scenarios in one story, since they cover one retry rule (t103).

As an outside developer, I need a transport that retries with backoff when the API rate-limits me, so that my calls get through without my own retry loop.

Acceptance:
```gherkin
Scenario: a rate-limited call gets through
  Given the API answers the first two requests for order "O-7" as rate limited with Retry-After "2"
  And then answers with order "O-7"
  When the developer fetches order "O-7" through a RetryTransport
  Then the developer receives order "O-7"
  And the API has received 3 requests

Scenario Outline: rate limiting that outlasts every retry
  Given the API answers every request for order "O-7" as rate limited with Retry-After "1"
  When the developer fetches order "O-7" through a RetryTransport built with <setting>
  Then the error matches ErrRateLimited
  And the API has received <requests> requests

  Examples:
    | setting           | requests |
    | no options        | 4        |
    | WithMaxRetries(1) | 2        |

Scenario: a wait at the cap is waited out
  Given the API answers order "O-7" once as rate limited with Retry-After "30"
  And then answers with order "O-7"
  When the developer fetches order "O-7" through a RetryTransport
  Then the developer receives order "O-7"
  And the transport waited 30s

Scenario: a wait over the cap gives up at once
  Given the API answers order "O-7" as rate limited with Retry-After "31"
  When the developer fetches order "O-7" through a RetryTransport
  Then the error's RetryAfter is 31s
  And the API has received 1 request

Scenario: no Retry-After doubles the wait
  Given the API answers every request for order "O-7" as rate limited with no Retry-After
  When the developer fetches order "O-7" through a RetryTransport
  Then the transport waited 1s, then 2s, then 4s
  And the error matches ErrRateLimited

Scenario: the caller's deadline ends a wait
  Given the API answers order "O-7" as rate limited with Retry-After "20"
  And the developer's context ends after 5s
  When the developer fetches order "O-7" through a RetryTransport
  Then the error matches ErrRateLimited
  And the error matches context.DeadlineExceeded
  And the API has received 1 request

Scenario: the observer sees each wait
  Given the API answers the first two requests for order "O-7" as rate limited with Retry-After "2"
  And then answers with order "O-7"
  When the developer fetches order "O-7" through a RetryTransport built WithRetryObserver
  Then the observer was called with attempt 1 and wait 2s
  And then with attempt 2 and wait 2s

Scenario: a rate-limited write is sent again unchanged
  Given the API answers a request creating order "O-9" once as rate limited with Retry-After "1"
  When the developer creates order "O-9" through a RetryTransport
  Then order "O-9" is created
  And the API has received 2 requests with the same body

Scenario: other failures are not retried
  Given no order "O-404" on the orders API
  When the developer fetches order "O-404" through a RetryTransport
  Then the error matches ErrNotFound
  And the API has received 1 request
```
- The README's RetryTransport section states the defaults: 3 retries and a 30s maximum wait.
- The doc comment of `RetryTransport` says it is safe for concurrent use.

Black-box: a rate-limited call gets through; rate limiting that outlasts every retry, the "no options" row.

Constraints: A `RetryTransport` keeps nothing between calls except its settings, so two calls at once never share a wait.

Depends on: Know I'm rate limited and how long to wait; Prove my own transport works with the library.

Notes:
- The request body is sent again through the request's `GetBody`.
- `RetryTransport` adds its factory to the `transporttest` checks.

### Prove my own transport works with the library
Epic D. One slice.

As a developer who writes their own transport, I need to run the library's transport checks against it, so that I know it works with the library.

Acceptance:
```gherkin
Scenario: a caller's own transport passes the library's checks
  Given a transport T written by a caller against orders.Transport
  When the caller runs transporttest.Run against T
  Then every check passes

Scenario: a transport that hides rate limiting fails the checks
  Given a transport T2 that answers a rate-limited response as a success
  When the caller runs transporttest.Run against T2
  Then the checks fail
  And the failure names the rate-limited answer

Scenario Outline: the library's own transports pass
  When transporttest.Run is run against <transport>
  Then every check passes

  Examples:
    | transport         |
    | HTTPTransport     |
    | RecordedTransport |
```
- The package doc of `transporttest` lists each check:
  - A success comes back with its status, headers and body unchanged.
  - Not found comes back as not found.
  - Rate limited comes back as rate limited, with its `Retry-After`.
  - The request reaches the API with its method, full URL and body unchanged.
  - An already-ended context gives an error that matches the context's error.
- The README has a section on checking your own transport.

Black-box: the caller's own transport passes; the transport that hides rate limiting fails.

Constraints: The checks call only `Do`, so every transport written against today's `orders.Transport` can run them.

Notes: The rate-limited check's stand-in API sends a `Retry-After` of "31", so `RetryTransport` gives up at once (t94) and the checks need no clock.

---

## Dependencies

- Walk a large account's orders one page at a time → Keep ListOrders working for large accounts until v2
- Tell a missing order apart in code → Know I'm rate limited and how long to wait → See every field that made a request invalid → Tell an unauthorized call apart in code
- Prove my own transport works with the library depends on nothing.
- Get through rate limiting without writing my own retry loop waits for "Know I'm rate limited and how long to wait" and "Prove my own transport works with the library".

Epics A, B and D can run in parallel. "Walk a large account's orders one page at a time" calls the shared response handling that "Tell a missing order apart in code" changes, but does not change it. The three later Epic B stories run one after another, because each changes the single place where responses become kinds (t89).
