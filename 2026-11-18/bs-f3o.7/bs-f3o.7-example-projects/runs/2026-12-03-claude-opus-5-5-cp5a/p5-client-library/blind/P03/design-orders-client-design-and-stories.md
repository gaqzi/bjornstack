# Orders client library: design and stories

The Go client library for the public orders REST API is improved without breaking the
roughly 300 outside developers who import it. The work is five features, shipped in
the owner's order, A to E (owner, t1: "Pagination comes first because it's the most
wanted change: large accounts are failing today").

| Feature | What it gives |
|---|---|
| A | Listing a large account's orders page by page |
| B | Callers moved off `ListOrders(ctx)` before it is removed |
| C | Errors that callers check in code |
| D | Every wrong field of a refused request, with its reason |
| E | A transport that waits out rate limits |

"Callers keep trusting the library" (want 6) is not a feature. It is a constraint on
all five (owner, t1).

## How decisions are recorded

Every design choice below says what was decided and who decided it. The "Decided by"
column takes one of these forms:

- **Owner, tN:** the owner's answer on thread tN of the definition session.
- **`strategy#step`:** the strategy step that settles it. The steps are in the
  project's guidance.
- **Prompt:** the first prompt's words, in quotes.
- **Session's pick, owner deferred (tN):** the owner handed the choice back on tN.
- **Session's pick:** a builder's choice that changes nothing the developer can do.
  Its reason is given in a few words.

Each decision keeps its thread number from the session. Correct one by that number.

---

## Shared out of scope

These lines apply to every feature (owner, t9: "Keep all three"):

- No changes to the REST API itself.
- No new API resources beyond orders.
- No change to how the HTTP transport authenticates or retries.

Also out of scope:

- Removing `ListOrders`. That is part of the v2 work (owner, t95).
- A page-size option (owner, t91).
- Exporting the transport compliance suite to callers (t59).

---

## Shared verification

| # | Decision | Decided by |
|---|---|---|
| t10 | The tests that drive the library are written in Go. | Prompt: "We publish a Go client library" |
| t11 | Unit tests run in Go under `go test`. | Prompt: "Go client library" |
| t12 | Black-box tests reach the library only through its exported API, from a separate test package. | public-api-surface-testing#tests-outside-package |
| t13 | A local HTTP server inside each test stands in for the orders REST API. Everything in the library runs for real. | testing__black-box-integration#real-inside-stub-outside |
| t14 | Each black-box test observes what the call returns to the developer and the requests the stand-in API received. | testing__black-box-integration#enter-through-public-interface |
| t15 | Each shipped error string listed in the README is a contract test run on every change. | Owner, t7 (C: "the error strings we have shipped, which are listed in the README, still match") |
| t16 | Recorded-response tests written against the current release are contract tests run on every change. So is a caller-style transport written against today's interface. | Owner, t7 (E: "callers' existing transports and recorded-response tests keep working unchanged") |
| t17 | A failing contract test in those suites blocks the change. | testing__contract#failing-contract-blocks-change |
| t18 | One shared compliance test function, given a transport factory, runs against the HTTP, recorded-response and retry transports. | compliance-test-suites#two-implementations-one-contract |
| t25 | Consumer-side contract tests run against the orders API. Reason: the API is built by the same team but ships through its own deploy pipeline. | Owner, t25 |
| t37 | Those contract tests check the library's requests, and the responses it reads, against the API's published OpenAPI spec. | testing__contract#validate-against-artifact |
| t38 | Those contract tests cover only the endpoints, fields and statuses the library uses. | testing__contract#identify-what-you-use |
| t19 | The retry transport's backoff delays are computed from values passed in and unit-tested without a clock. | time-in-tests#how-tests-get-times (case 1) |
| t20 | The black-box test of retries happening in sequence uses a clock the test controls, passed in where the transport is built. | time-in-tests#controlled-clock-as-collaborator |
| t74 | Every release runs `gorelease` against the last release. Any incompatible change fails it. | dont-fly-blind#no-failure-signals |

**Black-box budget:** one happy and one unhappy scenario per feature boundary
(testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy).
Every other rule is proven in Go unit tests of the function that holds it
(testing#push-tests-down).

**What the developer does with each output next.** The owner decided each of these:

| Output | What the developer does next | Decided by |
|---|---|---|
| Each order the iterator yields | Processes it | Owner, t30 |
| The cursor | Stores it to resume a listing later, so cursors must stay usable across calls | Owner, t30 |
| A rate-limited error | Waits and retries, so the error carries the API's wait when the API gives one | Owner, t31 |
| Each field problem of an invalid-input error | Shows it beside that field, using the API's field name and the reason text | Owner, t33 |
| The rate-limited error the retry transport gives up with | Reports the failure and does not retry it | Owner, t36 |
| The deprecation notice | Moves to the named replacement | Owner, t3 |

---

## Architecture (shared)

| # | Decision | Decided by |
|---|---|---|
| t55 | The library's capability keeps the prompt's noun "orders". | Prompt: "our public REST API for orders" (domain-first-packaging#name-for-domain) |
| t56 | The transports keep the prompt's noun "transport". | Prompt: "the library's transport interface" |
| t57 | No new packages are added. | domain-first-packaging, SKIP WHEN ("a single-purpose library") |
| t96 | New exports go in the package that already holds `Client`, which this file calls `orders`. | Session's pick, owner deferred (t88): callers' imports stay unchanged |
| t97 | The exported names are those listed below. | Session's pick, owner deferred (t89): matches `ListOrders`/`GetOrder`, and no export repeats the package name (domain-first-packaging#exports-extend-package-name) |
| t58 | Every other new name is unexported. | intentionally-public#default-unexported |
| t59 | The compliance suite stays unexported. | intentionally-public#promote-on-concrete-need |
| t60 | The retry transport takes its clock as an exported construction option. | public-api-surface-testing#unreachable-behavior-is-signal |
| t61 | Turning a status, headers and body into not found, rate limited or invalid input is a pure function, unit-tested on literal responses. | compute-or-coordinate#logic-apart-from-collaborators |
| t62 | That translation runs in the client, where a transport's answer enters the library's code. | failure-identity#translate-at-entry |
| t51 | An error's text stays exactly the string shipped in the README. Values such as the order id are carried as data, never added to the text. This also applies to errors from the new page call and the iterator. | Owner, t29 (with grow-dont-break#deprecate-external-contracts) |
| t79 | `ListOrders`, `GetOrder`, `CreateOrder` and the page call all return the typed errors. | Owner, t7 |
| t63 | The delay before each retry is a pure function of the attempt number, the `Retry-After` value and a jitter value passed in. | compute-or-coordinate#logic-apart-from-collaborators |
| t64 | The retry transport is given the transport it wraps and its clock already built. | testing__unit#collaborators-received-set-up |
| t65 | The iterator only calls the page fetch in a loop, and stops when the API gives no next cursor. | compute-or-coordinate#logic-apart-from-collaborators |
| t66 | No data is written by more than one part, so no owner needs choosing. | boundary-communication#find-shared-data |
| t67 | The library stores nothing between calls. Resuming a listing relies on the cursor the developer keeps. | Owner, t30 |
| t68 | The retry transport wraps any one transport rather than becoming a shared base for them. | earned-abstraction#evaluate-at-three |
| t98 | No method is added to any transport interface. The retry transport wraps any transport, including callers' own and the recorded one. t21 (a new interface embedding today's) is withdrawn, because nothing is added. | Owner, t92 (today's method takes the context first), with session's pick, owner deferred (t6) |
| t69 | No time is turned into a date. Retry waits are durations on a monotonic clock. | utc-computation#convert-to-utc-on-entry |
| t70 | Every change in A to E is additive and ships in a minor release. | grow-dont-break#apply-additive-directly |
| t71 | Each feature ships in its own release. | many-more-much-smaller-steps#shared-rollback-fate |
| t72 | Any structural change is its own commit, kept apart from behaviour. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t73 | Nothing needs a flag, since every new call, type and transport is opt-in. | flag-your-changes#decide-what-needs-flag |
| t75 | Why `ListOrders` is deprecated, and why the error strings are frozen, is kept in this file (see "Feature reasoning"). | say-it-once#feature-reasoning-in-design-doc |
| t76 | Each frozen error string carries a one-line comment saying callers match on it. | say-it-once#write-rule-where-keeper-reads |
| t80 | There is no slice 0. All new code runs behind the existing client and transport. | thin-vertical-slice#needs-slice-zero |

The table cites domain-first-packaging's SKIP WHEN section, which has no step id.

**Exported names (t97, assuming the package is `orders`, t96):**

- `(*Client).ListOrdersPage(ctx, cursor string) (orders.Page, error)`, where `orders.Page` is `{Orders []Order; NextCursor string}`.
- `(*Client).AllOrders(ctx, cursor string) *orders.Iterator`, with `Next() bool`, `Order() Order`, `Cursor() string` and `Err() error`.
- `orders.NotFoundError{OrderID}`, `orders.RateLimitedError{RetryAfter time.Duration}` and `orders.InvalidInputError{Fields []FieldError}`. Callers check each with `errors.As`.
- `orders.FieldError{Field, Message}`, mirroring the API's JSON.
- `orders.NewRetryTransport(inner Transport, ...RetryOption)`, `orders.WithClock(orders.Clock)` and `orders.Clock`.

**Shared contracts the stories rely on:**

- Status 404 is not found, 429 is rate limited, and 422 is invalid input (owner, t47 and t32). Status 400 on a refused cursor is also invalid input (owner, t101).
- Each kind's text is exactly its README string (owner, t48):
  - `orders: not found`
  - `orders: rate limited`
  - `orders: invalid input`
- Any other status is none of the three kinds (t61).

**Parallel work:** the README and the CHANGELOG are the only files that stories running
side by side share. Each story adds its own README section and its own CHANGELOG line.

### Feature reasoning (t75)

- **`ListOrders(ctx)` is deprecated.** It loads every order in one request, which
  times out for large accounts. `AllOrders` fetches one page at a time.
  - `ListOrders` cannot be removed or changed in a minor release, because outside
    callers depend on it (grow-dont-break#deprecate-external-contracts).
  - It keeps today's behaviour until the September 2027 major version (owner, t28 and t40).
  - The owner can reach callers only through the release notes and the changelog, so
    the notice goes there (owner, t3; grow-dont-break#announce-major-break).
- **The error strings are frozen.** About 300 importers match on the three README
  strings, and a silent change there costs the most trust (owner, t29). New code
  checks the error types instead (failure-identity#compare-identity-not-text).

---

## Epic A: List a large account's orders page by page

As a developer whose service lists a large account's orders through the library, I need to fetch the orders one page at a time, so that listing all of them finishes without timing out.

**Exit test (owner, t7):** a large account can list all its orders page by page without timing out.

**Out of scope:** a page-size option (owner, t91). Removing or changing `ListOrders` (owner, t28).

### Verification (approved, t49)

- **Entry point:** `AllOrders` on a client the test builds through the exported API.
- **Observed:** what the iterator yields, its `Err()`, and the list requests the stand-in API received.
- **Stubbed:** the orders REST API, as a local HTTP server.
- **Unhappy path:** a page failing partway, chosen as the top failure (t22, testing__black-box-integration#one-happy-one-unhappy). A short list that looks complete is a wrong result.

```gherkin
Background:
  Given account "acc-1" whose orders the API serves 2 per page
  And the API holds orders "o-1", "o-2", "o-3", "o-4", "o-5" and "o-6" for "acc-1", in that order

Scenario: a large account lists every order, page by page
  When the developer walks every order of "acc-1" with the all-orders iterator
  Then the iterator yields "o-1", "o-2", "o-3", "o-4", "o-5" and "o-6", in that order
  And Err() returns nil
  And the API received 3 list requests
  And the 2nd and 3rd requests each carried the cursor from the answer before it

Scenario: a page failing partway is reported, not hidden
  Given the API answers the request for the 2nd page with status 500
  When the developer walks every order of "acc-1" with the all-orders iterator
  Then the iterator yields "o-1" and "o-2", and then Next() returns false
  And Err() returns an error whose message names status 500
  And that error is none of not found, rate limited or invalid input
```

### Architecture

| # | Decision | Decided by |
|---|---|---|
| t26 | A offers both a page call that takes a cursor and an iterator that walks every page. | Owner, t26 |
| t39 | The iterator is a `Next()`/`Err()` style type, because the module declares Go 1.21. | Owner, t27 |
| t45 | A cursor the library hands out can be passed to a later page call to resume. | Owner, t30 |
| t90 | `Iterator.Cursor()` returns the cursor of the page holding the current order. A resume repeats at most one page and never skips an order. | Owner, t90 |
| t101 | The API refuses an expired or unknown cursor with 400. The library reports it as invalid input. | Owner, t101 |
| t104 | A2 checks the text of the 400 refusal. C3 checks its kind in code, since C3 creates the invalid-input kind. | Owner, t101 (A2 gains the scenario), with C3's rule |
| t81 | A is cut into two vertical slices, iterator first, because the iterator and the page call can be used apart. | thin-vertical-slice#one-slice-not-split (case 1), most wanted first per owner, t1 |

**Slices:** A1 is vertical and is slice 1. A2 is vertical.

### A1: List every order of a large account without timing out

Slice 1, the walking skeleton.

As a developer whose service lists a large account's orders, I need to walk every order one page at a time, so that the listing finishes without timing out.

Out of scope: resuming from a kept cursor, which is "Resume a listing from the cursor I kept". Choosing a page size.

Acceptance:

```gherkin
Background:
  Given account "acc-1" whose orders the API serves 2 per page
  And the API holds orders "o-1", "o-2", "o-3", "o-4", "o-5" and "o-6" for "acc-1", in that order

Scenario: a large account lists every order, page by page
  When the developer walks every order of "acc-1" with the all-orders iterator
  Then the iterator yields "o-1", "o-2", "o-3", "o-4", "o-5" and "o-6", in that order
  And Err() returns nil
  And the API received 3 list requests
  And the 2nd and 3rd requests each carried the cursor from the answer before it

Scenario: a page failing partway is reported, not hidden
  Given the API answers the request for the 2nd page with status 500
  When the developer walks every order of "acc-1" with the all-orders iterator
  Then the iterator yields "o-1" and "o-2", and then Next() returns false
  And Err() returns an error whose message names status 500
  And that error is none of not found, rate limited or invalid input
```

- The list request the library sends, and the page fields it reads, validate against the API's OpenAPI spec.

Black-box: both scenarios above, which are the epic's pair.

Constraints:
- The iterator holds at most one page of orders in memory at a time.
- `AllOrders` takes its cursor argument from this first release, since adding it later would break callers.
- `gorelease` reports no incompatible change against the last release.

Notes: the API's cursor parameter and page fields are named in its OpenAPI spec.

### A2: Resume a listing from the cursor I kept

As a developer whose service lists a large account's orders, I need to start from a cursor I kept, so that a listing that stopped resumes without missing an order.

Out of scope: choosing a page size.

Acceptance:

```gherkin
Background:
  Given account "acc-1" whose orders the API serves 2 per page
  And the API holds orders "o-1", "o-2", "o-3", "o-4", "o-5" and "o-6" for "acc-1", in that order
  And the API's cursor for the 2nd page is "c-2"
  And the API's cursor for the 3rd page is "c-3"

Scenario: a kept cursor fetches the page it names
  When the developer fetches the page of "acc-1" at cursor "c-2"
  Then the page holds "o-3" and "o-4"
  And the page's next cursor is "c-3"

Scenario: the last page has no next cursor
  When the developer fetches the page of "acc-1" at cursor "c-3"
  Then the page holds "o-5" and "o-6"
  And the page's next cursor is ""

Scenario Outline: the iterator's cursor names the page holding the current order
  When the developer walks every order of "acc-1" with the all-orders iterator up to "<order>"
  Then the iterator's cursor is "<cursor>"

  Examples:
    | order | cursor |
    | o-1   |        |
    | o-2   |        |
    | o-3   | c-2    |
    | o-4   | c-2    |
    | o-6   | c-3    |

Scenario: a walk resumed from a kept cursor misses no order
  When the developer walks every order of "acc-1" with the all-orders iterator from cursor "c-2"
  Then the iterator yields "o-3", "o-4", "o-5" and "o-6", in that order

Scenario: a cursor the API no longer accepts is refused, not hidden
  Given the API answers a page request at cursor "c-old" with status 400
  When the developer fetches the page of "acc-1" at cursor "c-old"
  Then the error's text is exactly "orders: invalid input"
```

- The page request with a cursor, and the 400 refusal, validate against the API's OpenAPI spec.

Black-box: none.

Constraints: `gorelease` reports no incompatible change against the last release.

Depends on: List every order of a large account without timing out.

---

## Epic B: Move callers off ListOrders

As the library's maintainer, I need callers moved off `ListOrders(ctx)`, so that I can remove it in the planned major version.

**Exit test (owner, t7):** ListOrders is deprecated with a replacement named in the release notes and changelog, and it is gone in the September major version.

**Out of scope:**
- Removing `ListOrders`, which is part of the v2 work (owner, t95). The "gone in September" half of the exit test is met there.
- Changing what `ListOrders` does (owner, t28).

### Verification

B is verified by facts someone can observe: the doc comment, the changelog entry and
the release notes. It adds no black-box pair (t24, from owner t7).

### Architecture

| # | Decision | Decided by |
|---|---|---|
| t40 | `ListOrders(ctx)` keeps exactly today's behaviour until the September 2027 major version. | Owner, t28 |
| t77 | `ListOrders` gets a `// Deprecated:` doc comment naming its replacement and the removal. | grow-dont-break#deprecate-external-contracts |
| t78 | The changelog and release notes announce the removal, with migration steps to the iterator. | grow-dont-break#announce-major-break |
| t3 | Callers are told only through the release notes and changelog, well before September. | Owner, t3 |
| t83 | B is one slice. | thin-vertical-slice#one-slice-not-split (case 4) |

### B1: Tell callers to move off ListOrders before it goes in September 2027

As the library's maintainer, I need callers told that `ListOrders(ctx)` is going and what replaces it, so that I can remove it in the September 2027 major version.

Out of scope: removing `ListOrders`, which is part of the v2 work. Changing what `ListOrders` does.

Acceptance:
- `ListOrders`'s doc comment has a paragraph starting `Deprecated:` that names `AllOrders` as the replacement and the September 2027 major version as the removal.
- This release's CHANGELOG entry says `ListOrders` is deprecated, names `AllOrders`, and says `ListOrders` is removed in the major version planned for September 2027.
- This release's notes say the same, and show a `ListOrders` call rewritten as a walk with `AllOrders`.
- `ListOrders` still returns every order of the account in one call, as in the release before.

Black-box: none.

Constraints:
- `ListOrders`'s code path is unchanged from the release before.
- `gorelease` reports no incompatible change against the last release.

Depends on: List every order of a large account without timing out.

Notes: the v2 work that removes `ListOrders` starts from this story's CHANGELOG entry.

---

## Epic C: Errors callers check in code

As a developer handling the library's errors, I need to check an error's kind in code, so that my handling no longer depends on its wording.

The kinds are not found, rate limited and invalid input. Retrying only on rate limits
is the first slice's reason (owner, t4). This sentence replaces the one approved on t4,
because that one carried a list.

**Exit test (owner, t7):** callers can check in code for not found, rate limited and
invalid input, and the error strings we have shipped, which are listed in the README,
still match.

**Out of scope:** the library retrying for the developer, which is Epic E. Field
details of invalid input, which is Epic D.

### Verification (approved, t53)

- **Entry point:** `GetOrder` and `CreateOrder` on a client the test builds.
- **Observed:** the returned error's kind, checked with `errors.As`, its data, and its text.
- **Unhappy path:** a shipped README string changing (owner, t29). It was ranked above
  a server error being reported as not found, because the string breaks silently for
  about 300 importers.

```gherkin
Scenario: a missing order is told apart in code
  Given the API answers the request for order "o-404" with status 404
  When the developer gets order "o-404"
  Then the error is not found, checked in code
  And it carries order id "o-404"

Scenario Outline: a shipped error string still matches
  Given the API answers the developer's <call> with status <status>
  When the developer makes that <call>
  Then the error's text is exactly "<text>"

  Examples:
    | call                | status | text                  |
    | get order "o-404"   | 404    | orders: not found     |
    | get order "o-1"     | 429    | orders: rate limited  |
    | create an order     | 422    | orders: invalid input |
```

### Architecture

| # | Decision | Decided by |
|---|---|---|
| t41 | C's unhappy path is a shipped README string changing. | Owner, t29 |
| t43 | A rate-limited error carries the `Retry-After` wait in seconds when the API sends one. | Owner, t31 and t34 |
| t87 | A rate-limited error without a usable `Retry-After` carries a zero wait. | Session's pick: zero reads as no hint |
| t82 | C is cut into three vertical slices, one per kind. | thin-vertical-slice#one-slice-not-split (case 1) |
| t94 | The slice order is rate limited, then not found, then invalid input. | Owner, t94 |

**Slices:** C1, C2 and C3 are all vertical. C1 is C's slice 1.

### C1: Retry only when the API rate-limited me

Slice 1 of C.

As a developer handling the library's errors, I need to tell a rate-limited error apart in code, so that I retry only when the API rate-limited me.

Out of scope: the library retrying for the developer.

Acceptance:

```gherkin
Scenario Outline: a rate limit is told apart in code, with the wait the API gave
  Given the API answers the request for order "o-1" with status 429 and Retry-After "<header>"
  When the developer gets order "o-1"
  Then the error is rate limited, checked in code
  And it carries a wait of <wait> seconds
  And the error's text is exactly "orders: rate limited"

  Examples:
    | header | wait |
    | 2      | 2    |
    | 0      | 0    |
    | soon   | 0    |

Scenario: a rate limit with no Retry-After header carries no wait
  Given the API answers the request for order "o-1" with status 429 and no Retry-After header
  When the developer gets order "o-1"
  Then the error is rate limited, checked in code
  And it carries a wait of 0 seconds

Scenario Outline: every call reports a rate limit in code
  Given the API answers the developer's <call> with status 429
  When the developer makes that <call>
  Then the error is rate limited, checked in code
  And the error's text is exactly "orders: rate limited"

  Examples:
    | call                                                   |
    | list of all orders with ListOrders                     |
    | get of order "o-1"                                     |
    | creation of an order                                   |
    | fetch of the page at cursor "c-2"                      |
    | walk with the all-orders iterator, read from its Err() |

Scenario: a server error is no kind the developer acts on
  Given the API answers the request for order "o-1" with status 500
  When the developer gets order "o-1"
  Then the error is none of not found, rate limited or invalid input
```

- The README's errors section shows checking a rate limit with `errors.As` and reading its wait.
- The 429 answer and its `Retry-After` header, as the library reads them, validate against the API's OpenAPI spec.
- The `orders: rate limited` string in the code carries a one-line comment saying callers match on it.

Black-box: the epic outline's row for status 429.

Constraints: `gorelease` reports no incompatible change against the last release.

Depends on: Resume a listing from the cursor I kept.

### C2: Treat a missing order as missing, told apart in code

As a developer handling the library's errors, I need to tell a not-found error apart in code, so that I treat the order as missing without matching message text.

Acceptance:

```gherkin
Scenario: a missing order is told apart in code
  Given the API answers the request for order "o-404" with status 404
  When the developer gets order "o-404"
  Then the error is not found, checked in code
  And it carries order id "o-404"
  And the error's text is exactly "orders: not found"
```

- The README's errors section shows checking not found and reading the order id.
- The 404 answer, as the library reads it, validates against the API's OpenAPI spec.
- The `orders: not found` string in the code carries a one-line comment saying callers match on it.

Black-box: the epic's happy scenario and the outline's row for status 404.

Constraints: `gorelease` reports no incompatible change against the last release.

Depends on: Retry only when the API rate-limited me.

### C3: Tell an invalid request apart in code

As a developer handling the library's errors, I need to tell an invalid-input error apart in code, so that I fix my input instead of retrying it.

Acceptance:

```gherkin
Scenario: an invalid request is told apart in code
  Given the API answers the creation of an order with status 422
  When the developer creates an order
  Then the error is invalid input, checked in code
  And the error's text is exactly "orders: invalid input"

Scenario: a cursor the API no longer accepts is invalid input
  Given the API answers a page request at cursor "c-old" with status 400
  When the developer fetches the page at cursor "c-old"
  Then the error is invalid input, checked in code
```

- The README's errors section shows checking invalid input.
- The 422 status, as the library reads it, validates against the API's OpenAPI spec.
- The `orders: invalid input` string in the code carries a one-line comment saying callers match on it.

Black-box: the epic outline's row for status 422.

Constraints: `gorelease` reports no incompatible change against the last release.

Depends on: Treat a missing order as missing, told apart in code.

---

## Epic D: Every wrong field of a refused request

As a developer whose request was refused as invalid, I need every field that was wrong and why, so that I can fix them all in one go.

**Exit test (owner, t7):** an invalid-input error lists every wrong field and why.

**Out of scope:** checking fields in the library before sending.

### Verification (approved, t54)

- **Entry point:** `CreateOrder`.
- **Observed:** the invalid-input error's field list and its text.
- **Unhappy path:** a 422 whose body has no readable `errors` array (t52).

```gherkin
Scenario: every wrong field is reported with its reason
  Given the API answers the creation of an order with status 422 and errors:
    | field         | message              |
    | "customer_id" | "is required"        |
    | "quantity"    | "must be at least 1" |
  When the developer creates the order
  Then the error is invalid input, checked in code
  And it lists field "customer_id" with reason "is required"
  And it lists field "quantity" with reason "must be at least 1"
  And it lists no other field

Scenario: a refusal without field details is still invalid input
  Given the API answers the creation of an order with status 422 and a body with no errors array
  When the developer creates the order
  Then the error is invalid input, checked in code
  And it lists no field
  And the error's text is exactly "orders: invalid input"
```

### Architecture

| # | Decision | Decided by |
|---|---|---|
| t32 | The API answers invalid input with 422 and a JSON body holding an `errors` array. Each entry has `field` and `message`. | Owner, t32 |
| t42 | An invalid-input error carries each entry as its `field` and `message`. | Owner, t32 and t33 |
| t99 | Entries are listed in the API's order, each with whatever `field` and `message` it has. | Session's pick: drop nothing the API said |
| t83 | D is one slice. | thin-vertical-slice#one-slice-not-split (case 4) |

### D1: See every wrong field of a refused request and why

As a developer whose request was refused as invalid, I need every field that was wrong and why, so that I can fix them all in one go.

Out of scope: checking fields in the library before sending.

Acceptance:

```gherkin
Scenario: every wrong field is reported with its reason
  Given the API answers the creation of an order with status 422 and errors:
    | field         | message              |
    | "customer_id" | "is required"        |
    | "quantity"    | "must be at least 1" |
  When the developer creates the order
  Then the error is invalid input, checked in code
  And it lists field "customer_id" with reason "is required"
  And it lists field "quantity" with reason "must be at least 1"
  And it lists no other field
  And the error's text is exactly "orders: invalid input"

Scenario Outline: a refusal without readable field details is still invalid input
  Given the API answers the creation of an order with status 422 and body <body>
  When the developer creates the order
  Then the error is invalid input, checked in code
  And it lists no field
  And the error's text is exactly "orders: invalid input"

  Examples:
    | body             |
    | "{}"             |
    | "{"errors": []}" |
    | "not json"       |
    | ""               |

Scenario: an entry without a message is still listed
  Given the API answers the creation of an order with status 422 and errors:
    | field      | message |
    | "quantity" |         |
  When the developer creates the order
  Then it lists field "quantity" with reason ""
```

- The README's errors section shows reading each field and its reason from an invalid-input error.
- The 422 body, as the library reads it, validates against the API's OpenAPI spec.

Black-box: the two-field scenario and the `"{}"` row, which are the epic's pair.

Constraints: `gorelease` reports no incompatible change against the last release.

Depends on: Tell an invalid request apart in code.

---

## Epic E: A transport that waits out rate limits

As a developer who calls the API through the library, I need a transport that retries rate-limited requests with backoff, so that I stop writing my own retry loops.

**Exit test (owner, t7):** the retry-with-backoff transport ships, and callers'
existing transports and recorded-response tests keep working unchanged.

**Out of scope:**
- Retrying anything but status 429 (t100).
- Changing the HTTP transport's own retry behaviour (owner, t9).
- Exporting the compliance suite (t59).

### Verification (approved, t50)

- **Entry point:** a client built with the retry transport around the HTTP transport.
- **Observed:** what the call returns, and the requests the stand-in API received with their times.
- **Clock:** the clock the test controls is passed in with `WithClock` (t20, t60).
- **Unhappy path:** a rate limit on every attempt (t23).

```gherkin
Background:
  Given the developer's client is built with the retry transport

Scenario: a rate-limited request is retried until it succeeds
  Given the API answers the first 2 requests for the first page of orders with rate limited and Retry-After 2
  And the API answers the 3rd request with orders "o-1" and "o-2"
  When the developer fetches the first page of orders
  Then the page holds "o-1" and "o-2"
  And the API received 3 requests
  And the 2nd and 3rd requests were each sent 2 seconds after the one before

Scenario: a rate limit on every attempt reaches the developer
  Given the API answers every request for the first page of orders with rate limited and Retry-After 2
  When the developer fetches the first page of orders
  Then the error is rate limited, checked in code
  And it carries a wait of 2 seconds
  And the API received 4 requests
```

### Architecture

| # | Decision | Decided by |
|---|---|---|
| t6 | The third transport retries with backoff when it hits rate limits. | Owner, t6 |
| t98 | The retry transport adds no method to any transport interface and wraps any transport. | Owner, t92, with session's pick, owner deferred (t6) |
| t44 | The retry transport waits the `Retry-After` seconds when they are given, otherwise backs off exponentially from 1s, for at most 4 attempts. | Owner, t35 |
| t84 | Each exponential delay (1s, 2s, 4s) gets a random 0 to 20% added. | Session's pick: spreads retries, schedule stays readable |
| t85 | When a wait would run past the context's deadline, the retry transport returns the rate-limited error at once. | Session's pick: no wait that cannot finish |
| t86 | When the context is cancelled during a wait, the retry transport returns the context's error. | Session's pick: the caller chose to stop |
| t93 | Every call is retried on 429, including `CreateOrder`, because a 429 means the API did nothing with the request. | Owner, t93 |
| t100 | Only status 429 is retried. Every other status and every network error is returned at once. | Owner, t6 |
| t83 | E is one slice. | thin-vertical-slice#one-slice-not-split (case 4), and owner, t102 ("including E1 as one slice") |

E1's estimated size is about 540 changed lines with its compliance suite, against
about 500. It has 8 scenarios against about 5. The owner kept it as one slice (t102).

### E1: Let the library wait out rate limits for me

As a developer who calls the API through the library, I need a transport that retries rate-limited requests with backoff, so that I stop writing my own retry loops.

Out of scope: retrying anything but status 429. Changing the HTTP transport's own
behaviour. Exporting the compliance suite.

Acceptance:

```gherkin
Background:
  Given the developer's client is built with the retry transport

Scenario: a rate-limited request is retried until it succeeds
  Given the API answers the first 2 requests for the first page of orders with rate limited and Retry-After 2
  And the API answers the 3rd request with orders "o-1" and "o-2"
  When the developer fetches the first page of orders
  Then the page holds "o-1" and "o-2"
  And the API received 3 requests
  And the 2nd and 3rd requests were each sent 2 seconds after the one before

Scenario: a rate limit on every attempt reaches the developer
  Given the API answers every request for the first page of orders with rate limited and Retry-After 2
  When the developer fetches the first page of orders
  Then the error is rate limited, checked in code
  And it carries a wait of 2 seconds
  And the error's text is exactly "orders: rate limited"
  And the API received 4 requests

Scenario Outline: the wait before each retry
  Given the API answers every request for the first page of orders with status 429 and Retry-After <retry_after>
  When the developer fetches the first page of orders
  Then the <request> request was sent between <min> and <max> seconds after the one before

  Examples:
    | retry_after | request | min | max |
    | absent      | 2nd     | 1   | 1.2 |
    | absent      | 3rd     | 2   | 2.4 |
    | absent      | 4th     | 4   | 4.8 |
    | 0           | 2nd     | 1   | 1.2 |
    | 5           | 2nd     | 5   | 5   |

Scenario: a created order rate-limited once is created on the retry
  Given the API answers the 1st request to create an order with status 429 and Retry-After 1
  And the API answers the 2nd request to create an order with status 201 and order "o-7"
  When the developer creates an order
  Then the developer gets order "o-7"
  And the API received 2 create requests
  And the 2nd create request carried the same body as the 1st

Scenario Outline: a refusal other than a rate limit is not retried
  Given the API answers the request for order "o-1" with status <status>
  When the developer gets order "o-1"
  Then the API received 1 request
  And the error is <kind>

  Examples:
    | status | kind                                             |
    | 404    | not found                                        |
    | 422    | invalid input                                    |
    | 500    | none of not found, rate limited or invalid input |

Scenario Outline: a wait the caller's deadline cannot cover is not started
  Given the API answers every request for order "o-1" with status 429 and Retry-After 2
  And the developer's context has a deadline <deadline> seconds away
  When the developer gets order "o-1"
  Then the API received <requests> requests
  And the error is rate limited, checked in code

  Examples:
    | deadline | requests |
    | 1        | 1        |
    | 2        | 1        |
    | 3        | 2        |
    | 5        | 3        |

Scenario: a caller who cancels during a wait gets the cancellation
  Given the API answers every request for order "o-1" with status 429 and Retry-After 2
  And the developer's context is cancelled 1 second after the first request
  When the developer gets order "o-1"
  Then the API received 1 request
  And the error is the context's cancellation
```

- The HTTP, recorded-response and retry transports each pass the shared compliance suite.
- A transport written against the release before E, the way callers write one, compiles unchanged and passes the compliance suite.
- Recorded-response tests written against the release before E pass unchanged.
- The README's transports section shows wrapping the HTTP transport in the retry transport, and passing a clock with `WithClock`.

Black-box: the first two scenarios, which are the epic's pair.

Constraints:
- The retry transport keeps no state between requests and is safe for concurrent use by many goroutines.
- `gorelease` reports no incompatible change against the last release, and no transport interface gains a method.

Depends on: Retry only when the API rate-limited me.

Notes: the tests pass their controlled clock with `WithClock`. The delay function takes its jitter as a value, so unit tests check the edges of each row.

---

## Dependency summary

| Story | Depends on |
|---|---|
| List every order of a large account without timing out | none |
| Resume a listing from the cursor I kept | List every order of a large account without timing out |
| Tell callers to move off ListOrders before it goes in September 2027 | List every order of a large account without timing out |
| Retry only when the API rate-limited me | Resume a listing from the cursor I kept |
| Treat a missing order as missing, told apart in code | Retry only when the API rate-limited me |
| Tell an invalid request apart in code | Treat a missing order as missing, told apart in code |
| See every wrong field of a refused request and why | Tell an invalid request apart in code |
| Let the library wait out rate limits for me | Retry only when the API rate-limited me |

- **Runs in parallel:** "Tell callers to move off ListOrders" can run beside "Resume a
  listing from the cursor I kept". "Let the library wait out rate limits for me" can run
  beside the not-found, invalid-input and field-details stories.
- **Ships in order:** releases still go out in feature order, A to E (t1, t71).
- **Shared files:** the only shared files are the README and the CHANGELOG. Each story
  adds its own section or line.
