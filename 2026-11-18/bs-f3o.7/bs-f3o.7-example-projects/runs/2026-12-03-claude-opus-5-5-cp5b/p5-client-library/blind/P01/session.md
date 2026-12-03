# Session P01

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I can't see any library source in the working directory with the tools I have, so I haven't read the code yet. Several questions below would be answered by the code (the transport interface, how errors are built today, which list calls exist). Thread t1 asks where the code is.

Your seven wants give the actor more than one reason, so they read as three features: listing large accounts, errors callers can check, and the third transport. Wants 3 and 6 constrain all three features. I'll handle them in the architecture phase, not as features of their own.

**t1.** Where is the library's source? A repo path or the module path would work. Once I have it, I'll read the transport interface, the error construction, `ListOrders` and the other list calls before asking you anything else.

**t2.** Should this be three features in one file, or one feature now and the others in later sessions? I'd pick three features in one file. Each gets its own story sentence and stories, and they share one design section, because the compatibility promise (want 6) covers all of them.

**t3.** Here's my proposed sentence for the listing feature. Please rework it or approve it:
> As a developer whose program imports the orders client, I need to read a large account's orders a page at a time, so that my program gets all of them without timing out.

**t4.** Here's my proposed sentence for the errors feature. Please rework it or approve it:
> As a developer whose program imports the orders client, I need errors my code can check by kind, so that my program handles not found, rate limiting and invalid input each in its own way.

The per-field detail for invalid input (want 5) would be a check on this feature, not a feature of its own. Do you agree, or do callers want the field detail for a different reason, such as showing it to their own users?

**t5.** What does the third transport let callers do that they can't do today, and why do they want it? I need the one reason to write that feature's sentence. Also, what is the extra method on the interface?

**t6.** Here are the out-of-scope lines I'd propose. Which would you strike, and what would you add?
- No change to the REST API itself. The library only uses the cursor pagination the API already offers.
- No resources other than orders.
- No automatic retry when the API rate-limits a call. Callers only get an error they can recognise.

**t7.** Exit test: in one sentence, what is true after this ships that is not true today?

## Turn 1 (owner)

t1: The source isn't available in this session. Work from the description in the first prompt and these answers, and note in the file where reading the code would confirm a choice.

t2: Approved: three features in one markdown file with one shared design section.

t3: Approved. Pagination is the most wanted change, because large accounts are failing today, so list it first.

t4: Approved. Field detail is a check on this feature. Callers want it so they can tell their own users which fields to fix, and that still fits the sentence. One constraint: the error strings we have shipped are listed in the README and callers match on them, so those strings must stay the same.

t5: The third transport retries with backoff when the API rate-limits a call. With it, callers can stop writing their own retry loops around rate-limit errors. The extra method on the interface is a technical choice, so that's your call; tell me what you pick and why.

t6: Strike the "no automatic retry" line, because the third transport does exactly that. Keep the line saying the HTTP transport does not retry by default. Keep the other two lines. Add these:
- ListOrders is not removed before the major version planned for next September.
- About 300 known importers can only be reached through release notes and the changelog, so every change is announced there.

t7: After this ships, large accounts can list all their orders a page at a time without timing out, callers can check errors by kind in code, and a retry-with-backoff transport exists, while every caller's existing code, string matches and recorded-response tests still work unchanged.

## Turn 2 (session)

The Goal is settled. The work builds code, so the architecture phase runs after this one. This message covers phase 2, verification. It has calls you can correct by number, then the questions.

**Calls**

- t8 (call): The tests that drive the entry point are written in Go, because "We publish a Go client library".
- t9 (call): The entry point is the library's exported API, called from an external test package the way an importer calls it, because testing__black-box-integration#enter-through-public-interface.
- t10 (call): A local HTTP server stands in for the orders REST API, and everything in the module runs for real, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): The tests observe what each call returns to the program (orders, cursors, errors), because testing__black-box-integration#enter-through-public-interface.
- t12 (call): The retry tests also observe how many requests the stand-in API received, because t5.
- t13 (call): Each of the three features is its own boundary, with one happy and one unhappy black-box scenario, because testing#budget-each-layer.
- t14 (call): Cursor handling, error classification, per-field error parsing and the backoff delay are proven in unit tests, not through the entry point, because testing#push-tests-down.
- t15 (call): Unit tests are written in Go, because "Go client library".
- t16 (call): Unit tests run on the standard `testing` package under `go test`, because the session's pick: the module's own toolchain.
- t17 (call): The HTTP, recorded-response and retrying transports pass one shared suite, written beside the transport interface and taking a factory, because compliance-test-suites#shared-test-function.
- t18 (call): The backoff delay is computed from the attempt number passed in and tested with no clock, because time-in-tests#how-tests-get-times.
- t19 (call): The black-box retry scenarios run on a clock the test controls, because time-in-tests#how-tests-get-times.
- t20 (call): That clock is passed in where the retrying transport is built, never set through a test setting, because time-in-tests#controlled-clock-as-collaborator.
- t21 (call): The listing unhappy path is a page that fails mid-listing, which reaches the program as an error and never as a silent end of the list, because testing__black-box-integration#one-happy-one-unhappy; not a skipped order: happy path covers it.
- t22 (call): Every change checks the exported API against the last released version for incompatible changes, because t7.
- t23 (call): Recordings made by the last released version stay in the module's tests and replay unchanged through the recorded-response transport, because t7.
- t24 (call): Every error string the README lists is checked word for word, because t4.

**Questions**

**t25.** Please approve or rework the listing happy path:
```gherkin
Given account A has 250 orders
And the orders API returns at most 100 orders per page
When the program lists A's orders a page at a time to the last page
Then it has received 250 orders
And it received each of A's orders once
```

**t26.** Please approve or rework the errors happy path:
```gherkin
Given order "o-404" does not exist
When the program gets order "o-404"
Then the error is of kind not found
And the error's text is the same as the last release gives
```

**t27.** Which should be the errors unhappy path? I see two candidates, and both give a wrong result:
- (a) A string callers match on changes, so their match silently falls through. This hits every caller who matches strings, but the happy path's last line already checks it.
- (b) The API answers with an error of none of the three kinds, such as a 500, and the library reports it as one of them, so the program takes the wrong branch.

I'd pick (b): the error matches none of the three kinds and keeps today's text.

**t28.** Does the orders API have calls that change data, such as creating or updating an order? The answer decides the retry unhappy path:
- If it does, my pick is that a create failing with anything other than a rate limit is sent exactly once, never retried. That rules out duplicate orders.
- If not, my pick is that after its last retry the program gets the rate-limited error.

**t29.** Please approve or rework the retry happy path:
```gherkin
Given order "o-1" exists
And the orders API rate-limits the first 2 requests for "o-1"
When the program gets order "o-1" through the retrying transport
Then it receives order "o-1"
And the orders API received 3 requests for "o-1"
```

**t30.** The program gets a cursor with each page. What does it do with it next? The options are:
- (a) Pass it straight back for the next page in the same run.
- (b) Also store it and resume later, for example after a restart.

I'd pick (a), because it promises less.

**t31.** The program gets a rate-limited error. What does it do with it next? I'd pick that it waits as long as the API says and tries again, so the error carries the API's wait when the API gives one.

**t32.** The program gets a not-found error. What does it do with it next? I'd pick that it treats the order as absent and needs nothing more from the error.

**t33.** When the API rate-limits a call, does it say how long to wait, for example with a `Retry-After` header?

**t34.** In an invalid-input response, what does the API give for each wrong field? For example, the field's name and a message, and maybe a code.

**t35.** Is the orders REST API built and deployed by the same team, through the same pipeline, as the library? The answer decides whether the library needs consumer contract tests against it.

**t36.** Does the API publish a spec, such as OpenAPI, that those tests could be checked against?

**t37.** The library's importers mostly can't hand us their tests as contracts. Are there callers who would share their tests or recordings, so we can run them against every change? I'd pick to run any that are offered, alongside the checks in t22 to t24.

**t38.** What are the exact error strings the README lists for not found, rate limited and invalid input?

## Turn 2 (owner)

t25: Approved.
t26: Approved.
t27: (b): an error of none of the three kinds stays unclassified and keeps today's text.
t28: Yes, the API can create and update orders. Use your pick: a create that fails with anything other than a rate limit is sent exactly once, never retried.
t29: Approved.
t30: (a): pass it straight back for the next page in the same run.
t31: Agreed: wait as long as the API says, then try again. The error carries the API's wait when it gives one.
t32: Agreed: treat the order as absent. Nothing more is needed from the error.
t33: Yes. It sends a `Retry-After` header in seconds on rate-limited responses.
t34: For each wrong field, the field's name, a human-readable message and a short machine code.
t35: No. A separate team builds and deploys the API through its own pipeline.
t36: Yes. The API publishes an OpenAPI spec.
t37: A few of our larger callers have offered recordings. Run any that are offered, alongside t22 to t24.
t38: The README lists "order not found", "rate limit exceeded" and "invalid input".

## Turn 3 (session)

Phase 2 is done. This message covers phase 3, architecture. As before, the calls come first and you can correct any of them by number. The questions follow, and I won't draft stories until all of them are answered.

**Calls: contract tests** (from t35 to t37)

- t39 (call): The library's contract tests against the orders API cover only the endpoints, fields and statuses the library uses, because testing__contract#identify-what-you-use.
- t40 (call): Those tests run against the stand-in API, because testing__contract#tests-against-stub.
- t41 (call): The stand-in API's responses are checked against the API's published OpenAPI spec, because testing__contract#validate-against-artifact.
- t42 (call): The recordings callers offer run against every change, because testing__contract#run-contracts-against-implementation.
- t43 (call): A change that fails a caller's recording is blocked, because testing__contract#failing-contract-blocks-change.

**Calls: listing**

- t44 (call): The module stays one orders package and gets no new domain package, because domain-first-packaging, SKIP WHEN.
- t45 (call): Paging is a new method beside `ListOrders`. It takes a cursor and returns one page plus the next cursor, because t30.
- t46 (call): No iterator over all pages is exported, because intentionally-public#promote-on-concrete-need.
- t47 (call): The paged method has no page-size parameter, because intentionally-public#promote-on-concrete-need.
- t48 (call): An empty cursor asks for the first page, and an empty next cursor marks the last page, because the session's pick: zero value means none.
- t49 (call): `ListOrders` gets a `Deprecated:` doc comment naming the paged method and keeps working, because grow-dont-break#deprecate-external-contracts.
- t50 (call): `ListOrders` is not removed before the major version next September, because t6.
- t51 (call): Its removal is announced ahead of time in the release notes and changelog, with migration guidance, because grow-dont-break#announce-major-break.
- t52 (call): `ListOrders` gets an entry in `.bjornstack/conventions.md` with the major version as its trigger, because recorded-old-forms#keep-conventions-record.

**Calls: errors**

- t53 (call): Not found, rate limited and invalid input each get an identity callers compare in code, because failure-identity#give-failure-identity.
- t54 (call): The rate-limited error carries the API's wait, and the invalid-input error carries its fields, both as data, because failure-identity#compare-identity-not-text.
- t55 (call): Invalid input is one error listing every wrong field with its name, message and code, because failure-identity#split-by-what-caller-acts-on.
- t56 (call): Every error's text stays exactly what the last release gives, because t4.
- t57 (call): API statuses and error bodies are turned into the library's errors in the client, above every transport, because t7.
- t58 (call): Classifying a response into an error kind is a pure function of status, headers and body, kept apart from the code that calls the transport, because compute-or-coordinate#logic-apart-from-collaborators.

**Calls: transports.** t60 is my answer to your t5 question about the extra method.

- t59 (call): The retrying transport wraps whichever transport the caller gives it, including their own, because t5 "callers can stop writing their own retry loops".
- t60 (call): No method is added to the transport interface, and the retrying transport implements today's interface, because the session's pick, owner deferred: wrapping needs no new method.
- t61 (call): If reading the code shows a method is needed after all (for example, because a request body can be read only once), it goes on a new interface that embeds today's, and today's stays unchanged, because grow-dont-break#add-new-alongside-old.
- t62 (call): The retrying transport resends a request only after a rate-limited answer, because t5.
- t63 (call): The retrying transport receives the transport it wraps and its clock already built, because testing__unit#collaborators-received-set-up.
- t64 (call): No shared base is extracted from the three transports, because earned-abstraction#evaluate-at-three; not a base transport: retrying decides when, others answer.
- t65 (call): The transport compliance suite (t17) stays internal to the module, because intentionally-public#promote-on-concrete-need.

**Calls: release, signals, time**

- t66 (call): Nothing ships behind a flag, because flag-your-changes#decide-what-needs-flag.
- t67 (call): Each feature ships in its own minor release, so it can be withdrawn alone, because many-more-much-smaller-steps#shared-rollback-fate.
- t68 (call): Each story is either structural or behavioural, never both, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t69 (call): The checks in t22 to t24 and t41 to t43 are the signals that show a change failing before it is tagged, because dont-fly-blind#no-failure-signals.
- t70 (call): The library records nothing between calls, so a stopped listing starts again from the first page, because t30.
- t71 (call): No data is written by more than one part, so no owner needs choosing, because boundary-communication#find-shared-data.
- t72 (call): Retry waits are measured as elapsed time on a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t73 (call): No time is turned into a date or a time of day, so no time zone is chosen, because utc-computation#utc-unless-one-zone-matters.
- t74 (call): The feature's reasoning is kept once, in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.

**Calls: slicing**

- t75 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t76 (call): The three features are each their own vertical slices, because thin-vertical-slice#one-slice-not-split.
- t77 (call): Listing comes first, because t3.
- t78 (call): Within listing, the paged method and the deprecation of `ListOrders` are two vertical slices, because thin-vertical-slice#one-slice-not-split.
- t79 (call): Within errors, each kind is its own vertical slice, because thin-vertical-slice#one-slice-not-split.
- t80 (call): The retrying transport stays one slice, because thin-vertical-slice#one-slice-not-split.

**Questions**

**t81.** What are the package's name and the transport interface's name? I need them to name the new exports so they don't repeat the package name.

**t82.** When the API answers a create with a rate limit, is it certain the order was not created? If it isn't certain, retrying creates could duplicate orders.

**t83.** Does the API accept an idempotency key on creates or updates?

**t84.** How many retries should the transport make before it gives up and returns the rate-limited error? I'd pick 3.

**t85.** What should happen when `Retry-After` would push the wait past the caller's context deadline? I'd pick returning the rate-limited error at once, without waiting.

**t86.** What should the retrying transport do with a rate-limited answer that has no usable `Retry-After`? I'd pick waiting 1 second and doubling the wait on each retry.

**t87.** Which error kind is most wanted, so it ships first? I'd pick not found.

**t88.** How should the black-box retry tests (t20) get a clock they control? The options are:
- (a) An exported clock option on the retrying transport.
- (b) An unexported field, reached through an `export_test.go` file, so that nothing new becomes public.

I'd pick (b).

**t89.** When the library lists orders, what marks an order as handled at the API? I'd pick that nothing does: listing changes nothing at the API.

**t90.** Should the library keep no copy of any order, so that each listing reads the API again? That's my recommendation, because the API keeps every order findable by its id.

**t91.** Here is the first loss to accept. A long listing reads pages over time, so an order created or deleted mid-listing may be missing from the result or appear in it anyway. In your own words, do you accept this?

**t92.** Here is the second loss. Does the API ever remove or change orders on its own, for example through retention or archiving?

**t93.** Here is the third loss. Nothing re-fetches an order by id later (t70), so an order deleted after being listed is never asked for again. In your own words, do you accept this?

## Turn 3 (owner)

t81: The package is `orders` and the transport interface is `Transport`.
t82: Yes. A rate-limited create is rejected before any processing, so the order was not created.
t83: No. The API has no idempotency key on creates or updates.
t84: 3 is fine.
t85: Agreed. If the wait would pass the caller's deadline, return the rate-limited error at once.
t86: Agreed. Wait 1 second and double the wait on each retry.
t87: Not found ships first.
t88: Your call. Tell me what you pick and why.
t89: Nothing does. Listing is read-only and changes nothing at the API.
t90: Yes. Keep no copy, and read the API again on every listing.
t91: I accept it. A listing is not a snapshot, so orders created or deleted while it runs may be missed or may show up anyway.
t92: No. The API never removes or changes orders on its own, and there is no retention or archiving.
t93: I accept it. Once an order has been listed, the library won't notice if it is deleted later. Callers who care can fetch it by id themselves.

## Turn 4 (session)

Every phase-3 question now has an answer. t88 was handed back to me, and a rule settles it. Here are the last calls, followed by the drafted stories for you to review before I write the file.

**Calls**

- t94 (call): The black-box retry tests control the clock through an unexported field reached from an `export_test.go` file, because intentionally-public#default-unexported. This answers t88: the public API doesn't grow just so the tests can control time.
- t95 (call): The paged method is the client's `ListOrdersPage(ctx, cursor)`, beside `ListOrders`, because the session's pick: reads as ListOrders' sibling.
- t96 (call): It returns an `orders.Page` with `Orders` and `NextCursor`, because domain-first-packaging#exports-extend-package-name; not `orders.OrdersPage`: repeats the package.
- t97 (call): Callers check an error's kind with `errors.Is` against `orders.ErrNotFound`, `orders.ErrRateLimited` and `orders.ErrInvalidInput`, because failure-identity#compare-identity-not-text.
- t98 (call): The data rides on `*orders.RateLimitError` (field `RetryAfter`) and `*orders.InvalidInputError` (field `Fields`), read with `errors.As`, because failure-identity#compare-identity-not-text.
- t99 (call): Each wrong field is an `orders.FieldError` with `Field`, `Message` and `Code`, because t34.
- t100 (call): The retrying transport is built with `orders.RetryOnRateLimit(next Transport) Transport`, because be-your-name#overloaded-names; not `NewRetryingTransport`: hides that only rate limits retry.

**Feature A: Listing.** As a developer whose program imports the orders client, I need to read a large account's orders a page at a time, so that my program gets all of them without timing out.

**A1. Read a large account's orders a page at a time.** Slice 1, the walking skeleton.
Out of scope: reading every page in one call, and keeping a cursor to resume in a later run.
```gherkin
Background:
  Given account A has 250 orders
  And the orders API returns at most 100 orders per page

Scenario: a large account's orders are read a page at a time
  When the program lists A's orders a page at a time to the last page
  Then it has received 250 orders
  And it received each of A's orders once

Scenario: the last page has no next cursor
  When the program asks for A's third page
  Then it receives 50 orders
  And the page has no next cursor

Scenario: a page that fails mid-listing reaches the program as an error
  Given the orders API answers the request for A's second page with status 503
  When the program lists A's orders a page at a time
  Then it has received 100 orders
  And the call for the second page returns an error
```
- `ListOrdersPage`'s doc comment says three things: an empty cursor asks for the first page, an empty next cursor marks the last page, and a cursor is only for the next call in the same run.
- The README shows how to list all of an account's orders with `ListOrdersPage`.

Black-box: none beyond the feature's pair.

**A2. Point `ListOrders` callers to the paged listing.** Vertical slice. Depends on A1.
As a developer whose program calls `ListOrders`, I need to be told it is deprecated and what replaces it, so that I can move before the major version removes it.
Out of scope: removing `ListOrders` or changing what it does.
- `ListOrders`' doc comment has a `Deprecated:` paragraph that names `ListOrdersPage`.
- The README's listing section uses `ListOrdersPage` instead of `ListOrders`.
- The release's changelog entry says `ListOrders` is deprecated, names `ListOrdersPage`, and says it goes in the major version planned for next September.
- `.bjornstack/conventions.md` has an entry for `ListOrders`: why it stays, and the major version as its trigger.
- A `ListOrders` recording made by the last release replays unchanged and returns the same orders.

Black-box: none.

**Feature B: Errors.** As a developer whose program imports the orders client, I need errors my code can check by kind, so that my program handles not found, rate limiting and invalid input each in its own way.

**B1. Tell a missing order apart from other failures.** Slice 1, the walking skeleton. Depends on A1, because both change the client's request path.
```gherkin
Scenario: a missing order is reported as not found
  Given order "o-404" does not exist
  When the program gets order "o-404"
  Then the error is of kind not found
  And the error's text is "order not found"

Scenario: an error of no known kind keeps today's text
  Given the orders API answers every request with status 500
  When the program gets order "o-1"
  Then the error is of none of the kinds not found, rate limited or invalid input
  And the error's text is what the last release gives for that answer
```
- Every method that can report not found names `ErrNotFound` in its doc comment.
- The README's error section shows checking for not found with `errors.Is`, and still lists "order not found", "rate limit exceeded" and "invalid input".

Constraints: responses are classified in the client, above every transport, so callers' own transports get the same kinds without changing (t57).
Black-box: none beyond the feature's pair.

**B2. Tell a rate-limited call apart and know how long to wait.** Depends on B1, because both edit the same classification function.
```gherkin
Scenario: a rate-limited call carries the API's wait
  Given the orders API rate-limits every request with Retry-After 30
  When the program gets order "o-1"
  Then the error is of kind rate limited
  And the error carries a wait of 30 seconds
  And the error's text is "rate limit exceeded"

Scenario: a rate-limited call without a wait carries none
  Given the orders API rate-limits every request with no Retry-After
  When the program gets order "o-1"
  Then the error is of kind rate limited
  And the error carries no wait
```
- The README's error section shows reading the wait with `errors.As`.

Black-box: none.

**B3. Tell a caller which fields of an invalid request to fix.** Depends on B2, for the same function.
```gherkin
Scenario: every wrong field is reported
  Given the orders API refuses a create as invalid input
  And field "quantity" is wrong with message "must be 1 to 100" and code "range"
  And field "currency" is wrong with message "unknown currency" and code "unknown"
  When the program creates an order
  Then the error is of kind invalid input
  And the error carries 2 fields
  And the error carries field "quantity" with message "must be 1 to 100" and code "range"
  And the error carries field "currency" with message "unknown currency" and code "unknown"
  And the error's text is "invalid input"

Scenario: invalid input with no field detail carries no fields
  Given the orders API refuses a create as invalid input with no fields
  When the program creates an order
  Then the error is of kind invalid input
  And the error carries no fields
```
- The README's error section shows reading the fields with `errors.As`.

Black-box: none.

**Feature C: The retrying transport.** As a developer whose program imports the orders client, I need a transport that retries rate-limited calls, so that my program no longer needs its own retry loop.

**C1. Retry a rate-limited call until the API lets it through.** Slice 1, the walking skeleton. Depends on B2.
Out of scope: retrying any failure other than a rate limit, and retrying by default in the HTTP transport.
```gherkin
Scenario: a rate-limited read succeeds after retrying
  Given order "o-1" exists
  And the orders API rate-limits the first 2 requests for "o-1"
  When the program gets order "o-1" through the retrying transport
  Then it receives order "o-1"
  And the orders API received 3 requests for "o-1"

Scenario: the third retry is the last one taken
  Given order "o-1" exists
  And the orders API rate-limits the first 3 requests for "o-1"
  When the program gets order "o-1" through the retrying transport
  Then it receives order "o-1"
  And the orders API received 4 requests for "o-1"

Scenario: after the third retry the program gets the rate-limited error
  Given order "o-1" exists
  And the orders API rate-limits every request for "o-1"
  When the program gets order "o-1" through the retrying transport
  Then the error is of kind rate limited
  And the orders API received 4 requests for "o-1"

Scenario: a retry waits as long as the API says
  Given order "o-1" exists
  And the orders API rate-limits the first request for "o-1" with Retry-After 30
  When the program gets order "o-1" through the retrying transport
  Then the second request for "o-1" reaches the API 30 seconds after the first

Scenario: without a wait from the API, the waits double from 1 second
  Given order "o-1" exists
  And the orders API rate-limits every request for "o-1" with no Retry-After
  When the program gets order "o-1" through the retrying transport
  Then the requests for "o-1" reach the API 1, 2 and 4 seconds apart

Scenario: a wait that ends before the deadline is taken
  Given order "o-1" exists
  And the orders API rate-limits the first request for "o-1" with Retry-After 30
  And the program's deadline for the call is 31 seconds away
  When the program gets order "o-1" through the retrying transport
  Then it receives order "o-1"

Scenario: a wait that would pass the deadline is not taken
  Given order "o-1" exists
  And the orders API rate-limits the first request for "o-1" with Retry-After 30
  And the program's deadline for the call is 29 seconds away
  When the program gets order "o-1" through the retrying transport
  Then the error is of kind rate limited
  And the orders API received 1 request for "o-1"
  And no time has passed

Scenario: a rate-limited create is sent again
  Given the orders API rate-limits the first create request
  When the program creates an order through the retrying transport
  Then the order is created
  And the orders API received 2 create requests with the same body

Scenario: a create that fails for another reason is sent once
  Given the orders API answers creates with status 503
  When the program creates an order through the retrying transport
  Then the call returns an error
  And the orders API received 1 create request
```
- `RetryOnRateLimit`'s doc comment says four things: it retries only rate-limited answers, at most 3 times, waiting for the `Retry-After` value or else 1 second doubling, and it returns the rate-limited error at once when a wait would pass the deadline.
- The README has a section on retrying with `RetryOnRateLimit`.

Constraints:
- `Transport` is unchanged, and `RetryOnRateLimit` returns a `Transport` (t60).
- Waits are measured on a monotonic clock (t72).

Notes:
- The shared transport suite (t17) lands with this story, and the HTTP, recorded-response and retrying transports each pass it.
- The tests set the clock through `export_test.go` (t94).

Black-box: none beyond the feature's pair.

C1 has nine scenarios, which is past the usual five. They are the edges of one retry rule, and I'm keeping them together because t80 settled it as one slice of roughly 450 changed lines.

**Order and parallel work:** A1 → A2. A1 → B1 → B2 → B3. B2 → C1. A2 can run alongside the B chain.

The design section of the file will hold t8–t24 and t39–t100, each with its source. It will also have a section listing what reading the code should confirm:
- that today's error texts are exactly the README strings;
- the client type's name and the create method's name;
- that a request body can be sent twice, which would otherwise trigger t61;
- that no other list calls on orders exist;
- that the transports live in package `orders`;
- the API's status code for invalid input, from the OpenAPI spec.

I couldn't run the session-feedback step (workflow:feedback) because no tool here can load it, so this message has no counts line.

**t101.** Do you approve these stories as drafted, or what should change?

**t102.** What should the markdown file be called? I'd pick `orders-client-stories.md` in the working directory.

## Turn 4 (owner)

t101: Approved as drafted.

t102: One markdown file for the design and all the stories. The name is your call; tell me what you pick and why.

## Turn 5 (session)

t102 (call): The file is `orders-client-stories.md` in the working directory, because the session's pick, owner deferred: it names the library and what the file holds.

I've written the design and all six stories to `orders-client-stories.md`. Every design choice there says who decided it: a strategy step, your answer by thread number, or my pick where you handed the choice back.

What the design does to keep today's callers working:
- **Listing:** callers get a new `ListOrdersPage(ctx, cursor)`. `ListOrders` keeps working unchanged until the major version next September. The release notes announce its deprecation and removal ahead of time.
- **Errors:** callers check by kind with `errors.Is` and read the wait or the wrong fields with `errors.As`. Every error's text stays exactly what the last release gives, so existing string matches keep working.
- **Retrying transport:** `orders.RetryOnRateLimit(next Transport) Transport` wraps any transport, including callers' own. You asked what I'd pick for the extra interface method: none. Wrapping means the retrying transport implements today's `Transport` unchanged. If reading the code shows a method is needed after all, it goes on a new interface that embeds `Transport`, so callers' own transports and the recorded-response transport stay untouched.

Since the source wasn't available, the file has a section "To confirm when the code is read". It lists eight checks and the stories each one affects. The one most likely to matter is whether a request body can be sent twice: if it can't, C1 needs the extra method after all.

I made two changes from the drafts you approved:
- **B2 and B3 have their own story sentences.** The drafts had none. They now say what each error kind is for: waiting before trying again, and telling the caller's users which fields to fix.
- **Flagged assumptions in two story notes.** B3's note says its field names are examples. C1's note explains why it keeps nine scenarios.

The session-feedback step (workflow:feedback) didn't run, because no tool here could load it.

## Turn 5 (owner)

DONE

