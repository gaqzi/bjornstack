# Orders Go client: paging, error kinds, field reasons, retrying transport

Module `example.com/orders`, package `orders` (placeholder, t53). The names
`Client`, `Transport`, `Response`, `Order` and "the recorded-response
transport" stand for the library's existing names, which this session did
not see.

Thread numbers (tN) refer to the story-definition session: an owner's
answer, or a call stated in the session with its source.

## Shared design

Each line: what was decided — who decided it.

### Verification

- The black-box tests are written in Go — the prompt, "We publish a Go client library" (t9).
- The black-box tests call the exported API from an external `_test` package — testing__black-box-integration#enter-through-public-interface (t10).
- The orders API is stood in for by a local `httptest` server; the HTTP transport runs for real — testing__black-box-integration#real-inside-stub-outside (t11).
- Each black-box test observes what the call returns and the requests the stub server received — testing__black-box-integration#enter-through-public-interface (t12).
- One happy and one unhappy black-box scenario per epic — testing#budget-each-layer and testing__black-box-integration#one-happy-one-unhappy (t13); the happy and unhappy picks are the owner's (t69, t70).
- Error-kind mapping, field parsing, the backoff delay and end-of-pages detection are proven in unit tests — testing#push-tests-down and testing#layer-by-what-you-verify (t14).
- The unit tests run in Go's `testing` package, as table tests — the prompt, "We publish a Go client library" (t15).
- Consumer-side contract tests cover only the statuses, headers and fields the library reads from the orders API — testing__contract#identify-what-you-use (t16).
- Provider contract: the README strings `orders: not found`, `orders: rate limited` and `orders: invalid input` match byte for byte on every release — owner (t7, t55; t17).
- Provider contract: a transport written against today's `Transport` interface is kept in the tests and must still compile and pass — grow-dont-break#classify-additive-or-subtractive (t18).
- A failing contract test blocks the release — testing__contract#failing-contract-blocks-change (t19).
- The release gate is the contract tests and the compliance suite — dont-fly-blind#no-failure-signals (t51).
- The HTTP, recorded-response and retrying transports pass one shared compliance suite — compliance-test-suites#two-implementations-one-contract (t20).
- The compliance suite stays unexported — intentionally-public#promote-on-concrete-need (t21); not exported for callers: nobody has asked for it.
- The retry sequence is tested with a clock the test controls, passed in as a collaborator — time-in-tests#controlled-clock-as-collaborator (t22).
- Each retry's delay is computed from the attempt number and the API's wait, with no clock — time-in-tests#clock-in-coordination-only (t23).
- The black-box tests reach the clock and random source through an `export_test.go` hook, not an exported option — intentionally-public#default-unexported (t94).

### Architecture

Compatibility

- `ListOrders(ctx)` keeps its signature, requests and results until the next major version, planned for September 2027 — grow-dont-break#deprecate-external-contracts (t24); removal date: owner (t3).
- Paging is a new exported method beside `ListOrders` — grow-dont-break#add-new-alongside-old (t25).
- `ListOrders` gets a `Deprecated:` doc comment naming the paged method and the next major version — owner (t3; t26).
- The changelog and release notes announce the removal date and how to move — grow-dont-break#announce-major-break (t27); they are the only channel to the ~300 importers, so they carry everything — owner (t71).
- No existing export moves or changes — grow-dont-break#deprecate-external-contracts (t37).
- Every error's text stays exactly as the README lists it — owner (t7; t28).
- The `Transport` interface gets no new method; the retrying transport wraps any transport through its existing method, because that method already returns status and headers — the session's pick, owner deferred (t6), from the owner's t54 (t72); not a new embedding interface: nothing would call it. An added member would break implementers — grow-dont-break#classify-additive-or-subtractive.
- The recorded-response transport is unchanged — owner (prompt, item 7).

Capabilities, names and exports

- Listing orders belongs to the capability "orders" — domain-first-packaging#identify-domains; noun from the prompt, "call our public REST API for orders" (t39).
- Carrying requests to the API belongs to the capability "transport" — domain-first-packaging#identify-domains; noun from the prompt, "the library's transport interface" (t40).
- Everything lives in the single root package — owner (t53).
- `orders.ErrNotFound`, `orders.ErrRateLimited`, `orders.ErrInvalidInput` — domain-first-packaging#exports-extend-package-name (t77, t78, t79).
- Nothing is exported beyond what a story's scenarios call — intentionally-public#promote-on-concrete-need (t38).
- Paged call: `(*Client).ListOrdersPage(ctx, cursor string, size int) (orders.Page, error)` — the session's pick: listed beside ListOrders (t73).
- `orders.Page` holds `Orders` and `Next`; an empty `Next` marks the last page — the session's pick: zero value means done (t74).
- Retrying transport: `orders.NewRetryingTransport(inner orders.Transport, opts ...orders.RetryOption)` — the session's pick: idiomatic Go options (t85).

Errors

- The three kinds are sentinels checked with `errors.Is` — failure-identity#compare-identity-not-text (t29).
- Values a caller needs travel as data on types read with `errors.As` — failure-identity#compare-identity-not-text (t30).
- `*orders.NotFoundError` carries `ID` — owner (t64; t80).
- `*orders.RateLimitError` carries `Wait` from `Retry-After` — owner (t63; t81).
- A 429 with no usable `Retry-After` carries a `Wait` of zero — the session's pick: zero reads as none given (t82).
- `*orders.InvalidInputError` carries `Fields`, each an `orders.FieldError{Field, Reason}`, in the API's order — owner (t65; t83).
- Each type's `Error()` returns its README string and its `Is` matches its sentinel — owner (t7).
- One invalid request is one invalid-input error listing every wrong field — failure-identity#split-by-what-caller-acts-on (t31).
- A missing, empty or malformed field list gives an `*orders.InvalidInputError` with no fields, never a generic failure — owner (t70; t84).
- A failure that is none of the three kinds matches none of them — failure-identity#give-failure-identity (t32).
- API statuses are turned into kinds in the client, above the transport, so callers' own transports get kinds too — failure-identity#translate-at-entry (t33).

The API's facts this design relies on — owner

- 429 with `Retry-After` in seconds; a refused request changed nothing (t57).
- Invalid input body: `{"errors":[{"field":"...","reason":"..."}]}`, one entry per wrong field (t58).
- An expired, unknown or tampered cursor gets 400 invalid input; cursors expire after 24 hours (t59).
- Page size: caller's choice, default 100, maximum 500, 0 means the default (t60).
- `CreateOrder` and `CancelOrder` can be refused as invalid input; `GetOrder` and `CancelOrder` take an order id (t56).

Data ownership

- The cursor is the API's: the library passes it back unchanged and never reads it — boundary-communication#single-owner (t34).
- The library never checks a cursor's age — boundary-communication#single-owner (t76).
- The library sends the page size as given and reports the API's refusal as invalid input — boundary-communication#single-owner (t75).

Compute or coordinate

- Mapping a response to an error kind, parsing the field list, the backoff delay and end-of-pages detection are pure functions, apart from the calls to the transport — compute-or-coordinate#logic-apart-from-collaborators (t41).
- The retrying transport receives the transport it wraps, its clock and its random source fully set up — testing__unit#collaborators-received-set-up (t42).
- The retrying transport wraps another transport and shares no code with the HTTP one — earned-abstraction#evaluate-at-three (t43).

Replay

- The library keeps nothing between calls; a caller resumes a stopped walk from the last cursor it holds — owner (t2; t44).
- Resending a rate-limited request is safe because the API guarantees it changed nothing — owner (t57); each retry resends the same body byte for byte (t93).

Retry policy

- Only rate-limited (429) responses are retried — owner (t6; t45).
- Attempts count every request including the first, default 3, set with `orders.WithMaxAttempts(n)` — owner (t66; t86).
- With no wait from the API, retry n is scheduled at 1 s doubled per retry, capped at 30 s — owner (t66; t87).
- Each scheduled delay is jittered uniformly between half of it and all of it — the session's pick: spreads callers, keeps growth (t88).
- A wait the API gave is used as it is, without jitter — owner (t66; t89).
- A wait ending before the context's deadline is waited out; one ending at or after it returns at once — owner (t67; t90).
- A context cancelled during a wait ends the call with the context's error — the session's pick: Go callers check ctx.Err (t91).
- After the last attempt the retrying transport returns the last 429 response unchanged, so the client reports `orders.ErrRateLimited` with the API's wait — t33 (t92).

Clock and zone

- Waits are measured on a monotonic clock, and any time the API sends is converted to UTC — utc-computation#convert-to-utc-on-entry (t46). No date or time of day is computed, so no zone matters — utc-computation#utc-unless-one-zone-matters.

Delivery

- No flag: every change is opt-in — flag-your-changes#decide-what-needs-flag (t35).
- Each epic ships in its own minor release and rolls back alone — many-more-much-smaller-steps#shared-rollback-fate (t36).
- No slice 0: nothing new to run — thin-vertical-slice#needs-slice-zero (t47).
- Each of the four features is its own epic — story-definition SKILL.md, Goal; E3 and E4 split by the owner (t5, t6).
- E2 is cut into one vertical slice per kind — thin-vertical-slice#one-slice-not-split (t48); rate limited first — owner (t4; t49).
- E1, E3 and E4 each stay one slice — thin-vertical-slice#one-slice-not-split (t50).
- Stories that edit the status-to-kind mapping land one after another — story-definition references/session.md, "Parallel work is a consequence" (t95).
- Each story adds its own entry under the changelog's "Unreleased" heading — owner (t71; t96).
- This file holds the feature reasoning — say-it-once#feature-reasoning-in-design-doc (t52).

### Out of scope — owner (t71)

- No change to the REST API.
- No iterator in the library that follows cursors for the caller (t2).
- `ListOrders` is not changed or removed in this work (t3).
- No compliance suite exported for callers' own transports.

---

## E1: Paging

As a developer whose integration lists a large account's orders, I need to walk the orders page by page with the API's cursor, so that I get every order without a timeout.

Out of scope: an iterator over all pages; any change to `ListOrders`.

### Verification

- Entry point: `(*Client).ListOrdersPage` on a `Client` using the HTTP transport, against the stub API.
- Observed: the returned pages and the requests the stub received.
- What the developer does next: each order is processed and left (t61); the cursor is passed to the next call, or stored to resume after a restart (t62).

```gherkin
Scenario: a large account's orders are walked page by page
  Given the account's orders at the API are o-1, o-2 and o-3, in that order
  When the developer walks every page from an empty cursor with page size 2
  Then the pages hold o-1 and o-2, then o-3
  And the second request carried the first page's Next unchanged
  And the last page's Next is empty

Scenario: a cursor the API refuses is an error, not the last page
  Given the API refuses cursor "c-old" with 400
  When the developer asks for the page after "c-old"
  Then the error's text is "orders: invalid input"
  And no page is returned
```

### Story: Walk a large account's orders page by page

Slice 1, the walking skeleton.

As a developer whose integration lists a large account's orders, I need to walk the orders page by page with the API's cursor, so that I get every order without a timeout.

Out of scope: an iterator over all pages; any change to `ListOrders`.

Acceptance:

```gherkin
Background:
  Given the account's orders at the API are o-1, o-2 and o-3, in that order
  And the API's cursor after o-2 is "c-2"

Scenario: the orders are walked page by page
  When the developer walks every page from an empty cursor with page size 2
  Then the pages hold o-1 and o-2, then o-3
  And the second request carried "c-2"
  And the last page's Next is empty

Scenario: a walk resumes from a stored cursor on a new client
  When the developer asks a new Client for the page after "c-2" with page size 2
  Then the request carries "c-2"
  And the page holds o-3

Scenario Outline: the page size reaches the API as given
  When the developer asks for the first page with page size <size>
  Then the request carries page size <size>

  Examples:
    | size |
    | 0    |
    | 500  |
    | 501  |

Scenario: a cursor the API refuses is an error, not the last page
  Given the API refuses cursor "c-old" with 400
  When the developer asks for the page after "c-old"
  Then the error's text is "orders: invalid input"
  And no page is returned
```

- `ListOrders`'s doc comment has a `Deprecated:` paragraph naming `ListOrdersPage` and removal in the next major version, planned for September 2027.
- A recorded-response test of `ListOrders` written against the previous release passes unchanged.
- The changelog entry and release notes say `ListOrders` is deprecated and will be removed in the next major version, planned for September 2027, and show a `ListOrders` call rewritten as a `ListOrdersPage` loop.

Black-box: the walk page by page and the refused cursor.

Notes:
- The API's 24-hour cursor expiry is the API's rule; the library sends an expired cursor like any other (t76).

---

## E2: Error kinds

As a developer handling a failed call, I need errors my code can check by kind, so that my code reacts to each kind in its own way.

Out of scope: any change to an error's text.

### Verification

- Entry point: any exported call on a `Client` using the HTTP transport, against the stub API.
- Observed: `errors.Is` and `errors.As` on the returned error, and its text.
- What the developer does next: a rate-limited error is waited out for the API's time and retried (t63); a not-found error makes them stop tracking that id (t64).
- The README-strings provider contract test (t17) is built with the first story.

```gherkin
Scenario: a rate limit can be told apart in code
  Given the API answers 429 with Retry-After 30 for order o-42
  When the developer gets order o-42
  Then the error is orders.ErrRateLimited
  And its Wait is 30 s
  And its text is "orders: rate limited"

Scenario: a server failure is none of the kinds
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the error is none of orders.ErrNotFound, orders.ErrRateLimited and orders.ErrInvalidInput
```

### Story: Tell a rate limit apart, with the wait the API asked for

Slice 1, the walking skeleton.

As a developer handling a failed call, I need a rate limit I can check in code, so that my code retries only on a rate limit.

Acceptance:

```gherkin
Scenario Outline: every call reports a rate limit as its kind
  Given the API answers 429 with Retry-After 30
  When the developer calls <call>
  Then the error is orders.ErrRateLimited
  And its text is "orders: rate limited"

  Examples:
    | call                   |
    | GetOrder o-42          |
    | ListOrders             |
    | ListOrdersPage, page 1 |
    | CreateOrder            |
    | CancelOrder o-42       |

Scenario Outline: the wait is read from Retry-After
  Given the API answers 429 with Retry-After <header>
  When the developer gets order o-42
  Then the error's Wait is <wait>

  Examples:
    | header  | wait |
    | "30"    | 30 s |
    | "0"     | 0 s  |
    | absent  | 0 s  |
    | "soon"  | 0 s  |

Scenario: a server failure is none of the kinds
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the error is none of orders.ErrNotFound, orders.ErrRateLimited and orders.ErrInvalidInput
```

- The changelog entry names `orders.ErrRateLimited` and `orders.RateLimitError.Wait` and says the error text is unchanged.

Black-box: the rate limit and the server failure.

### Story: Tell a missing order apart, with its id

Slice 2, vertical.

As a developer handling a failed call, I need a missing order I can check in code, so that my code stops tracking it.

Acceptance:

```gherkin
Scenario Outline: a missing order is reported with its id
  Given the API answers 404 for order o-42
  When the developer calls <call>
  Then the error is orders.ErrNotFound
  And its ID is "o-42"
  And its text is "orders: not found"

  Examples:
    | call             |
    | GetOrder o-42    |
    | CancelOrder o-42 |
```

- The changelog entry names `orders.ErrNotFound` and `orders.NotFoundError.ID`.

Black-box: none.

Depends on: Tell a rate limit apart, with the wait the API asked for.

### Story: Tell a refused request apart

Slice 3, vertical.

As a developer handling a failed call, I need a refused request I can check in code, so that my code sends it back to whoever entered it.

Acceptance:

```gherkin
Scenario Outline: a refused request is reported as invalid input
  Given the API answers <call> with 400
  When the developer calls <call>
  Then the error is orders.ErrInvalidInput
  And its text is "orders: invalid input"

  Examples:
    | call                         |
    | CreateOrder                  |
    | CancelOrder o-42             |
    | ListOrdersPage after "c-old" |
```

- The changelog entry names `orders.ErrInvalidInput`.

Black-box: none.

Depends on: Tell a missing order apart, with its id.

---

## E3: Invalid fields

As a developer whose request was refused as invalid, I need each wrong field with its reason, so that the person who entered the values can fix them all in one go.

### Verification

- Entry point: `CreateOrder` on a `Client` using the HTTP transport, against the stub API.
- Observed: the `*orders.InvalidInputError` read with `errors.As`, and its text.
- What the developer does next with each field: shows the API's reason next to that field in their own form (t65).

```gherkin
Scenario: every wrong field comes back with its reason
  Given the API refuses CreateOrder with 400 and fields quantity "must be 1 to 100" and currency "unknown currency"
  When the developer creates the order
  Then the error's Fields are quantity "must be 1 to 100", then currency "unknown currency"
  And its text is "orders: invalid input"

Scenario: a malformed field list is still invalid input
  Given the API refuses CreateOrder with 400 and body "{"errors":"
  When the developer creates the order
  Then the error is orders.ErrInvalidInput with no Fields
  And its text is "orders: invalid input"
```

### Story: Show every wrong field with the API's reason

Slice 1, the walking skeleton.

As a developer whose request was refused as invalid, I need each wrong field with its reason, so that the person who entered the values can fix them all in one go.

Acceptance:

```gherkin
Scenario: every wrong field comes back with its reason
  Given the API refuses CreateOrder with 400 and fields quantity "must be 1 to 100" and currency "unknown currency"
  When the developer creates the order
  Then the error's Fields are quantity "must be 1 to 100", then currency "unknown currency"
  And its text is "orders: invalid input"

Scenario: one wrong field on a cancel
  Given the API refuses CancelOrder o-42 with 400 and field reason "must not be empty"
  When the developer cancels order o-42
  Then the error's Fields are reason "must not be empty"

Scenario Outline: a missing or broken field list is still invalid input
  Given the API refuses CreateOrder with 400 and body <body>
  When the developer creates the order
  Then the error is orders.ErrInvalidInput with no Fields
  And its text is "orders: invalid input"

  Examples:
    | body              |
    | "{"errors":[]}"   |
    | "{}"              |
    | "{"errors":"      |
    | ""                |
```

- The changelog entry names `orders.InvalidInputError.Fields` and `orders.FieldError`.

Black-box: the two fields and the malformed list.

Depends on: Tell a refused request apart.

---

## E4: Retrying transport

As a developer whose integration hits the API's rate limit, I need a transport the library ships that retries with backoff, so that I don't write my own.

Out of scope: retrying any failure other than a rate limit (t6).

### Verification

- Entry point: a `Client` built on `orders.NewRetryingTransport` around the HTTP transport, against the stub API.
- Observed: the call's result and the requests the stub received.
- Mechanism: the clock and random source are set through an `export_test.go` hook (t94); each test runs once and passes deterministically.
- Built with this epic's story: the shared transport compliance suite (t20) and the old-interface transport contract (t18).

```gherkin
Scenario: a rate-limited call succeeds after the API's waits
  Given the API answers 429 with Retry-After 5 twice, then order o-42
  When the developer gets order o-42
  Then order o-42 is returned
  And the API received 3 requests

Scenario: a server failure is not retried
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the API received 1 request
```

### Story: Retry rate-limited calls with backoff

Slice 1, the walking skeleton.

As a developer whose integration hits the API's rate limit, I need a transport the library ships that retries with backoff, so that I don't write my own.

Acceptance:

```gherkin
Scenario: a rate-limited call succeeds after the API's waits
  Given the API answers 429 with Retry-After 5 twice, then order o-42
  When the developer gets order o-42
  Then order o-42 is returned
  And the API received 3 requests
  And 5 s passed before each retry

Scenario Outline: the attempts stop at the limit
  Given the API answers every request with 429 and Retry-After 5
  And the transport allows <attempts> attempts
  When the developer gets order o-42
  Then the error is orders.ErrRateLimited with Wait 5 s
  And the API received <requests> requests

  Examples:
    | attempts | requests |
    | default  | 3        |
    | 5        | 5        |
    | 1        | 1        |

Scenario: a server failure is not retried
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the API received 1 request

Scenario: a retried create resends the same body
  Given the API answers CreateOrder with 429 and Retry-After 1, then 201
  When the developer creates an order for quantity 3
  Then the API's 2 requests carry identical bodies

Scenario Outline: with no wait from the API the delay backs off
  Given retry <retry> follows a 429 with no Retry-After
  When the delay is chosen
  Then it is at least <lowest> and at most <highest>

  Examples:
    | retry | lowest | highest |
    | 1     | 0.5 s  | 1 s     |
    | 2     | 1 s    | 2 s     |
    | 5     | 8 s    | 16 s    |
    | 6     | 15 s   | 30 s    |
    | 7     | 15 s   | 30 s    |

Scenario Outline: a wait past the deadline is not waited
  Given the API answers 429 with Retry-After 5, then order o-42
  And the call's deadline is <left> away
  When the developer gets order o-42
  Then <outcome>

  Examples:
    | left | outcome                                                     |
    | 6 s  | order o-42 is returned after 2 requests                     |
    | 5 s  | the error is orders.ErrRateLimited after 1 request, at once |

Scenario: a cancelled call stops waiting
  Given the API answers 429 with Retry-After 5
  And the developer cancels the call 1 s into the wait
  When the developer gets order o-42
  Then the error is context.Canceled
  And the API received 1 request

Scenario: the developer's own transport is retried
  Given the developer's own transport, written against today's Transport, answers 429 with Retry-After 1, then order o-42
  When the developer gets order o-42 through the retrying transport around it
  Then order o-42 is returned
  And the developer's transport received 2 requests
```

- The changelog entry describes `NewRetryingTransport` and `WithMaxAttempts`, and says only 429 is retried, with 3 attempts by default, a backoff of 1 s doubling to 30 s, and the API's wait taking precedence.

Black-box: the rate-limited success and the server failure.

Constraints:
- The `Transport` interface, the HTTP transport and the recorded-response transport are unchanged.

Depends on: Tell a rate limit apart, with the wait the API asked for.

---

## Dependencies

- Start at once, in parallel: Walk a large account's orders page by page; Tell a rate limit apart, with the wait the API asked for.
- Serial, sharing the status-to-kind mapping (t95): Tell a rate limit apart, with the wait the API asked for → Tell a missing order apart, with its id → Tell a refused request apart → Show every wrong field with the API's reason.
- After Tell a rate limit apart, with the wait the API asked for: Retry rate-limited calls with backoff, in parallel with the not-found and invalid-input stories.
- Every story adds its own changelog entry under "Unreleased" (t96).
