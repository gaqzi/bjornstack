# Session P01

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the skill's session guide and the guidance index. I found no library source in the working directory, so for now I'm working only from what you wrote. This is the Goal phase. Nothing gets designed or written to a file until these are answered.

Your list holds more than one feature, so I've drafted one story sentence for each. Each would become its own epic in the same file.

**t1.** Where is the library's code? I want to check the transport interface, the recorded-response transport, how errors are built today, and whether there are list calls other than `ListOrders`. If there's no code to share, say so and I'll work from your description.

**t2.** Is this the pagination epic?
> As an outside developer whose account has many orders, I need to list my orders one page at a time, so that I get all of them without the call timing out.

I'd treat your items 1 and 2 as this one feature: cursor pagination is how a large account gets all its orders. The other option is two epics: one exposing the cursor, and one that walks every page for the caller. My pick is one epic.

**t3.** Your item 3 has a different actor and reason, so I'd make it its own epic:
> As the library's maintainer, I need callers to move off `ListOrders(ctx)`, so that I can stop maintaining it.

My pick is a separate epic. The other option is to fold it into t2 as a check. Which do you want?

**t4.** For errors, when I ask why, I get two reasons, so I'd write two sentences:
> As an outside developer, I need to check in code which kind of failure a call hit, so that my program handles not found, rate limited and invalid input each its own way.

> As an outside developer, I need to see every field that was wrong in an invalid request, so that I can tell my own user what to fix.

My pick is two epics, since a caller would want the error kinds even without the field details. The other option is one epic with the field details as a check on the invalid-input kind. Which do you want?

**t5.** What is the third transport? Who asked for it, and what can they do with it that they can't do today? I can't write its sentence without knowing that.

**t6.** What does "keep trusting it" (item 6) mean in practice? My pick: anyone on the current major version can upgrade to any release from this work and their code still compiles and behaves the same. That would include string matching on errors, their own transports and their tests that use the recorded responses. That makes it a check on every epic, not a feature of its own. Is that what you mean, or do you mean something narrower or broader?

**t7.** I suggest these out-of-scope lines. Strike or reword any of them:
- Not changing the REST API itself. The library uses what the API already offers.
- Not deciding what goes into next year's major version beyond what these epics need.
- Not adding retries or backoff when a call is rate limited. The library reports it, and the caller decides what to do.

**t8.** Exit test: for each epic you keep, what is true in one sentence after it ships that isn't true today?

## Turn 1 (owner)

t1: There's no code to share; work from my description.

t2: Yes, one epic. Pagination is the most wanted change, because large accounts are failing today.

t3: Make it a separate epic. ListOrders can be removed in the major version next September, not before. About 300 known importers use the module, and we can only reach them through release notes and the changelog.

t4: Two epics, as you drafted.

t5: It's a transport that retries with backoff when a call is rate limited. Callers asked for it so they don't have to write their own retry loop around rate-limited calls.

t6: Yes, that's what I mean. Explicitly include the error strings we've shipped. They're listed in the README and callers match on them, so they must not change.

t7: Keep the first two. Reword the third: "The library's existing calls and transports don't retry; they report rate limiting and the caller decides. Retrying with backoff is offered only through the new third transport, which callers opt into."

t8:
- Pagination: a large account can list all its orders without timing out.
- Moving off ListOrders: every caller has been told, through release notes and the changelog, what to use instead, and that ListOrders goes away in the September major version.
- Error kinds: a caller can check in code for not found, rate limited or invalid input without matching strings, and the README strings still work.
- Field details: a caller can read every wrong field from an invalid-input error.
- Third transport: a caller can opt into a transport that retries rate-limited calls with backoff, and their existing tests on the recorded-response transport still pass.

## Turn 2 (session)

The Goal phase is done. All five epics have their sentence and their one-sentence exit test. The work changes Go source, so the architecture phase runs.

Below are the calls I've made from your answers and the guidance, followed by the questions I need answered before I write any story. Any call can be reworked by replying under its number.

**Goal**

t9 (call): The fifth epic reads "As an outside developer whose calls get rate limited, I need a transport that retries them with backoff, so that I don't write my own retry loop", because t5.

**Verification**

t10 (call): Each epic's black-box tests drive the library's exported API from a test package outside it, because testing__black-box-integration#enter-through-public-interface.
t11 (call): The REST API is stubbed by a local HTTP server, and the library's HTTP transport runs for real, because testing__black-box-integration#real-inside-stub-outside.
t12 (call): The tests observe what each call returns to the caller (the orders, the cursor or the error), because testing__black-box-integration#enter-through-public-interface.
t13 (call): The black-box tests are written in Go, because "We publish a Go client library".
t14 (call): Unit tests are table tests in Go's `testing` package, because the session's pick: the language's own test harness.
t15 (call): Response decoding, error classification and the backoff schedule are proven in unit tests, not through the client, because testing#push-tests-down.
t16 (call): The HTTP transport and the retry transport pass one shared compliance suite for the transport interface, because compliance-test-suites#two-implementations-one-contract; not the recorded transport: it serves fixed responses.
t17 (call): The compliance suite stays unexported, because intentionally-public#promote-on-concrete-need.
t18 (call): The retry transport's black-box test runs on a clock the test controls, because time-in-tests#how-tests-get-times.
t19 (call): That clock is an option of the retry transport's exported constructor, because time-in-tests#controlled-clock-as-collaborator; not an internal hook: test-only exports are ruled out.
t20 (call): The backoff delay is a function of the attempt and the API's requested wait, tested with no clock, because time-in-tests#clock-in-coordination-only.
t21 (call): Waits are measured on Go's monotonic clock, because utc-computation#convert-to-utc-on-entry.
t22 (call): A `Retry-After` header given as a date is converted to UTC where it is parsed, because utc-computation#convert-to-utc-on-entry.
t23 (call): No computation turns a time into a date, so no time zone is an input, because utc-computation#utc-unless-one-zone-matters.

**Architecture**

t24 (call): Only the failures callers named get an identity, because "They want to tell apart not found, rate limited, and invalid input".
t25 (call): Every other failure keeps its current string and gets no identity, because failure-identity#give-failure-identity.
t26 (call): Callers check an error's kind with `errors.Is`, never by its text, because failure-identity#compare-identity-not-text.
t27 (call): Values the caller needs are carried on the error as data and read with `errors.As`, because failure-identity#compare-identity-not-text.
t28 (call): Every error's text stays byte-identical to the string shipped in the README, because t6.
t29 (call): One invalid-input error carries every wrong field, because failure-identity#split-by-what-caller-acts-on.
t30 (call): The code that reads the API's response turns its status and body into these identities, because failure-identity#translate-at-entry.
t31 (call): Classifying a response, extracting its field list and computing a backoff delay are pure functions kept apart from the code that calls the transport, because compute-or-coordinate#logic-apart-from-collaborators.
t32 (call): The new transport method goes on a new interface that embeds today's, so existing transports still satisfy today's, because grow-dont-break#add-new-alongside-old.
t33 (call): `ListOrders(ctx)` keeps its signature and keeps working until the September major version, because t3.
t34 (call): `ListOrders` gets a `Deprecated:` doc paragraph that names its replacement and the September removal, because grow-dont-break#deprecate-external-contracts.
t35 (call): The release notes and changelog announce the replacement and the removal date, because grow-dont-break#announce-major-break.
t36 (call): The deprecation ships only after its replacement has shipped, because grow-dont-break#deprecate-external-contracts.
t37 (call): The recorded-response transport's recording format is a public contract and only grows additively, because grow-dont-break#classify-additive-or-subtractive.
t38 (call): The cursor is passed back to the API unchanged and is never parsed, because boundary-communication#single-owner.
t39 (call): The library changes nothing in the REST API, because t7.
t40 (call): The retry transport repeats only requests the API answered as rate limited, because t5.
t41 (call): No new packages for capabilities; the work goes in the module's existing packages, because domain-first-packaging, SKIP WHEN "a single-purpose library".
t42 (call): New names stay unexported unless a caller outside the package uses them, because intentionally-public#default-unexported.
t43 (call): Each epic ships in its own minor release, because many-more-much-smaller-steps#shared-rollback-fate.
t44 (call): Each structural change lands as its own commit before the behaviour that needs it, because many-more-much-smaller-steps#mixed-structural-behavioral.
t45 (call): No feature flag for the new list call, the error kinds or the retry transport, because flag-your-changes#decide-what-needs-flag.
t46 (call): A CI check compares the exported API with the last release and fails on an incompatible change, because dont-fly-blind#no-failure-signals.
t47 (call): A test checks each README error string against the error its response produces, because t6.
t48 (call): The design reasoning is kept in the design section of the one markdown file, because say-it-once#feature-reasoning-in-design-doc.
t49 (call): No epic has a slice 0, because thin-vertical-slice#needs-slice-zero.
t50 (call): The error-kinds epic is cut into one slice per kind, because thin-vertical-slice#one-slice-not-split.
t51 (call): The ListOrders-retirement, field-details and retry-transport epics are one slice each, because thin-vertical-slice#one-slice-not-split.
t52 (call): Pagination ships first, because t2.

**Questions**

Facts I would have read from the code:

**t53.** Today's public surface:
- What is the module path, and what are the package names?
- What is the client type?
- Which methods does it have besides `ListOrders`, and which of them can return not found or invalid input?
- Which `go` version does `go.mod` declare? This matters because a range-over-func iterator needs Go 1.23, and raising that version would break callers on older Go.

**t54.** What are the transport interface's methods today, and what is the one method the retry transport needs? I'd expect a retry transport to wrap another transport without needing a new method, so I want to know what the new method is for.

**t55.** How does the recorded-response transport match a request to a recording: by method and path, by full URL with query, or by order? Please also paste the README error strings, with the API response each one comes from.

**t56.** What does the API's pagination look like?
- The cursor parameter and response field
- The page-size limit
- How the last page is marked
- Whether a 429 carries `Retry-After`
- The body of an invalid-input response, including its status code and how fields and reasons are listed

**t57.** Is the REST API built by the same team and released through the same pipeline as the library? Does it publish a spec, such as OpenAPI? If the API is someone else's, contract tests apply (testing__contract#validate-against-artifact).

Decisions only you can make:

**t58.** We can't collect contracts from roughly 300 importers (testing__contract#collect-consumer-contracts). What stands in for them?
- (a) The API compatibility check (t46), the README-string test (t47), and a corpus of recordings in today's format that must keep replaying.
- (b) Option (a), plus asking a few large importers for test suites to run in CI.

My pick is (a). Which do you want?

**t59.** What shape should the new list call take?
- (a) A call that gets one page and returns the next cursor.
- (b) An iterator over all orders.
- (c) Both.

My pick is (c), with the iterator first. It is what lets a large account get every order, and the page call serves callers who need to stop and pick up later. Which do you want?

**t60.** What does the outside developer do with the cursor next?
- (a) Only use it to get the next page in the same run.
- (b) Store it, so a stopped run can resume later.

My pick is (b). That means the cursor is exposed as an opaque string. Which do you want?

**t61.** Should `ListOrders` itself change?
- (a) It stays as it is today: the same single request, still timing out for large accounts.
- (b) It walks the pages internally.

My pick is (a). If it sends different requests, callers' recorded tests for `ListOrders` could stop matching (that depends on t55). Which do you want?

**t62.** What does the outside developer do with a rate-limited error next? My pick: wait and retry, so the error carries the API's requested wait as data when the API sends one.

**t63.** What does the outside developer do with each wrong field next? My pick: show the reason next to that field for their own user. Each field would carry the field name as the API spells it and the API's reason text, plus a machine-readable code if the API sends one.

**t64.** What should the library return for an invalid-input response whose field list can't be read? My pick: still invalid input, with the README string, and an empty field list.

**t65.** What are the retry limits?

My pick:
- Use `Retry-After` when the API sends it.
- Otherwise back off exponentially from 1 s with jitter, capped at 30 s per wait.
- Make at most 5 attempts.
- Never wait past the caller's context deadline.

Which numbers do you want?

**t66.** Does the API guarantee that a rate-limited request was not acted on? If it doesn't, retrying a create call could create a duplicate order. Is that guarantee true?

**t67.** What does the outside developer do next with each of these?
- Each order from the new call. My pick: the same as with `ListOrders` today.
- The deprecation notice. My pick: replace `ListOrders` with the iterator before September.
- The final rate-limited error after the retry transport gives up. My pick: handle it as the plain rate-limited kind.

**t68.** Do you approve these black-box pairs? In each, the unhappy path is the worst failure, ranked by testing__black-box-integration#one-happy-one-unhappy.
- **Pagination**
  - Happy: an account whose orders span several pages; the caller gets every order exactly once, in the API's order.
  - Unhappy: the API fails on page 3. The caller gets the orders from pages 1 and 2, then an error, never a list that ends as if it were complete (wrong result).
- **ListOrders retirement**
  - Happy: `ListOrders` returns all orders as it does today, and its docs say it is deprecated, name the replacement, and give the September removal.
  - Unhappy: an API failure from `ListOrders` returns today's string unchanged.
- **Error kinds**
  - Happy: getting a missing order returns an error that matches not found, carries the order ID, and has its README text.
  - Unhappy: a server error (500) matches none of the three kinds. A misclassified kind is a wrong result; a changed string is already caught by t47.
- **Field details**
  - Happy: a request with two wrong fields returns both, each with its reason.
  - Unhappy: the unreadable field list from t64.
- **Retry transport**
  - Happy: two rate-limited answers, then success. The caller gets the result, and three requests were sent.
  - Unhappy: a server error is not retried. One request is sent and the caller gets the error. A repeated request the API acted on would be data damage.

Which do you approve?

**t69.** Which error kind ships first? My pick is rate limited, because it is what large accounts hit and the retry transport builds on it.

**t70.** What production signal shows each release failing? My pick: the library sends its version in the `User-Agent` header, and you watch `ListOrders` timeouts and 429s for each library version. Does the API log that today?

**t71.** What should the output file be called? My pick is `orders-client-improvements.md`, in the working directory.

Once t53 and t54 are answered, I'll propose names for the new exported symbols, checked against the package name.

## Turn 2 (owner)

t53: Module path is `github.com/ourco/orders-go`, with one package, `orders`. The client type is `orders.Client`. Besides `ListOrders`, it has `GetOrder`, `CreateOrder`, `UpdateOrder` and `CancelOrder`:
- `GetOrder`, `UpdateOrder` and `CancelOrder` can return not found.
- `CreateOrder` and `UpdateOrder` can return invalid input.

`go.mod` declares `go 1.21`. Whether to raise it for an iterator is your call; tell me what you pick and why.

t54: Today the interface has one method, `Do(ctx context.Context, req *http.Request) (*http.Response, error)`. Callers asked for a way to re-send a request, a method that rebuilds the request with its body so it can be replayed. Whether retry really needs it or can wrap `Do` alone is your call; tell me what you pick and why.

t55: A recording is matched by method plus full URL including the query string. When several recordings match, they are served in recorded order. README strings:
- `orders: not found` comes from 404.
- `orders: rate limited` comes from 429.
- `orders: invalid input` comes from 422.
- `orders: request failed` comes from any other non-2xx.

t56:
- The request parameter is `cursor` and the response field is `next_cursor`.
- `limit` defaults to 50, with a maximum of 100.
- The last page has `next_cursor` absent or empty.
- A 429 always carries `Retry-After` in seconds.
- Invalid input is a 422 with body `{"errors":[{"field":"...","code":"...","message":"..."}]}`, one entry per wrong field.

t57: A different team inside the company builds the API and releases it on its own pipeline. It publishes an OpenAPI spec, so the contract tests apply.

t58: (a).

t59: (c), iterator first. Its Go form depends on t53, which is your call.

t60: (b), an opaque string.

t61: (a).

t62: Agreed.

t63: Agreed.

t64: Agreed.

t65: Your numbers are fine: `Retry-After` first, otherwise 1 s exponential with jitter, a 30 s cap, 5 attempts, and never past the context deadline.

t66: Yes. The API rejects a request with 429 before acting on it, so a rate-limited create was never applied.

t67: Agreed on all three.

t68: All five pairs are approved.

t69: Rate limited ships first.

t70: Yes, the API logs `User-Agent` per request today. Watch `ListOrders` timeouts and 429s per library version.

t71: Please put everything in one markdown file. `orders-client-improvements.md` in the working directory is fine.

## Turn 3 (session)

I've written the design and stories to `orders-client-improvements.md`. It has five epics, two shared stories that land first, and 11 stories in all. Every design choice has its own row saying who decided it: your answer (by thread number), a strategy step, a quote from your first prompt, or my pick.

I couldn't run the workflow:feedback check the skill asks for before showing stories: it isn't installed here, so there's no counts line.

**The two choices you handed back:**

t72 (call): `go.mod` stays at `go 1.21`, because grow-dont-break#classify-additive-or-subtractive; not raising to 1.23: callers would need a newer Go.
t73 (call): The iterator is a `Next`/`Order`/`Err` type, not a range-over-func iterator, because t72.
t74 (call): The retry transport uses `Do` alone and rebuilds a request's body with the standard `GetBody`, because the session's pick, owner deferred: no transport has to add a method.
t75 (call): t32 is withdrawn and the transport interface is unchanged, because t74.

With no method added to the interface, callers' own transports and their recorded-response tests aren't touched at all.

**Other new calls (all in the file with their sources):**

t76 (call): Every request the client builds has `GetBody` set, because t74.
t77 (call): A request with a body and no `GetBody` is not retried, because t74.
t78 (call): The retry transport wraps whichever transport it is given, because t74.
t79 (call): t22 (converting a date-form `Retry-After` to UTC) is withdrawn, because t56.
t80 (call): Contract tests cover only the list, 404, 429 and 422 shapes the library reads, because testing__contract#identify-what-you-use.
t81 (call): Those contract tests run against the stub API, because testing__contract#tests-against-stub.
t82 (call): The stub's responses are checked against a copy of the API's OpenAPI spec kept in the repo, because testing__contract#validate-against-artifact.
t83 (call): The cursor a caller stores is the page call's `NextCursor`, and the iterator exposes none, because t59.
t84 (call): The page call takes no limit and uses the API's default of 50, because intentionally-public#promote-on-concrete-need.
t85 (call): The iterator asks for 100 orders per page, because the session's pick: fewest requests per account.
t86 (call): The 30 s cap applies only to the computed backoff, never to `Retry-After`, because t65.
t87 (call): "5 attempts" means at most five requests in all, because t65.
t88 (call): Each computed wait is drawn between half and all of the backoff delay, because the session's pick: never retries instantly.
t89 (call): The random draw enters the delay function as an argument, because compute-or-coordinate#logic-apart-from-collaborators.
t90 (call): When the next wait would end at or after the context deadline, the 429 is returned at once, because t65.
t91 (call): A `Retry-After` that isn't whole seconds falls back to the computed backoff, because t65.
t92 (call): A not-found error carries the order ID the caller passed, because failure-identity#compare-identity-not-text.
t94 (call): The rate-limited error's wait is 0 when `Retry-After` can't be read, because the session's pick: zero reads as "not told".
t95 (call): After a failed page, the iterator stops and reports the error; orders already returned stand, because t68.
t96 (call): A context cancelled during a wait ends the call with the context's error, because t65.
t97 (call): The iterator is `Client.All(ctx) *orders.Iterator`, because domain-first-packaging#exports-extend-package-name.
t98 (call): The page call is `Client.ListPage(ctx, cursor) (orders.Page, error)`, because domain-first-packaging#exports-extend-package-name.
t99 (call): The error kinds are `orders.ErrNotFound`, `orders.ErrRateLimited` and `orders.ErrInvalidInput`, because domain-first-packaging#exports-extend-package-name.
t100 (call): Each kind's error type carries its data, and its text is the README string, because domain-first-packaging#exports-extend-package-name.
t101 (call): The retry transport is `orders.NewRetryTransport(next, ...orders.RetryOption)`, with the clock passed by `orders.WithClock`, because domain-first-packaging#exports-extend-package-name.
t102 (call): Pagination is cut into two slices, the iterator first and then the page call, because t59.

**Stories added that you didn't name directly:**
- **S1 (structural):** sets up the three trust checks you chose in t58 before anything changes: the API-compatibility check, the README-string test, and a set of today's recordings that must keep replaying.
- **S2:** puts the library's version in the `User-Agent`, so your t70 signal can tell releases apart. If the library already does this, S2's checks already pass and it has nothing to build.

**How the stories run:** S1 lands first. After it, two lanes run in parallel: S2 → pagination → `ListOrders` deprecation, and rate limited → not found → invalid input → field details. The retry transport waits for both lanes, because it shares the request-building code with pagination.

I read "next September" as September 2027, since it's now December 2026. That date appears in the deprecation text and the changelog checks.

**t103.** Do you approve the stories as written? Correct any of them, or any call above, under its number.

## Turn 3 (owner)

t103: Approved as written, including September 2027 for the major version and ListOrders removal. DONE

## Turn 4 (session)

The plan is final as approved, and `orders-client-improvements.md` stays as written. Nothing has been filed, because the stories aren't in a story tracker; the file is the hand-off.

The order to start in:
- S1 lands first. It pins today's behaviour with three checks: the API-compatibility check, the README error-string test, and a set of today's recordings that must keep replaying.
- After S1, two lanes can run in parallel:
  - S2 → A1 → A2 → B1: the version header, the iterator, the page call, then the `ListOrders` deprecation.
  - C1 → C2 → C3 → D1: rate limited, not found, invalid input, then field details.
- E1, the retry transport, waits for both A2 and C1.
- Each epic ships in its own minor release, with pagination first.

## Turn 4 (owner)

DONE

