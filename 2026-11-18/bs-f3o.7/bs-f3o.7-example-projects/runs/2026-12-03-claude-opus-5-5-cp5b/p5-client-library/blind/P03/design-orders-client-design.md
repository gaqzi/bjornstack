# Orders client library: design and stories

The public Go module `orders`, which outside developers import to call the
orders REST API, grows in three features without breaking its about 300
known importers:

- **(a)** Large accounts list all their orders, using the API's cursor pagination.
- **(b)** Errors callers can check in code.
- **(c)** A transport that retries rate-limited calls with backoff.

The owner put (a) first because large accounts are failing today (t2).

## How to read the sources

Every decision names who made it. The tN numbers are the session's threads.

- **Owner (tN)**: the owner's answer to thread tN.
- **Rule `<strategy>#<step>`**: a step of the project's strategies settled it.
- **Session's pick, owner deferred (tN)**: the owner was asked and handed it back. The reason is given.
- **Session's pick (tN)**: a builder's choice that changes nothing a caller can do. The owner could correct it by its number.
- **Prompt**: the owner's first message, quoted.

No code was available in this session (t1). Names come from the prompt and
the owner's answers. The existing transport interface is written
`orders.Transport` here. Its one method is
`Do(ctx, *http.Request) (*http.Response, error)`. It returns the raw
response, and an error only when the transport itself fails (t61).

## Architecture (shared by all three features)

### Compatibility and deprecation

| Decision | Decided by |
|---|---|
| Each README-listed error keeps exactly its README text: "order not found", "rate limit exceeded", "invalid request", "unauthorized", "internal server error". Details are added as data, never to the text, because appending text would break callers who compare with `==`. | Rule grow-dont-break#classify-additive-or-subtractive (t35); strings from Owner (t26) |
| `ListOrders(ctx)` keeps its exact signature and is marked `Deprecated:`, naming `AllOrders` as its replacement. | Rule grow-dont-break#deprecate-external-contracts (t41) |
| `ListOrders(ctx)` now fetches page by page inside the call and still returns every order, so existing callers stop timing out without code changes. Its doc comment states two things: the caller's deadline covers the whole walk, and orders created during the walk may appear. | Owner (t63) |
| `ListOrders(ctx)` is removed in the major version next September (2027), not before. | Owner (t7, t42) |
| The removal is announced, with migration steps, in the release notes and the CHANGELOG, the only channels that reach importers. | Rule grow-dont-break#announce-major-break (t43); channels from Owner (t7) |
| A method that every transport must supply would go on a new interface that embeds `orders.Transport`. The library would use it only on transports that implement it. This feature adds no such method (see t74). | Rule grow-dont-break#add-new-alongside-old (t44) |
| The backoff transport adds no method: it implements today's `Do` and resends a request through `http.Request.GetBody`. `Do` already carries everything a retry needs, so callers' own transports and the recorded-response transport stay unchanged. | Session's pick, owner deferred (t74), accepted by Owner |
| The module stays on Go 1.21. | Owner (t60) |
| The recorded-response transport matches on method plus the full URL, query included. When a `ListOrders` first-page request (page parameters, no cursor) has no recording of its own, the transport answers it from the recording of the same method and path without those page parameters. A cursor request never falls back. **Why:** callers' recordings of today's unpaged `ListOrders` request must keep answering it (t7). Today's unpaged answer holds every order ("returns every order at once"), so it carries no next cursor, and the walk stops after that one answer with the same orders as before. Dropping pagination for these callers was ruled out by the owner. | Session's pick, owner deferred (t89) |

### Errors

| Decision | Decided by |
|---|---|
| Only not found, rate limited and invalid input get a kind callers can compare. "unauthorized" and "internal server error" keep their text and get no kind. | Prompt: "They want to tell apart not found, rate limited, and invalid input" (t37); Rule failure-identity#give-failure-identity |
| Callers check a kind with `errors.Is` against `orders.ErrNotFound`, `orders.ErrRateLimited` or `orders.ErrInvalidInput`. | Rule failure-identity#compare-identity-not-text (t38) |
| An invalid request gives one `*orders.InvalidInputError` that lists every field problem as data, as `Problems []orders.FieldProblem{Field, Reason}`. Field and Reason are the API's field name and the API's reason text, in the order the API gave them. | Rule failure-identity#split-by-what-caller-acts-on (t39); content from Owner (t29) |
| A rate-limited answer gives `*orders.RateLimitedError`, which carries `RetryAfter`, the API's `Retry-After` in seconds as a duration. | Owner (t30, t40) |
| A rate-limited answer with no `Retry-After` gives a `RetryAfter` of zero. | Session's pick (t79): zero means none given |
| Status codes become kinds in one unexported function, which the `Client` runs on the response `Do` returns. No transport does it, so the recorded-response transport and callers' own transports get the kinds too. | Rule failure-identity#translate-at-entry (t73) |
| The rule failure-identity#message-for-the-fixer asks for the values to be in the error's text. That would break callers matching the README texts (t35). The values are carried as data until the major version, where the text may grow. | Rule grow-dont-break#deprecate-external-contracts over failure-identity#message-for-the-fixer (t35) |

### Pagination

| Decision | Decided by |
|---|---|
| `Client.AllOrders(ctx, pageSize)` returns a Scanner-style `*orders.Iterator` with `Next() bool`, `Order() Order` and `Err() error`. A `for range` iterator needs Go 1.23. | Owner (t60) keeps Go 1.21 (t72) |
| `AllOrders` asks for the next page only after the caller has taken every order on the current one. | Owner (t3): "a page at a time" (t84) |
| A page size of 0 means the API's default. | Owner (t64, t77) |
| `Client.ListOrdersPage(ctx, orders.PageOptions{Cursor, Size})` returns `orders.Page{Orders, Next}`. Zero values mean the first page and the API's default size. An empty `Next` means the last page. | Session's pick, owner deferred (t76): a struct can gain fields later without breaking callers |
| The cursor is an opaque string the caller passes back unchanged. Callers don't store it to resume later. | Owner (t28, t48) |
| When a page fails, `ListOrders` returns no orders and the error. `AllOrders` ends the walk with the error in `Err()`. | Owner-approved unhappy path (t22, t83) |
| Only orders are listed this way. | Owner (t5) |
| Listing gets no shared abstraction. | Rule earned-abstraction#keep-duplication-under-three (t53) |

### Backoff transport

| Decision | Decided by |
|---|---|
| `orders.NewBackoffTransport(next orders.Transport)` returns `*orders.BackoffTransport` and wraps any transport, including a caller's own. | Owner (t67) |
| It retries only rate-limited answers, and writes as well as reads. The API rejects a rate-limited request before doing anything. Any other answer or failure is passed on after one send. | Owner (t31, t45, t66) |
| It waits the `Retry-After` when one is given. Without one, it waits 1s, 2s, then 4s. | Owner (t65) |
| It retries at most `MaxRetries` times, an exported field that starts at 3. After that, it returns the rate-limited error from the last answer. | Owner (t65, t78) |
| A `Retry-After` over 60 seconds is not waited. The rate-limited error is returned at once. | Owner (t65) |
| A wait ends when the caller's context ends, and the call returns the context's error. | Session's pick (t46): Go's cancellation convention |
| The default HTTP transport never retries on its own. | Owner (t6) |
| Waits are measured on a monotonic clock. No time is turned into a date, so no zone is chosen. | Rule utc-computation#convert-to-utc-on-entry (t50) |
| The transport's clock is a collaborator handed in when it is built. Only the library's own tests reach it, through an unexported hook in `export_test.go`. | Rules time-in-tests#controlled-clock-as-collaborator (t17) and intentionally-public#default-unexported (t47) |

### Structure, data, replay, rollout

| Decision | Decided by |
|---|---|
| The library stays one package, `orders`, not split by domain. | guidance/index.md, domain-first-packaging (skip: "a single-purpose library") (t34); name from Owner (t59) |
| New exports: `ErrNotFound`, `ErrRateLimited`, `ErrInvalidInput`, `InvalidInputError`, `FieldProblem`, `RateLimitedError`, `Page`, `PageOptions`, `Iterator`, `BackoffTransport`, `NewBackoffTransport`, and the methods `Client.ListOrdersPage` and `Client.AllOrders`. Package-level names repeat no word of `orders`. The method names follow the existing `ListOrders`/`GetOrder` family. Everything else stays unexported. | Rules domain-first-packaging#exports-extend-package-name (t75) and intentionally-public#default-unexported |
| Four decisions are pure functions, kept apart from the code that calls the API: whether another page is left, the error kind for a response, the field problems in an invalid-input body, and the delay before a retry. | Rule compute-or-coordinate#logic-apart-from-collaborators (t51) |
| No data in the library is written by more than one part, so no owner needs choosing. | Rule boundary-communication#find-shared-data (t52) |
| The library stores nothing between calls, and the API keeps the orders. The only repeated outside effect is a retried rate-limited request, which the API rejected before doing anything. | Prompt: "call our public REST API for orders" (t49); Owner (t66) |
| No flag: every new call and the backoff transport are opt-in. `ListOrders`' change ships directly in a minor release. Callers roll back by pinning the previous version. | Rule flag-your-changes#decide-what-needs-flag (t54) |
| Each feature ships in its own minor release. | Rule many-more-much-smaller-steps#shared-rollback-fate (t55) |
| Failure signal: every request's `User-Agent` carries `orders-go/<module version>`, read from the Go build info. The API's error rate and timeouts per library version show a release failing. This lands before any feature's first release. | Owner (t69); Session's pick (t80): a constant can drift from the release tag; Rule dont-fly-blind#no-failure-signals (t81) |
| This file holds the feature reasoning. | Rule say-it-once#feature-reasoning-in-design-doc (t56) |
| File name and place: `orders-client-design.md` in the working directory. No repository was present. | Session's pick, owner deferred (t88) |

### Slicing

| Decision | Decided by |
|---|---|
| No slice 0: nothing new to run or deploy. | Rule thin-vertical-slice#needs-slice-zero (t57) |
| Each feature is cut into the parts a caller uses on their own, most wanted first. | Rule thin-vertical-slice#one-slice-not-split (t58) |
| (a): A1 `ListOrders` page by page (slice 1, vertical), then A2 `AllOrders` (vertical), then A3 `ListOrdersPage` (vertical). | Owner (t63) for the order (t82) |
| (b): B1 rate limited (slice 1, vertical), then B2 invalid input (vertical), then B3 not found (vertical). | Owner (t68, t86) |
| (c): one slice, C1. | Rule thin-vertical-slice#one-slice-not-split (t87) |
| (b) and (c) land after (a), one story at a time, because they change the same response path. | references/session.md, Slices (t85) |

### Testing (all features)

| Decision | Decided by |
|---|---|
| Black-box tests call the exported `Client` from the external test package `orders_test`, as callers do. | Rule testing__black-box-integration#enter-through-public-interface (t8) |
| A local HTTP server (`net/http/httptest`) stands in for the orders API. The library, the HTTP transport included, runs for real. | Rule testing__black-box-integration#real-inside-stub-outside (t9) |
| The tests are in Go. The unit tests use the `testing` package under `go test`. | Prompt: "We publish a Go client library" (t10); Session's pick (t11) |
| One happy and one unhappy black-box scenario per feature. | Rule testing#budget-each-layer (t16) |
| These are proven in unit tests, not through the `Client`: the next-page decision, the response-to-kind mapping, reading field problems, and the retry delay with the times passed in. | Rule testing#push-tests-down (t12–t15); time-in-tests#how-tests-get-times (t15) |
| The HTTP, recorded-response and backoff transports pass one shared test suite for `orders.Transport`, each through its own factory. The suite is built in C1. Behaviour specific to one transport, such as the recorded transport's fallback, is tested in that transport's own tests. | Rules compliance-test-suites#two-implementations-one-contract, #factory-per-implementation, #specific-behavior-apart (t18) |
| Provider-side contract tests (the promises importers rely on): the README's error list read and checked against each error's text (built in B1); a recording made with today's recorded-response transport replayed through the new library (built in A1); a transport with only `Do` used unchanged (built in C1). | Owner (t7, t19, t20, t21, t26, t36) |
| Consumer-side contract tests for what the library uses from the API, checked against the API's published OpenAPI spec: the cursor and page-size parameters, the next cursor in a page, the field-problem body, and `Retry-After` on rate-limited answers. Each lands with the story that first reads that part. | Owner (t32); Rule testing__contract#identify-what-you-use, #validate-against-artifact |

---

## Story S0: tell the API which library version sent each request

No epic. It lands before any feature's first release (t81).

Title: Tell the API which library version sent each request

As a maintainer of the orders library, I need every request to carry the library's version, so that I can see a release failing in callers' hands.

Out of scope: building the API's per-version dashboards; letting callers change the version token.

Acceptance:

```gherkin
Scenario: a request carries the library's module version
  Given a caller's program built with the library at module version v1.8.0
  When the caller gets order "order-42"
  Then the API receives the User-Agent "orders-go/v1.8.0"

Scenario: a build with no module version says so
  Given a program built from the library's source, with no module version
  When the caller gets order "order-42"
  Then the API receives the User-Agent "orders-go/(devel)"
```

Black-box: the build with no module version, because test binaries carry no module version. The v1.8.0 case is proven where the version is passed in.

Constraints:
- The version is read from the Go build info, not from a constant edited each release.

Notes:
- The header is set on the request before `Do`, so callers' own transports pass it on.
- Verification: the local HTTP server records the `User-Agent` it receives; one run.

---

## Epic A: large accounts list all their orders

As a developer whose account holds many orders, I need to list orders a page at a time, so that I get all my orders without a timeout.

**Exit test (Owner, t7):** a large account can list all its orders without a timeout.

Out of scope:
- No change to the REST API itself. The library uses the pagination the API already offers (Owner, t6).
- No new list filters or sort orders beyond what the API's cursor already carries (Owner, t6).
- Lists other than orders (Owner, t5).
- Resuming a walk from a stored cursor (Owner, t28).
- Removing `ListOrders`, which waits for the major version next September (Owner, t42).

### Verification

- **Entry point:** the exported `Client` methods `ListOrders`, `AllOrders` and `ListOrdersPage`, called from `orders_test` (t8).
- **Stubbed:** the orders API, as a local HTTP server that serves the account's orders 100 per page with a next cursor (t9).
- **Observed:** the orders and error the caller receives, and the page requests the server received.
- **Terms:** "the paged listing" is `AllOrders`. A "page request" is one request the library sends for one page.
- **What the caller does next:** with each order, processes it in their own code and needs nothing more (t27). With each cursor, passes it straight back in the same run (t28).
- **Unit-tested:** the next-page decision (t14).
- **Contract:** the consumer-side tests for the cursor and page-size parameters against the OpenAPI spec (t32). The replay of a recording of today's `ListOrders` (t20), built in A1.
- **Runs:** each test passes in one run; nothing here depends on timing.

```gherkin
Scenario: a large account lists all its orders
  Given an account with 250 orders, which the API serves 100 per page
  When the caller lists all the account's orders through the paged listing
  Then the caller has received 250 orders
  And each order is received once, in the order the API served them

Scenario: a failure on a later page is reported, not a shorter list
  Given an account with 250 orders, which the API serves 100 per page
  And the API answers the request for the second page with internal server error
  When the caller lists all the account's orders through the paged listing
  Then the caller has received 100 orders
  And the listing ends with the error "internal server error"
```

Black-box: both scenarios. A2 makes them pass; A1 is the first step.

### Story A1: get every order of a large account from ListOrders without a timeout

Slice 1, the walking skeleton.

As a developer whose code calls `ListOrders`, I need it to return every order of a large account, so that my code stops timing out without changes.

Out of scope: the deprecation notice, which comes with A2 and its replacement; a page size for `ListOrders`, which always uses the API's default.

Acceptance:

```gherkin
Scenario Outline: ListOrders fetches the account's orders page by page
  Given an account with <orders> orders, which the API serves 100 per page
  When the caller calls ListOrders
  Then the caller receives <orders> orders
  And each order is received once, in the order the API served them
  And the API has received <requests> page requests

  Examples:
    | orders | requests |
    | 0      | 1        |
    | 100    | 1        |
    | 101    | 2        |
    | 250    | 3        |

Scenario: a failed page returns no orders
  Given an account with 250 orders, which the API serves 100 per page
  And the API answers the request for the second page with internal server error
  When the caller calls ListOrders
  Then ListOrders returns no orders
  And the error's text is "internal server error"

Scenario: a recording of today's ListOrders request still answers it
  Given a recorded-response transport holding a recording of today's unpaged ListOrders request, answered with 3 orders
  When the caller calls ListOrders through that transport
  Then the caller receives the 3 recorded orders

Scenario: a recording of the first-page request wins over the unpaged one
  Given a recorded-response transport holding a recording of today's unpaged ListOrders request, answered with 3 orders
  And a recording of ListOrders' first-page request, answered with 2 orders and no next cursor
  When the caller calls ListOrders through that transport
  Then the caller receives the 2 orders of the first-page recording
```

- `ListOrders`' doc comment says the caller's context deadline covers the whole walk across pages.
- `ListOrders`' doc comment says orders created during the walk may appear, where one request used to be a single snapshot.

Black-box: the 250-order row and the failed page. The two recording scenarios are the replay contract test (t20).

Constraints:
- `ListOrders(ctx)` keeps its exact signature.
- The recorded-response transport falls back to the unpaged recording only for a first-page `ListOrders` request with no cursor; a cursor request never falls back.

Depends on: S0 (release order only, t81).

Notes:
- The page walk is one unexported function that A2 and A3 reuse; the next-page decision inside it is a pure function (t51).

### Story A2: go through all my orders one page at a time with AllOrders

As a developer whose account holds many orders, I need to go through my orders while only one page is held, so that my program handles orders before the whole account is fetched.

Out of scope: resuming from a stored cursor (t28); `for range` iteration (t72).

Acceptance: the epic's two scenarios, and:

```gherkin
Scenario: the next page is fetched only when the caller needs it
  Given an account with 250 orders, which the API serves 100 per page
  When the caller takes the first order from AllOrders
  Then the API has received 1 page request

Scenario: an account with no orders
  Given an account with no orders
  When the caller walks AllOrders to its end
  Then the caller has received no orders
  And the walk ends with no error

Scenario: a page size the caller sets is asked of the API
  Given an account with 250 orders
  When the caller walks AllOrders to its end with page size 50
  Then the API has received 5 page requests
  And each page request asked for 50 orders

Scenario: the caller's context ends mid-walk
  Given an account with 250 orders, which the API serves 100 per page
  When the caller's context ends after the caller has taken 100 orders
  Then the walk ends with the context's error
  And the API has received 1 page request
```

- `ListOrders`' doc comment has a paragraph starting "Deprecated: use AllOrders." that says `ListOrders` is removed in the next major version, planned for September 2027.
- The CHANGELOG entry for this release announces `ListOrders`' removal in September 2027, with the steps to move to `AllOrders`.
- The release notes for this release carry the same announcement and steps.

Black-box: none beyond the epic's pair.

Depends on: A1.

### Story A3: fetch one page of orders and the cursor to the next

As a developer calling the orders API, I need one page of orders with the cursor to the next, so that my code decides when to fetch the next page.

Out of scope: storing a cursor across runs (t28).

Acceptance:

```gherkin
Background:
  Given an account with 250 orders, which the API serves 100 per page
  And the API's cursor after the first page is "c2"
  And the API's cursor after the second page is "c3"

Scenario: the first page comes with the cursor to the second
  When the caller asks ListOrdersPage for a page with no cursor
  Then the page holds the account's first 100 orders
  And the page's next cursor is "c2"

Scenario: the last page has no next cursor
  When the caller asks ListOrdersPage for the page at cursor "c3"
  Then the page holds the account's last 50 orders
  And the page's next cursor is empty

Scenario: a page size the caller sets is asked of the API
  When the caller asks ListOrdersPage for a page with no cursor and size 50
  Then the API has received 1 page request, asking for 50 orders
  And the page holds the account's first 50 orders
```

Black-box: none.

Depends on: A1. A2 and A3 may run in parallel: each adds its own exported method, and neither changes A1's page walk.

---

## Epic B: errors callers can check in code

As a developer calling the orders API, I need errors I can check in code, so that my program reacts to each kind of failure without matching message text.

**Exit test (Owner, t7):** a caller can tell not found, rate limited and invalid input apart in code, and can see every bad field, while the error strings listed in the README still match.

Out of scope:
- Kinds for "unauthorized" and "internal server error" (t37).
- Retrying in the default HTTP transport. Retrying happens only when a caller opts into the backoff transport from (c) (Owner, t6).
- Details in the error's text (t35).

### Verification

- **Entry point:** the exported `Client` calls, from `orders_test` (t8). The calls are `GetOrder(ctx, id)`, `CreateOrder(ctx, order)`, `UpdateOrder(ctx, id, changes)`, `CancelOrder(ctx, id)`, `ListOrders`, `AllOrders` and `ListOrdersPage` (t25).
- **Stubbed:** the orders API, as a local HTTP server answering with the status, headers and body each scenario names (t9).
- **Observed:** the error the caller receives: its kind under `errors.Is`, its data under `errors.As`, and its text.
- **What the caller does next:** with the kind, branches on it. With each field problem, shows the field and the reason to their own user (t29). With the rate-limited error, waits the carried time, then tries again (t30).
- **Unit-tested:** the response-to-kind mapping (t12) and reading field problems (t13).
- **Contract:** the README-list test (t19, t36), built in B1; the consumer-side tests for the field-problem body and `Retry-After` against the OpenAPI spec (t32).
- **Runs:** one run each.

```gherkin
Scenario: a refused order names every bad field
  Given an order with quantity 0 and currency "XX"
  And the API refuses that order with reason "must be at least 1" on field "quantity"
  And the API refuses that order with reason "unknown currency" on field "currency"
  When the caller creates the order
  Then the error is the invalid-input kind
  And the error carries field "quantity" with reason "must be at least 1"
  And the error carries field "currency" with reason "unknown currency"
  And the error's text is "invalid request"

Scenario: a server failure is none of the three kinds
  Given the API answers the request for order "order-42" with internal server error
  When the caller gets order "order-42"
  Then the error's text is "internal server error"
  And errors.Is matches none of ErrNotFound, ErrRateLimited and ErrInvalidInput
```

Black-box: both scenarios. B2 makes the first pass, and B1 the second.

### Story B1: tell a rate-limited call apart in code and see how long to wait

Slice 1 of (b).

As a developer calling the orders API, I need rate limiting reported as its own kind with the API's wait, so that my program waits and then tries again.

Out of scope: waiting or retrying for the caller, which is C1.

Acceptance:

```gherkin
Scenario: a rate-limited answer carries the API's wait
  Given the API answers the request for order "order-42" with rate limited and a Retry-After of 30 seconds
  When the caller gets order "order-42"
  Then the error is the rate-limited kind
  And the error carries a wait of 30 seconds
  And the error's text is "rate limit exceeded"

Scenario: a rate-limited answer with no Retry-After
  Given the API answers the request for order "order-42" with rate limited and no Retry-After
  When the caller gets order "order-42"
  Then the error is the rate-limited kind
  And the error carries a wait of 0 seconds

Scenario Outline: every call reports rate limiting as that kind
  Given the API answers every request with rate limited and a Retry-After of 30 seconds
  When the caller <call>
  Then the error is the rate-limited kind

  Examples:
    | call                                   |
    | gets order "order-42"                  |
    | creates an order                       |
    | updates order "order-42"               |
    | cancels order "order-42"               |
    | calls ListOrders                       |
    | walks AllOrders                        |
    | asks ListOrdersPage for the first page |

Scenario Outline: answers outside the three kinds keep their text
  Given the API answers the request for order "order-42" with <answer>
  When the caller gets order "order-42"
  Then the error's text is "<text>"
  And errors.Is matches none of ErrNotFound, ErrRateLimited and ErrInvalidInput

  Examples:
    | answer                | text                  |
    | unauthorized          | unauthorized          |
    | internal server error | internal server error |
```

Black-box: the 30-second wait.

Depends on: A3 (same response path, t85).

Notes:
- The mapping from status, headers and body to an error is one unexported function, which the `Client` runs on what `Do` returns (t73). B2 and B3 add to it.

### Story B2: see every bad field of a refused request

As a developer calling the orders API, I need every refused field with the API's reason, so that I can show my own user what to fix.

Out of scope: checking fields in the library before sending; the API decides what is invalid.

Acceptance: the epic's first scenario, and:

```gherkin
Scenario: a refusal with no field list
  Given the API refuses the update of order "order-42" with no field problems
  When the caller updates order "order-42"
  Then the error is the invalid-input kind
  And the error carries no field problems
  And the error's text is "invalid request"
```

- The field problems keep the order the API gave them in. This is proven where the response body is read.

Black-box: none beyond the epic's pair.

Depends on: B1.

### Story B3: tell a missing order apart in code

As a developer calling the orders API, I need a missing order reported as its own kind, so that my program handles it without matching text.

Acceptance:

```gherkin
Scenario Outline: an unknown order is the not-found kind
  Given the account has no order "order-42"
  When the caller <call> "order-42"
  Then the error is the not-found kind
  And the error's text is "order not found"

  Examples:
    | call           |
    | gets order     |
    | updates order  |
    | cancels order  |
```

Black-box: none.

Depends on: B2.

---

## Epic C: a transport that retries rate-limited calls

As a developer whose calls hit rate limits, I need a transport that retries with backoff, so that my calls go through without my own retry loop.

**Exit test (Owner, t7):** a caller can choose a transport that retries rate-limited calls with backoff, and their existing transports and recorded-response tests keep working unchanged.

Out of scope:
- Retries in the default HTTP transport (Owner, t6).
- Retrying failures other than rate limiting (Owner, t31).
- A new method on `orders.Transport` (t74).

### Verification

- **Entry point:** the exported `Client` built on `orders.NewBackoffTransport(next)`, from `orders_test` (t8).
- **Stubbed:** the orders API, as a local HTTP server answering each request in the order the scenario names (t9).
- **Observed:** what the caller receives, and when the server received each request.
- **Time:** the black-box tests run on a clock the test controls and moves forward. It is handed to the backoff transport through an unexported hook in `export_test.go` (time-in-tests#how-tests-get-times, case 3; #controlled-clock-as-collaborator; t17, t47). The retry delay is unit-tested with the times passed in as data (t15).
- **What the caller does next:** with the final rate-limited error, waits the carried time and then tries again (t30).
- **Compliance:** the shared `orders.Transport` suite that the HTTP, recorded-response and backoff transports pass (t18). A transport with only `Do` is used unchanged under the backoff transport (t21). Both are built in C1.
- **Runs:** one run each. The clock is controlled, so no test waits in real time.

```gherkin
Scenario: a rate-limited call goes through after a wait
  Given a client built on the backoff transport
  And the API answers the first orders request with rate limited and the next with one page of orders
  When the caller lists the orders
  Then the caller receives that page of orders
  And the API received the request twice

Scenario: a write that fails other than by rate limiting is sent once
  Given a client built on the backoff transport
  And the API answers the create-order request with internal server error
  When the caller creates an order
  Then the API has received the create-order request once
  And the error's text is "internal server error"
```

Black-box: both.

### Story C1: let my calls wait out a rate limit and go through

Slice 1, and the only slice, of (c).

As a developer whose calls hit rate limits, I need a transport that waits and retries when the API answers rate limited, so that my calls go through without my own retry loop.

Out of scope: retrying any answer other than rate limited; a retry budget shared across calls.

Acceptance: the epic's two scenarios, and:

```gherkin
Scenario: the API's wait is waited before the retry
  Given a client built on the backoff transport
  And the API answers the first orders request with rate limited and a Retry-After of 2 seconds
  And the API answers the next orders request with one page of orders
  When the caller lists the orders
  Then the caller receives that page of orders
  And the API received the second request 2 seconds after the first

Scenario Outline: retries follow the schedule until they run out
  Given a client built on the backoff transport with MaxRetries <max>
  And the API answers every orders request with rate limited and no Retry-After
  When the caller lists the orders
  Then the API has received requests at <seconds> seconds after the first
  And the caller receives the rate-limited error

  Examples:
    | max | seconds    |
    | 3   | 0, 1, 3, 7 |
    | 1   | 0, 1       |
    | 0   | 0          |

Scenario Outline: a Retry-After over 60 seconds is not waited
  Given a client built on the backoff transport
  And the API answers the first orders request with rate limited and a Retry-After of <wait> seconds
  And the API answers the next orders request with one page of orders
  When the caller lists the orders
  Then the API has received <requests> orders requests
  And the caller receives <result>

  Examples:
    | wait | requests | result                                         |
    | 60   | 2        | that page of orders                            |
    | 61   | 1        | the rate-limited error with a wait of 61 seconds |

Scenario: a rate-limited write is retried
  Given a client built on the backoff transport
  And the API answers the first create-order request with rate limited and a Retry-After of 1 second
  And the API answers the next create-order request with order "order-7" created
  When the caller creates an order
  Then the caller receives order "order-7"
  And the API has received 2 create-order requests, each with the same body

Scenario: the caller's context ends during a wait
  Given a client built on the backoff transport
  And the API answers the first orders request with rate limited and a Retry-After of 30 seconds
  When the caller lists the orders with a context that ends 10 seconds later
  Then the caller receives the context's error
  And the API has received 1 orders request

Scenario: a caller's own transport gets the retries
  Given a client built on the backoff transport over the caller's own transport, which has only Do
  And the API answers the first orders request with rate limited and a Retry-After of 1 second
  And the API answers the next orders request with one page of orders
  When the caller lists the orders
  Then the caller receives that page of orders
  And the caller's own transport sent 2 requests
```

- `NewBackoffTransport`'s doc comment states that only rate-limited answers are retried, the 1s, 2s, 4s schedule, the use of `Retry-After`, the 60-second cap and that `MaxRetries` starts at 3.

Black-box: none beyond the epic's pair.

Constraints:
- The backoff transport reads the time only through its clock collaborator, and no exported name sets that clock.
- The backoff transport keeps no state between calls, so one transport serves concurrent calls.

Depends on: B1, which supplies the rate-limited error with its wait.

Notes:
- The story has seven scenarios, two over the usual five. They show one rule, "retry only a rate-limited answer, on this schedule, within this cap", from its edges, so it stays one story.
- The delay before each retry is a pure function of the attempt and the `Retry-After` (t51).

---

## Dependencies and order

```
S0  ── lands before the first feature release (t81)
A1 ─┬─ A2
    └─ A3        (A2 and A3 may run in parallel)
A3 ── B1 ── B2 ── B3
      B1 ── C1   (C1 needs only B1; per t85 it lands one story at a time,
                  after B3 in this plan)
```

Serial order: S0, A1, A2 and A3 (in parallel), B1, B2, B3, C1. Each feature
ships in its own minor release (t55).

Shared resources that parallel stories could collide on: A2 and A3 each add
their own exported method and file, and neither edits A1's page walk. The
`ListOrders` doc comment belongs to A1 (caveats) and A2 (deprecation),
which run in that order.

## Open decisions for the user

None. Every item was answered by the owner, settled by a rule, or handed
back and picked with its reason.
