# Session P02

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

There's no code in the working directory (no `go.mod`, nothing to read), so I can't look up the client's types, transport interface or error handling myself. Before any design, I need the goal pinned down.

**t1: Which goal is this session's?** Your list has at least three things a caller would want even without the others. Each one is its own feature:

- **A. Listing large accounts:** paginated list calls and a way to list everything without timing out (your items 1–3).
- **B. Errors callers can check in code:** telling apart not found, rate limited and invalid input, with every wrong field shown (items 4–5).
- **C. The third transport:** adding it without breaking callers' own transports or their tests with the recorded-response transport (item 7).

Item 6, keeping today's users' trust, isn't a separate feature. It's a compatibility constraint on all three.

I'd start with A, since it's the one causing failures today:

> As a developer whose service lists orders through the client, I need to read a large account's orders page by page, so that my listing finishes instead of timing out.

B and C would then be their own features. I can still put all three in the one markdown file as separate epics, each with its own stories. Which goal do you want, and do you want one epic or three in the file?

**t2: Exit test.** In one sentence, what will be true once this ships that isn't true today?

**t3: Where is the library's code?** This directory is empty. A path or repo lets me read the current `ListOrders`, the transport interface, the recorded-response transport and how errors are built now. Otherwise I'll ask you those facts as questions.

**t4: Out of scope.** Do you want to strike or keep each of these lines?

- No changes to the REST API server or its pagination contract. The client uses the API as it is.
- No client-side retry or backoff for rate-limited calls. Callers only get to recognise them.
- Only the orders resource. Other resources the module may cover are left alone.

## Turn 1 (owner)

t1: All three, as three epics in one markdown file, with A first because large accounts are failing today. B second, C third.

t2: Large accounts can list all their orders page by page without timing out, callers can check errors in code without their string matching breaking, and the retry transport ships without breaking anyone's own transports or recorded-response tests.

t3: There's no repo to share here, so ask me the facts as questions.

t4: Keep the server line and the orders-only line. On retry, keep it out of epic B, where callers only recognise rate limits. The third transport callers want is the one that retries with backoff on rate limits, so it belongs in epic C.

## Turn 2 (session)

I've read the testing, contract, compliance-suite, grow-don't-break, failure-identity and time-in-tests strategies. Next is verification: how we'll know each epic works. There's no code, so I need some facts from you first. Several later choices depend on them.

### Facts about the library (questions)

- **t5:** What is the module's import path, and which package holds the client, the transport interface and the two transports?
- **t6:** What is the transport interface called, what methods does it have, and what is the one method the retry transport needs added?
- **t7:** How does the recorded-response transport match a request to a recording: exact URL including query, or method and path only? Where do callers keep recordings: files, and in what format? This matters for compatibility. If list calls start sending a `cursor` query parameter, exact-URL matching would make callers' existing recordings stop matching.
- **t8:** How are errors built today: the library's own text, or the API's message passed through? Which exact strings do you know callers match on?
- **t9:** What is the API's pagination contract: parameter names, page-size limits, the response field holding the next cursor, and what marks the last page? Does the unpaged list endpoint that `ListOrders(ctx)` calls today still exist?
- **t10:** How does the API answer not found, rate limited (is there a `Retry-After`?) and invalid input (status code, and the body shape that lists the bad fields)?
- **t11:** Besides `ListOrders`, which methods does the client have: get, create, update? Do any of them write?
- **t12:** Is the orders API released by the same team and pipeline as the library? Does it publish a spec, such as OpenAPI? This decides whether we write contract tests against it.
- **t13:** What Go version does `go.mod` declare? Range-over-func iterators need 1.23.

### Verification calls

- t14 (call): The black-box tests drive the client's exported API from an external test package, because testing__black-box-integration#enter-through-public-interface.
- t15 (call): The orders REST API is stubbed by a local HTTP server, and the client runs for real through its HTTP transport, because testing__black-box-integration#real-inside-stub-outside; not the recorded transport: it skips the HTTP layer.
- t16 (call): Each test observes what the client returns to the caller and the requests the stub server received, because t15.
- t17 (call): The black-box tests are written in Go, because "We publish a Go client library".
- t18 (call): Unit tests run with Go's standard `testing` package under `go test`, because the session's pick: the language's own harness.
- t19 (call): One shared compliance suite runs against the HTTP, recorded-response and retry transports, because compliance-test-suites#two-implementations-one-contract.
- t20 (call): Each epic gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.
- t21 (call): The retry transport's black-box tests control the clock, which is passed in where the transport is built, because time-in-tests#how-tests-get-times; not fixed data: retries unfold over time.
- t22 (call): The clock reaches the transport through a test-only `export_test.go`, never an exported option, because the session's pick: no public surface for tests.
- t23 (call): The delay before each retry is computed from the attempt and the API's answer passed in as data, and unit-tested with no clock, because time-in-tests#clock-in-coordination-only.
- t24 (call): Epic B's unhappy scenario is a caller who matches today's error text still matching it, because t2: "without their string matching breaking".

### Verification questions

- **t25: Provider-side contracts.** testing__contract#collect-consumer-contracts asks for callers' contracts, and outside developers don't hand those over. The options:
  - (a) Freeze today's tests of public behaviour, including the exact error strings and `ListOrders` results, and run them unchanged. Add a CI check that compares exported identifiers against the last release (`gorelease`/`apidiff`).
  - (b) Do (a), and also invite large callers to contribute tests.
  - (c) Neither.

  I'd pick (a). Which do you want?
- **t26: Epic A.** What does the developer do with each order next? My guess: they process each one as it arrives, without holding all of them in memory.
- **t27: Epic A.** What does the developer do with the cursor next? My guess: they pass it back to get the next page, sometimes in a later run, so it's a string they can store.
- **t28: Epic B.** What does the developer do with a not-found error next? My guess: they treat the order as absent, using the order ID the error carries.
- **t29: Epic B.** What does the developer do with a rate-limited error next? My guess: they wait as long as the API asked, then retry, so the error carries that wait.
- **t30: Epic B.** What does the developer do with an invalid-input error next? My guess: they pass each field problem back to whoever sent the input.
- **t31: Epic B.** What does the developer do with each field problem next? My guess: they map the API's field name to their own input and show the message beside it, so each problem carries the field name and message as data.
- **t32: Epic C.** What does the developer do with the rate-limited error they get after the last retry? My guess: the same as t29. It's the same error Epic B defines.
- **t33: Epic A unhappy path.** The two top failures, both wrong results:
  - (1) Listing everything fails partway, for example a server error on page 2, and the developer gets a partial list that looks complete. Silent, and the large-account developer pays.
  - (2) An existing `ListOrders(ctx)` caller gets a different result. Every existing caller pays.

  I'd pick (1), because it's the failure of this epic's own rule. Which do you want?
- **t34: Epic C unhappy path.** The top two:
  - (1) A failure other than rate limiting is retried. For example, a create that got a server error after the API had stored the order is sent again, giving a duplicate order. That's wrong data and hard to undo, but it only applies if the client writes (t11).
  - (2) A caller's own transport stops compiling, or their recorded-response tests stop passing. Outside callers pay, but they can undo it by pinning the old version.

  I'd pick (1) if the client writes and (2) if it doesn't. Which do you want?
- **t35: Approve Epic A's happy path?**
  ```gherkin
  Scenario: a large account lists all its orders page by page
    Given account A has 250 orders in the orders API
    And the API serves 100 orders per page
    When the developer lists all orders of A
    Then the developer receives A's 250 orders, each once
    And the API received 3 list requests
    And each request after the first carried the cursor the page before returned
  ```
- **t36: Approve Epic C's happy path?**
  ```gherkin
  Scenario: a rate-limited listing succeeds after retries
    Given account A has 3 orders in the orders API
    And the API answers the next 2 requests as rate limited
    When the developer lists all orders of A through the retry transport
    Then the developer receives A's 3 orders
    And the API received 3 list requests
  ```

Epic B's happy path depends on t8, t10, t11 and t28–t31. I'll draft it once you've answered those. The architecture questions come after that: whether `ListOrders` pages internally, how the new interface method is added, the exported names, and the retry policy.

## Turn 2 (owner)

t5: Module path is `github.com/ourco/orders-go`; package `orders` holds the client, the transport interface and both transports.
t6: `Transport` with one method, `Do(ctx, *http.Request) (*http.Response, error)`. The retry transport needs `RetryAfter(*http.Response) time.Duration` added.
t7: Exact match on method and full URL, query included. Callers keep recordings as JSON files under their own `testdata/`, one file per request/response pair.
t8: Our own text, plus the API's message appended for invalid input. Callers match on the strings listed in the README: `orders: not found`, `orders: rate limited` and `orders: invalid request: <api message>`.
t9: Query params `cursor` and `limit` (default 100, max 500). The response field is `next_cursor`, which is empty on the last page. The unpaged endpoint still exists for now, and the API team will keep it until our major version next September.
t10: Not found is 404. Rate limited is 429 with `Retry-After` in seconds. Invalid input is 422 with body `{"errors":[{"field":"...","message":"..."}]}`.
t11: `GetOrder`, `CreateOrder`, `UpdateOrder`, `CancelOrder` and `ListOrders`. Create, update and cancel all write.
t12: The API is released by a different team on its own pipeline. It publishes an OpenAPI spec.
t13: `go 1.22`. Moving to 1.23 is your call; tell me what you pick and why.
t14–t24: Noted, no objections.
t25: (a). We can't reach our ~300 importers directly, only through release notes and the changelog, so inviting them to contribute tests won't work.
t26: Yes.
t27: Yes.
t28: Yes.
t29: Yes.
t30: Yes.
t31: Yes.
t32: Yes, the same error.
t33: (1). Large accounts failing is the most wanted fix, and a silent partial list would make it worse.
t34: (1), because the client writes.
t35: Approved.
t36: Approved.

## Turn 3 (session)

I've read the architecture rule files. Below are the remaining verification items, then the architecture calls and the questions. I'll draft no stories until the questions are answered.

### Verification (rest)

- t37 (call): The module stays on `go 1.22`, because grow-dont-break#classify-additive-or-subtractive; not 1.23: importers would need a newer toolchain. Raising the `go` line is something callers must now supply, so it waits for the major version.
- t38 (call): Contract tests cover only the endpoints, query parameters, fields and statuses the client uses, because testing__contract#identify-what-you-use.
- t39 (call): Those contract tests run against the stub server, because testing__contract#tests-against-stub.
- t40 (call): Their expectations are checked against the API's published OpenAPI spec, because testing__contract#validate-against-artifact.

### Architecture calls

**Packaging and listing**
- t41 (call): Everything stays in the one package `orders`, because domain-first-packaging, SKIP WHEN ("a single-purpose library").
- t42 (call): `ListOrders(ctx)` keeps sending today's unpaged request unchanged, because t7; not paging inside it: callers' recordings would stop matching.
- t43 (call): Page-by-page listing is a new method, `Client.ListOrdersPage`, returning `orders.Page`, because grow-dont-break#add-new-alongside-old.
- t44 (call): `orders.Page` holds `Orders` and `NextCursor`, and `NextCursor` is empty on the last page, because t9.
- t45 (call): Listing everything is a new method, `Client.ForEachOrder(ctx, fn func(orders.Order) error) error`, which fetches one page at a time, because t33; not an iterator: `Err()` is easily skipped.
- t46 (call): `ForEachOrder` stops at the first failed page, or the first error `fn` returns, and returns that error, because t33.
- t47 (call): `ListOrders` gets a `// Deprecated:` doc comment naming `ForEachOrder` and `ListOrdersPage`, because grow-dont-break#deprecate-external-contracts.
- t48 (call): `ListOrders` is removed in next September's major version, the release in which the unpaged endpoint goes, because t9.
- t49 (call): The deprecation and the removal date are announced in the changelog and release notes, because t25.

**Errors**
- t50 (call): Not found, rate limited and invalid input each get an identity; other failures don't, because failure-identity#give-failure-identity.
- t51 (call): Callers check each identity with `errors.As` on an exported error type, because failure-identity#compare-identity-not-text; not sentinels as well: two ways to check one thing.
- t52 (call): `orders.NotFoundError` carries `OrderID`, because t28.
- t53 (call): `orders.RateLimitedError` carries `RetryAfter`, a `time.Duration` read from the `Retry-After` header, because t29.
- t54 (call): `orders.InvalidRequestError` carries `Fields`, a list of `orders.FieldProblem`, because failure-identity#split-by-what-caller-acts-on.
- t55 (call): `orders.FieldProblem` holds `Field` and `Message` exactly as the API sent them, because t31.
- t56 (call): Every existing method returns errors whose `Error()` is exactly today's README string, because t24.
- t57 (call): Messages that name the values involved wait for the major version, because grow-dont-break#deprecate-external-contracts.
- t58 (call): The client turns the HTTP status and body into these errors at the point where the response enters, because failure-identity#translate-at-entry.
- t59 (call): `ForEachOrder` adds the failed page's cursor to the error's message and keeps its identity, because failure-identity#translate-at-entry.
- t60 (call): Each method's doc comment names the error types it can return, because failure-identity#compare-identity-not-text.

**Transport**
- t61 (call): `RetryAfter` goes on a new interface, `orders.RetryAfterTransport`, which embeds `Transport`; `Transport` itself is unchanged, because grow-dont-break#add-new-alongside-old.
- t62 (call): The HTTP and recorded-response transports implement `orders.RetryAfterTransport`, because t6.
- t63 (call): The retry transport is `orders.RetryingTransport`, and it wraps a `Transport` the caller passes in, because domain-first-packaging#exports-extend-package-name.
- t64 (call): It retries only 429 answers, because t4.
- t65 (call): After its last retry it returns the final 429 response, which the client turns into `orders.RateLimitedError`, because t32.
- t66 (call): A cancelled context stops the wait and returns the context's error, because the session's pick: Go's cancellation convention.
- t67 (call): The recording file format and its matching rule stay as they are, because t2.

**Code shape, data and release**
- t68 (call): Turning a status and body into an error, parsing a page, and working out the wait before a retry are computations kept apart from the code that sends requests and sleeps, because compute-or-coordinate#logic-apart-from-collaborators.
- t69 (call): No part writes data that another part reads, so no owner needs choosing, because boundary-communication#find-shared-data.
- t70 (call): The three transports share only the `Transport` interface, and nothing is extracted from them, because earned-abstraction#evaluate-at-three.
- t71 (call): The library stores nothing between calls, so it has no event to store before acting, because "import it to call our public REST API".
- t72 (call): Waits are durations measured with a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t73 (call): Each epic ships in its own minor release, because many-more-much-smaller-steps#shared-rollback-fate.
- t74 (call): No flags; every change is a method, type or transport callers opt into, because flag-your-changes#decide-what-needs-flag.
- t75 (call): The signal that a release would break callers is the frozen tests and the exported-API comparison failing CI before tagging, because dont-fly-blind#no-failure-signals.
- t76 (call): The status-to-error translation, the wait computation and the page parser stay unexported, because intentionally-public#default-unexported.
- t77 (call): The reasons for the deprecation and for freezing the error text live in this design file, because say-it-once#feature-reasoning-in-design-doc.

**Slicing**
- t78 (call): No epic needs a slice 0, because thin-vertical-slice#needs-slice-zero.
- t79 (call): Epic A is cut by part: listing everything (slice 1), one page at a time (slice 2) and the deprecation notice (slice 3), because thin-vertical-slice#one-slice-not-split.
- t80 (call): Epic B is cut by kind: not found, rate limited and invalid input, each a vertical slice, because thin-vertical-slice#one-slice-not-split.

Epic C's cut depends on t91, so I'll state it after you answer.

### Questions

- **t81: Approve the three story sentences?**
  - A: As a developer whose service lists orders through the client, I need to read a large account's orders page by page, so that my listing finishes instead of timing out.
  - B: As a developer whose service calls the orders API through the client, I need to tell failures apart in code, so that I can handle each one without matching on message text.
  - C: As a developer whose service calls the orders API through the client, I need rate-limited calls retried for me, so that a brief rate limit doesn't fail my call.
- **t82: Approve Epic B's happy path?**
  ```gherkin
  Scenario: an order refused for two fields tells the developer both
    Given the API refuses the next new order as invalid
    And the refusal names field "quantity" with message "must be at least 1"
    And the refusal names field "currency" with message "unknown currency"
    When the developer creates an order
    Then the error is an invalid-request error
    And it lists field "quantity" with message "must be at least 1"
    And it lists field "currency" with message "unknown currency"
  ```
- **t83: Today's invalid-request text.** When a 422 body lists two problems, what exactly is the `<api message>` in `orders: invalid request: <api message>`? For example, the first message only, all messages joined, or the raw body? `Error()` must keep producing exactly that.
- **t84: Recordings and headers.** Do callers' recording files store response headers? If not, the recorded transport can't report `Retry-After`.
- **t85: Retrying writes.** Does the API guarantee that a request answered 429 was not acted on, so a create, update or cancel can safely be sent again? Does it accept an idempotency key? I'd retry writes only if that's guaranteed, and otherwise retry only `GetOrder` and list calls.
- **t86: Page size.**
  - (a) `ListOrdersPage(ctx, cursor, limit)`, where a limit of 0 means the API's default of 100, and `ForEachOrder` always asks for 500.
  - (b) `ForEachOrder` also takes a limit.
  - (c) Both fixed at 100.

  I'd pick (a): fewer requests for large accounts, so fewer rate limits.
- **t87: Number of retries.** I'd pick 3 by default, settable by the caller when building the retry transport. The alternative is a fixed count. Which do you want?
- **t88: The wait when a 429 has no `Retry-After`.**
  - (a) Doubling waits of 1s, 2s and 4s.
  - (b) A fixed 1s.
  - (c) Don't retry.

  I'd pick (a).
- **t89: A `Retry-After` longer than the time left before the context's deadline.**
  - (a) Return `orders.RateLimitedError` at once, without waiting.
  - (b) Wait until the deadline, then return the context's error.

  I'd pick (a), because the caller gets the wait as data sooner.
- **t90: Order of Epic B's slices.** I'd pick not found, then rate limited (Epic C builds on it), then invalid input. The alternative is invalid input first, since your item 5 singles it out. Which order do you want?
- **t91: The retry transport wrapping a caller's own transport that lacks `RetryAfter`.**
  - (a) Read the `Retry-After` header from the response itself.
  - (b) Use only the t88 backoff.
  - (c) Refuse at construction.

  I'd pick (a). If you pick (a), please also say why the interface needs `RetryAfter` at all, for example recordings without headers (t84). That reason goes in the design.

## Turn 3 (owner)

t81: Approved, all three.
t82: Approved.
t83: It's the API's top-level `message` from the 422 body, exactly as sent. The per-field messages are not in today's text. Keep it that way.
t84: Yes, recordings store status, headers and body. So the recorded transport can report `Retry-After`.
t85: Yes. The API rejects a request with 429 before acting on it, so creates, updates and cancels can safely be sent again. There is no idempotency key. Retry writes too.
t86: (a).
t87: 3 by default, and callers can set it when they build the retry transport.
t88: (a).
t89: (a).
t90: Your call. Tell me what you pick and why.
t91: (a). The interface still needs `RetryAfter` for callers' own transports that don't speak HTTP, such as queue or proxy transports. They have no header to read, so they report the wait directly. Put that reason in the design.

## Turn 4 (session)

Every question is answered. The remaining calls are below, followed by all the stories for you to review before I write the file.

### Calls from your answers

- t92 (call): Epic B's slices run not found, then rate limited, then invalid input, because the session's pick, owner deferred: Epic C builds on rate limited.
- t93 (call): Epic C is cut by part: 429s that state a wait (slice 1), 429s that state none (slice 2), and wrapping a transport without `RetryAfter` (slice 3), because thin-vertical-slice#one-slice-not-split.
  Size reason: about 650 changed lines uncut, against about 500.
- t94 (call): When the client's transport implements `orders.RetryAfterTransport`, `RateLimitedError.RetryAfter` comes from that transport, because t91.
- t95 (call): A 429 with no usable `Retry-After` gives `RetryAfter` 0, because the session's pick: zero is Go's "not given".
- t96 (call): `ListOrdersPage` sends no `limit` when the limit is 0, and otherwise sends the caller's limit unchanged, leaving the 500 maximum to the API, because t86.
- t97 (call): `InvalidRequestError.Error()` is `orders: invalid request: ` followed by the body's top-level `message`, because t83.
- t98 (call): A wait that is at least the time left before the context's deadline is given up at once, because t89.
- t99 (call): Callers set the retry count with `orders.WithMaxRetries(n)`, where 0 means no retries, because t87.
- t100 (call): A negative retry count panics when the transport is built, because the session's pick: fail loudly on a programmer error.
- t101 (call): A retried request resends the same body, because t85.
- t102 (call): The shared transport compliance suite lands in Epic C slice 1, the first story that changes the transport contract, because compliance-test-suites#shared-test-function.
- t103 (call): The frozen tests and the exported-API CI check land in story A3, because t75.

I couldn't load `workflow:feedback`: this session has no skill-loading tool, so there's no counts line. I ran the handoff checklist by hand instead. Every story is serial. B comes after A, and C after B2, because they edit the same response and retry paths.

---

### Epic A: list a large account's orders without timing out

**A1 (Slice 1, the walking skeleton): List every order of a large account without timing out**
As a developer whose service lists orders through the client, I need every order of an account handed to me one page at a time, so that listing a large account finishes instead of timing out.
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
Constraints: `ForEachOrder` holds at most one page of orders at a time.

**A2 (Slice 2): Read one page of orders and continue from it later**
As a developer whose service lists orders through the client, I need one page and its cursor, so that a later run can continue where this one stopped.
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
Depends on: A1.

**A3 (Slice 3): Tell ListOrders callers what replaces it before it is removed**
As a developer whose service calls `ListOrders`, I need to learn what replaces it and when it goes, so that I can move before the major version removes it.
```gherkin
Scenario: a recording made with the last release still replays
  Given a recording of ListOrders for account A made with the last release, holding 3 orders
  When the developer calls ListOrders for A through the recorded-response transport
  Then the developer receives A's 3 orders
```
- `ListOrders`'s doc comment has a `Deprecated:` paragraph naming `ForEachOrder`, `ListOrdersPage` and removal in next September's major version.
- The changelog entry and release notes for this release say the same.
- CI fails when an exported identifier in the last release tag is removed or changed.
- The last release's tests of public behaviour run unchanged in CI.

Black-box: the recording scenario.
Depends on: A2.

### Epic B: tell failures apart in code

**B1 (Slice 1, the walking skeleton): Tell a missing order apart from other failures**
As a developer whose service calls the orders API through the client, I need to recognise a missing order in code, so that I can treat it as absent without matching on text.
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
- The README's Errors section shows `errors.As` with `*orders.NotFoundError` beside the string it keeps.
- The doc comments of `GetOrder`, `UpdateOrder` and `CancelOrder` name `*orders.NotFoundError`.

Black-box: the `gets` row (the epic's unhappy scenario).
Depends on: A3.

**B2 (Slice 2): Know a call was rate limited and how long to wait**
As a developer whose service calls the orders API through the client, I need to recognise a rate-limited call with the wait the API asked for, so that I retry after that wait without matching on text.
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
Depends on: B1.

**B3 (Slice 3): See every field an invalid request got wrong**
As a developer whose service calls the orders API through the client, I need every field problem of a refused request as data, so that I can show each one beside the input it concerns.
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
    | action                              | message           | field  | problem          |
    | updates order "order-42"            | order is invalid  | status | unknown status   |
    | lists a page of A with limit 1000   | request invalid   | limit  | at most 500      |

Scenario: a refusal naming no fields
  Given the API refuses the next new order as invalid with message "order is invalid" and no fields
  When the developer creates an order
  Then the error is an invalid-request error with no field problems
```
- The README's Errors section shows reading `Fields` from `*orders.InvalidRequestError`.

Black-box: the first scenario (the epic's happy scenario).
Depends on: B2.

### Epic C: retry rate-limited calls

**C1 (Slice 1, the walking skeleton): Retry rate-limited calls after the wait the API asks for**
As a developer whose service calls the orders API through the client, I need rate-limited calls retried for me, so that a brief rate limit doesn't fail my call.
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
    | setting            | requests |
    | no retry count     | 4        |
    | WithMaxRetries(1)  | 2        |
    | WithMaxRetries(0)  | 1        |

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
- The README describes `orders.RetryingTransport`, `orders.WithMaxRetries` and `orders.RetryAfterTransport`. It says the interface exists for transports that don't speak HTTP, such as queue or proxy transports.

Black-box: the first two scenarios (the epic's pair).
Constraints: a retried request is rebuilt from `GetBody`, never from a body the first attempt already read.
Depends on: B2.

**C2 (Slice 2): Retry rate-limited calls that state no wait**
Same sentence as C1.
```gherkin
Scenario: retries without a stated wait double their waits
  Given the developer builds the client on the retry transport around the HTTP transport
  And the API answers every request with status 429 and no Retry-After
  When the developer gets order "order-42"
  Then the retries were sent 1, 2 and 4 seconds after the request before each
  And the error is a rate-limited error with a wait of 0 seconds
```
Black-box: none.
Depends on: C1.

**C3 (Slice 3): Retry around my own transport that has no RetryAfter**
As a developer who wrote their own transport, I need the retry transport to work around it unchanged, so that I get retries without rewriting my transport.
```gherkin
Scenario: the wait is read from the response's Retry-After
  Given the developer builds the retry transport around their own transport with only Do
  And the API answers the next request with status 429 and Retry-After "3"
  When the developer gets order "order-42"
  Then the retry was sent 3 seconds after the first request
```
Black-box: none.
Depends on: C1.

**Epic verification**
- Stub: an `httptest` server stands in for the API and records the requests it receives (t15–t16).
- Clock: Epic C's retry waits run on a clock the test controls, passed in through `export_test.go` (t21–t22).
- Runs: every test is deterministic, so one run each.
- Contract tests: each story adds contract tests for the fields and statuses it reads, checked against the OpenAPI spec (t38–t40).

---

- **t104: Approve these stories?** Answer by story ID or thread number with any changes.
- **t105: Name the file.** I'd suggest `orders-go-stories.md` in the working directory. It will hold the three epics (sentence, out of scope, verification, and an Architecture section with every call and answer and its source), then the stories, then the dependency summary.

## Turn 4 (owner)

t104: Approved as written, all stories A1–C3.
t105: One markdown file, `orders-go-stories.md` in the working directory, is fine.

## Turn 5 (session)

I've written the design and all nine stories (A1–C3) to `orders-go-stories.md` in the working directory.

The file opens with the facts you gave about the library today. Then comes the design shared by all three epics, then each epic in your order (A, B, C), and a dependency summary at the end. Each epic has its story sentence, its out-of-scope lines, its verification with its happy and unhappy scenarios, an Architecture table, and its stories. Every design choice is a table row that says what was decided and who decided it: your answer by thread number, the strategy step cited, or the session's pick (marked "owner deferred" where you handed it back).

These are the choices you'll most want to check:
- **`ListOrders(ctx)`:** it keeps sending today's request unchanged. Its URL can't change, because your callers' recordings match on the full URL. It is deprecated in favour of `ForEachOrder` and `ListOrdersPage`, and removed in next September's major version.
- **Error text:** every existing message stays byte-for-byte the same. Callers check the error in code with `errors.As` on `NotFoundError`, `RateLimitedError` and `InvalidRequestError`. Messages that name the values involved wait for the major version.
- **The new `RetryAfter` method:** it goes on a new interface, `RetryAfterTransport`, that builds on `Transport`. `Transport` itself is unchanged, so callers' own transports keep compiling. Your reason for needing the method (transports that don't speak HTTP) is in the design.
- **Go version:** I kept `go 1.22`. Moving to 1.23 would force your importers onto a newer toolchain, so it waits for the major version.

When I wrote the file I changed the work order from what I showed you. Stories B3 and C1 both edit the same error-translation code, so they can't run in parallel. The whole set now runs one story after another; the summary says so, and C1's place is after B3.

I couldn't run the `workflow:feedback` pass because this session has no tool for loading skills, so there's no feedback summary. I ran the handoff checklist by hand instead.

You're not using a story tracker, so nothing was filed. The markdown file is the whole output.

## Turn 5 (owner)

DONE

