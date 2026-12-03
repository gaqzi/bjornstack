# orders-go: paging, failure kinds, field details, retrying transport

Module `github.com/acme/orders-go`, package `orders`. Outside developers
(about 300 known importers, reachable only through the changelog and release
notes) import it to call the public orders REST API, which a separate team
builds and deploys on its own pipeline.

This file holds four epics, each in the same shape: its sentence, out of
scope, verification, then stories. The design shared by all four comes
first. Every design line says what was decided and who decided it: a
strategy step as `<strategy>#<step>`, the owner's answer by thread (tN), the
owner's first prompt in quotes, or "the session's pick". "Owner deferred"
means the owner handed the choice back.

## Promise to today's callers (all epics)

Owner, t8 and t12. Before the major version next September:

- No caller's code that compiles and passes its tests today stops doing so.
  That covers matching on error strings, calling `ListOrders(ctx)`,
  implementing `orders.Transport`, and tests that use the recorded-response
  transport.
- The README error strings keep matching exactly: "order not found",
  "rate limit exceeded", "invalid request" (t30).
- `ListOrders(ctx)` stays until the major version next September.
- Every deprecation and new API is announced in the changelog and release
  notes before it matters to importers.

One known exception, accepted by the owner (t40): `ListOrders` now sends
`?limit=` (see Epic 1). A caller's own transport or fake that matches the
exact unpaged URL no longer matches. The change is announced in the
changelog and release notes.

## Shared verification (all epics)

| Decision | Who decided |
|---|---|
| The black-box tests call the library's exported functions from a test package outside `orders`. | testing__black-box-integration#enter-through-public-interface (t13) |
| A local HTTP server, one per test, stands in for the orders REST API and records the requests it receives. The library's own code runs for real, the HTTP transport included. | testing__black-box-integration#real-inside-stub-outside (t14) |
| The black-box tests are written in Go. | First prompt: "We publish a Go client library" (t15) |
| Unit tests run under `go test` with Go's `testing` package. | The session's pick: the toolchain's own runner (t16) |
| Logic over plain values is proven in unit tests, not through the stand-in server. That covers building a page request, turning a status and body into an error, reading field problems and computing backoff delays. Stories list no unit tests. | testing#push-tests-down, testing#layer-by-what-you-verify (t17) |
| Each epic has one happy and one unhappy black-box scenario, and no story adds more. | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy (t18) |
| Consumer-side contract tests cover only what the library uses: the paged list request and `next_cursor`, 404, 422 with its `errors` body, and 429 with `Retry-After`. | testing__contract#identify-what-you-use; owner says the API is another team's (t23, t41) |
| Those expectations are validated against the API team's published OpenAPI spec. Each story adds the expectation for what it uses. | testing__contract#validate-against-artifact; owner confirms a spec exists (t42, t51) |
| Provider side: a stand-in caller module in the repo encodes today's callers' contract. A failure blocks the release. The changelog also invites importers to send their own tests. | testing__contract#collect-consumer-contracts, testing__contract#failing-contract-blocks-change; owner chose (b) (t24) |
| The HTTP and retrying transports pass one shared test suite for the transport interface. The recorded-response transport's own behaviour is tested apart from the suite. | compliance-test-suites#two-implementations-one-contract, compliance-test-suites#specific-behavior-apart (t21) |
| That shared suite stays unexported. | intentionally-public#promote-on-concrete-need (t22) |
| A release is blocked when `gorelease` reports an incompatible API change against the last tag. | dont-fly-blind#no-failure-signals (t76) |
| After release, importers report failures in the repo's issue tracker, which each release note names. | Owner (t89) |

## Shared architecture (all epics)

| Decision | Who decided |
|---|---|
| All new exports go in the existing package `orders`, and no new packages are made. | guidance/index.md, domain-first-packaging, skip: "a single-purpose library" (t52) |
| Exports are only: `(*Client).ListOrdersPage`, `orders.Page`, `orders.NotFoundError`, `orders.RateLimitError`, `orders.InvalidInputError`, `orders.FieldProblem`, `orders.ReplayTransport`, and the retrying transport's constructor. | intentionally-public#promote-on-concrete-need (t57) |
| The client, not a transport, turns the API's status and body into the error types, right after `Transport.Do` returns. Callers' own transports get them unchanged. | failure-identity#translate-at-entry (t60) |
| Turning a status and body into an error is a pure function. | compute-or-coordinate#logic-apart-from-collaborators (t58) |
| The library stores nothing. A call that stops part way is sent again whole by its caller. | Owner: cursors are not resumed later (t32, t72) |
| Nothing new changes anything in the orders API beyond what the caller's call asks for. Retries resend only requests the API refused with 429, and paging only reads. | Owner (t87) |
| Each epic ships in its own minor release, so callers can roll one back by pinning the previous version. | many-more-much-smaller-steps#shared-rollback-fate (t74) |
| The error types, the paged call and the retrying transport get no flag. | flag-your-changes#decide-what-needs-flag ("inherently opt-in") (t75) |
| There is no slice 0. | thin-vertical-slice#needs-slice-zero: nothing in the feature is new infrastructure (t77) |
| Slice order: the listing skeleton first, then not found, rate limited, invalid input, then field details. The retrying transport runs alongside. | The session's pick, owner deferred: t4 makes listing most wanted, and field details build on invalid input (t90, t93) |
| This file holds the feature's reasoning. Code states a requirement in one sentence where it matters. | say-it-once#feature-reasoning-in-design-doc (t81) |
| No shared base is extracted from the three transports, and no generic paging helper is made for future list calls. | earned-abstraction#evaluate-at-three: the transports vary (send, replay recordings, wait and resend); earned-abstraction#keep-duplication-under-three: one list call (t71) |

Neither the clock and zone question nor the kept-offset question applies.
No result is read against anyone's clock, and no time enters with an
offset. Retry waits are measured with a monotonic clock
(utc-computation#convert-to-utc-on-entry, t73).

## Shared contracts that parallel stories would collide on

- **Error text** is exactly the README string. The order id and wait time
  travel only as data (owner, t43). This breaks
  failure-identity#message-for-the-fixer, by the owner's decision: callers
  match on the exact strings (t8, t69).
- **Error identity** is a type, checked with `errors.As`. Sentinel variables
  are not added (failure-identity#compare-identity-not-text, t55). No error
  is an exported variable today, so no `==` comparison has to keep working
  (owner, t83). The types:
  - `orders.NotFoundError{OrderID string}`
  - `orders.RateLimitError{RetryAfter time.Duration}`: 0 means the API
    sent no readable `Retry-After` (owner, t98)
  - `orders.InvalidInputError{Problems []FieldProblem}`
  - `orders.FieldProblem{Field, Message string}`: the API's path and
    message, unchanged (owner, t35, t56)
- **The classification function** (status and body → error) is edited by
  the not-found, rate-limit, invalid-input and field-detail stories. They
  run in that order, one after another.
- **CHANGELOG.md and README.md** are edited by most stories. Each story
  adds its own entry and its own README section and edits no one else's.

---

# Epic 1: List every order of a large account

As an outside developer whose account has many orders, I need to fetch my
orders one page at a time, so that listing all of them finishes instead of
timing out.

Exit test (owner, t10): an account of any size can list all its orders,
through the paged call or through `ListOrders`, without timing out.

Out of scope:
- Changes to the REST API itself (owner, t9).
- Major-version work, other than what this epic needs to prepare for it
  (owner, t9).
- Storing a cursor and resuming a listing later (owner, t32).

## Verification

Entry point: `(*orders.Client).ListOrders` and `(*orders.Client).ListOrdersPage`.
Observed: the orders and error returned, and the requests the stand-in API
received. Stubbed: the orders REST API.

What the developer does with each output next:
- A page and its cursor: they process the page, then fetch the next one in
  the same run (owner, t32).
- The full list from `ListOrders`: they use it as they do today.

API facts (owner, t25, t84):
- A request takes `cursor` and `limit`. The response has `next_cursor`,
  which is empty on the last page.
- A request with `limit` and no cursor returns the first page.
- The unpaged request (no `limit`) is still served and returns the whole
  list.
- `limit` is at most 100.

Black-box pair (owner approved, t46):

```gherkin
Scenario: an account with more orders than fit on one page lists all of them
  Given account A has 250 orders, "ord-001" to "ord-250"
  And the API serves A's orders at most 100 per page
  When the developer calls ListOrders for A
  Then ListOrders returns "ord-001" to "ord-250" in the API's order
  And no error is returned

Scenario: a page that fails mid-walk returns no orders
  Given account A has 250 orders
  And the API serves A's orders at most 100 per page
  And the API answers the request for A's third page with 429
  When the developer calls ListOrders for A
  Then the error's text is "rate limit exceeded"
  And no orders are returned
```

The unhappy scenario ranks highest because a partial list that looks
complete is a wrong result. A failure mid-walk returns the error and no
orders (owner, t36).

## Architecture

| Decision | Who decided |
|---|---|
| `ListOrders` walks pages with `limit` and `cursor`, instead of sending the unpaged request. | Owner: existing callers get the fix without changing code (t4) |
| `ListOrders` asks for pages of 100. | Owner: the API's maximum (t84, t94) |
| The recorded-response transport changes in one place: a first-page request (`limit`, no `cursor`) with no exact recording is served the unpaged recording for the same method and path as the only page. An unpaged recording has no `next_cursor`, so the walk stops after that page. | The session's pick, owner deferred: keeps both t10 and t12 true, since recordings match on method, path and full query (t26, t39) |
| The `?limit=` change is accepted, and announced in the changelog and release notes. | Owner (t40) |
| `ListOrders` sending `?limit=` ships with no opt-out. | flag-your-changes#decide-what-needs-flag: a known fix ships directly (t88, t92) |
| The paged call is `(*Client).ListOrdersPage(ctx, cursor string, limit int) (orders.Page, error)`. An empty cursor means the first page. | The session's pick: matches the existing method names (t53) |
| The page type is `orders.Page{Orders, NextCursor}`. | domain-first-packaging#exports-extend-package-name (t54) |
| `ListOrdersPage` passes `limit` to the API unchecked, and the API's answer stands. | guidance/index.md, scrub-on-entry, skip: "doesn't act on any field" (t95) |
| The cursor belongs to the API, and the library passes it through without reading it. | boundary-communication#single-owner (t70) |
| `ListOrders` is marked deprecated, naming `ListOrdersPage` and removal in the September major. | grow-dont-break#deprecate-external-contracts; owner's date (t8, t67) |
| Each deprecation and new export is announced in the changelog and release notes in the release that brings it. | grow-dont-break#announce-major-break; owner (t8, t68) |
| Cut: `ListOrders` walking pages first (slice 1, the walking skeleton, vertical), then `ListOrdersPage` (vertical). Each is a part someone can use apart from the other. | thin-vertical-slice#one-slice-not-split, case 1; owner made listing most wanted (t4, t78) |

## Stories

### List every order of a large account through ListOrders without timing out

Slice 1, the walking skeleton.

As an outside developer who calls `ListOrders` today, I need it to return
every order of a large account, so that my existing code stops timing out
without changes.

Out of scope: a way for callers to choose the page size `ListOrders` uses.

Acceptance:

```gherkin
Scenario: an account with more orders than fit on one page lists all of them
  Given account A has 250 orders, "ord-001" to "ord-250"
  And the API serves A's orders at most 100 per page
  When the developer calls ListOrders for A
  Then ListOrders returns "ord-001" to "ord-250" in the API's order
  And every request the API received carried limit 100

Scenario: a page that fails mid-walk returns no orders
  Given account A has 250 orders
  And the API serves A's orders at most 100 per page
  And the API answers the request for A's third page with 429
  When the developer calls ListOrders for A
  Then the error's text is "rate limit exceeded"
  And no orders are returned

Scenario: an account with no orders
  Given account A has no orders
  When the developer calls ListOrders for A
  Then ListOrders returns no orders
  And no error is returned

Scenario: a recording made before this release still answers ListOrders
  Given a recording of GET /orders with no query, holding "ord-001" to "ord-003"
  When the developer calls ListOrders through the recorded-response transport
  Then ListOrders returns "ord-001" to "ord-003"

Scenario: a recording of the paged request wins over the unpaged one
  Given a recording of GET /orders?limit=100 holding "ord-010"
  And a recording of GET /orders with no query holding "ord-001"
  When the developer calls ListOrders through the recorded-response transport
  Then ListOrders returns "ord-010"
```

- The repo has a stand-in caller module that imports `orders` as an outside
  caller would. It holds a type implementing `orders.Transport` exactly as
  the interface is today, a transport that ignores the query string, and a
  recorded-response test recorded before this release. CI fails the release
  when the module fails to build or its tests fail.
- CI runs `gorelease` against the last tag and fails the release on any
  incompatible change.
- The contract tests check the paged list request and `next_cursor`
  against the API team's OpenAPI spec.
- The changelog and the release note say that `ListOrders` now sends
  `limit` and `cursor`, and that a transport or fake matching the bare
  `/orders` URL must accept them.
- The changelog and the release note invite importers to send their tests
  for the stand-in caller module.

Black-box: the first two scenarios, the epic's pair.

Notes: the recorded transport's fallback applies only to a first-page
request with no exact recording. Recordings of every other request match
on method, path and full query, as today.

### Fetch my orders one page at a time

Slice 2, vertical.

As an outside developer working through many orders, I need one page and
the cursor to the next, so that I can process each page before fetching
the next.

Out of scope: checking `limit` in the library.

Acceptance:

```gherkin
Scenario: the first page carries the cursor to the next
  Given the API answers A's first page of 100 with "ord-001" to "ord-100" and next_cursor "c-2"
  When the developer calls ListOrdersPage with cursor "" and limit 100
  Then the page holds "ord-001" to "ord-100"
  And the page's NextCursor is "c-2"

Scenario: the last page has no next cursor
  Given the API answers cursor "c-3" with "ord-201" to "ord-250" and an empty next_cursor
  When the developer calls ListOrdersPage with cursor "c-3" and limit 100
  Then the page holds "ord-201" to "ord-250"
  And the page's NextCursor is ""
```

- `ListOrders`'s doc comment starts with `Deprecated:`. It names
  `ListOrdersPage` as the replacement and says it is removed in the major
  version next September.
- The README's listing section shows a loop over `ListOrdersPage` until
  `NextCursor` is empty.
- The changelog and the release note announce `ListOrdersPage` and the
  deprecation of `ListOrders`, with its September removal.

Black-box: none.

Depends on: List every order of a large account through ListOrders without
timing out.

---

# Epic 2: Tell failures apart in code

As an outside developer calling the orders API, I need to tell the kind of
a failure in code, so that my code can respond to not found, rate limited
and invalid input differently.

Exit test (owner, t11): a caller can tell not found, rate limited and
invalid input apart in code, and the README strings still match.

Out of scope:
- Changing the text of any README error string (owner, t8).
- Changes to the REST API itself (owner, t9).

## Verification

Entry point: every call on `orders.Client`. Observed: the returned error's
type, fields and text. Stubbed: the orders REST API.

API facts (owner, t28, t29):
- Every call can be rate limited: 429 with `Retry-After` in seconds.
- `GetOrder`, `UpdateOrder` and `CancelOrder` can answer not found (404).
- `CreateOrder` and `UpdateOrder` can answer invalid input (422).

What the developer does with each output next:
- A not-found error: they treat the order as absent, so the error carries
  the order id (owner, t33).
- A rate-limited error: they wait and try again, so it carries the
  `Retry-After` wait as data (owner, t34).
- An invalid-input error: they show each field problem to their own user.
  Epic 3 covers that (owner, t35).

Black-box pair (owner approved, t47):

```gherkin
Scenario: a missing order is told apart in code
  Given no order "ord-404" exists
  When the developer calls GetOrder for "ord-404"
  Then the error is the not-found kind
  And the error carries order id "ord-404"

Scenario: a rate-limited call still reads as the README string
  Given the API answers every request with 429 and Retry-After 30
  When the developer calls GetOrder for "ord-1"
  Then the error's text is "rate limit exceeded"
  And the error is the rate-limited kind
  And the error carries a wait of 30 seconds
```

The unhappy scenario is the README string case: a string that stops
matching silently breaks existing callers' branches (owner, t37).

## Architecture

| Decision | Who decided |
|---|---|
| A failure gets an identity only for these three kinds, because callers handle each differently. | failure-identity#give-failure-identity; owner's list in the first prompt |
| Identity is a type checked with `errors.As`, carrying its values as data. | failure-identity#compare-identity-not-text (t55) |
| Keeping the README text and adding a type is an additive change, shipped directly. | grow-dont-break#classify-additive-or-subtractive, grow-dont-break#apply-additive-directly (t66) |
| Error text stays exactly the README string. | Owner (t8, t43); breaks failure-identity#message-for-the-fixer by the owner's decision (t69) |
| The client turns the status and body into the type, so custom transports need no change. | failure-identity#translate-at-entry (t60) |
| A 429 with no readable `Retry-After` gives `RetryAfter` 0, meaning unknown. | Owner (t98) |
| Cut: one vertical slice per kind, in the order not found, rate limited, invalid input. | thin-vertical-slice#one-slice-not-split, case 1 (kinds are parts) (t79); order is the session's pick, owner deferred (t93) |

## Stories

### Tell a missing order apart in code

Slice 1, vertical.

As an outside developer whose order may have been removed, I need a missing
order told apart from other failures in code, so that my code can treat
that order as absent.

Acceptance:

```gherkin
Scenario Outline: a missing order is told apart in code
  Given no order "ord-404" exists
  When the developer calls <call> for "ord-404"
  Then the error is a NotFoundError with OrderID "ord-404"
  And the error's text is "order not found"

  Examples:
    | call        |
    | GetOrder    |
    | UpdateOrder |
    | CancelOrder |
```

- The stand-in caller module checks that `err.Error() == "order not found"`
  for a missing order, and the check passes.
- The contract tests check the 404 against the OpenAPI spec.
- The README's errors section shows how to check `orders.NotFoundError`
  with `errors.As`, and says the text stays "order not found".
- The changelog and the release note announce `orders.NotFoundError`.

Black-box: the GetOrder row, the epic's happy path.

### Tell a rate limit apart in code, with its wait

Slice 2, vertical.

As an outside developer whose calls get rate-limited, I need a rate limit
told apart in code with the API's wait, so that my code can wait that long
before trying again.

Acceptance:

```gherkin
Scenario Outline: a rate-limited call is told apart in code
  Given the API answers every request with 429 and Retry-After 30
  When the developer calls <call>
  Then the error is a RateLimitError with RetryAfter 30 seconds
  And the error's text is "rate limit exceeded"

  Examples:
    | call           |
    | GetOrder       |
    | ListOrders     |
    | ListOrdersPage |
    | CreateOrder    |
    | UpdateOrder    |
    | CancelOrder    |

Scenario: a rate limit with no wait given
  Given the API answers every request with 429 and no Retry-After
  When the developer calls GetOrder for "ord-1"
  Then the error is a RateLimitError with RetryAfter 0
  And the error's text is "rate limit exceeded"
```

- The stand-in caller module checks that
  `err.Error() == "rate limit exceeded"` for a rate-limited call, and the
  check passes.
- The contract tests check the 429 and its `Retry-After` header against
  the OpenAPI spec.
- The README's errors section documents `orders.RateLimitError`, including
  that `RetryAfter` 0 means the API gave no wait.
- The changelog and the release note announce `orders.RateLimitError`.

Black-box: the GetOrder row of the outline, the epic's unhappy path.

Depends on: Tell a missing order apart in code; Fetch my orders one page at
a time.

### Tell invalid input apart in code

Slice 3, vertical.

As an outside developer sending order requests, I need a rejected request
told apart in code, so that my code can send it back for correction instead
of retrying it.

Out of scope: the list of wrong fields, which Epic 3 adds.

Acceptance:

```gherkin
Scenario Outline: a rejected request is told apart in code
  Given the API answers <call> with 422
  When the developer calls <call>
  Then the error is an InvalidInputError
  And the error's text is "invalid request"

  Examples:
    | call        |
    | CreateOrder |
    | UpdateOrder |
```

- The stand-in caller module checks that `err.Error() == "invalid request"`
  for a rejected request, and the check passes.
- The README's errors section documents `orders.InvalidInputError`.
- The changelog and the release note announce `orders.InvalidInputError`.

Black-box: none.

Depends on: Tell a rate limit apart in code, with its wait.

---

# Epic 3: See every wrong field of a rejected request

As an outside developer sending an order request, I need to see every field
that was wrong, so that I can fix all of them in one go.

Exit test (owner, t11): a caller can read every wrong field of a rejected
request from the error in one go.

Out of scope: changes to the REST API itself (owner, t9).

## Verification

Entry point: `(*orders.Client).CreateOrder` and `(*orders.Client).UpdateOrder`.
Observed: the `InvalidInputError` returned and its `Problems`. Stubbed: the
orders REST API.

API fact (owner, t29): invalid input comes back as 422 with
`{"errors":[{"field":"…","message":"…"}, …]}`.

What the developer does next with each field problem: they show it to their
own user against that field, so each carries the API's field path and its
message (owner, t35).

Black-box pair (owner approved, t48; unhappy chosen by the owner, t45):

```gherkin
Scenario: every wrong field of a rejected order is readable
  Given the API answers a create with 422 and the body
    {"errors":[{"field":"shipping.address.zip","message":"must be 5 digits"},
               {"field":"items[0].quantity","message":"must be greater than 0"}]}
  When the developer calls CreateOrder with zip "1234" and quantity 0
  Then the error lists "shipping.address.zip" with "must be 5 digits"
  And the error lists "items[0].quantity" with "must be greater than 0"

Scenario: a rejection that names no fields is still invalid input
  Given the API answers a create with 422 and the body {"errors":[]}
  When the developer calls CreateOrder
  Then the error is the invalid-input kind
  And the error's text is "invalid request"
  And the error lists no field problems
```

## Architecture

| Decision | Who decided |
|---|---|
| One rejected request reports one `InvalidInputError` listing every problem. | failure-identity#split-by-what-caller-acts-on (t62) |
| Each problem is `orders.FieldProblem{Field, Message}`, the API's values unchanged, in the API's order. | Owner (t35, t56) |
| Adding `Problems` to `InvalidInputError` is additive and ships directly. | grow-dont-break#apply-additive-directly |
| A 422 whose body isn't the `errors` shape gives no field problems. | Owner's t45, applied (t96) |
| One slice. | thin-vertical-slice#one-slice-not-split, case 4 (t80) |

## Stories

### Read every wrong field of a rejected order

Slice 1, the walking skeleton.

As an outside developer sending an order request, I need every wrong field
of a rejected request with the API's message, so that I can fix all of
them in one go.

Acceptance:

```gherkin
Scenario: every wrong field of a rejected order is readable
  Given the API answers a create with 422 and the body
    {"errors":[{"field":"shipping.address.zip","message":"must be 5 digits"},
               {"field":"items[0].quantity","message":"must be greater than 0"}]}
  When the developer calls CreateOrder with zip "1234" and quantity 0
  Then the error lists "shipping.address.zip" with "must be 5 digits"
  And the error lists "items[0].quantity" with "must be greater than 0"

Scenario: an update's wrong fields are readable too
  Given the API answers an update of "ord-1" with 422 and the body
    {"errors":[{"field":"items[0].quantity","message":"must be greater than 0"}]}
  When the developer calls UpdateOrder for "ord-1" with quantity 0
  Then the error lists "items[0].quantity" with "must be greater than 0"

Scenario: a rejection that names no fields is still invalid input
  Given the API answers a create with 422 and the body {"errors":[]}
  When the developer calls CreateOrder
  Then the error is the invalid-input kind
  And the error's text is "invalid request"
  And the error lists no field problems
```

- The problems are listed in the order the API lists them.
- The contract tests check the 422 `errors` body against the OpenAPI spec.
- The README's errors section documents `InvalidInputError.Problems` and
  `orders.FieldProblem`.
- The changelog and the release note announce them.

Black-box: the first and third scenarios, the epic's pair.

Depends on: Tell invalid input apart in code.

---

# Epic 4: Ride out rate limits

As an outside developer whose calls get rate-limited, I need a transport
that retries with backoff when the API rate-limits, so that I can ride out
rate limits without writing my own retry loop.

Exit test (owner, t12): callers can use a transport that retries with
backoff on rate limits. Their existing custom transports still compile, and
their recorded-response tests still pass unchanged.

Out of scope:
- Retrying anything other than a 429, such as network failures or 5xx
  answers (first prompt: "retries with backoff when the API rate-limits";
  t20, t87).
- Changes to the REST API itself (owner, t9).

## Verification

Entry point: calls on an `orders.Client` built with the retrying
transport. Observed: what the call returns, and the requests and bodies the
stand-in API received. Stubbed: the orders REST API.

What the developer gets back: the response after the limits are ridden
out, used as any response. Or, after giving up, the rate-limited error,
handled as in Epic 2.

Time (time-in-tests#how-tests-get-times):
- The backoff delay is a computation, tested with the times passed in as
  data (t19).
- The retry sequence (5 attempts, at least `Retry-After`, never past the
  deadline) unfolds over time. It is unit-tested with a clock the test
  moves forward, passed in where the retrying transport is built inside
  the module (time-in-tests#controlled-clock-as-collaborator).
- No clock is exported. The black-box pair uses a stand-in API answering
  `Retry-After: 0`, on the real clock. The session's pick, owner deferred:
  intentionally-public#promote-on-concrete-need (t44, t50).

Black-box pair (owner approved, t49):

```gherkin
Scenario: a create rides out two rate limits
  Given the API answers the first two creates with 429 and Retry-After 0
  And the API accepts the third create as order "ord-7"
  When the developer calls CreateOrder through the retrying transport
  Then order "ord-7" is returned
  And the API received the same request body on all three attempts

Scenario: a create still rate-limited after five attempts gives up
  Given the API answers every create with 429 and Retry-After 0
  When the developer calls CreateOrder through the retrying transport
  Then the error's text is "rate limit exceeded"
  And the API received 5 requests
```

## Architecture

| Decision | Who decided |
|---|---|
| `Replay(*http.Request) (*http.Request, error)` goes on a new interface, `orders.ReplayTransport`, which embeds `orders.Transport`. Existing implementers keep satisfying `orders.Transport`. | grow-dont-break#add-new-alongside-old (t63); the name is the session's pick, owner deferred, per domain-first-packaging#exports-extend-package-name (t82, t91) |
| `orders.Client` keeps accepting `orders.Transport`. | grow-dont-break#add-new-alongside-old (t64) |
| The library's HTTP and recorded-response transports gain `Replay`. | grow-dont-break#apply-additive-directly (t65) |
| The retrying transport wraps any `orders.ReplayTransport`: HTTP, recorded-response, or a caller's own once they add `Replay`. | Owner (t86) |
| It retries only 429 answers. | First prompt: "retries with backoff when the API rate-limits" (t20) |
| It gives up after 5 attempts or at the caller's deadline, whichever comes first. | Owner (t38) |
| It gives up when the next wait would reach the deadline. | Owner's t38 ("never wait past the deadline"), applied (t97) |
| The wait before attempt n+1 is the larger of `Retry-After` and 100 ms × 2^(n−1). With no `Retry-After`, it is the backoff alone. | Owner (t85, t98) |
| The wait is a pure function of the attempt, `Retry-After` and the time left. | compute-or-coordinate#logic-apart-from-collaborators (t59) |
| On giving up, it returns the last 429 response unchanged, and the client turns that into `RateLimitError`. | failure-identity#translate-at-entry (t61) |
| One slice. | thin-vertical-slice#one-slice-not-split, case 4 (t80) |

## Stories

### Ride out rate limits without my own retry loop

Slice 1, the walking skeleton.

As an outside developer whose calls get rate-limited, I need a transport
that retries with backoff when the API rate-limits, so that I can ride out
rate limits without writing my own retry loop.

Acceptance:

```gherkin
Scenario: a create rides out two rate limits
  Given the API answers the first two creates with 429 and Retry-After 0
  And the API accepts the third create as order "ord-7"
  When the developer calls CreateOrder through the retrying transport
  Then order "ord-7" is returned
  And the API received the same request body on all three attempts

Scenario: a create still rate-limited after five attempts gives up
  Given the API answers every create with 429 and Retry-After 0
  When the developer calls CreateOrder through the retrying transport
  Then the error's text is "rate limit exceeded"
  And the API received 5 requests

Scenario: a server failure is not retried
  Given the API answers a create with 500
  When the developer calls CreateOrder through the retrying transport
  Then the API received 1 request

Scenario Outline: the wait before the next attempt
  Given the API has answered attempt <n> of a create with 429 and Retry-After <ra>
  And the caller's deadline is <left> away
  When the developer's CreateOrder goes on through the retrying transport
  Then <outcome>

  Examples:
    | n | ra   | left   | outcome                                                  |
    | 1 | 0 s  | 60 s   | attempt 2 is sent 100 ms later                           |
    | 2 | 0 s  | 60 s   | attempt 3 is sent 200 ms later                           |
    | 4 | 0 s  | 60 s   | attempt 5 is sent 800 ms later                           |
    | 1 | 2 s  | 60 s   | attempt 2 is sent 2 s later                              |
    | 2 | none | 60 s   | attempt 3 is sent 200 ms later                           |
    | 5 | 0 s  | 60 s   | the call returns "rate limit exceeded" with no attempt 6 |
    | 1 | 10 s | 5 s    | the call returns "rate limit exceeded" with no attempt 2 |
    | 1 | 0 s  | 101 ms | attempt 2 is sent 100 ms later                           |
    | 1 | 0 s  | 100 ms | the call returns "rate limit exceeded" with no attempt 2 |
    | 3 | 0 s  | none   | attempt 4 is sent 400 ms later                           |
```

- The library's HTTP transport and recorded-response transport satisfy
  `orders.ReplayTransport`.
- The stand-in caller module's type implementing only `orders.Transport`
  still compiles, and `orders.Client` accepts it.
- The HTTP and retrying transports pass the shared transport suite.
- The README has a section on the retrying transport and
  `orders.ReplayTransport`, saying a caller's own transport needs `Replay`
  to be wrapped.
- The changelog and the release note announce the retrying transport and
  `orders.ReplayTransport`.

Black-box: the first two scenarios, the epic's pair.

Constraints:
- The retrying transport keeps no state between requests, so concurrent
  calls never share an attempt count.

Notes: the retry sequence's rows are proven with a clock the unit test
moves forward, passed in where the transport is built inside the module.
The black-box pair runs on the real clock with `Retry-After: 0`.

---

# Dependency summary

- List every order of a large account through ListOrders without timing out
  → Fetch my orders one page at a time.
- Tell a missing order apart in code → Tell a rate limit apart in code,
  with its wait → Tell invalid input apart in code → Read every wrong
  field of a rejected order.
  - These four run in sequence because they edit the same classification
    function.
- Tell a rate limit apart in code, with its wait also depends on Fetch my
  orders one page at a time, for its `ListOrdersPage` row.
- Ride out rate limits without my own retry loop depends on nothing, and
  can run in parallel with every other story.
- Stories that run in parallel touch CHANGELOG.md and README.md only in
  their own entries and sections.
- Releases: each epic ships in its own minor release, once its last story
  lands (t74). Each release note names the issue tracker (t89).
