# Session P01

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find the library's source. The working directory is a scratch folder with no Go code in it that I could read. That leaves the code facts open, so t1 asks for the source first.

We're in phase 1 (Goal). Your request holds three features, so I'll write each as its own epic in the same file. Each question below has a number; answer as "t3: …".

**t1.** Where is the library's source? I'll read it for the list calls, the error type, the transport interface and the recorded-response format before I ask anything it can answer. My pick: you give me a path. If there's none, I'll work from your description.

**t2.** Which list calls besides `ListOrders(ctx)` exist? You wrote "List calls", plural. My pick: if t1 gives me the code, I'll read them from it. If not, please list them.

**t3.** Listing epic, draft sentence:
> As an outside developer whose account has many orders, I need to fetch my orders one page at a time, so that listing all of them finishes instead of timing out.

Wants 1 and 2 fit in this sentence. I treat want 3, retiring `ListOrders(ctx)` one day, as a check on this capability. It doesn't make sense without a replacement. Do you accept this sentence, or how would you change it?

**t4.** Should callers who keep calling `ListOrders(ctx)` unchanged also stop timing out? Your want 2 doesn't say whether that's included.
- (a) Yes: `ListOrders` walks the pages internally.
- (b) No: only the new paged call fixes the timeout.

My pick: (a). Many callers depend on it, and they'd get the fix without changing any code. Which do you choose?

**t5.** Errors epic, draft sentence:
> As an outside developer calling the orders API, I need to tell the kind of a failure in code, so that my code can respond to not found, rate limited and invalid input differently.

Do you accept this sentence, or how would you change it?

**t6.** Want 5, seeing what was wrong with an invalid request: is it its own epic, or a check inside t5? A developer would want the field-by-field detail even without typed errors, for example to show it to their own users. So I'd make it its own epic:
> As an outside developer sending an order request, I need to see every field that was wrong, so that I can fix all of them in one go.

My pick: its own epic, with this sentence. Which do you choose?

**t7.** Transport epic: what is the third transport, and what does it let callers do that they can't do today? Your description doesn't say what it is or why callers want it, so I can't write its "so that" clause.

**t8.** Want 6, "keep trusting it": what does it mean concretely? My pick: before the major version, no caller's code that compiles and passes its tests today stops doing so. That covers matching on error strings, calling `ListOrders(ctx)`, implementing the transport interface, and tests that use the recorded-response transport. Is that what you mean, or something more or less?

**t9.** Proposed out-of-scope lines, for all three epics. Strike or change any:
- Changes to the REST API itself. The library follows the API as it is.
- Work planned for the major version, other than what these epics need to prepare for it.
- Retry or backoff on rate limiting. Callers get the kind of error; they decide what to do with it.

Do you accept these lines?

**t10.** Exit test for listing: in one sentence, what is true after it ships that isn't true today?

**t11.** Exit test for errors, and for invalid-request details if t6 makes that its own epic: in one sentence each, what is true after it ships that isn't true today?

**t12.** Exit test for the transport: in one sentence, what is true after it ships that isn't true today?

Once these are answered, I'll move to verification and design: pagination shape, error types, and adding the interface method without breaking custom transports. Every choice there will be cited to a strategy step or to your answer.

## Turn 1 (owner)

t1: There's no path to give you. Work from my description.

t2: `ListOrders(ctx)` is the only list call today. "List calls" means any list call we add later should page the same way.

t3: Accepted.

t4: (a). Existing `ListOrders` callers get the fix without changing code. Pagination is the most wanted change because large accounts are failing today.

t5: Accepted.

t6: Its own epic, with your sentence.

t7: The third transport retries with backoff when the API rate-limits. Callers can then ride out rate limits without writing their own retry loop.

t8: Yes, and a bit more:
- The error strings listed in the README keep matching exactly, because callers match on them.
- `ListOrders(ctx)` stays until the major version next September, not before.
- We have about 300 known importers and can only reach them through release notes and the changelog. So every deprecation and new API must be announced there before it matters to them.

t9: Keep the first two lines. Strike the third: retry with backoff on rate limits is exactly the third transport, so it's in scope.

t10: An account of any size can list all its orders, through the paged call or through `ListOrders`, without timing out.

t11: Errors: a caller can tell not found, rate limited and invalid input apart in code, and the README strings still match. Invalid-request details: a caller can read every wrong field of a rejected request from the error in one go.

t12: Callers can use a transport that retries with backoff on rate limits. Their existing custom transports still compile, and their recorded-response tests still pass unchanged.

## Turn 2 (session)

The exit tests for all four epics passed (t10–t12). This work changes Go source, so the architecture phase will run after this one.

This turn is phase 2, verification: how we'll know each epic works. Phase 3 will cover pagination shape, error types and the interface change. I'm not showing any test drafts yet, because they depend on facts only you have (t25–t31).

**Calls (correct any by its number):**

- t13 (call): The black-box tests call the library's exported functions from a test package outside the library, because testing__black-box-integration#enter-through-public-interface.
- t14 (call): A local HTTP server stands in for the orders REST API, and the library's own code runs for real, its HTTP transport included, because testing__black-box-integration#real-inside-stub-outside.
- t15 (call): The black-box tests are written in Go, because "We publish a Go client library".
- t16 (call): Unit tests run under `go test` with Go's standard `testing` package, because the session's pick: the toolchain's own runner.
- t17 (call): Logic over plain values is proven in unit tests, not through the stand-in server, because testing#push-tests-down. That covers building the next page's request, sorting a failure into its kind, reading the field problems and working out backoff delays.
- t18 (call): Each epic gets exactly one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.
- t19 (call): The backoff delay is tested as a computation, given the attempt number and the API's answer, because time-in-tests#how-tests-get-times.
- t20 (call): The retrying transport retries only answers that say the API is rate-limiting, because "retries with backoff when the API rate-limits"; not network failures: could duplicate a created order.
- t21 (call): The HTTP and retrying transports both pass one shared test suite for the transport interface, because compliance-test-suites#two-implementations-one-contract.
- t22 (call): That shared suite stays unexported, because intentionally-public#promote-on-concrete-need.

**Questions on contracts:**

**t23.** Is the REST API built and deployed by the same team and pipeline as the library?
- If yes, the stand-in server is enough, per testing__contract's skip rule.
- If no, contract tests check the endpoints and fields the library actually uses (testing__contract#identify-what-you-use).

My pick: no. Which is it?

**t24.** The callers are outside developers. testing__contract#collect-consumer-contracts says to collect their contracts, but you can only reach them through the changelog. The options:
- (a) We write their contract ourselves, as a stand-in caller module in the repo. It matches every README error string, implements the transport interface exactly as it is today, and runs a recorded-response test exactly as callers record them today. A failure blocks the release (testing__contract#failing-contract-blocks-change).
- (b) Do (a), and also invite importers in the changelog to send us their own tests.

My pick: (a). Which do you choose?

**Facts I need, because there's no code to read:**

**t25.** What does cursor pagination look like on the API?
- What are the request parameter names (cursor, page size) and the next-cursor field in the response?
- Does a request without a cursor return the first page, or still the whole list?
- Is the old unpaged request still served?

**t26.** How does the recorded-response transport match a request to a recording: method and path only, or the query string too? I'm asking because two of your answers may conflict. t4 has `ListOrders` walk pages, so it sends a new request with paging parameters. If recordings match on the query string, every caller's existing `ListOrders` recording stops matching, which breaks t12. Tell me how matching works, and if they do conflict, which of t4 and t12 gives way.

**t27.** What method or methods does the transport interface have today? What is the one new method the retrying transport needs, and what for?

**t28.** Besides `ListOrders`, which calls exist (get order, create order, …)? Which of them can answer not found, rate limited, or invalid input?

**t29.** What does the API send back for invalid input? Show me the body, with its field paths and per-field messages. For rate limiting, does it send a `Retry-After` header or a similar field?

**t30.** What are the README's error strings, word for word?

**t31.** What is the module path and the package name callers import?

**What the developer does with each output next:**

**t32.** An outside developer gets a page of orders and its cursor. What do they do with it next? My pick: they process the page, then ask for the next one with the cursor in the same run. The other case is storing the cursor to resume later, which would raise the question of cursor expiry.

**t33.** An outside developer gets a not-found error. What do they do with it next? My pick: they treat the order they asked for as absent, for example by showing "no such order" or dropping their local copy. Does the error need to carry the order id?

**t34.** An outside developer gets a rate-limited error. What do they do with it next? My pick: they wait and try again later, so the error carries the API's wait time as data, if t29 says the API sends one.

**t35.** An outside developer gets an invalid-input error. What do they do with it next? My pick: they show each field problem to their own user, against that field. Each problem then needs the field's path as the API names it, plus a message.

**Unhappy paths:**

**t36.** Listing: suppose `ListOrders` fails on page 7 of 10, for example because it's rate limited. The worst failure here is a partial list that looks complete. The options:
- (a) Return the error and no orders.
- (b) Return the orders so far plus the error.

My pick: (a), and this case becomes the listing epic's unhappy scenario. Which do you choose?

**t37.** Errors: the top two failures rank the same, both wrong results.
- (a) A README string no longer matches, so an existing caller's branch silently stops firing.
- (b) Rate limiting is reported as not found, so a new caller treats a live order as gone.

My pick: (a), because your t8 makes those strings a promise to about 300 importers. Which one is the unhappy scenario?

**t38.** Retrying transport: the API keeps rate-limiting. When does the transport give up and return the rate-limited error?
- (a) After a fixed number of attempts. Say how many.
- (b) Only when the caller's context deadline passes.
- (c) Whichever of the two comes first.

My pick: (c). If the API sends a wait time, the transport always waits at least that long, and it never waits past the caller's deadline. Which do you choose?

I'll draft the invalid-request unhappy scenario and the four happy-path drafts for your approval once t25–t31 are answered.

## Turn 2 (owner)

t23: No. The REST API is built and deployed by a separate team on its own pipeline.

t24: (b). Write the stand-in caller module and let a failure block the release, and also invite importers in the changelog to send us their tests.

t25: The request takes `cursor` and `limit`, and the response has `next_cursor`, which is empty on the last page. A request with `limit` and no cursor returns the first page. The old unpaged request (no `limit`) is still served and still returns the whole list.

t26: Recordings match on method, path and the full query string. They do conflict, and t4 gives way: existing callers' `ListOrders` recordings must keep matching. How `ListOrders` gets there is your call; tell me what you pick and why.

t27: Today the interface has one method, `Do(ctx, *http.Request) (*http.Response, error)`. The retrying transport needs `Replay(*http.Request) (*http.Request, error)`, which rebuilds a request with a fresh body so it can be sent again after a backoff wait.

t28: The other calls are `GetOrder(ctx, id)`, `CreateOrder(ctx, input)`, `UpdateOrder(ctx, id, input)` and `CancelOrder(ctx, id)`.
- Every call, `ListOrders` included, can be rate limited.
- `GetOrder`, `UpdateOrder` and `CancelOrder` can answer not found.
- `CreateOrder` and `UpdateOrder` can answer invalid input.

t29: Invalid input comes back as 422 with this body:
`{"errors":[{"field":"shipping.address.zip","message":"must be 5 digits"},{"field":"items[0].quantity","message":"must be greater than 0"}]}`
Rate limiting comes back as 429 with a `Retry-After` header in seconds.

t30: The README lists these strings: "order not found", "rate limit exceeded" and "invalid request".

t31: The module path is `github.com/acme/orders-go` and the package is `orders`.

t32: Agreed: they process the page and fetch the next one in the same run. We don't promise that cursors can be stored and resumed later.

t33: Agreed, and yes, the error carries the order id.

t34: Agreed, and it carries the `Retry-After` wait as data.

t35: Agreed: each problem carries the API's field path and its message.

t36: (a). Return the error and no orders.

t37: (a). The README string case is the unhappy scenario.

t38: (c). Give up after 5 attempts or when the caller's deadline passes, whichever comes first. Always wait at least `Retry-After`, and never wait past the deadline.

## Turn 3 (session)

Your answers settle phase 2's open items. Below are the remaining phase-2 calls, a few new questions your answers raised, and the black-box drafts for your approval. Phase 3 (architecture: names, the interface change, deprecation, flags) comes after you approve the drafts.

**How `ListOrders` gets the fix without breaking recordings (t26; you handed it to me):**

- t39 (call): `ListOrders` walks pages with `limit` and `cursor`. The recorded-response transport changes in one place: when a first-page request (`limit`, no `cursor`) has no exact recording, it serves the unpaged recording for the same method and path as the only page. Source: the session's pick, owner deferred. The reason: an unpaged recording has no `next_cursor`, so the walk stops after that one page and returns exactly the recorded list. That keeps t10 (no timeouts through `ListOrders`) and t12 (recordings still pass) both true. Recordings of new paged requests match exactly, as they do today.

**t40.** t39 has a cost. `ListOrders` now sends `?limit=…` instead of the bare request. A caller whose own transport, or own fake, matches the exact URL would no longer match, and t8 promised their tests keep passing. The options:
- (a) Accept it, and say so in the changelog. The stand-in caller module from t24 then checks a custom transport that ignores the query.
- (b) Keep `ListOrders` sending the unpaged request. Only the new paged call avoids the timeout, which gives up t10 for `ListOrders` callers.

My pick: (a). Which do you choose?

**Contracts (t23, t24):**

- t41 (call): Consumer-side contract tests cover only what the library uses: the paged list request and `next_cursor`, 404, 422 with its `errors` body, and 429 with `Retry-After`. Because testing__contract#identify-what-you-use.

**t42.** Does the API team publish a contract artifact, such as an OpenAPI spec? If they do, testing__contract#validate-against-artifact checks those expectations against it. If they don't, the consumer tests are the living spec.

**Errors:**

- t43 (call): Each error's text stays exactly its README string, and the order id and wait time go only in data, because t8 ("keep matching exactly").

**Time in the retry tests:**

**t44.** Retrying is behaviour that unfolds over time, so time-in-tests#how-tests-get-times sends it to a clock the tests control. That clock is passed in where the retrying transport is built (time-in-tests#controlled-clock-as-collaborator). A black-box test, though, can only build the transport through what's exported. The options:
- (a) Export a clock option on the retrying transport. Callers could also use it in their own tests.
- (b) Export no clock. The retry sequence is unit-tested with a controlled clock passed in inside the module (5 attempts, at least `Retry-After`, never past the deadline). The black-box pair uses a stand-in API that answers `Retry-After: 0`, on the real clock.

My pick: (b). (a) adds a public option nobody has asked for (intentionally-public#promote-on-concrete-need). Which do you choose?

**t45.** Invalid-request details, unhappy path. The top-ranked failure is a wrong field left out of the list (wrong result), but the happy path's two fields already check for that. The next is a 422 whose body names no fields (degraded). The caller then gets the invalid-input kind, the text `"invalid request"` and an empty list of problems. My pick: the empty-body 422 case as the unhappy scenario. Which do you choose?

**Drafts to approve.** Each is one epic's happy and unhappy black-box scenarios. I'll name things in phase 3.

**t46.** Do you approve the listing pair?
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

**t47.** Do you approve the errors pair?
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

**t48.** Do you approve the invalid-request details pair? The second scenario assumes t45's pick.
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

**t49.** Do you approve the retrying-transport pair? It assumes t44's pick (b).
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

## Turn 3 (owner)

t40: (a). Large accounts failing today is the bigger problem. Put the `?limit=` change in the changelog and release notes, since that's the only way we reach the ~300 importers.

t42: Yes, the API team publishes an OpenAPI spec. Validate against it.

t44: Your call, tell me what you pick and why. Your (b) and its reason are fine with me.

t45: Agreed, use the empty-body 422 as the unhappy scenario.

t46: Approved.

t47: Approved.

t48: Approved.

t49: Approved.

## Turn 4 (session)

Phase 2 passes. Every epic has an approved happy/unhappy pair, and the test language and harness are settled. This message is phase 3, the architecture.

There's no code to read, so every answer comes from your words, a strategy step, or your earlier answers. Correct any call by its number. Questions t74–t82 come at the end.

**Deferred from phase 2:**
- t50 (call): No clock is exported. The retry sequence is unit-tested with a clock passed in inside the module, and the black-box pair uses `Retry-After: 0` on the real clock. Source: the session's pick, owner deferred, because intentionally-public#promote-on-concrete-need.
- t51 (call): Consumer-side contract expectations are validated against the API team's OpenAPI spec, because testing__contract#validate-against-artifact.

**Packages and names:**
- t52 (call): All new exports go in the existing package `orders`, and no new domain packages are made, because guidance/index.md, domain-first-packaging, skip: "a single-purpose library".
- t53 (call): The paged call is `(*Client).ListOrdersPage(ctx, cursor string, limit int) (orders.Page, error)`, with an empty cursor meaning the first page, because the session's pick: matches existing method names.
- t54 (call): The page type is `orders.Page{Orders, NextCursor}`, because domain-first-packaging#exports-extend-package-name; not `orders.OrderPage`: repeats the package name.
- t55 (call): The failure identities are the types `orders.NotFoundError{OrderID}`, `orders.RateLimitError{RetryAfter time.Duration}` and `orders.InvalidInputError{Problems []FieldProblem}`, checked with `errors.As`, because failure-identity#compare-identity-not-text; not sentinel vars too: duplicate identity surface.
- t56 (call): Each field problem is `orders.FieldProblem{Field, Message}`, carrying the API's path and message unchanged, because t35.
- t57 (call): Exports are only the names in t53–t56, the extended transport interface (t63) and the retrying transport's constructor, because intentionally-public#promote-on-concrete-need.

**Logic apart from calls out:**
- t58 (call): Turning a status and body into an error is a pure function, called by the client right after the transport's `Do` returns, because compute-or-coordinate#logic-apart-from-collaborators.
- t59 (call): The backoff delay is a pure function of the attempt number, `Retry-After` and the time left before the deadline, because compute-or-coordinate#logic-apart-from-collaborators.
- t60 (call): The client turns API failures into the error types, not the transport, so callers' own transports get them unchanged, because failure-identity#translate-at-entry.
- t61 (call): When the retrying transport gives up, it returns the last 429 response unchanged, and the client turns it into `RateLimitError`, because failure-identity#translate-at-entry.
- t62 (call): One rejected request reports one `InvalidInputError` that lists every problem, because failure-identity#split-by-what-caller-acts-on.

**Growing the contract:**
- t63 (call): `Replay` goes on a new interface that embeds today's transport interface, and existing implementers keep satisfying the old one, because grow-dont-break#add-new-alongside-old.
- t64 (call): The client keeps accepting the old interface, because grow-dont-break#add-new-alongside-old.
- t65 (call): The library's HTTP and recorded-response transports gain `Replay`, because grow-dont-break#apply-additive-directly.
- t66 (call): The error types keep their README text, which makes them additive, so they ship directly, because grow-dont-break#classify-additive-or-subtractive.
- t67 (call): `ListOrders` gets a `Deprecated:` doc comment naming `ListOrdersPage` and the September major version, because grow-dont-break#deprecate-external-contracts.
- t68 (call): Each deprecation, the `?limit=` change and each new export is announced in the changelog and release notes in the release that brings it, because t8 and t40.
- t69 (call): Keeping the README strings as error text breaks failure-identity#message-for-the-fixer, and the order id and wait time go in data instead, because t8 ("keep matching exactly").

**Ownership, sharing, replay, time:**
- t70 (call): The cursor belongs to the API, and the library passes it through without reading it, because boundary-communication#single-owner.
- t71 (call): No shared base is extracted from the three transports, because earned-abstraction#evaluate-at-three; they vary: sending, replaying recordings, waiting and resending.
- t72 (call): The library stores nothing, and a call that stops part way is sent again whole by its caller, because t32.
- t73 (call): Retry waits are measured with a monotonic clock, and no zone enters the feature, because utc-computation#convert-to-utc-on-entry.

**Releases and slices:**
- t74 (call): Each epic ships in its own minor release, so callers can roll one back by pinning the previous version, because many-more-much-smaller-steps#shared-rollback-fate.
- t75 (call): The error types, the paged call and the retrying transport get no flag, because flag-your-changes#decide-what-needs-flag ("inherently opt-in").
- t76 (call): A release is blocked when `gorelease` reports an incompatible API change, because dont-fly-blind#no-failure-signals.
- t77 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero; nothing in the feature is new infrastructure.
- t78 (call): Listing is cut into `ListOrders` walking pages (slice 1, the walking skeleton) and then `ListOrdersPage`, because thin-vertical-slice#one-slice-not-split and t4.
- t79 (call): Errors are cut into one slice per kind, because thin-vertical-slice#one-slice-not-split (kinds are parts).
- t80 (call): Invalid-request details and the retrying transport each stay one slice, because thin-vertical-slice#one-slice-not-split.
- t81 (call): This file holds the feature's reasoning, because say-it-once#feature-reasoning-in-design-doc.

**Questions:**

**t82.** What is the transport interface's name today, which package holds the transports, and what is the client type's name? I'm guessing `orders.Transport` and `orders.Client`, but that's only a guess. Your answer fixes the extended interface's name, which I'd propose as `orders.ReplayTransport`.

**t83.** Are any of the three errors exported as variables today, for example `orders.ErrNotFound`? If so, callers may compare with `==`, and the new types must keep that working.

**t84.** What is the API's largest allowed `limit`? My pick: `ListOrders` asks for that largest page, so it sends the fewest requests.

**t85.** What should the backoff delay be?
- (a) Exactly `Retry-After`, with growth only when the header is missing.
- (b) The larger of `Retry-After` and 100 ms doubled per attempt.

Both are capped by the deadline (t38). My pick: (b). It is real backoff, and the black-box unhappy test still waits only about 1.5 s. Which do you choose?

**t86.** What does the retrying transport send through?
- (a) It wraps any transport that has `Replay`: HTTP, recorded, or a caller's own once they add `Replay`. A caller's old transport doesn't fit until then; the compiler says so, and no existing code breaks.
- (b) It is its own HTTP transport only.

My pick: (a). Callers can also put it in front of the recorded-response transport in their tests. Which do you choose?

**t87.** The orders API belongs to another team. Should any new behaviour change anything in it beyond what the caller's call asks for? My pick: no. Retries resend only requests the API refused with 429, and paging only reads.

**t88.** `ListOrders` changing from the bare request to `?limit=` changes existing behaviour. Should it get an opt-out?
- (a) Ship directly. A caller rolls back by pinning the previous minor version.
- (b) Add a client option that restores the bare request until September.

My pick: (a). It's a fix, and (b) would add a second path that lives until September. Which do you choose?

**t89.** After a release, the only failure signal from importers is what they report to you. Where should they report?
- (a) The repo's issue tracker, named in each release note.
- (b) Something else you already run.

My pick: (a). Which do you choose?

**t90.** Which error kind should be the first error slice? My pick: not found, then rate limited, then invalid input. Not found is the errors epic's happy path, and invalid input comes last because the details epic builds on it. Which order do you choose?

## Turn 4 (owner)

t82: Today it's `orders.Transport`, both transports live in package `orders`, and the client is `orders.Client`. The extended interface's name is your call; tell me what you pick and why.

t83: No. None of the three are exported as variables today. Callers only match on the README strings.

t84: The API allows at most 100 per page.

t85: (b). Use the larger of `Retry-After` and 100 ms doubled per attempt, capped by the deadline.

t86: (a). It wraps any transport that has `Replay`, so callers can also put it in front of the recorded-response transport in their tests.

t87: No. Nothing new may change anything in the orders API beyond what the caller's call asks for.

t88: Whether this gets an opt-out is your call; tell me what you pick and why.

t89: (a). Use the repo's issue tracker, named in each release note.

t90: The slice order is your call; tell me what you pick and why.

## Turn 5 (session)

The last three items you handed back are settled below as calls. The stories follow, and three questions close the message: one fact, approving the stories, and the file name.

**Calls:**
- t91 (call): The extended interface is `orders.ReplayTransport`, a `Transport` that can also `Replay`. Source: the session's pick, owner deferred, because domain-first-packaging#exports-extend-package-name; not `orders.Replayer`: hides that it sends.
- t92 (call): `ListOrders` sending `?limit=` ships with no opt-out, because flag-your-changes#decide-what-needs-flag says to ship a known fix directly, and the timeout was never correct.
- t93 (call): The order is the listing skeleton first, then not found, rate limited, invalid input, then field details, with the retrying transport alongside. Source: the session's pick, owner deferred, because t4 makes listing most wanted, and the field details build on invalid input.
- t94 (call): `ListOrders` asks for pages of 100, because t84.
- t95 (call): `ListOrdersPage` passes `limit` to the API unchecked, because guidance/index.md, scrub-on-entry, skip ("doesn't act on any field").
- t96 (call): A 422 whose body isn't the `errors` shape gives no field problems, because t45.
- t97 (call): The retrying transport gives up when the next wait would reach the deadline, because t38 ("never wait past the deadline").

I couldn't load workflow:feedback, because there's no skill-loading tool in this session, so its counts line is missing here.

---

## Epic 1: List every order of a large account

As an outside developer whose account has many orders, I need to fetch my orders one page at a time, so that listing all of them finishes instead of timing out.

Out of scope: changes to the REST API; major-version work beyond preparing for it; storing a cursor and resuming later (t32).

### L1. List every order of a large account through ListOrders without timing out
Slice 1, the walking skeleton.

As an outside developer who calls `ListOrders` today, I need it to return every order of a large account, so that my code stops timing out without changes.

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
  Then ListOrders returns no orders and no error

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
- The repo has a stand-in caller module. It implements `orders.Transport` as it is today, including a transport that ignores the query string, and it runs a recorded-response test recorded before this release. CI fails the release when it fails.
- CI runs `gorelease` against the last tag, and an incompatible change fails the release.
- The changelog and release note say that `ListOrders` now sends `limit` and `cursor`, and that a transport matching the bare URL must accept them. They also invite importers to send in their own tests.

Black-box: both of the epic's pair (the first two scenarios).

Notes: the recorded transport's fallback applies only to a first-page request (`limit`, no `cursor`) that has no exact recording (t39).

### L2. Fetch my orders one page at a time
As an outside developer working through many orders, I need one page and the cursor to the next, so that I can process each page before fetching the next.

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
- `ListOrders`'s doc comment starts `Deprecated:`. It names `ListOrdersPage` and says removal comes in the major version next September.
- The changelog and release note announce `ListOrdersPage` and the deprecation, with its September removal.

Black-box: none.

Depends on: L1.

## Epic 2: Tell failures apart in code

As an outside developer calling the orders API, I need to tell the kind of a failure in code, so that my code can respond to not found, rate limited and invalid input differently.

Out of scope: changing any README error string (t8).

### E1. Tell a missing order apart in code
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
- The stand-in caller module matches `err.Error() == "order not found"` and passes.
- The README says how to check `orders.NotFoundError` with `errors.As`, and the changelog announces it.

Black-box: the GetOrder row, the epic's happy path.

### E2. Tell a rate limit apart in code, with its wait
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
```
- The stand-in caller module matches `"rate limit exceeded"` and passes.
- The README and changelog document `orders.RateLimitError`.

Black-box: the GetOrder row, the epic's unhappy path.

Depends on: E1 (same classification function) and L2 (the ListOrdersPage row).

### E3. Tell invalid input apart in code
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
- The stand-in caller module matches `"invalid request"` and passes.
- The README and changelog document `orders.InvalidInputError`.

Black-box: none.

Depends on: E2.

## Epic 3: See every wrong field of a rejected request

As an outside developer sending an order request, I need to see every field that was wrong, so that I can fix all of them in one go.

### D1. Read every wrong field of a rejected order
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
- Problems are listed in the API's order.
- The README and changelog document `InvalidInputError.Problems` and `orders.FieldProblem`.

Black-box: the first and third scenarios, the epic's pair.

Depends on: E3.

## Epic 4: Ride out rate limits

As an outside developer whose calls get rate-limited, I need a transport that retries with backoff, so that I can ride out rate limits without writing my own retry loop.

Out of scope: retrying anything other than a 429 (t20, t87).

### R1. Ride out rate limits without my own retry loop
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
    | 5 | 0 s  | 60 s   | the call returns "rate limit exceeded" with no attempt 6 |
    | 1 | 10 s | 5 s    | the call returns "rate limit exceeded" with no attempt 2 |
    | 1 | 0 s  | 101 ms | attempt 2 is sent 100 ms later                           |
    | 1 | 0 s  | 100 ms | the call returns "rate limit exceeded" with no attempt 2 |
    | 3 | 0 s  | none   | attempt 4 is sent 400 ms later                           |
```
- `orders.HTTPTransport` and the recorded-response transport satisfy `orders.ReplayTransport`.
- The stand-in caller module's `Transport`, which has no `Replay`, still compiles and is accepted by `orders.Client`.
- The README and changelog document the retrying transport and `ReplayTransport`.

Black-box: the first two scenarios, the epic's pair.

Constraints: the retrying transport keeps no state between requests, so concurrent calls never share attempt counts.

---

**Design and verification** (goes in the file): every call from t13–t97 with its source, plus your answers. The highlights:
- One stand-in API server per test, recording the requests it receives (t14).
- Consumer contract tests checked against the OpenAPI spec (t41, t51).
- One compliance suite run by both HTTP and retrying (t21).
- The stand-in caller module plus `gorelease` gate each release (t24, t76).
- Each epic ships in its own minor release, and each release note names the issue tracker (t74, t89).
- Story dependencies: L1 → L2; E1 → E2 → E3 → D1, and E2 also needs L2. R1 runs in parallel with all of them. E1, E2, E3 and D1 run in sequence because they edit the same classification function.

**Questions:**

**t98.** If a 429 arrives with no readable `Retry-After`, what goes in `RateLimitError.RetryAfter`?
- (a) 0, meaning unknown, while the retrying transport still backs off.
- (b) A default, such as 1 s.

My pick: (a). E2 gets the matching row once you answer.

**t99.** Do you approve these stories as drafted?

**t100.** What file name should I write it all to? My pick: `orders-go-design-and-stories.md` in the working directory.

## Turn 5 (owner)

t98: (a). Use 0 to mean unknown, and the retrying transport still backs off on its own schedule.
t99: Yes, I approve the stories as drafted.
t100: Write it all to one markdown file, `orders-go-design-and-stories.md` in the working directory.

## Turn 6 (session)

I've written the design and all eight stories to `orders-go-design-and-stories.md` in the working directory.

**What's in it**
- **Shared sections:** what today's callers are promised (t8), the verification and architecture choices common to all four epics, and the contracts that parallel stories could collide on (error text, error types, the one function every error story edits, and changelog/README edits).
- **Four epics:** listing, failure kinds, field details and the retrying transport. Each has its sentence, your exit test, out-of-scope lines, a verification section with your approved happy/unhappy pair, an architecture table and its stories.
- **A dependency summary** at the end. The four error stories run one after another because they edit the same function. The retrying transport can run alongside everything else.

Every design choice records what was decided and who decided it: a strategy step (e.g. `grow-dont-break#add-new-alongside-old`), your answer by thread number, your first prompt quoted, or the session's pick. Where you handed a choice back (t26, t44, t82, t88, t90), the file says either "the session's pick, owner deferred" or names the strategy step that settled it.

**Changes since the version you approved**
- **t98:** the rate-limit story has a new scenario: a 429 with no `Retry-After` gives `RetryAfter` 0. The retrying transport's table has a matching row (no `Retry-After` on attempt 2 → 200 ms wait).
- **A name I had made up:** the draft named the HTTP transport `orders.HTTPTransport`. You only told me the package, so the file now says "the library's HTTP transport". Check that line against the real type name.

**Not done**
- I couldn't load workflow:feedback, so there's no counts line from it.
- Nothing is filed in a tracker; the file is the only output.

## Turn 6 (owner)

DONE

