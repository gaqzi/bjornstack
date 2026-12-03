# Session P03

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm working in the Goal phase. The working directory has no Go module (no `go.mod`), so I can't read the library's code. Facts like the transport interface, how errors are built today, and the module path come only from what you've told me unless you give me the code.

Your seven wants describe more than one feature. Each feature listed below is something you asked for, so each gets its own epic in the same file. Please answer each thread by number ("t3: …").

**t1.** Where is the library's code? If you can put it in this directory, or give me a path I can read, the transport interface, the error strings and the `ListOrders` signature will come from the code and not from guesses. My pick: point me at the repo.

**t2.** I'd split the work into these features. Each has one actor, one capability and one reason:

- **E1, listing:** As a developer whose account holds many orders, I need to walk my orders one page at a time, so that I can get every order without the call timing out. *(Wants 1 and 2. Cursor pagination on the other list calls is a part of this same capability, not a separate feature.)*
- **E2, error kinds:** As a developer calling the orders API, I need to check in code which kind of failure a call hit, so that my program can react to not found, rate limited and invalid input differently. *(Want 4.)*
- **E3, field problems:** As a developer whose request was refused as invalid, I need every wrong field named with its reason, so that I can fix them all before retrying. *(Want 5. I keep it separate from E2 because a caller would want the field list even if the error kinds didn't exist.)*
- **E4, retiring `ListOrders`:** As the library's maintainer, I need callers moved off `ListOrders(ctx)` before the next major version, so that I can delete it there. *(Want 3.)*
- **E5, third transport:** see t3.

My pick is this split. Is it right, or would you merge or reword any of them?

**t3.** What is the third transport, and what does the new method on the interface do? I need this to write E5's sentence: "As a developer who …, I need the … transport, so that …". In particular, does the new method matter only to the third transport, or should the HTTP and recorded-response transports support it too?

**t4.** Want 6, "the people who use the library today keep trusting it". I read it as a rule that every epic follows, not as a feature: within the current major version, code that compiles against the library today keeps compiling, and each error string callers match today stays exactly the same. That includes the custom transports callers wrote. My pick is that reading. Is it right, or does "trust" also mean something else to you, such as release notes or a deprecation period of a stated length?

**t5.** Exit test for E1: in one sentence, what is true after it ships that isn't true today?

**t6.** Exit test for E2: same question.

**t7.** Exit test for E3: same question.

**t8.** Exit test for E4: same question. In particular, is E4 done when `ListOrders` is marked deprecated and points to its replacement, or only when it's removed in the major version?

**t9.** Exit test for E5: same question.

Once these are answered I'll move on to verification and then architecture. This work changes code, so the architecture phase will run.

## Turn 1 (owner)

t1: There's no repo I can put here; work from what the first prompt and my answers describe.

t2: Your split is right; keep all five epics as worded.

t3: Callers want a transport that retries with backoff when the API rate-limits them. Only the retrying transport needs the new method's behavior. The HTTP and recorded-response transports must still work with the new interface, so callers' existing recorded-response tests keep passing. How you get there is your call; tell me what you pick and why.

t4: Yes, that reading is right, and trust also means two more things. First, every change and deprecation is announced in the release notes and changelog, because that's the only way we reach our roughly 300 importers. Second, deprecated things keep working until the major version next September. Also, the shipped error strings listed in the README must stay exactly as they are.

t5: A large account that times out on ListOrders today can page through every order without timing out.

t6: A caller can check in code whether a failure was not found, rate limited or invalid input, while the old error strings still match.

t7: A caller who gets an invalid-input error can read every wrong field and its reason from the error.

t8: E4 is done when ListOrders is marked deprecated, points to its replacement, and the deprecation is in the release notes and changelog. Removing it belongs to the major version next September, not to this epic.

t9: A caller can use a transport that retries with backoff on rate limits, and existing recorded-response tests and the HTTP transport behave as before.

## Turn 2 (session)

Goal is settled. Every epic changes code, so the architecture phase will run. This message is the verification phase. The **calls** are settled by the prompt or a strategy step; correct any of them by its number. The **questions** need your answer before I draft stories.

**Calls**

- t10 (call): The black-box tests are written in Go, because the prompt says "We publish a Go client library".
- t11 (call): Each black-box test drives the library's exported functions from a separate `_test` package, as an importer does, because testing__black-box-integration#enter-through-public-interface.
- t12 (call): The orders REST API is stubbed by an `httptest` server reached through the real HTTP transport, and the library's own code runs for real, because testing__black-box-integration#real-inside-stub-outside.
- t13 (call): Logic such as mapping a status to an error kind, reading field problems, computing backoff delays and following cursors is proven in unit tests, not through the public functions, because testing#push-tests-down.
- t14 (call): Unit tests are Go table tests run by `go test`, because the prompt says "Go client library".
- t15 (call): Each epic has one happy and one unhappy black-box scenario, because testing#budget-each-layer.
- t16 (call): Every transport that ships passes one shared compliance suite, run through a factory per implementation, because compliance-test-suites#two-implementations-one-contract: HTTP, recorded-response and retrying make three.
- t17 (call): The backoff delay is a function of the attempt number and the API's wait hint, unit-tested with no clock, because time-in-tests#how-tests-get-times.
- t18 (call): The retry sequence is tested with a clock the test controls, passed in where the retrying transport is built, because time-in-tests#controlled-clock-as-collaborator.
- t19 (call): The consumer-side contract tests cover only what the library uses (list with cursor, the 404, 429 and 400 responses) and run against the stub, because testing__contract#identify-what-you-use.

**Facts only you hold**

**t20.** Does the orders API publish a contract artifact, such as an OpenAPI spec? If it does, the contract tests also check their expectations against it (testing__contract#validate-against-artifact). My pick: yes, if one exists.

**t21.** What do the API's responses look like for:
- (a) invalid input: the body of a 400 response, and how it names each field and reason, for example `{"errors":[{"field":"quantity","reason":"..."}]}`;
- (b) rate limiting: does the 429 response carry `Retry-After`, in seconds or as a date;
- (c) a page: the name of the cursor field and how the last page is marked?

**t22.** Please paste the shipped error strings from the README. They go into the scenarios word for word.

**t23.** Does a 429 ever come back for a request the API has already carried out? If it never does, retrying a create after a 429 can't duplicate an order. My pick: it never does.

**t24.** What is the extra method the retrying transport needs, and what does it do? I'll choose the design in phase 3 as you asked, but I need its purpose to do that.

**t25.** Do any importers give you their own test expectations (consumer contracts) to run against the library (testing__contract#collect-consumer-contracts)? My pick: no. In that case the provider-side contract is the README error strings, the exported API (checked for breaking changes on every release), and a recording made with the current version, which must replay unchanged.

**What does the developer do with each output next?**

**t26.** A developer gets an **order** from a page walk. What do they do with it next? My pick: process it, for example sync it into their own system, and sometimes stop the walk early.

**t27.** A developer gets the **cursor** of a page. What do they do with it next? My pick: store it so they can resume the walk after a failure or a restart, without starting from the first page.

**t28.** A developer gets a **rate-limited error**. What do they do with it next? My pick: wait as long as the API asked and try again. The error would then carry that wait as data (failure-identity#compare-identity-not-text).

**t29.** A developer gets a **not-found error**. What do they do with it next? My pick: treat the order as gone, so the error carries the order ID it was about.

**t30.** A developer gets a **field problem** from an invalid-input error. What do they do with it next? My pick: show the reason next to the matching field in their own form, matched by the field name exactly as the API gives it.

**t31.** A developer sees the **deprecation notice** on `ListOrders`. What do they do with it next? My pick: switch to the page walk by following a migration note in the changelog.

**Black-box pairs: approve or change each**

**t32. E1, listing.**
- Happy: account A has 250 orders and the API serves 100 per page. The developer walks A's orders from the start and gets all 250, each order ID once, in the API's order.
- Unhappy: same account, and the API fails the third page with a 503. The developer gets 200 orders and then an error. The walk never ends as if it were complete.
- I ranked the unhappy case first because a short list taken as complete is a silent wrong result.

**t33. E2, error kinds.** The ranking is close, so here are the top two. My pick is (a).
- (a) A 500 from the API reported as not found. The caller may delete its local copy of the order, so this means **data lost**.
- (b) A README error string changes wording. Callers' string matching silently stops matching, so this is a **wrong result**.
- Happy: order "ord-404" doesn't exist. The developer fetches it, the error checks as not found for "ord-404", and its text is exactly the README string.
- Unhappy with (a): the API answers a fetch with 500. The error checks as none of not found, rate limited or invalid input.
- (b) would still be checked: the happy path asserts the exact string.

**t34. E3, field problems.**
- Happy: the developer creates an order with quantity 0 and an empty currency. The error checks as invalid input and lists both fields, each with the API's reason.
- Unhappy: the API answers 400 with a body the library can't read. The error still checks as invalid input, with no field problems, and its text says the details couldn't be read. I ranked this first because reporting it as another kind would send the caller down the wrong branch.

**t35. E4, retiring `ListOrders`.**
- Happy: the doc comment on `ListOrders` starts with `Deprecated:` and names its replacement, so `staticcheck` and `gopls` flag every call.
- Unhappy: a caller still on `ListOrders` gets every order exactly as before.

**t36. E5, third transport.** Two candidates for the unhappy case; my pick is (a).
- (a) A create answered with 500 is retried and the order is made twice. That means **data duplicated**.
- (b) Retries run out and the caller hangs.
- Happy: the API answers the first fetch of an order with 429 and `Retry-After: 2`, then 200. The developer, using the retrying transport, gets the order, and the second request went out no sooner than 2 seconds after the first.
- Unhappy with (a): the API answers a create with 500. Exactly one request is sent, and the developer gets the error.

## Turn 2 (owner)

t10–t19: no corrections.

t20: Yes. The orders API publishes an OpenAPI spec, so check the contract tests against it.

t21: (a) Yes, a 400 body is `{"errors":[{"field":"quantity","reason":"must be greater than 0"}]}`, with one entry per bad field and the field named as in the request JSON. (b) A 429 always carries `Retry-After` in seconds. (c) A page is `{"orders":[...],"next_cursor":"..."}`. The last page has `next_cursor` empty or absent.

t22: The README strings are `orders: order not found`, `orders: rate limit exceeded` and `orders: invalid request`.

t23: Agreed. A 429 never comes back for a request the API has already carried out.

t24: It lets the transport tell the library that a request was rate limited and how long the API asked it to wait. The retrying transport can then back off and resend the same request.

t25: Agreed, no consumer contracts. Use the README strings, the exported API check and a replayed current-version recording.

t26: Agreed.

t27: Agreed.

t28: Agreed.

t29: Agreed.

t30: Agreed.

t31: Agreed. Put the migration note in both the release notes and the changelog, since that's the only way we reach our ~300 importers. Also say there that `ListOrders` is removed in the major version next September.

t32: Approved.

t33: Approved with (a).

t34: Approved.

t35: Approved.

t36: Approved with (a).

Please write everything to one markdown file.

## Turn 3 (session)

Verification is settled. This message is the architecture phase. The calls below are settled by your answers or a strategy step; correct any of them by number. The questions after them are things only you can answer. I won't draft anything until they're answered.

**Calls**

- t37 (call): The library adds no new domain packages, because domain-first-packaging, SKIP WHEN: "a single-purpose library".
- t38 (call): How a response becomes an error kind, a wait or field problems is decided by one pure function of status, headers and body, because compute-or-coordinate#logic-apart-from-collaborators.
- t39 (call): Whether a page is the last one, and which cursor comes next, is a pure function of the page body, because compute-or-coordinate#logic-apart-from-collaborators.
- t40 (call): The page walk and the retrying transport are coordinators that receive their transport and clock already set up, because testing__unit#collaborators-received-set-up.
- t41 (call): That one pure function from t38 is the single owner of "this response is rate limited, wait N seconds", and the error mapping and every transport's new method both call it, because boundary-communication#single-owner.
- t42 (call): The recorded-response transport owns the recording format, and current recordings replay unchanged, because t25.
- t43 (call): The new method goes on a new interface that embeds the existing transport interface, which stays unchanged, because grow-dont-break#add-new-alongside-old.
- t44 (call): The library uses the new method only when a transport has it, checked with a type assertion, so a caller's own transport keeps compiling and working, because grow-dont-break#classify-additive-or-subtractive.
- t45 (call): The HTTP and recorded-response transports implement the new interface, because t3 says they "must still work with the new interface".
- t46 (call): The retrying transport wraps an inner transport the caller passes in, because failure-identity#translate-at-entry; not a standalone HTTP client, since then callers couldn't wrap their recordings.
- t47 (call): The three transports share no extracted base beyond the interface, because earned-abstraction#evaluate-at-three: they vary at different points.
- t48 (call): The library keeps nothing between calls, so a stopped walk resumes from the cursor the caller kept, because t27.
- t49 (call): The retrying transport resends only after a 429, because t23 says a 429 is never carried out.
- t50 (call): No time zone is involved, and waits are measured with a monotonic clock, because utc-computation#convert-to-utc-on-entry.
- t51 (call): Not found, rate limited and invalid input each get an identity callers compare with `errors.Is`, because the prompt says callers "want to tell apart not found, rate limited, and invalid input".
- t52 (call): Each identity's values are carried as data read with `errors.As`, never parsed from text: the order ID, the wait, and the field problems, because failure-identity#compare-identity-not-text.
- t53 (call): Invalid input is one error listing every field problem, because failure-identity#split-by-what-caller-acts-on.
- t54 (call): Each error's text stays exactly its README string, with no values added, because t4.
  - This goes against failure-identity#message-for-the-fixer. I'll record it in the design as your decision.
- t55 (call): The text of every other error stays as it is today, because t4.
- t56 (call): Each epic ships in its own minor release with its own release notes and changelog entry, because many-more-much-smaller-steps#shared-rollback-fate.
- t57 (call): Nothing is behind a flag, because flag-your-changes#decide-what-needs-flag: every new export is opt-in.
- t58 (call): A release is blocked by any of these failing: the black-box suite, the compliance suite, the contract tests against the OpenAPI spec, an exported-API breaking-change check, or the replay of a current-version recording, because dont-fly-blind#no-failure-signals.
- t59 (call): The retrying transport's clock is not exported, and only the library's own tests reach it through an `export_test.go` file, because intentionally-public#promote-on-concrete-need.
- t60 (call): The status mapping, the backoff computation and the compliance suite stay unexported, because intentionally-public#default-unexported.
- t61 (call): The feature's reasoning lives in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.
- t62 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero: a new transport behind a wired interface is ordinary code.
- t63 (call): E2 is cut into one vertical slice per error kind, because thin-vertical-slice#one-slice-not-split, case 1: the prompt names three kinds.
- t64 (call): E3, E4 and E5 each stay one slice, because thin-vertical-slice#one-slice-not-split, case 4.

**Questions**

**t65.** What is the package name, and what is the `go` directive in `go.mod`? The answer decides the names of the new exports, and whether iterators (Go 1.23 and later) are available. My guess from the error strings is the package `orders`.

**t66.** Which list calls does the library have besides `ListOrders`? Does the list endpoint take a page-size parameter? Each list call is a separate part, so each gets its own slice of E1, most wanted first. My pick is `ListOrders` first. A page size is exposed only if the API takes one.

**t67.** Please paste the transport interface, or describe it. In particular: does it hand the library the raw response (status, headers, body) for every status, or return an error for non-2xx responses? This decides where t38's mapping is called.

**t68.** This assumes the `go` directive from t65 is 1.23 or later. Which listing shape should callers get?
- (a) A page call that takes a cursor and returns orders and the next cursor, plus an iterator that walks every page from a cursor (empty means the start).
- (b) The page call only.
- (c) The iterator only.

My pick is (a). If the `go` directive is below 1.23, my pick is (b).

**t69.** Should `ListOrders` keep making its single call, or should it walk pages internally? Walking would stop the timeouts for current callers, but it changes how many requests count against their rate limit and what they get when a call fails partway. My pick is to leave it unchanged (grow-dont-break#deprecate-external-contracts).

**t70.** What retry policy should the retrying transport use? My pick:
- wait the larger of `Retry-After` and a backoff that doubles from 1 second;
- give up after 3 retries and return the rate-limited error carrying the last wait;
- stop at once when the caller's context ends.

**t71.** Which error kind is most wanted, so that its slice of E2 lands first? My pick is rate limited, because it's also what E5 returns when retries run out.

**t72.** What should the output markdown file be called? My pick is `docs/stories/orders-client-v1-improvements.md`.

## Turn 3 (owner)

t37–t64: no corrections. For t69, note that ListOrders can be removed at the major version next September, not before.

t65: The package is `orders`, and the `go` directive is 1.22, so iterators are not available today.

t66: ListOrders is the only list call. The list endpoint takes a page-size parameter.

t67: The interface has one method that takes the request and returns the raw response (status, headers, body) for every status. It returns an error only when the request couldn't be sent at all.

t68: Your call, tell me what you pick and why.

t69: Leave it unchanged. It keeps making its single call until it's removed in the September major.

t70: Yes, use your policy.

t71: Rate limited first.

t72: Put everything in one markdown file. The name and path are your call, tell me what you pick and why.

## Turn 4 (session)

I've written the design and the stories to `docs/stories/orders-client-v1-improvements.md`. It holds the shared design, five epics and eight stories, with a dependency summary at the end. For each design choice it says what was decided and who decided it: the strategy step cited, your answer by thread number, or my pick where you handed it back.

There was no code to read, so everything rests on the first prompt and your answers. Nothing is left open.

**The two you handed back**
- t73 (call): Listing is a page call that takes a cursor and a page size, with no iterator, because t65 says the `go` directive is 1.22. Recorded as the session's pick, owner deferred.
- t74 (call): The file is `docs/stories/orders-client-v1-improvements.md`, because the session's pick: one file named for the release scope. Recorded as owner deferred.

**New calls; correct any by its number**
- t75 (call): The page size is exposed to callers, because the prompt says "List calls support the API's cursor pagination".
- t76 (call): E1 stays one slice, because thin-vertical-slice#one-slice-not-split: t66 says it is the only list call.
- t77 (call): The page call is `ListOrdersPage(ctx, orders.PageRequest) (orders.Page, error)`, because the session's pick: it sits beside `ListOrders`.
- t78 (call): The page types are `orders.PageRequest` and `orders.Page`, because domain-first-packaging#exports-extend-package-name.
- t79 (call): The identities are `orders.ErrNotFound`, `orders.ErrRateLimited` and `orders.ErrInvalidRequest`, because domain-first-packaging#exports-extend-package-name.
- t80 (call): Each story adds its own entry under "Unreleased" in `CHANGELOG.md`, because the session's pick: conventional name.
- t81 (call): Callers can't tune the retry policy, because intentionally-public#promote-on-concrete-need.
- t82 (call): The error types are `NotFoundError`, `RateLimitError`, `InvalidRequestError` and `FieldProblem`, because domain-first-packaging#exports-extend-package-name.
- t83 (call): The new interface is `orders.RateLimitReporter`, which embeds the existing interface and adds `RateLimit(response)`, because be-your-name#overloaded-names.
- t84 (call): The third transport is `orders.RetryingTransport`, built by `NewRetryingTransport(inner)`, because domain-first-packaging#exports-extend-package-name.
- t85 (call): E5 is split into two stories: retrying with backoff, then letting callers' own transports report a rate limit, because thin-vertical-slice#one-slice-not-split.
  - Size reason: about 700 changed lines uncut, against about 500.
- t86 (call): An invalid-input error whose 400 body can't be read keeps the text `orders: invalid request`, and carries "details could not be read" in the error it wraps, because t4.
  - **This changes the wording you approved in t34.** There, the error's own text said the details couldn't be read. That conflicts with t4: the shipped strings stay exactly as they are.

**Things to know**
- You chose to keep the README strings exactly as they are. That means the three new errors' messages don't name the order ID, the wait or the fields. The design records this as your decision against failure-identity#message-for-the-fixer. Callers can still read those values from the error in code.
- The first story to land builds the shared test setup: the black-box tests, the contract check against the OpenAPI spec, and a check that the exported API has no breaking changes. After the rate-limit error story, the remaining error stories and the retrying-transport stories can run in parallel.
- I couldn't run the workflow:feedback step the skill asks for, because no skill-loading tool was available here. So there's no feedback counts line.

Please read the stories before they're filed; you're best placed to see what this session missed.

## Turn 4 (owner)

t86: Agreed. The shipped strings stay exactly as they are, so "details could not be read" goes in the wrapped error, not the message. That replaces what I approved in t34.

The other calls stand. DONE

## Turn 5 (session)

I've updated `docs/stories/orders-client-v1-improvements.md` with your t86 answer. When the body of a 400 response can't be read, the error's message is still exactly `orders: invalid request`. The "details could not be read" part goes in the error it wraps. The design records this as your decision, and notes that it replaces what you approved in t34. The epic's unhappy case and the story *See every wrong field of a refused request* already say this.

All the other calls stand as written.

The stories haven't been filed anywhere; they exist only in that file. To put them in a tracker, they go in the order of the dependency summary at the end of the file.

## Turn 5 (owner)

DONE

