# Session P03

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the library's code before asking anything. The working directory has no `go.mod` and no Go source, so the code can't answer anything yet. I also read the strategy index; it has strategies for growing a contract without breaking it, failure identity and contract tests, which I'll use in the design phase.

Your list reads to me as three features, each with its own epic in the one file. These questions are for the Goal phase. Please answer each by its number, for example "t3: ...".

**t1.** Where is the library's code? I need the path to the module, mainly to see how `ListOrders`, the error strings and the transport interface are defined. The options are a path you give me or no code available. I'd pick a path, because without the code every noun becomes an assumption.

**t2.** My draft sentence for pagination:
> As a developer whose integration lists a large account's orders, I need to walk the orders page by page with the API's cursor, so that I get every order without a timeout.

The other way I could write it puts the capability in an iterator over all orders, with the library following the cursor, rather than in pages the caller walks. I'd pick pages the caller walks, since it lets them resume from a cursor. Which do callers actually want, and is "every order without a timeout" the one reason?

**t3.** Item 3, retiring `ListOrders(ctx)` someday, is something you want as the maintainer, not something callers want. I see two options:
- (a) A check on the pagination feature, for example `ListOrders` marked deprecated and pointing to the new call.
- (b) Its own feature with you as the actor.

I'd pick (a). Which is it?

**t4.** My draft sentence for errors:
> As a developer handling a failed call, I need errors my code can check by kind, so that my program reacts differently to not found, rate limited and invalid input.

Is that the reason callers gave, or is it something else, such as retrying only on a rate limit?

**t5.** Item 5, seeing every field that was wrong in an invalid request, can go two ways:
- (a) A check on the errors feature.
- (b) Its own feature, because a developer would want it even without the kinds being checkable, for example to show the errors to their own users.

I'd pick (b). Which is it?

**t6.** What is the third transport, and why do callers want it? I need its name and the one method it adds to the interface so I can write its sentence.

**t7.** Item 6, keeping today's users' trust: is it its own outcome, or is it a requirement on all three features? I'd treat it as a requirement on all three. Which do you mean?

**t8.** In one sentence, what is true after all this ships that isn't true today?

I've left the major version, deprecation timing and whether the interface can change out of these questions on purpose. They come in the architecture phase, after the goal and verification are settled.

## Turn 1 (owner)

t1: There's no code available in this workspace; work from the first prompt and my answers. The shipped error strings are the ones listed in the README.

t2: Pages the caller walks with the cursor. Pagination is the most wanted change because large accounts are failing today, and "every order without a timeout" is the reason.

t3: (a). ListOrders can be removed at the major version next September, not before.

t4: The reason is that their code should react differently by kind. The main case is retrying only on a rate limit.

t5: (b). Its own feature.

t6: Callers want a transport that retries with backoff when they hit a rate limit, so they don't each write their own. The method it adds to the interface is your call; tell me what you pick and why.

t7: A requirement on all three. About 300 known importers depend on the library, and we can only reach them through release notes and the changelog. Callers match on the shipped error strings in the README, so those must keep working.

t8: Large accounts can list all their orders, and callers can check errors in code, without anyone's existing code or tests breaking.

## Turn 2 (session)

Here are the verification and architecture decisions, and the questions I need answered before I draft any story. There is no code to check, so many of the questions are facts that only you can supply.

I'm treating the work as four epics in one file:
- **E1 Paging:** pagination, with the deprecation of `ListOrders` as a check on it (t3).
- **E2 Error kinds**
- **E3 Invalid fields** (t5)
- **E4 Retrying transport** (t6)

I've drafted the E4 sentence from t6:
> As a developer whose integration hits the API's rate limit, I need a transport the library ships that retries with backoff, so that I don't write my own.

### Calls (correct any of these by its number)

**Verification**
- t9 (call): The black-box tests are written in Go, because "We publish a Go client library".
- t10 (call): The black-box tests call the library's exported API from an external `_test` package, because testing__black-box-integration#enter-through-public-interface.
- t11 (call): The orders API is stood in for by a local HTTP test server and the HTTP transport runs for real, because testing__black-box-integration#real-inside-stub-outside.
- t12 (call): The black-box tests observe what the exported call returns and the requests the stub server received, because testing__black-box-integration#enter-through-public-interface.
- t13 (call): Each epic has one happy and one unhappy black-box scenario, because testing#budget-each-layer.
- t14 (call): Error-kind mapping, field parsing, the backoff delay and end-of-pages detection are proven in unit tests, because testing#push-tests-down.
- t15 (call): The unit tests use Go's `testing` package, because "We publish a Go client library".
- t16 (call): The consumer-side contract tests cover only the statuses, headers and fields the library reads from the orders API, because testing__contract#identify-what-you-use.
- t17 (call): The README's error strings are a provider contract that every release must match byte for byte, because t7.
- t18 (call): A transport written against today's interface is kept in the tests and must still compile and pass, because grow-dont-break#classify-additive-or-subtractive.
- t19 (call): A failing contract test blocks the release, because testing__contract#failing-contract-blocks-change.
- t20 (call): The HTTP, recorded-response and retrying transports pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
- t21 (call): The compliance suite stays unexported, because intentionally-public#promote-on-concrete-need; not exported for callers: nobody has asked for it.
- t22 (call): The retry sequence is tested with a clock the test controls, passed in as a collaborator, because time-in-tests#controlled-clock-as-collaborator.
- t23 (call): Each retry's delay is computed from the attempt number and the API's requested wait, with no clock, because time-in-tests#clock-in-coordination-only.

**Architecture**
- t24 (call): `ListOrders(ctx)` keeps its signature, its requests and its results until it is removed, because grow-dont-break#deprecate-external-contracts.
- t25 (call): Paging is a new exported method beside `ListOrders`, because grow-dont-break#add-new-alongside-old.
- t26 (call): `ListOrders` gets a `Deprecated:` doc comment naming the paged method and next September's major version, because t3.
- t27 (call): The changelog and release notes announce the removal date and how to move to the paged method, because grow-dont-break#announce-major-break.
- t28 (call): Every error's text stays exactly as the README lists it, because t7.
- t29 (call): The three kinds are added as values callers check with `errors.Is`, because failure-identity#compare-identity-not-text.
- t30 (call): Values a caller needs from an error travel as data on a type read with `errors.As`, because failure-identity#compare-identity-not-text.
- t31 (call): An invalid request is reported as one invalid-input error listing every wrong field, because failure-identity#split-by-what-caller-acts-on.
- t32 (call): A failure that is none of the three kinds matches none of them, because failure-identity#give-failure-identity.
- t33 (call): API responses are turned into kinds in the client, above the transport, so callers' own transports get kinds too, because failure-identity#translate-at-entry.
- t34 (call): The library passes the cursor back to the API unchanged and never reads it, because boundary-communication#single-owner.
- t35 (call): Nothing is behind a flag, because flag-your-changes#decide-what-needs-flag.
- t36 (call): Each epic ships in its own minor release, because many-more-much-smaller-steps#shared-rollback-fate.
- t37 (call): No existing export moves or changes, because grow-dont-break#deprecate-external-contracts.
- t38 (call): Nothing is exported beyond what a story's scenarios call, because intentionally-public#promote-on-concrete-need.
- t39 (call): Listing orders belongs to the capability named "orders", because "call our public REST API for orders".
- t40 (call): Carrying requests to the API belongs to the capability named "transport", because "the library's transport interface".
- t41 (call): The mapping to error kinds, the field parsing, the backoff delay and end-of-pages detection are pure functions, kept apart from the calls to the transport, because compute-or-coordinate#logic-apart-from-collaborators.
- t42 (call): The retrying transport receives the transport it wraps and its clock fully set up, because testing__unit#collaborators-received-set-up.
- t43 (call): The retrying transport wraps another transport and shares no code with the HTTP one, because earned-abstraction#evaluate-at-three.
- t44 (call): The library keeps nothing between calls, and a caller resumes a stopped walk from the last cursor it holds, because t2.
- t45 (call): Only rate-limited responses are retried, because t6.
- t46 (call): Waits are measured on a monotonic clock, and any time the API sends is converted to UTC, because utc-computation#convert-to-utc-on-entry.
- t47 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t48 (call): E2 is cut into one slice per kind, because thin-vertical-slice#one-slice-not-split.
- t49 (call): The rate-limited slice comes first, because t4.
- t50 (call): E1, E3 and E4 each stay one slice, because thin-vertical-slice#one-slice-not-split.
- t51 (call): The release gate is the contract tests and the compliance suite, because dont-fly-blind#no-failure-signals.
- t52 (call): This file's design section holds the feature reasoning, because say-it-once#feature-reasoning-in-design-doc.

### Questions (please answer each by its number)

**Facts I'd read from the code if it were here**
- **t53.** What are the module path and the package layout? Which package holds `ListOrders`, the errors and the transport interface? My pick is a single root package.
- **t54.** What does the transport interface's method take and return? In particular, does the caller get the API's HTTP status and headers back? My pick is yes. Once I have your answer I'll state the t6 method. If the status and headers do come back, a wrapping retry transport may need no new method on the old interface. Whatever it needs goes on a new interface that embeds the old one (grow-dont-break#add-new-alongside-old).
- **t55.** What are the exact README strings for not found, rate limited and invalid input? The stories quote them. Neither the README nor the code is in this workspace.
- **t56.** Besides `ListOrders`, which exported calls does the library have, and which of them can the API refuse as invalid input? My pick is a create-order call.
- **t57.** When the API rate-limits a request, does it send a wait (`Retry-After`, in seconds or as a date)? Does it guarantee the refused request changed nothing? My pick is 429 with `Retry-After` in seconds and nothing done. If nothing is guaranteed, retrying a create is unsafe.
- **t58.** Does the API's invalid-input response list each field with its reason, and in what shape? If it doesn't, E3 depends on something that doesn't exist yet.
- **t59.** How does the API answer a cursor it doesn't accept, whether expired, unknown or tampered with? Can a cursor expire? My pick is 400 invalid input, and yes it expires.
- **t60.** Can the caller choose a page size? What are the API's default and maximum? My pick is that the caller may pass a size up to the API maximum, and 0 means the default.

**What does the developer do with each output next?**
- **t61.** What does a developer listing a large account do next with each order on a page? My pick is process it and move on.
- **t62.** What do they do next with the next-page cursor? My pick is pass it straight to the next call, with some storing it to resume after a restart.
- **t63.** What do they do next with a rate-limited error? My pick is wait as long as the API asked, then retry. That means the error carries the wait as data.
- **t64.** What do they do next with a not-found error? My pick is stop tracking that order. That means the error carries the id that wasn't found.
- **t65.** What do they do next with each wrong field? My pick is show the API's reason next to that field in their own form.

**Retrying transport**
- **t66.** If the API gives no wait, how many attempts should the transport make and with what backoff? I see two options:
  - (a) Caller-set attempts with a default of 3, starting at 1 s, doubling, capped at 30 s, with jitter, and the API's wait always taking precedence.
  - (b) A fixed schedule.

  My pick is (a).
- **t67.** What happens when the API's wait goes past the caller's context deadline? I see two options:
  - (a) Return the rate-limited error at once.
  - (b) Wait until the deadline.

  My pick is (a).

**Goal and verification drafts**
- **t68.** E3 sentence: "As a developer whose request was refused as invalid, I need each wrong field with its reason, so that ___". My pick for the blank is "the person who entered the values can fix them all in one go". What is the one reason?
- **t69.** Do you approve these happy paths?
  - **E1:** An account has orders O1, O2 and O3, and the page size is 2. The developer walks every page from the start. They get O1, O2 and O3 in the API's order over two requests, and the second request carries the first page's cursor unchanged.
  - **E2:** The API answers 429. `errors.Is(err, RateLimited)` is true, and `err.Error()` is the README string.
  - **E3:** The API refuses two fields. The error lists both fields with their reasons, and its text is the README string.
  - **E4:** The API answers 429 twice and then 200. The caller gets the orders, and the stub received three requests.
- **t70.** Do you approve these unhappy paths? Each is the worst failure by the ranking in the strategy:
  - **E1:** A cursor the API refuses comes back as an error, never as an empty last page that looks like the end.
  - **E2:** A 500 matches none of the three kinds, so a caller can't mistake it for a not-found.
  - **E3:** A refusal with no field list (this depends on t58).
  - **E4:** A 500 is not retried, so a create is never sent twice.
- **t71.** Should these out-of-scope lines stand?
  - No change to the REST API.
  - No iterator in the library that follows cursors for the caller (t2).
  - `ListOrders` is not changed or removed in this work (t3).
  - No compliance suite exported for callers' own transports.

## Turn 2 (owner)

t53: Single root package holds `ListOrders`, the errors and the transport interface. Use a placeholder module path like `example.com/orders` in the file.

t54: The transport method takes a context and request and returns a response carrying the HTTP status, headers and body, plus an error. So yes, status and headers come back. Which method the third transport needs and where it goes is your call; tell me what you pick and why.

t55: The README strings are `orders: not found`, `orders: rate limited` and `orders: invalid input`.

t56: The other calls are `GetOrder`, `CreateOrder` and `CancelOrder`. `CreateOrder` and `CancelOrder` can be refused as invalid input.

t57: The API answers 429 with `Retry-After` in seconds. It guarantees a refused request changed nothing.

t58: Yes. The body is JSON `{"errors":[{"field":"...","reason":"..."}]}`, one entry per wrong field.

t59: An expired, unknown or tampered cursor gets a 400 invalid input. Yes, cursors expire, after 24 hours.

t60: Yes, the caller can choose a page size. The default is 100 and the maximum is 500. 0 means the default.

t61: Yes, they process each order and move on.

t62: Yes, they pass the cursor straight to the next call, and some store it to resume after a restart.

t63: Yes, they wait as long as the API asked, then retry. The error carries the wait.

t64: Yes, they stop tracking that order. The error carries the id.

t65: Yes, they show the API's reason next to that field in their own form.

t66: (a).

t67: (a).

t68: Approved: "the person who entered the values can fix them all in one go".

t69: Approved, all four.

t70: Approved. For E3, the API always sends the list, so the unhappy path is a malformed or empty list. It must still be the invalid-input error with the README text, never a generic failure.

t71: Yes, all four stand. Note for t27: we have about 300 importers and can reach them only through the changelog and release notes, so those must carry everything.

## Turn 3 (session)

Your answers settle everything I asked. A few more decisions came up while drafting, so I've stated them below as calls, starting at t72. The full design and stories follow, then two last questions: whether you approve the draft, and what to name the file. I can't write the file until you've named it.

### New calls (correct any of these by its number)
- t72 (call): The retrying transport adds no method to `Transport` and wraps any transport through its existing method, because t54; not a new embedding interface: nothing would call it.
- t73 (call): The paged call is `(*Client).ListOrdersPage(ctx, cursor string, size int) (orders.Page, error)`, because the session's pick: listed beside ListOrders.
- t74 (call): `orders.Page` holds `Orders` and `Next`, and an empty `Next` marks the last page, because the session's pick: zero value means done.
- t75 (call): The library sends the page size as given and reports the API's refusal as invalid input, because boundary-communication#single-owner.
- t76 (call): The library never checks a cursor's age, because boundary-communication#single-owner.
- t77 (call): Not found is `orders.ErrNotFound`, because domain-first-packaging#exports-extend-package-name.
- t78 (call): Rate limited is `orders.ErrRateLimited`, because domain-first-packaging#exports-extend-package-name.
- t79 (call): Invalid input is `orders.ErrInvalidInput`, because domain-first-packaging#exports-extend-package-name.
- t80 (call): A not-found error is an `*orders.NotFoundError` carrying `ID`, because t64.
- t81 (call): A rate-limited error is an `*orders.RateLimitError` carrying `Wait` from `Retry-After`, because t63.
- t82 (call): A 429 with no usable `Retry-After` carries a `Wait` of zero, because the session's pick: zero reads as none given.
- t83 (call): An invalid-input error is an `*orders.InvalidInputError` whose `Fields` are `orders.FieldError{Field, Reason}` in the API's order, because t65.
- t84 (call): A missing, empty or malformed field list gives an `*orders.InvalidInputError` with no fields, because t70.
- t85 (call): The retrying transport is built with `orders.NewRetryingTransport(inner orders.Transport, opts ...orders.RetryOption)`, because the session's pick: idiomatic Go options.
- t86 (call): Attempts count every request including the first, default 3, set with `orders.WithMaxAttempts(n)`, because t66.
- t87 (call): With no wait from the API, retry n is scheduled at 1 s doubled per retry and capped at 30 s, because t66.
- t88 (call): Each scheduled delay is jittered uniformly between half of it and all of it, because the session's pick: spreads callers, keeps growth.
- t89 (call): A wait the API gave is used as it is, without jitter, because t66.
- t90 (call): A wait ending before the context's deadline is waited out, and one ending at or after it returns at once, because t67.
- t91 (call): A context cancelled during a wait ends the call with the context's error, because the session's pick: Go callers check ctx.Err.
- t92 (call): After the last attempt the retrying transport returns the last 429 response unchanged, because t33.
- t93 (call): Each retry resends the same request body byte for byte, because t57.
- t94 (call): The black-box tests reach the clock and random source through an `export_test.go` hook, not an exported option, because intentionally-public#default-unexported.
- t95 (call): Stories that edit the status-to-kind mapping land one after another, because references/session.md, "Parallel work is a consequence".
- t96 (call): Each story adds its own entry under the changelog's unreleased heading, because t71.

**On t6, the method you left to me:** I picked no new method (t72). t54 says every transport already hands back the HTTP status and headers. That is all a retrying wrapper needs to see a 429 and its `Retry-After`. Adding a method to `Transport` would break every caller who writes their own transport (grow-dont-break#classify-additive-or-subtractive). A wrapper instead works around those transports too, and around the recorded-response transport.

I couldn't run the workflow:feedback check over this session because that skill isn't available here, so there's no counts line.

---

## Draft file

# Orders Go client: paging, error kinds, field reasons, retrying transport

Module `example.com/orders`, package `orders` (placeholder, t53). The names `Client`, `Transport`, `Response` and `Order`, and "the recorded-response transport", stand for the library's existing names, which this session did not see.

## Shared design

Each decision is followed by who made it.

**Verification**
- The black-box tests are written in Go — t9, prompt.
- The tests call the exported API from an external `_test` package — testing__black-box-integration#enter-through-public-interface (t10).
- The orders API is stood in for by a local `httptest` server, and the HTTP transport runs for real — testing__black-box-integration#real-inside-stub-outside (t11).
- The tests observe what the call returns and the requests the stub server received — t12.
- There is one happy and one unhappy black-box scenario per epic — testing#budget-each-layer (t13). The unhappy picks are the owner's (t70).
- Error-kind mapping, field parsing, the backoff delay and end-of-pages detection are proven in unit tests — testing#push-tests-down (t14).
- The unit tests use Go's `testing` package with table tests — t15, prompt.
- The consumer-side contract tests cover only the statuses, headers and fields the library reads — testing__contract#identify-what-you-use (t16).
- Provider contracts: the README strings `orders: not found`, `orders: rate limited` and `orders: invalid input`, byte for byte (owner, t7/t55, t17), and a transport written against today's interface, kept in the tests (grow-dont-break#classify-additive-or-subtractive, t18).
- A failing contract blocks the release — testing__contract#failing-contract-blocks-change (t19). This is the release gate — dont-fly-blind#no-failure-signals (t51).
- The HTTP, recorded-response and retrying transports pass one unexported compliance suite — compliance-test-suites#two-implementations-one-contract (t20) and intentionally-public#promote-on-concrete-need (t21).
- Time: the retry sequence uses a clock the test controls, passed in as a collaborator — time-in-tests#controlled-clock-as-collaborator (t22). Each delay is a pure computation — time-in-tests#clock-in-coordination-only (t23). Tests reach the clock through `export_test.go` — intentionally-public#default-unexported (t94).

**Architecture**
- Compatibility: `ListOrders(ctx)` is unchanged until the next major version, planned for September 2027 — grow-dont-break#deprecate-external-contracts (t24) and owner (t3).
- Paging goes beside it as a new method — grow-dont-break#add-new-alongside-old (t25).
- No existing export moves or changes — grow-dont-break#deprecate-external-contracts (t37).
- Every error's text stays as the README lists it — owner (t7/t28).
- The `Transport` interface gets no new method — t72, the session's pick after the owner deferred (t6). The reason is that status and headers already come back (t54), and an added member breaks implementers (grow-dont-break#classify-additive-or-subtractive).
- Capabilities and names: "orders" for listing and "transport" for carrying requests — domain-first-packaging#identify-domains and the prompt's nouns (t39, t40). Everything lives in the root package — owner (t53).
- Export names don't repeat the package name — domain-first-packaging#exports-extend-package-name (t77–t79).
- Nothing is exported beyond what a story's scenarios call — intentionally-public#promote-on-concrete-need (t38).
- Errors (failure-identity#compare-identity-not-text, t29/t30):
  - The three kinds are sentinels checked with `errors.Is`.
  - The data a caller needs sits on types read with `errors.As`: `*NotFoundError{ID}` (owner, t64/t80), `*RateLimitError{Wait}` (owner, t63/t81; zero when no usable `Retry-After`, session's pick, t82) and `*InvalidInputError{Fields []FieldError{Field, Reason}}` (owner, t65/t83).
  - Each type's `Error()` returns its README string, and its `Is` matches its sentinel.
- One invalid-input error lists every wrong field — failure-identity#split-by-what-caller-acts-on (t31).
- A missing, empty or malformed list still gives the invalid-input error, with no fields — owner (t70/t84).
- Any other failure matches no kind — failure-identity#give-failure-identity (t32).
- The client turns API statuses into kinds above the transport, so callers' own transports get kinds too — failure-identity#translate-at-entry (t33).
- The cursor is opaque. It is passed back unchanged, and its age is never checked — boundary-communication#single-owner (t34, t76). The API decides page-size validity — t75.
- Compute vs coordinate: the mapping to kinds, field parsing, the delay schedule and end-of-pages detection are pure functions — compute-or-coordinate#logic-apart-from-collaborators (t41).
- The retrying transport receives its inner transport, clock and random source fully set up — testing__unit#collaborators-received-set-up (t42).
- The retrying transport wraps another transport and shares no code with the HTTP one — earned-abstraction#evaluate-at-three (t43).
- Replay: the library stores nothing, and a caller resumes a stopped walk from the cursor it holds — owner (t2/t44).
- Resending after a 429 is safe because the API guarantees a refused request changed nothing — owner (t57/t93).
- Retry policy:
  - Only 429 is retried — owner (t6/t45).
  - Attempts include the first request, default 3, set by `WithMaxAttempts` — owner (t66/t86).
  - With no API wait: 1 s doubled per retry, capped at 30 s, jittered uniformly between half and all — owner (t66/t87) and session's pick (t88).
  - The API's wait is used as given, without jitter — owner (t66/t89).
  - A wait ending before the context's deadline is waited out; one ending at or after it returns at once — owner (t67/t90).
  - Cancellation returns the context's error — session's pick (t91).
  - After the last attempt, the last 429 response is returned unchanged — t92.
- Clock: waits use a monotonic clock — utc-computation#convert-to-utc-on-entry (t46). No date is computed, so no zone applies.
- No flag: every change is opt-in — flag-your-changes#decide-what-needs-flag (t35).
- Release: each epic ships in its own minor release — many-more-much-smaller-steps#shared-rollback-fate (t36).
- The changelog and release notes carry everything callers need — owner (t71). Each story adds its own entry under "Unreleased" — t96.
- No slice 0 — thin-vertical-slice#needs-slice-zero (t47).
- Cut: each of the four features is its own epic. E2 is one slice per kind, rate limited first — thin-vertical-slice#one-slice-not-split (t48), owner (t4/t49). E1, E3 and E4 are one vertical slice each (t50).
- Stories that edit the status-to-kind mapping are serial — t95.
- This file holds the feature reasoning — say-it-once#feature-reasoning-in-design-doc (t52).

**Out of scope (owner, t71):**
- No change to the REST API.
- No iterator that follows cursors for the caller.
- `ListOrders` is not changed or removed in this work.
- No compliance suite is exported for callers' transports.

---

## E1: Paging

As a developer whose integration lists a large account's orders, I need to walk the orders page by page with the API's cursor, so that I get every order without a timeout.

**Verification.**
- Entry point: `ListOrdersPage` against the stub API.
- Observed: the returned pages and the requests the stub received.
- What the developer does next: with each order, processes it and moves on (t61). With the cursor, passes it to the next call or stores it to resume (t62).

```gherkin
Scenario: a large account's orders are walked page by page
  Given the account's orders at the API are o-1, o-2 and o-3, in that order
  When the developer walks every page from an empty cursor with page size 2
  Then the pages hold o-1 and o-2, then o-3
  And the second request carried the first page's Next unchanged
  And the last page's Next is empty

Scenario: a cursor the API refuses is an error, not the last page
  Given the API refuses cursor "c-old" with 400
  When the developer asks for the page after "c-old"
  Then the error's text is "orders: invalid input"
  And no page is returned
```

### Story E1-1: Walk a large account's orders page by page
Slice 1, the walking skeleton.

As a developer whose integration lists a large account's orders, I need to walk the orders page by page with the API's cursor, so that I get every order without a timeout.

Out of scope: an iterator over all pages; any change to `ListOrders`.

Acceptance:
```gherkin
Background:
  Given the account's orders at the API are o-1, o-2 and o-3, in that order
  And the API's cursor after o-2 is "c-2"

Scenario: the orders are walked page by page
  When the developer walks every page from an empty cursor with page size 2
  Then the pages hold o-1 and o-2, then o-3
  And the second request carried "c-2"
  And the last page's Next is empty

Scenario: a walk resumes from a stored cursor on a new client
  When the developer asks a new Client for the page after "c-2" with page size 2
  Then the request carries "c-2"
  And the page holds o-3

Scenario Outline: the page size reaches the API as given
  When the developer asks for the first page with page size <size>
  Then the request carries page size <size>

  Examples:
    | size |
    | 0    |
    | 500  |
    | 501  |

Scenario: a cursor the API refuses is an error, not the last page
  Given the API refuses cursor "c-old" with 400
  When the developer asks for the page after "c-old"
  Then the error's text is "orders: invalid input"
  And no page is returned
```
- `ListOrders`'s doc comment has a `Deprecated:` paragraph that names `ListOrdersPage` and removal in the next major version, planned for September 2027.
- A recorded-response test of `ListOrders` written against the previous release passes unchanged.
- The changelog entry and release notes say `ListOrders` is deprecated and will be removed in the next major version, planned for September 2027. They also show a `ListOrders` call rewritten as a `ListOrdersPage` loop.

Black-box: the walk page by page and the refused cursor.

Notes: The API's 24-hour cursor expiry is the API's rule. The library sends an expired cursor like any other (t76).

---

## E2: Error kinds

As a developer handling a failed call, I need errors my code can check by kind, so that my code reacts to each kind in its own way.

**Verification.**
- Entry point: any exported call against the stub API.
- Observed: `errors.Is` and `errors.As` on the returned error, and its text.
- What the developer does next: with a rate-limited error, waits the API's time and retries (t63). With a not-found error, stops tracking that id (t64).
- The README-strings contract test is built with E2-1.

```gherkin
Scenario: a rate limit can be told apart in code
  Given the API answers 429 with Retry-After 30 for order o-42
  When the developer gets order o-42
  Then the error is orders.ErrRateLimited
  And its Wait is 30 s
  And its text is "orders: rate limited"

Scenario: a server failure is none of the kinds
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the error is none of orders.ErrNotFound, orders.ErrRateLimited and orders.ErrInvalidInput
```

### Story E2-1: Tell a rate limit apart, with the wait the API asked for
Slice 1, the walking skeleton.

As a developer handling a failed call, I need a rate limit I can check in code, so that my code retries only on a rate limit.

Acceptance:
```gherkin
Scenario Outline: every call reports a rate limit as its kind
  Given the API answers 429 with Retry-After 30
  When the developer calls <call>
  Then the error is orders.ErrRateLimited
  And its text is "orders: rate limited"

  Examples:
    | call                   |
    | GetOrder o-42          |
    | ListOrders             |
    | ListOrdersPage, page 1 |
    | CreateOrder            |
    | CancelOrder o-42       |

Scenario Outline: the wait is read from Retry-After
  Given the API answers 429 with Retry-After <header>
  When the developer gets order o-42
  Then the error's Wait is <wait>

  Examples:
    | header  | wait |
    | "30"    | 30 s |
    | "0"     | 0 s  |
    | absent  | 0 s  |
    | "soon"  | 0 s  |

Scenario: a server failure is none of the kinds
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the error is none of orders.ErrNotFound, orders.ErrRateLimited and orders.ErrInvalidInput
```
- The changelog entry names `orders.ErrRateLimited` and `orders.RateLimitError.Wait`, and says the error text is unchanged.

Black-box: the rate limit and the server failure.

### Story E2-2: Tell a missing order apart, with its id
Slice 2, vertical.

As a developer handling a failed call, I need a missing order I can check in code, so that my code stops tracking it.

Acceptance:
```gherkin
Scenario Outline: a missing order is reported with its id
  Given the API answers 404 for order o-42
  When the developer calls <call>
  Then the error is orders.ErrNotFound
  And its ID is "o-42"
  And its text is "orders: not found"

  Examples:
    | call             |
    | GetOrder o-42    |
    | CancelOrder o-42 |
```
- The changelog entry names `orders.ErrNotFound` and `orders.NotFoundError.ID`.

Black-box: none.

Depends on: Tell a rate limit apart, with the wait the API asked for.

### Story E2-3: Tell a refused request apart
Slice 3, vertical.

As a developer handling a failed call, I need a refused request I can check in code, so that my code sends it back to whoever entered it.

Acceptance:
```gherkin
Scenario Outline: a refused request is reported as invalid input
  Given the API answers <call> with 400
  When the developer calls <call>
  Then the error is orders.ErrInvalidInput
  And its text is "orders: invalid input"

  Examples:
    | call                       |
    | CreateOrder                |
    | CancelOrder o-42           |
    | ListOrdersPage after "c-old" |
```
- The changelog entry names `orders.ErrInvalidInput`.

Black-box: none.

Depends on: Tell a missing order apart, with its id.

---

## E3: Invalid fields

As a developer whose request was refused as invalid, I need each wrong field with its reason, so that the person who entered the values can fix them all in one go.

**Verification.**
- Entry point: `CreateOrder` against the stub API.
- Observed: the `*orders.InvalidInputError` read with `errors.As`.
- What the developer does next with each field: shows the reason next to that field in their form (t65).

```gherkin
Scenario: every wrong field comes back with its reason
  Given the API refuses CreateOrder with 400 and fields quantity "must be 1 to 100" and currency "unknown currency"
  When the developer creates the order
  Then the error's Fields are quantity "must be 1 to 100", then currency "unknown currency"
  And its text is "orders: invalid input"

Scenario: a malformed field list is still invalid input
  Given the API refuses CreateOrder with 400 and body "{"errors":"
  When the developer creates the order
  Then the error is orders.ErrInvalidInput with no Fields
  And its text is "orders: invalid input"
```

### Story E3-1: Show every wrong field with the API's reason
Slice 1, the walking skeleton.

(Sentence as in the epic.)

Acceptance:
```gherkin
Scenario: every wrong field comes back with its reason
  Given the API refuses CreateOrder with 400 and fields quantity "must be 1 to 100" and currency "unknown currency"
  When the developer creates the order
  Then the error's Fields are quantity "must be 1 to 100", then currency "unknown currency"
  And its text is "orders: invalid input"

Scenario: one wrong field on a cancel
  Given the API refuses CancelOrder o-42 with 400 and field reason "must not be empty"
  When the developer cancels order o-42
  Then the error's Fields are reason "must not be empty"

Scenario Outline: a missing or broken field list is still invalid input
  Given the API refuses CreateOrder with 400 and body <body>
  When the developer creates the order
  Then the error is orders.ErrInvalidInput with no Fields
  And its text is "orders: invalid input"

  Examples:
    | body              |
    | "{"errors":[]}"   |
    | "{}"              |
    | "{"errors":"      |
    | ""                |
```
- The changelog entry names `orders.InvalidInputError.Fields` and `orders.FieldError`.

Black-box: the two fields and the malformed list.

Depends on: Tell a refused request apart.

---

## E4: Retrying transport

As a developer whose integration hits the API's rate limit, I need a transport the library ships that retries with backoff, so that I don't write my own.

**Verification.**
- Entry point: a `Client` built on `NewRetryingTransport` around the HTTP transport, against the stub API.
- Observed: the call's result and the requests the stub received.
- Mechanism: the clock and random source are set through `export_test.go` (t94). One run each.
- Also built in E4-1: the compliance suite (t20) and the old-interface transport contract (t18).

```gherkin
Scenario: a rate-limited call succeeds after the API's waits
  Given the API answers 429 with Retry-After 5 twice, then order o-42
  When the developer gets order o-42
  Then order o-42 is returned
  And the API received 3 requests

Scenario: a server failure is not retried
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the API received 1 request
```

### Story E4-1: Retry rate-limited calls with backoff
Slice 1, the walking skeleton.

(Sentence as in the epic.)

Acceptance:
```gherkin
Scenario: a rate-limited call succeeds after the API's waits
  Given the API answers 429 with Retry-After 5 twice, then order o-42
  When the developer gets order o-42
  Then order o-42 is returned
  And the API received 3 requests
  And 5 s passed before each retry

Scenario Outline: the attempts stop at the limit
  Given the API answers every request with 429 and Retry-After 5
  And the transport allows <attempts> attempts
  When the developer gets order o-42
  Then the error is orders.ErrRateLimited with Wait 5 s
  And the API received <requests> requests

  Examples:
    | attempts  | requests |
    | default   | 3        |
    | 5         | 5        |
    | 1         | 1        |

Scenario: a server failure is not retried
  Given the API answers 500 for order o-42
  When the developer gets order o-42
  Then the API received 1 request

Scenario: a retried create resends the same body
  Given the API answers CreateOrder with 429 and Retry-After 1, then 201
  When the developer creates an order for quantity 3
  Then the API's 2 requests carry identical bodies

Scenario Outline: with no wait from the API the delay backs off
  Given retry <retry> follows a 429 with no Retry-After
  When the delay is chosen
  Then it is at least <lowest> and at most <highest>

  Examples:
    | retry | lowest | highest |
    | 1     | 0.5 s  | 1 s     |
    | 2     | 1 s    | 2 s     |
    | 5     | 8 s    | 16 s    |
    | 6     | 15 s   | 30 s    |
    | 7     | 15 s   | 30 s    |

Scenario Outline: a wait past the deadline is not waited
  Given the API answers 429 with Retry-After 5, then order o-42
  And the call's deadline is <left> away
  When the developer gets order o-42
  Then <outcome>

  Examples:
    | left | outcome                                                  |
    | 6 s  | order o-42 is returned after 2 requests                  |
    | 5 s  | the error is orders.ErrRateLimited after 1 request, at once |

Scenario: a cancelled call stops waiting
  Given the API answers 429 with Retry-After 5
  And the developer cancels the call 1 s into the wait
  When the developer gets order o-42
  Then the error is context.Canceled
  And the API received 1 request

Scenario: the developer's own transport is retried
  Given the developer's own transport, written against today's Transport, answers 429 with Retry-After 1, then order o-42
  When the developer gets order o-42 through the retrying transport around it
  Then order o-42 is returned
  And the developer's transport received 2 requests
```
- The changelog entry describes `NewRetryingTransport` and `WithMaxAttempts`. It says only 429 is retried, with 3 attempts by default and the backoff of 1 s doubling to 30 s, and that the API's wait wins.

Black-box: the rate-limited success and the server failure.

Constraints:
- The `Transport` interface, the HTTP transport and the recorded-response transport are unchanged.

Depends on: Tell a rate limit apart, with the wait the API asked for.

---

## Dependencies
- Can start at once and run in parallel: Walk a large account's orders page by page; Tell a rate limit apart, with the wait the API asked for.
- Serial, because they share the status-to-kind mapping (t95): Tell a rate limit apart, then Tell a missing order apart, then Tell a refused request apart, then Show every wrong field with the API's reason.
- After Tell a rate limit apart: Retry rate-limited calls with backoff. It can run in parallel with the not-found and invalid-input stories.
- Every story adds its own changelog entry under "Unreleased" (t96).

---

### Two last questions
- **t97.** Do you approve this draft as written, or do you want changes? If you want changes, tell me by story title or thread number.
- **t98.** What should the file be called? My pick is `orders-client-stories.md` in the current directory.

## Turn 3 (owner)

t97: Approved as written, no changes.
t98: `orders-client-stories.md` in the current directory is fine; put the design and all the stories in that one markdown file.

## Turn 4 (session)

I've written `orders-client-stories.md` in the current directory. It holds the design and all seven stories in one markdown file, with four epics (paging, error kinds, invalid fields, retrying transport) and the dependency summary at the end.

- **Who decided what:** every design choice names who decided it: a strategy step (for example `grow-dont-break#add-new-alongside-old`), your answer by its thread number, or "the session's pick" with a short reason.
- **The transport method (t6):** you left this to me, and I chose to add no method to `Transport`. Your t54 answer says every transport already returns the status and headers, so the retrying transport can wrap any transport, including callers' own and the recorded-response one, without touching the interface. Adding a method would break every caller who writes their own transport.
- **Placeholders:** `example.com/orders` and the existing names (`Client`, `Transport`, `Response`, `Order`, "the recorded-response transport") stand in for the library's real names, which I never saw. Whoever implements the stories will need to map them.

**Changes from the draft you approved:**
- I added a line at the top saying the "tN" references point to this session's threads.
- I gave each epic its own "Out of scope" line. The ones for error kinds and the retrying transport only repeat decisions already made (error text unchanged in t28, only rate limits retried in t45).
- While writing the file I briefly added a new out-of-scope line to the invalid-fields epic ("no checking fields in the library before sending"). It decided something you hadn't been asked, so I removed it.

**Not done:**
- The workflow:feedback check didn't run because that skill isn't available here, so there's no counts line.
- Nothing is filed in a tracker. The stories are only in this file.

## Turn 4 (owner)

DONE

