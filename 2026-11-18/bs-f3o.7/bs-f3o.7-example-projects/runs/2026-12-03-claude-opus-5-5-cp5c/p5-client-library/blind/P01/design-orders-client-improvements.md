# orders-go: improvements without breaking callers

Module `github.com/ourco/orders-go`, package `orders`, type `orders.Client`
with `ListOrders`, `GetOrder`, `CreateOrder`, `UpdateOrder`, `CancelOrder`.
Five epics, plus two shared stories that land first. Each design decision
below names who decided it: the owner's answer (by thread number), a
strategy step as `<strategy>#<id>`, the first prompt's words in quotes,
"the session's pick" for a builder's choice, or "the session's pick, owner
deferred" where the owner handed the choice back.

## Out of scope, for every epic

- Changing the REST API itself. The library uses what the API already
  offers (owner, t7).
- Deciding what goes into next year's major version beyond what these epics
  need (owner, t7).
- The library's existing calls and transports don't retry. They report rate
  limiting, and the caller decides what to do. Retrying with backoff is
  offered only through the new third transport, which callers opt into
  (owner, t7).

## Trust, a check on every epic

Anyone on v1 can upgrade to any release from this work, and their code
still compiles and behaves the same. That includes the README error
strings, their own transports, and their tests that use the
recorded-response transport (owner, t6).

---

## Architecture (shared by all epics)

### Verification

| # | Decision | Decided by |
|---|----------|------------|
| t10 | Black-box tests drive the library's exported API from a test package outside `orders` | testing__black-box-integration#enter-through-public-interface |
| t11 | The REST API is stubbed by a local HTTP server; the library's HTTP transport runs for real | testing__black-box-integration#real-inside-stub-outside |
| t12 | Tests observe what each call returns to the caller: orders, cursor, error | testing__black-box-integration#enter-through-public-interface |
| t13 | Black-box tests are written in Go | "We publish a Go client library" |
| t14 | Unit tests are table tests in Go's `testing` package | the session's pick: the language's own harness |
| t15 | Response decoding, error classification and the backoff schedule are proven in unit tests, not through the client | testing#push-tests-down, testing#layer-by-what-you-verify |
| — | One happy and one unhappy black-box scenario per epic, with the unhappy one being the worst failure | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy; pairs approved by the owner, t68 |
| t16 | The HTTP transport and the retry transport pass one shared compliance suite for the transport interface. The recorded transport is not in it because it serves fixed responses | compliance-test-suites#two-implementations-one-contract |
| t17 | The compliance suite stays unexported | intentionally-public#promote-on-concrete-need |
| t80 | Consumer contract tests cover only what the library reads: the list endpoint's `cursor`, `limit` and `next_cursor`, 404, 429 with `Retry-After`, and the 422 `errors` body | testing__contract#identify-what-you-use (the API is another team's on its own pipeline, owner, t57) |
| t81 | Those expectations run against the stub API | testing__contract#tests-against-stub |
| t82 | The stub's responses are validated against a copy of the API's published OpenAPI spec kept in the repo | testing__contract#validate-against-artifact |
| t58 | The provider side, since 300 importers' contracts can't be collected: the API-compatibility check (t46), the README-string test (t47), and a corpus of recordings in today's format that must keep replaying | owner, t58 |
| t18 | The retry transport's black-box test runs on a clock the test controls | time-in-tests#how-tests-get-times (case 3: a retry schedule) |
| t19 | That clock is passed as an option to the retry transport's exported constructor | time-in-tests#controlled-clock-as-collaborator, public-api-surface-testing#unreachable-behavior-is-signal |
| t20 | The backoff delay is a function of the attempt and the API's requested wait, tested with no clock | time-in-tests#clock-in-coordination-only |
| t89 | The jitter's random draw enters that function as an argument | compute-or-coordinate#logic-apart-from-collaborators |
| t21 | Waits are measured on Go's monotonic clock | utc-computation#convert-to-utc-on-entry |
| t79 | t22 (converting a date-form `Retry-After` to UTC) is withdrawn, because the API always sends seconds | owner, t56 |
| t23 | No computation turns a time into a date, so no zone is an input | utc-computation#utc-unless-one-zone-matters |

What the actor does with each output next (owner, t60, t62, t63, t67):

- Each order from the new calls: the same as with `ListOrders` today.
- The cursor: stored as an opaque string to resume later.
- A rate-limited error: wait and retry. The error carries the API's
  requested wait.
- Each wrong field: shown next to that field for the developer's own user.
- The deprecation notice: replace `ListOrders` before September 2027.
- The retry transport's final rate-limited error: handled as the plain
  rate-limited kind.

How the tests are run:

- The stub API is a `net/http/httptest` server per test, answering each
  request from the responses that test sets up.
- The controlled clock is an `orders.Clock` passed with
  `orders.WithClock`.
- Every test is deterministic, so each runs once.

### Errors

| # | Decision | Decided by |
|---|----------|------------|
| t24 | Only the failures callers named get an identity | "They want to tell apart not found, rate limited, and invalid input" |
| t25 | Every other failure keeps its current string and gets no identity | failure-identity#give-failure-identity |
| t26 | Callers check a kind with `errors.Is`, never by its text | failure-identity#compare-identity-not-text |
| t27 | Values the caller needs are carried on the error as data and read with `errors.As` | failure-identity#compare-identity-not-text |
| t28 | Every error's text stays byte-identical to the README string: 404 gives `orders: not found`, 429 gives `orders: rate limited`, 422 gives `orders: invalid input`, any other non-2xx gives `orders: request failed` | owner, t6 and t55 |
| t29 | One invalid-input error carries every wrong field | failure-identity#split-by-what-caller-acts-on |
| t30 | The code that reads the API's response turns its status and body into these identities | failure-identity#translate-at-entry |
| t92 | A not-found error carries the order ID the caller passed | failure-identity#compare-identity-not-text |
| t62 | A rate-limited error carries the API's `Retry-After` as a duration | owner, t62 |
| t94 | `RateLimitError.RetryAfter` is 0 when the header is not a whole number of seconds | the session's pick: zero reads as "not told" |
| t63 | Each wrong field carries the API's `field`, `code` and `message` | owner, t63 |
| t64 | A 422 whose field list can't be read is still invalid input, with an empty field list | owner, t64 |

### Pagination and ListOrders

| # | Decision | Decided by |
|---|----------|------------|
| t59 | Both an iterator over all orders and a page call with a cursor; the iterator ships first | owner, t59 |
| t72 | `go.mod` stays at `go 1.21`. Raising it to 1.23 would make callers upgrade Go, which is something existing consumers must now supply | grow-dont-break#classify-additive-or-subtractive (owner deferred the choice, t53) |
| t73 | The iterator is a `Next`/`Order`/`Err` type, not a range-over-func iterator | t72 |
| t60 | The cursor a caller stores is an opaque string | owner, t60 |
| t83 | The resumable cursor is `ListPage`'s `NextCursor`. The iterator exposes none | t59 |
| t84 | `ListPage` takes no limit and gets the API's default of 50 | intentionally-public#promote-on-concrete-need |
| t85 | The iterator asks for 100 orders per page | the session's pick: fewest requests per account |
| t95 | After a failed page, the iterator stops and reports the error from `Err`; orders already returned stand | owner, t68 |
| t38 | The cursor goes back to the API unchanged and is never parsed | boundary-communication#single-owner |
| t61 | `ListOrders` stays as it is: the same single request, the same result | owner, t61 |
| t33 | `ListOrders(ctx)` keeps its signature and keeps working until the major version in September 2027 ("next September", said in December 2026) | owner, t3 |
| t34 | `ListOrders` gets a `Deprecated:` doc paragraph naming its replacements and the removal | grow-dont-break#deprecate-external-contracts |
| t35 | The release notes and changelog announce the replacements and the removal date | grow-dont-break#announce-major-break; owner, t3 |
| t36 | The deprecation ships only after both replacements have shipped | grow-dont-break#deprecate-external-contracts |

### Transports

| # | Decision | Decided by |
|---|----------|------------|
| t74 | The retry transport uses `Do` alone and rebuilds a body with the request's `GetBody`. The interface gains no method, so no transport has to supply one | the session's pick, owner deferred (t54) |
| t75 | t32 (a new interface that embeds today's) is withdrawn. The transport interface is unchanged | t74 |
| t76 | Every request the client builds has `GetBody` set | t74 |
| t77 | A request with a body and no `GetBody` is not retried | t74 |
| t78 | The retry transport wraps whichever transport it is given: HTTP, recorded, or the caller's own | t74 |
| t37 | The recorded-response format is a public contract and only grows additively | grow-dont-break#classify-additive-or-subtractive |
| t40 | The retry transport repeats only requests the API answered with 429. That is safe because the API rejects a request with 429 before acting on it | owner, t5 and t66 |
| t65 | `Retry-After` comes first. Otherwise the wait is exponential from 1 s with jitter and a 30 s cap. At most 5 attempts, and never past the context deadline | owner, t65 |
| t86 | The 30 s cap applies to the computed backoff only, never to `Retry-After` | owner, t65 ("otherwise 1 s exponential with jitter, a 30 s cap") |
| t87 | "5 attempts" means at most five requests in all | owner, t65 |
| t88 | Jitter draws each computed wait uniformly between half and all of the computed delay | the session's pick: never retries instantly |
| t91 | A `Retry-After` that is not a whole number of seconds falls back to the computed backoff | owner, t65 ("otherwise") |
| t90 | When the next wait would end at or after the context's deadline, the transport returns the 429 at once | owner, t65 |
| t96 | A context cancelled during a wait ends the call with the context's error | owner, t65 |

### Structure, names and release

| # | Decision | Decided by |
|---|----------|------------|
| t41 | No new packages; everything goes in `orders` | domain-first-packaging, SKIP WHEN "a single-purpose library" |
| t31 | Classifying a response, extracting its field list and computing a backoff delay are pure functions kept apart from the code that calls the transport | compute-or-coordinate#logic-apart-from-collaborators |
| t42 | New names stay unexported unless a caller outside the package uses them | intentionally-public#default-unexported |
| t97 | Iteration: `Client.All(ctx) *orders.Iterator`, with `Next() bool`, `Order()` and `Err() error` | domain-first-packaging#exports-extend-package-name |
| t98 | Page call: `Client.ListPage(ctx, cursor string) (orders.Page, error)`, where `orders.Page` has `Orders` and `NextCursor string` | domain-first-packaging#exports-extend-package-name |
| t99 | Error sentinels: `orders.ErrNotFound`, `orders.ErrRateLimited`, `orders.ErrInvalidInput` | domain-first-packaging#exports-extend-package-name |
| t100 | Error types: `orders.NotFoundError{OrderID}`, `orders.RateLimitError{RetryAfter}`, `orders.InvalidInputError{Fields}`, `orders.FieldError{Field, Code, Message}`. Each one's `Error()` is its README string, and its `Is` matches its sentinel | domain-first-packaging#exports-extend-package-name, be-your-name#overloaded-names |
| t101 | Retry: `orders.NewRetryTransport(next, ...orders.RetryOption) *orders.RetryTransport`, `orders.WithClock(orders.Clock)`; `Clock` has `Now()` and `After(d)` | domain-first-packaging#exports-extend-package-name |
| t39 | The library changes nothing in the REST API, and nothing marks an order as handled there. A caller's stored cursor is their own record of progress | owner, t7 and t60 |
| — | Replay: the library stores nothing between calls. The only repeated outside effect is a retried 429, which the API never applied (t40) | design-for-replay#outside-effect-once-per-event |
| t43 | Each epic ships in its own minor release | many-more-much-smaller-steps#shared-rollback-fate |
| t44 | Each structural change is its own commit, before the behaviour that needs it | many-more-much-smaller-steps#mixed-structural-behavioral |
| t45 | No feature flag. The new calls and the retry transport are opt-in, and the error kinds are additive | flag-your-changes#decide-what-needs-flag |
| t46 | A CI check compares the exported API with the last v1 release and fails on an incompatible change | dont-fly-blind#no-failure-signals |
| t47 | A test checks each README error string against the response that produces it | owner, t6 |
| t70 | Production signal: the API's per-request `User-Agent` log, watched for `ListOrders` timeouts and 429s per library version | owner, t70 |
| t48 | This file is where the feature's reasoning is kept | say-it-once#feature-reasoning-in-design-doc |
| t49 | No epic has a slice 0 | thin-vertical-slice#needs-slice-zero |
| t102 | Pagination is cut into two vertical slices, the iterator then the page call | thin-vertical-slice#one-slice-not-split (case 1); owner, t59 |
| t50 | Error kinds are cut into one vertical slice per kind, rate limited first | thin-vertical-slice#one-slice-not-split (case 1); owner, t69 |
| t51 | ListOrders retirement, field details and the retry transport are one slice each | thin-vertical-slice#one-slice-not-split (case 4) |
| t52 | Pagination ships first | owner, t2 |

Shared resources that parallel stories would collide on, settled here:

- **The request-building code**, which sets the query, headers and
  `GetBody`. It is edited by the version story, both pagination stories and
  the retry transport, so they run serially in that order.
- **The response classifier.** It is edited only by the error-kinds and
  field-details stories, so they run serially.
- **The README's errors section.** It is edited only by the error stories.
- **The recording corpus.** The pin story builds it, and no later story
  changes a recording in it. A story may add new recordings.

---

## Shared stories (no epic)

### Story S1: Pin the v1 contract before anything changes

Structural. It adds checks of today's behaviour and changes no behaviour.
Every later story needs it to show that it breaks nothing.

Acceptance:
- CI fails a change whose exported API is incompatible with the last v1
  release tag.
- For each README string, a test sends the response that produces it and
  gets that exact text: 404 `"orders: not found"`, 429 `"orders: rate limited"`,
  422 `"orders: invalid input"`, 500 `"orders: request failed"`.
- A corpus of recordings in today's format, at least one for each of
  `ListOrders`, `GetOrder`, `CreateOrder`, `UpdateOrder` and `CancelOrder`,
  replays through the recorded-response transport and gives today's
  results.
- The stub API's list, 404, 429 and 422 responses validate against the
  repo copy of the API's OpenAPI spec.

Black-box: none.

Notes:
- The compatibility check can run `gorelease` or `apidiff` against the last
  `v1.*` tag. The tool is the implementer's choice.

### Story S2: Tell the API team which library version sent each request

As the library's maintainer, I need each request to name the library
version that sent it, so that I can see a release failing in the API's
logs.

Acceptance:

```gherkin
Scenario: a request names the library
  Given a client built from a module whose build info has no version
  When the developer calls GetOrder "o-42"
  Then the API receives a User-Agent of "orders-go/(devel)"

Scenario Outline: the version is taken from the caller's build
  Given the caller's build info lists orders-go at <version>
  When the User-Agent is formed
  Then it is "<user agent>"

  Examples:
    | version | user agent         |
    | v1.9.0  | orders-go/v1.9.0   |
    | (devel) | orders-go/(devel)  |
```

Black-box: a request names the library.

Depends on: S1.

Notes:
- `runtime/debug.ReadBuildInfo` lists the module under its path in `Deps`.
  Pass the build info into the function that forms the header, so the
  outline is a unit table.

---

## Epic A: Pagination

As an outside developer whose account has many orders, I need to list my
orders one page at a time, so that I get all of them without the call
timing out.

Done when: a large account can list all its orders without timing out
(owner, t8).

Verification:
- Entry point: `client.All(ctx)` and `client.ListPage(ctx, cursor)`.
- Observed: the orders yielded or returned, the cursor, and the error.
- Stubbed: the REST API.

```gherkin
Scenario: every order of a large account is listed once
  Given account A with 230 orders, O1 to O230, in the API's order
  When the developer iterates client.All to the end
  Then the iterator yields O1 to O230 in that order, each once
  And Err returns nil

Scenario: a page fails part way
  Given account A with 230 orders, O1 to O230
  And the API answers the request for the third page with 500
  When the developer iterates client.All to the end
  Then the iterator yields O1 to O200
  And Err returns an error whose text is "orders: request failed"
```

Unhappy pick: a list that ends early as if it were complete is a wrong
result the caller can't see. It ranks above a timeout, which is degraded
service (owner approved, t68).

### Story A1: List every order of a large account without timing out

Slice 1, the walking skeleton.

As an outside developer whose account has many orders, I need to walk all
my orders page by page, so that I get all of them without the call timing
out.

Out of scope: resuming from a stored cursor (A2).

Acceptance:

```gherkin
Scenario: every order of a large account is listed once
  Given account A with 230 orders, O1 to O230, in the API's order
  When the developer iterates client.All to the end
  Then the iterator yields O1 to O230 in that order, each once
  And Err returns nil

Scenario: a page fails part way
  Given account A with 230 orders, O1 to O230
  And the API answers the request for the third page with 500
  When the developer iterates client.All to the end
  Then the iterator yields O1 to O200
  And Err returns an error whose text is "orders: request failed"

Scenario: an account with no orders
  Given account A with no orders
  When the developer iterates client.All to the end
  Then the iterator yields no order
  And Err returns nil

Scenario Outline: the last page ends the walk
  Given account A whose only page holds O1 to O3 and has next_cursor <marker>
  When the developer iterates client.All to the end
  Then the iterator yields O1 to O3
  And the API received one request

  Examples:
    | marker |
    | absent |
    | ""     |
```

- Every page request carries `limit=100`, and each request after the first
  carries as `cursor` the previous page's `next_cursor`.
- `Iterator`'s doc comment says it is not safe for concurrent use.

Black-box: every order of a large account is listed once; a page fails
part way.

Constraints:
- The iterator fetches a page only when the previous one is used up, so no
  single request covers the whole account.
- `go.mod` still declares `go 1.21`.

Depends on: S2.

### Story A2: Resume listing my orders from a cursor I stored

Slice 2, vertical.

As an outside developer whose listing stopped part way, I need to pick up
from a cursor I stored, so that I don't start over.

Acceptance:

```gherkin
Background:
  Given account A with 120 orders, O1 to O120, in the API's order

Scenario: the first page and its cursor
  When the developer calls ListPage with cursor ""
  Then the page holds O1 to O50
  And its NextCursor is "c-50", the API's next_cursor

Scenario: resuming from a stored cursor
  When the developer calls ListPage with cursor "c-50"
  Then the page holds O51 to O100
  And its NextCursor is "c-100"

Scenario: the last page has no cursor
  When the developer calls ListPage with cursor "c-100"
  Then the page holds O101 to O120
  And its NextCursor is ""
```

- A `ListPage` request carries no `limit` parameter. It carries `cursor`
  only when the caller gave a non-empty one, exactly as given.

Black-box: none.

Depends on: A1.

---

## Epic B: Moving off ListOrders

As the library's maintainer, I need callers to move off `ListOrders(ctx)`,
so that I can stop maintaining it.

Done when: every caller has been told, through release notes and the
changelog, what to use instead, and that `ListOrders` goes away in the
September major version (owner, t8).

Verification:
- Entry point: `client.ListOrders(ctx)`, plus the shipped docs.
- Observed: what `ListOrders` returns, and the text of the doc comment,
  the changelog and the release notes.
- Stubbed: the REST API.

```gherkin
Scenario: ListOrders still lists every order
  Given account A with 30 orders, O1 to O30
  When the developer calls ListOrders
  Then it returns O1 to O30 in the API's order

Scenario: a ListOrders failure keeps today's text
  Given the API answers ListOrders with 500
  When the developer calls ListOrders
  Then the error's text is "orders: request failed"
```

### Story B1: Tell callers what replaces ListOrders before it goes in September

As the library's maintainer, I need callers to move off `ListOrders(ctx)`,
so that I can stop maintaining it.

Out of scope: removing `ListOrders`. That happens in v2.

Acceptance:

```gherkin
Scenario: ListOrders still lists every order
  Given account A with 30 orders, O1 to O30
  When the developer calls ListOrders
  Then it returns O1 to O30 in the API's order

Scenario: a ListOrders failure keeps today's text
  Given the API answers ListOrders with 500
  When the developer calls ListOrders
  Then the error's text is "orders: request failed"
```

- `ListOrders`'s doc comment has a paragraph that starts `Deprecated:`,
  names `Client.All` and `Client.ListPage`, and says `ListOrders` is
  removed in v2, due September 2027.
- `CHANGELOG.md`'s entry for the release names the deprecation, both
  replacements and the September 2027 removal.
- The release notes for the release say the same.
- The `ListOrders` recordings in S1's corpus replay unchanged.

Black-box: ListOrders still lists every order; a ListOrders failure keeps
today's text.

Depends on: A2.

---

## Epic C: Error kinds

As an outside developer, I need to check in code which kind of failure a
call hit, so that my program handles not found, rate limited and invalid
input each its own way.

Done when: a caller can check in code for not found, rate limited or
invalid input without matching strings, and the README strings still work
(owner, t8).

Verification:
- Entry point: any `orders.Client` call, checked with `errors.Is` and
  `errors.As`.
- Observed: the error's kind, its data and its text.
- Stubbed: the REST API.

```gherkin
Scenario: a missing order is not found
  Given the API answers GetOrder "o-42" with 404
  When the developer calls GetOrder "o-42"
  Then errors.Is(err, orders.ErrNotFound) is true
  And errors.As gives a NotFoundError with OrderID "o-42"
  And the error's text is "orders: not found"

Scenario: a server error is none of the kinds
  Given the API answers GetOrder "o-42" with 500
  When the developer calls GetOrder "o-42"
  Then errors.Is(err, orders.ErrRateLimited) is false
  And errors.Is(err, orders.ErrNotFound) is false
  And errors.Is(err, orders.ErrInvalidInput) is false
  And the error's text is "orders: request failed"
```

Unhappy pick: a misclassified kind is a wrong result the caller acts on. A
changed string is caught by S1 and t47 (owner approved, t68). The unhappy
scenario grows one Then line with each kind's story.

### Story C1: Tell a rate-limited call apart in code

Slice 1, the walking skeleton.

As an outside developer, I need to check in code that a call was rate
limited, so that my program can wait and try again.

Acceptance:

```gherkin
Scenario Outline: a 429 from any call is rate limited
  Given the API answers <call> with 429 and Retry-After "7"
  When the developer makes <call>
  Then errors.Is(err, orders.ErrRateLimited) is true
  And errors.As gives a RateLimitError with RetryAfter 7s
  And the error's text is "orders: rate limited"

  Examples:
    | call                           |
    | ListOrders                     |
    | ListPage                       |
    | All, read from Err             |
    | GetOrder "o-42"                |
    | CreateOrder                    |
    | UpdateOrder "o-42"             |
    | CancelOrder "o-42"             |

Scenario Outline: the wait the API asked for is read as whole seconds
  Given the API answers GetOrder "o-42" with 429 and Retry-After <header>
  When the developer calls GetOrder "o-42"
  Then errors.As gives a RateLimitError with RetryAfter <wait>

  Examples:
    | header | wait |
    | "0"    | 0s   |
    | "120"  | 120s |
    | "abc"  | 0s   |

Scenario: a server error is not rate limited
  Given the API answers GetOrder "o-42" with 500
  When the developer calls GetOrder "o-42"
  Then errors.Is(err, orders.ErrRateLimited) is false
  And the error's text is "orders: request failed"
```

- The README's errors section shows how to check `orders.ErrRateLimited`
  and read `RateLimitError.RetryAfter`, and says the text is unchanged.

Black-box: a server error is not rate limited.

Depends on: S1.

### Story C2: Tell a missing order apart in code

Slice 2, vertical.

As an outside developer, I need to check in code that an order was not
found, so that my program can drop or recreate its own record of it.

Acceptance:

```gherkin
Scenario Outline: a missing order is not found
  Given the API answers <call> "o-42" with 404
  When the developer calls <call> "o-42"
  Then errors.Is(err, orders.ErrNotFound) is true
  And errors.As gives a NotFoundError with OrderID "o-42"
  And the error's text is "orders: not found"

  Examples:
    | call        |
    | GetOrder    |
    | UpdateOrder |
    | CancelOrder |

Scenario: a server error is not "not found"
  Given the API answers GetOrder "o-42" with 500
  When the developer calls GetOrder "o-42"
  Then errors.Is(err, orders.ErrNotFound) is false
```

- The README's errors section shows how to check `orders.ErrNotFound` and
  read `NotFoundError.OrderID`.

Black-box: the GetOrder row of a missing order is not found.

Depends on: C1.

### Story C3: Tell refused input apart in code

Slice 3, vertical.

As an outside developer, I need to check in code that the API refused my
input, so that my program can ask its user to correct it.

Out of scope: which fields were wrong (Epic D).

Acceptance:

```gherkin
Scenario Outline: refused input is invalid input
  Given the API answers <call> with 422
  When the developer makes <call>
  Then errors.Is(err, orders.ErrInvalidInput) is true
  And the error's text is "orders: invalid input"

  Examples:
    | call               |
    | CreateOrder        |
    | UpdateOrder "o-42" |

Scenario: a server error is not invalid input
  Given the API answers CreateOrder with 500
  When the developer calls CreateOrder
  Then errors.Is(err, orders.ErrInvalidInput) is false
```

- The README's errors section shows how to check `orders.ErrInvalidInput`.

Black-box: none.

Depends on: C2.

---

## Epic D: Field details

As an outside developer, I need to see every field that was wrong in an
invalid request, so that I can tell my own user what to fix.

Done when: a caller can read every wrong field from an invalid-input error
(owner, t8).

Verification:
- Entry point: `CreateOrder` and `UpdateOrder`, read with `errors.As`.
- Observed: `InvalidInputError.Fields`.
- Stubbed: the REST API.
- The black-box pair is both of D1's scenarios.

### Story D1: Read every wrong field of a refused request

As an outside developer, I need to see every field that was wrong in an
invalid request, so that I can tell my own user what to fix.

Acceptance:

```gherkin
Scenario: every wrong field is reported
  Given the API answers CreateOrder with 422 and body {"errors":[{"field":"quantity","code":"out_of_range","message":"must be 1 to 100"},{"field":"ship_to.postcode","code":"required","message":"is required"}]}
  When the developer calls CreateOrder
  Then errors.As gives an InvalidInputError whose Fields are, in order:
    | Field            | Code         | Message          |
    | quantity         | out_of_range | must be 1 to 100 |
    | ship_to.postcode | required     | is required      |
  And errors.Is(err, orders.ErrInvalidInput) is true
  And the error's text is "orders: invalid input"

Scenario: an unreadable field list still reads as invalid input
  Given the API answers CreateOrder with 422 and body "<html>bad gateway</html>"
  When the developer calls CreateOrder
  Then errors.As gives an InvalidInputError with no Fields
  And errors.Is(err, orders.ErrInvalidInput) is true
  And the error's text is "orders: invalid input"
```

- An `UpdateOrder` 422 carries its fields the same way.
- The README's errors section shows how to read
  `InvalidInputError.Fields`.

Black-box: every wrong field is reported; an unreadable field list still
reads as invalid input.

Depends on: C3.

---

## Epic E: Retry transport

As an outside developer whose calls get rate limited, I need a transport
that retries them with backoff, so that I don't write my own retry loop.

Done when: a caller can opt into a transport that retries rate-limited
calls with backoff, and their existing tests on the recorded-response
transport still pass (owner, t8).

Verification:
- Entry point: an `orders.Client` built with
  `orders.NewRetryTransport(<HTTP transport>, orders.WithClock(clock))`.
- Observed: the call's result, the requests the API received, and when
  each was sent.
- Stubbed: the REST API. The clock is one the test controls.

```gherkin
Scenario: a call rate limited twice then succeeds
  Given the API answers GetOrder "o-42" with 429 and Retry-After "3", then 429 and Retry-After "5", then 200 with order o-42
  When the developer calls GetOrder "o-42"
  Then the call returns order o-42
  And the API received 3 requests
  And the second request was sent 3 s after the first
  And the third request was sent 5 s after the second

Scenario: a server error is not retried
  Given the API answers GetOrder "o-42" with 500
  When the developer calls GetOrder "o-42"
  Then the API received 1 request
  And the error's text is "orders: request failed"
```

Unhappy pick: repeating a request the API acted on would damage data. It
ranks above retries that never stop, which is degraded service (owner
approved, t68).

### Story E1: Let my calls ride out rate limiting without my own retry loop

Slice 1, the walking skeleton.

As an outside developer whose calls get rate limited, I need a transport
that retries them with backoff, so that I don't write my own retry loop.

Out of scope: retrying anything but a 429, including network errors and
other statuses (owner, t7).

Acceptance:

```gherkin
Scenario: a call rate limited twice then succeeds
  Given the API answers GetOrder "o-42" with 429 and Retry-After "3", then 429 and Retry-After "5", then 200 with order o-42
  When the developer calls GetOrder "o-42"
  Then the call returns order o-42
  And the API received 3 requests
  And the second request was sent 3 s after the first
  And the third request was sent 5 s after the second

Scenario: a server error is not retried
  Given the API answers GetOrder "o-42" with 500
  When the developer calls GetOrder "o-42"
  Then the API received 1 request
  And the error's text is "orders: request failed"

Scenario: the fifth rate-limited answer is returned
  Given the API answers every GetOrder "o-42" with 429 and Retry-After "1"
  When the developer calls GetOrder "o-42"
  Then the API received 5 requests
  And errors.Is(err, orders.ErrRateLimited) is true
  And errors.As gives a RateLimitError with RetryAfter 1s

Scenario: a rate-limited create is sent again with its body
  Given the API answers CreateOrder with 429 and Retry-After "1", then 201 with order o-7
  When the developer calls CreateOrder with quantity 3
  Then the call returns order o-7
  And the second request's body equals the first's

Scenario Outline: a wait that would reach the deadline is not taken
  Given the caller's context has a deadline 10 s from now
  And the API answers GetOrder "o-42" with 429 and Retry-After <header>, then 200 with order o-42
  When the developer calls GetOrder "o-42"
  Then the API received <requests> requests

  Examples:
    | header | requests |
    | "9"    | 2        |
    | "10"   | 1        |

Scenario: a cancelled context ends the wait
  Given the API answers GetOrder "o-42" with 429 and Retry-After "30"
  When the developer calls GetOrder "o-42" and cancels its context 5 s later
  Then the API received 1 request
  And errors.Is(err, context.Canceled) is true

Scenario Outline: the wait before each retry
  Given the API answered attempt <attempt> with 429 and Retry-After <header>
  When the next wait is worked out with random draw <draw>
  Then the wait is <wait>

  Examples:
    | attempt | header  | draw | wait   |
    | 1       | "3"     | 0.0  | 3s     |
    | 1       | "120"   | 0.0  | 120s   |
    | 1       | "0"     | 0.0  | 0s     |
    | 1       | absent  | 0.0  | 500ms  |
    | 1       | absent  | 1.0  | 1s     |
    | 2       | absent  | 1.0  | 2s     |
    | 3       | absent  | 1.0  | 4s     |
    | 4       | absent  | 0.0  | 4s     |
    | 4       | absent  | 1.0  | 8s     |
    | 1       | "abc"   | 1.0  | 1s     |
    | 6       | absent  | 1.0  | 30s    |
```

- The transport interface still has only `Do`. A transport a caller wrote
  against v1 compiles unchanged and can be wrapped by `NewRetryTransport`.
- S1's recording corpus replays unchanged through the recorded-response
  transport, both on its own and wrapped by `NewRetryTransport`.
- A request with a body and no `GetBody`, sent through `RetryTransport`
  directly, gets its first 429 back without a retry.
- The README has a section on the retry transport. It says the transport
  is opt-in, makes at most 5 attempts, honours `Retry-After` first, and
  never waits past the context deadline.

Black-box: a call rate limited twice then succeeds; a server error is not
retried.

Constraints:
- `RetryTransport` is safe for concurrent use by goroutines sharing one
  client.
- No computed backoff wait exceeds 30 s. `Retry-After` is never capped.

Depends on: C1, A2.

Notes:
- The "wait before each retry" outline is a unit table of the pure delay
  function (t20, t89). Row attempt 6 shows the cap, which five attempts
  never reach through the client.

---

## Dependency summary

```
S1 ─┬─ S2 ── A1 ── A2 ─┬─ B1
    │                  └─ E1
    └─ C1 ─┬─ C2 ── C3 ── D1
           └─ E1
```

- S1 lands first. After it, two lanes run in parallel: the request-path
  lane (S2 → A1 → A2 → B1) and the error lane (C1 → C2 → C3 → D1).
- E1 waits for both A2, because it shares the request-building code, and
  C1, because its final error is the rate-limited kind.
- B1 waits for A2, so that both replacements ship before the deprecation.
- Each epic ships in its own minor release (t43). Pagination ships first
  (t52).
