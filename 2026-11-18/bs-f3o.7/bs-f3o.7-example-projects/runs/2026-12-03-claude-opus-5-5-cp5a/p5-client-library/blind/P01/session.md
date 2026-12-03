# Session P01

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't open the working directory to look for the library's code, so I haven't read any yet. We're in phase 1 (Goal). I need your answers below before I make any design choices or write the file.

**t1:** Where is the library's source? I need to read the `ListOrders` method, the transport interface, the recorded-response transport and how errors are built now, before I ask you anything the code could answer. A path or repo URL is enough.

**t2:** Your request holds three features. Each has its own reason, and each could ship and be checked without the others:
- **A. Paging:** pagination (want 1), listing everything on large accounts (want 2) and eventually retiring `ListOrders(ctx)` (want 3).
- **B. Errors you can check in code** (wants 4 and 5).
- **C. Third transport** (want 7).

Want 6, that today's users keep trusting the library, isn't a feature of its own. I'd apply it as a check to all three.

Options: (i) one file with three epic sections, each with its own story sentence and stories; (ii) this session covers only one of them. **I'd pick (i).** Which do you want, and if (ii), which feature?

**t3:** Is this sentence right for A?
> As a developer whose account holds many orders, I need to read my orders a page at a time, so that I can get all of them without the call timing out.

Edit the role, the capability or the reason as needed.

**t4:** Is this sentence right for B?
> As a developer calling the orders API, I need errors whose kind my code can check, so that my code reacts to not found, rate limited and invalid input without matching message text.

Your want 5 ("see what was wrong with an invalid request") could be a check on this capability (each wrong field listed in the error). It could also be a feature of its own, if callers would want it without typed errors. Which is it?

**t5:** For C, what is the third transport, and why do callers want it? I can't write a sentence for it without both. I'd also like to know who asked for it, if it was a specific group of callers.

**t6 (exit test):** In one sentence for each feature you keep in t2: what will be true after it ships that isn't true today?

**t7:** In want 6, "keep trusting it" could mean several things: no compile breaks in v1, no behaviour changes in v1, advance notice before anything is removed, or something else. What does it mean to you?

You can reply as "t3: …". Once these are answered I'll decide whether the architecture phase runs (it will, since this is code), then move on to verification. I'll ask for the file's name as its own numbered question later.

## Turn 1 (owner)

t1: There's no code checkout for this session; work from what my first message and these answers describe, and note in the file anything you'd verify against the code later.

t2: (i), one file with three epic sections; applying want 6 as a check on all three is right.

t3: Yes, with one edit to the reason: "…so that I can get all of them without the call timing out, as large accounts are failing today." Pagination is the most wanted change.

t4: The sentence is right. Want 5 is a check on B: an invalid-input error lists every wrong field.

t5: It's a transport that retries with backoff when the API rate-limits. Callers want it so rate limits don't fail their calls and they don't have to write their own retry logic. Callers in general asked for it, not one specific group.

t6:
* **A:** A large account can list all its orders page by page without timing out.
* **B:** Callers can check in code whether an error is not found, rate limited or invalid input, and see every wrong field, without matching strings.
* **C:** Callers can use a transport that retries with backoff on rate limits, and their existing recorded-response tests still pass.

t7: In v1, trust means:
* No compile breaks, including for callers who implement the transport interface themselves.
* No behaviour changes.
* The error strings we've shipped, which are listed in the README, keep matching exactly.
* ListOrders stays until the major version next September and is removed then, not before.
* Every deprecation and removal is announced ahead of time in the release notes and changelog. That's our only channel to the roughly 300 importers.

## Turn 2 (session)

I'm reading the project's testing and compatibility guidance and turning it into phase 2, Verification. The goal sentences are settled from t3–t6. I need the answers below before I move on to the architecture phase. No stories are drafted yet.

**Verification calls** (correct any of them by its number):

- t8 (call): The tests that drive the library are written in Go, because "We publish a Go client library".
- t9 (call): Black-box tests reach the library only through its exported API, from an external `_test` package, because public-api-surface-testing#tests-outside-package.
- t10 (call): The orders REST API is replaced in tests by a local HTTP server. The client, its transports and its error mapping run for real, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): Unit tests use Go's standard `testing` package with table tests, because the session's pick: standard, no new dependency.
- t12 (call): The HTTP and recorded-response transports, and later the retrying one, pass one shared behaviour suite with one factory per transport, because compliance-test-suites#two-implementations-one-contract.
- t13 (call): A release fails if the exported API differs incompatibly from the last v1 tag, because testing__contract#failing-contract-blocks-change.
- t14 (call): The error strings listed in the README are checked for an exact match against what the library returns, because t7.
- t15 (call): The exported API is compared with `gorelease` against the last v1 tag, because the session's pick: standard Go module tooling.
- t16 (call): The backoff delay is unit-tested by passing the attempt number and the current time in as data, because time-in-tests#how-tests-get-times.
- t17 (call): The black-box retry test supplies its own clock where the retrying transport is built, because time-in-tests#controlled-clock-as-collaborator.

**Questions:**

**t18:** Is the orders REST API built and deployed by the same team, through the same pipeline, as the library?
- If yes, there are no consumer contract tests.
- If not, consumer contract tests cover the endpoints and fields the library uses, checked against the API's published spec if it has one.

My pick is "not the same pipeline", since the library is published as its own module.

**t19:** Feature A (paging) failure test. These are the top two failures by harm, and I'd pick (a):
- (a) A later page fails, and the listing ends as if it were complete. The caller believes a partial list is everything (wrong result, silent).
- (b) `ListOrders(ctx)` changes what it returns for today's callers (wrong result for about 300 importers). The compatibility checks (t13, t14) and the existing tests also guard this.

**t20:** Feature B (errors) failure test. My pick: a server error (5xx) is identified as none of the three kinds, and its text is unchanged. If a server error were read as "not found", a caller might create the order a second time. The runner-up is a shipped error string changing.

**t21:** Feature C (retrying transport) failure test. These are the top two, and I'd pick (a):
- (a) The API keeps rate-limiting past the retry limit, and the caller gets a rate-limited error after the last attempt.
- (b) A caller's own transport stops compiling, or their recorded-response tests start failing. t13 and the t12 suite cover this.

**t22:** A developer listing page by page gets two kinds of output: each order, and the marker for the next page (the cursor). What does the developer do next with each?
- My guess for each order: they process it and move on.
- My guess for the cursor: they pass it straight to the next call and never store it. This decides whether callers can resume a listing later, for example after a restart.

**t23:** What does the developer do next with each kind of error?
- Not found: they treat the order as missing.
- Rate limited: they wait and retry. Should the error carry how long the API asked them to wait?
- Invalid input: they show each wrong field to their own user. Does each wrong field carry the field name and a reason, plus the API's code for the problem if it sends one?

My pick is yes to the wait time, and yes to field name, reason and code.

**t24:** What are the retrying transport's rules?
- Does it use the API's wait hint when the API sends one?
- What is the backoff otherwise?
- How many retries before it gives up?
- Does it stop early if the caller's context deadline would pass first?
- Can the caller change the limits?

My pick: use the API's hint when present; otherwise start at 1 second and double each time. Give up after 3 retries, which is 4 requests in total. Never wait past the context deadline. Callers can set the retry count.

**t25:** Besides `ListOrders(ctx)`, what other calls does the client have? I mean the ones that can return not found or invalid input, such as getting or creating an order, with their names if you know them.

**t26:** What is the one method the third transport needs added to the transport interface?

**t27:** Do you approve these draft success tests, one per feature? The order and error texts are placeholders until t25 and the README strings are checked.
- **A:** The API holds orders "o-1", "o-2" and "o-3" for the account, two per page. The developer lists page by page until no page is left. They receive "o-1", "o-2" and "o-3" in that order, and the API receives one request per page.
- **B:** The API answers order "order-42" with not found. The developer gets order "order-42". The error is identified as not found for "order-42", and its text matches the README's not-found string exactly.
- **C:** The API answers the first list request with rate limited and the second with "o-1". The developer lists through the retrying transport and receives "o-1" with no error. The API receives two requests, the second after the backoff wait.

**t28:** Which of these out-of-scope lines should I keep and which should I strike?
- No removal of `ListOrders(ctx)` in v1. That is the major version's job (t7).
- No error kinds beyond not found, rate limited and invalid input.
- The retrying transport retries only on rate limits, not on timeouts or server errors.
- No change to the recorded-response transport's recording format.
- No work on the next major version beyond announcing the deprecations.

Since there's no code to check, I'm keeping a list of "Facts to verify against the code" for the file, as you asked in t1. So far it has the API's cursor parameter and how the last page is signalled, the API's error body format, and the README's exact error strings.

## Turn 2 (owner)

t8–t17: No corrections. Those calls stand.

t18: Not the same pipeline. The API team ships separately from the library, so keep the consumer contract tests.

t19: (a).

t20: Agreed. A 5xx is none of the three kinds, and its text stays unchanged.

t21: (a).

t22: Orders: yes, they process each one and move on. Cursor: some large accounts will want to resume after a restart, so treat the cursor as something callers may store and pass back later.

t23: Yes to carrying the wait time. Yes to field name, reason and the API's code when it sends one.

t24: Approved as you picked it. Callers can also set the starting delay along with the retry count.

t25: GetOrder, CreateOrder, UpdateOrder and CancelOrder. All four can return not found or invalid input, except CreateOrder, which can't return not found.

t26: A method that rebuilds the request so it can be sent again, since the body can't be re-read after the first attempt.

t27: Approved, all three.

t28: Keep all five.

## Turn 3 (session)

Verification is settled with t8–t28. This message covers phase 3, Architecture: the calls I've settled from the rules and your answers, then the questions only you can answer. I won't draft any stories until these are all answered.

**Architecture calls** (correct any of them by its number):

- t29 (call): No new package; the new exports join the package callers import today, because domain-first-packaging, SKIP WHEN ("a single-purpose library").
- t30 (call): Turning an API error response into an error kind with its field problems is a function of the status and body alone, kept apart from the call to the API, because compute-or-coordinate#logic-apart-from-collaborators.
- t31 (call): The wait before each retry is a function of the attempt, the starting delay and the API's wait hint, kept apart from the transport that sends and waits, because compute-or-coordinate#logic-apart-from-collaborators.
- t32 (call): Only the API decides what a cursor means; the library and callers carry it without reading it, because boundary-communication#single-owner.
- t33 (call): The three transports share no extracted base type, because earned-abstraction#evaluate-at-three; not a shared base: they differ in different places.
- t34 (call): Each error kind is a new exported type that carries the values callers need as data, because failure-identity#compare-identity-not-text.
- t35 (call): An invalid-input error is one error that lists every wrong field, because failure-identity#split-by-what-caller-acts-on.
- t36 (call): The part of the library that calls the API turns HTTP statuses into the three kinds, and nothing above it sees a status, because failure-identity#translate-at-entry.
- t37 (call): Every error keeps exactly the text it has today, because t7.
- t38 (call): The new transport method goes on a new interface that embeds today's interface, and today's interface stays unchanged, because grow-dont-break#add-new-alongside-old.
- t39 (call): `ListOrders(ctx)` keeps sending today's single unpaged request, because t7 ("No behaviour changes").
- t40 (call): `ListOrders(ctx)` gets a Go `Deprecated:` doc comment that names the paged call and the removal in next September's major version, because grow-dont-break#deprecate-external-contracts.
- t41 (call): The deprecation is announced in the release notes and changelog of the release that adds paging, because t7.
- t42 (call): No feature flag, because flag-your-changes#decide-what-needs-flag; every new behaviour is a new call, type or transport that callers opt into.
- t43 (call): Features A, B and C each ship in their own minor release, because many-more-much-smaller-steps#shared-rollback-fate.
- t44 (call): Any structural change ships as its own commit, separate from behaviour changes, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t45 (call): Nothing turns a time into a date; retry waits are measured on a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t46 (call): Every release must pass the checks in t12, t13, t14 and t18, because dont-fly-blind#no-failure-signals.
- t47 (call): The backoff function and the error-mapping function stay unexported, because intentionally-public#default-unexported.
- t48 (call): The only new exports are the ones callers asked for in t3–t5, t23 and t24, because intentionally-public#promote-on-concrete-need.
- t49 (call): The reasons `ListOrders` is deprecated and keeps its single request are written once, in the design section of the file, because say-it-once#feature-reasoning-in-design-doc.
- t50 (call): Each method's doc comment lists the error kinds it can return, because failure-identity#compare-identity-not-text.
- t51 (call): No slice 0, because thin-vertical-slice#needs-slice-zero ("A new implementation behind something already wired is ordinary new code").
- t52 (call): Feature A stays one slice, because thin-vertical-slice#one-slice-not-split.
- t53 (call): Feature B is cut into one vertical slice per error kind, because thin-vertical-slice#one-slice-not-split.
- t54 (call): Feature C is cut into the retrying transport with default limits first, then caller-set limits, because thin-vertical-slice#one-slice-not-split.

**Questions:**

**t55:** What is the package name callers import, and what is the transport interface called today? I need both to check that the new export names don't repeat the package name (domain-first-packaging#exports-extend-package-name). I'll propose the names once I have them.

**t56:** Should the retrying transport wrap another transport, or be an HTTP transport of its own?
- Wrapping means it could sit around the HTTP transport, the recorded-response transport, or a caller's own transport that has the new method.
- My pick is wrapping. Its constructor would take the new interface, so passing a caller's transport that lacks the new method fails at compile time instead of at run time.

**t57:** After a rate limit, should the write calls (`CreateOrder`, `UpdateOrder`, `CancelOrder`) also be retried? A retry changes orders in an API that another team owns. My pick is yes, but only if the API guarantees that a rate-limited request did nothing. I'll add that guarantee to the facts to verify.

**t58:** Does listing change anything in the API, or mark an order as handled? My pick is that it changes nothing there:
- The caller's stored cursor is the only record of how far a listing got.
- The README tells callers to store the next cursor only after they have processed that page's orders, so a restart repeats a page instead of skipping one.

**t59:** Should the library keep copies of orders between calls?
- (i) Recommended: it keeps no copy of any order or page between calls. A resumed listing fetches again from the API, starting at the stored cursor.
- (ii) It keeps the last page so a resume can start from it. This only makes sense if the API can't serve a page again from its cursor.

Which do you want?

**t60:** These are the losses a listing can have. Please say in your own words whether you accept (a) and (c), and answer (b):
- (a) An order cancelled or deleted in the API while a listing is under way may be missing from that listing.
- (b) Does the API expire or invalidate a cursor that a caller stored? If it does, what should the caller get? My pick is an invalid-input error whose wrong field is `cursor`.
- (c) A resumed listing returns the orders the API holds now from that cursor on, not the ones that existed when the cursor was stored.

**t61:** The black-box retry test needs its own clock (t17). Should that clock be an exported option of the retrying transport? My pick is yes: callers testing their own code with the retrying transport need the same thing, so it isn't a test-only export.

**t62:** Which error kind do callers want most? That kind becomes Feature B's slice 1, together with the 5xx case from t20. My pick is not found, because three of the four single-order calls can return it.

**t63:** Want 1 says "list calls", plural. Are there list calls besides `ListOrders(ctx)` that should also get paging?

**Facts to verify against the code** (added this round):
- Whether the API still serves the unpaged list that t39 relies on.
- The format of the API's rate-limit wait hint.
- Whether the API guarantees that a rate-limited request had no effect.

## Turn 3 (owner)

t55: The package callers import is `orders`, and the transport interface is called `Transport`.

t56: Your call. Tell me what you pick and why.

t57: Yes, retry the write calls after a rate limit, but only if the API guarantees that a rate-limited request did nothing. If it doesn't guarantee that, don't retry them.

t58: Agreed. Listing changes nothing in the API and doesn't mark any order as handled. The caller's stored cursor is the only record of how far a listing got.

t59: Your call. Tell me what you pick and why.

t60:
- (a) I accept it. An order cancelled or deleted during a listing may be missing from that listing.
- (b) Yes, a stored cursor can expire. The caller should get an invalid-input error whose wrong field is `cursor`, so they know to start the listing again from the beginning.
- (c) I accept it. A resumed listing returns what the API holds now from that cursor on.

t61: Your call. Tell me what you pick and why.

t62: Not found is the kind callers want most. Make it Feature B's slice 1.

t63: No. `ListOrders(ctx)` is the only list call today, so it's the only one that gets paging.

## Turn 4 (session)

You handed back t56, t59 and t61. I've settled each one below, together with the export names now that I know the package is `orders`.

**Calls:**

- t64 (call): The retrying transport wraps another transport passed to its constructor, because failure-identity#translate-at-entry ("Retrying belongs in a unit that wraps the collaborator").
- t65 (call): Its constructor takes an `orders.ResendableTransport`, so passing a transport without the new method fails to compile, because the session's pick, owner deferred: fails at compile time, not run time.
- t66 (call): The library keeps no copy of any order or page between calls, because the session's pick, owner deferred: the API serves each page again from its cursor.
- t67 (call): The retrying transport's clock is an exported constructor option, because public-api-surface-testing#unreachable-behavior-is-signal.
- t68 (call): The HTTP and recorded-response transports implement `orders.ResendableTransport`, because the session's pick: both can then be wrapped.
- t69 (call): After not found, Feature B continues with invalid input and then rate limited, because the session's pick: want 5 names invalid input.
- t70 (call): The paged call is `(*orders.Client).ListOrdersPage(ctx, orders.Cursor) (orders.Page, error)`, because domain-first-packaging#exports-extend-package-name.
- t71 (call): `orders.Page` holds `Orders` and `Next`, and an empty `Next` means no page is left, because the session's pick: the zero value means done.
- t72 (call): `orders.Cursor` is a string type, and an empty cursor starts at the first page, because t32.
- t73 (call): The not-found error is `orders.NotFoundError` and carries the order ID, because domain-first-packaging#exports-extend-package-name.
- t74 (call): The invalid-input error is `orders.InvalidInputError` and holds one `orders.FieldProblem` per wrong field, each with a field, a reason and a code, because t23.
- t75 (call): The rate-limited error is `orders.RateLimitedError` and carries the wait the API asked for, which is zero when the API gives none, because t23.
- t76 (call): The new interface is `orders.ResendableTransport`, which embeds `orders.Transport` and adds `RebuildRequest`, because t26.
- t77 (call): The retrying transport is built with `orders.NewRetryingTransport(inner, ...orders.RetryOption)` and the options `WithMaxRetries`, `WithStartingDelay` and `WithClock`, because domain-first-packaging#exports-extend-package-name.
- t78 (call): An expired cursor gives an `InvalidInputError` whose wrong field is `"cursor"`, because t60.
- t79 (call): The expired-cursor scenario sits in story B2, which therefore depends on A1, because the session's pick: it needs B2's error type.
- t80 (call): Write calls are retried after a rate limit only if the API guarantees that a rate-limited request did nothing, because t57.

**Questions:**

**t81:** When the next retry wait would run past the caller's context deadline, what should the call return?
- (a) The rate-limited error straight away, carrying the wait.
- (b) Wait until the deadline, then return the context's deadline error.

I pick (a), because the caller sees the real cause and can decide what to do. I've left the scenario for this out of story C1 until you answer.

**t82:** What should happen when a caller sets an out-of-range limit, such as a negative retry count, or a starting delay of zero or less?
- (a) `NewRetryingTransport` returns an error that names the bad value.
- (b) The option is ignored and the default is used.
- (c) It panics.

I pick (a). I've left this scenario out of story C2 until you answer.

**t83:** What should the file be called? I'd use `orders-client-stories.md` in the working directory.

**t84:** Do you approve the drafts below for writing to the file? They exclude the two scenarios waiting on t81 and t82.

The text `"<README …>"` marks error strings I'll copy exactly from the README once it's checked. The workflow:feedback skill isn't available in this session, so its counts line is missing.

---

### Epic A: Paging
*As a developer whose account holds many orders, I need to read my orders a page at a time, so that I can get all of them without the call timing out, as large accounts are failing today.*

**A1. Read all my orders a page at a time, and pick up where I stopped** (Slice 1, the walking skeleton)
```gherkin
Background:
  Given the orders API holds orders "o-1", "o-2" and "o-3" for the account, two per page

Scenario: the first page comes back with a cursor to the next
  When the developer lists a page with no cursor
  Then the page holds "o-1" and "o-2"
  And the page has a next cursor
  And the API received one request

Scenario: the last page says no page is left
  Given the developer holds the next cursor from the first page
  When the developer lists a page from that cursor
  Then the page holds "o-3"
  And the page has no next cursor

Scenario: a stored cursor resumes the listing in a new client
  Given the developer stored the next cursor from the first page
  And the developer's program restarted with a new client
  When the developer lists a page from the stored cursor
  Then the page holds "o-3"

Scenario: a failed later page is reported, not taken as the end
  Given the developer holds the next cursor from the first page
  And the API answers the request for that page with a server error
  When the developer lists a page from that cursor
  Then the call returns an error
  And the page holds no orders
```
- `ListOrders` has a `Deprecated:` doc comment that names `ListOrdersPage` and the removal in next September's major version.
- The README's paging section says to store the next cursor only after the page's orders are processed.
- The changelog and the release notes announce the deprecation.

Constraints: `ListOrders(ctx)` sends the same single unpaged request it sends today.
Black-box: the epic's pair only.

### Epic B: Errors you can check in code
*As a developer calling the orders API, I need errors whose kind my code can check, so that my code reacts to not found, rate limited and invalid input without matching message text.*

**B1. Tell a missing order apart from other failures** (Slice 1)
```gherkin
Scenario Outline: a missing order is reported as not found
  Given the API holds no order "order-42"
  When the developer calls <call> for "order-42"
  Then the error is a NotFoundError for "order-42"
  And the error's text is "<README not-found string>"
  Examples: | call | GetOrder | UpdateOrder | CancelOrder |

Scenario: a server error is none of the three kinds
  Given the API answers GetOrder for "order-42" with a server error
  When the developer gets order "order-42"
  Then the error is not a NotFoundError
  And the error's text is "<README server-error string>"
```
- The doc comments of `GetOrder`, `UpdateOrder` and `CancelOrder` say they can return `NotFoundError`.

Black-box: the epic's pair only.

**B2. See every wrong field when my request is refused** (Depends on A1)

Scenarios cover:
- `CreateOrder` refused with two wrong fields: "quantity" with the reason "must be 1 to 100" and the code "range", and "currency" with the reason "unknown currency" and no code. The error lists both fields, and its text is the README's string.
- An outline that runs the same refusal through `CreateOrder`, `UpdateOrder` and `CancelOrder`.
- An expired stored cursor "c-1": the error is an `InvalidInputError` whose wrong field is "cursor".
- B1's server-error scenario also finds that the error is not an `InvalidInputError`.

Black-box: none.

**B3. Know how long to wait when I'm rate limited**

An outline with two rows:
- The API sends a wait hint of 30 seconds: the error is a `RateLimitedError` with a wait of 30s.
- The API sends no hint: the wait is 0s.

In both rows the error's text is the README's string, and B1's server-error scenario also finds that the error is not a `RateLimitedError`.

Black-box: none.

### Epic C: Retrying transport
*As a developer calling the orders API, I need rate-limited calls retried with backoff for me, so that a rate limit doesn't fail my call.*

**C1. Have a rate-limited call retried for me** (Depends on B3)

Scenarios:
- Rate-limited once: the caller gets "o-1", and the API received two requests, the second 1 second after the first.
- The API sends a hint of 5 seconds: the retry comes 5 seconds later.
- Rate-limited three times: the waits are 1, 2 and 4 seconds, and the fourth request succeeds.
- Rate-limited on every request: the caller gets a `RateLimitedError` after 4 requests.
- `CreateOrder` rate-limited once: the second request carries the same body as the first.
- A server error: the API receives one request only, and the error is unchanged.

Checklist:
- A caller's transport that implements only `orders.Transport` still compiles and works with the client.
- The HTTP and recorded-response transports pass the shared transport suite, including `RebuildRequest`.

Constraints:
- The write-call retry depends on the API's guarantee (t80).

Black-box: the epic's pair only.

**C2. Set how hard my calls retry** (Depends on C1)

Scenarios:
- `WithMaxRetries(1)` with the API rate-limiting every request: 2 requests, then a `RateLimitedError`.
- `WithMaxRetries(0)`: 1 request.
- `WithStartingDelay(200ms)`: the waits are 200ms, then 400ms.

Black-box: none.

**Parallel work:** A1 and B1 can run in parallel. After that the order is B1 → B2 (which also waits on A1) → B3 → C1 → C2. B1, B2 and B3 are serial because they all change the same error-mapping function.

**Facts to verify against the code:**
- The API's cursor parameter, and how it signals the last page.
- The API's error body format, and how it reports an expired cursor.
- The README's exact error strings.
- Whether the API still serves the unpaged list.
- The format of the API's wait hint.
- Whether a rate-limited request is guaranteed to have done nothing (t80).
- The name of the client type.
- The signature of `orders.Transport`.

## Turn 4 (owner)

t81: (a). Return the rate-limited error right away, carrying the wait, so callers see the real cause.
t82: (a). `NewRetryingTransport` returns an error that names the bad value. No silent defaults, no panics.
t83: Put it all in one markdown file. The name is your call; tell me what you pick and why.
t84: Approved. Add the two scenarios from t81 and t82, then write the file.

## Turn 5 (session)

I've written the design and the stories to `orders-client-stories.md`, alongside the session's working files. The file has three epic sections (paging, errors, retrying transport), six stories, a dependency summary, and a list of facts to check against the code. Every design decision names who made it: either the strategy step cited, or your thread number and words.

**File name (t83):** I picked `orders-client-stories.md` because it names the library and what the file holds.

**The two scenarios you asked for:**
- **t81 (deadline):** a table of deadlines in the story "Have a rate-limited call retried for me". It covers deadlines of 1.5s, exactly 3s and 3.5s, so both sides of the edge are tested.
- **t82 (bad settings):** a table in "Set how hard my calls retry" covering `WithMaxRetries(-1)`, `WithStartingDelay(0)` and `WithStartingDelay(-1s)`. Each must return an error naming the bad value and no transport.

**Decisions I made while adding them.** You can correct any by its number:
- t85 (call): A wait that would end exactly at the deadline is not taken, because a request sent at the deadline can't succeed.
- t86 (call): When the retrying transport gives up, its rate-limited error carries the wait it would have taken next, because t81 said "carrying the wait".
- t77 now has `NewRetryingTransport` return `(*orders.RetryingTransport, error)`, because t82 needs it to return an error.

**Things to know before handing it on:**
- **Error strings:** every exact error string is still a `"<README …>"` placeholder. Fact 5 asks for them to be copied from the README before work starts.
- **Write-call retry:** the scenario for retrying `CreateOrder` holds only if the API guarantees a rate-limited request did nothing (fact 7). If it doesn't, the story's constraint says write calls are sent once.
- **Facts to verify:** there are nine in total, each listing the stories that rest on it. They include the client type's name (assumed to be `orders.Client`) and the method signature of `orders.Transport`.
- **Feedback counts:** the workflow:feedback skill wasn't available in this session, so its counts line is missing.

## Turn 5 (owner)

DONE

