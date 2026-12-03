# Session P02

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before any design work, I need to pin down the goal. I couldn't find the library's source in the working directory, and that comes first, because I read the code before asking you anything it could answer.

Your seven wants give more than one reason. "Large accounts can list all their orders" is wanted even without typed errors, and the third transport is wanted even without pagination. Under this skill each of those is its own feature with its own story sentence. One file can still hold all of them as epics. I need to know which sentence leads and whether the others come along.

**t1:** Where is the library's source? Please give a path I can read, or say there is none yet and I'll write the design against the API you described.

**t2:** These are the features I see, each as a story sentence:
- A. *As an outside developer whose account has many orders, I need to list orders a page at a time, so that I can read all of them without the call timing out.* (Wants 1, 2 and 3.)
- B. *As an outside developer calling the orders API, I need errors I can check in code, so that my program handles not found, rate limited and invalid input without matching strings.* (Wants 4 and 5.)
- C. *As an outside developer, I need a third transport, so that I can call the API in the way I asked for.* (Want 7. I don't know what this transport does yet; see t4.)

I'd put all three in the one file as three epics, with A first. Want 6, "keep trusting it", would be a rule on every story rather than a feature of its own. Do you want all three, A first, or a different set or order?

**t3:** For B: why do callers want to tell these errors apart? What does their program do differently for each? I'm asking for the one reason that becomes the outcome, for example "retry when rate limited, show field messages when input is invalid".

**t4:** For C: what does the third transport do, and what is the one method it needs added to the interface?

**t5 (exit test):** In one sentence, what is true after this work ships that is not true today?

## Turn 1 (owner)

t1: There's no source for you to read here. Write the design against the API as I described it.

t2: All three, with A first. Keep want 6 as a rule on every story. One constraint: ListOrders can only be removed in the major version next September, not before.

t3: Callers want to retry when rate limited and show the field messages when input is invalid. For not found, they want to handle the missing order instead of failing. The error strings we've already shipped are listed in the README and callers match on them, so those strings must keep working.

t4: Callers want a transport that retries with backoff when it hits rate limits. The exact method to add to the interface is your call; tell me what you pick and why.

t5: Large accounts can list all their orders without timing out, and callers can check errors in code, all without breaking any of our roughly 300 importers. We can only reach those importers through release notes and the changelog.

## Turn 2 (session)

The goal is set. Every epic changes Go code, so the architecture phase runs after this one. This message covers verification: how we'll know each epic works. Below are the calls I can make from the prompt and the strategies (correct any by its number), then the questions only you can answer.

**Calls**

- t6 (call): The tests that drive the entry point are written in Go, because "We publish a Go client library".
- t7 (call): The entry point is the library's exported package, called the way an importer calls it, because testing__black-box-integration#enter-through-public-interface.
- t8 (call): The orders REST API is stubbed and the library's own transports run for real, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): The stub is a local HTTP server started by each test, because the session's pick: standard library, no dependencies.
- t10 (call): A test checks what the exported calls return and which requests the stub received, because testing__black-box-integration#enter-through-public-interface.
- t11 (call): Each epic gets one happy and one unhappy black-box scenario, because testing#budget-each-layer.
- t12 (call): Cursor following, error classification, field-error parsing and backoff delays are proven in unit tests, because testing#push-tests-down.
- t13 (call): Unit tests use Go's `testing` package with table tests, because the session's pick: the module's own toolchain.
- t14 (call): All tests sit outside the package and use only exported names, because public-api-surface-testing#tests-outside-package.
- t15 (call): The HTTP, recorded-response and retrying transports all pass one shared transport suite, because compliance-test-suites#two-implementations-one-contract.
- t16 (call): The suite is a shared test function next to the transport interface, with one factory per transport, because compliance-test-suites#shared-test-function.
- t17 (call): The backoff delay for each attempt is a computation tested with the times passed in, because time-in-tests#how-tests-get-times.
- t18 (call): Epic A's unhappy scenario is a page that fails partway through a listing, which must end with an error and not look like a complete list, because testing__black-box-integration#one-happy-one-unhappy; not a skipped order: the API's cursor guards that.
- t19 (call): Epic B's unhappy scenario is an error text that has already shipped, which must stay exactly as it is, because t3.

**Questions**

**t20:** Is the orders REST API built by the same team and released in the same pipeline as this library? Does it publish a spec, such as OpenAPI?
- If it's the same team and pipeline, the consumer-side contract tests are skipped under testing__contract.
- If not, I'd pick consumer tests against the stub that cover only the endpoints and fields the library uses, checked against the spec if there is one.

**t21:** The 300 importers can't send us contract tests. Their contract is what they already rely on: the exported names of the last release and the error strings in the README. The options:
- (a) A check against the last release's exported API (for example `gorelease`), plus one test per README error string. Either one failing blocks a release (testing__contract#failing-contract-blocks-change).
- (b) Black-box tests only.

I'd pick (a).

**t22:** Please paste the README's list of error strings, with the API failure each one comes from. Epic B's scenarios quote them exactly.

**t23:** When input is invalid, what does the API send for each wrong field? For example a field path and a message, or also a machine code. I'd pick field path plus message, if the API sends them.

**t24:** For Epic C's unhappy scenario, the top two failures are close:
- (a) Retries run out and the caller gets the rate-limited error after the last attempt. This is a degraded experience.
- (b) A caller's own transport, written against today's interface, stops compiling. This breaks builds for importers and can't be undone once released.

I'd pick (a) for the black-box pair. (b) would be guarded by a rule on every story and by t21's check. Which do you want?

**t25:** A black-box test of retries needs to control the waits. Time can only enter as an option on the retrying transport's constructor (time-in-tests#controlled-clock-as-collaborator). That option becomes public API that you keep forever, and callers could use it to keep their own tests from sleeping. The options:
- (a) Export the option.
- (b) Don't export it, and prove the waits only in unit tests.

I'd pick (a).

**t26:** What does an outside developer listing a large account do with each order next? My guess is they process each order as it arrives and sometimes stop early. Do they also need to save their place and resume in a later run, for example after a crash?

**t27:** Do you approve these happy-path drafts? They're the tests to write failing first, one per epic. Values are placeholders until t22 and t23 are answered.

```gherkin
# Epic A
Scenario: a caller lists every order of an account whose orders span three pages
  Given account "acme" with 250 orders
  And the API returns orders 100 to a page
  When the caller lists all orders of "acme"
  Then the caller receives the 250 orders, each once, in the API's order

# Epic B
Scenario: a caller tells a missing order apart in code
  Given the API has no order "ord-404"
  When the caller gets order "ord-404"
  Then the caller's check for not found matches the error

# Epic C
Scenario: a rate-limited call succeeds after the transport waits and retries
  Given a client built with the retrying transport
  And the API answers the first two requests for order "ord-1" with rate limited
  When the caller gets order "ord-1"
  Then the caller receives order "ord-1"
  And the transport waited twice before it, the second wait longer than the first
```

## Turn 2 (owner)

t20: It's a separate team on its own release pipeline. It publishes an OpenAPI spec.

t21: Your call, tell me what you pick and why. The README error strings are the ones callers match on, and none of them may change.

t22: These are the README strings:
- `orders: order not found` comes from 404.
- `orders: rate limit exceeded` comes from 429.
- `orders: invalid request` comes from 400/422.
- `orders: unauthorized` comes from 401.
- `orders: server error` comes from 5xx.

t23: For each wrong field, the API sends a field path and a human-readable message. There is no machine code.

t24: Use (a) for the black-box pair. (b) must be guarded the way you describe.

t25: Your call, tell me what you pick and why.

t26: Your guess is right. Callers process each order as it arrives and sometimes stop early. Large accounts also need to save their place and resume in a later run after a crash.

t27: Approved. Swap in the real strings from t22.

## Turn 3 (session)

I've read the rule files for the architecture phase. You handed back t21 and t25, and both have answers in the rules (t28, t30). The calls come first; correct any by its number. Then the questions this phase needs answered before I draft any story.

**Calls**

*Settling t21, t24 and t25*
- t28 (call): A release is blocked if the module's exported API differs from the last release's, or if any README error string changes, because testing__contract#failing-contract-blocks-change.
- t29 (call): A test type that implements exactly today's transport methods must still be accepted by the client, because t24.
- t30 (call): The retrying transport's constructor takes an exported clock option, because public-api-surface-testing#unreachable-behavior-is-signal.
- t31 (call): Contract tests against the API stub cover only the endpoints and fields the library uses, because testing__contract#identify-what-you-use.
- t32 (call): Those expectations are checked against the API's OpenAPI spec, because testing__contract#validate-against-artifact.

*Capabilities and errors*
- t33 (call): The library owns two capabilities, orders and transport, because domain-first-packaging#identify-domains.
- t34 (call): The first is named "orders", because the prompt and the README ("orders: …") use that one noun for it.
- t35 (call): The second is named "transport", because the prompt uses that one noun for it.
- t36 (call): Not found, rate limited and invalid input each get an identity the caller can compare, because failure-identity#give-failure-identity.
- t37 (call): Unauthorized and server error stay plain errors with no identity, because failure-identity#give-failure-identity; not identities: no caller handles them.
- t38 (call): Callers compare the identity and read its values as data, never as text, because failure-identity#compare-identity-not-text.
- t39 (call): Invalid input is one error that carries every wrong field's path and message, because failure-identity#split-by-what-caller-acts-on.
- t40 (call): Each error's text stays exactly its README string, because t22.
- t41 (call): The HTTP status is turned into an identity where the client reads the transport's response, because failure-identity#translate-at-entry.

*ListOrders and its deprecation*
- t42 (call): ListOrders keeps sending the same single request and returning the same result, because "callers' existing tests with the recorded-response transport keep passing".
- t43 (call): ListOrders is marked deprecated and its doc names the replacement, because grow-dont-break#deprecate-external-contracts.
- t44 (call): ListOrders is removed only in next September's major version, because t2.
- t45 (call): The deprecation and the removal date are announced in the release notes and changelog, because grow-dont-break#announce-major-break.

*Transports*
- t46 (call): The new transport method goes on a new interface that extends today's, and the client checks for it at runtime, because grow-dont-break#add-new-alongside-old.
- t47 (call): The retrying transport retries only rate-limited answers, because "retries with backoff when it hits rate limits".
- t48 (call): The three transports share no extracted base, because earned-abstraction#evaluate-at-three.
- t49 (call): The shared transport suite is not exported, because intentionally-public#promote-on-concrete-need; not exported: no caller asked.

*Structure, time and release*
- t50 (call): Turning status and body into an error, parsing field errors, deciding whether a next page exists, and working out each backoff delay are pure functions, because compute-or-coordinate#logic-apart-from-collaborators.
- t51 (call): Walking the pages and running the retrying transport are coordinators that receive their transport and clock through constructors, because testing__unit#collaborators-received-set-up.
- t52 (call): No data is written by more than one part, because boundary-communication#find-shared-data.
- t53 (call): Any instant the library reads, such as a Retry-After date, is converted to UTC on entry, because utc-computation#utc-unless-one-zone-matters.
- t54 (call): Waits between retries are measured on a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t55 (call): Nothing is behind a flag, because flag-your-changes#decide-what-needs-flag: every addition is opt-in.
- t56 (call): Each epic ships in its own release, because many-more-much-smaller-steps#shared-rollback-fate.
- t57 (call): Structural and behavioural changes go in separate commits, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t58 (call): The signals before a release are the black-box, compliance, contract, API-compatibility and README-string checks in CI, any of which blocks the release, because dont-fly-blind#no-failure-signals.
- t59 (call): New names start unexported, and only what callers call is exported, because intentionally-public#default-unexported.
- t60 (call): The feature's reasoning lives in this design file, because say-it-once#feature-reasoning-in-design-doc.
- t61 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero: no new runtime or release path.
- t62 (call): Epic B is cut into not found, rate limited and invalid input, with not found first, because thin-vertical-slice#one-slice-not-split and t27.
- t63 (call): Epic C stays one slice, because thin-vertical-slice#one-slice-not-split.

**Questions**

**t64:** What packages does the module have? Specifically:
- Which packages hold the client, the transport interface and the two transports?
- Is the client a struct, or an interface that callers might mock? Adding a method to an interface would break their mocks.
- What is the module's `go` directive? Range-over-func iterators need 1.23, and raising the minimum would break callers on older Go.

**t65:** Please paste the transport interface's method signatures. Also, how does the recorded-response transport match a request to a recording (method, path, query, body?), and what is its file format? I can only pick the extra method you handed me once I see these. I'll tell you the pick and the reason in the next message.

**t66:** Should the retrying transport wrap any transport, including the recorded one and callers' own, or should it talk HTTP itself? I'd pick wrap, so callers can add retries on top of whatever transport they use today.

**t67:** Which list calls exist besides ListOrders? Want 1 says "list calls". Each one that pages would be its own slice in epic A.

**t68:** About the API's cursors:
- Does each page carry an opaque next cursor?
- Does a cursor expire, and if so after how long?
- Can callers choose the page size?
- Is the order of results stable across pages?

**t69:** Resuming after a crash. The caller saves the cursor of the page they're on and resumes from it, so up to one page of orders they already processed comes back again. The options:
- (a) Accept that: a cursor per page, and callers must tolerate repeats within that page.
- (b) Something finer, which the API's page cursors may not allow.

I'd pick (a).

**t70:** Does listing change anything in the orders API, and does anything there mark an order as handled? I'd say no on both: listing only reads, and the caller's saved cursor is the only mark of progress, kept by the caller.

**t71:** Should the library keep any copy of orders? I'd recommend no copy: orders stay findable by id in the API, and the library stores nothing between calls.

**t72:** Please accept, in your own words, each of these losses that resuming can lead to, or tell me what should happen instead:
- (a) An order the account deletes between pages, or before a resume, is not listed.
- (b) If the API removes orders or expires cursors on its own, a resume can miss orders or fail. Does it do either?
- (c) An order that is gone by the time a resume fetches its page is not delivered.

**t73:** Does the API guarantee that a request answered with 429 had no effect? If yes, I'd retry every method. If not, I'd retry only reads, so a retry never creates an order twice.

**t74:** Does the API send Retry-After on a 429? If so, is it in seconds or as a date? If it does, I'd have the rate-limited error carry it as data and have the transport wait at least that long.

**t75:** What retry policy should the retrying transport use? My pick:
- up to 3 retries;
- the first wait 1s, doubling each time, with no wait over 30s and full jitter;
- Retry-After overrides the computed wait when it is longer;
- callers can change the retry count and the cap through constructor options.

**t76:** Is each README string the whole text of today's error, or do some errors carry more after it, such as the order id? The tests need to know exactly what text must stay the same.

## Turn 3 (owner)

t64: There's one package at the module root holding the client, the transport interface and the HTTP transport; the recorded-response transport is in a `recorded` subpackage. The client is a struct, not an interface. The `go` directive is 1.21. The next two items are your call; tell me what you pick and why: whether new names go in new packages, and whether to use iterators given 1.21.

t65: Today's interface has one method: `Do(ctx context.Context, req *Request) (*Response, error)`. The recorded transport matches on method, path and query, not the body. Recordings are JSON files, one per request, holding the status, headers and body. Which method to add is your call; tell me the pick and why.

t66: Your call; tell me what you pick and why. As a product goal, callers want retries on rate limits without giving up the transport they use today.

t67: ListOrders is the only list call today.

t68:
- Yes, each page carries an opaque next cursor, which is absent on the last page.
- Cursors expire 24 hours after they're issued.
- Callers can choose the page size, from 1 to 100, with a default of 50.
- Order is stable across pages, by creation time and then id.

t69: Agreed on (a). Callers must tolerate repeats within the page they resume.

t70: Agreed: listing only reads, nothing marks an order as handled, and the caller's saved cursor is the only progress mark.

t71: Your call; tell me what you pick and why. From the product side, orders stay findable by id in the API.

t72:
- (a) Accepted: an order deleted between pages or before a resume is simply not listed.
- (b) The API never removes orders on its own. Cursors do expire after 24 hours, so a resume with an expired cursor fails with an error, and the caller must restart the listing from the beginning.
- (c) Accepted: an order that's gone by the time its page is fetched isn't delivered.

t73: Yes. A 429 is rejected before any processing, so it had no effect.

t74: Yes, Retry-After is sent on 429, in seconds.

t75: Accepted as you wrote it.

t76: Most README strings are the whole text. The exception is not found, where the README string is followed by the order id ("orders: not found: <id>"). Callers match on the prefix there, so the prefix must stay exactly as it is.

## Turn 4 (session)

Your answers settle most of the design. Where you handed an item back I've made the pick below, with the reason. One answer contradicts an earlier one (t89), and a few facts are still missing.

**Calls**

*Settling t64*
- t77 (call): New listing and error names go in the root package, because t64.
- t78 (call): The retrying transport gets its own subpackage, as `recorded` has, because t64.
- t79 (call): The `go` directive stays at 1.21 and nothing uses range-over-func, because grow-dont-break#classify-additive-or-subtractive: a newer toolchain is something existing callers would have to supply.
- t80 (call): Listing all orders returns a scanner-style value with Next, the current order, Err and the current page's cursor, because the session's pick, owner deferred: Go developers know this shape from bufio.Scanner and sql.Rows.
- t81 (call): Listing takes an optional starting cursor, so a saved cursor resumes, because t69.

*Settling t65 and t66*
- t82 (call): The retrying transport wraps whatever transport is passed to its constructor, because the session's pick, owner deferred: callers keep the transport they use today.
- t83 (call): No method is added to the transport interface, and t46 is withdrawn, because the session's pick, owner deferred: a wrapper only needs to call `Do` again.

The retrying transport reads the request body once and sends a fresh copy on each attempt. So nothing changes for callers' own transports or the recorded transport, and t29 keeps guarding the interface.

*Settling t71 and t72*
- t84 (call): The library keeps no copy of orders, because the session's pick, owner deferred: orders stay findable by id in the API.
- t85 (call): An expired cursor gets its own identity, because failure-identity#give-failure-identity: callers restart the listing on it (t72).
- t86 (call): The rate-limited error carries Retry-After as a duration, because failure-identity#compare-identity-not-text.

*Cutting epic A*
- t87 (call): Epic A is cut, in this order, into listing all orders as they arrive, resuming from a saved cursor, and deprecating ListOrders, because thin-vertical-slice#one-slice-not-split.

**Questions**

**t88:** What is the root package called? Is it `orders`? Every exported name I propose has to extend it without repeating it (domain-first-packaging#exports-extend-package-name).

**t89:** Two answers disagree on the not-found text. t22 gives `orders: order not found`, but t76 gives `orders: not found: <id>`. Which exact prefix do callers match today?

**t90:** For a request with an expired cursor, what HTTP status and body does the API send? This would be a new error with no README string yet, so its text is new. I'd pick `orders: cursor expired`.

**t91:** What should the retrying transport's subpackage be called? Candidates:
- `retry`: says what it does on every call it wraps. It could mislead readers into thinking it retries every failure, not only rate limits. `retry.Transport` reads well.
- `ratelimit`: names the trigger. It misleads, because it sounds like it limits the caller's own rate.
- `backoff`: names how it waits. It misleads, because it sounds like a general backoff helper with no transport in it.
- `throttle`: names the API's answer from the caller's side. It is ambiguous between being throttled and throttling.

I recommend `retry`, per domain-first-packaging#name-for-domain: it names what the package is responsible for, and t47 limits what it retries.

**t92:** Here are the out-of-scope lines I'd offer. Strike or keep each one:
- Epic A:
  - Choosing a page size. The API's default of 50 is used.
  - A separate call that returns one page at a time.
  - List calls other than orders. None exist (t67).
- Epic B:
  - Identities for unauthorized and server error (t37).
  - Rewording any error text that has already shipped.
- Epic C:
  - Retrying anything other than rate-limited answers (t47).
  - The recorded transport replaying different answers to the same request, such as a 429 and then a 200.
  - Exporting the shared transport suite (t49).

## Turn 4 (owner)

t88: Yes, the root package is `orders`; that's why every shipped error string starts with `orders:`.

t89: t22 is right. Callers match `orders: order not found` exactly, as listed in the README. Ignore t76.

t90: The API sends 410 Gone with a JSON body `{"error": "cursor_expired", "message": "cursor has expired"}`. `orders: cursor expired` is fine as the new text.

t91: Your call. Tell me what you pick and why.

t92: Keep all of them. None of these need to be in this round, and the page-at-a-time call can come later if callers ask for it.

## Turn 5 (session)

Thanks. t89 means each shipped text stays exactly as the README lists it, so t40 holds as written. t91 is settled below. Before I draft, three things are still open: two edge cases and the file name.

**Calls**

*Names and exports*
- t93 (call): The subpackage is `retry`, because the session's pick, owner deferred: it names what the package is responsible for (domain-first-packaging#name-for-domain).
- t94 (call): The subpackage exports `retry.Transport`, built by `retry.New` around any `orders.Transport`, because domain-first-packaging#exports-extend-package-name.
- t95 (call): The options are `retry.MaxRetries`, `retry.MaxWait` and `retry.WithClock`, because the session's pick: they read clearly where they're called.
- t96 (call): `retry.Clock` has one method, `After(time.Duration) <-chan time.Time`, because the session's pick: waiting is all it needs.
- t97 (call): Listing all orders is `(*Client).ScanOrders`, which returns `*orders.Scanner`, and `orders.StartAt(cursor)` resumes, because domain-first-packaging#exports-extend-package-name; not `orders.OrderScanner`: repeats the package name.

*Errors*
- t98 (call): The identities are `orders.ErrNotFound`, `orders.ErrRateLimited`, `orders.ErrInvalidRequest` and `orders.ErrCursorExpired`, which callers check with `errors.Is`, because failure-identity#compare-identity-not-text.
- t99 (call): Values come through `errors.As`: `*orders.InvalidRequestError` carries `Fields []orders.FieldError`, each with a `Path` and a `Message`, and `*orders.RateLimitError` carries `RetryAfter`, because failure-identity#compare-identity-not-text.
- t100 (call): A 400 or 422 is invalid input even when its body names no fields, because the session's pick: the status alone decides the identity.
- t101 (call): A 410 whose body has error `"cursor_expired"` is the expired-cursor identity, with the text `orders: cursor expired`, because t90.

*Retrying*
- t102 (call): When retries run out, the retrying transport returns the last 429 response, and the client turns it into the rate-limited error, because failure-identity#translate-at-entry.
- t103 (call): If the context is cancelled during a wait, the call ends at once with the context's error, because the session's pick: the usual Go context behaviour.
- t104 (call): The random part of each jittered wait is passed into the delay computation, because compute-or-coordinate#logic-apart-from-collaborators.

**Questions**

**t105:** t75 caps every wait at 30s, but Retry-After overrides the computed wait when it is longer. What happens when the API sends a Retry-After longer than 30s, such as 60?
- (a) Wait the full Retry-After anyway.
- (b) Stop retrying and return the rate-limited error at once, carrying `RetryAfter` 60s, so the caller decides.

I'd pick (b), so a call never waits longer than the cap the caller set.

**t106:** The epic C happy path you approved in t27 can't hold with full jitter. Its last line was "the second wait longer than the first", but with jitter the first wait is anywhere up to 1s and the second anywhere up to 2s, so the second can be the shorter one. I'd rewrite it so the waits are certain, and prove jitter in unit tests:

```gherkin
Scenario: a rate-limited call succeeds after the transport waits and retries
  Given a client built with the retrying transport
  And the API answers the first request for order "ord-1" with rate limited and Retry-After 1
  And the API answers the second request for order "ord-1" with rate limited and Retry-After 2
  When the caller gets order "ord-1"
  Then the caller receives order "ord-1"
  And the transport waited 1s and then 2s before it
```

Do you approve this version?

**t107:** What should I name the markdown file for the design and the stories? I'd pick `orders-client-improvements.md` in the working directory.

## Turn 5 (owner)

t105: (b). Stop retrying and return the rate-limited error carrying RetryAfter 60s, so the caller decides. A call should never wait longer than the cap the caller set.

t106: Approved as written: certain waits in the story, with jitter proven in unit tests.

t107: Keep it to one markdown file. The name is your call; `orders-client-improvements.md` in the working directory works for me.

## Turn 6 (session)

I've written the design and seven stories to `orders-client-improvements.md` in the working directory. Every design choice is in a table that says what was decided and who decided it: a strategy step, your answer, or my pick where you handed it back.

**Design.** The main departures from what you might expect:
- **No method is added to the transport interface** (t83). The retrying transport wraps whatever transport the caller already uses and only needs to call `Do` again. That keeps callers' own transports and the recorded one working unchanged.
- **No range-over-func iterators** (t79). They need Go 1.23, and your module is on 1.21, so raising it would break callers on older Go. Listing all orders returns a scanner instead, shaped like `bufio.Scanner`.
- **Error texts stay exactly as the README lists them** (t40). The new checkable errors put their details, like the wrong fields or the Retry-After wait, on the error as data rather than in the text.

**Stories**

| Story | Title | Depends on |
|---|---|---|
| A1 | Read every order of a large account as it arrives (slice 1) | none |
| A2 | Resume a listing where a crashed run left off | A1, B3 |
| A3 | Tell ListOrders callers what replaces it and when it goes | A1 |
| B1 | Handle a missing order in code (slice 1) | none |
| B2 | Know how long to wait after a rate limit | B1 |
| B3 | Show the caller every field their request got wrong | B2 |
| C1 | Retry my rate-limited calls without changing my transport (slice 1) | B2 |

The B stories and A2 all change how an HTTP status becomes an error, so they run one after another. A1 and A3 can run alongside them, and C1 can start once B2 lands.

**Changes from what you approved:**
- I changed epic A's happy-path values to 120 orders in pages of 50, from 250 in pages of 100. You kept page size out of scope, so the API's default of 50 is what the tests will see.
- The not-found text is `orders: order not found`, following t89, so I didn't use the id suffix from t76.

The story-definition process asks for a feedback pass over the session before showing the stories. I had no way to load that step here, so it wasn't run and there's no counts line.

**t108:** Do you approve these stories as written? If not, tell me which story or line to change.

## Turn 6 (owner)

t108: Approved as written; just make sure A3 tells callers ListOrders goes away in next September's major version, not before. DONE

## Turn 7 (session)

I've updated A3 in `orders-client-improvements.md`. ListOrders' `Deprecated:` doc now says it keeps working until next September's major version and is removed in that version, not before. The changelog and release notes must say the same. The rest of the file is unchanged from what you approved.

The stories are ready to pick up in the order of the dependency summary at the end of the file. A1 and B1 can start now, in parallel.

## Turn 7 (owner)

DONE

