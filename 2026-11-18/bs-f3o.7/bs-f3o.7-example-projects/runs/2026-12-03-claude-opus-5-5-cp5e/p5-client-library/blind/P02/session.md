# Session P02

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory is empty (no `go.mod` or source), so I can't check the code. I've read the skill's session guide and the strategy index. Before any design, I need the goals pinned down. Your list holds three features you asked for: listing, errors, and the third transport. Each gets its own epic and its own story sentence, all in the one file. Please answer each thread as "t<n>: …".

**t1. Listing goal.** My draft:
> As a developer whose account holds many orders, I need to fetch my orders page by page, so that I can get all of them without the call timing out.

In this draft, items 1 and 2 are the capability and the outcome. I treat item 3 (retiring `ListOrders(ctx)` one day) as a check on this feature, such as a deprecation notice that points to the new way, and not as a separate feature. Is this the right sentence? If not, what is the one reason callers want this?

**t2. Errors goal.** My draft:
> As a developer calling the orders API, I need errors my code can check by kind, so that my program handles not-found, rate-limited and invalid input differently without matching strings.

The open part is item 5, seeing which fields were wrong. I'd treat the list of wrong fields as part of the invalid-input kind, so it's a check on this feature. The alternative is a second feature, if callers would want the field details even without kinds they can check. Which is it?

**t3. Transport goal.** I don't know what the third transport is, or what it lets callers do that the HTTP and recorded ones don't. What is it, who asked for it, and why? My placeholder sentence:
> As a developer who \<needs X\>, I need a \<third\> transport, so that \<reason\>.

**t4. Item 6, trust.** I read "keep trusting it" as a check on all three features: no existing caller's code, string matching, custom transport or recorded-response test breaks without a major version. I don't read it as a feature of its own. Is that what you mean, or does trust mean something more, such as a changelog, a deprecation schedule or a support window?

**t5. Exit test, listing:** in one sentence, what is true after the listing work ships that isn't true today?

**t6. Exit test, errors:** in one sentence, what is true after the errors work ships that isn't true today?

**t7. Exit test, transport:** in one sentence, what is true after the transport work ships that isn't true today?

**t8. The code.** Is the library's source available for me to read, and if so, where? Several later answers depend on facts the code holds: the transport interface's methods, how errors are built today, and how the recorded-response transport matches requests. Without the source, I'll record those as assumptions.

## Turn 1 (owner)

t1: Yes, that's the sentence. Pagination is the most wanted change because large accounts are failing today. Retiring ListOrders is a check on it: deprecate now with a pointer to the new way, and remove it no earlier than the major version next September.

t2: The field list is part of the invalid-input kind, so it's a check on the errors feature, not a second feature.

t3: Callers asked for a transport that retries with backoff when it is rate limited. Sentence: "As a developer whose calls get rate limited, I need a transport that retries with backoff, so that my calls succeed without me writing retry logic."

t4: It means no breaks without a major version, and also more than that. We have about 300 importers we can only reach through release notes and the changelog, so every deprecation and change must be announced there. The error strings listed in the README must keep working until the major version. ListOrders stays until next September.

t5: An account of any size can list all its orders page by page without timing out, and ListOrders is marked deprecated with a pointer to the new way.

t6: Callers can check not-found, rate-limited and invalid-input errors in code, see every wrong field on invalid input, and still match on the README error strings.

t7: Callers can use a retry-with-backoff transport, and their existing custom transports and recorded-response tests still compile and pass unchanged.

t8: The source isn't available to you in this session, so record the interface, error construction and recorded-transport matching as assumptions.

## Turn 2 (session)

The goals are settled, so I'm on phase 2, verification. There's no code to read, so per t8 I've recorded these assumptions:

- **A1.** The transport interface is `Transport`, with one method that sends a request and returns a response.
- **A2.** `ListOrders(ctx)` is the only list method today.
- **A3.** The API pages with a `cursor` request parameter. Each response carries a next cursor, which is empty on the last page.
- **A4.** An API error response carries a code, a message and, for invalid input, a list of fields, each with a message. The library currently passes the message on as a plain string.
- **A5.** The recorded-response transport replays responses from files saved by the current release, matching each one by method and path.
- **A6.** The README lists "order not found" as the error string for not-found.

**Calls (correct any by its number):**

- t9 (call): Black-box tests call the library's exported Go API from an external test package, because testing__black-box-integration#enter-through-public-interface.
- t10 (call): The orders REST API is stood in for by a local HTTP server in those tests, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): The black-box tests are written in Go, because "We publish a Go client library".
- t12 (call): Unit tests run in Go under `go test`, because "We publish a Go client library".
- t13 (call): Mapping API error bodies to kinds, parsing the wrong-field list, and following cursors are proven in unit tests, because testing#push-tests-down.
- t14 (call): The HTTP, recorded and retry transports all pass one shared transport compliance suite, because compliance-test-suites#two-implementations-one-contract.
- t15 (call): A test that the README error strings come back unchanged blocks a release when it fails, because testing__contract#failing-contract-blocks-change.
- t16 (call): A custom transport written against today's interface compiles unchanged, checked as a provider-side contract test, because testing__contract#run-contracts-against-implementation.
- t17 (call): Recordings made by the current release replay unchanged under the new one, checked as a provider-side contract test, because testing__contract#run-contracts-against-implementation.
- t18 (call): Backoff delays are tested as a computation over the attempt number and the API's answer, because time-in-tests#how-tests-get-times.
- t19 (call): The retry sequence is tested on a clock the test controls, passed in when the retry transport is built, because time-in-tests#controlled-clock-as-collaborator.
- t20 (call): The listing's unhappy path is a later page failing, because testing__black-box-integration#one-happy-one-unhappy.
  - Ranking: wrong result, a partial list read as complete. This ranks above degraded experience (a slow listing).

**Questions:**

**t21.** Do the same team and the same deploy pipeline build and ship the orders REST API and this library? If not, consumer-side contract tests cover the endpoints and fields the library uses. My pick: separate pipelines, so contract tests are needed.

**t22.** Does the API publish a spec, such as OpenAPI, that those contract tests can be checked against? My pick: yes, if one exists.

**t23.** When a developer gets a page's next cursor, what does the developer do with it next? My pick: they pass it back for the next page, sometimes from a later process, so it's an opaque string they can store.

**t24.** When a developer gets a rate-limited error, what does the developer do with it next? My pick: they wait and try again, so the error carries the wait the API asked for (Retry-After), when the API sends one.

**t25.** When a developer gets a wrong field on an invalid-input error, what does the developer do with it next? My pick: they show its message beside their own form field, so each entry carries the field's name as the API spells it and the API's message.

**t26.** When a developer gets a not-found error, what does the developer do with it next? My pick: they treat the order as absent, so the kind is all they need.

**t27.** Which is the unhappy path for the errors feature? These are the top two, and both are wrong results:
  - (a) A README string changes, so an existing importer's string match silently misses. This hits today's ~300 importers, who can't be reached except through release notes.
  - (b) An API error the library has no kind for gets reported as one of the three kinds.

  My pick: (a).

**t28.** Which failures does the retry transport retry?
  - (a) Only 429 rate limited, which the API never acted on, so it is safe for every method.
  - (b) 429 and 503.
  - (c) 429, 5xx and network errors. This can duplicate an order create.

  My pick: (a).

**t29.** How many times does it retry before it gives up and returns the rate-limited error? Can the caller change that number? My pick: 3 retries by default, settable by the caller.

**t30.** How long does it wait between attempts? My pick: the API's Retry-After when it is sent. Otherwise, exponential backoff with jitter from 1s, capped at 30s.

**t31.** Do you approve this listing pair?
```gherkin
Background:
  Given account A with 250 orders
  And the orders API serves 100 orders per page

Scenario: a large account lists all its orders page by page
  When the developer lists all of A's orders page by page
  Then the developer has received 250 orders
  And each of A's orders was received once

Scenario: a later page failing ends the listing with an error
  Given the orders API answers A's second page with a server error
  When the developer lists all of A's orders page by page
  Then the listing ends with an error
  And the developer has received 100 orders
```

**t32.** Do you approve this happy path for errors? The unhappy path waits on t27.
```gherkin
Scenario: a missing order is told apart in code
  Given no order "ord_404" exists
  When the developer gets order "ord_404"
  Then the error is of the not-found kind
  And the error's message is "order not found"
```

**t33.** Do you approve this transport happy path? It assumes t28's pick, (a). The unhappy path waits on t28 to t30.
```gherkin
Scenario: a rate-limited call succeeds on retry
  Given the developer's client uses the retry transport
  And the orders API answers the first request for order "ord_1" with rate limited
  When the developer gets order "ord_1"
  Then the developer receives order "ord_1"
  And the orders API received 2 requests for "ord_1"
```

## Turn 2 (owner)

Calls t9–t20: no corrections.

t21: Separate. Another team builds the API on its own pipeline, so we need the consumer-side contract tests.
t22: Yes, the API publishes an OpenAPI spec. Check the contract tests against it.
t23: Agreed. It's an opaque string they can store and pass back later, sometimes from another process.
t24: Agreed. They wait and retry, so the error carries Retry-After when the API sends one.
t25: Agreed. Each entry has the field name as the API spells it, plus the API's message.
t26: Agreed. The kind is all they need.
t27: (a). Our ~300 importers match on the README strings, and we can only reach them through release notes.
t28: (a), only 429. Callers asked for retries on rate limits, and we must not risk a duplicate order create.
t29: Agreed. 3 retries by default, and the caller can change the number.
t30: Agreed. Use Retry-After when it's sent; otherwise exponential backoff with jitter starting at 1s, capped at 30s.
t31: Approved.
t32: Approved.
t33: Approved.

## Turn 3 (session)

Phase 3, architecture. A few more assumptions, since there's no code:

- **A7.** The root package is `orders` and the client type is `orders.Client`.
- **A8.** The HTTP and recorded transports live in that package and are safe for concurrent use.
- **A9.** The README lists these error strings: "order not found", "rate limit exceeded" and "invalid input".
- **A10.** The API answers a cursor it no longer accepts with invalid input on the field `cursor`.

**Calls (correct any by its number):**

- t34 (call): No new package is added, because guidance/whole/domain-first-packaging.md, SKIP WHEN.
- t35 (call): Not-found, rate-limited and invalid-input each get an identity, because failure-identity#give-failure-identity.
- t36 (call): Callers compare identities with `errors.Is` and read the wait and the wrong fields as data with `errors.As`, because failure-identity#compare-identity-not-text.
- t37 (call): The client turns each API error response into its identity where it reads the response, the same for every transport, because failure-identity#translate-at-entry.
- t38 (call): An invalid request is one failure that lists every wrong field, because failure-identity#split-by-what-caller-acts-on.
- t39 (call): An API error of none of the three kinds gets no identity and keeps today's message, because failure-identity#give-failure-identity.
- t40 (call): Each error's message stays exactly today's README string, because t4.
- t41 (call): The README tells callers to use `errors.Is` and `errors.As`, and marks string matching as deprecated until the major version, because grow-dont-break#deprecate-external-contracts.
- t42 (call): `ListOrders(ctx)` keeps sending exactly the request it sends today, because t7.
- t43 (call): The new transport method goes on a new interface that embeds the unchanged `Transport`, because grow-dont-break#add-new-alongside-old.
- t44 (call): Every deprecation and change is announced in the release notes and the changelog, because t4.
- t45 (call): Turning an error body into its kind, working out a backoff delay, and reading a page's next cursor are pure functions, kept apart from sending and waiting, because compute-or-coordinate#logic-apart-from-collaborators.
- t46 (call): The retry transport receives the transport it wraps, a clock and a random source already set up, because testing__unit#collaborators-received-set-up.
- t47 (call): The recorded-response transport owns the recording format, because boundary-communication#single-owner.
- t48 (call): No shared base is extracted from the three transports, because earned-abstraction#evaluate-at-three.
- t49 (call): The retry transport wraps any transport the caller passes it, because earned-abstraction#extract-shared-part; not a retrying HTTP transport: recorded tests couldn't retry.
- t50 (call): The library keeps nothing between calls, and a stopped listing resumes from the cursor the caller stored, because t23.
- t51 (call): No retry repeats a request the API acted on, because t28.
- t52 (call): The retry wait is measured on a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t53 (call): A Retry-After sent as a date is converted to UTC where it is read, because utc-computation#convert-to-utc-on-entry.
- t54 (call): Retry-After is used as sent, and the 30s cap applies only to backoff, because t30.
- t55 (call): Each epic ships in its own minor release, because many-more-much-smaller-steps#shared-rollback-fate.
- t56 (call): No feature flag is used, because flag-your-changes#decide-what-needs-flag.
- t57 (call): CI runs `gorelease` against the last release and fails on any incompatible API change, because dont-fly-blind#no-failure-signals.
- t58 (call): The backoff base, cap and jitter stay unexported, because intentionally-public#default-unexported.
- t59 (call): Black-box tests reach the test clock through `export_test.go`, because intentionally-public#unexported-need-is-signal.
- t60 (call): The page call is `Client.ListOrdersPage(ctx, cursor)` and it returns `orders.Page`, because domain-first-packaging#exports-extend-package-name.
- t61 (call): Not-found is `orders.ErrNotFound`, because domain-first-packaging#exports-extend-package-name.
- t62 (call): Rate-limited is `orders.ErrRateLimited`, with the type `*orders.RateLimitedError` carrying `RetryAfter`, because domain-first-packaging#exports-extend-package-name.
- t63 (call): Invalid input is `orders.ErrInvalidInput`, with the type `*orders.InvalidInputError` whose `Fields` holds `orders.FieldError{Field, Message}`, because domain-first-packaging#exports-extend-package-name.
- t64 (call): The retry transport is built with `orders.NewRetryTransport(inner, opts...)`, and `orders.WithMaxRetries(n)` changes the retry count, because domain-first-packaging#exports-extend-package-name.
- t65 (call): Each wait is a random time between half and all of 1s·2^(n−1), capped at 30s, because the session's pick: jitter without dropping below half.
- t66 (call): Each story adds the consumer contract expectations for the API fields it reads, checked against the OpenAPI spec, because testing__contract#validate-against-artifact.
- t67 (call): Feature reasoning is kept once, in this design document, because say-it-once#feature-reasoning-in-design-doc.
- t68 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t69 (call): The errors epic is cut into one vertical slice per kind, because thin-vertical-slice#one-slice-not-split.
- t70 (call): The transport epic stays one slice, because thin-vertical-slice#one-slice-not-split.

**Questions:**

**t71.** Besides `ListOrdersPage`, should there be one call that walks every page for the caller, such as `Client.AllOrders(ctx)` returning a scanner-style iterator that works on any Go version? My pick: yes. It's the shortest move away from `ListOrders`, and the deprecation note can point to it. A yes cuts listing into two slices, with the page call first.

**t72.** Can a caller choose the page size? My pick: no. The API's default is used, and a size can be added later without breaking anyone.

**t73.** How is `ListOrders` marked deprecated?
  - (a) A standard `// Deprecated:` doc paragraph. gopls and staticcheck then flag every call, and that can fail some importers' CI.
  - (b) A prose note in the doc comment and the changelog only.

  My pick: (a), announced in the changelog, because that's how Go tooling tells callers.

**t74.** What does the new transport method do? My guess: it tells the retry transport whether a request's body can be sent again.

**t75.** What happens when the retry transport wraps a caller's custom transport that lacks that method? This assumes t74's guess.
  - (a) It refuses at construction with an error.
  - (b) It retries only requests with no body.
  - (c) It never retries.

  My pick: (b).

**t76.** What happens when the wait would run past the caller's context deadline?
  - (a) It returns the rate-limited error at once.
  - (b) It waits until the deadline and returns the context error.

  My pick: (a).

**t77.** In what order do the error kinds ship? My pick: not-found first (its happy path, t32, is approved), then rate-limited (the retry transport returns it), then invalid input.

**t78.** Does any of this change anything in the orders API? My pick: no. Listing only reads, and the retry transport resends only requests the API refused with 429.

**t79.** Does anything mark an order the library reads as handled in the API? My pick: nothing. The library only passes orders on to the caller.

**t80.** What should the output file be called? My pick: `orders-client-design-and-stories.md` in the working directory.

**t81.** Do you approve these two unhappy paths? They are drawn from t27 to t30.
```gherkin
Scenario: an invalid request keeps its README message
  When the developer creates an order with quantity 0 and no customer
  Then the error is of the invalid-input kind
  And the error's message is "invalid input"

Scenario: retries run out on a rate-limited call
  Given the developer's client uses the retry transport
  And the orders API answers every request for order "ord_1" with rate limited
  When the developer gets order "ord_1"
  Then the error is of the rate-limited kind
  And the orders API received 4 requests for "ord_1"
```

## Turn 3 (owner)

t71: Yes, add `Client.AllOrders(ctx)` and point the deprecation note at it.

t72: No, use the API's default page size for now.

t73: (a), announced in the changelog and release notes, since that's how we reach our ~300 importers.

t74: Callers want a transport that retries with backoff on rate limits. What the extra interface method does is your call; tell me what you pick and why.

t75: (b).

t76: (a).

t77: Agreed: not-found, then rate-limited, then invalid input. Pagination is still the most wanted change overall, since large accounts are failing today.

t78: No, nothing changes in the orders API.

t79: Nothing. The library only passes orders on to the caller.

t80: Yes, one markdown file: `orders-client-design-and-stories.md` in the working directory.

t81: Approved, both.

## Turn 4 (session)

Before I draft, I'm making the t74 pick you handed back and stating the listing cut. One output still hasn't had its "what next" question, so I'm asking it now.

- t82 (call): The new method goes on `orders.ResendTransport`, which embeds `Transport` and adds `Resend(ctx, req)` to send again a request the transport has already sent, because the session's pick, owner deferred: only the sending transport can rebuild a body.
  - Why: a request body may be a stream that the first send used up. Only the transport that built the outgoing request knows how to build it again.
  - With t75 (b), the retry transport retries any request through a `ResendTransport`. Through a plain `Transport`, it retries only requests with no body.
  - For your own transports: the HTTP transport resends from the buffered body. The recorded transport serves the next recording for the same request, so a recording of a 429 followed by a 200 replays in order.
- t83 (call): Listing is cut into two vertical slices, `ListOrdersPage` first and then `AllOrders` together with deprecating `ListOrders`, because thin-vertical-slice#one-slice-not-split.

**t84.** When a developer gets an order from a page or from `AllOrders`, what does the developer do with it next? My pick: the same as with an order from `ListOrders` today, so both return the same `Order` type with the same fields.

## Turn 4 (owner)

t84: Yes, same as today: they process or display it in their own system, so it must be the same `Order` type with the same fields as `ListOrders` returns, letting callers switch without changing their handling code.

## Turn 5 (session)

I've written the design and stories to `orders-client-design-and-stories.md` in the working directory. It's a draft for you to check before anyone builds from it.

**What's in it**
- **Shared section:** what trust means here (from t4), the verification and architecture decisions that apply to all three epics, the dependency order, and assumptions A1–A10, which stand in for the code I couldn't read.
- **Epic L, listing (2 stories):**
  - L1: `ListOrdersPage` with a cursor the caller can store. This is the walking skeleton.
  - L2: `AllOrders`, plus the `// Deprecated:` note on `ListOrders` pointing to it, announced in the changelog and release notes.
- **Epic E, errors (3 stories, one per kind, in your t77 order):** E1 not-found, E2 rate-limited with `RetryAfter`, E3 invalid input with every wrong field. Every message stays exactly the README string.
- **Epic T, transport (1 story):** T1, the retry transport. It retries only 429, 3 times by default, and returns the rate-limited error at once rather than wait past your deadline. Existing custom transports and recordings still compile and pass unchanged.
- **Who decided:** every design choice is in a table that cites either the strategy step or your thread number.

**Things to check**
- **t82, the method you handed back:** I picked `Resend(ctx, req)`, on a new `orders.ResendTransport` that embeds the unchanged `Transport`. The reason: only the transport that sent a request can rebuild its body.
- **Error strings tested word for word:** the README strings are checked exactly. This goes against the strategy that says to test facts, never wording. I recorded it as your decision, with your reason from t27.
- **`ListOrders` keeps today's request:** it still sends the single request it sends now, without paging. A paging version would break your callers' existing recordings, which t7 rules out. So large accounts still time out on `ListOrders`; the fix for them is moving to the new calls.
- **T1 is one scenario over the five-scenario guideline.** I kept it as one story because every scenario shows the one rule of when a rate-limited request is sent again.
- **Assumptions A1–A10:** please check them against the real code, especially A5 (how recordings are matched) and A9 (the exact README strings). Every story that depends on one names it.

**Dependencies:** listing and errors can run in parallel. The three error stories run one after another, because each changes the same error-handling code. T1 waits for E2, since it returns the rate-limited error when retries run out.

I couldn't run the workflow:feedback check the skill asks for before showing stories, because I have no tool to load another skill here. So there is no feedback counts line.

Reply with a thread number or a story ID to change anything, and I'll update the file.

## Turn 5 (owner)

DONE

