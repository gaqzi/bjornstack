# Session P02

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the library's code first: the working directory has no `go.mod` or source, so I have nothing to read for entry points, error paths or the transport interface.

Your request covers three features you asked for by name. Each one stays in this session as its own epic in the same file. Point 6, keeping today's users' trust, isn't a feature of its own. It's a compatibility requirement on all three, and I'll handle it in the architecture phase.

**t1:** Where is the library's source? A path or repo I can read would let me pin the transport interface, how errors are built today and where `ListOrders` lives, without asking you. Options: (a) you give me a path, (b) there's no code to read and I work from your description. I'd pick (a).

**t2:** Epic A, listing. My draft sentence:
> As a developer whose account holds many orders, I need to list my orders one page at a time, so that I can fetch all of them without the call timing out.

I've treated your points 1 and 2 as this one capability. Retiring `ListOrders(ctx)` (point 3) is a question for the architecture phase. Do you accept this sentence, or how would you reword it?

**t3:** Epic B, errors. My draft sentence:
> As a developer calling the orders API through the library, I need errors whose kind my code can check, so that my program can react to not found, rate limited and invalid input without matching on message text.

There's a choice here about point 5 (seeing which fields were invalid):
- (a) It's a check on this capability: an invalid-input error carries its fields. This is my pick.
- (b) It's a second feature, because a caller would want the field details even without error kinds.

Which is it, and do you accept the sentence?

**t4:** Epic C, the third transport. What is it, and who asked for it? I can't write the sentence without knowing what it lets a caller do. For example: "As a developer running against <X>, I need a transport for <X>, so that …". What fills <X> and the outcome?

**t5:** Here are out-of-scope lines I'd offer. None of them decides anything the architecture phase will ask. Strike any you disagree with, or add your own:
- Not: changing the REST API itself. The library only follows what the API already offers.
- Not: retrying rate-limited requests automatically inside the library.
- Not: list calls for resources other than orders.
- Not: building the major version itself. This work happens before it.

**t6:** In one sentence each, what will be true for callers after each epic ships that isn't true today? Answer per epic (A, B, C) in your own words.

## Turn 1 (owner)

t1: (b). There's no code for you to read here, so work from my description.

t2: Accepted. Pagination is the change callers want most, because large accounts are failing today.

t3: (a). Field details belong on the invalid-input error. Accepted. Note that the error strings we've shipped are listed in the README and callers match on them, so those strings must keep working.

t4: It's a transport that retries with backoff when it hits rate limits, and callers asked for it. Fill it in as: "As a developer whose calls get rate limited, I need a transport that retries with backoff, so that my calls succeed without me writing retry logic."

t5: Strike "Not: retrying rate-limited requests automatically". That is exactly what the third transport does. Keep the other three lines. Add this one: "Not: removing ListOrders before the major version next September."

t6:
- A: Large accounts can list all their orders page by page without timing out.
- B: Code can check for not found, rate limited, and invalid input (including which fields were wrong) without parsing strings, and the old strings still match.
- C: Callers can opt into a transport that retries rate-limited calls with backoff, and their existing recorded-response tests and custom transports keep working.

Also, about 300 known importers use the module, and we can only reach them through the release notes and the changelog.

## Turn 2 (session)

# Phase 2: verification

Calls (settled by your prompt or a strategy; correct any by its number):

- t7 (call): The tests that drive the library are written in Go, because the prompt says "a Go client library".
- t8 (call): Unit tests run in Go's standard `testing` package under `go test`, because the session's pick: the module's own toolchain.
- t9 (call): Each black-box test imports the module from outside its packages and calls it as an outside developer does, because public-api-surface-testing#tests-outside-package.
- t10 (call): A local stub HTTP server stands in for the orders REST API, and the library's client and transports run for real against it, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): Each epic gets one happy and one unhappy black-box scenario and no more, because testing#budget-each-layer.
- t12 (call): Turning an API response into an error kind is proven in unit tests, because testing#push-tests-down.
- t13 (call): Deciding whether another page follows is proven in unit tests, because testing#push-tests-down.
- t14 (call): The delay before each retry is proven in unit tests that pass the attempt and the times in as data, because time-in-tests#how-tests-get-times.
- t15 (call): The black-box test of the retry transport sets its clock and moves it forward, because time-in-tests#how-tests-get-times.
- t16 (call): That clock enters the retry transport as a collaborator, passed in where the transport is built, because time-in-tests#controlled-clock-as-collaborator.
- t17 (call): One shared compliance suite holds the transport interface's behaviour and lives beside the interface, because compliance-test-suites#shared-test-function.
- t18 (call): The HTTP, recorded-response and retry transports each run that suite through their own factory, because compliance-test-suites#factory-per-implementation.
- t19 (call): Epic A's unhappy scenario is a page failing partway through a listing, because testing__black-box-integration#one-happy-one-unhappy; not a timeout: degraded ranks below wrong result.
- t20 (call): Epic C's unhappy scenario is retries running out, because testing__black-box-integration#one-happy-one-unhappy; not a deadline overrun: degraded ranks below wrong result.

Questions:

**t21:** Please paste the error strings the README lists today. The compatibility checks quote them exactly, and I can't read the README from here.

**t22:** Is the orders REST API built by your team and released through the same pipeline as the library?
- If yes, testing__contract is skipped for the API, and the black-box tests cover it.
- If no, the library gets consumer-side contract tests for the endpoints and fields it uses.

I'd pick whichever matches the facts; I can't tell from here.

**t23:** About 300 outside importers depend on the library, and you can't collect their contracts (testing__contract#collect-consumer-contracts). What stands in for them? My pick is (a).
- (a) A compatibility suite in this repo holds what you've already shipped, and a failure there blocks the change (#failing-contract-blocks-change). It covers:
  - the README strings
  - `ListOrders(ctx)`'s signature
  - a custom transport written against today's interface, which must still compile and work
  - recordings made with the current release, replayed unchanged
- (b) Ask known importers for their tests.

**t24:** What does the developer do next with each kind of output? My guesses are below; correct any:
- **An order from a listing:** processes it and moves on, without holding the whole account in memory.
- **The cursor:** passes it back to get the next page, and sometimes stores it to resume a listing later, for example after their own process restarts.
- **A not-found error:** shows "no such order" to their own user, with the order id.
- **A rate-limited error:** waits and tries again. For that they need to know how long to wait, if the API says.
- **An invalid-input error:** shows each wrong field and its reason to their own user.
- **The rate-limited error after the retry transport gives up:** handles it like any other rate-limited error.

**t25:** For Epic B's unhappy scenario, the top two failures are both wrong results. My pick is (1).
- (1) A README string a caller matches on stops matching for the same failure. Their code silently takes another branch, across every existing caller.
- (2) A failure of another kind, such as a server error, is reported as not found, rate limited or invalid input. A caller might, for example, recreate an order that exists.

**t26:** Do you approve Epic A's happy and unhappy drafts?
```gherkin
Scenario: a large account lists every order page by page
  Given an account with 250 orders, served by the API in three pages
  When the developer lists the account's orders to the end
  Then the developer has received 250 orders
  And no order was received twice

Scenario: a page that fails ends the listing with an error
  Given an account with 250 orders, served by the API in three pages
  And the API fails the request for the third page with a server error
  When the developer lists the account's orders to the end
  Then the listing ends with an error
  And the developer has received the first two pages' orders and no others
```

**t27:** Do you approve Epic B's happy draft? The unhappy draft waits on t25.
```gherkin
Scenario: a missing order is told apart in code
  Given no order "order-42" exists
  When the developer fetches order "order-42"
  Then the error is a not-found error for order "order-42"
  And its text is the not-found string the README lists today
```

**t28:** Do you approve Epic C's happy and unhappy drafts?
```gherkin
Scenario: a rate-limited call succeeds after a backoff
  Given the API answers the first request for order "order-42" as rate limited
  When the developer fetches order "order-42" through the retry transport
  Then the developer gets order "order-42"
  And the API received the second request only after the first backoff delay had passed

Scenario: retries run out
  Given the API answers every request for order "order-42" as rate limited
  When the developer fetches order "order-42" through the retry transport
  Then the error is a rate-limited error
  And the API received no request after the last retry
```

Once these are answered I'll move to the architecture questions. Those cover the new interface method, retry limits and timing, cursor and page-size details, package and export names, and deprecating `ListOrders`.

## Turn 2 (owner)

t21: The README lists three: "orders: not found", "orders: rate limited", "orders: invalid input". Callers match on those exactly.

t22: No. Another team builds the orders API and releases it on its own pipeline, so the library gets consumer-side contract tests.

t23: (a). The 300 importers can only be reached through the release notes and the changelog, so a compatibility suite in this repo stands in for them.

t24: All correct as written.

t25: (1). Silently breaking a match on a shipped string across every existing caller is the worst outcome for us.

t26: Approved, both.

t27: Approved.

t28: Approved, both.

## Turn 3 (session)

# Phase 3: architecture

The verification phase is settled. Epic B's unhappy scenario follows your pick in t25 and is drafted under t72 for your approval.

Calls (each settled by your answers or a strategy; correct any by its number):

- t29 (call): The listing capability keeps the noun "orders", because the prompt says "our public REST API for orders".
- t30 (call): The capability that carries requests keeps the noun "transport", because the prompt says "the library's transport interface".
- t31 (call): `ListOrders(ctx)` keeps its signature and its single request, because grow-dont-break#add-new-alongside-old.
- t32 (call): Paged listing is a new method beside `ListOrders`, because grow-dont-break#add-new-alongside-old.
- t33 (call): `ListOrders` gets a `Deprecated:` doc comment that names its replacement, because grow-dont-break#deprecate-external-contracts.
- t34 (call): `ListOrders` is removed no earlier than the major version next September, because t5.
- t35 (call): The release notes and changelog announce that removal with migration guidance, because grow-dont-break#announce-major-break.
- t36 (call): Each error's text stays exactly its README string, because t21.
- t37 (call): Each of the three error kinds gets an identity callers compare in code, because failure-identity#compare-identity-not-text.
- t38 (call): Invalid input is one error that lists every wrong field, because failure-identity#split-by-what-caller-acts-on.
- t39 (call): A not-found error carries the order id as data, because t24.
- t40 (call): The one unit that reads the API's answer turns it into an error kind, because failure-identity#translate-at-entry.
- t41 (call): The third transport's new method goes on a new interface that embeds today's, because grow-dont-break#add-new-alongside-old.
- t42 (call): The client keeps accepting a transport that implements only today's interface, because grow-dont-break#classify-additive-or-subtractive.
- t43 (call): The retry transport retries only rate-limited answers, because t4.
- t44 (call): Turning an API answer into an error kind is a pure function, kept apart from the transports, because compute-or-coordinate#logic-apart-from-collaborators.
- t45 (call): The delay before each retry is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t46 (call): Deciding whether another page follows is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t47 (call): The library passes the cursor back unchanged and never reads inside it, because boundary-communication#single-owner.
- t48 (call): Before the retry transport is written, the three transports are checked for a shared part, because earned-abstraction#evaluate-at-three.
- t49 (call): Waits between retries are measured on a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t50 (call): No zone is chosen, because utc-computation#utc-unless-one-zone-matters.
- t51 (call): Each epic ships in its own release, because many-more-much-smaller-steps#shared-rollback-fate.
- t52 (call): No feature flag is used, because flag-your-changes#decide-what-needs-flag.
- t53 (call): The compatibility suite (t23) and the consumer contract tests (t22) must pass before every release, because dont-fly-blind#no-failure-signals.
- t54 (call): The classification, backoff and paging functions stay unexported, because intentionally-public#default-unexported.
- t55 (call): The transport compliance suite stays unexported, because intentionally-public#promote-on-concrete-need; not exported: no caller asked.
- t56 (call): The retry transport's constructor takes a clock option, because public-api-surface-testing#unreachable-behavior-is-signal.
- t57 (call): The feature's reasoning is kept in this file's design section, because say-it-once#feature-reasoning-in-design-doc.
- t58 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t59 (call): Epic A ships first, because t2.
- t60 (call): Epic C depends on Epic B's rate-limited error, because t28.

Questions:

**t61:** I need facts about the module that I can't read from here:
- its package paths
- which packages hold `Client`, `ListOrders`, the transport interface and the two transports
- the `go` line in `go.mod`
- any list calls besides `ListOrders(ctx)`, since goal 1 says "list calls"

**t62:** Please paste the transport interface as it is today, and tell me what the third transport's extra method does.

**t63:** I need facts about the orders API:
- Can the caller set a page size, and is there a maximum?
- How does a rate-limited answer look? Which status, and is there a `Retry-After`?
- What does an invalid-input body give for each field? A name, a reason, a code?
- Does a not-found body include the id?

**t64:** What shape should paged listing take? My pick is (a), because t24 says developers both process each order and store cursors.
- (a) Two methods:
  - one returns a single page of orders with the next cursor
  - one walks every page and yields each order
- (b) The page method only.
- (c) The walking method only.

(a) assumes Go 1.23 or later from t61, so the walking method can be a range-over-func iterator. With an older Go it becomes a `Next()`-style iterator.

**t65:** Which names should we use? These assume t61 says everything sits in one package, `orders`. If it doesn't, I'll redo them.
- **The page method:**
  - `ListOrdersPage` stresses that it's `ListOrders`' successor, but could read as "one page of the old result".
  - `OrdersPage` is short, but reads like a type rather than an action.
  - `ListPage` is short too, but doesn't say what it lists.

  I recommend `ListOrdersPage` (domain-first-packaging#name-for-domain).
- **The walking method:**
  - `IterOrders` says it's lazy.
  - `AllOrders` stresses completeness, but sounds like it loads everything, as `ListOrders` does.
  - `EachOrder` reads well in a `for` loop, but is unusual in Go.

  I recommend `IterOrders`.
- **The error identities:**
  - sentinels `orders.ErrNotFound`, `orders.ErrRateLimited` and `orders.ErrInvalidInput`, checked with `errors.Is`
  - data types `orders.NotFoundError{OrderID}`, `orders.RateLimitError` and `orders.InvalidInputError{Fields []orders.FieldError}`, read with `errors.As`

  None of these repeats "orders" (domain-first-packaging#exports-extend-package-name).
- **The retry transport:** `orders.RetryTransport`, or `RetryOnRateLimit`, which says when it retries. I recommend `RetryOnRateLimit` (be-your-name#overloaded-names).

**t66:** How should retries behave? My pick:
- honour `Retry-After` when the API sends it
- otherwise wait 1s, doubling each time, capped at 30s, with jitter
- at most 3 retries
- the caller can change the retry count and base delay through options
- stop waiting when the caller's context ends, and return the context's error

What would you change?

**t67:** Does the library send requests that change orders (create, update or cancel)? If it does, does a rate-limited answer guarantee the API did nothing? This decides whether retrying a write is safe (design-for-replay#outside-effect-once-per-event). My pick: retry a write only if that guarantee holds; otherwise retry only reads.

**t68:** Does this feature change anything in the orders API? My pick: no. It only reads pages and resends requests a caller already made.

**t69:** What marks an order as handled in the API? My pick: nothing. The library marks nothing, and handling is the caller's business.

**t70:** I recommend the library keep no copy of orders between calls. A caller resuming from a stored cursor fetches from the API again. Do you accept?

**t71:** Which of these losses do you accept? Please answer in your own words:
- (a) An order deleted while a listing runs may be missing from it.
- (b) Does the API remove or change orders on its own, for example through retention? If so, a resumed listing won't see them.
- (c) Does the API expire cursors? If so, after how long? A caller resuming from an expired stored cursor gets an error and must start over.

Also: are orders created while a listing runs included or not? That depends on the API's cursor semantics.

**t72:** Do you approve Epic B's unhappy draft?
```gherkin
Scenario: a shipped error string still matches exactly
  Given the API answers the request for order "order-42" as rate limited
  When the developer fetches order "order-42"
  Then the error's text is exactly "orders: rate limited"
  And the error is a rate-limited error
```

**t73:** Epic B's three error kinds are parts a caller can use apart, so each one is its own slice (thin-vertical-slice#one-slice-not-split). Which is most wanted first? My pick: not found, then rate limited, then invalid input.

**t74:** If t64 is (a), which of Epic A's two methods ships first? My pick is the page method, because the walking method is built on it.

## Turn 3 (owner)

t61: Everything sits in one package, `orders`, at the module root: `Client`, `ListOrders`, the transport interface, and both transports. `go.mod` says `go 1.22`. There are no other list calls; `ListOrders(ctx)` is the only one.

t62: Today's interface is `type Transport interface { Do(ctx context.Context, req *http.Request) (*http.Response, error) }`. The extra method lets the retry transport resend a request: it returns a fresh copy of the request with its body rewound.

t63: Callers can set a page size, default 50 and maximum 100. A rate-limited answer is a 429 with `Retry-After` in seconds. An invalid-input body gives each field a name, a code and a message. A not-found body does not include the id.

t64: (a). With Go 1.22, the walking method uses the `Next()`-style iterator.

t65: Your call, tell me what you pick and why.

t66: Approved as you have it.

t67: Yes, the library also creates and cancels orders. The API rejects a 429 before doing anything, so retrying writes on 429 is safe.

t68: Agreed, nothing in the API changes.

t69: Agreed, the library marks nothing as handled.

t70: Accepted.

t71: I accept that an order deleted mid-listing may be missing. The API removes orders older than 7 years through retention, and I accept that a resumed listing won't see those. Cursors expire after 24 hours, and a caller with an expired one gets an error and starts over. Orders created during a listing are included, because they sort after the cursor.

t72: Approved.

t73: Your order is fine: not found, then rate limited, then invalid input.

t74: Agreed, the page method ships first.

## Turn 4 (session)

The answers to t61–t74 settle almost everything. You handed t65 back, so I've picked the names myself. They're below as calls, each with my reason.

Calls:

- t75 (call): The page method is `Client.ListOrdersPage(ctx, cursor, size)`, because the session's pick, owner deferred: it reads as `ListOrders`' successor.
- t76 (call): It returns `orders.Page{Orders, Next}`, because the session's pick, owner deferred: a page and its cursor travel together.
- t77 (call): The walking method is `Client.IterOrders(ctx, size)`, because the session's pick, owner deferred: it says the method is lazy, unlike `ListOrders`.
- t78 (call): `IterOrders` returns `*orders.Iterator` with `Next()`, `Order()` and `Err()`, because domain-first-packaging#exports-extend-package-name; not `OrderIterator`: it echoes the package name.
- t79 (call): The sentinels are `orders.ErrNotFound`, `orders.ErrRateLimited` and `orders.ErrInvalidInput`, because the session's pick, owner deferred: `errors.Is` is how Go compares.
- t80 (call): The data types are `*orders.NotFoundError`, `*orders.RateLimitError` and `*orders.InvalidInputError`, because the session's pick, owner deferred: `errors.As` gives callers the data.
- t81 (call): `InvalidInputError.Fields` is a `[]orders.FieldError{Name, Code, Message}`, because t63.
- t82 (call): `NotFoundError.OrderID` is the id the caller asked for, because t63.
- t83 (call): `RateLimitError.RetryAfter` holds the 429's `Retry-After` as a `time.Duration`, because t24.
- t84 (call): An expired cursor gets its own identity, because failure-identity#give-failure-identity.
- t85 (call): That identity is `orders.ErrCursorExpired`, because the session's pick, owner deferred: it names what the caller acts on.
- t86 (call): The library doesn't check page sizes; the API's refusal comes back as invalid input, because boundary-communication#single-owner.
- t87 (call): A size of 0 sends no size, so the API's default of 50 applies, because the session's pick: no second default to drift.
- t88 (call): The new interface is `orders.RewindableTransport`, which embeds `Transport` and adds `Rewind(req *http.Request) (*http.Request, error)`, because the session's pick, owner deferred: it names what it adds.
- t89 (call): `orders.RetryOnRateLimit` wraps a `RewindableTransport`, because t62.
- t90 (call): The retry transport is named `RetryOnRateLimit`, because the session's pick, owner deferred: the name says when it retries.
- t91 (call): Writes are retried on a 429 like reads, because t67.
- t92 (call): Epic A is two vertical slices, the page method and then the iterator, because t74.
- t93 (call): Epic B is three vertical slices: not found, then rate limited, then invalid input, because t73.
- t94 (call): Epic C stays one slice, because thin-vertical-slice#one-slice-not-split.
- t95 (call): `ListOrders`' deprecation ships in the iterator's story, because t33.

Questions. These three facts or decisions are still open, and I need them before drafting:

**t96:** A few more facts about the orders API and the client:
- What statuses does the API send for not found and for invalid input?
- How does it answer an expired cursor (status and body)?
- How does it mark the last page? For example, by an empty or absent next cursor?
- What are the client's methods for fetching, creating and cancelling an order called?

**t97:** If a 429's `Retry-After` is longer than the 30s cap, should the retry transport honour it in full or cap it at 30s? My pick is to honour it in full, because the API has said when it will accept the request.

**t98:** If `Retry-After` would end after the caller's context deadline, which should happen? My pick is (b), because waiting can't succeed and (b) tells the caller when to come back.
- (a) The transport waits until the context ends, then returns the context's error.
- (b) It returns the `RateLimitError` at once, carrying `RetryAfter`.

## Turn 4 (owner)

t96: Not found is 404; invalid input is 422, with a body listing each bad field (name, code, message). An expired cursor gets 400 with error code `cursor_expired` in the body. The last page has no `next_cursor` (null or absent). The existing client methods are `GetOrder`, `CreateOrder` and `CancelOrder`.

t97: Honour it in full. The API has told us when it will accept the request.

t98: (b). Return the `RateLimitError` at once, carrying `RetryAfter`.

## Turn 5 (session)

Everything the stories rest on is now settled. Below are the last calls, then the full draft for your review.

Calls:

- t99 (call): Without `Retry-After`, each wait is a random time between zero and the doubled delay, because the session's pick: spreads retries from many callers.
- t100 (call): A retry is waited for only if it would be sent before the caller's deadline, because t98.
- t101 (call): The consumer contract tests encode only what the library uses of the API, and run against a stub, because testing__contract#tests-against-stub.
- t102 (call): Those expectations are also checked against the API team's spec when they publish one, because testing__contract#validate-against-artifact.
- t103 (call): Each story adds its own line under the changelog's "Unreleased" heading, because the session's pick: parallel stories never edit one line.
- t104 (call): The README gets one section per epic: Listing, Errors and Transports, because the session's pick: parallel stories edit different sections.

Two things I couldn't do in this session:
- I couldn't load the `workflow:feedback` skill, so there's no counts line for story-definition.
- There's no beads setup here, so the stories go into one markdown file.

---

## Epic A: Listing large accounts

**As a developer whose account holds many orders, I need to list my orders one page at a time, so that I can fetch all of them without the call timing out.**

Out of scope: changing the REST API; list calls for other resources; building the major version; removing `ListOrders` before the major version next September.

**Verification:**
- **Entry point:** `orders.Client`, driven from a test package outside `orders` (t9), over the HTTP transport, against a local stub of the orders API (t10).
- **What is observed:** what the client returns, and the requests the stub received.
- **Happy and unhappy paths:** the scenarios approved in t26.
- **Unit tests:** the next-page decision (t13).
- **Contract tests:** the list endpoint's cursor, page-size parameter, `next_cursor`, and the 400 `cursor_expired` answer (t22, t101).
- **Compatibility suite:** `ListOrders(ctx)` keeps its signature, and a recording of it made with the current release replays unchanged (t23).
- **What the developer does with each output (t24):**
  - Each order is processed as it arrives.
  - The cursor is passed back for the next page, or stored to resume later.

### A1. List my orders one page at a time
Slice 1, the walking skeleton.

As a developer whose account holds many orders, I need to ask for one page of orders at a time, so that each call stays small enough to finish.

```gherkin
Background:
  Given an account with 120 orders

Scenario: the first page comes with the cursor for the next
  Given the API answers a first page of 50 with next cursor "c1"
  When the developer asks for a page of 50 with no cursor
  Then the page holds the account's first 50 orders
  And the page's next cursor is "c1"

Scenario: the last page has no next cursor
  Given the API answers cursor "c2" with the last 20 orders and no next cursor
  When the developer asks for a page of 50 from cursor "c2"
  Then the page holds the account's last 20 orders
  And the page has no next cursor
  And the API received cursor "c2" unchanged

Scenario Outline: the page size goes to the API as asked
  When the developer asks for a page of <size> with no cursor
  Then the API received <sent>
  And the developer gets <result>

  Examples:
    | size | sent             | result                                   |
    | 0    | no page size     | the account's first 50 orders            |
    | 100  | page size 100    | the account's first 100 orders           |
    | 101  | page size 101    | an error whose text is "orders: invalid input" |

Scenario: an expired cursor tells the developer to start over
  Given the API answers cursor "c-old" with 400 and error code "cursor_expired"
  When the developer asks for a page of 50 from cursor "c-old"
  Then the error is a cursor-expired error
  And its text holds "c-old"
```
- `ListOrdersPage` and `ErrCursorExpired` each have a doc comment saying what they return and when.

Black-box: the epic's pair, driven by asking for pages until no next cursor comes back.

Notes: in the size-101 row, the API refuses the size; the library passes it on unchecked (t86).

### A2. Walk every order in my account without holding them all
Depends on: A1.

As a developer whose account holds many orders, I need to be handed my orders one at a time across every page, so that I can process the whole account without loading it into memory.

```gherkin
Scenario: the walk hands over every order once
  Given an account with 120 orders, served by the API in pages of 50
  When the developer walks the account's orders with pages of 50
  Then the developer is handed 120 orders
  And no order is handed over twice
  And the walk ends with no error

Scenario: an account with no orders
  Given an account with no orders
  When the developer walks the account's orders with pages of 50
  Then the developer is handed no orders
  And the walk ends with no error

Scenario Outline: a refused page ends the walk
  Given an account with 120 orders, served by the API in pages of 50
  And the API answers the third page's cursor "c2" with <answer>
  When the developer walks the account's orders with pages of 50
  Then the developer is handed the first 100 orders
  And the walk ends with <error>

  Examples:
    | answer                              | error                         |
    | a server error                      | an error whose text holds "c2" |
    | 400 and error code "cursor_expired" | a cursor-expired error        |

Scenario: a developer's test of ListOrders recorded with the current release still passes
  Given responses to ListOrders recorded with the current release
  When the developer's test calls ListOrders through the recorded-response transport
  Then ListOrders returns the recorded orders
```
- `ListOrders` has a doc comment paragraph saying: "Deprecated: use IterOrders. ListOrders will be removed in the major version planned for September 2027."
- The changelog's "Unreleased" heading has a line that deprecates `ListOrders`, names `IterOrders` as its replacement, and gives its removal in the major version planned for September 2027.
- The README's Listing section shows `ListOrdersPage` and `IterOrders`.

Black-box: none.

Constraints: `ListOrders(ctx)` keeps its signature and sends the same single request it sends today.

Notes: the recording comes from the current release tag, captured with the recorded-response transport as callers capture theirs.

## Epic B: Errors callers can check in code

**As a developer calling the orders API through the library, I need errors whose kind my code can check, so that my program can react to not found, rate limited and invalid input without matching on message text.**

Out of scope: changing the REST API; building the major version; changing the text of any error string the README lists.

**Verification:**
- **Entry point:** the same as Epic A.
- **Happy and unhappy paths:**
  - happy (t27): the not-found draft, with its text exactly "orders: not found"
  - unhappy: the scenario approved in t72
- **Unit tests:** turning an API answer into an error kind (t12).
- **Contract tests:** 404 from `GetOrder` and `CancelOrder`, 429 with `Retry-After` in seconds, and the 422 body.
- **Compatibility suite:** the three README strings match exactly.
- **What the developer does with each error (t24):**
  - Not found: shows "no such order" with the id.
  - Rate limited: waits `RetryAfter` and tries again.
  - Invalid input: shows each field's problem.

### B1. Tell a missing order apart in code
Slice 1, the walking skeleton. Depends on: A1.

As a developer calling the orders API, I need a missing order reported as a not-found error carrying its id, so that my code can tell my own user which order does not exist.

```gherkin
Scenario Outline: a missing order is a not-found error for its id
  Given no order "order-42" exists
  When the developer <action> order "order-42"
  Then the error is a not-found error for order "order-42"
  And its text is exactly "orders: not found"

  Examples:
    | action  |
    | fetches |
    | cancels |

Scenario: a server failure is not reported as not found
  Given the API answers the request for order "order-42" with a server error
  When the developer fetches order "order-42"
  Then the error is not a not-found error
```
- The README's Errors section names `ErrNotFound` and `NotFoundError` beside "orders: not found".
- The doc comments of `GetOrder` and `CancelOrder` say they return a not-found error for a missing order.

Black-box: the epic's happy path.

### B2. Tell a rate-limited call apart and know when to try again
Depends on: B1.

As a developer calling the orders API, I need a rate-limited call reported as a rate-limited error with its wait, so that my code can try again when the API will accept it.

```gherkin
Scenario Outline: any rate-limited call is a rate-limited error with its wait
  Given the API answers every request with 429 and Retry-After "7"
  When the developer <action>
  Then the error is a rate-limited error
  And its retry-after is 7 seconds
  And its text is exactly "orders: rate limited"

  Examples:
    | action                       |
    | fetches order "order-42"     |
    | creates an order             |
    | cancels order "order-42"     |
    | asks for a page of 50        |
```
- The README's Errors section names `ErrRateLimited` and `RateLimitError.RetryAfter` beside "orders: rate limited".

Black-box: the epic's unhappy path.

### B3. See every field that made my request invalid
Depends on: B2.

As a developer calling the orders API, I need an invalid request reported with every wrong field, so that my code can show my own user each problem at once.

```gherkin
Scenario: every wrong field is listed in the API's order
  Given the API answers an order creation with 422
  And the body lists field "quantity" with code "out_of_range" and message "must be between 1 and 100"
  And the body lists field "currency" with code "unknown" and message "currency not supported"
  When the developer creates an order
  Then the error is an invalid-input error
  And its first field is "quantity" with code "out_of_range" and message "must be between 1 and 100"
  And its second field is "currency" with code "unknown" and message "currency not supported"
  And its text is exactly "orders: invalid input"
```
- The README's Errors section names `ErrInvalidInput`, `InvalidInputError.Fields` and `FieldError` beside "orders: invalid input".

Black-box: none.

## Epic C: Retrying rate-limited calls

**As a developer whose calls get rate limited, I need a transport that retries with backoff, so that my calls succeed without me writing retry logic.**

Out of scope: changing the REST API; building the major version; retrying answers other than 429.

**Verification:**
- **Entry point:** the developer builds `orders.RetryOnRateLimit` around the HTTP transport, with a clock the test sets and moves forward (t15, t16), and calls the client against the stub API.
- **Happy and unhappy paths:** the scenarios approved in t28.
- **Unit tests:** the wait before each retry, with the times passed in as data (t14).
- **Compliance suite:** the HTTP, recorded-response and retry transports each run the shared suite, including `Rewind` (t17, t18).
- **Compatibility suite:** a transport implementing only today's `Transport` still works with the client, and recordings from the current release replay unchanged.
- **What the developer does next (t24):** when retries run out, they handle the rate-limited error like any other.

### C1. Have rate-limited calls retried for me with backoff
Slice 1, the walking skeleton. Depends on: B2.

As a developer whose calls get rate limited, I need rate-limited calls resent after the API's wait, so that they succeed without retry code of my own.

```gherkin
Background:
  Given the developer's client uses the retry transport over the HTTP transport

Scenario: a rate-limited fetch succeeds after the API's wait
  Given the API answers the first request for order "order-42" with 429 and Retry-After "2"
  When the developer fetches order "order-42"
  Then the developer gets order "order-42"
  And the API received the second request 2 seconds after the first

Scenario Outline: the wait before each retry
  Given the developer allows <retries> retries
  And the API answers the request before retry <n> with 429 and <retry_after>
  When the developer fetches order "order-42"
  Then retry <n> is sent <wait> after the request before it

  Examples:
    | retries | n | retry_after         | wait                     |
    | 3       | 1 | Retry-After "2"     | 2 seconds                |
    | 3       | 1 | Retry-After "120"   | 120 seconds              |
    | 3       | 1 | no Retry-After      | between 0 and 1 second   |
    | 3       | 2 | no Retry-After      | between 0 and 2 seconds  |
    | 3       | 3 | no Retry-After      | between 0 and 4 seconds  |
    | 6       | 6 | no Retry-After      | between 0 and 30 seconds |

Scenario: a rate-limited creation is resent with the same body
  Given the API answers the first order creation with 429 and Retry-After "1"
  When the developer creates an order for quantity 3
  Then the order is created
  And the API received the second creation with the same body as the first

Scenario: retries run out
  Given the API answers every request for order "order-42" with 429 and Retry-After "1"
  When the developer fetches order "order-42"
  Then the error is a rate-limited error
  And the API received 4 requests for order "order-42"

Scenario Outline: a wait that would pass the caller's deadline is not taken
  Given the developer's deadline is 5 seconds away
  And the API answers the first request for order "order-42" with 429 and Retry-After "<seconds>"
  When the developer fetches order "order-42"
  Then the developer gets <result>
  And the API received <count> requests for order "order-42"

  Examples:
    | seconds | result                                            | count |
    | 4       | order "order-42"                                  | 2     |
    | 5       | at once a rate-limited error with retry-after 5 seconds | 1 |

Scenario: a cancelled call stops waiting
  Given the API answers every request for order "order-42" with 429 and Retry-After "10"
  When the developer fetches order "order-42"
  And the developer cancels the call 3 seconds later
  Then the error is the context's cancellation
  And the API received 1 request for order "order-42"

Scenario: a server error is not retried
  Given the API answers the request for order "order-42" with a server error
  When the developer fetches order "order-42"
  Then the API received 1 request for order "order-42"

Scenario: a developer's own transport written for today's interface still works
  Given a developer's transport that implements only Do
  When the developer fetches order "order-42" through a client built with it
  Then the developer gets order "order-42"
```
- The README's Transports section describes `RetryOnRateLimit`: its defaults (3 retries, `Retry-After` honoured, otherwise a jittered wait doubling from 1 second up to 30), and that it wraps a `RewindableTransport`.

Black-box: the epic's pair.

Constraints:
- The retry transport measures waits only through the clock passed to its constructor, on a monotonic reading.
- One `RetryOnRateLimit` is safe for many concurrent calls and keeps no state between them.

## Dependencies
- A1 → A2
- A1 → B1 → B2 → B3. These are serial because they share the function that turns an answer into an error kind.
- B2 → C1
- A2, B3 and C1 can run in parallel.
- Each epic ships in its own release (t51).

---

The file's design section will list every call and answer, t7 to t104, each with its source.

**t105:** Do you approve these stories as drafted? If not, what would you change, by story?

**t106:** What should the file be called, and where should it go? I'd suggest `orders-client-stories.md` in the working directory.

## Turn 5 (owner)

t105: Approved as drafted, no changes to any story.
t106: Yes, one markdown file, `orders-client-stories.md` in the working directory. DONE

## Turn 6 (session)

I wrote the design and the six stories, as approved, to `orders-client-stories.md` in the working directory.

**The design section** comes first. Every decision sits in a table with who decided it: a strategy step such as `grow-dont-break#add-new-alongside-old`, your answer quoted by thread number, or "the session's pick". Where you handed a question back, as with the names in t65, the entry says "the session's pick, owner deferred". Your goals came out like this:
- **Today's callers keep trusting it:**
  - `ListOrders(ctx)` stays exactly as it is.
  - It's marked deprecated, with removal in the major version planned for September 2027, announced in the changelog and release notes.
  - All three README error strings still match exactly.
  - Transports written against today's interface keep working, because the new method goes on a separate interface that embeds it.
- **Pagination and large accounts:** a new page method, `ListOrdersPage`, plus `IterOrders`, which walks every page and hands over one order at a time.
- **Errors:** callers can check not found, rate limited and invalid input in code. Invalid input lists every wrong field, with its name, code and message.
- **The third transport:** `RetryOnRateLimit` retries rate-limited calls with backoff, using the new `Rewind` method to resend a request.

**The three epics and their stories:**
- **Epic A, listing:**
  - A1: the page method, slice 1.
  - A2: the iterator, plus the deprecation of `ListOrders`.
- **Epic B, errors:** B1 not found, then B2 rate limited, then B3 invalid input.
- **Epic C, retries:** one story, C1.

**Order of work:** A1, B1 and B2 run one after another, because they all change the function that turns the API's answer into an error kind. A2 can start once A1 lands. B3 and C1 can start once B2 lands, and they can run alongside A2.

Two things I couldn't do:
- There's no beads setup here, so nothing was filed as beads. The file is the only output.
- I couldn't load the `workflow:feedback` skill, so the feedback pass and its counts line for story-definition weren't run.

C1 has nine scenarios, more than the skill's rough guide of five. I kept it as one story because they all show the same retry rule, and you approved it that way.

## Turn 6 (owner)

DONE

