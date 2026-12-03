# Orders Go client: pagination, checkable errors, retrying transport

Three epics for the public Go module (package `orders`, module root, `go 1.22`)
that outside developers import to call the orders REST API. About 300 known
importers use it; they are reached only through the release notes and the
changelog.

Each design choice below says what was decided and who decided it: a strategy
step (`<strategy>#<id>`), the owner's answer (thread number and words), the
prompt's words, or "the session's pick" for a builder's choice the owner may
correct, or "the session's pick, owner deferred" where the owner handed the
question back (t65).

---

## Design (shared by all three epics)

### Compatibility

| Decision | Decided by |
|---|---|
| `ListOrders(ctx)` keeps its signature and its single request | grow-dont-break#add-new-alongside-old |
| Paged listing is a new method beside `ListOrders` | grow-dont-break#add-new-alongside-old |
| `ListOrders` gets a `Deprecated:` doc comment naming its replacement | grow-dont-break#deprecate-external-contracts |
| `ListOrders` is removed no earlier than the major version planned for next September (September 2027) | owner, t5: "Not: removing ListOrders before the major version next September." |
| The release notes and changelog announce that removal with migration guidance | grow-dont-break#announce-major-break; owner: importers "can only be reached through the release notes and the changelog" |
| Each error's text stays exactly its README string: "orders: not found", "orders: rate limited", "orders: invalid input" | owner, t3 and t21: "those strings must keep working"; "Callers match on those exactly." |
| The third transport's method goes on a new interface that embeds today's `Transport` | grow-dont-break#add-new-alongside-old |
| The client keeps accepting a transport that implements only today's `Transport` | grow-dont-break#classify-additive-or-subtractive |
| No exported name that exists today is removed or changed | grow-dont-break#deprecate-external-contracts |

Keeping the README strings goes against failure-identity#test-identity-and-facts,
which says to test facts, never wording. That step applies to messages; these
strings are a published contract callers match on. The owner's answer in t21
decides it.

### Capabilities, packages and exports

| Decision | Decided by |
|---|---|
| The listing capability keeps the noun "orders"; all new exports go in the existing package `orders` | prompt: "our public REST API for orders"; owner, t61: "Everything sits in one package, `orders`" |
| The capability that carries requests keeps the noun "transport" | prompt: "the library's transport interface" |
| Page method `Client.ListOrdersPage(ctx, cursor string, size int) (orders.Page, error)` | the session's pick, owner deferred (t75): reads as `ListOrders`' successor |
| `orders.Page{Orders, Next}`; a missing `Next` means the last page | the session's pick, owner deferred (t76); owner, t96: "The last page has no `next_cursor`" |
| Walking method `Client.IterOrders(ctx, size int) *orders.Iterator` | the session's pick, owner deferred (t77): says it is lazy, unlike `ListOrders` |
| `orders.Iterator` with `Next()`, `Order()` and `Err()`, not a range-over-func iterator | owner, t64: "With Go 1.22, the walking method uses the `Next()`-style iterator"; name per domain-first-packaging#exports-extend-package-name (not `OrderIterator`, which echoes the package) |
| Sentinels `orders.ErrNotFound`, `orders.ErrRateLimited`, `orders.ErrInvalidInput`, `orders.ErrCursorExpired`, checked with `errors.Is` | the session's pick, owner deferred (t79, t85) |
| Data types `*orders.NotFoundError{OrderID}`, `*orders.RateLimitError{RetryAfter time.Duration}`, `*orders.InvalidInputError{Fields []orders.FieldError}`, read with `errors.As` | the session's pick, owner deferred (t80) |
| `orders.FieldError{Name, Code, Message}` | owner, t63: "An invalid-input body gives each field a name, a code and a message." |
| New interface `orders.RewindableTransport`: embeds `Transport` and adds `Rewind(req *http.Request) (*http.Request, error)`, returning a fresh copy of the request with its body rewound | owner, t62; name: the session's pick, owner deferred (t88) |
| Retry transport `orders.RetryOnRateLimit`, which wraps a `RewindableTransport` | owner, t62; name: the session's pick, owner deferred (t90): says when it retries |
| The retry transport's constructor takes a clock option | public-api-surface-testing#unreachable-behavior-is-signal |
| The classification, backoff and paging functions stay unexported | intentionally-public#default-unexported |
| The transport compliance suite stays unexported | intentionally-public#promote-on-concrete-need (no caller has asked for it) |

### Error identities

| Decision | Decided by |
|---|---|
| Each of not found, rate limited and invalid input gets an identity callers compare | failure-identity#compare-identity-not-text |
| Invalid input is one error that lists every wrong field, in the API's order | failure-identity#split-by-what-caller-acts-on; owner, t3 (a) |
| A not-found error carries the order id the caller asked for (the API's body has no id) | owner, t24 and t63 |
| `RateLimitError.RetryAfter` holds the 429's `Retry-After` as a duration | owner, t24 and t63: "a 429 with `Retry-After` in seconds" |
| An expired cursor gets its own identity, `ErrCursorExpired` | failure-identity#give-failure-identity (owner, t71: the caller "starts over") |
| The one unit that reads the API's answer turns it into an error kind: 404 means not found, 429 rate limited, 422 invalid input, and 400 with code `cursor_expired` means cursor expired | failure-identity#translate-at-entry; owner, t96 |
| The library doesn't check page sizes; the API's refusal comes back as invalid input | boundary-communication#single-owner (the API owns valid page sizes: default 50, maximum 100, owner t63) |
| A size of 0 sends no size, so the API's default applies | the session's pick: no second default to drift |
| The library passes the cursor back unchanged and never reads inside it | boundary-communication#single-owner |

### Logic kept apart from coordination

| Decision | Decided by |
|---|---|
| Turning an API answer into an error kind is a pure function, kept apart from the transports | compute-or-coordinate#logic-apart-from-collaborators |
| The delay before each retry is a pure function | compute-or-coordinate#logic-apart-from-collaborators |
| Deciding whether another page follows is a pure function | compute-or-coordinate#logic-apart-from-collaborators |
| Before the retry transport is written, the three transports are checked for a shared part | earned-abstraction#evaluate-at-three |

### Retry behaviour

| Decision | Decided by |
|---|---|
| Only 429 answers are retried | owner, t4: "retries with backoff when it hits rate limits" |
| Writes (create, cancel) are retried on 429 like reads | owner, t67: "The API rejects a 429 before doing anything, so retrying writes on 429 is safe." |
| Defaults: at most 3 retries; `Retry-After` honoured; otherwise 1 s doubling, capped at 30 s, with jitter; the caller sets the retry count and base delay through options | owner, t66: "Approved as you have it." |
| `Retry-After` above the 30 s cap is honoured in full | owner, t97 |
| If `Retry-After` would end after the caller's deadline, the `RateLimitError` is returned at once | owner, t98 |
| A retry is waited for only if it would be sent before the deadline | the session's pick (t100), following t98 |
| Without `Retry-After`, each wait is random between zero and the doubled delay | the session's pick (t99): spreads retries from many callers |
| When the caller's context ends during a wait, the transport stops and returns the context's error | owner, t66 |
| Waits are measured on a monotonic clock | utc-computation#convert-to-utc-on-entry |
| No zone is chosen: nothing turns a time into a date | utc-computation#utc-unless-one-zone-matters |

### Outside system: the orders API

| Decision | Decided by |
|---|---|
| The feature changes nothing in the orders API; it reads pages and resends requests a caller already made | owner, t68 |
| Nothing marks an order as handled; handling is the caller's business | owner, t69 |
| The library keeps no copy of orders between calls; resuming from a stored cursor fetches from the API again | owner, t70: "Accepted." |
| Accepted losses: an order deleted mid-listing may be missing; orders older than 7 years are removed by API retention and a resumed listing won't see them; cursors expire after 24 hours, and a caller with an expired one gets an error and starts over | owner, t71 |
| Orders created during a listing are included | owner, t71: "because they sort after the cursor" |

There is no store and no replay: the library keeps nothing between calls
(design-for-replay, "Relying on another system": the API keeps the orders).
A retried write is safe because a 429 does nothing (t67).

### Shipping, flags, signals, reasoning

| Decision | Decided by |
|---|---|
| Each epic ships in its own release | many-more-much-smaller-steps#shared-rollback-fate |
| Each story is either structural or behavioural, never both | many-more-much-smaller-steps#mixed-structural-behavioral |
| No feature flag: every change is opt-in or leaves today's behaviour unchanged | flag-your-changes#decide-what-needs-flag |
| The compatibility suite and the consumer contract tests must pass before every release | dont-fly-blind#no-failure-signals |
| The feature's reasoning is kept in this file's design section | say-it-once#feature-reasoning-in-design-doc |
| Each story adds its own line under the changelog's "Unreleased" heading | the session's pick (t103): parallel stories never edit one line |
| The README gets one section per epic: Listing, Errors, Transports | the session's pick (t104): parallel stories edit different sections |

### Slicing

| Decision | Decided by |
|---|---|
| There is no slice 0: everything is new code behind a path already wired | thin-vertical-slice#needs-slice-zero |
| Three epics, one per feature the prompt asked for; Epic A ships first | owner, t2: "Pagination is the change callers want most" |
| Epic A: two vertical slices, A1 the page method (vertical), then A2 the iterator (vertical) | owner, t64 (a) and t74 |
| Epic B: three vertical slices, B1 not found, B2 rate limited, B3 invalid input | thin-vertical-slice#one-slice-not-split (kinds); order: owner, t73 |
| Epic C: one slice | thin-vertical-slice#one-slice-not-split |
| Epic C depends on Epic B's rate-limited error | owner, t28 (C's unhappy scenario ends in a rate-limited error) |
| `ListOrders`' deprecation ships in the iterator's story (A2) | t33: the deprecation names the iterator as replacement |

### Verification (shared)

| Decision | Decided by |
|---|---|
| The black-box tests are written in Go | prompt: "a Go client library" |
| Unit tests run in Go's standard `testing` package under `go test` | the session's pick: the module's own toolchain |
| Each black-box test imports the module from outside `orders` and calls it as an outside developer does | public-api-surface-testing#tests-outside-package |
| A local stub HTTP server stands in for the orders API; the client and transports run for real | testing__black-box-integration#real-inside-stub-outside |
| One happy and one unhappy black-box scenario per epic, no more | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| Classification, the paging decision and the retry delay are proven in unit tests | testing#push-tests-down, testing#layer-by-what-you-verify |
| Consumer contract tests, because another team builds the API and releases it on its own pipeline | owner, t22; testing__contract#identify-what-you-use |
| The contract tests encode only what the library uses, and run against a stub | testing__contract#tests-against-stub |
| They are also checked against the API team's spec when one is published | testing__contract#validate-against-artifact |
| A compatibility suite in this repo stands in for the 300 importers; a failure blocks the change | owner, t23 (a); testing__contract#failing-contract-blocks-change |
| The compatibility suite holds: the three README strings; `ListOrders(ctx)`'s signature; a transport implementing only today's `Transport`; recordings made with the current release, replayed unchanged | owner, t23 (a) |
| One compliance suite for the transport interface lives beside the interface | compliance-test-suites#shared-test-function |
| The HTTP, recorded-response and retry transports each run it through their own factory | compliance-test-suites#factory-per-implementation |
| The retry transport's black-box test sets its clock and moves it forward | time-in-tests#how-tests-get-times (step 1.3: a retry schedule) |
| That clock enters the retry transport as a collaborator passed in where it is built | time-in-tests#controlled-clock-as-collaborator |
| The delay before each retry is unit tested with the attempt and times passed in as data | time-in-tests#how-tests-get-times (step 1.1) |

Parallel work: A2, B3 and C1 can run at the same time. B1 to B3 and A1 are
serial, because they share the function that turns an answer into an error
kind. README sections and changelog lines are settled above (t103, t104).

---

## Epic A: Listing large accounts

As a developer whose account holds many orders, I need to list my orders one
page at a time, so that I can fetch all of them without the call timing out.

After it ships: large accounts can list all their orders page by page without
timing out (owner, t6).

Out of scope:
- Changing the REST API itself; the library only follows what the API offers.
- List calls for resources other than orders.
- Building the major version itself.
- Removing `ListOrders` before the major version next September.

### Verification

- Entry point: `orders.Client`, driven from a test package outside `orders`,
  over the HTTP transport, against a local stub of the orders API.
- Observed: what the client returns, and the requests the stub received.
- Contract tests: the list endpoint's cursor and page-size parameters,
  `next_cursor`, and the 400 `cursor_expired` answer.
- Compatibility suite: `ListOrders(ctx)` keeps its signature, and a recording
  of it made with the current release replays unchanged.
- What the developer does next (owner, t24): each order is processed as it
  arrives; the cursor is passed back for the next page, or stored to resume
  later.
- Unit tests: the next-page decision.

```gherkin
Scenario: a large account lists every order page by page
  Given an account with 250 orders, served by the API in three pages
  When the developer lists the account's orders to the end
  Then the developer has received 250 orders
  And no order was received twice

Scenario: a page that fails ends the listing with an error
  Given an account with 250 orders, served by the API in three pages
  And the API fails the request for the third page with a server error
  When the developer lists the account's orders to the end
  Then the listing ends with an error
  And the developer has received the first two pages' orders and no others
```

Happy and unhappy paths approved by the owner (t26). The unhappy pick: a page
failing partway ranks as a wrong result, above a timeout, which is degraded
(testing__black-box-integration#one-happy-one-unhappy).

### A1. List my orders one page at a time

Slice 1, the walking skeleton (vertical).

As a developer whose account holds many orders, I need to ask for one page of
orders at a time, so that each call stays small enough to finish.

Acceptance:

```gherkin
Background:
  Given an account with 120 orders

Scenario: the first page comes with the cursor for the next
  Given the API answers a first page of 50 with next cursor "c1"
  When the developer asks for a page of 50 with no cursor
  Then the page holds the account's first 50 orders
  And the page's next cursor is "c1"

Scenario: the last page has no next cursor
  Given the API answers cursor "c2" with the last 20 orders and no next cursor
  When the developer asks for a page of 50 from cursor "c2"
  Then the page holds the account's last 20 orders
  And the page has no next cursor
  And the API received cursor "c2" unchanged

Scenario Outline: the page size goes to the API as asked
  When the developer asks for a page of <size> with no cursor
  Then the API received <sent>
  And the developer gets <result>

  Examples:
    | size | sent          | result                                         |
    | 0    | no page size  | the account's first 50 orders                  |
    | 100  | page size 100 | the account's first 100 orders                 |
    | 101  | page size 101 | an error whose text is "orders: invalid input" |

Scenario: an expired cursor tells the developer to start over
  Given the API answers cursor "c-old" with 400 and error code "cursor_expired"
  When the developer asks for a page of 50 from cursor "c-old"
  Then the error is a cursor-expired error
  And its text holds "c-old"
```

- `ListOrdersPage` and `ErrCursorExpired` each have a doc comment saying what
  they return and when.

Black-box: the epic's pair, driven by asking for pages until no next cursor
comes back.

Notes:
- In the size-101 row, the API refuses the size; the library passes it on
  unchecked.

### A2. Walk every order in my account without holding them all

Slice 2 (vertical).

As a developer whose account holds many orders, I need to be handed my orders
one at a time across every page, so that I can process the whole account
without loading it into memory.

Acceptance:

```gherkin
Scenario: the walk hands over every order once
  Given an account with 120 orders, served by the API in pages of 50
  When the developer walks the account's orders with pages of 50
  Then the developer is handed 120 orders
  And no order is handed over twice
  And the walk ends with no error

Scenario: an account with no orders
  Given an account with no orders
  When the developer walks the account's orders with pages of 50
  Then the developer is handed no orders
  And the walk ends with no error

Scenario Outline: a refused page ends the walk
  Given an account with 120 orders, served by the API in pages of 50
  And the API answers the third page's cursor "c2" with <answer>
  When the developer walks the account's orders with pages of 50
  Then the developer is handed the first 100 orders
  And the walk ends with <error>

  Examples:
    | answer                              | error                          |
    | a server error                      | an error whose text holds "c2" |
    | 400 and error code "cursor_expired" | a cursor-expired error         |

Scenario: a developer's test of ListOrders recorded with the current release still passes
  Given responses to ListOrders recorded with the current release
  When the developer's test calls ListOrders through the recorded-response transport
  Then ListOrders returns the recorded orders
```

- `ListOrders` has a doc comment paragraph saying: "Deprecated: use
  IterOrders. ListOrders will be removed in the major version planned for
  September 2027."
- The changelog's "Unreleased" heading has a line that deprecates
  `ListOrders`, names `IterOrders` as its replacement, and gives its removal
  in the major version planned for September 2027.
- The README's Listing section shows `ListOrdersPage` and `IterOrders`.

Black-box: none.

Constraints:
- `ListOrders(ctx)` keeps its signature and sends the same single request it
  sends today.

Depends on: A1. List my orders one page at a time.

Notes:
- The recording comes from the current release tag, captured with the
  recorded-response transport as callers capture theirs.

---

## Epic B: Errors callers can check in code

As a developer calling the orders API through the library, I need errors
whose kind my code can check, so that my program can react to not found,
rate limited and invalid input without matching on message text.

After it ships: code can check for not found, rate limited, and invalid input
(including which fields were wrong) without parsing strings, and the old
strings still match (owner, t6).

Out of scope:
- Changing the REST API itself.
- Building the major version itself.
- Changing the text of any error string the README lists.

### Verification

- Entry point: the same as Epic A.
- Contract tests: 404 from `GetOrder` and `CancelOrder`, 429 with
  `Retry-After` in seconds, and the 422 body.
- Compatibility suite: the three README strings match exactly.
- What the developer does next (owner, t24): for not found, shows "no such
  order" with the id; for rate limited, waits `RetryAfter` and tries again;
  for invalid input, shows each field's problem.
- Unit tests: turning an API answer into an error kind.

```gherkin
Scenario: a missing order is told apart in code
  Given no order "order-42" exists
  When the developer fetches order "order-42"
  Then the error is a not-found error for order "order-42"
  And its text is exactly "orders: not found"

Scenario: a shipped error string still matches exactly
  Given the API answers the request for order "order-42" as rate limited
  When the developer fetches order "order-42"
  Then the error's text is exactly "orders: rate limited"
  And the error is a rate-limited error
```

Happy path approved by the owner (t27). The unhappy pick is the owner's
(t25): "Silently breaking a match on a shipped string across every existing
caller is the worst outcome for us." The draft was approved in t72.

### B1. Tell a missing order apart in code

Slice 1, the walking skeleton (vertical).

As a developer calling the orders API, I need a missing order reported as a
not-found error carrying its id, so that my code can tell my own user which
order does not exist.

Acceptance:

```gherkin
Scenario Outline: a missing order is a not-found error for its id
  Given no order "order-42" exists
  When the developer <action> order "order-42"
  Then the error is a not-found error for order "order-42"
  And its text is exactly "orders: not found"

  Examples:
    | action  |
    | fetches |
    | cancels |

Scenario: a server failure is not reported as not found
  Given the API answers the request for order "order-42" with a server error
  When the developer fetches order "order-42"
  Then the error is not a not-found error
```

- The README's Errors section names `ErrNotFound` and `NotFoundError` beside
  "orders: not found".
- The doc comments of `GetOrder` and `CancelOrder` say they return a
  not-found error for a missing order.

Black-box: the epic's happy path.

Depends on: A1. List my orders one page at a time.

### B2. Tell a rate-limited call apart and know when to try again

Slice 2 (vertical).

As a developer calling the orders API, I need a rate-limited call reported as
a rate-limited error with its wait, so that my code can try again when the
API will accept it.

Acceptance:

```gherkin
Scenario Outline: any rate-limited call is a rate-limited error with its wait
  Given the API answers every request with 429 and Retry-After "7"
  When the developer <action>
  Then the error is a rate-limited error
  And its retry-after is 7 seconds
  And its text is exactly "orders: rate limited"

  Examples:
    | action                   |
    | fetches order "order-42" |
    | creates an order         |
    | cancels order "order-42" |
    | asks for a page of 50    |
```

- The README's Errors section names `ErrRateLimited` and
  `RateLimitError.RetryAfter` beside "orders: rate limited".

Black-box: the epic's unhappy path.

Depends on: B1. Tell a missing order apart in code.

### B3. See every field that made my request invalid

Slice 3 (vertical).

As a developer calling the orders API, I need an invalid request reported
with every wrong field, so that my code can show my own user each problem at
once.

Acceptance:

```gherkin
Scenario: every wrong field is listed in the API's order
  Given the API answers an order creation with 422
  And the body lists field "quantity" with code "out_of_range" and message "must be between 1 and 100"
  And the body lists field "currency" with code "unknown" and message "currency not supported"
  When the developer creates an order
  Then the error is an invalid-input error
  And its first field is "quantity" with code "out_of_range" and message "must be between 1 and 100"
  And its second field is "currency" with code "unknown" and message "currency not supported"
  And its text is exactly "orders: invalid input"
```

- The README's Errors section names `ErrInvalidInput`,
  `InvalidInputError.Fields` and `FieldError` beside "orders: invalid input".

Black-box: none.

Depends on: B2. Tell a rate-limited call apart and know when to try again.

---

## Epic C: Retrying rate-limited calls

As a developer whose calls get rate limited, I need a transport that retries
with backoff, so that my calls succeed without me writing retry logic.

After it ships: callers can opt into a transport that retries rate-limited
calls with backoff, and their existing recorded-response tests and custom
transports keep working (owner, t6).

Out of scope:
- Changing the REST API itself.
- Building the major version itself.
- Retrying answers other than 429.

### Verification

- Entry point: the developer builds `orders.RetryOnRateLimit` around the HTTP
  transport, with a clock the test sets and moves forward, and calls the
  client against the stub API.
- Compliance suite: the HTTP, recorded-response and retry transports each run
  the shared suite, including `Rewind`.
- Compatibility suite: a transport implementing only today's `Transport`
  still works with the client, and recordings from the current release replay
  unchanged.
- What the developer does next (owner, t24): when retries run out, they
  handle the rate-limited error like any other.
- Unit tests: the wait before each retry, with the attempt and times passed
  in as data.

```gherkin
Scenario: a rate-limited call succeeds after a backoff
  Given the API answers the first request for order "order-42" as rate limited
  When the developer fetches order "order-42" through the retry transport
  Then the developer gets order "order-42"
  And the API received the second request only after the first backoff delay had passed

Scenario: retries run out
  Given the API answers every request for order "order-42" as rate limited
  When the developer fetches order "order-42" through the retry transport
  Then the error is a rate-limited error
  And the API received no request after the last retry
```

Happy and unhappy paths approved by the owner (t28). The unhappy pick: retries
running out with the wrong error ranks as a wrong result, above a deadline
overrun, which is degraded
(testing__black-box-integration#one-happy-one-unhappy).

### C1. Have rate-limited calls retried for me with backoff

Slice 1, the walking skeleton. The epic is one slice.

As a developer whose calls get rate limited, I need rate-limited calls resent
after the API's wait, so that they succeed without retry code of my own.

Acceptance:

```gherkin
Background:
  Given the developer's client uses the retry transport over the HTTP transport

Scenario: a rate-limited fetch succeeds after the API's wait
  Given the API answers the first request for order "order-42" with 429 and Retry-After "2"
  When the developer fetches order "order-42"
  Then the developer gets order "order-42"
  And the API received the second request 2 seconds after the first

Scenario Outline: the wait before each retry
  Given the developer allows <retries> retries
  And the API answers the request before retry <n> with 429 and <retry_after>
  When the developer fetches order "order-42"
  Then retry <n> is sent <wait> after the request before it

  Examples:
    | retries | n | retry_after       | wait                     |
    | 3       | 1 | Retry-After "2"   | 2 seconds                |
    | 3       | 1 | Retry-After "120" | 120 seconds              |
    | 3       | 1 | no Retry-After    | between 0 and 1 second   |
    | 3       | 2 | no Retry-After    | between 0 and 2 seconds  |
    | 3       | 3 | no Retry-After    | between 0 and 4 seconds  |
    | 6       | 6 | no Retry-After    | between 0 and 30 seconds |

Scenario: a rate-limited creation is resent with the same body
  Given the API answers the first order creation with 429 and Retry-After "1"
  When the developer creates an order for quantity 3
  Then the order is created
  And the API received the second creation with the same body as the first

Scenario: retries run out
  Given the API answers every request for order "order-42" with 429 and Retry-After "1"
  When the developer fetches order "order-42"
  Then the error is a rate-limited error
  And the API received 4 requests for order "order-42"

Scenario Outline: a wait that would pass the caller's deadline is not taken
  Given the developer's deadline is 5 seconds away
  And the API answers the first request for order "order-42" with 429 and Retry-After "<seconds>"
  When the developer fetches order "order-42"
  Then the developer gets <result>
  And the API received <count> requests for order "order-42"

  Examples:
    | seconds | result                                                  | count |
    | 4       | order "order-42"                                        | 2     |
    | 5       | at once a rate-limited error with retry-after 5 seconds | 1     |

Scenario: a cancelled call stops waiting
  Given the API answers every request for order "order-42" with 429 and Retry-After "10"
  When the developer fetches order "order-42"
  And the developer cancels the call 3 seconds later
  Then the error is the context's cancellation
  And the API received 1 request for order "order-42"

Scenario: a server error is not retried
  Given the API answers the request for order "order-42" with a server error
  When the developer fetches order "order-42"
  Then the API received 1 request for order "order-42"

Scenario: a developer's own transport written for today's interface still works
  Given a developer's transport that implements only Do
  When the developer fetches order "order-42" through a client built with it
  Then the developer gets order "order-42"
```

- The README's Transports section describes `RetryOnRateLimit`: its defaults
  (3 retries, `Retry-After` honoured, otherwise a jittered wait doubling from
  1 second up to 30), and that it wraps a `RewindableTransport`.

Black-box: the epic's pair.

Constraints:
- The retry transport measures waits only through the clock passed to its
  constructor, on a monotonic reading.
- One `RetryOnRateLimit` is safe for many concurrent calls and keeps no state
  between them.

Depends on: B2. Tell a rate-limited call apart and know when to try again.

---

## Dependency summary

- List my orders one page at a time (A1) comes first.
- Walk every order in my account without holding them all (A2) depends on A1.
- Tell a missing order apart in code (B1) depends on A1.
- Tell a rate-limited call apart and know when to try again (B2) depends on B1.
- See every field that made my request invalid (B3) depends on B2.
- Have rate-limited calls retried for me with backoff (C1) depends on B2.

A1, B1 and B2 run one after another. After B2, A2, B3 and C1 can run in
parallel. A2 can start as soon as A1 lands. Each epic ships in its own
release; Epic C's release follows B2.
