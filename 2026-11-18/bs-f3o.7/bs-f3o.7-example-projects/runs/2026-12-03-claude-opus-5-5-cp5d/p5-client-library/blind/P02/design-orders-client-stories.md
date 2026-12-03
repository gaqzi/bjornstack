# Orders client library: paging, error kinds, retrying transport

Three epics for the public Go client library of the orders REST API. Each
epic has its own goal, verification, design and stories. Every design
choice says what was decided and who decided it:

- a strategy step, cited as `<strategy>#<id>`;
- the owner's answer, cited as `t<n>`, the session thread where it was given;
- the first prompt, quoted;
- "the session's pick" for a builder's choice, with its reason.

What is true once all three ship (owner, t6): large accounts can list all
their orders page by page without timing out, and callers can check errors
by kind and see which fields were wrong. Every existing caller's code,
string matches and recorded-response tests still work unchanged.

Out of scope for all three epics (owner, t5):
- No changes to the REST API itself.
- No work that lands only in next year's major version.

## Assumptions made in the user's absence

The library's source was not readable in this session. The owner asked
(t1) for these to be written down as assumptions, and confirmed A6–A8
(t74). The implementer checks each one against the code first. If one
does not hold, they raise it with the owner before building on it.

- **A1.** The transport interface has one method that sends a request and
  returns a response or an error. The recorded-response transport finds
  each recorded response by matching the request's method, path and query.
- **A2.** `ListOrders(ctx) ([]Order, error)` sends one request with no
  cursor and receives every order in one response.
- **A3.** The API pages with a `cursor` and a `limit` query parameter, and
  each response carries `next_cursor`, which is empty on the last page.
- **A4.** The API answers 404 for not found. It answers 429 for rate
  limited, with a `Retry-After` header in seconds. It answers 422 for
  invalid input, with a body listing each field and its problem.
- **A5.** Errors today are built from fixed strings, and the README lists
  every one of them.
- **A6.** The client has `GetOrder(ctx, id)` and `CreateOrder(ctx, …)`.
- **A7.** The API answers an expired cursor with status 400 and the message
  "cursor expired".
- **A8.** The request a transport receives carries its body as bytes, so
  the request can be sent again.

Facts the owner stated:
- The API is run by another team and deploys on its own schedule (t19).
- The API team publishes an OpenAPI spec for the orders API (t67).
- A 429 means the API did nothing with the request (t68).
- A kept cursor expires after 24 hours (t72).
- About 300 importers can be reached only through the release notes and
  the changelog (t2).

## Shared verification (all epics)

| Decision | Source |
|---|---|
| The tests that drive the entry point are written in Go. | t7, the prompt: "We publish a Go client library" |
| The entry point is the library's exported client, called from a test package outside the library's own package. | t8, testing__black-box-integration#enter-through-public-interface |
| The orders API is stubbed by a local HTTP server that each test scripts. The library's HTTP transport runs for real. | t9, testing__black-box-integration#real-inside-stub-outside |
| Tests observe what the client's calls return and the requests the stubbed API received. | t10, from the owner's t6 (recorded-response tests must keep working) |
| One happy and one unhappy black-box scenario per epic. | t11, testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| Unit tests run on Go's standard `testing` package with `go test`. | t12, the session's pick: the standard harness, no extra dependency |
| These are proven in unit tests, not through the entry point: reading a page's cursor, telling error kinds apart, parsing field problems, working out each backoff delay. | t13, testing#push-tests-down, testing#layer-by-what-you-verify |
| The HTTP, recorded-response and retrying transports all pass one shared compliance suite. C1 builds it. Each transport supplies its own factory. | t14, compliance-test-suites#two-implementations-one-contract, compliance-test-suites#factory-per-implementation |
| There is a test for each error string the README lists, checking that the text is unchanged. B1 builds these tests. | t17, from the owner's t3 |
| Every release is checked with `gorelease` for exported API changes that break compatibility. A1 wires it in. | t18, the session's pick: it catches an export removed or changed |
| Consumer-side contract tests run against a stub of the orders API, because the API belongs to another team. | Owner, t19; testing__contract#tests-against-stub |
| The contract tests cover only what the library reads: the list endpoint's cursor fields, 404, 429 with `Retry-After`, and 422's field list. | t61, testing__contract#identify-what-you-use |
| The contract tests' expectations are also checked against the API team's OpenAPI spec. | Owner, t67; testing__contract#validate-against-artifact |

## Shared architecture (all epics)

| Decision | Source |
|---|---|
| The library's capability keeps the noun "orders". | t27, the prompt: "our public REST API for orders" |
| Transports keep the noun "transport". | t28, the prompt: "the library's transport interface" |
| New exports go in the package that holds the client today. No new packages. | t29, domain-first-packaging, SKIP WHEN (a single-purpose library) |
| No data is written by more than one part, so no owner is assigned. | t50, boundary-communication#find-shared-data |
| The library records nothing between calls. A stopped job resumes from the cursor its caller kept. | t53, owner t21 |
| The library changes nothing in the API while listing. Nothing in the API marks an order as handled. The caller's kept cursor is the caller's own record of progress. | Owner, t69 |
| The library keeps no copy of any order. | Owner, t70 |
| Accepted loss: an order deleted before a resumed job reaches it is not listed. It is gone from the API too, so not listing it is correct. | Owner, t71 |
| Accepted loss: a kept cursor expires after 24 hours. The caller then gets a plain error with the API's text and starts again with an empty cursor. The README says so. | Owner, t72 |
| Accepted loss: a listing shows what the API's cursor shows. Callers who need a consistent snapshot handle it themselves, and the docs say so. | Owner, t73 |
| No date is computed. Waits are measured as durations on Go's monotonic clock. No zone matters. | t54, utc-computation#convert-to-utc-on-entry, utc-computation#utc-unless-one-zone-matters |
| Each epic ships in its own minor release. | t55, many-more-much-smaller-steps#shared-rollback-fate |
| Any structural change, such as gathering today's error strings into one place, lands as its own commit before the behaviour that needs it. | t56, many-more-much-smaller-steps#mixed-structural-behavioral |
| Nothing goes behind a flag. New calls, types and the new transport are opt-in. | t57, flag-your-changes#decide-what-needs-flag |
| A release waits until all of these pass: the README-string tests, the compliance suite, the contract tests and `gorelease`. | t58, dont-fly-blind#no-failure-signals |
| Exports are limited to `Page`, `Client.ListPage`, the three error types, `FieldProblem` and `NewRetryingTransport`. | t59, intentionally-public#default-unexported |
| The reasoning behind the design is kept in this file. | t60, say-it-once#feature-reasoning-in-design-doc |
| There is no slice 0. The module, its tests and its release path already run. | t62, thin-vertical-slice#needs-slice-zero |

Note on t29: domain-first-packaging has no id for its skip; the citation
names the file and its section.

Every unit test and black-box test is written in Go and run with
`go test`.

---

# Epic A — Page through a large account's orders

As a developer whose account has many orders, I need to fetch orders one
page at a time, so that I can read all of them without the call timing
out.

Out of scope:
- List calls other than orders (owner, t2).
- A consistent snapshot across pages (owner, t73).
- Changes to the REST API.
- Work that lands only in the major version.

## Verification

What the caller does next (owner, t21): they handle each order as it
arrives, and they keep the cursor so that a stopped job can resume.

```gherkin
Scenario: happy path — an account's orders arrive page by page
  Given an account with 250 orders
  And the API serves 100 orders per page
  When the caller calls ListPage from an empty cursor until Next is empty
  Then the caller has received 250 orders
  And each order exactly once, in the API's order

Scenario: unhappy path — a failure on page 2 does not look like the end
  Given an account with 250 orders
  And the API serves 100 orders per page
  And the API answers the second page with status 503
  When the caller calls ListPage from an empty cursor until it gets an error
  Then the first call returned 100 orders and a non-empty Next
  And the second call returned no page and an error
```

The owner approved both scenarios (t20). The unhappy one ranks first
because a silently short listing is a wrong result the caller cannot
detect (testing__black-box-integration#one-happy-one-unhappy).

## Architecture

| Decision | Source |
|---|---|
| A page is `orders.Page`, with fields `Orders` and `Next`. `Next` is empty on the last page. | t30, domain-first-packaging#exports-extend-package-name |
| The paged call is `Client.ListPage(ctx, cursor)`. An empty cursor asks for the first page. It is not an iterator, because an iterator would hide the cursor callers keep. | t31, owner t21 |
| The library sends no page size, so the API's default applies. | t32, intentionally-public#default-unexported |
| `ListOrders(ctx)` keeps sending exactly the request it sends today, so callers' recordings still match. | t33, owner t6; grow-dont-break#classify-additive-or-subtractive |
| `ListOrders` keeps working until the major version in September 2027, and is removed only then. | Owner, t2 |
| `ListOrders` gets a Go `Deprecated:` doc paragraph naming `Client.ListPage`. | t34, grow-dont-break#deprecate-external-contracts |
| The changelog and release notes announce the deprecation and the removal date. | t35, owner t2; grow-dont-break#announce-major-break |
| Reading the next cursor from a response is a pure function the client calls. | t47, compute-or-coordinate#logic-apart-from-collaborators |
| Paging is written for orders alone, with no general pager. | t52, earned-abstraction#keep-duplication-under-three |
| Cut: two vertical slices, paged listing first and the `ListOrders` deprecation second. Paging is first because large accounts are failing today. | t63, thin-vertical-slice#one-slice-not-split; owner t20 |

---

## A1. List a large account's orders page by page

Slice 1, the walking skeleton.

As a developer whose account has many orders, I need to fetch orders one
page at a time, so that I can read all of them without the call timing
out.

Out of scope: the deprecation of `ListOrders` (A2).

Acceptance:

```gherkin
Scenario: an account's orders arrive page by page
  Given an account with 250 orders
  And the API serves 100 orders per page
  When the caller calls ListPage from an empty cursor until Next is empty
  Then the caller has received 250 orders
  And each order exactly once, in the API's order

Scenario: a stopped job resumes from its kept cursor
  Given an account with 250 orders
  And the API serves 100 orders per page
  And the caller kept Next from the first page
  When the caller calls ListPage from that cursor until Next is empty
  Then the caller has received the last 150 orders, in the API's order

Scenario: a failure on page 2 does not look like the end
  Given an account with 250 orders
  And the API serves 100 orders per page
  And the API answers the second page with status 503
  When the caller calls ListPage from an empty cursor until it gets an error
  Then the first call returned 100 orders and a non-empty Next
  And the second call returned no page and an error

Scenario: an account with no orders
  Given an account with no orders
  When the caller calls ListPage with an empty cursor
  Then the page holds 0 orders
  And its Next is empty

Scenario: an expired cursor
  Given the API answers cursor "c-old" with status 400 and message "cursor expired"
  When the caller calls ListPage with cursor "c-old"
  Then the call returns no page and an error whose text holds "cursor expired"
```

- `ListOrders(ctx)` sends one request with the same method, path and
  query as before this story.
- The README's paging section says a kept cursor expires after 24 hours,
  and that the caller then starts again with an empty cursor.
- The README's paging section says a listing is not a consistent
  snapshot: orders changed or deleted during a listing show as the API's
  cursor shows them.

Black-box: the 250-order listing and the page-2 failure.

Notes:
- This story wires `gorelease` and the list endpoint's contract tests.

---

## A2. Tell ListOrders callers to move to paged listing

Slice 2, vertical.

As a developer who calls `ListOrders` today, I need to be told it is
going away and what replaces it, so that I can move before the major
version removes it.

Out of scope: removing `ListOrders` (owner, t2: not before the major
version).

Acceptance:
- `ListOrders`'s doc comment has a `Deprecated:` paragraph naming
  `Client.ListPage`.
- The CHANGELOG entry for the release says `ListOrders` is deprecated,
  names `Client.ListPage`, and says `ListOrders` is removed in the
  September 2027 major version.
- The release notes for the release say the same.

Black-box: none.

Depends on: List a large account's orders page by page.

---

# Epic B — Errors callers can check by kind

As a developer calling the orders API, I need errors my code can check by
kind, so that my program can handle not found, rate limited and invalid
input differently.

Out of scope:
- Changing the text of any shipped error (owner, t3).
- Error kinds beyond these three.

## Verification

What the caller does next with each kind (owner, t24):
- **Not found:** treats the order as missing.
- **Rate limited:** waits as long as the API asked, then tries again.
- **Each field problem:** shows it to the caller's own user against that
  field.
- **A failure of none of the three kinds:** stays a plain error with
  today's text, so existing string matches keep working.

```gherkin
Scenario: happy path — an invalid create lists each wrong field
  Given the API answers a create with status 422 and problems quantity "must be at least 1" and email "must contain @"
  When the caller calls CreateOrder with quantity 0 and email "bob.example"
  Then the error is an orders.InvalidInputError
  And its Problems are quantity "must be at least 1" then email "must contain @"
  And its text is the README's string for invalid input

Scenario: unhappy path — a failure of no kind keeps today's text
  Given the API answers the next call with status 500
  When the caller calls GetOrder for "ord-1"
  Then the error is none of NotFoundError, RateLimitedError or InvalidInputError
  And its text is the text the library returned for a 500 before this epic
```

The owner approved the happy path (t23) and chose the unhappy path (t22).
A changed text silently breaks about 300 importers' string matches.

## Architecture

| Decision | Source |
|---|---|
| The three kinds are the types `orders.NotFoundError`, `orders.RateLimitedError` and `orders.InvalidInputError`. Callers check them with `errors.As`. | t36, failure-identity#compare-identity-not-text |
| `RateLimitedError.RetryAfter` holds the wait the API asked for, and is zero when the API gave none. | t37, owner t24 |
| `InvalidInputError.Problems` lists every `orders.FieldProblem{Field, Message}` in one error. | t38, failure-identity#split-by-what-caller-acts-on; owner t3 |
| Each kind's `Error()` returns exactly the text shipped today. | t39, owner t3 |
| Every other failure stays a plain error with today's text. | t40, owner t24 |
| The client turns the API's status and body into these kinds after the transport returns. Doing it inside each transport would make callers' own transports behave differently. | t41, failure-identity#translate-at-entry |
| Mapping a status and body to an error kind is a pure function the client calls. | t48, compute-or-coordinate#logic-apart-from-collaborators |
| Cut: one vertical slice per kind. Rate limited goes first, because large accounts hit it today and Epic C depends on it. Invalid input is second and not found third. | t64, thin-vertical-slice#one-slice-not-split; owner t66 |

failure-identity#message-for-the-fixer is not applied to the shipped
texts: the owner fixed them as they are (t3). New data goes in fields,
not in the text.

---

## B1. Recognise a rate-limited call and how long to wait

Slice 1, the walking skeleton.

As a developer whose calls get rate limited, I need to recognise that
error in code and read how long to wait, so that my program can wait and
try again instead of failing.

Out of scope: retrying for the caller (Epic C).

Acceptance:

```gherkin
Scenario Outline: a rate-limited answer carries its wait
  Given the API answers the next call with status 429 and Retry-After <header>
  When the caller calls GetOrder for "ord-1"
  Then the error is an orders.RateLimitedError
  And its RetryAfter is <wait>
  And its text is the README's string for rate limited

  Examples:
    | header | wait |
    | "2"    | 2s   |
    | absent | 0    |

Scenario: a failure of no kind keeps today's text
  Given the API answers the next call with status 500
  When the caller calls GetOrder for "ord-1"
  Then the error is none of NotFoundError, RateLimitedError or InvalidInputError
  And its text is the text the library returned for a 500 before this epic
```

- The README's errors section shows checking `RateLimitedError` with
  `errors.As` and reading `RetryAfter`.
- The README's list of shipped error strings is unchanged.

Black-box: the 500 answer.

Notes:
- This story builds the README-string tests and the 429 contract test.

---

## B2. Show callers every field that was wrong

Slice 2, vertical.

As a developer whose request was refused as invalid, I need to see every
field that was wrong, so that I can show my own user what to fix.

Acceptance:

```gherkin
Scenario: an invalid create lists each wrong field
  Given the API answers a create with status 422 and problems quantity "must be at least 1" and email "must contain @"
  When the caller calls CreateOrder with quantity 0 and email "bob.example"
  Then the error is an orders.InvalidInputError
  And its Problems are quantity "must be at least 1" then email "must contain @"
  And its text is the README's string for invalid input

Scenario: a 422 with no field list
  Given the API answers a create with status 422 and no field list
  When the caller calls CreateOrder with quantity 0
  Then the error is an orders.InvalidInputError
  And its Problems is empty
```

- The README's errors section shows reading `Problems`.

Black-box: the invalid create.

Depends on: Recognise a rate-limited call and how long to wait. Both
stories edit the same mapping function.

Notes:
- This story builds the 422 contract test.

---

## B3. Recognise an order that does not exist

Slice 3, vertical.

As a developer looking up an order, I need to recognise in code that it
does not exist, so that my program can treat it as missing.

Acceptance:

```gherkin
Scenario: an unknown order
  Given the API answers order "ord-404" with status 404
  When the caller calls GetOrder for "ord-404"
  Then the error is an orders.NotFoundError
  And its text is the README's string for not found
```

- The README's errors section shows checking `NotFoundError`.

Black-box: none.

Depends on: Show callers every field that was wrong. Both stories edit
the same mapping function.

Notes:
- This story builds the 404 contract test.

---

# Epic C — A transport that retries rate-limited calls

As a developer whose calls get rate limited, I need a transport that
waits and retries for me, so that my calls succeed without retry code of
my own.

Out of scope:
- Retrying in the default HTTP transport (owner, t5).
- Retrying anything other than a 429 (t45).
- A new method on the transport interface (t42, t43).

## Verification

The output is the same response the caller already handles. Nothing new
reaches the caller except the error from Epic B once the retries run
out.

```gherkin
Scenario: happy path — two rate-limited answers, then success
  Given the caller's client uses NewRetryingTransport around the HTTP transport
  And the API answers the first two calls with status 429 and Retry-After "2"
  And the API answers the third call with order "ord-1"
  When the caller calls GetOrder for "ord-1"
  Then the caller gets order "ord-1"
  And the API received 3 requests, 2 seconds apart

Scenario: unhappy path — rate limited on every attempt
  Given the caller's client uses NewRetryingTransport around the HTTP transport
  And the API answers every call with status 429 and no Retry-After
  When the caller calls GetOrder for "ord-1"
  Then the error is an orders.RateLimitedError
  And the API received exactly 4 requests
```

The owner approved both scenarios (t26).

Mechanism: the retry sequence is time passing, so the black-box tests
build the retrying transport with a clock the test controls (t15,
time-in-tests#how-tests-get-times, time-in-tests#controlled-clock-as-collaborator).
The clock comes in through the internal package (t46). Each delay is
worked out from values passed in, with no clock, and is proven in unit
tests (t16, time-in-tests#clock-in-coordination-only).

## Architecture

| Decision | Source |
|---|---|
| The transport interface gains no method. A new required method would break every caller's own transport. | t42, grow-dont-break#add-new-alongside-old, grow-dont-break#classify-additive-or-subtractive |
| The retrying transport wraps any transport and is itself a transport, so it needs nothing new from the interface. | t43, owner's answer: "wrapping is enough" |
| It is built with `orders.NewRetryingTransport(inner)`. | t44, domain-first-packaging#exports-extend-package-name |
| It retries only a 429 answer, never a network error or any other status. | t45, owner t25 |
| The retry policy: wait exactly `Retry-After` when the API sends it. Otherwise wait 1s, then 2s, then 4s. Make at most 4 attempts in total. Stop waiting as soon as the caller's context is cancelled. | Owner, t25 |
| A retried request can never act twice, because a 429 means the API did nothing. | Owner, t68; design-for-replay#outside-effect-once-per-event |
| Its clock is passed in through an internal package that the library's own tests import. The exported constructor uses the real clock. | t46, intentionally-public#unexported-need-is-signal |
| Working out each retry delay is a pure function the retrying transport calls. | t49, compute-or-coordinate#logic-apart-from-collaborators |
| The three transports share only the existing interface. No shared code is extracted from them. | t51, earned-abstraction#evaluate-at-three |
| Cut: one slice. | t65, thin-vertical-slice#one-slice-not-split |

---

## C1. Retry a rate-limited call for the caller

Slice 1, the walking skeleton.

As a developer whose calls get rate limited, I need a transport that
waits and retries for me, so that my calls succeed without retry code of
my own.

Acceptance:

```gherkin
Scenario: two rate-limited answers, then success
  Given the caller's client uses NewRetryingTransport around the HTTP transport
  And the API answers the first two calls with status 429 and Retry-After "2"
  And the API answers the third call with order "ord-1"
  When the caller calls GetOrder for "ord-1"
  Then the caller gets order "ord-1"
  And the API received 3 requests, 2 seconds apart

Scenario: rate limited on every attempt
  Given the caller's client uses NewRetryingTransport around the HTTP transport
  And the API answers every call with status 429 and no Retry-After
  When the caller calls GetOrder for "ord-1"
  Then the error is an orders.RateLimitedError
  And the API received exactly 4 requests

Scenario Outline: the wait before the next attempt
  Given attempt <n> was answered 429 with Retry-After <header>
  Then the transport waits <wait> before the next attempt

  Examples:
    | n | header | wait     |
    | 1 | absent | 1s       |
    | 2 | absent | 2s       |
    | 3 | absent | 4s       |
    | 1 | "5"    | 5s       |
    | 4 | absent | no retry |

Scenario: the caller gives up while the transport waits
  Given the caller's client uses NewRetryingTransport around the HTTP transport
  And the API answers with status 429 and Retry-After "30"
  And the caller's context is cancelled 1 second into the wait
  When the caller calls GetOrder for "ord-1"
  Then the error is context.Canceled
  And the API received 1 request

Scenario Outline: other failures are not retried
  Given the caller's client uses NewRetryingTransport around the HTTP transport
  And the API answers <answer>
  When the caller calls GetOrder for "ord-1"
  Then the API received 1 request

  Examples:
    | answer             |
    | status 503         |
    | status 500         |
    | status 404         |
    | connection refused |
```

- Each retried request carries the same method, path, query and body as
  the first.
- The README's transports section says what the retrying transport
  retries, how long it waits, and that it makes at most 4 attempts.
- The README's transports section says the default HTTP transport does
  not retry.

Black-box: the two-429s success and the rate limited on every attempt.

Depends on: Recognise a rate-limited call and how long to wait.

Notes:
- This story builds the shared transport compliance suite. The HTTP,
  recorded-response and retrying transports each run it with their own
  factory.

---

# Dependency summary

| Story | Depends on |
|---|---|
| List a large account's orders page by page | — |
| Tell ListOrders callers to move to paged listing | List a large account's orders page by page |
| Recognise a rate-limited call and how long to wait | — |
| Show callers every field that was wrong | Recognise a rate-limited call and how long to wait |
| Recognise an order that does not exist | Show callers every field that was wrong |
| Retry a rate-limited call for the caller | Recognise a rate-limited call and how long to wait |

- **Epics A and B can run in parallel.** The one thing they share is the
  function that maps API responses to errors. B owns that function, and
  `ListPage` returns whatever it returns, so A1 does not change it.
- **Epic B's stories run in order.** All three edit that same mapping
  function.
- **Epic C starts once B1 has landed.**
- **Each epic ships in its own minor release** (t55). A1 goes first,
  because paging is the most wanted change (t20).
