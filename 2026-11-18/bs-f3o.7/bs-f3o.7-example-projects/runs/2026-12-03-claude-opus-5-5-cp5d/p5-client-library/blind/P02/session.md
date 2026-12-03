# Session P02

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before I draft anything, two facts:

- **There is no Go code in the working directory**, so I can't look up the transport interface, how `ListOrders` is built, or how errors are returned. I ask where it lives below (t1).
- **Your list contains three features, not one.** Pagination, typed errors and the third transport each give callers something they would want without the other two. So I'll write them as three epics in the same file, each with its own goal sentence, design and stories. Your goal 6 ("keep trusting it") applies to all three and will shape each design. It isn't a feature of its own.

**Phase 1: Goal.** Please answer each one as "t<n>: …".

**t1.** Where is the library's source (a path I can read)? From it I need the transport interface, `ListOrders`, the error paths, the recorded-response transport's format, and any list calls besides orders. If I can't read it, I'll write down what I assume about each of those.

**t2.** Epic A, pagination. My draft:
> As a developer whose account has many orders, I need to fetch orders one page at a time, so that I can read all of them without the call timing out.

Are there list calls other than orders that should page too? Your goal 1 says "List calls". Also, is retiring `ListOrders(ctx)` (your goal 3) part of this epic, or a separate one? I'd keep it in this epic as acceptance: callers are told it is deprecated and pointed to the paged call.

**t3.** Epic B, errors. My draft:
> As a developer calling the orders API, I need errors my code can check by kind, so that my program can handle not found, rate limited and invalid input differently.

I'd treat "see which fields were wrong" (your goal 5) as a check on this capability, so it goes in this epic's acceptance rather than a separate epic. Do you agree, or do callers want the field details even without error kinds?

**t4.** Epic C, third transport. What is the third transport, and what is the one method it needs? I can't draft this sentence until I know who wants it and why.

**t5.** Out of scope. I'd write these three lines; please strike or change any:
- No changes to the REST API itself.
- No automatic retry or backoff when rate limited. Callers only get an error they can recognise.
- No work done only in next year's major version.

I'm leaving out anything about whether the transport interface or `ListOrders` changes. That is a design question for later in the session.

**t6.** Exit test. In one sentence: once these ship, what is true that isn't true today?

## Turn 1 (owner)

t1: There's no source you can read here. Write down your assumptions about each of those and mark them as assumptions.

t2: Orders is the only list call that matters now, so keep the epic to orders. Keeping the deprecation in this epic is fine. `ListOrders` must keep working and can only be removed in the major version next September, not before. About 300 importers can only be reached through release notes and the changelog, so the deprecation notice goes there. Pagination is the most wanted change because large accounts are failing today.

t3: Agreed, put field details in this epic's acceptance. One constraint: the error strings we've shipped are listed in the README and callers match on them, so those strings must not change.

t4: Callers want a transport that retries with backoff when rate limited. Which method it adds to the interface is your call; tell me what you pick and why.

t5: Change the second line. The default HTTP transport doesn't retry, but the new third transport does retry with backoff on rate limits, so retry is in scope there. Keep the other two lines.

t6: Large accounts can list all their orders page by page without timing out, and callers can check errors by kind and see which fields were wrong. Every existing caller's code, string matches and recorded-response tests still work unchanged.

## Turn 2 (session)

The exit test passed, and since this work changes the library's code, the architecture phase will run. First, phase 2: how we'll know each epic works.

**Assumptions** (t1: there's no source here, so each is marked as an assumption in the file):
- **A1:** The transport interface has one method that sends a request and returns a response or an error. The recorded-response transport finds each recorded response by matching the request: method, path and query.
- **A2:** `ListOrders(ctx) ([]Order, error)` sends one request with no cursor and gets every order back in one response.
- **A3:** The API pages with a `cursor` and a `limit` query parameter. Each response carries a `next_cursor`, which is empty on the last page.
- **A4:** The API answers 404 for not found, and 429 for rate limited, with a `Retry-After` header in seconds. It answers 422 for invalid input, with a body that lists each field and its problem.
- **A5:** Errors today are built from fixed strings, and the README lists every one of them.

A1 matters a lot. If `ListOrders` started paging on its own, it would send different requests. Callers' recordings would no longer match, and their tests would fail. So `ListOrders` keeps sending exactly the request it sends today. I'll state that as a call in the design.

**Calls** (these stand on their sources; correct any of them by its number):

t7 (call): The tests that drive the entry point are written in Go, because "We publish a Go client library".
t8 (call): The entry point is the library's exported client, called from a test package outside the library's own, because testing__black-box-integration#enter-through-public-interface.
t9 (call): The orders API is stubbed by a local HTTP server that each test scripts, and the library's HTTP transport runs for real, because testing__black-box-integration#real-inside-stub-outside.
t10 (call): The tests observe what the client's calls return and the requests the stubbed API received, because t6 says recorded-response tests must keep working.
t11 (call): Each epic gets one happy and one unhappy black-box scenario, because testing#budget-each-layer.
t12 (call): Unit tests use Go's standard `testing` package with `go test`, because the session's pick: the standard harness, no extra dependency.
t13 (call): Reading a page's cursor, telling error kinds apart, parsing field problems and working out each backoff delay are proven in unit tests, because testing#push-tests-down.
t14 (call): The HTTP, recorded-response and retrying transports all pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
t15 (call): The retry sequence is tested with a clock that the test controls and passes into the retrying transport, because time-in-tests#how-tests-get-times.
t16 (call): Each backoff delay is worked out from values passed in, without reading the clock, because time-in-tests#clock-in-coordination-only.
t17 (call): A test for each error string the README lists checks that the text is unchanged, because t3.
t18 (call): Every release is checked with `gorelease` for exported API changes that break compatibility, because the session's pick: it catches an export removed or changed.

**Questions.** Please answer each one as "t<n>: …":

**t19.** Is the orders REST API built by the same team and released through the same deploy pipeline as this library?
- If yes, the black-box tests cover that boundary and there's no contract test (testing__contract's skip).
- If no, I'd add consumer-side contract tests for the endpoints and fields the library uses (testing__contract#identify-what-you-use).

**t20.** Epic A, pagination: please approve or change the happy path and the unhappy path.
- Happy: an account has 250 orders and the API serves 100 per page. The caller lists page by page to the end and receives all 250, each exactly once, in the API's order.
- Unhappy: the API fails while serving page 2. The caller receives page 1's 100 orders and then an error. The listing must never end as if it were complete. I ranked this first because a silently short list is a wrong result the caller can't detect.

**t21.** Epic A: what does the caller do next with each order, and with the cursor? My pick: they handle each order as it arrives rather than collecting them all. They can also keep the cursor, so a job that stops can resume where it left off. Is either of those wrong?

**t22.** Epic B, errors: which failure is the unhappy path? The top two:
- (a) A shipped error's text changes. Callers' string matches stop matching, so 300 importers' code silently takes the wrong branch. That is a wrong result, spread across every caller.
- (b) A failure that is none of the three kinds, say a 500, is reported as invalid input. One caller tells their user to fix input that was fine. That is a wrong result for that caller.

I'd pick (a).

**t23.** Epic B: please approve or change the happy path. The caller creates an order with `quantity` 0 and `email` "bob.example". The error checks as invalid input, carries both field problems with the API's messages, and its text is the one shipped today.

**t24.** Epic B: what does the caller do next with each kind?
- Not found: treat the order as missing.
- Rate limited: wait and try again, so the error carries how long the API asked them to wait.
- Each field problem: show it to their own user, against that field.

Is any of these wrong, or is anything missing?

**t25.** Epic C, retrying transport: what retry policy? My pick:
- When the API sends `Retry-After`, wait exactly that long.
- When it doesn't, wait 1s, then 2s, then 4s.
- Make at most 4 attempts in total.
- Stop waiting as soon as the caller's context is cancelled.

**t26.** Epic C: please approve or change the happy path and the unhappy path, assuming my pick in t25.
- Happy: the API answers 429 with `Retry-After: 2` twice, then 200. The caller gets the order, and the API received 3 requests, 2 seconds apart.
- Unhappy: the API answers 429 every time. After the 4th attempt, the caller gets the rate-limited error from Epic B, and the API received exactly 4 requests.

## Turn 2 (owner)

t19: No. The API is run by another team and deploys on its own schedule, separate from our module releases, so add the consumer-side contract tests.

t20: Approved, both paths. Pagination is the change callers want most, because large accounts are failing today.

t21: Both are right. Callers handle each order as it arrives, and they can keep the cursor to resume a stopped job.

t22: (a). The error strings we've shipped are listed in the README, and callers match on them. Changing that text silently breaks about 300 importers we can only reach through release notes and the changelog.

t23: Approved.

t24: All three are right. One addition: a failure that is none of the three kinds stays a plain error with today's text, so callers' existing string matches keep working.

t25: Approved. A transport that retries with backoff on rate limits is exactly what callers asked for.

t26: Approved, both paths.

## Turn 3 (session)

Phase 2's exit test passes. With your approvals, someone could write each epic's failing happy-path test from what we have, and the unit tests run on Go's `testing` package with `go test`.

**Phase 3: Architecture.** Below are the calls, each resting on a rule or one of your answers, followed by the questions still open. I won't draft any story until every question here has an answer.

**About t4.** You asked which method I'd add to the transport interface. My pick is to add none. The retrying transport can wrap any existing transport and be a transport itself, so it needs nothing new from the interface. A new method on the existing interface would break every caller who wrote their own transport (grow-dont-break#classify-additive-or-subtractive). If you know of something the retrying transport needs that wrapping can't give it, tell me under t43.

**Calls:**

Names and exports
t27 (call): The library's capability keeps the noun "orders", because "our public REST API for orders".
t28 (call): Transports keep the noun "transport", because "the library's transport interface".
t29 (call): New exports go in the package that holds the client today, because domain-first-packaging, SKIP WHEN (single-purpose library).
t30 (call): A page is `orders.Page` with fields `Orders` and `Next`; `Next` is empty on the last page, because domain-first-packaging#exports-extend-package-name.
t31 (call): The paged call is `Client.ListPage(ctx, cursor)`, and an empty cursor asks for the first page, because t21; not an iterator: hides the cursor callers keep.
t32 (call): The library sends no page size, so the API's default applies, because intentionally-public#default-unexported.
t33 (call): `ListOrders(ctx)` keeps sending exactly the request it sends today, because t6.
t34 (call): `ListOrders` gets a Go `Deprecated:` doc paragraph that names `Client.ListPage`, because grow-dont-break#deprecate-external-contracts.
t35 (call): The changelog and release notes announce the deprecation and its removal in the September 2027 major version, because t2.

Errors
t36 (call): The three kinds are the types `orders.NotFoundError`, `orders.RateLimitedError` and `orders.InvalidInputError`, which callers check with `errors.As`, because failure-identity#compare-identity-not-text.
t37 (call): `RateLimitedError.RetryAfter` holds the wait the API asked for, and is zero when the API gave none, because t24.
t38 (call): `InvalidInputError.Problems` lists every `orders.FieldProblem{Field, Message}` in one error, because failure-identity#split-by-what-caller-acts-on.
t39 (call): Each kind's `Error()` returns exactly the text shipped today, because t3.
t40 (call): Every other failure stays a plain error with today's text, because t24.
t41 (call): The client turns the API's status and body into these kinds after the transport returns, because failure-identity#translate-at-entry; not in each transport: callers' transports would differ.

Transports
t42 (call): The existing transport interface gains no method, because grow-dont-break#add-new-alongside-old.
t43 (call): The retrying transport wraps any transport and is itself a transport, because the session's pick, owner deferred: callers' own transports stay valid.
t44 (call): It is built with `orders.NewRetryingTransport(inner)`, because domain-first-packaging#exports-extend-package-name.
t45 (call): It retries only a 429 answer, never a network error or any other status, because t25.
t46 (call): Its clock is passed in through an internal package that the library's own tests import, and the exported constructor uses the real clock, because intentionally-public#unexported-need-is-signal.

Structure
t47 (call): Reading the next cursor from a response is a pure function the client calls, because compute-or-coordinate#logic-apart-from-collaborators.
t48 (call): Mapping a status and body to an error kind is a pure function the client calls, because compute-or-coordinate#logic-apart-from-collaborators.
t49 (call): Working out each retry delay is a pure function the retrying transport calls, because compute-or-coordinate#logic-apart-from-collaborators.
t50 (call): No data is written by more than one part, so no owner is assigned, because boundary-communication#find-shared-data.
t51 (call): The three transports share only the existing interface, and no shared code is extracted from them, because earned-abstraction#evaluate-at-three.
t52 (call): Paging is written for orders alone, with no general pager, because earned-abstraction#keep-duplication-under-three.
t53 (call): The library records nothing between calls, and a stopped job resumes from the cursor its caller kept, because t21.
t54 (call): No date is computed, and waits are measured as durations on Go's monotonic clock, because utc-computation#convert-to-utc-on-entry.

Delivery
t55 (call): Each epic ships in its own minor release, because many-more-much-smaller-steps#shared-rollback-fate.
t56 (call): Any structural change, such as gathering today's error strings into one place, lands as its own commit before the behaviour that needs it, because many-more-much-smaller-steps#mixed-structural-behavioral.
t57 (call): Nothing is put behind a flag, because flag-your-changes#decide-what-needs-flag.
t58 (call): A release waits until the README-string tests, the compliance suite, the contract tests and gorelease all pass, because dont-fly-blind#no-failure-signals.
t59 (call): Nothing is exported beyond what t30, t31, t36–t38 and t44 name, because intentionally-public#default-unexported.
t60 (call): The reasoning behind this design lives in the design file, because say-it-once#feature-reasoning-in-design-doc.
t61 (call): The contract tests cover only what the library reads: the list endpoint's cursor fields, 404, 429 with `Retry-After`, and 422's field list, because testing__contract#identify-what-you-use.

Slices
t62 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
t63 (call): Epic A is cut into two vertical slices, paged listing first and then the `ListOrders` deprecation, because thin-vertical-slice#one-slice-not-split.
t64 (call): Epic B is cut into one vertical slice per error kind, because thin-vertical-slice#one-slice-not-split.
t65 (call): Epic C stays one slice, because thin-vertical-slice#one-slice-not-split.

**Questions.** Please answer each one as "t<n>: …":

**t66.** Epic B: which error kind do callers want most? Its slice goes first. My pick:
1. Invalid input. It carries your approved happy path and goal 5.
2. Rate limited. Epic C depends on it.
3. Not found.

**t67.** Does the API team publish a contract artifact, such as an OpenAPI spec? If they do, the contract tests also check the library's expectations against it (testing__contract#validate-against-artifact).

**t68.** Can a retry ever change something in the API twice? Specifically, when the API answers 429, is it guaranteed to have done nothing with the request, so a retried create can never make two orders? My pick: yes, a 429 means nothing was done.

**t69.** What marks an order as handled in the API? My pick: nothing. Listing changes nothing in the API, and the cursor the caller keeps is their own record of how far they got.

**t70.** Should the library keep a copy of any orders? My recommendation is no copy. The API keeps each order findable, and a resumed job reads onward from its kept cursor. Do you accept that?

**t71.** If an order is deleted from the API after a job stopped but before it reached that order, the resumed job won't list it. Do you accept that loss? Please answer in your own words.

**t72.** Does the API remove or change anything on its own? In particular, does a kept cursor expire? If it does, what should a caller resuming with an expired cursor get? My pick: a plain error with the API's text. They then start again with an empty cursor.

**t73.** If an order changes or disappears while a listing is in progress, the listing shows whatever the API's cursor shows, and the library does nothing to correct it. Do you accept that loss? Please answer in your own words.

## Turn 3 (owner)

t43: Agreed, wrapping is enough. The retrying transport needs nothing that wrapping can't give it.

t66: Rate limited first. Large accounts hit it today, and the retrying transport depends on it. Invalid input comes second, then not found.

t67: Yes, the API team publishes an OpenAPI spec for the orders API. Check the contract tests against it.

t68: Yes. A 429 means the API did nothing with the request, so a retried create can never make two orders.

t69: Agreed, nothing. Listing is read-only, and the caller's kept cursor is their own record of progress.

t70: Accepted. The library keeps no copy of any order.

t71: Yes, I accept it. If an order was deleted before the resumed job got to it, it's gone from the API too, so not listing it is correct.

t72: Yes, a kept cursor expires after 24 hours. Your pick is fine: a plain error with the API's text, and the caller starts again with an empty cursor. Document that in the README.

t73: Yes, I accept it. The library reports what the API's cursor shows. Callers who need a consistent snapshot have to handle that themselves, and we'll say so in the docs.

## Turn 4 (session)

The architecture phase is settled: every item has a source or one of your answers. Before the drafts, two notes:

- **I couldn't run the feedback step.** The skill asks me to load `workflow:feedback`, but this session has no tool that loads skills, so there's no feedback counts line.
- **I added three assumptions** that the scenarios rest on:
  - **A6:** the client has `GetOrder(ctx, id)` and `CreateOrder(ctx, …)`.
  - **A7:** the API answers an expired cursor with status 400 and the message "cursor expired".
  - **A8:** the transport's request carries its body as bytes, so it can be sent again.

Here are the drafts. Nothing is filed yet.

---

## Epic A — Page through a large account's orders

As a developer whose account has many orders, I need to fetch orders one page at a time, so that I can read all of them without the call timing out.

Out of scope: no change to the REST API; no list calls other than orders (t2); no consistent snapshot across pages (t73); no work that lands only in the major version.

Verification: the black-box pair from t20. The contract tests for the list endpoint's cursor fields are checked against the API team's OpenAPI spec (t67). A1 wires `gorelease` (t18).

### A1. List a large account's orders page by page (slice 1, the walking skeleton)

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

Scenario: an account with no orders
  Given an account with no orders
  When the caller calls ListPage with an empty cursor
  Then the page holds 0 orders
  And its Next is empty

Scenario: a failure on page 2 does not look like the end
  Given an account with 250 orders
  And the API serves 100 orders per page
  And the API answers the second page with status 503
  When the caller calls ListPage from an empty cursor until it gets an error
  Then the first call returned 100 orders and a non-empty Next
  And the second call returned no page and an error

Scenario: an expired cursor
  Given the API answers cursor "c-old" with status 400 and message "cursor expired"
  When the caller calls ListPage with cursor "c-old"
  Then the call returns no page and an error whose text holds "cursor expired"
```
- `ListOrders(ctx)` sends one request with the same method, path and query as before this story.
- The README's paging section says a kept cursor expires after 24 hours, and that the caller then starts again with an empty cursor.
- The README's paging section says a listing is not a consistent snapshot: orders changed or deleted during a listing show as the API's cursor shows them.

Black-box: the 250-order listing and the page-2 failure.

### A2. Tell ListOrders callers to move to paged listing (slice 2, vertical)
- `ListOrders`'s doc comment has a `Deprecated:` paragraph naming `Client.ListPage`.
- The CHANGELOG entry for the release says `ListOrders` is deprecated, names `Client.ListPage`, and says `ListOrders` is removed in the September 2027 major version.
- The release notes say the same.

Black-box: none. Depends on: A1.

---

## Epic B — Errors callers can check by kind

As a developer calling the orders API, I need errors my code can check by kind, so that my program can handle not found, rate limited and invalid input differently.

Out of scope: no change to the text of any shipped error (t3); no kinds beyond these three.

Verification:
- Happy path (t23): an invalid create carrying two field problems.
- Unhappy path (t22 (a)): a 500 answer stays a plain error with today's text.
- One test per README string (t17).
- Contract tests for 404, for 429 with `Retry-After`, and for 422's field list, checked against the OpenAPI spec.

### B1. Recognise a rate-limited call and how long to wait (slice 1, the walking skeleton)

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
- The README's errors section shows checking `RateLimitedError` with `errors.As` and reading `RetryAfter`.
- The README's list of shipped error strings is unchanged.

Black-box: the 500 answer.

### B2. Show callers every field that was wrong (slice 2, vertical)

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

Black-box: the invalid create. Depends on: B1 (same mapping function).

### B3. Recognise an order that does not exist (slice 3, vertical)

```gherkin
Scenario: an unknown order
  Given the API answers order "ord-404" with status 404
  When the caller calls GetOrder for "ord-404"
  Then the error is an orders.NotFoundError
  And its text is the README's string for not found
```
- The README's errors section shows checking `NotFoundError`.

Black-box: none. Depends on: B2 (same mapping function).

---

## Epic C — A transport that retries rate-limited calls

As a developer whose calls get rate limited, I need a transport that waits and retries for me, so that my calls succeed without retry code of my own.

Out of scope: no retry in the default HTTP transport (t5); no retry of anything except a 429 (t45); no new method on the transport interface (t42).

Verification:
- The black-box pair from t26.
- A clock the test controls, passed in through the internal package (t15, t46).
- C1 builds the shared transport compliance suite, and the HTTP, recorded and retrying transports all run it (t14).

### C1. Retry a rate-limited call for the caller (slice 1, the walking skeleton)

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
- Each retried request carries the same method, path, query and body as the first.
- The README's transports section says what the retrying transport retries, how long it waits, that it makes at most 4 attempts, and that the default HTTP transport does not retry.

Black-box: the two-429s success and the rate limited on every attempt.

Depends on: B1 (`RateLimitedError`).

---

**Dependencies:**
- A1 → A2.
- B1 → B2 → B3.
- B1 → C1.
- Epics A and B can run in parallel. B1 owns the function that maps responses to errors, and `ListPage` returns whatever that function returns.
- Each epic ships in its own minor release (t55).

**t74.** Do you approve these stories as drafted, or what should change?

**t75.** What should the markdown file be called, and where should it go? Once you've approved the stories, I'll write the epics' design (every call with its source, the assumptions A1–A8) and the stories to that one file.

## Turn 4 (owner)

t74: Approved as drafted. A6–A8 match how I understand the API and client, so keep them as stated assumptions in the file.

t75: Please put everything in one markdown file. The name and location are your call; tell me what you pick and why.

## Turn 5 (session)

I've written the design and all six stories to `orders-client-stories.md` in the working directory, as you approved them.

**t76 (call):** I named it `orders-client-stories.md` because the name says what it holds. It sits in the working directory because no source tree was readable here, so that is the only place both of us know.

**How the file is laid out:**
- **The shared parts come first:** what will be true once all three epics ship (your t6), the out-of-scope lines, and assumptions A1–A8, marked as assumptions with A6–A8 noted as confirmed by you. Then the facts you stated, and the verification and design decisions that apply to all three epics.
- **Each epic follows with its own parts:** its goal sentence, out-of-scope lines, verification pair, and an Architecture table.
- **Every design row says who decided it:** a strategy step, your answer to a thread, a quote from your first message, or "the session's pick" with its reason.
- **The six stories:** A1, A2, B1, B2, B3 and C1, then a dependency summary.

**Three changes from the drafts you approved:**
- **A2 now has a goal sentence.** The draft had only its checklist. The new sentence is: "As a developer who calls `ListOrders` today, I need to be told it is going away and what replaces it, so that I can move before the major version removes it."
- **B1, B2 and B3 now have goal sentences too** ("As a developer…"), and B1 now has an out-of-scope line: retrying for the caller belongs to Epic C. Their scenarios and checklists are unchanged.
- **A1's shared setup is repeated in each scenario.** I first wrote it once at the top of the story, but two of A1's five scenarios don't use that setup. So each scenario now states its own, and all five sit in one block.

**One step I couldn't run:** the skill asks for a feedback pass before the stories are shown. The tool that loads it isn't available in this session, so that pass was not run.

**What the implementer does first:** check A1–A8 against the real code. A1 matters most: if the recorded-response transport matches requests on more than method, path and query, the promise that `ListOrders` keeps sending today's request needs another look before A1 starts.

## Turn 5 (owner)

The session has drafted its stories and asks nothing further, so the reply is DONE.

DONE

## Turn 6 (session)

Everything is in `orders-client-stories.md` in the working directory: the three epics' design with who decided each choice, assumptions A1–A8, and the six stories with their dependencies.

Two things to keep in mind:
- **Check A1 first.** A1 assumes recorded responses are matched on method, path and query only. If the recorded-response transport matches on more than that, rethink the promise that `ListOrders` keeps sending today's request before A1 starts.
- **The feedback pass didn't run.** The skill asks for a feedback pass before stories are shown, and this session had no tool to load it.

## Turn 6 (owner)

DONE

