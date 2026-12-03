# Orders client library: paging, checkable errors, retries

Three epics for the public Go module whose root package is `orders`.
Shared design first, then each epic with its verification, then the
stories, then the dependency summary.

Every design choice names who decided it: a strategy step
(`<strategy>#<id>`), the owner's answer (`owner, t<n>`), the owner's
first prompt (quoted), or the session's pick. "Owner deferred" marks
an item the owner handed back, which was then settled as shown.

What is true when all three ship (owner, t5): large accounts can list
all their orders without timing out, and callers can check errors in
code, all without breaking any of the roughly 300 importers, who are
reached only through release notes and the changelog.

Rule on every story (owner, t2): the people who use the library today
keep trusting it. No shipped name, behaviour or error text changes,
and nothing is removed before the major version next September.

---

## Architecture (shared by all three epics)

### Capabilities, packages and exports

| Decision | Decided by |
|---|---|
| The library owns two capabilities: orders and transport. | domain-first-packaging#identify-domains (t33) |
| The first capability is named "orders". | Prompt's noun, and the README's `orders:` prefix (t34) |
| The second capability is named "transport". | Prompt's noun (t35) |
| The client, the transport interface and the HTTP transport are in the root package `orders`. The recorded transport is in subpackage `recorded`. The client is a struct. The `go` directive is 1.21. | Owner, t64, t88 |
| New listing and error names go in the root package. | Owner's layout, t64 (t77) |
| The retrying transport gets its own subpackage, as `recorded` has. | Owner's layout, t64 (t78) |
| The subpackage is named `retry`. | Session's pick, owner deferred: it names what the package is responsible for, per domain-first-packaging#name-for-domain (t93) |
| `retry.Transport` is built by `retry.New` around any `orders.Transport`. | domain-first-packaging#exports-extend-package-name (t94) |
| The options are `retry.MaxRetries`, `retry.MaxWait` and `retry.WithClock`. | Session's pick: they read clearly where they're called (t95) |
| `retry.Clock` has one method, `After(time.Duration) <-chan time.Time`. | Session's pick: waiting is all it needs (t96) |
| Listing all orders is `(*Client).ScanOrders`, which returns `*orders.Scanner` with Next, the current order, Err and Cursor. `orders.StartAt(cursor)` resumes. Not `orders.OrderScanner`, which repeats the package name. | domain-first-packaging#exports-extend-package-name (t97) |
| The scanner shape follows bufio.Scanner and sql.Rows. | Session's pick, owner deferred (t80) |
| The `go` directive stays at 1.21, and nothing uses range-over-func iterators. | grow-dont-break#classify-additive-or-subtractive: a newer toolchain is something existing callers would have to supply (t79) |
| New names start unexported. Only what callers call is exported. | intentionally-public#default-unexported (t59) |
| The shared transport suite is not exported. | intentionally-public#promote-on-concrete-need: no caller asked (t49) |
| The feature's reasoning is kept in this file. | say-it-once#feature-reasoning-in-design-doc (t60) |

### Errors (the shared error contract)

| Decision | Decided by |
|---|---|
| Not found, rate limited, invalid input and expired cursor each get an identity the caller can compare. | failure-identity#give-failure-identity, with what callers do from owner, t3 and t72 (t36, t85) |
| Unauthorized and server error stay plain errors with no identity. | failure-identity#give-failure-identity: no caller handles them differently (t37) |
| The identities are `orders.ErrNotFound`, `orders.ErrRateLimited`, `orders.ErrInvalidRequest` and `orders.ErrCursorExpired`, which callers check with `errors.Is`. | failure-identity#compare-identity-not-text (t98) |
| Values come through `errors.As`: `*orders.InvalidRequestError` carries `Fields []orders.FieldError`, each with a `Path` and a `Message`, and `*orders.RateLimitError` carries `RetryAfter`. | failure-identity#compare-identity-not-text (t86, t99) |
| Invalid input is one error that carries every wrong field. | failure-identity#split-by-what-caller-acts-on (t39) |
| Each error's text stays exactly its README string: `orders: order not found` (404), `orders: rate limit exceeded` (429), `orders: invalid request` (400 and 422), `orders: unauthorized` (401), `orders: server error` (5xx). | Owner, t22, t40, t89 |
| The text of the new expired-cursor error is `orders: cursor expired`. It applies to a 410 whose body has error `"cursor_expired"`. | Owner, t90 (t101) |
| A 400 or 422 is invalid input even when its body names no fields. | Session's pick: the status alone decides the identity (t100) |
| The HTTP status is turned into an identity where the client reads the transport's response. Transports return responses and never make these errors. | failure-identity#translate-at-entry (t41) |
| The body of an invalid-input answer is shaped as the API's OpenAPI spec says. | Owner, t20, t23 |

The owner's choice to keep each text exactly as shipped departs from
failure-identity#message-for-the-fixer: the texts carry no values,
and the values come only as data on the error.

### Listing and ListOrders

| Decision | Decided by |
|---|---|
| ListOrders keeps sending the same single request and returning the same result. | Prompt: "callers' existing tests with the recorded-response transport keep passing" (t42) |
| ListOrders is marked deprecated, and its doc names ScanOrders as the replacement. | grow-dont-break#deprecate-external-contracts (t43) |
| ListOrders is removed only in next September's major version. | Owner, t2 (t44) |
| The deprecation and the removal date are announced in the release notes and changelog. | grow-dont-break#announce-major-break, with the channels from owner, t5 (t45) |
| Listing takes an optional starting cursor, so a saved cursor resumes. | Owner, t69 (t81) |
| A cursor marks a page. A resumed scan repeats the orders of the page that was underway, and callers tolerate repeats within that page. | Owner, t69 |
| Each page carries an opaque next cursor, which is absent on the last page. The default page size is 50. The order is creation time, then id. A cursor expires 24 hours after it is issued. | Owner, t68 |
| Page size stays at the API's default and is not exposed. | Owner, t92 |

### Transports and retrying

| Decision | Decided by |
|---|---|
| The retrying transport wraps whatever transport is passed to its constructor. | Session's pick, owner deferred: callers keep today's transport, the owner's product goal in t66 (t82) |
| No method is added to the transport interface (`Do(ctx, *Request) (*Response, error)`). The earlier call t46 is withdrawn. | Session's pick, owner deferred: a wrapper only calls `Do` again (t83) |
| A test type that implements exactly today's transport methods must still be accepted by the client and by `retry.New`. | Owner, t24 (t29) |
| The three transports share no extracted base. | earned-abstraction#evaluate-at-three (t48) |
| Only rate-limited answers are retried. | Prompt: "retries with backoff when it hits rate limits" (t47) |
| Every method is retried, because the API refuses a 429 before any processing. | Owner, t73 |
| Default policy: up to 3 retries; the first wait 1s, doubling each time, with full jitter and no wait over 30s; Retry-After (in seconds) overrides the computed wait when it is longer; `MaxRetries` and `MaxWait` change the count and the cap. | Owner, t74, t75 |
| If Retry-After is longer than the cap, the transport stops retrying and returns the 429 at once, so the caller gets the rate-limited error carrying that Retry-After. | Owner, t105 |
| When retries run out, the transport returns the last 429 response, and the client turns it into the rate-limited error. | failure-identity#translate-at-entry (t102) |
| If the context is cancelled during a wait, the call ends at once with the context's error. | Session's pick: the usual Go context behaviour (t103) |
| The request body is read once, and each attempt sends a fresh copy. | Session's pick, owner deferred, part of t83 |

### Computation, coordination and data

| Decision | Decided by |
|---|---|
| Turning status and body into an error, parsing field errors, deciding whether a next page exists, and working out each backoff delay are pure functions. | compute-or-coordinate#logic-apart-from-collaborators (t50) |
| The random part of each jittered wait is passed into the delay computation. | compute-or-coordinate#logic-apart-from-collaborators (t104) |
| Walking the pages and running the retrying transport are coordinators that receive their transport and clock through constructors. | testing__unit#collaborators-received-set-up (t51) |
| No data is written by more than one part. | boundary-communication#find-shared-data (t52) |

### Replay, acknowledgement and losses

| Decision | Decided by |
|---|---|
| Listing only reads from the API. Nothing there marks an order as handled. The caller's saved cursor is the only mark of progress, and the caller keeps it. | Owner, t70 |
| The library keeps no copy of orders and stores nothing between calls. | Session's pick, owner deferred: orders stay findable by id in the API, the owner's words in t71 (t84) |
| Loss (a): an order deleted between pages or before a resume is not listed. | Accepted by owner, t72 |
| Loss (b): the API never removes orders on its own. A resume with an expired cursor fails with an error, and the caller restarts from the beginning. | Owner, t72 |
| Loss (c): an order that is gone by the time its page is fetched is not delivered. | Accepted by owner, t72 |

### Time

| Decision | Decided by |
|---|---|
| Any instant the library reads is converted to UTC on entry. | utc-computation#utc-unless-one-zone-matters (t53) |
| Waits between retries are measured on a monotonic clock. | utc-computation#convert-to-utc-on-entry (t54) |
| Each backoff delay is a computation tested with the times passed in. | time-in-tests#how-tests-get-times (t17) |
| Black-box retry tests build the retrying transport with a clock the test controls, passed through the exported `retry.WithClock`. | time-in-tests#controlled-clock-as-collaborator, and the export from public-api-surface-testing#unreachable-behavior-is-signal (t30) |
| Cursor expiry is decided by the API. The library makes no time decision about it. | Owner, t68 |

### Release and rollback

| Decision | Decided by |
|---|---|
| Nothing is behind a flag. Every addition is opt-in. | flag-your-changes#decide-what-needs-flag (t55) |
| Each epic ships in its own release. | many-more-much-smaller-steps#shared-rollback-fate (t56) |
| Structural and behavioural changes go in separate commits. | many-more-much-smaller-steps#mixed-structural-behavioral (t57) |
| Signals before release: CI runs the black-box, compliance, contract, API-compatibility and README-string checks, and any failure blocks the release. | dont-fly-blind#no-failure-signals (t58) |
| A release is blocked if the module's exported API differs from the last release's, or if any README error text changes. | testing__contract#failing-contract-blocks-change, owner deferred, t21 (t28) |

### Slicing

| Decision | Decided by |
|---|---|
| There is no slice 0: no new runtime or release path. | thin-vertical-slice#needs-slice-zero (t61) |
| Three epics, with A first. | Owner, t2 |
| Epic A is cut into scanning all orders (vertical, slice 1), resuming from a saved cursor (vertical), and deprecating ListOrders (vertical). | thin-vertical-slice#one-slice-not-split (t87) |
| Epic B is cut into not found (vertical, slice 1), rate limited (vertical) and invalid input (vertical). | thin-vertical-slice#one-slice-not-split, with slice 1 from owner, t27 (t62) |
| Epic C stays one slice. | thin-vertical-slice#one-slice-not-split (t63) |

### Testing (all epics)

| Decision | Decided by |
|---|---|
| The tests that drive the entry point are written in Go. | Prompt: "We publish a Go client library" (t6) |
| The entry point is the exported `orders` package and the `retry` subpackage, called the way an importer calls them. | testing__black-box-integration#enter-through-public-interface (t7) |
| The orders REST API is stubbed, and the library's own transports run for real. | testing__black-box-integration#real-inside-stub-outside (t8) |
| The stub is a local HTTP server started by each test. | Session's pick: standard library, no dependencies (t9) |
| A test checks what the exported calls return and which requests the stub received. | testing__black-box-integration#enter-through-public-interface (t10) |
| Each epic gets one happy and one unhappy black-box scenario. | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy (t11) |
| Cursor following, error translation, field parsing and backoff delays are proven in unit tests. | testing#push-tests-down, testing#layer-by-what-you-verify (t12) |
| Unit tests use Go's `testing` package with table tests. | Session's pick: the module's own toolchain (t13) |
| Tests sit outside the package and use only exported names. | public-api-surface-testing#tests-outside-package (t14) |
| The HTTP, recorded and retrying transports pass one shared transport suite, written as a shared test function beside the interface with one factory per transport. | compliance-test-suites#two-implementations-one-contract, compliance-test-suites#shared-test-function (t15, t16) |
| Consumer contract tests cover only the endpoints and fields the library uses, and are checked against the API's OpenAPI spec. The API belongs to a separate team on its own pipeline. | testing__contract#identify-what-you-use, testing__contract#validate-against-artifact, owner t20 (t31, t32) |

---

## Epic A: List all orders of a large account

As an outside developer whose account has many orders, I need to list
orders a page at a time, so that I can read all of them without the
call timing out.

Out of scope (owner, t92):
- Choosing a page size. The API's default of 50 is used.
- A separate call that returns one page at a time. It can come later if callers ask.
- List calls other than orders. None exist (t67).

### Verification

- Entry point: `(*orders.Client).ScanOrders`, called from a test outside the package.
- Observed: the orders the scanner yields, its Err, and the requests the stub API received.
- Stubbed: the orders REST API, as a local HTTP server in each test. The HTTP transport runs for real.
- What the caller does with each order next (owner, t26): they process it as it arrives, sometimes stop early, and save their place so they can resume in a later run after a crash.
- Unit tests: deciding whether a next page exists, and building each page request.
- API-compatibility check: from this epic's first release on, CI compares the exported API with the last release's (t28).

```gherkin
Scenario: a caller lists every order of an account whose orders span three pages
  Given account "acme" with 120 orders
  And the API returns the orders of "acme" 50 to a page
  When the caller scans the orders of "acme"
  Then the caller receives the 120 orders, each once, ordered by creation time and then id

Scenario: a page that fails partway through ends the listing with an error
  Given account "acme" with 120 orders
  And the API returns the orders of "acme" 50 to a page
  And the API answers the request for the second page with a server error
  When the caller scans the orders of "acme"
  Then the caller receives the first 50 orders
  And the scan ends with the error "orders: server error"
```

The happy path was approved in t27. Its values changed from 250
orders in pages of 100 to 120 orders in pages of 50, to match the
API's default page size (t68, t92).

---

## Epic B: Check errors in code

As an outside developer calling the orders API, I need errors I can
check in code, so that my program handles each failure without
matching text.

Out of scope (owner, t92):
- Identities for unauthorized and server error (t37).
- Rewording any error text that has already shipped.

### Verification

- Entry point: the client's existing calls, from a test outside the package.
- Observed: the error each call returns, its `errors.Is` and `errors.As` results, and its text.
- Stubbed: the orders REST API, as a local HTTP server in each test.
- What the caller does with each error next (owner, t3): retries when rate limited, shows the field messages when input is invalid, and handles the missing order when it's not found.
- Unit tests: turning each status and body into an error, and parsing field errors.
- README-string check: CI fails if any of the five README texts changes (t28). Story B1 builds it.

```gherkin
Scenario: a caller tells a missing order apart in code
  Given the API has no order "ord-404"
  When the caller gets order "ord-404"
  Then the caller's check for not found matches the error

Scenario: the text callers already match stays as shipped
  Given the API has no order "ord-404"
  When the caller gets order "ord-404"
  Then the error's text is "orders: order not found"
```

---

## Epic C: Retry rate-limited calls

As an outside developer whose calls hit the rate limit, I need my
calls retried after a wait, so that they succeed without retry code
of my own.

Out of scope (owner, t92):
- Retrying anything other than rate-limited answers (t47).
- The recorded transport replaying different answers to the same request, such as a 429 and then a 200.
- Exporting the shared transport suite (t49).

### Verification

- Entry point: `retry.New`, wrapped around a transport, passed to the client, and driven through the client's calls.
- Observed: what the call returns, the requests the stub API received, and the waits on the clock the test controls.
- Stubbed: the orders REST API, as a local HTTP server in each test.
- Time: black-box tests pass a clock they control through `retry.WithClock` (t30). Each backoff delay, the jitter included, is proven in unit tests with times and the random part passed in (t17, t104).
- Compliance: the HTTP, recorded and retrying transports pass one shared transport suite, with a factory each (t15, t16). This epic builds the suite.
- Interface guard: a test type that implements only today's `Do`, written against the last release, compiles and is accepted (t29).

```gherkin
Scenario: a rate-limited call succeeds after the transport waits and retries
  Given a client built with the retrying transport
  And the API answers the first request for order "ord-1" with rate limited and Retry-After 1
  And the API answers the second request for order "ord-1" with rate limited and Retry-After 2
  When the caller gets order "ord-1"
  Then the caller receives order "ord-1"
  And the transport waited 1s and then 2s before it

Scenario: retries run out and the caller gets the rate-limited error
  Given a client built with the retrying transport
  And the API answers every request for order "ord-1" with rate limited and Retry-After 1
  When the caller gets order "ord-1"
  Then the caller's check for rate limited matches the error
  And the API received 4 requests for order "ord-1"
```

The happy path was approved in t106. The unhappy pick is from t24.

---

## Stories

### A1. Read every order of a large account as it arrives

Slice 1, the walking skeleton, of Epic A.

As an outside developer whose account has many orders, I need each
order handed to me as its page arrives, so that I can read all of
them without one call timing out.

Out of scope: resuming from a saved cursor (A2), and any change to ListOrders.

Acceptance:

```gherkin
Scenario: a caller lists every order of an account whose orders span three pages
  Given account "acme" with 120 orders
  And the API returns the orders of "acme" 50 to a page
  When the caller scans the orders of "acme"
  Then the caller receives the 120 orders, each once, ordered by creation time and then id
  And the scan ends with no error

Scenario: a caller who stops early causes no further page requests
  Given account "acme" with 120 orders
  And the API returns the orders of "acme" 50 to a page
  When the caller scans the orders of "acme"
  And the caller stops after the 10th order
  Then the API received 1 request for the orders of "acme"

Scenario: a page that fails partway through ends the listing with an error
  Given account "acme" with 120 orders
  And the API returns the orders of "acme" 50 to a page
  And the API answers the request for the second page with a server error
  When the caller scans the orders of "acme"
  Then the caller receives the first 50 orders
  And the scan ends with the error "orders: server error"

Scenario: an account with no orders ends the scan at once
  Given account "quiet" with no orders
  When the caller scans the orders of "quiet"
  Then the caller receives no orders
  And the scan ends with no error
```

- `go.mod` still says `go 1.21`.
- The API-compatibility check runs in CI against the last release, and shows only additions.

Black-box: the first and third scenarios, which are the epic's pair.

Notes:
- The scanner follows each page's next cursor and stops on the page that has none (t68).

### A2. Resume a listing where a crashed run left off

As an outside developer whose account has many orders, I need to
start a scan from a cursor I saved, so that a crashed run picks up
where it stopped instead of starting over.

Out of scope: storing the cursor for the caller (t70).

Acceptance:

```gherkin
Scenario: a scan resumed from the second page's cursor starts at that page
  Given account "acme" with 120 orders
  And the API returns the orders of "acme" 50 to a page
  And the caller saved the cursor while reading order 60 of an earlier scan
  When the caller scans the orders of "acme" starting at the saved cursor
  Then the caller receives orders 51 to 120 of "acme", each once, in order

Scenario: a cursor saved on the first page resumes from the first order
  Given account "acme" with 120 orders
  And the API returns the orders of "acme" 50 to a page
  And the caller saved the cursor while reading order 10 of an earlier scan
  When the caller scans the orders of "acme" starting at the saved cursor
  Then the caller receives the 120 orders of "acme", each once, in order

Scenario: an expired cursor tells the caller to restart
  Given a cursor the API answers with 410 and error "cursor_expired"
  When the caller scans the orders of "acme" starting at that cursor
  Then the caller receives no orders
  And the caller's check for an expired cursor matches the error
  And the error's text is "orders: cursor expired"
```

- ScanOrders' doc says a resumed scan repeats the orders of the page that was underway, and that a cursor expires 24 hours after it is issued.

Black-box: none.

Depends on: A1; B3 (both edit how a status becomes an error).

Notes:
- The cursor a caller reads with an order is the one its page was fetched with, so it is empty on the first page (t69, t80).

### A3. Tell ListOrders callers what replaces it and when it goes

As an outside developer who calls ListOrders today, I need to learn
its replacement and its removal date, so that I can move before the
major version.

Out of scope: removing ListOrders or changing what it does (t42, t44).

Acceptance:
- ListOrders' doc has a `Deprecated:` paragraph that names ScanOrders and says ListOrders keeps working until the major version next September, and is removed in that version, not before.
- This release's changelog and release notes say the same: ListOrders goes away in next September's major version, not before.
- ListOrders sends the same single request it sent in the last release, and a recorded-transport recording of that request from the last release still answers it.

Black-box: none.

Depends on: A1.

### B1. Handle a missing order in code

Slice 1, the walking skeleton, of Epic B.

As an outside developer calling the orders API, I need a missing
order reported as an error I can check, so that my program handles
the missing order instead of failing.

Out of scope: identities for unauthorized and server error (t37).

Acceptance:

```gherkin
Scenario: a caller tells a missing order apart in code
  Given the API has no order "ord-404"
  When the caller gets order "ord-404"
  Then the caller's check for not found matches the error

Scenario: the text callers already match stays as shipped
  Given the API has no order "ord-404"
  When the caller gets order "ord-404"
  Then the error's text is "orders: order not found"

Scenario: a server error is not taken for a missing order
  Given the API answers a request for order "ord-1" with a server error
  When the caller gets order "ord-1"
  Then the error's text is "orders: server error"
  And the caller's check for not found does not match the error
```

- The README's error section names `orders.ErrNotFound` beside `orders: order not found`.
- CI fails when the text of any of the five README errors changes.

Black-box: the first two scenarios, which are the epic's pair.

### B2. Know how long to wait after a rate limit

As an outside developer calling the orders API, I need a rate limit
reported as an error I can check, with the wait the API asked for,
so that my program retries at the right time.

Acceptance:

```gherkin
Scenario: a rate-limited call carries the API's wait
  Given the API answers a request for order "ord-1" with rate limited and Retry-After 5
  When the caller gets order "ord-1"
  Then the caller's check for rate limited matches the error
  And the error's RetryAfter is 5s
  And the error's text is "orders: rate limit exceeded"
```

- The README's error section names `orders.ErrRateLimited` and `orders.RateLimitError` beside `orders: rate limit exceeded`.

Black-box: none.

Depends on: B1.

### B3. Show the caller every field their request got wrong

As an outside developer calling the orders API, I need every wrong
field of a refused request, each with its message, so that my program
can show the messages to whoever must fix the input.

Acceptance:

```gherkin
Scenario Outline: a refused request carries every wrong field
  Given the API refuses the caller's request with <status>, naming field "customer.email" as "must be an email address"
  And the same refusal names field "lines[0].quantity" as "must be at least 1"
  When the caller sends the request
  Then the caller's check for invalid input matches the error
  And the error's fields are "customer.email" with "must be an email address", then "lines[0].quantity" with "must be at least 1"
  And the error's text is "orders: invalid request"

  Examples:
    | status |
    | 400    |
    | 422    |

Scenario: a refusal that names no fields is still invalid input
  Given the API refuses the caller's request with 400 and no field details
  When the caller sends the request
  Then the caller's check for invalid input matches the error
  And the error has no fields
  And the error's text is "orders: invalid request"
```

- The README's error section names `orders.ErrInvalidRequest` and `orders.InvalidRequestError` beside `orders: invalid request`.

Black-box: none.

Depends on: B2.

Notes:
- Drive any client call that sends a request body. The field list's shape is in the API's OpenAPI spec (t23).

### C1. Retry my rate-limited calls without changing my transport

Slice 1, the walking skeleton, of Epic C.

As an outside developer whose calls hit the rate limit, I need my
calls retried after a wait, so that they succeed without retry code
of my own.

Out of scope: retrying anything other than rate-limited answers (t47), and recordings that answer one request differently on each attempt.

Acceptance:

```gherkin
Scenario: a rate-limited call succeeds after the transport waits and retries
  Given a client built with the retrying transport
  And the API answers the first request for order "ord-1" with rate limited and Retry-After 1
  And the API answers the second request for order "ord-1" with rate limited and Retry-After 2
  When the caller gets order "ord-1"
  Then the caller receives order "ord-1"
  And the transport waited 1s and then 2s before it

Scenario: retries run out and the caller gets the rate-limited error
  Given a client built with the retrying transport
  And the API answers every request for order "ord-1" with rate limited and Retry-After 1
  When the caller gets order "ord-1"
  Then the caller's check for rate limited matches the error
  And the API received 4 requests for order "ord-1"

Scenario Outline: a Retry-After within the cap is waited out
  Given a client built with the retrying transport with a cap of <cap>
  And the API answers the first request for order "ord-1" with rate limited and Retry-After <retry_after>
  When the caller gets order "ord-1"
  Then the caller receives order "ord-1"
  And the transport waited <retry_after>s before it

  Examples:
    | cap           | retry_after |
    | 30s (default) | 30          |
    | 90s           | 60          |

Scenario: a Retry-After beyond the cap is handed to the caller at once
  Given a client built with the retrying transport
  And the API answers the first request for order "ord-1" with rate limited and Retry-After 31
  When the caller gets order "ord-1"
  Then the error's RetryAfter is 31s
  And the API received 1 request for order "ord-1"

Scenario: a caller who cancels during a wait gets control back at once
  Given a client built with the retrying transport
  And the API answers the first request for order "ord-1" with rate limited and Retry-After 10
  When the caller gets order "ord-1"
  And the caller cancels the call during the wait
  Then the caller receives the context's cancellation error
  And the API received 1 request for order "ord-1"

Scenario: retries wrap the recorded transport a caller already uses
  Given a client built with the retrying transport around the recorded transport
  And a recording of order "ord-1" made with the last release
  When the caller gets order "ord-1"
  Then the caller receives order "ord-1"
```

- A retried request carries the same body as its first attempt.
- A transport type that implements only today's `Do`, written against the last release, compiles and is accepted by the client and by `retry.New`.
- The README has a section on `retry.New`, its defaults (3 retries, a first wait of 1s doubling, a 30s cap) and its options.

Black-box: the first two scenarios, which are the epic's pair.

Constraints:
- Waits are measured on a monotonic clock, and the random part of each jittered wait is passed into the delay computation.

Depends on: B2.

Notes:
- The transport returns the last 429 response, and the client's translation from B2 turns it into the rate-limited error (t102).

---

## Dependency summary

- A1 → A2, A1 → A3
- B1 → B2 → B3 → A2 (B and A2 edit the same status-to-error translation, so they run in series)
- B2 → C1

Can run in parallel: A1 and A3 alongside B1 to B3; C1 alongside B3
and A2 once B2 has landed. A2 waits for both A1 and B3.

Shared resources settled above: the error contract (Errors table) is
the one place an identity, a text or a type is defined; only the B
stories and A2 edit the translation, in series.
