# orders-go: paging, errors callers can check, and a retry transport

Module `github.com/ourco/orders-go`, package `orders`. Three epics in the order the owner set (t1): A first because large accounts fail today, then B, then C.

What is true after all three ship (owner, t2): large accounts can list all their orders page by page without timing out, callers can check errors in code without their string matching breaking, and the retry transport ships without breaking anyone's own transports or recorded-response tests.

## How decisions are attributed

Every decision below names who made it:

- **Owner (tN)**: the owner's answer in thread tN.
- **Rule `<strategy>#<id>` (tN)**: a strategy step that settles it, stated in thread tN. The owner raised no objection.
- **Session's pick (tN)**: a builder's choice that leaves callers able to do the same things, stated in thread tN.
- **Session's pick, owner deferred (tN)**: the owner handed the decision back.

## Facts about the library today (owner's answers)

| Fact | Source |
|------|--------|
| One package `orders` holds the client, the `Transport` interface, the HTTP transport and the recorded-response transport | Owner (t5) |
| `Transport` has one method: `Do(ctx, *http.Request) (*http.Response, error)`. The retry transport needs `RetryAfter(*http.Response) time.Duration` | Owner (t6) |
| The recorded-response transport matches on method and full URL, query included. Callers keep recordings as JSON files under their own `testdata/`, one per request/response pair, holding status, headers and body | Owner (t7, t84) |
| Errors are the library's own text. Callers match on the README strings `orders: not found`, `orders: rate limited` and `orders: invalid request: <api message>`. `<api message>` is the 422 body's top-level `message`, exactly as sent | Owner (t8, t83) |
| The API pages with query params `cursor` and `limit` (default 100, max 500). The response's `next_cursor` is empty on the last page. The unpaged endpoint stays until our major version next September | Owner (t9) |
| Not found is 404. Rate limited is 429 with `Retry-After` in seconds. Invalid input is 422 with `{"message": "...", "errors":[{"field":"...","message":"..."}]}` | Owner (t10, t83) |
| Client methods: `GetOrder`, `CreateOrder`, `UpdateOrder`, `CancelOrder`, `ListOrders`. The first three after `GetOrder` write | Owner (t11) |
| The API is released by another team on its own pipeline and publishes an OpenAPI spec | Owner (t12) |
| The API rejects a 429 request before acting on it. There is no idempotency key | Owner (t85) |
| `go.mod` declares `go 1.22` | Owner (t13) |
| About 300 importers, reachable only through release notes and the changelog | Owner (t25) |

## Shared design (all three epics)

### Verification

| Decision | Who decided |
|----------|-------------|
| Black-box tests drive the client's exported API from an external test package (`package orders_test`) | Rule `testing__black-box-integration#enter-through-public-interface` (t14) |
| The orders REST API is stubbed by a local `httptest` server. The client runs for real through its HTTP transport, not the recorded one, which would skip the HTTP layer | Rule `testing__black-box-integration#real-inside-stub-outside` (t15) |
| Each test observes what the client returns to the caller and the requests the stub server received | Session's pick, from t15 (t16) |
| Black-box tests are written in Go | Prompt: "We publish a Go client library" (t17) |
| Unit tests use Go's standard `testing` package under `go test` | Session's pick: the language's own harness (t18) |
| One shared compliance suite runs against the HTTP, recorded-response and retrying transports | Rule `compliance-test-suites#two-implementations-one-contract` (t19) |
| Each epic has one happy and one unhappy black-box scenario | Rule `testing__black-box-integration#one-happy-one-unhappy` (t20) |
| Consumer contract tests cover only the endpoints, query parameters, fields and statuses the client uses | Rule `testing__contract#identify-what-you-use` (t38) |
| Those expectations run against the stub server | Rule `testing__contract#tests-against-stub` (t39) |
| They are checked against the API's published OpenAPI spec | Rule `testing__contract#validate-against-artifact` (t40) |
| Provider side: the last release's tests of public behaviour (exact error strings and `ListOrders` results included) run unchanged, and CI compares exported identifiers against the last release tag. Inviting importers to contribute tests was rejected because they can't be reached directly | Owner (t25) |
| The module stays on `go 1.22`. Raising it would make importers supply a newer toolchain, a subtractive change that waits for the major version. 1.23's range-over-func iterators are not used | Rule `grow-dont-break#classify-additive-or-subtractive`, owner deferred (t13, t37) |

### Architecture

| Decision | Who decided |
|----------|-------------|
| Everything stays in the one package `orders` | `domain-first-packaging`, SKIP WHEN: "a single-purpose library" (t41) |
| No part writes data another part reads, so no owner needs choosing | Rule `boundary-communication#find-shared-data` (t69) |
| Translating a status and body into an error, parsing a page, and working out the wait before a retry are computations, kept apart from the code that sends requests and sleeps | Rule `compute-or-coordinate#logic-apart-from-collaborators` (t68) |
| The three transports share only the `Transport` interface, and nothing is extracted from them | Rule `earned-abstraction#evaluate-at-three` (t70) |
| The library stores nothing between calls, so it has no event to store before acting | Prompt: "import it to call our public REST API" (t71) |
| No date or time of day is computed. Waits are durations measured with a monotonic clock | Rule `utc-computation#convert-to-utc-on-entry` (t72) |
| Each epic ships in its own minor release | Rule `many-more-much-smaller-steps#shared-rollback-fate` (t73) |
| No flags. Every change is a method, type or transport that callers opt into | Rule `flag-your-changes#decide-what-needs-flag` (t74) |
| Before tagging, the signal that a release would break callers is the frozen tests and the exported-API comparison failing CI | Rule `dont-fly-blind#no-failure-signals` (t75) |
| The status-to-error translation, the wait computation and the page parser stay unexported. Only the names listed in each epic are exported | Rule `intentionally-public#default-unexported` (t76) |
| The reasons for the deprecation and for freezing the error text live in this file. Doc comments say what replaces what | Rule `say-it-once#feature-reasoning-in-design-doc` (t77) |
| No epic needs a slice 0: everything is new code behind wiring that already exists | Rule `thin-vertical-slice#needs-slice-zero` (t78) |

Shared contracts that parallel work would collide on:

- **Error types and texts.** They are defined in Epic B and used by A and C.
- **The order of the work.** All stories run in sequence (see the dependency summary). A and B both edit the client's response path, and C's slices all edit the retry wait.

---

## Epic A: list a large account's orders without timing out

As a developer whose service lists orders through the client, I need to read a large account's orders page by page, so that my listing finishes instead of timing out. (Owner, t81)

Out of scope (owner, t4):
- No changes to the REST API server or its pagination contract. The client uses the API as it is.
- Only the orders resource. Other resources the module may cover are left alone.

### Verification

- Entry point: the exported methods `Client.ForEachOrder`, `Client.ListOrdersPage` and `Client.ListOrders`, driven from `package orders_test` (t14).
- Observed: the orders handed to the caller, the returned page or error, and the requests the stub API received (t16).
- Stubbed: the orders REST API, as an `httptest` server serving pages and recording requests (t15).
- What the developer does next with each order: processes it as it arrives, without holding them all (owner, t26).
- What the developer does next with the cursor: passes it back for the next page, sometimes in a later run, so it is a string they can store (owner, t27).
- Unhappy path: the top failure is a listing that fails partway and leaves a partial list that looks complete (owner, t33).
- Contract tests: A1 adds the list request (`cursor`, `limit`) and the response's `next_cursor`, checked against the OpenAPI spec (t38–t40).
- Unit tests: Go `testing` (t18). All tests are deterministic, so one run each.

```gherkin
Scenario: a large account lists all its orders page by page
  Given account A has 250 orders in the orders API
  And the API serves 100 orders per page
  When the developer lists all orders of A
  Then the developer receives A's 250 orders, each once
  And the API received 3 list requests
  And each request after the first carried the cursor the page before returned

Scenario: a page that fails partway ends the listing with an error
  Given account A has 250 orders in the orders API
  And the API serves at most 100 orders per page
  And the API's cursor after A's first page is "c2"
  And the API answers the request with cursor "c2" with status 500
  When the developer lists all orders of A
  Then the developer's function received A's first 100 orders
  And the listing returns an error whose text holds "c2"
```

The happy scenario: owner approved (t35). The unhappy scenario: owner's pick (t33).

### Architecture

| Decision | Who decided |
|----------|-------------|
| `ListOrders(ctx)` keeps sending today's unpaged request unchanged. Paging inside it would change the URL, and callers' recordings, matched on the full URL, would stop matching | Owner's fact (t7), stated as a call (t42) |
| Page-by-page listing is a new method, `Client.ListOrdersPage(ctx, cursor, limit)`, returning `orders.Page` | Rule `grow-dont-break#add-new-alongside-old` (t43) |
| `orders.Page` holds `Orders` and `NextCursor`. `NextCursor` is empty on the last page | Owner's fact (t9), stated as a call (t44) |
| `ListOrdersPage` sends no `limit` when the limit is 0, so the API's default of 100 applies. Any other limit is sent unchanged, and the API enforces its 500 maximum | Owner (t86), stated as a call (t96) |
| Listing everything is a new method, `Client.ForEachOrder(ctx, fn func(orders.Order) error) error`, which fetches one page at a time and always asks for 500. It takes a function and returns an error, rather than an iterator whose `Err()` is easy to skip, because a silent partial list would make things worse | Owner (t33, t86), stated as a call (t45) |
| `ForEachOrder` stops at the first failed page, or the first error `fn` returns, and returns that error | Owner (t33), stated as a call (t46) |
| `ForEachOrder` adds the failed page's cursor to the error's message and keeps its identity | Rule `failure-identity#translate-at-entry` (t59) |
| `ListOrders` gets a `// Deprecated:` doc comment naming `ForEachOrder` and `ListOrdersPage` | Rule `grow-dont-break#deprecate-external-contracts` (t47) |
| `ListOrders` is removed in next September's major version, the release in which the API drops the unpaged endpoint | Owner (t9), stated as a call (t48) |
| The deprecation and the removal date are announced in the changelog and release notes | Owner (t25), stated as a call (t49) |
| The frozen tests and the exported-API CI check land in the deprecation story | Rule `dont-fly-blind#no-failure-signals` via t75 (t103) |
| Cut by part: listing everything (slice 1, vertical), one page at a time (slice 2, vertical), the deprecation notice (slice 3, vertical). Listing everything comes first because it is the most wanted | Rule `thin-vertical-slice#one-slice-not-split`, case 1, with the owner's ranking (t33) (t79) |

Why `ListOrders` is deprecated rather than changed: it returns every order at once and times out for large accounts. Changing what it sends would break the recordings callers replay in their own tests. So it keeps working unchanged, beside its replacements, until the major version batches its removal with the API's removal of the unpaged endpoint (`grow-dont-break#deprecate-external-contracts`, `grow-dont-break#announce-major-break`).

### Stories

#### List every order of a large account without timing out

Slice 1, the walking skeleton.

As a developer whose service lists orders through the client, I need every order of an account handed to me one page at a time, so that listing a large account finishes instead of timing out.

Acceptance:

```gherkin
Background:
  Given account A has 250 orders in the orders API
  And the API serves at most 100 orders per page
  And the API's cursor after A's first page is "c2"

Scenario: a large account lists all its orders page by page
  When the developer lists all orders of A
  Then the developer's function receives A's 250 orders, each once
  And the API received 3 list requests, each asking for 500 orders
  And each request after the first carried the cursor the page before returned

Scenario: a page that fails partway ends the listing with an error
  Given the API answers the request with cursor "c2" with status 500
  When the developer lists all orders of A
  Then the developer's function received A's first 100 orders
  And the listing returns an error whose text holds "c2"

Scenario: the developer's function stops the listing
  Given the developer's function fails on A's 30th order with "disk full"
  When the developer lists all orders of A
  Then the listing returns an error whose text holds "disk full"
  And the API received 1 list request
```

- Listing an account with no orders never calls the developer's function, returns no error, and sends 1 list request.
- `ForEachOrder`'s doc comment says it stops at the first failed page or the first error the function returns, and returns that error.

Black-box: the first two scenarios (the epic's pair).

Constraints:
- `ForEachOrder` holds at most one page of orders in memory at a time.

#### Read one page of orders and continue from it later

Slice 2.

As a developer whose service lists orders through the client, I need one page and its cursor, so that a later run can continue where this one stopped.

Acceptance:

```gherkin
Background:
  Given account A has 150 orders in the orders API
  And the API serves at most 100 orders per page
  And the API's cursor after A's first page is "c2"

Scenario: the first page with the API's default size
  When the developer lists a page of A with no cursor and limit 0
  Then the page holds A's first 100 orders
  And the page's next cursor is "c2"
  And the API received a list request with no cursor and no limit

Scenario: a later run continues from a stored cursor
  When the developer lists a page of A from cursor "c2" with limit 100
  Then the page holds A's orders 101 to 150
  And the page's next cursor is ""
  And the API received a list request with cursor "c2" and limit 100
```

Black-box: none.

Depends on: List every order of a large account without timing out.

#### Tell ListOrders callers what replaces it before it is removed

Slice 3.

As a developer whose service calls `ListOrders`, I need to learn what replaces it and when it goes, so that I can move before the major version removes it.

Acceptance:

```gherkin
Scenario: a recording made with the last release still replays
  Given a recording of ListOrders for account A made with the last release, holding 3 orders
  When the developer calls ListOrders for A through the recorded-response transport
  Then the developer receives A's 3 orders
```

- `ListOrders`'s doc comment has a `Deprecated:` paragraph naming `ForEachOrder`, `ListOrdersPage` and removal in next September's major version.
- The changelog entry and the release notes for this release say `ListOrders` is deprecated, name `ForEachOrder` and `ListOrdersPage` as its replacements, and say it is removed in next September's major version.
- CI fails when an exported identifier in the last release tag is removed or changed.
- The last release's tests of public behaviour run unchanged in CI.

Black-box: a recording made with the last release still replays.

Depends on: Read one page of orders and continue from it later.

---

## Epic B: tell failures apart in code

As a developer whose service calls the orders API through the client, I need to tell failures apart in code, so that I can handle each one without matching on message text. (Owner, t81)

Out of scope:
- No retrying of rate-limited calls here. Callers only recognise them; retrying is Epic C (owner, t4).
- No changes to the REST API server (owner, t4).
- Only the orders resource (owner, t4).

### Verification

- Entry point: every exported client method, driven from `package orders_test` (t14).
- Observed: the error returned (its type, checked with `errors.As`, its fields and its `Error()` text) and the requests the stub API received (t16).
- Stubbed: the orders REST API, as an `httptest` server answering 404, 429 and 422 (t15).
- What the developer does next with each kind of error (owner, t28–t31):
  - Not found: treats the order as absent, using the order ID it carries.
  - Rate limited: waits as long as the API asked, then retries, so it carries that wait.
  - Invalid input: passes each field problem back to whoever sent the input.
  - Each field problem: maps the API's field name to their own input and shows the message beside it.
- Unhappy path: the top failure is a caller who matches today's text no longer matching it (t2, stated as a call in t24).
- Contract tests: each story adds what it reads (404, then 429 with `Retry-After`, then the 422 body's `message` and `errors[].field`/`errors[].message`), checked against the OpenAPI spec (t38–t40).
- Unit tests: Go `testing` (t18). The status-and-body-to-error translation is a table test of one unexported function. All tests are deterministic, so one run each.

```gherkin
Scenario: an order refused for two fields tells the developer both
  Given the API refuses the next new order as invalid
  And the refusal names field "quantity" with message "must be at least 1"
  And the refusal names field "currency" with message "unknown currency"
  When the developer creates an order
  Then the error is an invalid-request error
  And it lists field "quantity" with message "must be at least 1"
  And it lists field "currency" with message "unknown currency"

Scenario: a caller matching today's text still matches
  Given order "order-42" does not exist in the orders API
  When the developer gets order "order-42"
  Then the error's text is "orders: not found"
```

The happy scenario: owner approved (t82). The unhappy scenario: from t2, stated as a call (t24).

### Architecture

| Decision | Who decided |
|----------|-------------|
| Not found, rate limited and invalid input each get an identity. Other failures don't, because no caller handles them differently | Rule `failure-identity#give-failure-identity` (t50) |
| Callers check each identity with `errors.As` on an exported error type. There are no sentinels as well, because that would give two ways to check one thing | Rule `failure-identity#compare-identity-not-text` (t51) |
| `orders.NotFoundError` carries `OrderID` | Owner (t28), stated as a call (t52) |
| `orders.RateLimitedError` carries `RetryAfter`, a `time.Duration` read from the `Retry-After` header | Owner (t29), stated as a call (t53) |
| A 429 with no usable `Retry-After` gives `RetryAfter` 0 | Session's pick: zero is Go's "not given" (t95) |
| `orders.InvalidRequestError` carries `Fields`, a list of `orders.FieldProblem`. It is one failure listing every problem, because the caller rejects the request as a whole | Rule `failure-identity#split-by-what-caller-acts-on` (t54) |
| `orders.FieldProblem` holds `Field` and `Message` exactly as the API sent them, in the API's order | Owner (t31), stated as a call (t55) |
| Every existing method returns errors whose `Error()` is exactly today's README string | Owner (t2), stated as a call (t24, t56) |
| `InvalidRequestError.Error()` is `orders: invalid request: ` followed by the 422 body's top-level `message`. Per-field messages stay out of the text | Owner (t83), stated as a call (t97) |
| Messages that name the values involved (`failure-identity#message-for-the-fixer`) wait for the major version | Rule `grow-dont-break#deprecate-external-contracts` (t57) |
| The client turns the HTTP status and body into these errors at the point where the response enters | Rule `failure-identity#translate-at-entry` (t58) |
| Each method's doc comment names the error types it can return | Rule `failure-identity#compare-identity-not-text` (t60) |
| Cut by kind: not found (slice 1, vertical), rate limited (slice 2, vertical), invalid input (slice 3, vertical) | Rule `thin-vertical-slice#one-slice-not-split`, case 1 (t80) |
| Order of the slices: not found, then rate limited, because Epic C builds on it, then invalid input | Session's pick, owner deferred (t90, t92) |

Why the error text is frozen: callers branch on the README strings today. Changing a value consumers use for logic is subtractive, so the identity is added beside the unchanged text (`grow-dont-break#add-new-alongside-old`). Richer messages are batched into the major version.

### Stories

#### Tell a missing order apart from other failures

Slice 1, the walking skeleton.

As a developer whose service calls the orders API through the client, I need to recognise a missing order in code, so that I can treat it as absent without matching on text.

Acceptance:

```gherkin
Scenario Outline: a missing order is a not-found error
  Given order "order-42" does not exist in the orders API
  When the developer <action> order "order-42"
  Then the error is a not-found error for order "order-42"
  And the error's text is "orders: not found"

  Examples:
    | action  |
    | gets    |
    | updates |
    | cancels |
```

- The README's Errors section shows checking `errors.As` with `*orders.NotFoundError` beside the string `orders: not found`, which it keeps.
- The doc comments of `GetOrder`, `UpdateOrder` and `CancelOrder` name `*orders.NotFoundError`.

Black-box: the `gets` row (the epic's unhappy scenario).

Depends on: Tell ListOrders callers what replaces it before it is removed.

#### Know a call was rate limited and how long to wait

Slice 2.

As a developer whose service calls the orders API through the client, I need to recognise a rate-limited call with the wait the API asked for, so that I retry after that wait without matching on text.

Acceptance:

```gherkin
Scenario Outline: a rate-limited call carries the API's wait
  Given the API answers the next request with status 429 and Retry-After "30"
  When the developer <action>
  Then the error is a rate-limited error with a wait of 30 seconds
  And the error's text is "orders: rate limited"

  Examples:
    | action                   |
    | gets order "order-42"    |
    | creates an order         |
    | updates order "order-42" |
    | cancels order "order-42" |
    | lists orders of A        |
    | lists a page of A        |

Scenario: a rate-limited page ends listing all with a rate-limited error
  Given account A has 250 orders in the orders API
  And the API serves at most 100 orders per page
  And the API answers A's second page with status 429 and Retry-After "30"
  When the developer lists all orders of A
  Then the error is a rate-limited error with a wait of 30 seconds

Scenario: a rate limit with no stated wait
  Given the API answers the next request with status 429 and no Retry-After
  When the developer gets order "order-42"
  Then the error is a rate-limited error with a wait of 0 seconds
```

- The README's Errors section and every method's doc comment name `*orders.RateLimitedError`.

Black-box: none.

Depends on: Tell a missing order apart from other failures.

#### See every field an invalid request got wrong

Slice 3.

As a developer whose service calls the orders API through the client, I need every field problem of a refused request as data, so that I can show each one beside the input it concerns.

Acceptance:

```gherkin
Scenario: an order refused for two fields tells the developer both
  Given the API refuses the next new order as invalid with message "order is invalid"
  And the refusal names field "quantity" with message "must be at least 1"
  And the refusal names field "currency" with message "unknown currency"
  When the developer creates an order
  Then the error is an invalid-request error
  And its first field problem is "quantity" with message "must be at least 1"
  And its second field problem is "currency" with message "unknown currency"
  And the error's text is "orders: invalid request: order is invalid"

Scenario Outline: other refused requests are invalid-request errors
  Given the API refuses the next request as invalid with message "<message>"
  And the refusal names field "<field>" with message "<problem>"
  When the developer <action>
  Then the error is an invalid-request error
  And its only field problem is "<field>" with message "<problem>"
  And the error's text is "orders: invalid request: <message>"

  Examples:
    | action                            | message          | field  | problem        |
    | updates order "order-42"          | order is invalid | status | unknown status |
    | lists a page of A with limit 1000 | request invalid  | limit  | at most 500    |

Scenario: a refusal naming no fields
  Given the API refuses the next new order as invalid with message "order is invalid" and no fields
  When the developer creates an order
  Then the error is an invalid-request error with no field problems
```

- The README's Errors section shows reading `Fields` from `*orders.InvalidRequestError`.

Black-box: the first scenario (the epic's happy scenario).

Depends on: Know a call was rate limited and how long to wait.

---

## Epic C: retry rate-limited calls

As a developer whose service calls the orders API through the client, I need rate-limited calls retried for me, so that a brief rate limit doesn't fail my call. (Owner, t81)

Out of scope:
- No changes to the REST API server (owner, t4).
- Only the orders resource (owner, t4).

### Verification

- Entry point: the exported client methods, built on `orders.RetryingTransport`, driven from `package orders_test` (t14).
- Observed: what the client returns, and the requests the stub API received and when, by the controlled clock (t16).
- Stubbed: the orders REST API, as an `httptest` server answering 429 and 500 (t15).
- Time: the retry schedule unfolds over time, so the black-box tests control the clock (`time-in-tests#how-tests-get-times`, step 3, t21). The clock is passed in where the transport is built, through a test-only `export_test.go`, never an exported option (`time-in-tests#controlled-clock-as-collaborator`, session's pick, t22). The wait before each retry is computed from the attempt number, the reported wait and the time left, passed in as data and unit-tested with no clock (`time-in-tests#clock-in-coordination-only`, t23).
- What the developer does next with the error after the last retry: the same as with any rate-limited error. It is Epic B's `orders.RateLimitedError` (owner, t32).
- Unhappy path: the top failure is a failure other than a rate limit being retried. For a write, that duplicates the order (owner, t34).
- Compliance suite: one shared test function beside `Transport`, with a factory each for the HTTP, recorded-response and retrying transports. It covers `Do`, and `RetryAfter` for transports that implement it (t19). It lands with slice 1 (t102).
- Contract tests: slice 1 adds `Retry-After` on 429, checked against the OpenAPI spec (t38–t40).
- Unit tests: Go `testing` (t18). All tests are deterministic, so one run each.

```gherkin
Scenario: a rate-limited listing succeeds after retries
  Given account A has 3 orders in the orders API
  And the API answers the next 2 requests as rate limited
  When the developer lists all orders of A through the retry transport
  Then the developer receives A's 3 orders
  And the API received 3 list requests

Scenario: a create that fails for another reason is sent once
  Given the developer builds the client on the retry transport around the HTTP transport
  And the API answers the next new order with status 500
  When the developer creates an order
  Then the API received 1 create request
```

The happy scenario: owner approved (t36). The unhappy scenario: owner's pick (t34).

### Architecture

| Decision | Who decided |
|----------|-------------|
| `RetryAfter` goes on a new interface, `orders.RetryAfterTransport`, which embeds `Transport`. `Transport` itself is unchanged, so callers' own transports keep compiling. Adding a method implementers must supply is subtractive | Rule `grow-dont-break#add-new-alongside-old` (t61) |
| Why the interface needs `RetryAfter`: callers' own transports that don't speak HTTP, such as queue or proxy transports, have no header to read, so they report the wait directly | Owner (t91) |
| The HTTP and recorded-response transports implement `orders.RetryAfterTransport`. The recorded one reads the recording's `Retry-After` header | Owner (t6, t84), stated as a call (t62) |
| When the client's transport implements `orders.RetryAfterTransport`, `RateLimitedError.RetryAfter` comes from it | Owner (t91), stated as a call (t94) |
| The retry transport is `orders.RetryingTransport`, wrapping a `Transport` the caller passes in | Rule `domain-first-packaging#exports-extend-package-name` (t63) |
| It retries only 429 answers | Owner (t4, t34), stated as a call (t64) |
| It retries writes as well as reads, because the API rejects a 429 before acting on it | Owner (t85) |
| A retried request resends the same body | Owner (t85), stated as a call (t101) |
| 3 retries by default. Callers set the count with `orders.WithMaxRetries(n)`, where 0 means no retries | Owner (t87), stated as a call (t99) |
| A negative retry count panics when the transport is built | Session's pick: fail loudly on a programmer error (t100) |
| The wait comes from the inner transport's `RetryAfter` when it implements `orders.RetryAfterTransport`, and otherwise from the response's `Retry-After` header | Owner (t91) |
| With no stated wait, the retries wait 1s, 2s and 4s | Owner (t88) |
| A wait that is at least the time left before the context's deadline is given up at once, returning `orders.RateLimitedError` | Owner (t89), stated as a call (t98) |
| A cancelled context stops the wait and returns the context's error | Session's pick: Go's cancellation convention (t66) |
| After its last retry, it returns the final 429 response, which the client turns into `orders.RateLimitedError` | Owner (t32), stated as a call (t65) |
| The recording file format and its matching rule stay as they are | Owner (t2), stated as a call (t67) |
| Cut by part: 429s that state a wait (slice 1, vertical), 429s that state none (slice 2, vertical), wrapping a transport without `RetryAfter` (slice 3, vertical) | Rule `thin-vertical-slice#one-slice-not-split`, case 1 (t93) |

Size reason for the cut: about 650 changed lines uncut, against about 500.

### Stories

#### Retry rate-limited calls after the wait the API asks for

Slice 1, the walking skeleton.

As a developer whose service calls the orders API through the client, I need rate-limited calls retried for me, so that a brief rate limit doesn't fail my call.

Acceptance:

```gherkin
Background:
  Given the developer builds the client on the retry transport around the HTTP transport

Scenario: a rate-limited listing succeeds after retries
  Given account A has 3 orders in the orders API
  And the API answers the next 2 requests with status 429 and Retry-After "2"
  When the developer lists all orders of A
  Then the developer receives A's 3 orders
  And the API received 3 list requests
  And each retry was sent 2 seconds after the request before it

Scenario: a create that fails for another reason is sent once
  Given the API answers the next new order with status 500
  When the developer creates an order
  Then the API received 1 create request

Scenario: a rate-limited create is sent again with the same body
  Given the API answers the next new order with status 429 and Retry-After "1"
  When the developer creates an order for 3 units
  Then the API received 2 create requests for 3 units

Scenario Outline: the retry count is the developer's to set
  Given the retry transport was built with <setting>
  And the API answers every request with status 429 and Retry-After "1"
  When the developer gets order "order-42"
  Then the error is a rate-limited error with a wait of 1 second
  And the API received <requests> requests

  Examples:
    | setting           | requests |
    | no retry count    | 4        |
    | WithMaxRetries(1) | 2        |
    | WithMaxRetries(0) | 1        |

Scenario Outline: a wait past the deadline is not waited for
  Given the developer's context has its deadline 10 seconds away
  And the API answers the next request with status 429 and Retry-After "<wait>"
  When the developer gets order "order-42"
  Then the API received <requests> requests

  Examples:
    | wait | requests |
    | 9    | 2        |
    | 10   | 1        |

Scenario: a cancelled wait sends nothing more
  Given the API answers every request with status 429 and Retry-After "30"
  When the developer gets order "order-42"
  And the developer cancels the context during the wait
  Then the error is the context's cancellation
  And the API received 1 request

Scenario: the developer's own transport reports the wait
  Given the developer builds the retry transport around their own transport that reports a wait of 5 seconds
  And that transport's next answer is a 429 with no Retry-After
  When the developer gets order "order-42"
  Then the retry was sent 5 seconds after the first request
```

- `orders.Transport` still declares only `Do`.
- The README describes `orders.RetryingTransport`, `orders.WithMaxRetries` and `orders.RetryAfterTransport`. It says the interface exists for transports that don't speak HTTP, such as queue or proxy transports, which report the wait directly.

Black-box: the first two scenarios (the epic's pair).

Constraints:
- A retried request is rebuilt from `GetBody`, never from a body the first attempt already read.

Depends on: Know a call was rate limited and how long to wait; List every order of a large account without timing out.

#### Retry rate-limited calls that state no wait

Slice 2.

As a developer whose service calls the orders API through the client, I need rate-limited calls retried for me, so that a brief rate limit doesn't fail my call.

Acceptance:

```gherkin
Scenario: retries without a stated wait double their waits
  Given the developer builds the client on the retry transport around the HTTP transport
  And the API answers every request with status 429 and no Retry-After
  When the developer gets order "order-42"
  Then the retries were sent 1, 2 and 4 seconds after the request before each
  And the error is a rate-limited error with a wait of 0 seconds
```

Black-box: none.

Depends on: Retry rate-limited calls after the wait the API asks for.

#### Retry around my own transport that has no RetryAfter

Slice 3.

As a developer who wrote their own transport, I need the retry transport to work around it unchanged, so that I get retries without rewriting my transport.

Acceptance:

```gherkin
Scenario: the wait is read from the response's Retry-After
  Given the developer builds the retry transport around their own transport with only Do
  And the API answers the next request with status 429 and Retry-After "3"
  When the developer gets order "order-42"
  Then the retry was sent 3 seconds after the first request
```

Black-box: none.

Depends on: Retry rate-limited calls after the wait the API asks for.

---

## Dependency summary

All the work runs in sequence. Stories in the same epic edit the same code path, and B follows A at the owner's ordering (t1).

1. List every order of a large account without timing out
2. Read one page of orders and continue from it later (after 1)
3. Tell ListOrders callers what replaces it before it is removed (after 2). **Epic A's minor release.**
4. Tell a missing order apart from other failures (after 3)
5. Know a call was rate limited and how long to wait (after 4)
6. See every field an invalid request got wrong (after 5). **Epic B's minor release.**
7. Retry rate-limited calls after the wait the API asks for (after 6; it needs 5 and 1, and it shares the error translation with 6)
8. Retry rate-limited calls that state no wait (after 7)
9. Retry around my own transport that has no RetryAfter (after 7). This edits the same wait path as 8, so it runs after 8, not beside it. **Epic C's minor release.**

Nothing runs in parallel. Stories 6 and 7 both edit the client's status-to-error translation: 6 for 422, and 7 so that `RateLimitedError.RetryAfter` takes the transport's reported wait (t94). So 7 runs after 6.
