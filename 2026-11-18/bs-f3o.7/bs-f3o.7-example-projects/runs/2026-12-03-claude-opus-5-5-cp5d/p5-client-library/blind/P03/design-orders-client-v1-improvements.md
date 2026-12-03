# Orders client v1: listing, error kinds, field problems, retiring ListOrders, retrying transport

This file holds five epics for the public Go module (package `orders`, `go` directive 1.22),
their shared design, and their stories. Stories name each other by title.

**How sources are written.** Every design choice says what was decided and who decided it:

- `tN` is the session thread where it was settled. "owner, tN" is the owner's answer. "call, tN" is a
  call settled by the source that follows it, which the owner saw and did not correct.
- `<strategy>#<step>` is the strategy step cited, from the project's guidance.
- "the prompt" quotes the first request.
- "the session's pick, owner deferred" marks a choice the owner handed back.

---

## Shared design: applies to every epic

### What "keep trusting it" means (owner, t4)

- Within the current major version, code that compiles against the library today keeps compiling.
  That includes callers' own transports written against the transport interface.
- The shipped error strings listed in the README stay exactly as they are:
  `orders: order not found`, `orders: rate limit exceeded`, `orders: invalid request` (owner, t22).
- Every change and every deprecation is announced in the release notes and the changelog. These are
  the only way to reach the roughly 300 importers.
- Deprecated things keep working until the major version planned for next September (September 2027).

### Verification (shared by all epics)

- **Black-box language:** Go (call, t10; the prompt: "We publish a Go client library").
- **Entry point:** the library's exported functions and methods, called from a separate `_test`
  package as an importer would call them (call, t11; testing__black-box-integration#enter-through-public-interface).
- **Stubbed:** the orders REST API, served by an `httptest` server and reached through the real HTTP
  transport. The library's own code runs for real (call, t12; testing__black-box-integration#real-inside-stub-outside).
- **Observed:** what each call returns (values and errors) and the requests the stub received.
- **Budget:** one happy and one unhappy black-box scenario per epic (call, t15; testing#budget-each-layer,
  testing__black-box-integration#one-happy-one-unhappy). Stories add no other black-box scenarios.
- **Unit layer:** Go table tests run by `go test` (call, t14). These are proven in unit tests, not
  through the entry point (call, t13; testing#push-tests-down, testing#layer-by-what-you-verify):
  - mapping a response to an error kind, a wait and field problems;
  - deciding whether a page is the last one and what the next cursor is;
  - the backoff delay;
  - the retry loop, with a clock the test controls.
- **Transport compliance suite:** every shipped transport (HTTP, recorded-response, retrying) passes one
  shared suite, with a factory per implementation (call, t16; compliance-test-suites#two-implementations-one-contract,
  compliance-test-suites#shared-test-function, compliance-test-suites#factory-per-implementation).
  The suite is unexported (call, t60).
- **Contract tests, consumer side:** only what the library uses: the list endpoint with its cursor and
  page size, and the 404, 429 and 400 responses. They run against the stub (call, t19;
  testing__contract#identify-what-you-use), and their expectations are checked against the API's
  published OpenAPI spec (owner, t20; testing__contract#validate-against-artifact).
- **Contract tests, provider side:** importers give no contracts of their own (owner, t25). The
  provider-side contract is three things:
  - the README error strings;
  - an exported-API breaking-change check run on every release;
  - a recording made with the current release, which must replay with the same results.
- **Time:**
  - The backoff delay is a function of the retry number and the API's `Retry-After`, tested with no
    clock (call, t17; time-in-tests#how-tests-get-times, case 1).
  - The retry sequence is tested with a clock the test controls, passed in where the retrying transport
    is built (call, t18; time-in-tests#controlled-clock-as-collaborator).
  - The library's own tests reach that clock through `export_test.go`; it is not exported (call, t59;
    intentionally-public#promote-on-concrete-need).
- **Release gate:** a release is blocked if any of these fail: the black-box suite, the compliance suite,
  the OpenAPI contract tests, the exported-API check, or the replay of a current-release recording
  (call, t58; dont-fly-blind#no-failure-signals).
- **Harness ownership:** the first story, *Page through my orders from any cursor*, builds the black-box
  harness, the OpenAPI contract check and the exported-API check. Later stories extend them.
  Parallel stories must not each build their own.

### API facts the design relies on (owner, t21, t23, t66, t67)

- A page is `{"orders":[...],"next_cursor":"..."}`. On the last page, `next_cursor` is empty or absent.
- The list endpoint takes a page-size parameter. `ListOrders` is the only list call.
- A 400 body is `{"errors":[{"field":"quantity","reason":"must be greater than 0"}]}`. It has one entry
  per bad field, and each field is named as it appears in the request JSON.
- A 429 always carries `Retry-After` in seconds. A 429 never comes back for a request the API has
  already carried out.
- The transport interface has one method. It takes the request and returns the raw response (status,
  headers, body) for every status. It returns an error only when the request couldn't be sent at all.

### Architecture (shared)

Decisions that cover all epics:

- **Packages:** no new domain packages (call, t37; domain-first-packaging, SKIP WHEN: "a single-purpose library").
- **Compute apart from coordinate:**
  - One pure function of status, headers and body decides the error kind, the wait and the field
    problems (call, t38; compute-or-coordinate#logic-apart-from-collaborators).
  - One pure function of the page body decides the next cursor and whether the page is the last
    (call, t39; same step).
  - The page walk and the retrying transport are coordinators that receive their transport and clock
    already set up (call, t40; testing__unit#collaborators-received-set-up).
  - The client calls the t38 mapping on the raw response the transport returns (owner, t67;
    failure-identity#translate-at-entry).
- **Single owner of shared data:**
  - The t38 function is the only place that decides "this response is rate limited, wait N seconds".
    The error mapping and every built-in transport's new method call it (call, t41;
    boundary-communication#single-owner).
  - The recorded-response transport owns the recording format. Current recordings replay unchanged
    (call, t42; t25).
- **Replay:** the library keeps nothing between calls. A stopped walk resumes from the cursor the
  caller kept (call, t48; owner, t27). The library touches no system it does not own: the orders API is
  "our public REST API" (the prompt).
- **Clock and zone:** no time zone is involved. Waits are measured with a monotonic clock
  (call, t50; utc-computation#convert-to-utc-on-entry).
- **Failure identity:**
  - Not found, rate limited and invalid input each get an identity callers compare with `errors.Is`
    (call, t51; the prompt: callers "want to tell apart not found, rate limited, and invalid input").
  - Their values are data read with `errors.As`: the order ID, the wait, and the field problems
    (call, t52; failure-identity#compare-identity-not-text; what callers do with them: owner, t28, t29, t30).
  - Invalid input is one error listing every field problem (call, t53; failure-identity#split-by-what-caller-acts-on).
  - Each identity's `Error()` text is exactly its README string, with no values added (call, t54; owner, t4).
  - Every other error's text stays as it is today (call, t55; owner, t4).
- **Rollback:** each epic ships in its own minor release, with its own release notes and changelog
  entry (call, t56; many-more-much-smaller-steps#shared-rollback-fate).
- **Changelog:** each story appends its entry under "Unreleased" in `CHANGELOG.md`. The release notes
  for the epic's release are written from those entries. This file name is the session's pick (t80),
  chosen as the conventional name.
- **Flags:** none; every new export is opt-in (call, t57; flag-your-changes#decide-what-needs-flag).
- **Exports:**
  - The status mapping, the backoff computation, the retry clock and the compliance suite stay
    unexported (calls, t59, t60; intentionally-public#default-unexported).
  - The retry policy is not configurable by callers, because no caller has asked to tune it
    (call, t81; intentionally-public#promote-on-concrete-need).
- **Where the reasoning lives:** in this file's design sections (call, t61; say-it-once#feature-reasoning-in-design-doc).
- **Slice 0:** none. Every path is already wired; the retrying transport is a new implementation behind
  a wired interface (call, t62; thin-vertical-slice#needs-slice-zero).
- **Decision the owner made against a strategy step:** keeping the README strings exactly (owner, t4)
  means the three identities' messages name no values. This breaks failure-identity#message-for-the-fixer.
  The owner's reason, in their words: the README strings "must stay exactly as they are". The values
  are reachable as data (t52).

### Names of new exports

The package is `orders` (owner, t65).

- The page call is the client's method `ListOrdersPage(ctx, orders.PageRequest) (orders.Page, error)`
  (call, t77; the session's pick: it sits beside `ListOrders` in the docs).
- The page types are `orders.PageRequest{Cursor, Size}` and `orders.Page{Orders, NextCursor}`
  (call, t78; domain-first-packaging#exports-extend-package-name).
- The identities are `orders.ErrNotFound`, `orders.ErrRateLimited` and `orders.ErrInvalidRequest`
  (call, t79; domain-first-packaging#exports-extend-package-name).
- The error types are `orders.NotFoundError{OrderID}`, `orders.RateLimitError{RetryAfter}`,
  `orders.InvalidRequestError{Problems}` and `orders.FieldProblem{Field, Reason}` (call, t82;
  domain-first-packaging#exports-extend-package-name). Each error type matches its identity with
  `errors.Is`.
- The extended transport interface is `orders.RateLimitReporter`. It embeds the existing transport
  interface and adds `RateLimit(response) (wait time.Duration, limited bool)` (call, t83;
  be-your-name#overloaded-names: the name says the one thing it adds).
- The third transport is `orders.RetryingTransport`, built by `orders.NewRetryingTransport(inner)`
  (call, t84; domain-first-packaging#exports-extend-package-name).

### Open decisions for the user

None. Every question in the session was answered by the owner, settled by a call, or handed back and
recorded as the session's pick, owner deferred.

---

## Epic E1: Page through orders

As a developer whose account holds many orders, I need to walk my orders one page at a time, so that
I can get every order without the call timing out. (owner, t2)

**Done when:** a large account that times out on `ListOrders` today can page through every order
without timing out. (owner, t5)

**Out of scope:**
- An iterator over all orders. The `go` directive is 1.22, so iterators aren't available (t73).
- Any change to `ListOrders`. It keeps making its single call until the September major (owner, t69).
- Other list calls. There are none (owner, t66).
- Checking the page size in the library. The API refuses a size it doesn't accept, as invalid input.

### Verification

- What the developer does next with each order: processes it, such as syncing it into their own
  system, and sometimes stops early (owner, t26).
- What the developer does next with the cursor: stores it to resume after a failure or restart (owner, t27).

```gherkin
Scenario: (happy) a walk from the start reaches every order once
  Given account A with 250 orders
  When the developer lists A's orders page by page with page size 100, starting with no cursor and following each next cursor
  Then the developer holds 250 orders, each of A's order IDs once, in the API's order

Scenario: (unhappy) a failed page is an error, never the end of the list
  Given account A with 250 orders
  And the API answers A's third page with status 503
  When the developer lists A's orders page by page with page size 100 from the start
  Then the developer holds 200 orders
  And the request for the third page returns an error
  And no page with an empty next cursor was returned
```

The unhappy case ranks first because a short list taken as complete is a silent wrong result
(owner approved, t32).

### Architecture (E1)

- **Listing shape:** a page call that takes a cursor and a page size and returns the orders and the
  next cursor, with no iterator (t73: the session's pick, owner deferred, because the `go` directive is
  1.22 and iterators need 1.23).
- **Page size:** exposed, because the prompt says "List calls support the API's cursor pagination" and
  the API takes a page size (call, t75; owner, t66). A size of 0 sends no page-size parameter, so the
  API's default applies.
- **Cut:** one slice (call, t76; thin-vertical-slice#one-slice-not-split, case 4: `ListOrders` is the
  only list call).

---

## Epic E2: Tell failure kinds apart in code

As a developer calling the orders API, I need to check in code which kind of failure a call hit, so
that my program can react to not found, rate limited and invalid input differently. (owner, t2)

**Done when:** a caller can check in code whether a failure was not found, rate limited or invalid
input, while the old error strings still match. (owner, t6)

**Out of scope:**
- Identities for other failures, such as server errors or failed authentication. Their errors keep
  today's text (t55).
- The fields of an invalid request. That is E3.
- Retrying. That is E5.

### Verification

- What the developer does next with a rate-limited error: waits as long as the API asked, then tries
  again (owner, t28).
- What the developer does next with a not-found error: treats that order as gone (owner, t29).

```gherkin
Scenario: (happy) a missing order is not found, with the README text
  Given no order "ord-404" exists
  When the developer fetches order "ord-404"
  Then the error is ErrNotFound for order ID "ord-404"
  And the error's text is "orders: order not found"

Scenario: (unhappy) a server error is none of the three kinds
  Given order "ord-1" exists
  And the API answers every request with status 500
  When the developer fetches order "ord-1"
  Then the error is not ErrNotFound
  And the error is not ErrRateLimited
  And the error is not ErrInvalidRequest
  And the error's text is the text the current release returns for a 500
```

The unhappy case ranks first because a 500 reported as not found could lead a caller to delete its
own copy of the order, which is data lost (owner, t33, with option (a)).

### Architecture (E2)

- **Cut:** one vertical slice per kind (call, t63; thin-vertical-slice#one-slice-not-split, case 1).
- **Order:** rate limited, then not found, then invalid input (owner, t71).

---

## Epic E3: See every wrong field of an invalid request

As a developer whose request was refused as invalid, I need every wrong field named with its reason,
so that I can fix them all before retrying. (owner, t2)

**Done when:** a caller who gets an invalid-input error can read every wrong field and its reason
from the error. (owner, t7)

**Out of scope:**
- Checking fields in the library before sending.
- Rewording the API's reasons. They are passed through exactly as the API gives them.

### Verification

What the developer does next with a field problem: shows the reason next to the matching field in
their own form, matched by the field name exactly as the API gives it (owner, t30).

```gherkin
Scenario: (happy) both wrong fields are listed with their reasons
  Given the API refuses orders with quantity 0 with reason "must be greater than 0"
  And the API refuses orders with an empty currency with reason "must not be empty"
  When the developer creates an order with quantity 0 and currency ""
  Then the error is ErrInvalidRequest
  And its problems are quantity "must be greater than 0" and currency "must not be empty", in that order

Scenario: (unhappy) an unreadable 400 body is still invalid input
  Given the API answers a create with status 400 and the body "<html>Bad Request</html>"
  When the developer creates an order
  Then the error is ErrInvalidRequest
  And its problems are empty
  And the error's text is "orders: invalid request"
  And the error wraps a failure whose text says the details could not be read
```

This unhappy case ranks first because reporting it as another kind would send the caller down the
wrong branch (owner, t34).

- The unreadable-body error keeps the README text and carries "details could not be read" in the
  error it wraps (owner, t86, confirming the call made from t4). This replaces the wording approved in
  t34, where the error's own text said the details could not be read.

### Architecture (E3)

- **Cut:** one slice (call, t64; thin-vertical-slice#one-slice-not-split, case 4).
- **Field problems:** kept in the order the API lists them, with field names and reasons exactly as
  given (owner, t21a, t30).

---

## Epic E4: Retire ListOrders without breaking its callers

As the library's maintainer, I need callers moved off `ListOrders(ctx)` before the next major version,
so that I can delete it there. (owner, t2)

**Done when:** `ListOrders` is marked deprecated, points to its replacement, and the deprecation is in
the release notes and the changelog. (owner, t8)

**Out of scope:** removing `ListOrders`. That belongs to the major version next September (owner, t8, t69).

### Verification

What the developer does next with the deprecation notice: switches to the page call by following the
migration note in the release notes and the changelog, which also says `ListOrders` is removed in the
September major (owner, t31).

- Happy: `ListOrders`'s doc comment has a paragraph starting `Deprecated:` that names `ListOrdersPage`,
  so `staticcheck` (SA1019) and `gopls` flag every call (owner approved, t35).
- Unhappy: a caller still on `ListOrders` gets every order exactly as before (owner approved, t35).

### Architecture (E4)

- **Deprecation:** mark the old version deprecated, document its replacement, and keep it working
  (grow-dont-break#deprecate-external-contracts; owner, t4).
- **Removal:** announce the timeline before the break, with migration guidance
  (grow-dont-break#announce-major-break; owner, t31).
- **Cut:** one slice (call, t64; thin-vertical-slice#one-slice-not-split, case 4).

---

## Epic E5: Retry rate-limited requests with backoff

As a developer whose calls get rate limited, I need a transport that waits and resends a rate-limited
request, so that my calls succeed without retry code of my own. (owner, t3, t9)

**Done when:** a caller can use a transport that retries with backoff on rate limits, and existing
recorded-response tests and the HTTP transport behave as before. (owner, t9)

**Out of scope:**
- Retrying anything other than a 429 (t49).
- A retry policy callers can tune (t81).
- Changing the existing transport interface (t43).

### Verification

What the developer does next with a call answered after retries: the same as with any successful call;
the transport adds no new kind of output. When retries run out, the developer gets E2's rate-limited
error and handles it as in t28.

```gherkin
Scenario: (happy) a rate-limited fetch is resent after the API's wait
  Given the developer's client uses a retrying transport around the HTTP transport
  And the API answers the first fetch of order "ord-1" with status 429 and Retry-After 2
  And the API answers the second fetch of order "ord-1" with order "ord-1"
  When the developer fetches order "ord-1"
  Then the developer receives order "ord-1"
  And the second request was sent no sooner than 2 seconds after the first

Scenario: (unhappy) a create answered with a server error is not resent
  Given the developer's client uses a retrying transport around the HTTP transport
  And the API answers every create with status 500
  When the developer creates an order
  Then the API received exactly one create request
  And the error is not ErrRateLimited
```

The unhappy case ranks first because a resent create could make the order twice, which is data
duplicated (owner, t36, with option (a)).

### Architecture (E5)

- **Interface growth:** the new method goes on `orders.RateLimitReporter`, which embeds the existing
  transport interface. That interface stays unchanged (call, t43; grow-dont-break#add-new-alongside-old;
  the owner left the approach to the session in t3).
- **Callers' own transports:** the library uses the new method only when a transport has it, checked
  with a type assertion, so a caller's own transport keeps compiling and working (call, t44;
  grow-dont-break#classify-additive-or-subtractive).
- **Built-in transports:** the HTTP and recorded-response transports implement `RateLimitReporter`
  (call, t45; owner, t3).
- **Wrapping:** the retrying transport wraps an inner transport the caller passes in (call, t46;
  failure-identity#translate-at-entry).
  - It asks the inner transport's `RateLimit` when the inner has one, and otherwise uses the t38 function.
  - It implements `RateLimitReporter` itself by delegating in the same way.
- **When to resend:** only after a rate-limited response (call, t49; owner, t23).
- **No shared base:** the three transports share nothing beyond the interface (call, t47;
  earned-abstraction#evaluate-at-three).
- **Retry policy (owner, t70):**
  - Retry n (1, 2, 3) waits the larger of the API's `Retry-After` and 2^(n−1) seconds.
  - After 3 retries the last rate-limited response goes back to the client, which reports
    `ErrRateLimited` with that response's wait.
  - When the caller's context ends during a wait, no further request is sent.
- **Cut:** E5 was one slice (t64). It is cut again by part, because the uncut slice was too large to
  review (call, t85; thin-vertical-slice#one-slice-not-split, case 1):
  - Size reason: about 700 changed lines uncut (transport, interface, two implementations, compliance
    suite, tests), against about 500.
  - Slice 1, vertical: *Retry a rate-limited request with backoff*.
  - Slice 2, vertical: *Let my own transport report a rate limit*.

---

## Stories

### Page through my orders from any cursor

*Epic E1. Slice 1, the walking skeleton.*

As a developer whose account holds many orders, I need to fetch my orders one page at a time from any
cursor, so that I can get every order without a call timing out.

Out of scope: an iterator; any change to `ListOrders`.

Acceptance:

```gherkin
Background:
  Given account A with 250 orders
  And the API gives next cursor "c-100" after A's first 100 orders
  And the API gives next cursor "c-200" after A's next 100 orders

Scenario: a walk from the start reaches every order once
  When the developer lists A's orders page by page with page size 100, starting with no cursor and following each next cursor
  Then the developer holds 250 orders, each of A's order IDs once, in the API's order

Scenario: a walk resumes from a kept cursor
  When the developer lists the page at cursor "c-100" with page size 100
  Then the page holds A's orders 101 to 200
  And the page's next cursor is "c-200"

Scenario: a failed page is an error, never the end of the list
  Given the API answers the page at cursor "c-200" with status 503
  When the developer lists the page at cursor "c-200" with page size 100
  Then the call returns an error
  And no page is returned

Scenario Outline: the last page is marked by an empty or absent next cursor
  Given the API answers the page at cursor "c-200" with A's last 50 orders and <cursor field>
  When the developer lists the page at cursor "c-200" with page size 100
  Then the page holds A's orders 201 to 250
  And the page's next cursor is empty

  Examples:
    | cursor field          |
    | "next_cursor": ""     |
    | no next_cursor field  |

Scenario Outline: the page size reaches the API as given
  When the developer lists A's first page with page size <size>
  Then the API receives <sent>

  Examples:
    | size | sent                       |
    | 0    | no page-size parameter     |
    | 50   | a page-size parameter of 50 |
```

- The README's listing section describes `ListOrdersPage`, resuming from a kept cursor, and the page size.
- `CHANGELOG.md` has an entry under "Unreleased" announcing `ListOrdersPage`.

Black-box: the epic's pair, the walk from the start and the failed third page.

Constraints:
- `ListOrders` sends the same single request and returns the same result as in the current release (t69).
- The exported-API check reports no breaking change against the current release.

Notes:
- This story builds the black-box harness, the OpenAPI contract check for the list endpoint, and the
  exported-API check named in the shared verification.

### Tell a rate-limited call apart in code

*Epic E2. Slice 1.*

As a developer calling the orders API, I need to check in code that a call was rate limited, and how
long the API asked me to wait, so that my program can wait and try again.

Out of scope: retrying (E5); not found and invalid input (later slices).

Acceptance:

```gherkin
Scenario: a rate-limited fetch carries the wait, with the README text
  Given the API answers fetches of order "ord-1" with status 429 and Retry-After 30
  When the developer fetches order "ord-1"
  Then the error is ErrRateLimited
  And its RetryAfter is 30 seconds
  And the error's text is "orders: rate limit exceeded"

Scenario: a rate-limited page carries the wait
  Given the API answers the first page of account A with status 429 and Retry-After 5
  When the developer lists A's first page
  Then the error is ErrRateLimited
  And its RetryAfter is 5 seconds

Scenario: a server error is not rate limited
  Given the API answers fetches of order "ord-1" with status 500
  When the developer fetches order "ord-1"
  Then the error is not ErrRateLimited
  And the error's text is the text the current release returns for a 500
```

- The README's errors section shows checking `ErrRateLimited` and reading `RetryAfter`. It still lists
  "orders: rate limit exceeded" unchanged.
- `CHANGELOG.md` has an entry under "Unreleased" announcing `ErrRateLimited` and `RateLimitError`.

Black-box: none.

Constraints:
- The decision that a response is rate limited, and its wait, is made only in the pure response-mapping
  function (t41).

Depends on: *Page through my orders from any cursor*.

### Tell a missing order apart in code

*Epic E2. Slice 2.*

As a developer calling the orders API, I need to check in code that the order I asked for does not
exist, so that my program can treat that order as gone.

Out of scope: not found on list calls.

Acceptance:

```gherkin
Scenario: a missing order is not found, with its ID and the README text
  Given no order "ord-404" exists
  When the developer fetches order "ord-404"
  Then the error is ErrNotFound for order ID "ord-404"
  And the error's text is "orders: order not found"

Scenario: a server error is not "not found"
  Given order "ord-1" exists
  And the API answers every request with status 500
  When the developer fetches order "ord-1"
  Then the error is not ErrNotFound
  And the error is not ErrRateLimited
  And the error's text is the text the current release returns for a 500
```

- The README's errors section shows checking `ErrNotFound` and reading `OrderID`. It still lists
  "orders: order not found" unchanged.
- `CHANGELOG.md` has an entry under "Unreleased" announcing `ErrNotFound` and `NotFoundError`.

Black-box: the epic's pair, the missing order and the server error.

Depends on: *Tell a rate-limited call apart in code*.

### Tell a refused request apart in code

*Epic E2. Slice 3.*

As a developer calling the orders API, I need to check in code that the API refused my request as
invalid, so that my program can ask for corrected input instead of retrying.

Out of scope: which fields were wrong (E3).

Acceptance:

```gherkin
Scenario: a refused create is invalid input, with the README text
  Given the API answers creates with status 400 and the body {"errors":[{"field":"quantity","reason":"must be greater than 0"}]}
  When the developer creates an order with quantity 0
  Then the error is ErrInvalidRequest
  And the error's text is "orders: invalid request"

Scenario: a server error is not invalid input
  Given the API answers creates with status 500
  When the developer creates an order
  Then the error is not ErrInvalidRequest
  And the error's text is the text the current release returns for a 500
```

- The README's errors section shows checking `ErrInvalidRequest`. It still lists
  "orders: invalid request" unchanged.
- `CHANGELOG.md` has an entry under "Unreleased" announcing `ErrInvalidRequest`.

Black-box: none.

Depends on: *Tell a missing order apart in code*.

### See every wrong field of a refused request

*Epic E3. Slice 1, the walking skeleton.*

As a developer whose request was refused as invalid, I need every wrong field named with its reason,
so that I can fix them all before retrying.

Out of scope: checking fields before sending.

Acceptance:

```gherkin
Scenario: both wrong fields are listed in the API's order
  Given the API answers creates with status 400 and the body {"errors":[{"field":"quantity","reason":"must be greater than 0"},{"field":"currency","reason":"must not be empty"}]}
  When the developer creates an order with quantity 0 and currency ""
  Then the error is ErrInvalidRequest
  And its problems are quantity "must be greater than 0" and currency "must not be empty", in that order

Scenario: a nested field keeps the API's name
  Given the API answers creates with status 400 and the body {"errors":[{"field":"items[2].quantity","reason":"must be greater than 0"}]}
  When the developer creates an order
  Then its problems are items[2].quantity "must be greater than 0"

Scenario: an unreadable 400 body is still invalid input
  Given the API answers creates with status 400 and the body "<html>Bad Request</html>"
  When the developer creates an order
  Then the error is ErrInvalidRequest
  And its problems are empty
  And the error's text is "orders: invalid request"
  And the error wraps a failure whose text says the details could not be read
```

- The README's errors section shows reading `Problems` from `InvalidRequestError`.
- `CHANGELOG.md` has an entry under "Unreleased" announcing `FieldProblem` and `InvalidRequestError.Problems`.

Black-box: the epic's pair, both wrong fields and the unreadable body.

Depends on: *Tell a refused request apart in code*.

### Point ListOrders callers to the page call

*Epic E4. Slice 1, the walking skeleton.*

As the library's maintainer, I need every caller of `ListOrders` told what replaces it and when it
goes, so that I can delete it in the September major.

Out of scope: removing `ListOrders`.

Acceptance:

- `ListOrders`'s doc comment has a paragraph starting `Deprecated:` that names `ListOrdersPage` and
  says `ListOrders` is removed in the major version planned for September 2027.
- `staticcheck` reports SA1019 at a call to `ListOrders` in a program outside the module.
- `CHANGELOG.md` has an entry under "Unreleased" that:
  - deprecates `ListOrders`;
  - gives a migration note showing a loop over `ListOrdersPage` that follows `NextCursor` until it is empty;
  - says `ListOrders` is removed in the September 2027 major.

```gherkin
Scenario: a caller still on ListOrders gets every order as before
  Given account A with 3 orders "ord-1", "ord-2" and "ord-3"
  When the developer calls ListOrders for A
  Then the developer receives orders "ord-1", "ord-2" and "ord-3"
  And the API received the same single request the current release sends
```

Black-box: the epic's unhappy scenario, a caller still on ListOrders.

Depends on: *Page through my orders from any cursor*.

### Retry a rate-limited request with backoff

*Epic E5. Slice 1, the walking skeleton.*

As a developer whose calls get rate limited, I need a transport that waits and resends a rate-limited
request, so that my calls succeed without retry code of my own.

Out of scope: retrying anything other than a 429; callers' own transports reporting rate limits (next story).

Acceptance:

```gherkin
Background:
  Given the developer's client uses a retrying transport around the HTTP transport

Scenario: a rate-limited fetch is resent after the API's wait
  Given the API answers the first fetch of order "ord-1" with status 429 and Retry-After 2
  And the API answers the second fetch of order "ord-1" with order "ord-1"
  When the developer fetches order "ord-1"
  Then the developer receives order "ord-1"
  And the second request was sent no sooner than 2 seconds after the first

Scenario Outline: each retry waits the larger of Retry-After and the backoff
  Given the API answered the request before retry <retry> with status 429 and Retry-After <retry_after>
  When the transport resends it
  Then it waits <wait> seconds before retry <retry>

  Examples:
    | retry | retry_after | wait |
    | 1     | 0           | 1    |
    | 2     | 0           | 2    |
    | 3     | 0           | 4    |
    | 1     | 5           | 5    |
    | 3     | 3           | 4    |

Scenario: the third retry is the last, and it can still succeed
  Given the API answers the first 3 fetches of order "ord-1" with status 429 and Retry-After 1
  And the API answers the fourth fetch of order "ord-1" with order "ord-1"
  When the developer fetches order "ord-1"
  Then the developer receives order "ord-1"

Scenario: retries run out and the developer gets the last wait
  Given the API answers the first 3 fetches of order "ord-1" with status 429 and Retry-After 1
  And the API answers the fourth fetch of order "ord-1" with status 429 and Retry-After 7
  When the developer fetches order "ord-1"
  Then the API received exactly 4 fetch requests
  And the error is ErrRateLimited
  And its RetryAfter is 7 seconds

Scenario: a context that ends during the wait stops the retries
  Given the API answers fetches of order "ord-1" with status 429 and Retry-After 60
  When the developer fetches order "ord-1" and cancels the context 1 second later
  Then the API received exactly 1 fetch request
  And the error is context.Canceled

Scenario: a create answered with a server error is not resent
  Given the API answers every create with status 500
  When the developer creates an order
  Then the API received exactly one create request
  And the error is not ErrRateLimited
```

- The HTTP, recorded-response and retrying transports pass the transport compliance suite.
- A recording made with the current release replays through the recorded-response transport with the
  same results as in the current release.
- The README has a section on `NewRetryingTransport` that states the retry policy.
- `CHANGELOG.md` has an entry under "Unreleased" announcing `RetryingTransport`.

Black-box: the epic's pair, the resent fetch and the create not resent.

Constraints:
- A resent request carries the same method, URL, headers and body bytes as the first.
- The retrying transport keeps no state between calls, so it is as safe for concurrent use as the
  transport it wraps.
- The existing transport interface is unchanged, and the exported-API check reports no breaking change.

Notes:
- The scenario outline's waits are proven in unit tests of the backoff function. The sequence scenarios
  use the clock the library's tests reach through `export_test.go` (t18, t59).

Depends on: *Tell a rate-limited call apart in code*.

### Let my own transport report a rate limit

*Epic E5. Slice 2.*

As a developer who wrote my own transport, I need to tell the library that a response was rate limited
and how long to wait, so that rate limits my transport sees are reported and retried like the API's own.

Out of scope: changing the existing transport interface.

Acceptance:

```gherkin
Scenario: an existing transport without the new method keeps working
  Given the developer's client uses their own transport that implements only the existing transport interface
  And that transport returns a response with status 429 and Retry-After 4
  When the developer fetches order "ord-1"
  Then the error is ErrRateLimited
  And its RetryAfter is 4 seconds

Scenario: a transport that reports a rate limit is believed
  Given the developer's client uses their own transport that implements RateLimitReporter
  And that transport reports a response with status 503 as rate limited with a wait of 9 seconds
  When the developer fetches order "ord-1"
  Then the error is ErrRateLimited
  And its RetryAfter is 9 seconds

Scenario: the retrying transport backs off on a reported rate limit
  Given the developer's client uses a retrying transport around their own transport that implements RateLimitReporter
  And that transport reports its first response, status 503, as rate limited with a wait of 9 seconds
  And that transport returns order "ord-1" on the second request
  When the developer fetches order "ord-1"
  Then the developer receives order "ord-1"
  And the second request was sent no sooner than 9 seconds after the first

Scenario: the recorded-response transport reports a recorded 429
  Given the developer's client uses the recorded-response transport with a recording whose fetch of order "ord-1" is status 429 and Retry-After 3
  When the developer fetches order "ord-1"
  Then the error is ErrRateLimited
  And its RetryAfter is 3 seconds
```

- The transport compliance suite covers `RateLimit` for the HTTP, recorded-response and retrying transports.
- The README's transport section describes `RateLimitReporter` and says implementing it is optional.
- `CHANGELOG.md` has an entry under "Unreleased" announcing `RateLimitReporter`.

Black-box: none.

Constraints:
- The library reaches `RateLimit` only through a type assertion on the transport it holds (t44).
- The HTTP and recorded-response transports implement `RateLimit` by calling the pure response-mapping
  function, and decide nothing of their own (t41).
- A recording made with the current release replays with the same results as in the current release.

Depends on: *Retry a rate-limited request with backoff*.

---

## Dependency summary

```
Page through my orders from any cursor
├── Tell a rate-limited call apart in code
│   ├── Tell a missing order apart in code
│   │   └── Tell a refused request apart in code
│   │       └── See every wrong field of a refused request
│   └── Retry a rate-limited request with backoff
│       └── Let my own transport report a rate limit
└── Point ListOrders callers to the page call
```

- *Page through my orders from any cursor* lands first, because it builds the shared harness.
- After it, *Point ListOrders callers to the page call* can run in parallel with everything else.
- After *Tell a rate-limited call apart in code*, there are two parallel lanes:
  - the E2 and E3 chain (not found, then invalid input, then field problems), which edits the response
    mapping in turn;
  - the E5 chain, which reads the rate-limit part of that mapping and never edits it.
- Shared files the parallel lanes touch:
  - `CHANGELOG.md`: each story appends one entry under "Unreleased";
  - the README's errors and transport sections: each story edits only the part for its own export.
