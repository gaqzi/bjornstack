# `orders` Go client: paging, errors you can check, and a retrying transport

This file holds the design and the stories for three features of the public Go
module whose package callers import as `orders`. Each feature has its own epic
section: the story sentence, what is out of scope, how we verify it, and the
architecture decisions. Its stories follow it. The dependency summary and the
facts to verify against the code are at the end.

Every design decision says who made it:
- A strategy step is cited as `<strategy>#<step>`, or as `<strategy>, <section>`
  for a section without a step id.
- An owner's answer is cited by its thread number (t1, t2, …) from the
  definition session, together with what the owner said.
- "Session's pick" marks a builder's choice made in the session, where any
  answer leaves callers able to do the same things.
- "Session's pick, owner deferred" marks a decision the owner handed back to
  the session.

No code checkout was available for the session (t1). Anything that rests on
the code or the API's behaviour is listed under
[Facts to verify against the code](#facts-to-verify-against-the-code).

---

## What "keep trusting it" means in v1 (applies to all three epics)

The owner's answer t7 defines want 6 and applies to every epic (t2):

- No compile breaks, including for callers who implement `orders.Transport`
  themselves.
- No behaviour changes.
- The error strings listed in the README keep matching exactly.
- `ListOrders(ctx)` stays until the major version next September and is
  removed then, not before.
- Every deprecation and removal is announced ahead of time in the release
  notes and the changelog. These are the only channel to the roughly 300
  importers.

## Shared design decisions

### Verification

| Thread | Decision | Decided by |
|---|---|---|
| t8 | The tests that drive the library are written in Go. | First prompt: "We publish a Go client library" |
| t9 | Black-box tests reach the library only through its exported API, from an external `orders_test` package. | public-api-surface-testing#tests-outside-package |
| t10 | A local HTTP server (`net/http/httptest`) stands in for the orders REST API. The client, its transports and its error mapping run for real. | testing__black-box-integration#real-inside-stub-outside |
| t11 | Unit tests use Go's standard `testing` package with table tests, run by `go test`. | Session's pick: standard, no new dependency |
| t12 | The HTTP transport, the recorded-response transport and the retrying transport (once it lands) all pass one shared behaviour suite, with one factory per transport. | compliance-test-suites#two-implementations-one-contract, compliance-test-suites#shared-test-function |
| t13 | A release fails if the exported API differs incompatibly from the last v1 tag. | testing__contract#failing-contract-blocks-change, with the promise defined by owner t7 |
| t14 | The error strings listed in the README are checked for an exact match against what the library returns. | Owner t7 |
| t15 | The exported API is compared with `gorelease` against the last v1 tag. | Session's pick: standard Go module tooling |
| t16 | The backoff delay is unit-tested by passing the attempt number, the starting delay, the API's wait hint and the current time in as data. | time-in-tests#how-tests-get-times (case 1) |
| t17 | The black-box retry tests supply their own clock where the retrying transport is built. | time-in-tests#how-tests-get-times (case 3), time-in-tests#controlled-clock-as-collaborator |
| t18 | Consumer contract tests cover the API endpoints and fields the library uses. They run against the stub and are checked against the API's published spec if there is one. | Owner t18: "Not the same pipeline. The API team ships separately"; testing__contract#identify-what-you-use, testing__contract#tests-against-stub, testing__contract#validate-against-artifact |

Where each mechanism is first built:
- `gorelease` (t13, t15): A1.
- The README string check (t14): B1.
- The consumer contract tests (t18): A1 for the cursor fields, B1 for the error responses.
- The shared transport suite (t12): C1.

Each epic has one black-box pair, a success and a failure, per boundary
(testing#budget-each-layer,
testing__black-box-integration#one-happy-one-unhappy). Every other rule is
proven in unit tests of the function that holds it (testing#push-tests-down,
testing#layer-by-what-you-verify).

### Architecture

| Thread | Decision | Decided by |
|---|---|---|
| t29 | No new package. The new exports go into the package callers import today, `orders` (owner t55). | domain-first-packaging, SKIP WHEN ("a single-purpose library") |
| t42 | No feature flag. Every new behaviour is a new call, type or transport that callers opt into. | flag-your-changes#decide-what-needs-flag |
| t43 | Each of Epics A, B and C ships in its own minor release. | many-more-much-smaller-steps#shared-rollback-fate |
| t44 | Any structural change ships as its own commit, separate from behaviour changes. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t45 | Nothing turns a time into a date. Retry waits are measured on a monotonic clock. | utc-computation#convert-to-utc-on-entry |
| t46 | Every release must pass the checks in t12, t13, t14 and t18, plus the black-box tests. | dont-fly-blind#no-failure-signals |
| t47 | The backoff function and the error-mapping function stay unexported. | intentionally-public#default-unexported |
| t48 | The only new exports are the ones callers asked for: paging (t3), errors (t4, t23), the retrying transport and its options (t5, t24), and its clock (t67). | intentionally-public#promote-on-concrete-need |
| t49 | Why `ListOrders` is deprecated and why it keeps its single request are written once, in this file's Epic A design. | say-it-once#feature-reasoning-in-design-doc |
| t51 | No slice 0. Everything new sits behind paths already wired. | thin-vertical-slice#needs-slice-zero ("A new implementation behind something already wired is ordinary new code") |
| t2 | There are three epics in one file, because Paging, Errors and the Retrying transport can each be used without the others. | Owner t2: "(i), one file with three epic sections"; thin-vertical-slice#one-slice-not-split (case 1) |
| t83 | The file is named `orders-client-stories.md`. | Session's pick, owner deferred: names the library and the content |

Rule entries with no id: domain-first-packaging, SKIP WHEN.

### Assumptions made in the user's absence

None. The owner was present for the whole session.

### Open decisions for the user

None. Every question was answered or handed back and settled.

---

## Epic A: Paging

As a developer whose account holds many orders, I need to read my orders a
page at a time, so that I can get all of them without the call timing out, as
large accounts are failing today.

This is the change callers want most (owner t3).

After it ships, a large account can list all its orders page by page without
timing out (owner t6).

**Out of scope** (owner t28):
- Removing `ListOrders(ctx)` in v1. That is the job of the major version.
- Any work on the next major version beyond announcing the deprecation.

### Verification

- **Entry point:** `(*orders.Client).ListOrdersPage`, called from `orders_test` (t9).
- **What is observed:** the page returned (its orders and its next cursor), the
  error returned, and the requests the stub API received.
- **What is stubbed:** the orders REST API, by a local HTTP server (t10).
- **What the developer does next with each output** (owner t22):
  - Each order: they process it and move on.
  - The next cursor: they pass it to the next call, or store it and pass it
    back after a restart.

```gherkin
Scenario: a large account lists every order page by page
  Given the orders API holds orders "o-1", "o-2" and "o-3" for the account, two per page
  When the developer lists pages, following each next cursor, until no page is left
  Then the developer has received "o-1", "o-2" and "o-3" in that order
  And the API received one request per page

Scenario: a failed later page is reported, not taken as the end
  Given the orders API holds orders "o-1", "o-2" and "o-3" for the account, two per page
  And the API answers the request for the second page with a server error
  When the developer lists pages, following each next cursor, until no page is left
  Then the developer has received "o-1" and "o-2"
  And the call for the second page returns an error
```

The success scenario was approved by the owner in t27. The owner chose the
failure scenario in t19 from these failures, ranked by harm:
- (a) A later page fails silently, so the caller believes a partial list is
  the whole list. This is a wrong result.
- (b) `ListOrders` changes what it returns. t13 and t14 guard against this.

### Architecture

| Thread | Decision | Decided by |
|---|---|---|
| t70 | The paged call is `(*orders.Client).ListOrdersPage(ctx context.Context, cursor orders.Cursor) (orders.Page, error)`. | domain-first-packaging#exports-extend-package-name |
| t71 | `orders.Page` holds `Orders` and `Next`. An empty `Next` means no page is left. | Session's pick: the zero value means done |
| t72 | `orders.Cursor` is a string type. An empty cursor starts at the first page. | t32 |
| t32 | Only the API decides what a cursor means. The library and callers carry it without reading it. | boundary-communication#single-owner |
| t39 | `ListOrders(ctx)` keeps sending today's single unpaged request. | Owner t7: "No behaviour changes"; this also keeps callers' recorded `ListOrders` responses valid (owner t6, C) |
| t40 | `ListOrders(ctx)` gets a Go `Deprecated:` doc comment naming `ListOrdersPage` and the removal in next September's major version. | grow-dont-break#deprecate-external-contracts, owner t7 |
| t41 | The release that adds paging announces the deprecation in its release notes and the changelog. | Owner t7 |
| t58 | Listing changes nothing in the API and marks no order as handled. The caller's stored cursor is the only record of how far a listing got. The README tells callers to store the next cursor only after they have processed the page's orders, so a restart repeats a page instead of skipping one. | Owner t58: "Agreed" |
| t66 | The library keeps no copy of any order or page between calls. A resumed listing fetches again from the API, starting at the stored cursor. | Session's pick, owner deferred: the API serves each page again from its cursor |
| t60 (a) | Accepted loss: an order cancelled or deleted during a listing may be missing from that listing. | Owner t60: "I accept it" |
| t60 (b) | A stored cursor can expire. The caller gets an invalid-input error whose wrong field is `cursor`, so they know to start the listing again from the beginning. | Owner t60 |
| t60 (c) | Accepted loss: a resumed listing returns what the API holds now from that cursor on. | Owner t60: "I accept it" |
| t63 | `ListOrders(ctx)` is the only list call, so it is the only one that gets paging. | Owner t63 |
| t52 | Epic A is one slice. | thin-vertical-slice#one-slice-not-split (case 4) |
| — | Paging and `ListOrders` share no extracted request-building code. With two cases, the duplication stays. | earned-abstraction#keep-duplication-under-three |

**Why `ListOrders(ctx)` is deprecated:**
- It returns every order in one call, and that call times out for large
  accounts.
- `ListOrdersPage` gives every account all its orders without that limit.
- Removing `ListOrders` from v1 would break about 300 importers. So it stays,
  marked deprecated and announced, until the major version next September
  batches the removal (grow-dont-break#deprecate-external-contracts,
  grow-dont-break#announce-major-break).

**Why `ListOrders(ctx)` keeps its single request:**
- Callers' tests replay a recorded response for that single request.
- Re-implementing `ListOrders` on top of pages would send requests those
  recordings don't hold, and their tests would fail (owner t6 and t7).

### Stories

#### Read all my orders a page at a time, and pick up where I stopped

Slice 1, the walking skeleton.

As a developer whose account holds many orders, I need to list my orders one
page at a time from any cursor I hold, so that I can get all of them without a
call timing out.

Out of scope: changing what `ListOrders(ctx)` sends or returns.

Acceptance:

```gherkin
Background:
  Given the orders API holds orders "o-1", "o-2" and "o-3" for the account, two per page

Scenario: the first page comes back with a cursor to the next
  When the developer lists a page with no cursor
  Then the page holds "o-1" and "o-2"
  And the page has a next cursor
  And the API received one request

Scenario: the last page says no page is left
  Given the developer holds the next cursor from the first page
  When the developer lists a page from that cursor
  Then the page holds "o-3"
  And the page has no next cursor

Scenario: a stored cursor resumes the listing in a new client
  Given the developer stored the next cursor from the first page as text
  And the developer's program restarted with a new client
  When the developer lists a page from the stored cursor
  Then the page holds "o-3"
  And the page has no next cursor

Scenario: a failed later page is reported, not taken as the end
  Given the developer holds the next cursor from the first page
  And the API answers the request for that page with a server error
  When the developer lists a page from that cursor
  Then the call returns an error
  And the page holds no orders
  And the page has no next cursor
```

- An account with no orders gets one page with no orders and no next cursor.
- `ListOrders` has a `Deprecated:` doc comment that names `ListOrdersPage` and
  the removal in next September's major version.
- The README's paging section says to store the next cursor only after the
  page's orders are processed, and says a stored cursor can expire.
- The changelog and the release notes for this release announce that
  `ListOrders(ctx)` is deprecated and will be removed in next September's
  major version.
- `gorelease` against the last v1 tag reports no incompatible change.

Black-box: the epic's pair only.

Constraints:
- `ListOrders(ctx)` sends the same single unpaged request it sends today.
- `orders.Cursor` is passed to the API exactly as received. The library never
  parses or builds one.

Notes:
- This story builds the `gorelease` check (t15) and the consumer contract
  tests for the cursor fields (t18).

---

## Epic B: Errors you can check in code

As a developer calling the orders API, I need errors whose kind my code can
check, so that my code reacts to not found, rate limited and invalid input
without matching message text.

After it ships, callers can check in code whether an error is not found, rate
limited or invalid input, and see every wrong field, without matching strings
(owner t6).

Want 5 is a check on this capability, not a feature of its own: an
invalid-input error lists every wrong field (owner t4).

**Out of scope** (owner t28):
- Error kinds beyond not found, rate limited and invalid input.

### Verification

- **Entry points:** `GetOrder`, `CreateOrder`, `UpdateOrder`, `CancelOrder` and
  `ListOrdersPage` on `*orders.Client`, called from `orders_test` (t9, owner t25).
- **What is observed:** the returned error, checked with `errors.As` against
  each kind and its data, and its text compared with the README's string.
- **What is stubbed:** the orders REST API, by a local HTTP server (t10).
- **What the developer does next with each kind of error** (owner t23):
  - Not found: they treat the order as missing.
  - Rate limited: they wait and retry, so the error carries the wait.
  - Invalid input: they show each wrong field to their own user, so each field
    carries its name, a reason, and the API's code when it sends one.

```gherkin
Scenario: a missing order is reported as not found
  Given the orders API holds no order "order-42"
  When the developer gets order "order-42"
  Then the error is a NotFoundError for "order-42"
  And the error's text is "<README not-found string>"

Scenario: a server error is none of the three kinds
  Given the orders API answers a request for order "order-42" with a server error
  When the developer gets order "order-42"
  Then the error is none of NotFoundError, RateLimitedError and InvalidInputError
  And the error's text is "<README server-error string>"
```

`"<README …>"` marks a string to be copied exactly from the README (see Facts
to verify). The success scenario was approved by the owner in t27. The failure
scenario was agreed by the owner in t20, because a 5xx taken as not found could
lead a caller to create the order twice.

### Architecture

| Thread | Decision | Decided by |
|---|---|---|
| t34 | Each error kind is a new exported type that carries the values callers need as data. | failure-identity#compare-identity-not-text |
| t73 | The not-found error is `orders.NotFoundError` and carries the order ID. | domain-first-packaging#exports-extend-package-name |
| t74 | The invalid-input error is `orders.InvalidInputError` and holds one `orders.FieldProblem` per wrong field. Each has `Field`, `Reason` and `Code`, and `Code` is empty when the API sends none. | Owner t23; domain-first-packaging#exports-extend-package-name |
| t75 | The rate-limited error is `orders.RateLimitedError` and carries `Wait`, the wait the API asked for. `Wait` is zero when the API gives none. | Owner t23 |
| t35 | An invalid-input error is one error that lists every wrong field. | failure-identity#split-by-what-caller-acts-on; owner t4 |
| t36 | The part of the library that calls the API turns HTTP statuses into the three kinds. Nothing above it sees a status. | failure-identity#translate-at-entry |
| t30 | Turning an API error response into a kind and its field problems is an unexported function of the status and body alone, kept apart from the call to the API. | compute-or-coordinate#logic-apart-from-collaborators |
| t37 | Every error's `Error()` keeps exactly the text it has today. | Owner t7 |
| — | The new error types are additive: callers matching today's strings see no change, because the text is unchanged (t37). | grow-dont-break#classify-additive-or-subtractive |
| t50 | Each method's doc comment lists the error kinds it can return. | failure-identity#compare-identity-not-text ("document it with the operation that reports it") |
| t78 | An expired cursor gives an `InvalidInputError` whose wrong field is `"cursor"`. | Owner t60 (b) |
| t53 | Epic B is cut into one vertical slice per error kind. | thin-vertical-slice#one-slice-not-split (case 1) |
| t62 | Not found comes first. | Owner t62: "Not found is the kind callers want most" |
| t69 | After not found come invalid input, then rate limited. | Session's pick: want 5 names invalid input |
| t79 | The expired-cursor scenario sits in "See every wrong field when my request is refused", which depends on Epic A's story. | Session's pick: it needs that story's error type |

Which calls return which kinds (owner t25):
- `GetOrder`, `UpdateOrder` and `CancelOrder` can return not found and invalid input.
- `CreateOrder` can return invalid input but not not found.
- Every call can return rate limited.

### Stories

#### Tell a missing order apart from other failures

Slice 1.

As a developer calling the orders API, I need a missing order reported as a
not-found error carrying its ID, so that my code treats the order as missing
without matching message text.

Out of scope: invalid-input and rate-limited errors (the next two stories).

Acceptance:

```gherkin
Scenario Outline: a missing order is reported as not found
  Given the orders API holds no order "order-42"
  When the developer calls <call> for "order-42"
  Then the error is a NotFoundError for "order-42"
  And the error's text is "<README not-found string>"

  Examples:
    | call        |
    | GetOrder    |
    | UpdateOrder |
    | CancelOrder |

Scenario: a server error is not reported as not found
  Given the orders API answers a request for order "order-42" with a server error
  When the developer gets order "order-42"
  Then the error is not a NotFoundError
  And the error's text is "<README server-error string>"
```

- The doc comments of `GetOrder`, `UpdateOrder` and `CancelOrder` say they can
  return `orders.NotFoundError`.
- The README's errors section shows how to check for `orders.NotFoundError`
  with `errors.As`.
- Every error string listed in the README is returned unchanged.

Black-box: the epic's pair: `GetOrder`'s row of the outline, and the
server-error scenario.

Notes:
- This story builds the README string check (t14) and the consumer contract
  tests for the API's error responses (t18).

#### See every wrong field when my request is refused

As a developer calling the orders API, I need a refused request reported as one
invalid-input error listing every wrong field, so that I can show my user
everything to fix at once.

Out of scope: checking input in the library before sending it. The API decides
what is invalid.

Acceptance:

```gherkin
Scenario: every wrong field is listed with its reason and code
  Given the orders API refuses an order with "quantity" "must be 1 to 100" code "range"
  And the API refuses it with "currency" "unknown currency" and no code
  When the developer creates that order
  Then the error is an InvalidInputError
  And it lists field "quantity" with reason "must be 1 to 100" and code "range"
  And it lists field "currency" with reason "unknown currency" and an empty code
  And the error's text is "<README invalid-input string>"

Scenario Outline: each call that sends input reports invalid input
  Given the orders API refuses <call> with "quantity" "must be 1 to 100" code "range"
  When the developer calls <call>
  Then the error is an InvalidInputError listing field "quantity" with reason "must be 1 to 100" and code "range"

  Examples:
    | call        |
    | CreateOrder |
    | UpdateOrder |
    | CancelOrder |

Scenario: an expired stored cursor asks the developer to start again
  Given the developer stored the cursor "c-1" from an earlier listing
  And the orders API has expired the cursor "c-1"
  When the developer lists a page from "c-1"
  Then the error is an InvalidInputError
  And it lists field "cursor"
```

- In the server-error scenario of "Tell a missing order apart from other
  failures", the error is not an `InvalidInputError` either.
- The doc comments of `CreateOrder`, `UpdateOrder`, `CancelOrder` and
  `ListOrdersPage` say they can return `orders.InvalidInputError`.
- The README's errors section shows how to read each `orders.FieldProblem`.

Black-box: none.

Depends on: Tell a missing order apart from other failures; Read all my orders
a page at a time, and pick up where I stopped.

#### Know how long to wait when I am rate limited

As a developer calling the orders API, I need a rate-limited call reported as a
rate-limited error carrying the wait the API asked for, so that my code waits
that long before trying again.

Out of scope: retrying. That is Epic C.

Acceptance:

```gherkin
Scenario Outline: a rate-limited call carries the wait the API asked for
  Given the orders API answers a request for order "order-42" with rate limited <hint>
  When the developer gets order "order-42"
  Then the error is a RateLimitedError with wait <wait>
  And the error's text is "<README rate-limited string>"

  Examples:
    | hint                      | wait |
    | and a wait of 30 seconds  | 30s  |
    | and no wait               | 0s   |
```

- In the server-error scenario of "Tell a missing order apart from other
  failures", the error is not a `RateLimitedError` either.
- Every method's doc comment says it can return `orders.RateLimitedError`.

Black-box: none.

Depends on: See every wrong field when my request is refused.

---

## Epic C: Retrying transport

As a developer calling the orders API, I need rate-limited calls retried with
backoff for me, so that a rate limit doesn't fail my call.

Callers in general asked for this, not one group (owner t5).

After it ships, callers can use a transport that retries with backoff on rate
limits, and their existing recorded-response tests still pass (owner t6).

**Out of scope** (owner t28):
- Retrying anything other than a rate limit. Timeouts and server errors are
  not retried.
- Changing the recorded-response transport's recording format.

### Verification

- **Entry point:** a `*orders.Client` built on `orders.NewRetryingTransport`,
  called from `orders_test` (t9).
- **What is observed:**
  - the result or error the developer gets;
  - the requests the stub API received, their bodies, and when each came on
    the test's clock.
- **What is stubbed:** the orders REST API, by a local HTTP server (t10).
- **The clock:** supplied by the test with `orders.WithClock` (t17, t67). The
  backoff delay itself is unit-tested with its inputs passed as data (t16).
- **The shared transport suite (t12):** the HTTP and recorded-response
  transports pass it, including `RebuildRequest`.
- **What the developer does next:** a successful result is used as if no rate
  limit had happened. A rate-limited error is handled as in Epic B.

```gherkin
Scenario: a call rate-limited once succeeds after the backoff
  Given the orders API answers the first list request with rate limited and no wait
  And the API answers the second list request with order "o-1"
  When the developer lists a page through the retrying transport
  Then the page holds "o-1"
  And the API received 2 requests
  And the second request came 1 second after the first

Scenario: a call rate-limited past the retry limit reports rate limited
  Given the orders API answers every list request with rate limited and no wait
  When the developer lists a page through the retrying transport
  Then the error is a RateLimitedError
  And the API received 4 requests
```

The success scenario was approved by the owner in t27. The owner chose the
failure scenario in t21. The runner-up was a caller's own transport breaking,
which t13 and the transport suite guard.

### Architecture

| Thread | Decision | Decided by |
|---|---|---|
| t38 | The new method goes on a new interface that embeds `orders.Transport`. `orders.Transport` stays unchanged, so callers' own transports keep compiling. | grow-dont-break#add-new-alongside-old; owner t7 |
| t76 | The new interface is `orders.ResendableTransport` and adds `RebuildRequest`, which rebuilds the request so it can be sent again. | Owner t26: "the body can't be re-read after the first attempt"; domain-first-packaging#exports-extend-package-name |
| t64 | The retrying transport wraps another transport passed to its constructor. | failure-identity#translate-at-entry ("Retrying belongs in a unit that wraps the collaborator") |
| t65 | Its constructor takes an `orders.ResendableTransport`, so passing a transport without `RebuildRequest` fails at compile time. | Session's pick, owner deferred: fails at compile time, not run time |
| t68 | The HTTP and recorded-response transports implement `orders.ResendableTransport`. | Session's pick: both can then be wrapped |
| t77 | The constructor is `orders.NewRetryingTransport(inner orders.ResendableTransport, opts ...orders.RetryOption) (*orders.RetryingTransport, error)`, with the options `orders.WithMaxRetries`, `orders.WithStartingDelay` and `orders.WithClock`. It returns an error to meet t82. | domain-first-packaging#exports-extend-package-name; owner t82 |
| t24 | The retry rules: <ul><li>Use the API's wait hint when there is one.</li><li>Otherwise wait 1 second, doubling each time.</li><li>Give up after 3 retries, which is 4 requests in total.</li><li>Never wait past the caller's context deadline.</li><li>Callers can set the retry count and the starting delay.</li></ul> | Owner t24: "Approved as you picked it. Callers can also set the starting delay" |
| t57 / t80 | Write calls (`CreateOrder`, `UpdateOrder`, `CancelOrder`) are retried after a rate limit only if the API guarantees that a rate-limited request did nothing. Otherwise they are not retried. | Owner t57 |
| t81 | When the next wait would run past the context deadline, the call returns the rate-limited error at once, carrying that wait. | Owner t81: "so callers see the real cause" |
| t85 | A wait that would end at or after the deadline is not taken. | Session's pick: a request at the deadline cannot succeed |
| t86 | The rate-limited error the retrying transport returns carries the wait it would have taken next. | Owner t81: "carrying the wait" |
| t82 | `NewRetryingTransport` returns an error naming the bad value for a negative retry count, or for a starting delay of zero or less. | Owner t82: "No silent defaults, no panics" |
| t31 | The wait before each retry is an unexported function of the attempt, the starting delay and the API's wait hint, kept apart from the transport that sends and waits. | compute-or-coordinate#logic-apart-from-collaborators |
| — | The retrying transport receives the transport it wraps and its clock already built. | testing__unit#collaborators-received-set-up |
| t67 | The clock is an exported constructor option. Callers testing their own code with the retrying transport need it too. | public-api-surface-testing#unreachable-behavior-is-signal (Session's pick, owner deferred) |
| t33 | The three transports share no extracted base type. HTTP sends, recorded-response looks up, and retrying wraps; they differ in different places. | earned-abstraction#evaluate-at-three |
| t54 | Epic C is cut into retrying with default limits first, then caller-set limits. | thin-vertical-slice#one-slice-not-split (case 1) |

### Stories

#### Have a rate-limited call retried for me

Slice 1.

As a developer calling the orders API, I need a rate-limited call retried with
backoff by the transport I build my client on, so that a rate limit doesn't
fail my call.

Out of scope: limits set by the caller (the next story).

Acceptance:

```gherkin
Scenario: a call rate-limited once succeeds after one second
  Given the orders API answers the first list request with rate limited and no wait
  And the API answers the second list request with order "o-1"
  When the developer lists a page through the retrying transport
  Then the page holds "o-1"
  And the API received 2 requests
  And the second request came 1 second after the first

Scenario: the API's wait hint sets the wait
  Given the orders API answers the first list request with rate limited and a wait of 5 seconds
  And the API answers the second list request with order "o-1"
  When the developer lists a page through the retrying transport
  Then the page holds "o-1"
  And the second request came 5 seconds after the first

Scenario: the third retry is the last, and it can succeed
  Given the orders API answers the first three list requests with rate limited and no wait
  And the API answers the fourth list request with order "o-1"
  When the developer lists a page through the retrying transport
  Then the page holds "o-1"
  And the API received 4 requests
  And the waits between them were 1, 2 and 4 seconds

Scenario: a call still rate limited after the third retry reports rate limited
  Given the orders API answers every list request with rate limited and no wait
  When the developer lists a page through the retrying transport
  Then the error is a RateLimitedError with wait 8s
  And the API received 4 requests

Scenario Outline: no wait runs past the caller's deadline
  Given the orders API answers every list request with rate limited and no wait
  And the developer's call has a deadline <deadline> after it starts
  When the developer lists a page through the retrying transport
  Then the error is a RateLimitedError with wait <wait>
  And the API received <requests> requests
  And the call returned <returned> after it started

  Examples:
    | deadline | requests | wait | returned |
    | 1.5s     | 2        | 2s   | 1s       |
    | 3s       | 2        | 2s   | 1s       |
    | 3.5s     | 3        | 4s   | 3s       |

Scenario: a rate-limited order creation is sent again with the same body
  Given the orders API answers the first create request with rate limited and no wait
  And the API answers the second create request by creating order "o-9"
  When the developer creates an order with quantity 3 through the retrying transport
  Then the developer gets order "o-9"
  And the API received 2 requests
  And the second request's body is the same as the first's

Scenario: a server error is not retried
  Given the orders API answers a request for order "order-42" with a server error
  When the developer gets order "order-42" through the retrying transport
  Then the API received 1 request
  And the error's text is "<README server-error string>"
```

- A caller's transport that implements only `orders.Transport` still compiles
  and works with `orders.Client`.
- The HTTP and recorded-response transports pass the shared transport suite,
  including `RebuildRequest`.
- A client built on the recorded-response transport answers today's recordings
  as it does in v1.
- The README's transports section shows how to wrap the HTTP transport in
  `orders.NewRetryingTransport`, and lists the default retry rules.
- `gorelease` against the last v1 tag reports no incompatible change.

Black-box: the epic's pair only.

Constraints:
- The create scenario holds only if the API guarantees that a rate-limited
  request did nothing. If it doesn't, write calls are sent once and their
  rate-limited error is returned at once (t57).

Depends on: Know how long to wait when I am rate limited.

Notes:
- This story builds the shared transport suite (t12).

#### Set how hard my calls retry

As a developer calling the orders API, I need to set the retry count and the
starting delay of the retrying transport, so that rate limits are retried to
fit my program's limits.

Out of scope: other settings for the retrying transport.

Acceptance:

```gherkin
Scenario Outline: the retry count the developer set is the limit
  Given the orders API answers every list request with rate limited and no wait
  And the developer built the retrying transport with WithMaxRetries(<retries>)
  When the developer lists a page through the retrying transport
  Then the error is a RateLimitedError
  And the API received <requests> requests

  Examples:
    | retries | requests |
    | 0       | 1        |
    | 1       | 2        |

Scenario: the starting delay the developer set starts the backoff
  Given the orders API answers the first two list requests with rate limited and no wait
  And the API answers the third list request with order "o-1"
  And the developer built the retrying transport with WithStartingDelay(200ms)
  When the developer lists a page through the retrying transport
  Then the page holds "o-1"
  And the waits between the requests were 200ms and 400ms

Scenario Outline: an out-of-range setting is refused
  When the developer builds the retrying transport with <option>
  Then NewRetryingTransport returns an error naming "<value>"
  And it returns no transport

  Examples:
    | option                 | value |
    | WithMaxRetries(-1)     | -1    |
    | WithStartingDelay(0)   | 0s    |
    | WithStartingDelay(-1s) | -1s   |
```

- The doc comments of `WithMaxRetries` and `WithStartingDelay` give their
  defaults (3 retries, 1 second) and their allowed ranges.

Black-box: none.

Depends on: Have a rate-limited call retried for me.

---

## Dependency summary

| Story | Epic | Depends on |
|---|---|---|
| Read all my orders a page at a time, and pick up where I stopped | A | — |
| Tell a missing order apart from other failures | B | — |
| See every wrong field when my request is refused | B | Tell a missing order apart from other failures; Read all my orders a page at a time, and pick up where I stopped |
| Know how long to wait when I am rate limited | B | See every wrong field when my request is refused |
| Have a rate-limited call retried for me | C | Know how long to wait when I am rate limited |
| Set how hard my calls retry | C | Have a rate-limited call retried for me |

Which stories can run in parallel:
- The Epic A story and "Tell a missing order apart from other failures" can
  run in parallel. They touch different calls, and they settle the shared
  `gorelease` and contract-test setup in different stories (see Verification).
- The three Epic B stories are serial. Each changes the same error-mapping
  function.
- Epic C follows Epic B, because the retrying transport returns
  `orders.RateLimitedError`.

## Facts to verify against the code

The owner asked for these to be checked against the code later (t1). Each
lists the stories that rest on it.

1. What the API's cursor parameter is called, and how it signals the last page.
   Affects: Read all my orders a page at a time.
2. Whether the API still serves the unpaged list that `ListOrders(ctx)` sends
   today (t39). Affects: Read all my orders a page at a time.
3. The API's error body format: how it lists wrong fields, reasons and codes.
   Affects: See every wrong field when my request is refused.
4. How the API reports an expired cursor, so it can be mapped to field
   `"cursor"` (t78). Affects: See every wrong field when my request is refused.
5. The README's exact error strings, which replace every `"<README …>"`
   placeholder. Affects: every Epic B and C story.
6. The format of the API's rate-limit wait hint: seconds, or an HTTP date.
   Affects: Know how long to wait; Have a rate-limited call retried for me.
7. Whether the API guarantees that a rate-limited request did nothing (t57).
   Affects: the create scenario of "Have a rate-limited call retried for me".
8. The name of the client type, assumed here to be `orders.Client`. Affects:
   every story.
9. The method signature of `orders.Transport`, which `RebuildRequest` must
   match. Affects: Have a rate-limited call retried for me.
