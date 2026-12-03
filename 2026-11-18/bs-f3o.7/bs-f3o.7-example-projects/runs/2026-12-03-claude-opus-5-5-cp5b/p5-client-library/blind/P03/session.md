# Session P03

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I found no library code here: the working directory has no `go.mod`. I loaded the strategy index, so the design choices can cite strategy steps later. This is the Goal phase. Please answer each thread as "t1: …".

**t1.** Where is the library's code? I need it to read the actual names: `ListOrders`, the transport interface and its methods, how errors are built today, and which other list calls exist. Is it a path I can read, or should I write the stories without it?

**t2.** Your request holds three features. Each has a different reason, and each could ship without the others:
- (a) Large accounts can list all their orders (items 1–3)
- (b) Errors callers can check in code (items 4–5)
- (c) A third transport (item 7)

Item 6, keeping callers' trust, reads as a constraint on all three rather than a feature of its own. I'd pick one file with three epic sections, each with its own story sentence, then the stories. Which do you want: all three, or only some of them in this session?

**t3.** Here are draft story sentences for (a) and (b). Do they say who wants each feature and why? Please correct the role or the outcome where they're wrong.
- (a) *As a developer whose account holds many orders, I need to list orders a page at a time, so that I get all my orders without a timeout.*
- (b) *As a developer calling the orders API, I need errors I can check in code, so that my program reacts to each kind of failure without matching message text.*

  I've treated "see what was wrong with an invalid request" (item 5) as a check on (b), part of its acceptance, rather than a separate feature. Is that right, or would a caller want field-level details even without error kinds?

**t4.** What is the third transport, who asked for it, and what does it let them do that they can't do today? I need that to write (c)'s sentence.

**t5.** Should "List calls" in item 1 include list endpoints other than orders? If so, which ones?

**t6.** Here are some out-of-scope lines. Which should I keep or drop?
- No change to the REST API itself. The library uses the pagination the API already offers.
- The library does not retry rate-limited requests on its own. It only reports them as rate limited.
- No new list filters or sort orders beyond what the API's cursor already carries.

**t7.** For the exit test, describe in one sentence what will be true for outside callers after this ships that isn't true today. If you keep more than one feature, give one sentence for each.

I haven't decided how `ListOrders` changes or goes away, how the error strings stay matchable, or how the transport interface grows without breaking callers' own transports. Each of these could break existing callers, so they come in the architecture phase, after these answers.

## Turn 1 (owner)

t1: There's no code you can read here. Write the stories without it, and use the names from my prompt (`ListOrders(ctx)`, the transport interface).

t2: All three, in this session. Pagination (a) is the most wanted because large accounts are failing today, so put it first. Use one markdown file with three epic sections, as you proposed.

t3: Both sentences are right. Yes, item 5 is part of (b)'s acceptance, not a separate feature. A caller who gets field-level details still needs to know the error is "invalid input" first.

t4: Callers want a transport that retries with backoff when they hit rate limits. Callers asked for it. Today they get the rate-limit failure and have to write their own retry loop. With it, their calls wait and retry on their own.

t5: Only orders, for now.

t6: Keep the first and third lines. Reword the second: the default HTTP transport does not retry on its own. Retrying happens only when a caller opts into the new backoff transport from (c).

t7: (a) A large account can list all its orders without a timeout. (b) A caller can tell not found, rate limited, and invalid input apart in code, and can see every bad field, while the error strings we listed in the README still match. (c) A caller can choose a transport that retries rate-limited calls with backoff, and their existing transports and recorded-response tests keep working unchanged. Also for your constraints: about 300 known importers, and we can reach them only through release notes and the changelog. `ListOrders` can go in the major version next September, not before.

## Turn 2 (session)

The Goal phase is done. Here are the three story sentences:

- **(a)** *As a developer whose account holds many orders, I need to list orders a page at a time, so that I get all my orders without a timeout.*
- **(b)** *As a developer calling the orders API, I need errors I can check in code, so that my program reacts to each kind of failure without matching message text.*
- **(c)** *As a developer whose calls hit rate limits, I need a transport that retries with backoff, so that my calls go through without my own retry loop.* This one comes from your t4 answer.

All three build code, so the architecture phase runs after this one. This phase is **verification**: how we'll know each feature works.

**Calls.** These are settled by your answers or a strategy rule. Correct any of them by its number.

- t8 (call): The black-box tests call the library's exported functions from a test package outside the library, the way callers do, because testing__black-box-integration#enter-through-public-interface.
- t9 (call): A local HTTP server stands in for the orders REST API, and the library's own code runs for real, because testing__black-box-integration#real-inside-stub-outside; not the recorded transport, which would skip the HTTP transport.
- t10 (call): The black-box tests are written in Go, because "We publish a Go client library".
- t11 (call): The unit tests run with Go's `testing` package under `go test`, because the session's pick: it is the language's standard harness.
- t12 (call): Turning an API response into an error kind is proven in unit tests, because testing#push-tests-down.
- t13 (call): Reading the field problems out of an invalid-input response is proven in unit tests, because testing#push-tests-down.
- t14 (call): Deciding whether another page is left is proven in unit tests, because testing#push-tests-down.
- t15 (call): Computing the delay before each retry is proven in unit tests with the times passed in as data, because time-in-tests#how-tests-get-times.
- t16 (call): Each feature gets one happy and one unhappy black-box scenario, because testing#budget-each-layer.
- t17 (call): The backoff black-box test moves a clock it controls, handed in when that transport is built, because time-in-tests#controlled-clock-as-collaborator.
- t18 (call): The HTTP, recorded-response and backoff transports all pass one shared test suite for the transport interface, each through its own factory, because compliance-test-suites#two-implementations-one-contract.
- t19 (call): A contract test checks that every error string the README lists still comes back unchanged, because t7.
- t20 (call): A contract test replays a recording made with today's recorded-response transport through the new library and gets today's results, because t7.
- t21 (call): A contract test builds a transport with only today's interface methods and runs calls through it unchanged, because t7.
- t22 (call): (a)'s unhappy scenario is a failure on a later page reported as an error, never as a shorter list that looks complete, because testing__black-box-integration#one-happy-one-unhappy.
- t23 (call): (b)'s unhappy scenario is a server failure reported as none of the three kinds, because testing__black-box-integration#one-happy-one-unhappy; not the README strings, which t19 already covers.

**Questions.** Please answer each one.

**t24.** Do you approve these happy-path drafts for (a) and (c)? I'll draft (b)'s after t25.
```gherkin
Scenario: (a) a large account lists all its orders
  Given an account with 250 orders, which the API serves 100 per page
  When the caller lists all the account's orders through the paged listing
  Then the caller has received 250 orders
  And each order is received once, in the order the API served them

Scenario: (c) a rate-limited call goes through after a wait
  Given a client built on the backoff transport
  And the API answers the first orders request with rate limited and the next with one page of orders
  When the caller lists the orders
  Then the caller receives that page of orders
  And the API received the request twice
```

**t25.** Which calls does the library have besides `ListOrders(ctx)`, and which of them write, such as creating or updating an order? I need a real call for (b)'s not-found and invalid-input scenarios, and the answer also affects t31.

**t26.** What are the exact error strings the README lists today?

**t27.** For each **order** the caller receives: what does the caller do with it next? My pick is that they process it in their own code and need nothing more from the library.

**t28.** For each **cursor**: what does the caller do with it next? My pick is that they pass it straight back to get the next page in the same run, and don't store it to resume later. If they do store it, whether a cursor expires becomes part of (a).

**t29.** For each **field problem** in an invalid-input error: what does the caller do with it next? My pick is that they show the field and the reason to their own user, so each problem carries the API's field name and the API's reason text.

**t30.** For the **rate-limited error** a caller gets when the backoff transport has used all its retries, or when they use the plain HTTP transport: what does the caller do with it next? My pick is that they wait as long as the API asked and then try again, so the error carries that wait. Does the API send a wait time, such as a `Retry-After` header?

**t31.** Which unhappy scenario should (c) use? The two candidates rank close:
- **A.** A call that fails for a reason other than rate limiting is sent once and not retried. If any call writes (t25), retrying it after a server failure could create a duplicate order. That is wrong data, the top of the ranking.
- **B.** When the retries run out, the caller gets the rate-limited error. Without this, the caller is left waiting, which is a worse experience but gives no wrong result.

My pick is A if any call writes, and B if none do.

**t32.** Is the REST API built and released by your team on the same pipeline as this library, and does it publish a spec, such as OpenAPI? If it isn't on the same pipeline, I'd add consumer-side contract tests for the API fields the library relies on: the cursor, the field-problem body and the rate-limit answer. Where a spec exists, those tests are checked against it (testing__contract#identify-what-you-use). My pick is to add them.

## Turn 2 (owner)

t24: Approved, both.
t25: Besides ListOrders: GetOrder(ctx, id), CreateOrder(ctx, order), UpdateOrder(ctx, id, changes) and CancelOrder(ctx, id). Create, Update and Cancel write.
t26: "order not found", "rate limit exceeded", "invalid request", "unauthorized" and "internal server error". The README is the source of truth, so have the test check against its list.
t27: Agreed. They process each order in their own code and need nothing more from the library.
t28: Agreed. They pass the cursor straight back in the same run and don't store it to resume later.
t29: Agreed. Each problem carries the API's field name and the API's reason text, and callers show both to their own user.
t30: Yes, the API sends a `Retry-After` header in seconds on rate-limited answers. The error should carry that wait.
t31: A. Calls do write, and a duplicate order is the worst outcome.
t32: My team builds the API, but it ships on its own pipeline, not this library's. It publishes an OpenAPI spec. Add the consumer-side contract tests and check them against the spec.

## Turn 3 (session)

This finishes verification for (a) and (c), and starts the **architecture** phase.

Here is (b)'s happy-path draft. It follows from t25 and t29. The reason texts are example values that the stand-in server returns.

```gherkin
Scenario: (b) a refused order names every bad field
  Given an order with quantity 0 and currency "XX"
  And the API refuses that order with reason "must be at least 1" on field "quantity"
  And the API refuses that order with reason "unknown currency" on field "currency"
  When the caller creates the order
  Then the error is the invalid-input kind
  And the error carries field "quantity" with reason "must be at least 1"
  And the error carries field "currency" with reason "unknown currency"
  And the error's text is "invalid request"
```

**Calls.** These are settled by your answers or a strategy rule. Correct any of them by its number.

- t34 (call): The library stays one package, not split by domain, because guidance/index.md, domain-first-packaging (skip: "a single-purpose library").
- t35 (call): Each README-listed error's text stays exactly its README string, because grow-dont-break#classify-additive-or-subtractive; not README string plus details: breaks callers comparing with `==`.
- t36 (call): The contract test reads the expected strings from the README's list, because t26.
- t37 (call): Only not found, rate limited and invalid input get a kind callers can compare, because "They want to tell apart not found, rate limited, and invalid input".
- t38 (call): Callers check a kind with `errors.Is` against an exported sentinel error, because failure-identity#compare-identity-not-text.
- t39 (call): An invalid request gives one error that lists every field problem as data, because failure-identity#split-by-what-caller-acts-on.
- t40 (call): The rate-limited error carries the `Retry-After` wait as a duration, because t30.
- t41 (call): `ListOrders(ctx)` keeps its signature and is marked `Deprecated:` with its replacement named, because grow-dont-break#deprecate-external-contracts.
- t42 (call): `ListOrders(ctx)` is removed in the major version next September, not before, because t7.
- t43 (call): The removal is announced, with migration steps, in the release notes and the changelog, because grow-dont-break#announce-major-break.
- t44 (call): The third transport's extra method goes on a new interface that embeds today's, and the library uses it only on transports that implement it, because grow-dont-break#add-new-alongside-old.
- t45 (call): The backoff transport retries only rate-limited answers, because t31.
- t46 (call): A wait between retries ends when the caller's context ends, and the call returns the context's error, because the session's pick: Go's cancellation convention.
- t47 (call): The backoff transport's clock is set through an unexported hook that only the library's own tests reach, because intentionally-public#default-unexported.
- t48 (call): The cursor is an opaque string the caller passes back unchanged, because t28.
- t49 (call): The library stores nothing between calls and the API keeps the orders, because "Outside developers import it to call our public REST API for orders".
- t50 (call): No time is turned into a date, and waits are measured on a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t51 (call): The four decisions in t12 to t15 are pure functions, kept apart from the code that calls the API, because compute-or-coordinate#logic-apart-from-collaborators.
- t52 (call): No data in the library is written by more than one part, so no owner needs choosing, because boundary-communication#find-shared-data.
- t53 (call): Listing gets no shared abstraction, since only orders page, because earned-abstraction#keep-duplication-under-three.
- t54 (call): No flag guards the new calls or the backoff transport, because flag-your-changes#decide-what-needs-flag.
- t55 (call): Each feature ships in its own minor release, because many-more-much-smaller-steps#shared-rollback-fate.
- t56 (call): The feature reasoning is kept once, in the design file this session writes, because say-it-once#feature-reasoning-in-design-doc.
- t57 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t58 (call): Each feature is cut into the parts a caller uses on their own, most wanted first, because thin-vertical-slice#one-slice-not-split.

**Questions.** Please answer each one.

**t33.** Do you approve (b)'s happy-path draft above?

**t59.** What is the library's package name, the last element of its import path?

**t60.** Which Go version does the module's `go.mod` require today? If it is 1.23 or later, listing all orders can return a standard iterator you use with `for range`. If it is older, it would be a Scanner-style `Next`/`Order`/`Err` type. Raising the required version would break callers on older Go.

**t61.** What does the transport interface look like today: its methods, and do they return the raw response (status, headers, body) or an error? This decides where status codes become error kinds (failure-identity#translate-at-entry). My pick is one place above the transport, so the recorded transport and callers' own transports get the kinds too.

**t62.** What is the one extra method the backoff transport needs, and what does it do?

**t63.** What should `ListOrders(ctx)` do from now on?
- **A.** Keep today's single request, deprecated. Large accounts still time out unless they switch to the new call.
- **B.** Fetch page by page inside the call, keeping the same signature and the same result. It is still deprecated.

  My pick is B: the many callers on `ListOrders` stop timing out without changing their code. Under B, though, the caller's context deadline covers the whole walk. Orders created during the walk may also appear, where one request would have been a single snapshot.

**t64.** Does the API take a page size? If so, should callers be able to set it? My pick is an optional page size, with the API's default when it isn't set.

**t65.** What backoff policy should the transport follow? My pick:
- Wait `Retry-After` when it is given; otherwise wait 1s, 2s, then 4s.
- Retry at most 3 times, with the count settable when the transport is built.
- After that, return the rate-limited error from the last answer.

  Should a very long `Retry-After` be capped?

**t66.** Does a rate-limited answer from the API guarantee the request had no effect? If yes, the backoff transport retries `CreateOrder`, `UpdateOrder` and `CancelOrder` on rate limiting too. If not, it retries reads only. My pick is to retry writes only if the API guarantees this.

**t67.** Should the backoff transport wrap any transport the caller hands it, including their own, or only the HTTP transport? My pick is any transport.

**t68.** In what order should (b)'s three kinds ship? My pick is rate limited first, because (c)'s final error uses it, then invalid input, then not found.

**t69.** What signal would show a release failing in callers' hands? My pick is that the library sends its version in the `User-Agent`, and the API's dashboards show error rate and timeouts per library version. Does it send its version today?

**t70.** These export names assume the t59 package is `orders`. Package-level names repeat no word of the package name (domain-first-packaging#exports-extend-package-name). Method names follow the existing `ListOrders`/`GetOrder` family.
- `orders.ErrNotFound`, `orders.ErrRateLimited`, `orders.ErrInvalidInput`
- `orders.InvalidInputError{Problems []FieldProblem}` and `orders.FieldProblem{Field, Reason}`
- `orders.RateLimitedError{RetryAfter}`
- `orders.Page{Orders, Next}` and `Client.ListOrdersPage(ctx, cursor)`
- `Client.AllOrders(ctx)`
- `orders.NewBackoffTransport(next)`

  Do you approve these, or which do you want changed?

**t71.** What should the markdown file be called, and where should it go? My pick is `docs/design/orders-client-improvements.md`.

## Turn 3 (owner)

t33: Approved.

t59: `orders`.

t60: `go.mod` requires Go 1.21 today, and we don't raise it. Iterator or Scanner is your call; tell me what you pick and why.

t61: It has one method, `Do(ctx, *http.Request) (*http.Response, error)`. It returns the raw response, and an error only for transport failures. Where status codes become kinds is your call; tell me what you pick and why.

t62: Callers want a transport that retries with backoff on rate limits. The exact method it needs is your call; tell me what you pick and why.

t63: B. Callers on `ListOrders` should stop timing out without changing code. Note the deadline and snapshot caveats in its doc comment.

t64: Yes, the API takes an optional page size. Let callers set it, with the API's default when they don't.

t65: Approved as proposed. Cap `Retry-After` at 60 seconds. Past that, return the rate-limited error right away.

t66: Yes. The API rejects rate-limited requests before doing anything, so retrying writes is safe.

t67: Any transport.

t68: Approved: rate limited, then invalid input, then not found.

t69: It doesn't send its version today. Yes, add it to the `User-Agent` and use per-version error rate and timeouts as the signal.

t70: Your call; tell me what you pick and why.

t71: Put it all in one markdown file. The name and location are your call; tell me what you pick and why.

## Turn 4 (session)

You handed back five items (t60, t61, t62, t70, t71). I've settled each below with its reason. Your answers also raised one question I need answered before I draft.

**Calls.** Correct any of them by its number.

- t72 (call): `AllOrders` returns a Scanner-style `*orders.Iterator` with `Next`, `Order` and `Err`, because t60 keeps Go 1.21; not a `for range` iterator, which needs Go 1.23.
- t73 (call): Status codes become error kinds in one unexported function that the `Client` runs on the response `Do` returns, because failure-identity#translate-at-entry; not inside each transport, because callers' own transports would never have it.
- t74 (call): The backoff transport adds no method to the interface: it implements today's `Do` and resends requests through `http.Request.GetBody`, because the session's pick, owner deferred: `Do` already carries everything a retry needs.
- t75 (call): The export names proposed in t70 stand, because domain-first-packaging#exports-extend-package-name.
- t76 (call): `ListOrdersPage` takes `orders.PageOptions{Cursor, Size}`, where zero values mean the first page and the API's default size, because the session's pick, owner deferred: a struct can gain fields later without breaking callers.
- t77 (call): `AllOrders(ctx, pageSize)` treats a page size of 0 as the API's default, because t64.
- t78 (call): `NewBackoffTransport(next)` returns `*orders.BackoffTransport`, whose exported `MaxRetries` field starts at 3, because t65.
- t79 (call): A rate-limited answer with no `Retry-After` gives a wait of zero on the error, because the session's pick: zero means none was given.
- t80 (call): The `User-Agent` carries `orders-go/<module version>`, read from the Go build info, because t69; not a hand-edited constant, which can drift from the release tag.
- t81 (call): The `User-Agent` change is its own story and lands before any feature's first release, because dont-fly-blind#no-failure-signals.
- t82 (call): (a)'s slices go in this order: `ListOrders` fetching page by page, then `AllOrders`, then `ListOrdersPage`, because t63.
- t83 (call): When a page fails, `ListOrders` returns no orders and the error, because t22.
- t84 (call): `AllOrders` asks for the next page only after the caller has taken every order on the current one, because t3.
- t85 (call): (b)'s and (c)'s stories land after (a)'s, one at a time, because they change the same response path, references/session.md, Slices.
- t86 (call): (b) is cut into three slices in the t68 order, because thin-vertical-slice#one-slice-not-split.
- t87 (call): (c) is one slice, because thin-vertical-slice#one-slice-not-split.
- t88 (call): The file is `orders-client-design.md` in the working directory, because the session's pick, owner deferred: no repository here to put it in.

t74 goes against your first prompt, which said the third transport needs one more method. A backoff transport that wraps another transport can retry through `Do` alone, so this feature needs no new method. t44 stays as the rule if a later transport does need one. t21's contract test, a transport with only `Do`, still guards today's callers.

**Question.**

**t89.** How does the recorded-response transport match an outgoing request to a recording? By method and path, or by the full URL with its query?

This matters because of t63 (B). `ListOrders` will now send a page size, so its request URL changes.
- **Method and path:** callers' recorded `ListOrders` tests keep passing. The recorded answer has no next cursor, so the walk stops after one page with the same orders.
- **Full URL:** those tests stop finding a recording and fail. That breaks t7. The options I see:
  - **(i)** The recorded transport answers a paged `ListOrders` request from the recording of the unpaged one when no paged recording exists.
  - **(ii)** Drop B for callers on the recorded transport.

  My pick is (i).

I'll write the design and stories to the file once t89 is answered.

## Turn 4 (owner)

t89: The recorded-response transport matches today on method plus the full URL, query included. Existing recorded tests must keep passing, so dropping pagination for those callers isn't acceptable. How you keep them passing is your call; (i) is fine if you're picking it, just note why in the file.

t74: Accepted. If backoff fits through `Do`, I'm glad not to add a method.

## Turn 5 (session)

I've written the design and stories to `orders-client-design.md` in the working directory. Every design line says who decided it: your answer by thread number, the strategy step cited, or my pick after you handed an item back, with its reason. Nothing is left open. I couldn't load the `workflow:feedback` skill in this session, so its counts line is missing.

**One last call:**

t90 (call): The recorded-response transport answers a paged first `ListOrders` request from the recording of the unpaged one when no paged recording exists, because the session's pick, owner deferred: it keeps every existing recording passing unchanged.

This works because today's unpaged answer holds every order, so it has no next cursor and the walk stops after it. A request carrying a cursor never falls back. The file explains this in the Compatibility table, and story A1 has two scenarios for it.

**What's in the file:**
- **Architecture:** shared decisions in tables, grouped as compatibility and deprecation, errors, pagination, backoff, structure and rollout, slicing, and testing.
- **S0:** add the library's version to the `User-Agent`. This is the failure signal from t69, and it lands before any feature's first release.
- **Epic A:** A1 makes `ListOrders` fetch page by page; it's the walking skeleton. A2 adds `AllOrders` and marks `ListOrders` deprecated. A3 adds `ListOrdersPage`.
- **Epic B:** B1 rate limited, B2 invalid input with every bad field, B3 not found, in your t68 order.
- **Epic C:** one story, C1, the backoff transport.
- **Order:** S0, A1, then A2 and A3 in parallel, then B1, B2, B3 and C1.

**Three things to look at:**
- **The error text is unchanged.** Errors with a kind keep exactly their README text (t35). The field problems and the wait are only available as data, never in the text. That keeps callers who compare with `==` working, but the text stays terse until the major version.
- **C1 has seven scenarios,** over the usual five. They all show one rule, retrying only rate-limited answers within a schedule and a cap, so I kept it as one story.
- **(c) adds no method to the transport interface** (t74, which you accepted). The first prompt said one was needed. The rule for adding one later without breaking callers' transports is still in the design (t44).

**t91.** Do you approve these stories as written? If not, which story or design line needs changing? Answer by its ID (S0, A1, B2, …) or its t-number.

## Turn 5 (owner)

t91: Approved as written, including the t90 fallback for recorded responses. DONE

## Turn 6 (session)

Thanks. The stories are approved as written, including the t90 fallback for recorded responses. `orders-client-design.md` is final, with no open decisions.

I haven't filed them anywhere: there's no beads tracker here, so the file holds everything. If you file them later, each "Depends on" line becomes a blocking link. Swap the story IDs (S0, A1, …) for the tracker's IDs once each story has one.

## Turn 6 (owner)

DONE

