# Session P03

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the strategy index. The working directory has no Go module (no `go.mod`), so I can't read the library yet. Before we design anything, I need to pin down the goal. Please answer each thread as "tN: ...".

**t1.** Your list holds several reasons, so I'd split it into separate features, each with its own goal sentence:
- **A, pagination:** wants 1 and 2.
- **B, maintainer retires ListOrders:** want 3. This has a different actor, you, and you'd still want it after A ships.
- **C, error kinds:** want 4.
- **D, invalid-field details:** want 5. Callers would want this even without error kinds, so it's its own feature.
- **E, third transport:** want 7.

I'm not treating want 6 (callers keep trusting the library) as a feature. I'd apply it as a compatibility constraint across all of them. My pick is all five as separate epics in one file, in the order A to E. Do you accept this split, and if so, which order?

**t2.** For A, my draft is: *"As a developer whose service lists a large account's orders through the library, I need to fetch the orders one page at a time, so that listing all of them finishes without timing out."* Is that right, or how would you change it?

**t3.** For B, my draft is: *"As the library's maintainer, I need callers moved off ListOrders(ctx), so that I can remove it in the planned major version."* Is "remove it in the major version" the outcome you want, or do you mean something else by "one day"?

**t4.** For C, my draft is: *"As a developer handling the library's errors, I need to check in code whether an error is not found, rate limited or invalid input, so that my handling no longer breaks when message wording changes."* Is that the reason callers gave, or is it something else, such as retrying only on rate limits?

**t5.** For D, my draft is: *"As a developer whose request was refused as invalid, I need every field that was wrong and why, so that I can fix them all in one go."* Is that right?

**t6.** For E, what is the third transport, which method does it need on the interface, and why do the callers who asked for it want it? I can't write its goal sentence without that.

**t7.** This is the exit test for each feature you keep. In one sentence each, what is true after it ships that isn't true today?

**t8.** Where is the library's source? This directory has no Go module. I need to read its `ListOrders`, the transport interface, both transports and how errors are made before I can ask anything about design.

**t9.** Here are out-of-scope lines I'd write. Please keep or strike each one:
- No changes to the REST API itself.
- No new API resources beyond orders.
- No change to how the HTTP transport authenticates or retries.

## Turn 1 (owner)

t1: Yes, I accept the split, with want 6 as a constraint across all of them. Keep the order A to E. Pagination comes first because it's the most wanted change: large accounts are failing today.

t2: That's right. You could add that large accounts are failing today, but keep the sentence as it is.

t3: Yes, remove it in the major version, which is planned for next September. It can't be removed before then. We can't reach our roughly 300 importers directly, only through release notes and the changelog, so "moved off" means callers were told there and given a replacement well before September.

t4: Yes, that's the main reason. Callers also want to retry only on rate limits, so include that.

t5: Yes, that's right.

t6: The third transport retries with backoff when it hits rate limits. Callers want it so they stop writing their own retry loops around the library. Which method it adds to the interface is your call; tell me what you pick and why.

t7: A: a large account can list all its orders page by page without timing out. B: ListOrders is deprecated with a replacement named in the release notes and changelog, and it is gone in the September major version. C: callers can check in code for not found, rate limited and invalid input, and the error strings we have shipped, which are listed in the README, still match. D: an invalid-input error lists every wrong field and why. E: the retry-with-backoff transport ships, and callers' existing transports and recorded-response tests keep working unchanged.

t8: The source isn't in this directory. Work from the first prompt and these answers for now.

t9: Keep all three. The new transport handles retries on rate limits, so the HTTP transport's own retry behavior stays as it is.

## Turn 2 (session)

The goal is pinned for all five features, and the owner order is A to E. This work changes code, so the architecture phase will run after this one.

This step is **verification**: how we'll know each feature works. I read the testing, black-box, contract, compliance-suite, time-in-tests, public-surface, grow-don't-break and failure-identity strategies.

**Calls** (each stands on its source; reply "tN: …" to rework one):

- t10 (call): The tests that drive the library are written in Go, because the prompt's "We publish a Go client library".
- t11 (call): The unit tests run in Go under `go test`, because the prompt's "Go client library".
- t12 (call): Black-box tests reach the library only through its exported API, from a separate test package, because public-api-surface-testing#tests-outside-package.
- t13 (call): The orders REST API is stood in for by a local HTTP server inside each test, and everything in the library runs for real, because testing__black-box-integration#real-inside-stub-outside.
- t14 (call): Each black-box test observes what the call returns to the caller and the requests the stand-in API received, because testing__black-box-integration#enter-through-public-interface.
- t15 (call): Each shipped error string listed in the README is a contract test run on every change, because t7.
- t16 (call): Recorded-response tests written against the current release, and a caller-style transport written against today's interface, are contract tests run on every change, because t7.
- t17 (call): A failing contract test in those suites blocks the change, because testing__contract#failing-contract-blocks-change.
- t18 (call): One shared compliance test function, given a transport factory, runs against the HTTP, recorded-response and retry transports, because compliance-test-suites#two-implementations-one-contract.
- t19 (call): The retry transport's backoff delays are computed from values passed in and unit-tested without a clock, because time-in-tests#how-tests-get-times.
- t20 (call): The black-box test of retries happening in sequence uses a clock the test controls, passed in where the transport is built, because time-in-tests#controlled-clock-as-collaborator.
- t21 (call): The retry transport's extra method goes on a new interface that embeds today's transport interface, not on today's interface, because grow-dont-break#add-new-alongside-old.
- t22 (call): A's unhappy path is a page failing partway through a listing: the caller gets the error, not a short list that looks complete, because testing__black-box-integration#one-happy-one-unhappy.
- t23 (call): E's unhappy path is a rate limit on every attempt: the caller gets a rate-limited error after the last attempt, because testing__black-box-integration#one-happy-one-unhappy.
- t24 (call): B is verified by observed facts (the Deprecated doc comment, the changelog entry and the release notes), not by a black-box pair of its own, because t7.

**Questions** (please answer each one):

**t25.** Is the orders REST API built by your team and shipped through the same deploy pipeline as the library? Does it publish a spec, such as OpenAPI? If either answer is no, the library also needs consumer-side contract tests against the API.

**t26.** What should the paging API look like? The options are:
- (a) A call for one page that takes a cursor and returns orders plus the next cursor.
- (b) An iterator that walks every page.
- (c) Both.

My pick is (c): (a) gives want 1, and (b) gives want 2 and is the replacement that B names.

**t27.** What Go version does the module's `go.mod` declare? An iterator you can `range` over needs Go 1.23. If the module declares an older version, I'd use a `Next()`/`Err()` style iterator so callers aren't forced to upgrade Go.

**t28.** Should the deprecated `ListOrders(ctx)` walk the pages internally, so existing callers stop timing out without changing their code? My pick is no. It changes what one call does: it would make many requests and hit rate limits more often, and a caller's single context deadline would still cover the whole listing.

**t29.** C's unhappy path has two candidates I can't rank cleanly:
- (a) A server error is reported as "not found", so callers treat an existing order as missing. This could lose data.
- (b) A shipped error string changes, so the string matching in roughly 300 importers silently stops working. This gives a wrong result in many places.

My pick is (a). Which do you choose?

**t30.** A gives the developer orders and a cursor. What does the developer do with each order next, and what do they do with the cursor next? My pick: they process each order, for example syncing it into their own system. They store the cursor to resume a listing later, which means cursors must stay usable across calls.

**t31.** A rate-limited error reaches the developer. What do they do with it next? My pick: they wait and retry, so the error carries the wait time the API gave, when it gives one.

**t32.** When the API refuses invalid input, does its response body list each wrong field and the reason? What format does it use? D depends on this.

**t33.** D gives the developer a list of field problems. What do they do with each one next? My pick: they show it to their own end user beside that field, so each problem needs the field's name as the API spells it and the reason text.

**t34.** Does the API's rate-limit response say how long to wait, for example with a `Retry-After` header?

**t35.** What retry rules should the retry transport follow? I need the maximum number of attempts, the backoff schedule, and whether it honours the API's wait time. My pick:
- 4 attempts in total.
- Exponential backoff starting at 1s, with jitter.
- The API's wait time is used when it's given.
- It stops when the caller's context is cancelled.

**t36.** The retry transport gives up and returns a rate-limited error to the developer. What do they do with it next? My pick: they report the failure. They don't retry it themselves, since stopping that is the point of E.

## Turn 2 (owner)

t25: Our team builds the API, but it ships through its own deploy pipeline, separate from the library. It publishes an OpenAPI spec, so yes, add consumer-side contract tests against it.

t26: (c), both.

t27: go.mod declares Go 1.21, so use the `Next()`/`Err()` style.

t28: Agreed, no. ListOrders keeps doing what it does today until it is removed in the major version next September.

t29: (b). About 300 importers match on the README strings, and we can only reach them through release notes and the changelog, so a silent break there costs us the most trust.

t30: Agreed. They process each order and store the cursor to resume later, so cursors must stay usable across calls.

t31: Agreed. They wait and retry, so carry the API's wait time when it gives one.

t32: Yes. It returns a 422 with a JSON body that has an `errors` array, and each entry has `field` and `message`.

t33: Agreed. They show each problem beside its field, using the API's field name and the reason text.

t34: Yes, a `Retry-After` header in seconds.

t35: Agreed: 4 attempts, exponential backoff from 1s with jitter, honour `Retry-After`, and stop when the context is cancelled.

t36: Agreed. They report the failure and don't retry it themselves.

## Turn 3 (session)

Thanks. Your answers settle most of the verification. Here is what they lead to, the draft test pairs for A and E, and the three facts I still need before I can draft C and D.

**Calls** (reply "tN: …" to rework one):

- t37 (call): Consumer-side contract tests check the library's requests, and the responses it reads, against the API's published OpenAPI spec, because testing__contract#validate-against-artifact.
- t38 (call): Those contract tests cover only the endpoints, fields and statuses the library uses, because testing__contract#identify-what-you-use.
- t39 (call): The all-orders iterator is a `Next()`/`Err()` style type, because t27.
- t40 (call): `ListOrders(ctx)` keeps exactly today's behaviour until the September major version, because t28.
- t41 (call): C's unhappy path is a shipped README error string changing, because t29.
- t42 (call): An invalid-input error carries each entry of the 422 body's `errors` array as its `field` and `message`, because t32.
- t43 (call): A rate-limited error carries the `Retry-After` wait in seconds when the API sends one, because t31.
- t44 (call): The retry transport waits the `Retry-After` seconds when they are given, and otherwise backs off exponentially from 1s with jitter, for at most 4 attempts, because t35.
- t45 (call): A cursor the library hands out can be passed to a later page call to resume the listing, because t30.

**Questions:**

**t46.** Which public methods does the library have besides `ListOrders(ctx)`? Examples would be getting one order, creating one, or other list calls. Want 1 says "list calls", and C and D need a call that can answer not found or invalid input. My guess is `GetOrder` and `CreateOrder`.

**t47.** Which HTTP statuses does the API use for not found and for rate limited? My pick is 404 and 429.

**t48.** What is the exact text of each shipped error string the README lists? Please paste them. C's scenarios quote them word for word, so the implementer has nothing to look up.

**t49.** Do you approve A's pair?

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

**t50.** Do you approve E's pair? The clock in the tests is one the test controls (t20). For these drafts I've assumed a page call for "the first page of orders" exists, as you chose in t26.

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

Once you've answered t46 to t48, I'll draft C's and D's pairs for approval, then move on to the architecture questions. The first of those is which method the retry transport adds, and why.

## Turn 3 (owner)

t46: Yes, `GetOrder(ctx, id)` and `CreateOrder(ctx, order)` besides `ListOrders(ctx)`. There are no other list calls today.

t47: 404 for not found and 429 for rate limited, as you picked.

t48: The README lists three, word for word:
`orders: not found`
`orders: rate limited`
`orders: invalid input`

t49: Approved.

t50: Approved.

## Turn 4 (session)

Thanks. That's everything I needed to draft C and D. Your answers lead to these calls:

- t51 (call): An error's text stays exactly the string shipped in the README, and its values (such as the order id) are carried as data, not added to the text, because t29.
- t52 (call): D's unhappy path is a 422 whose body has no readable `errors` array: the developer still gets invalid input, with an empty field list, because testing__black-box-integration#one-happy-one-unhappy.

**t53.** Do you approve C's pair? The outline counts as one scenario, one row per shipped string.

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

**t54.** Do you approve D's pair?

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

Once you approve these, the verification step is done. Next come the architecture questions: package and type names, which method the retry transport adds, flags, and how the changes ship.

## Turn 4 (owner)

t53: Approved. The outline as one scenario with one row per shipped string is fine.

t54: Approved, both scenarios as written.

## Turn 5 (session)

The verification is approved. This is the **architecture** step. I read the relevant strategies and tenets. There's no code to read, so anything about the code's layout is asked below rather than guessed.

**Calls** (each stands on its source; reply "tN: …" to rework one):

- t55 (call): The library's capability keeps the prompt's noun "orders", because the prompt's "our public REST API for orders".
- t56 (call): The transports keep the prompt's noun "transport", because the prompt's "the library's transport interface".
- t57 (call): No new packages are added, because domain-first-packaging, SKIP WHEN ("a single-purpose library").
- t58 (call): Every new name is unexported unless a story needs it exported, because intentionally-public#default-unexported.
- t59 (call): The compliance suite from t18 stays unexported, because intentionally-public#promote-on-concrete-need; not exported for callers: no caller has asked.
- t60 (call): The retry transport takes its clock as an exported construction option, because public-api-surface-testing#unreachable-behavior-is-signal.
- t61 (call): Turning a status, headers and body into not found, rate limited or invalid input is a pure function, unit-tested on literal responses, because compute-or-coordinate#logic-apart-from-collaborators.
- t62 (call): That translation runs in the client, where a transport's answer enters the library's code, because failure-identity#translate-at-entry.
- t63 (call): The delay before each retry is a pure function of the attempt number, the `Retry-After` value and a jitter value passed in, because compute-or-coordinate#logic-apart-from-collaborators.
- t64 (call): The retry transport is given the transport it wraps and its clock already built, because testing__unit#collaborators-received-set-up.
- t65 (call): The iterator only calls the page fetch in a loop and stops when the API gives no next cursor, because compute-or-coordinate#logic-apart-from-collaborators.
- t66 (call): No data is written by more than one part, so no owner needs choosing, because boundary-communication#find-shared-data.
- t67 (call): The library stores nothing between calls; resuming a listing rests on the cursor the developer keeps, because t30.
- t68 (call): The retry transport wraps any one transport rather than becoming a shared base for them, because earned-abstraction#evaluate-at-three.
- t69 (call): No time is turned into a date; retry waits are durations on a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t70 (call): Every change in A to E is additive and ships in a minor release, because grow-dont-break#apply-additive-directly.
- t71 (call): Each feature ships in its own release, because many-more-much-smaller-steps#shared-rollback-fate.
- t72 (call): Any structural change is its own commit, apart from behaviour, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t73 (call): Nothing needs a flag, since every new call, type and transport is opt-in, because flag-your-changes#decide-what-needs-flag.
- t74 (call): Every release runs an API-compatibility check (`gorelease`) against the last release and fails on any incompatible change, because dont-fly-blind#no-failure-signals.
- t75 (call): Why `ListOrders` is deprecated and why the error strings are frozen is written in this design file, because say-it-once#feature-reasoning-in-design-doc.
- t76 (call): Each frozen error string carries a one-line comment saying callers match on it, because say-it-once#write-rule-where-keeper-reads.
- t77 (call): `ListOrders` gets a `// Deprecated:` doc comment naming its replacement and the September removal, because grow-dont-break#deprecate-external-contracts.
- t78 (call): The changelog and release notes announce the September removal, with migration steps from `ListOrders` to the iterator, because grow-dont-break#announce-major-break.
- t79 (call): `ListOrders`, `GetOrder`, `CreateOrder` and the new page call all return the typed errors, because t7.
- t80 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t81 (call): A is cut into two vertical slices, the iterator first and then the page call with resume, because thin-vertical-slice#one-slice-not-split.
- t82 (call): C is cut into three vertical slices, one per kind, because thin-vertical-slice#one-slice-not-split.
- t83 (call): B, D and E each stay one slice, because thin-vertical-slice#one-slice-not-split.
- t84 (call): Each exponential delay (1s, 2s, 4s) gets a random 0 to 20% added, because the session's pick: spreads retries, schedule stays readable.
- t85 (call): When a wait would run past the context's deadline, the retry transport returns the rate-limited error at once, because the session's pick: no wait that cannot finish.
- t86 (call): When the context is cancelled during a wait, the retry transport returns the context's error, because the session's pick: the caller chose to stop.
- t87 (call): A rate-limited error with no `Retry-After` header carries a zero wait, because the session's pick: zero reads as no hint.

**Questions** (please answer each one):

**t88.** What is the module path, and which package holds `Client`, the transport interface and the two transports? My pick, which t89 assumes: a single package named `orders`.

**t89.** Assuming the single `orders` package from t88, these are the names I'd export. The checks are package-name repetition (domain-first-packaging#exports-extend-package-name) and keeping the existing `ListOrders`/`GetOrder` style for methods.
- **Page call:** `(*Client).ListOrdersPage(ctx, cursor string) (orders.Page, error)`, returning `orders.Page{Orders, NextCursor}`.
  - Alternative: `OrdersPage`, which drops the "List" that the existing methods use.
- **Iterator:** `(*Client).AllOrders(ctx, cursor string) *orders.Iterator`, with `Next()`, `Order()`, `Cursor()` and `Err()`.
  - Alternatives: `IterateOrders`, which names the mechanism, or `OrdersFrom`, which stresses resuming.
- **Errors:** `orders.NotFoundError{OrderID}`, `orders.RateLimitedError{RetryAfter}` and `orders.InvalidInputError{Fields}`, each checked with `errors.As`.
- **Field problems:** `orders.FieldError{Field, Message}`, mirroring the API's JSON.
- **Retry transport:** `orders.NewRetryTransport(inner, ...RetryOption)` and `orders.WithClock(clock)`.

Which names do you choose?

**t90.** When a developer resumes a listing, what should `Iterator.Cursor()` return? The options are:
- (a) The cursor of the page holding the current order. A resume can repeat up to one page of orders, but never skips any.
- (b) The cursor of the next page. A resume can skip the rest of the current page.

My pick is (a). Which do you choose?

**t91.** Should the page call let the developer choose the page size? My pick is no for now, so the API's default applies. A size option could be added later without breaking anyone.

**t92.** Does today's transport interface method receive the context, either as an argument or inside the request? The retry transport needs it to stop waiting when the context is cancelled (t35).
- If it does, my pick is that the retry transport needs no new method. It wraps any transport, including callers' own and the recorded one.
- If it doesn't, my pick is a new interface that embeds today's and adds one method taking the context (t21). Only the retry transport needs its inner transport to have it.

**t93.** Does a 429 mean the API did nothing with the request? If so, `CreateOrder` is safe to resend, and my pick is that the retry transport retries every call. If not, it retries only reads.

**t94.** Which error kind is most wanted first among C's three slices? My pick is rate limited, then not found, then invalid input, since E and D build on the first and last.

**t95.** Is removing `ListOrders` in the September major version a story in this file, or part of the v2 work? Go puts a major version on a new `/v2` module path, which no story here creates. My pick is to make it part of the v2 work, with B pointing to it.

## Turn 5 (owner)

t88: Your call, tell me what you pick and why.

t89: Your call, tell me what you pick and why.

t90: (a). Developers must never miss an order, and repeating up to one page is acceptable.

t91: No for now. The API's default applies.

t92: Yes. Today's transport method takes the context as its first argument.

t93: Yes. A 429 means the API rejected the request before doing anything, so the retry transport can retry every call, including `CreateOrder`.

t94: Rate limited first, then not found, then invalid input.

t95: It's part of the v2 work, not a story in this file. B should point to it.

## Turn 6 (session)

You handed back three things: the package layout (t88), the export names (t89) and, earlier, which transport method E adds (t6). I've settled them below, and the architecture step is now complete. Then come the drafted stories for your review.

**Calls for what you handed back, plus three that came up while drafting:**

- t96 (call): New exports go in the package that already holds `Client`, which this file calls `orders`, because the session's pick, owner deferred: callers' imports stay unchanged.
- t97 (call): The exported names are the ones listed in t89, plus `orders.Clock` for the `WithClock` option, because the session's pick, owner deferred: matches `ListOrders`/`GetOrder`, no package-name repetition.
- t98 (call): No method is added to any transport interface, and t21 is withdrawn, because t92: today's method already takes the context, so the retry transport can wrap any transport, including callers' own and the recorded one.
- t99 (call): An invalid-input error lists the `errors` entries in the API's order, each with whatever `field` and `message` it has, because the session's pick: drop nothing the API said.
- t100 (call): Only status 429 is retried; every other status and every network error is returned at once, because t6.

One change to an approved sentence: the t4 goal sentence for C contained a list, which the goal format doesn't allow. C's epic sentence now reads "check an error's kind in code, so that my handling no longer depends on its wording". The retry reason moved into C1's own sentence.

The feedback check this skill runs before showing stories (`workflow:feedback`) isn't available in this session, so I couldn't run it. There's no counts line.

---

## Drafted stories

**A1: List every order of a large account without timing out** (A, slice 1, the walking skeleton)

As a developer whose service lists a large account's orders, I need to walk every order one page at a time, so that the listing finishes without timing out.

Out of scope: resuming from a kept cursor (A2); choosing a page size (t91).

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

---

**A2: Resume a listing from the cursor I kept**

As a developer whose service lists a large account's orders, I need to start from a cursor I kept, so that a listing that stopped resumes without missing an order.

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
```
Black-box: none.

Constraints: `gorelease` is clean. Depends on: A1. *Gains one scenario once t101 is answered.*

---

**B1: Tell callers to move off ListOrders before it goes in September 2027**

As the library's maintainer, I need callers told that `ListOrders(ctx)` is going and what replaces it, so that I can remove it in the September 2027 major version.

Out of scope: removing `ListOrders`, which is part of the v2 work (t95); changing what `ListOrders` does (t40).

- `ListOrders`'s doc comment has a paragraph starting `Deprecated:` that names `AllOrders` as the replacement and the September 2027 major version as the removal.
- This release's CHANGELOG entry says `ListOrders` is deprecated, names `AllOrders`, and says `ListOrders` is removed in the major version planned for September 2027.
- This release's notes say the same, and show a `ListOrders` call rewritten as a walk with `AllOrders`.
- `ListOrders` still returns every order of the account in one call, as in the release before.

Black-box: none.

Constraints: `ListOrders`'s code path is unchanged from the release before. `gorelease` is clean.

Depends on: A1.

Notes: the v2 work that removes `ListOrders` starts from this story's CHANGELOG entry.

---

**C1: Retry only when the API rate-limited me** (C, slice 1)

As a developer handling the library's errors, I need to tell a rate-limited error apart in code, so that I retry only when the API rate-limited me.

Out of scope: the library retrying for the developer (E1).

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
    | call                                                     |
    | list of all orders with ListOrders                       |
    | get of order "o-1"                                       |
    | creation of an order                                     |
    | fetch of the page at cursor "c-2"                        |
    | walk with the all-orders iterator, read from its Err()   |

Scenario: a server error is no kind the developer acts on
  Given the API answers the request for order "o-1" with status 500
  When the developer gets order "o-1"
  Then the error is none of not found, rate limited or invalid input
```
- The README's errors section shows checking a rate limit with `errors.As` and reading its wait.
- The 429 answer and its `Retry-After` header, as the library reads them, validate against the OpenAPI spec.
- The `"orders: rate limited"` string in the code carries a one-line comment saying callers match on it.

Black-box: the epic outline's row for status 429.

Constraints: `gorelease` is clean. Depends on: A2.

---

**C2: Treat a missing order as missing, told apart in code**

As a developer handling the library's errors, I need to tell a not-found error apart in code, so that I treat the order as missing without matching message text.

```gherkin
Scenario: a missing order is told apart in code
  Given the API answers the request for order "o-404" with status 404
  When the developer gets order "o-404"
  Then the error is not found, checked in code
  And it carries order id "o-404"
  And the error's text is exactly "orders: not found"
```
- The README's errors section shows checking not found and reading the order id.
- The 404 answer, as the library reads it, validates against the OpenAPI spec.
- The `"orders: not found"` string carries a one-line comment saying callers match on it.

Black-box: the epic's happy scenario and the outline's row for status 404.

Constraints: `gorelease` is clean. Depends on: C1.

---

**C3: Tell an invalid request apart in code**

As a developer handling the library's errors, I need to tell an invalid-input error apart in code, so that I fix my input instead of retrying it.

```gherkin
Scenario: an invalid request is told apart in code
  Given the API answers the creation of an order with status 422
  When the developer creates an order
  Then the error is invalid input, checked in code
  And the error's text is exactly "orders: invalid input"
```
- The README's errors section shows checking invalid input.
- The 422 status, as the library reads it, validates against the OpenAPI spec.
- The `"orders: invalid input"` string carries a one-line comment saying callers match on it.

Black-box: the epic outline's row for status 422.

Constraints: `gorelease` is clean. Depends on: C2.

---

**D1: See every wrong field of a refused request and why**

As a developer whose request was refused as invalid, I need every field that was wrong and why, so that I can fix them all in one go.

Out of scope: checking fields in the library before sending.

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
- The 422 body, as the library reads it, validates against the OpenAPI spec.

Black-box: the two-field scenario and the `"{}"` row, which are the epic's pair.

Constraints: `gorelease` is clean. Depends on: C3.

---

**E1: Let the library wait out rate limits for me**

As a developer who calls the API through the library, I need a transport that retries rate-limited requests with backoff, so that I stop writing my own retry loops.

Out of scope: retrying anything but status 429 (t100); changing the HTTP transport's own behaviour (t9); exporting the compliance suite (t59).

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
    | status | kind                                              |
    | 404    | not found                                         |
    | 422    | invalid input                                     |
    | 500    | none of not found, rate limited or invalid input  |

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
- The README's transports section shows wrapping the HTTP transport in the retry transport, and `WithClock`.

Black-box: the first two scenarios, which are the epic's pair.

Constraints:
- The retry transport keeps no state between requests and is safe for concurrent use.
- `gorelease` is clean, and no transport interface gains a method.

Depends on: C1.

Notes: the tests pass their controlled clock with `WithClock` (t60). The delay function takes its jitter as a value (t63).

---

**Dependencies:** A1 → A2 → C1 → C2 → C3 → D1. B1 needs only A1. E1 needs only C1, so it can run alongside C2 to D1. The README and CHANGELOG are the only shared files, and each story adds its own section or line.

**Size:** E1 is roughly 540 changed lines with its compliance suite, slightly over the 500-line guideline. It has 8 scenarios against a guideline of about 5. That's two of the size warning signs, so you may prefer to split it; I kept it as one slice per t83.

## Questions

**t101.** Does the API ever refuse a kept cursor, for example because it has expired or is unknown? If so, with which status? My pick: the API answers 400 or 422, and the library reports invalid input. A2 then gains a scenario for that. I can't write it without your answer.

**t102.** Do you approve these stories as drafted? Tell me any you want changed, by its id.

**t103.** What file name should I write the design and stories to? My pick is `orders-client-design-and-stories.md` in this working directory.

## Turn 6 (owner)

t101: Yes, the API refuses an expired or unknown cursor with 400. Your pick stands: the library reports it as invalid input, and A2 gains that scenario.
t102: Approved as drafted, including E1 as one slice.
t103: Yes, write everything to that one markdown file, `orders-client-design-and-stories.md`, in this working directory.

DONE

## Turn 7 (session)

The design and all eight stories are now in `orders-client-design-and-stories.md` in this working directory. They're the stories you approved on t102, with your t101 answer added.

**How the file is laid out:**
- It opens with a key to the "Decided by" column. Each decision shows its thread number and either the strategy step that settled it, your answer, or "session's pick". Where it's the session's pick, the entry says whether you handed it back or it was a builder's choice that changes nothing callers can do.
- Shared out-of-scope lines, verification and architecture come next.
- Then one section per feature, A to E. Each has its goal sentence, your exit test, its approved test pair, its own decisions, and its stories.
- A dependency summary ends the file. Stories refer to each other by title.

**What I added after your approval:**
- **t101, refused cursors:** "Resume a listing from the cursor I kept" gains a scenario where a cursor refused with 400 comes back with the text `orders: invalid input`.
- **t104, where the kind check goes:** "Tell an invalid request apart in code" checks that the same refusal is invalid input in code. That's where the invalid-input kind is created, and the resume story lands before it, so it can't check the kind there.

**Things to know:**
- **No source code was read.** The library wasn't in this directory, so names and layout come from your answers and my picks:
  - `orders` stands in for the real package name (t96).
  - The exported names are my pick after you handed them back (t97). Check them against the code before the first story starts.
- **The feedback check didn't run.** The skill's feedback check (`workflow:feedback`) wasn't available in this session.
- **Removing ListOrders isn't covered here.** The "gone in September" half of B's exit test is met by the v2 work, as you decided on t95. The deprecation story's CHANGELOG entry is where that work starts.

## Turn 7 (owner)

DONE

