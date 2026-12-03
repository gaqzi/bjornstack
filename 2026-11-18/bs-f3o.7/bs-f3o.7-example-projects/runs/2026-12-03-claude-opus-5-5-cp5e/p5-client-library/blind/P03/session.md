# Session P03

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory for the library's code and found none (no `go.mod`), so I can't look up the transport interface, the error strings, or how `ListOrders` is wired. Before writing any design, I need to pin down the goal. Your seven wants look like three features, with want 6 running through all of them. Each item below has a thread number. Please answer as "t3: ...".

**t1.** Where is the library's source? Please give a path or a repo I can read. The design depends on the current transport interface, the error strings callers match on today, and the module path and version. I would rather read those than ask you about them.

**t2.** Feature A, listing. My proposed sentence:
> As an outside developer with a large account, I need to walk my orders one cursor page at a time, so that listing all my orders finishes.

This puts wants 1 and 2 in one feature. Paging is the capability, and finishing for large accounts is the outcome. Is that the reason your callers want pagination, or do they want something else from it, such as picking up where they left off after a failure?

**t3.** Want 3, stopping maintenance of `ListOrders(ctx)` one day. I see two options:
- (a) A check on feature A: `ListOrders` is marked deprecated and points to the new paging call. It is only removed in next year's major version.
- (b) A separate piece of work with its own epic.

I would pick (a), because nobody can be moved off `ListOrders` until the replacement exists. Which do you want?

**t4.** Feature B, errors. My proposed sentence:
> As an outside developer, I need to check in code whether a call failed as not found, rate limited, or invalid input, so that my program can respond to each failure correctly.

Want 5 is seeing every invalid field. Would callers want that even if the errors could not be checked in code, for example as better text? If yes, it is a second feature with its own epic. If they only use it after checking that an error is invalid input, it is a check on feature B. I would pick "a check on B". Which is it?

**t5.** Feature C, the third transport. What is the third transport, and why do callers want it? I can't write the outcome clause without that reason. The other half of want 7, callers' recorded-response tests still passing, reads to me as a check on C rather than a feature of its own.

**t6.** Want 6, "the people who use the library today keep trusting it." My pick is to treat it as a check on each feature rather than a feature of its own. Every epic would then have to show that code and tests written against today's release still compile and behave the same. Do you agree, or does trust also mean something else to you, such as a changelog, migration notes, or a deprecation timeline?

**t7.** Exit test: in one sentence, what will be true after all this ships that is not true today?

All of this changes Go source, so the architecture phase will run once the goal and verification are settled.

## Turn 1 (owner)

t1: There's no checkout for this session, so work from the first prompt and my answers. The error strings we have shipped are the ones listed in the README, and callers match on those exact strings.

t2: Yes. Large accounts are failing today, and finishing the listing is the reason. Pagination is the most wanted change. Resuming after a failure is a nice side effect, not the goal.

t3: (a). ListOrders gets marked deprecated and points to the paging call. It is removed in the major version next September, not before.

t4: A check on B. Callers want the field list once they know the error is invalid input. They don't need it as better text on its own.

t5: The third transport retries with backoff when it hits rate limits. Callers want it so their calls get through rate limiting without each of them writing their own retry loop. Agreed that the recorded-response tests still passing is a check on C.

t6: Agree it's a check on each feature. Trust also means release notes, a changelog entry for every change, and a stated deprecation timeline pointing to September. Those are the only ways we reach our roughly 300 importers. Today's shipped error strings must keep matching.

t7: Large accounts can list all their orders, callers can branch on error kinds in code, and a retrying transport exists, all without breaking any caller's existing code or tests.

## Turn 2 (session)

The goal is settled, and all three epics change Go source, so the architecture phase will run after this one.

**Goal sentences** (from t2, t4, t5):
- **A:** As an outside developer with a large account, I need to walk my orders one cursor page at a time, so that listing all my orders finishes.
- **B:** As an outside developer, I need to check in code whether a call failed as not found, rate limited, or invalid input, so that my program can respond to each failure correctly.
- **C:** As an outside developer, I need a transport that retries with backoff when the API rate-limits me, so that my calls get through without my own retry loop.

**Checks on every epic** (from t3, t6, t7):
- Code and tests written against today's release still compile and pass.
- The error strings shipped in the README keep matching.
- Every change gets a changelog entry and release notes.
- `ListOrders` is deprecated, points to the paging call, and is removed in the major version next September.

## Verification: calls

These settle from the prompt or a rule. Correct any one by its number.

t8 (call): The tests that drive the entry point are written in Go, because "We publish a Go client library".
t9 (call): The entry point is the library's exported API, called from a test package outside the library's own package, because testing__black-box-integration#enter-through-public-interface.
t10 (call): The orders REST API is stubbed by an HTTP server started in the test, and the library's client and transports run for real, because testing__black-box-integration#real-inside-stub-outside.
t11 (call): Unit tests run under `go test` with the standard `testing` package, because the session's pick: standard, no new dependency.
t12 (call): Turning an API response into an error kind is proven in unit tests, because testing#push-tests-down.
t13 (call): Reading the per-field problems out of an invalid-input response is proven in unit tests, because testing#push-tests-down.
t14 (call): The backoff delay is tested with the current time and the API's response passed in as data, because time-in-tests#how-tests-get-times.
t15 (call): The retry sequence is tested with a clock the test controls, passed in where the transport is built, because time-in-tests#controlled-clock-as-collaborator.
t16 (call): Consumer contract tests cover only the endpoints and fields the library reads from the orders API, because testing__contract#identify-what-you-use.
t17 (call): Those contract tests run against the stubbed API, because testing__contract#tests-against-stub.
t18 (call): One shared test function sits beside the transport interface and exercises its contract, because compliance-test-suites#shared-test-function.
t19 (call): The HTTP, recorded-response and retrying transports each run that function through their own factory, because compliance-test-suites#factory-per-implementation.
t20 (call): Epic A's unhappy path is a page failing partway through, which must not look like a finished listing, because testing__black-box-integration#one-happy-one-unhappy; not a skipped order: a stub can't cause that.
t21 (call): Epic C's unhappy path is rate limiting that outlasts every retry, because testing__black-box-integration#one-happy-one-unhappy.

## Verification: questions

**t22.** The README error strings. I need the exact shipped text for not found, rate limited and invalid input to quote in the scenarios. Please paste them, plus any other shipped strings that callers match on.

**t23.** `ListOrders(ctx)` for large accounts. Should the deprecated method stop timing out too?
- (a) It is rebuilt on the paging call. Same signature, still returns everything, no single huge request.
- (b) It is left as it is, and only the new call fixes large accounts.

I would pick (a). Many callers won't migrate before September, and (a) changes no signature. Which do you want?

**t24.** Epic B's unhappy path. The top two failures I see, both wrong results:
- (a) A server failure such as a 500 is reported as one of the three kinds, so callers take the wrong branch, for example treating an order as missing.
- (b) An error's text drifts from the README string, so the string matching of all ~300 importers breaks at once on upgrade.

I would pick (a). (b) is still covered as a scenario in a story and by the compatibility tests. Which do you want?

**t25.** Facts about the API that I can't read. Answer each sub-item by its letter:
- (a) Does a rate-limited response say how long to wait, for example with a `Retry-After` header?
- (b) What does an invalid-input response give for each wrong field? I'm guessing a field name and a message.
- (c) Does the API publish a machine-readable spec, such as OpenAPI? If it does, the contract tests validate against it (testing__contract#validate-against-artifact).

**t26.** The importers' side of the contract. testing__contract#collect-consumer-contracts says to collect contracts from consumers, which isn't practical with ~300 anonymous importers. Options:
- (a) A compatibility suite we write ourselves. It pins today's exported API (checked with `gorelease`/`apidiff` in CI) and the README error strings, and a failure blocks the release.
- (b) Also ask a few large importers for their tests.

I would pick (a). Which do you want?

**t27.** Retry limits for C:
- How many retries does the transport make before giving up?
- What is the longest it waits between tries?
- Can callers change these?

My pick is 3 retries, at most 30s per wait, both set by options at construction, and the caller's context always cuts the wait short.

**t28.** Callers' own transports. Should the compliance test function from t18 be exported, so callers can run it against the transports they write themselves? I would pick yes: it gives them a way to check their transport against the new interface. Which do you want?

**t29.** What does the actor do with each output next? These are my guesses:
- (a) **Each order from the paging call:** the developer processes it, for example storing or displaying it, and asks for nothing more.
- (b) **A not-found error:** the developer treats the order as missing.
- (c) **A rate-limited error:** the developer waits and tries again. That needs the error to carry how long to wait. I would pick yes, if t25a says the API sends a wait time.
- (d) **The field list on an invalid-input error:** the developer shows each field's problem to their own user. That needs a field name and a message per entry.

Please correct any that are wrong.

**t30.** Do you approve these happy paths, one per epic? Values in angle brackets wait on t22 and t27.

```gherkin
# Epic A
Scenario: a large account lists every order
  Given account A with 250 orders on the orders API
  And the API returns at most 100 orders per page
  When the developer lists A's orders with the paging call to the end
  Then the developer has received 250 orders
  And each order is received once, in the order the API returned them

# Epic B
Scenario: a missing order is told apart in code
  Given no order "O-404" on the orders API
  When the developer fetches order "O-404"
  Then the error is the not-found kind
  And the error's text is "<shipped not-found string>"

# Epic C
Scenario: a rate-limited call gets through
  Given the orders API answers rate limited to the first two requests for order "O-7"
  And then answers with order "O-7"
  When the developer fetches order "O-7" through the retrying transport
  Then the developer receives order "O-7"
  And the API has received 3 requests
```

## Turn 2 (owner)

t8–t21: no corrections.

t22: The README lists these exactly: not found `orders: order not found`, rate limited `orders: rate limit exceeded`, invalid input `orders: invalid input`. The only other one callers match on is `orders: unauthorized`.

t23: (a). Rebuild it on the paging call, with the same signature, until September.

t24: (a).

t25: (a) yes, rate-limited responses are a 429 with a `Retry-After` header in seconds. (b) yes, each wrong field has a field name and a message. (c) yes, we publish an OpenAPI 3 spec for the orders API.

t26: (b) is out, because we can only reach importers through release notes and the changelog. How you build the compatibility suite is your call; tell me what you pick and why.

t27: Your defaults are fine: 3 retries, 30s at most per wait, both settable by options at construction, and the caller's context always wins.

t28: yes, export it. We want people who write their own transports to be able to check them.

t29: (a)–(d) are all right. For (c), yes, the error carries the wait time from `Retry-After`.

t30: Approved. Use the strings from t22 and the limits from t27.

## Turn 3 (session)

Verification is settled. Below are the architecture decisions. The calls come first, each settled by a rule, the prompt or an earlier answer; correct any of them by its number. The questions follow, and I'll draft no stories until every one is answered.

## Architecture: calls

**Packages and exports**
- t31 (call): The library owns one capability, orders, because "call our public REST API for orders".
- t32 (call): The paging call takes a cursor and returns one page plus the next cursor, because "List calls support the API's cursor pagination"; not an iterator: it hides the cursor.
- t33 (call): A page is the exported type `orders.Page`, because domain-first-packaging#exports-extend-package-name.
- t34 (call): The compliance suite lives in a sub-package that imports the library and is imported by nothing in it, because domain-first-packaging#no-sibling-domain-imports.
- t35 (call): Anything this design does not name as exported stays unexported, because intentionally-public#default-unexported.

**ListOrders**
- t36 (call): `ListOrders(ctx)` keeps its signature and walks every page through the paging call, because t23.
- t37 (call): `ListOrders` returns no orders and the error when any page fails, because "returns every order at once".
- t38 (call): `ListOrders` gets a `Deprecated:` doc comment naming the paging call and its removal in v2 in September 2027, because t3.

**Errors**
- t39 (call): The error kinds are exported sentinel errors that callers check with `errors.Is`, because failure-identity#compare-identity-not-text.
- t40 (call): Unauthorized gets a kind like the other three, because t22 says callers match on its string.
- t41 (call): A rate-limited error carries the `Retry-After` wait as a `time.Duration`, read with `errors.As`, because t29.
- t42 (call): An invalid-input error carries every wrong field's name and message in one error, read with `errors.As`, because failure-identity#split-by-what-caller-acts-on.
- t43 (call): Each kind's `Error()` text is exactly its README string, because t22.

**The retrying transport**
- t44 (call): The new method goes on a new interface that embeds the existing one, so transports callers have written keep compiling, because grow-dont-break#add-new-alongside-old.
- t45 (call): The retrying transport wraps a transport the caller passes in, because failure-identity#translate-at-entry.
- t46 (call): It retries only responses that are rate limited, because "retries with backoff when it hits rate limits".
- t47 (call): It waits the `Retry-After` seconds when the response has them, because t25.
- t48 (call): With no `Retry-After` it waits 1s, then 2s, then 4s, because the session's pick: plain doubling, under the cap.
- t49 (call): Waits are durations on Go's monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t50 (call): No time becomes a date, so no zone enters the design, because utc-computation#utc-unless-one-zone-matters.
- t51 (call): The clock is an unexported field, which the black-box test sets through `export_test.go`, because intentionally-public#default-unexported.
- t52 (call): The wrapped transport, the clock and the limits are fixed when the transport is built, because testing__unit#collaborators-received-set-up.
- t53 (call): Choosing the next wait, or giving up, is a pure function of the attempt, the `Retry-After` and the limits, because compute-or-coordinate#logic-apart-from-collaborators.
- t54 (call): The three transports share no extracted code, because earned-abstraction#evaluate-at-three.

**Data, replay, releases and signals**
- t55 (call): No data is shared to give an owner, because the library only exists to "call our public REST API for orders".
- t56 (call): The library records nothing, and a call that stops is sent again by the caller, because "Outside developers import it to call our public REST API".
- t57 (call): Each epic goes out in its own minor v1 release, because many-more-much-smaller-steps#shared-rollback-fate.
- t58 (call): Structural moves land as their own commits, apart from behaviour, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t59 (call): No flag: the new call, kinds and transport are opt-in, because flag-your-changes#decide-what-needs-flag.
- t60 (call): The `ListOrders` rebuild ships unflagged as a known fix, because flag-your-changes#decide-what-needs-flag.
- t61 (call): CI blocks a change that `gorelease` reports as incompatible with the latest v1 release, because testing__contract#failing-contract-blocks-change; not `apidiff` alone: it ignores `go.mod`.
- t62 (call): A test module written as an importer, using today's exported API and recordings made with today's release, runs in CI against every change, because testing__contract#run-contracts-against-implementation.
- t63 (call): The library's expectations of the orders API are validated against the published OpenAPI 3 spec, because testing__contract#validate-against-artifact.
- t64 (call): Those CI checks are the failure signals each release must pass, because dont-fly-blind#no-failure-signals.
- t65 (call): The design's reasoning is kept once, in the file this session writes, because say-it-once#feature-reasoning-in-design-doc.

**Slicing**
- t66 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t67 (call): Epic A is cut into the paging call first, then the `ListOrders` rebuild, because thin-vertical-slice#one-slice-not-split.
- t68 (call): Epic B is cut by kind into not found, rate limited, invalid input and unauthorized, because thin-vertical-slice#one-slice-not-split.
- t69 (call): The exported compliance suite is its own epic D, because t28 wants it for transports callers write without the retrying one.

**About t26 (how I built the compatibility suite).** I picked t61 and t62 together:
- `gorelease` catches any change to the exported API's signatures.
- The importer module catches the behaviour your 300 importers rely on: the exact README strings, `ListOrders` results, and their recordings still replaying.

A list kept by hand would drift without anyone noticing.

**A rule held back.** failure-identity#message-for-the-fixer would put values, such as the order id, into error text. t22 keeps that text exact, so the values are available as data on the error instead.

## Architecture: questions

**t70.** Facts I can't read without the code:
- (a) What module path and package name does the library use?
- (b) What are the methods of the transport interface today, and what are the HTTP and recorded transports called?
- (c) What is the new method the retrying transport needs? What does it do, and who calls it?
- (d) Is `Client` documented as safe to use from several goroutines at once?
- (e) What is the lowest Go version the module supports?

**t71.** How does the recorded-response transport match a request to a recording?
- (a) By method and path only.
- (b) By the full URL, including the query.
- (c) By the body as well.

This decides whether the `ListOrders` rebuild (t36) keeps callers' existing recordings passing. If a cursor or page-size parameter is added to the request, an old recording can stop matching.

**t72.** The list endpoint:
- (a) Without a cursor, does it still return every order, or only the first page?
- (b) What are the names of the cursor and page-size parameters, and of the next-cursor field?
- (c) Does a walk see each order exactly once even when orders are created during the walk?

**t73.** "List calls" is plural. Does the library have list calls besides `ListOrders`? If it does, each one is another slice of Epic A.

**t74.** Can the caller choose the page size on the paging call?
- (a) No, the API's default applies.
- (b) An optional page size.

I would pick (a). A page size can be added later as a new method.

**t75.** What is the paging call named? Candidates:
- `ListPage`: short, and repeats nothing from `orders`. Misleading if other list calls exist (t73).
- `ListOrdersPage`: reads naturally next to `ListOrders`, but repeats the package name against domain-first-packaging#exports-extend-package-name.
- `Page`: shortest, but reads as the type rather than a call.
- `ListPaged`: says that it pages, but says less about what a call returns.

I would pick `ListPage`, citing domain-first-packaging#exports-extend-package-name, provided t73 says orders are the only list. Which do you want?

**t76.** What is the compliance suite's package named? Candidates:
- `transporttest`: names what it checks, after Go's `fstest`/`httptest` pattern. It may read as a set of fake transports.
- `orderstest`: the usual package-plus-test form, but it suggests general test helpers.
- `compliance`: says its purpose, but is generic and not a Go idiom.
- `transportcheck`: says it checks, but is an unfamiliar form.

I would pick `transporttest`, citing domain-first-packaging#name-for-domain. Which do you want?

**t77.** A `Retry-After` longer than the 30s cap:
- (a) Give up at once with the rate-limited error carrying that wait.
- (b) Wait 30s and try again.

I would pick (a), because retrying early is only rate-limited again. Which do you want?

**t78.** The caller's context ends during a wait. Which error comes back?
- (a) One that matches both `ErrRateLimited` and the context's error with `errors.Is`.
- (b) The context's error only.

I would pick (a). Which do you want?

**t79.** Does a 429 from the API guarantee that the request had no effect, so that resending a write is safe? If not, the transport retries only reads.

**t80.** Should the retrying transport accept an option that is called before each wait with the attempt number and the wait, so callers can see when they are being throttled? I would pick yes. Silent retries hide rate limiting from the caller (dont-fly-blind#no-failure-signals).

**t81.** Epic D's goal. My proposed sentence:
> As a developer who writes their own transport, I need to run the library's transport checks against it, so that I know it works with the library.

In one sentence, what is true after D ships that is not true today?

**t82.** Do you approve this happy path for Epic D?

```gherkin
Scenario: a caller's own transport passes the library's checks
  Given a transport T written by a caller against the transport interface
  When the caller runs the library's transport checks against T
  Then every check passes
```

My pick for D's unhappy path is a transport that turns a rate-limited response into a success, which fails the checks. Which unhappy path do you want?

## Turn 3 (owner)

t70:
- (a) The module path is `github.com/<our-org>/orders-go` and the package is `orders`.
- (b) The transport interface has one method, `Do(ctx, *http.Request) (*http.Response, error)`. The transports are `HTTPTransport` and `RecordedTransport`.
- (c) The new method is `Idempotent(*http.Request) bool`. The client calls it before sending, to tell the transport whether that request is safe to send again.
- (d) Yes, `Client` is documented as safe to use from several goroutines at once.
- (e) The lowest supported Go version is 1.21.

t71: (b). A recording matches by method plus the full URL, including the query. The body is not compared.

t72:
- (a) With no `cursor` and no `page_size`, the endpoint still returns every order. That is kept for old clients. Sending either parameter switches it to pages, with a default of 100.
- (b) The parameters are `cursor` and `page_size`, and the next cursor comes back in `next_cursor`. It is empty on the last page.
- (c) A walk never sees an order twice. An order created during the walk may or may not appear.

t73: No. Orders are the only list.

t74: (a). The API's default page size applies for now.

t75: Your call. Tell me what you pick and why.

t76: Your call. Tell me what you pick and why.

t77: (a). Give up at once, with the rate-limited error carrying that wait.

t78: (a). The error matches both `ErrRateLimited` and the context's error.

t79: Yes. A 429 is rejected before any processing, so sending a write again after it is safe.

t80: Yes, add that option.

t81: After D ships, a developer who wrote their own transport can prove it works with the library by running the library's own checks, instead of finding out from a broken production call.

t82: I approve the happy path, and your unhappy path too: a transport that turns a rate-limited response into a success fails the checks.

## Turn 4 (session)

Two of your answers conflict with earlier decisions, so I have two questions before drafting. First, the calls your answers settle. The two names you handed back (t75, t76) are settled by the naming rules, and the reason is in each call.

## Calls

- t83 (call): The paging call is `orders.Client.ListPage(ctx, cursor string) (orders.Page, error)`, because domain-first-packaging#exports-extend-package-name; not `ListOrdersPage`: repeats the package name.
- t84 (call): The compliance suite's package is `transporttest`, run as `transporttest.Run(t, factory)`, because domain-first-packaging#name-for-domain; not `orderstest`: suggests general test helpers.
- t85 (call): `transporttest`'s factory receives the suite's stand-in API as an `http.Handler` and returns a transport wired to it, because the session's pick: works for network and recorded transports.
- t86 (call): `orders.Page` holds `Orders` and `Next`, and `Next` is empty on the last page, because t72.
- t87 (call): Every paged request sends `page_size=100`, and `cursor` on every page after the first, because t72.
- t88 (call): Neither `ListPage` nor `ListOrders` removes duplicate orders, because t72 says a walk never sees an order twice.
- t89 (call): The client turns each API response into a kind in one place, whichever transport returned it, because failure-identity#translate-at-entry.
- t90 (call): Each response that produces a README string today keeps producing that string, because t22.
- t91 (call): The new transport is `orders.RetryTransport`, built by `orders.NewRetryTransport(next, opts...)`, because t70 names the others `HTTPTransport` and `RecordedTransport`.
- t92 (call): The options are `WithMaxRetries`, `WithMaxWait` and `WithRetryObserver(func(attempt int, wait time.Duration))`, because the session's pick: one option per setting.
- t93 (call): `RetryTransport` retries every rate-limited request, writes included, because t79.
- t94 (call): A `Retry-After` of exactly 30s is waited out, and 31s or more gives up at once, because t77.
- t95 (call): When the context ends during a wait, `RetryTransport` returns a rate-limited error that also matches the context's error, because t78.
- t96 (call): `RetryTransport` is safe to use from several goroutines at once, because t70 says `Client` is.
- t97 (call): The error that matches both rate limited and the context uses no API newer than Go 1.21, because t70.
- t98 (call): Epic C stays one slice, because thin-vertical-slice#one-slice-not-split.
- t99 (call): Epic D stays one slice, because thin-vertical-slice#one-slice-not-split.

## Questions

**t100.** The new method may no longer be needed. t79 says every 429 is safe to send again, and t46 says `RetryTransport` retries only 429s. So it never needs to ask whether a request is idempotent, and `Idempotent(*http.Request) bool` would have no caller. The options:
- (a) Leave the method out. Nothing changes on the transport interface, and every transport callers have written stays exactly as it is.
- (b) Add it anyway, on a new interface that embeds the old one (t44), ready for a future retry of other failures such as timeouts.

I would pick (a). (b) adds a contract that nothing uses yet, and the major version is the right time to add it. Which do you want?

**t101.** The `ListOrders` rebuild breaks callers' recorded tests. t71 says a recording matches the full URL, including the query. t72 says pages are only returned when `cursor` or `page_size` is sent. So a `ListOrders` built on paging (t23) sends `/orders?page_size=100`, which no existing recording of `/orders` matches. That breaks want 7. The options:
- (a) `RecordedTransport` gets a fallback. A request with `cursor` or `page_size` that has no recording of its own replays the recording of the same URL without those two parameters, and that response is read as the only page. Old recordings keep passing. The remaining risk is a caller's own fake transport that matches full URLs; it would see the new URL. The release notes say so.
- (b) `ListOrders` keeps sending today's unpaged request, and large accounts move to `ListPage`. This reverses t23, but no caller's test can break.

I would pick (a). It keeps your t23 answer and covers the transport callers' tests use. Which do you want?

**t102.** What is the transport interface's exported name? I've been calling it "the transport interface", but I need its real name for the design.

## Turn 4 (owner)

t100: (a), leave the method out. The transport interface stays exactly as it is until the major version next September.

t101: (a), add the fallback in `RecordedTransport`. Also say clearly in the release notes and changelog that the URL changed for anyone with their own full-URL fake.

t102: It's `orders.Transport`.

## Turn 5 (session)

No question is open now. Before the drafts, here is how your last three answers change what was already decided:

- **t100 cancels t44.** `orders.Transport` keeps only `Do` until v2, and no new interface is added.
- **t101 adds the `RecordedTransport` fallback to story A2.** Story A2 also carries the URL-change notice in the changelog and the release notes.
- **t102 names the interface.** It is `orders.Transport` from here on.

I couldn't run the workflow:feedback check that should come before showing stories, because this session has no tool for loading another skill, so I have no counts line for it. Below are the drafts. Nothing is written to a file yet.

---

## Epic A: List all orders of a large account
As an outside developer with a large account, I need to walk my orders one cursor page at a time, so that listing all my orders finishes.

**Out of scope:**
- A Go iterator over pages.
- Letting the caller choose the page size (t74).
- List calls for anything but orders (t73).
- Retrying a failed page.

### A1. Walk a large account's orders one page at a time (Slice 1, the walking skeleton)
```gherkin
Scenario: a large account lists every order
  Given account A with 250 orders on the orders API
  And the API returns at most 100 orders per page
  When the developer calls ListPage from an empty cursor, then with each Next, until Next is empty
  Then the developer has received 250 orders
  And each order is received once, in the order the API returned them

Scenario: a page that fails does not look like the end of the list
  Given account A with 250 orders on the orders API
  And the API answers the second page with a server failure
  When the developer calls ListPage from an empty cursor, then with each Next
  Then the second ListPage call returns an error
  And the developer has received 100 orders

Scenario: an account with no orders
  Given account B with no orders on the orders API
  When the developer calls ListPage with an empty cursor
  Then the page holds no orders
  And its Next is empty
```
- Every request `ListPage` sends carries `page_size=100`. Every request after the first also carries the cursor it was given.
- `ListPage`'s doc comment says that an empty cursor starts at the first page and an empty `Next` marks the last page.

Black-box: the large account lists every order; a page that fails.

Notes: This story adds the `gorelease` check to CI (t61).

### A2. Keep ListOrders working for large accounts until v2
```gherkin
Scenario: ListOrders returns every order of a large account
  Given account A with 250 orders on the orders API
  And the API returns at most 100 orders per page
  When the developer calls ListOrders
  Then the developer receives 250 orders
  And each order is received once, in the order the API returned them

Scenario: ListOrders returns nothing when a page fails
  Given account A with 250 orders on the orders API
  And the API answers the second page with a server failure
  When the developer calls ListOrders
  Then the call returns no orders
  And it returns an error

Scenario: a recording made before paging still replays
  Given a RecordedTransport holding a recording of GET /orders answering orders "O-1" and "O-2"
  When the developer calls ListOrders through it
  Then the developer receives orders "O-1" and "O-2"

Scenario: a paged recording wins over the unpaged one
  Given a RecordedTransport holding a recording of GET /orders?page_size=100 answering order "O-3" with an empty next_cursor
  And a recording of GET /orders answering orders "O-1" and "O-2"
  When the developer calls ListOrders through it
  Then the developer receives order "O-3"
```
- `ListOrders`'s doc comment has a `Deprecated: Use ListPage.` paragraph that says the method is removed in v2 in September 2027.
- The README's Deprecations section says `ListOrders` is removed in v2 in September 2027 and points to `ListPage`.
- The changelog entry and the release notes say that `ListOrders` now requests `/orders?page_size=100`. They also say that a caller's own transport that matches full URLs must match the new URL.

Black-box: none.

Constraints: The fallback applies only to requests that carry `cursor` or `page_size`, so every request today's release sends matches exactly as it does today.

Depends on: A1.

Notes: The two recording scenarios run in the importer module (t62), which this story creates.

---

## Epic B: Tell failures apart in code
As an outside developer, I need to check in code whether a call failed as not found, rate limited, or invalid input, so that my program can respond to each failure correctly.

**Out of scope:**
- Kinds for server failures or network errors.
- Any change to the text of an error.

### B1. Tell a missing order apart in code (Slice 1, the walking skeleton)
```gherkin
Scenario: a missing order is told apart in code
  Given no order "O-404" on the orders API
  When the developer fetches order "O-404"
  Then the error matches ErrNotFound
  And the error's text is "orders: order not found"

Scenario: a server failure is not reported as a missing order
  Given the API answers order "O-500" with a server failure
  When the developer fetches order "O-500"
  Then the error does not match ErrNotFound
  And the error's text is the one today's release gives for that response
```
- The README's Errors section shows `errors.Is(err, orders.ErrNotFound)`.

Black-box: the missing order; the server failure.

### B2. Know I'm rate limited and how long to wait
```gherkin
Scenario Outline: a rate-limited call carries the wait the API asked for
  Given the API answers order "O-7" as rate limited with Retry-After <header>
  When the developer fetches order "O-7"
  Then the error matches ErrRateLimited
  And errors.As gives a RateLimitError whose RetryAfter is <wait>
  And the error's text is "orders: rate limit exceeded"

  Examples:
    | header | wait |
    | "12"   | 12s  |
    | "0"    | 0s   |
    | absent | 0s   |
```
Black-box: none.

Depends on: B1.

### B3. See every field that made a request invalid
```gherkin
Scenario: several wrong fields are all reported
  Given the API refuses order request R as invalid input, with field "customer_id" "is required" and field "quantity" "must be at least 1"
  When the developer sends R
  Then the error matches ErrInvalidInput
  And errors.As gives an InvalidInputError whose Fields are "customer_id" "is required", then "quantity" "must be at least 1"
  And the error's text is "orders: invalid input"

Scenario: an invalid-input answer that names no field
  Given the API refuses order request R as invalid input with no fields listed
  When the developer sends R
  Then the error matches ErrInvalidInput
  And its Fields are empty
```
Black-box: none.

Depends on: B2. B2, B3 and B4 all change the single place where responses become kinds (t89).

### B4. Tell an unauthorized call apart in code
```gherkin
Scenario: refused credentials are told apart in code
  Given the API refuses the developer's credentials
  When the developer fetches order "O-1"
  Then the error matches ErrUnauthorized
  And the error's text is "orders: unauthorized"
```
Black-box: none.

Depends on: B3.

---

## Epic C: Get through rate limiting without a retry loop of my own
As an outside developer, I need a transport that retries with backoff when the API rate-limits me, so that my calls get through without my own retry loop.

**Out of scope:**
- Retrying server failures, timeouts or network errors.
- Any change to `orders.Transport` (t100).

### C1. Get through rate limiting without writing my own retry loop
```gherkin
Scenario: a rate-limited call gets through
  Given the API answers the first two requests for order "O-7" as rate limited with Retry-After "2"
  And then answers with order "O-7"
  When the developer fetches order "O-7" through a RetryTransport
  Then the developer receives order "O-7"
  And the API has received 3 requests

Scenario Outline: rate limiting that outlasts every retry
  Given the API answers every request for order "O-7" as rate limited with Retry-After "1"
  When the developer fetches order "O-7" through a RetryTransport built with <setting>
  Then the error matches ErrRateLimited
  And the API has received <requests> requests

  Examples:
    | setting           | requests |
    | no options        | 4        |
    | WithMaxRetries(1) | 2        |

Scenario: a wait at the cap is waited out
  Given the API answers order "O-7" once as rate limited with Retry-After "30"
  And then answers with order "O-7"
  When the developer fetches order "O-7" through a RetryTransport
  Then the developer receives order "O-7"
  And the transport waited 30s

Scenario: a wait over the cap gives up at once
  Given the API answers order "O-7" as rate limited with Retry-After "31"
  When the developer fetches order "O-7" through a RetryTransport
  Then the error's RetryAfter is 31s
  And the API has received 1 request

Scenario: no Retry-After doubles the wait
  Given the API answers every request for order "O-7" as rate limited with no Retry-After
  When the developer fetches order "O-7" through a RetryTransport
  Then the transport waited 1s, then 2s, then 4s
  And the error matches ErrRateLimited

Scenario: the caller's deadline ends a wait
  Given the API answers order "O-7" as rate limited with Retry-After "20"
  And the developer's context ends after 5s
  When the developer fetches order "O-7" through a RetryTransport
  Then the error matches ErrRateLimited
  And the error matches context.DeadlineExceeded
  And the API has received 1 request

Scenario: the observer sees each wait
  Given the API answers the first two requests for order "O-7" as rate limited with Retry-After "2"
  And then answers with order "O-7"
  When the developer fetches order "O-7" through a RetryTransport built WithRetryObserver
  Then the observer was called with attempt 1 and wait 2s
  And then with attempt 2 and wait 2s

Scenario: a rate-limited write is sent again unchanged
  Given the API answers a request creating order "O-9" once as rate limited with Retry-After "1"
  When the developer creates order "O-9" through a RetryTransport
  Then order "O-9" is created
  And the API has received 2 requests with the same body

Scenario: other failures are not retried
  Given no order "O-404" on the orders API
  When the developer fetches order "O-404" through a RetryTransport
  Then the error matches ErrNotFound
  And the API has received 1 request
```
- The README's RetryTransport section states the defaults: 3 retries and a 30s maximum wait.
- The doc comment of `RetryTransport` says it is safe for concurrent use.

Black-box: a rate-limited call gets through; rate limiting that outlasts every retry, the "no options" row.

Constraints: A `RetryTransport` keeps nothing between calls except its settings, so two calls at once never share a wait.

Depends on: B2, D1.

Notes: The request body is sent again through the request's `GetBody`.

---

## Epic D: Check my own transport against the library
As a developer who writes their own transport, I need to run the library's transport checks against it, so that I know it works with the library.

**Out of scope:** checks for anything beyond `Do`.

### D1. Prove my own transport works with the library (one slice)
```gherkin
Scenario: a caller's own transport passes the library's checks
  Given a transport T written by a caller against orders.Transport
  When the caller runs transporttest.Run against T
  Then every check passes

Scenario: a transport that hides rate limiting fails the checks
  Given a transport T2 that answers a rate-limited response as a success
  When the caller runs transporttest.Run against T2
  Then the checks fail
  And the failure names the rate-limited answer

Scenario Outline: the library's own transports pass
  When transporttest.Run is run against <transport>
  Then every check passes

  Examples:
    | transport         |
    | HTTPTransport     |
    | RecordedTransport |
```
- The package doc of `transporttest` lists each check:
  - A success comes back with its status, headers and body unchanged.
  - Not found comes back as not found.
  - Rate limited comes back as rate limited, with its `Retry-After`.
  - The request reaches the API with its method, full URL and body unchanged.
  - An already-ended context gives an error that matches the context's error.
- The README has a section on checking your own transport.

Black-box: the caller's own transport passes; the transport that hides rate limiting fails.

Constraints: The checks call only `Do`, so every transport written against today's `orders.Transport` can run them.

Notes: The rate-limited check's stand-in API sends a `Retry-After` of "31", so `RetryTransport` gives up at once (t94) and the suite needs no clock.

---

## Order and dependencies
- **Serial chains:** A1 → A2, and B1 → B2 → B3 → B4.
- **Independent:** D1 depends on nothing.
- **C1** waits for B2 and D1.
- **In parallel:** A, B and D can run side by side. A1 calls the shared response handling that B1 changes, but A1 does not change it.

---

**t103.** Do you approve these drafts? C1 has nine scenarios, which is above the "about five" sign that a story may be too big. All nine show one rule, when and how a rate-limited call is sent again, so I kept it as one story at about 450 changed lines. Tell me whether you want it cut.

**t104.** What should the markdown file be called? It will hold the design, with every decision and who made it, plus these stories.

## Turn 5 (owner)

t103: Approved. Keep C1 as one story, since all nine scenarios cover the same retry rule.
t104: Your call. Tell me what you pick and why. Keep everything in that one markdown file.
DONE

## Turn 6 (session)

The design and all nine stories are in one file, `orders-go-improvements.md`, in the working directory.

t105 (call): The file is named `orders-go-improvements.md`, because the session's pick, owner deferred: it names the module and the work.

**What's in the file:**
- **Shared section:** the checks every epic must pass, plus the verification and architecture decisions common to all four epics.
- **Four epics,** each with its goal sentence, out-of-scope lines, verification and architecture:
  - A: paging.
  - B: error kinds.
  - C: the retrying transport.
  - D: the exported `transporttest` checks.
- **Nine stories,** in the approved drafts, each naming the others by title.
- **Dependencies:** A, B and D can run in parallel. The later Epic B stories run one after another, and C waits for the rate-limited error story and for D.

Every design decision is in a table row that gives its source. The source is either a strategy step such as `grow-dont-break#add-new-alongside-old` or your answer by thread number, such as t23 or t101. Choices you handed back are marked "owner deferred", and the picks I made as builder's choices are marked "the session's pick".

**Changes from earlier decisions:**
- **No new method on `orders.Transport`.** Your t100 answer replaced t44: the interface keeps only `Do` until v2, so transports callers wrote keep compiling.
- **Old recordings keep working.** Rebuilding `ListOrders` on paging would have broken callers' recordings of `GET /orders`. The `RecordedTransport` fallback from t101 keeps them working, and the changelog and release notes tell anyone with their own full-URL fake about the new URL.

Two things I couldn't do:
- **No feedback counts.** The workflow:feedback check that should run before showing stories wasn't available in this session, so there is no counts line for it.
- **Nothing filed in beads.** I only wrote the file you asked for.

## Turn 6 (owner)

DONE

