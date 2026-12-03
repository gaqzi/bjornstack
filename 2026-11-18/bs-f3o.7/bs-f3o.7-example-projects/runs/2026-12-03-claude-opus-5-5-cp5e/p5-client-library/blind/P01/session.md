# Session P01

The first prompt is the p5-client-library spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before any design I need the Goal settled. Your list holds more than one feature, so I'm proposing one epic per reason. Each epic gets its own sentence, design and stories, and all of them go in the one file.

I also need to say what I've checked. The working directory has no Go module I can read, so the transport interface, the error strings and the list methods are all unknown to me so far. That's what t1 is about.

**t1:** Where is the module's source? I'd like to read the transport interface, the recorded-response transport, how errors are built today, and which list methods exist, before asking you anything the code can answer. My pick: give me a path to the module.

**t2:** Epic A, items 1 and 2. I read pagination as the way large accounts get every order, so the two are one capability:
> As a developer whose integration lists a large account's orders, I need to fetch the orders a page at a time by cursor, so that I get every order without the call timing out.

Approve it, or reword it.

**t3:** Item 3, retiring `ListOrders(ctx)`, has a different actor, you, and a reason callers don't share. Here are the options I see:
- (a) A separate epic: *"As the library's maintainer, I need callers moved off ListOrders(ctx) before the next major version, so that I can delete it there."*
- (b) A check inside epic A, such as a deprecation notice pointing to the paged call.

My pick is (a). Also: is removing it in the major version part of this work, or only preparing for that removal?

**t4:** Epic B, item 4:
> As a developer calling the orders API, I need errors I can tell apart by kind in code, so that my program handles each failure the way it needs to.

Approve it, or reword it.

**t5:** Item 5, seeing which fields were wrong. Callers could want that even without error kinds, for example to show their own users what to fix. That makes it a different reason. Here are the options I see:
- (a) Its own epic C, built on B: *"As a developer whose request was refused as invalid, I need every wrong field with its reason, so that I can tell my user what to fix."*
- (b) A check inside B.

My pick is (a). Which do you want?

**t6:** Epic D, item 7. What is the third transport, and what do the callers who asked for it want to do with it? I need that before I can write the sentence.

**t7:** Item 6, "keep trusting it". Which of these counts as breaking a current caller?
- (a) Their code no longer compiles.
- (b) An error string they match on changes.
- (c) `ListOrders(ctx)` behaves differently.
- (d) Their own transport stops satisfying the interface.

My pick is all four, in any release before the major version. Is that what you mean, or is it narrower or wider?

**t8:** Exit test, one answer per epic you keep after t3 and t5: in one sentence, what is true after it ships that is not true today?

**t9:** I'm proposing these out-of-scope lines:
- New API endpoints or fields.
- Automatic retry when rate limited.
- Changes to the REST API itself.

Strike or keep each.

**t10:** What should the output file be called? My pick: `docs/stories/orders-client.md`.

## Turn 1 (owner)

t1: The source isn't available to you here. Work from the first prompt and my answers. Where my answers don't cover the code, write the design against the behaviour I describe rather than specific type names.

t2: Approved. Pagination is the most wanted change, because large accounts are failing today.

t3: (a), a separate epic. This work only prepares for the removal. ListOrders can be removed in the major version planned for next September, not before.

t4: Approved.

t5: (a), its own epic C, built on B.

t6: The third transport retries with backoff when the API rate-limits a call. Callers who asked for it want rate-limited calls to recover on their own instead of failing back to their code.

t7: All four, in any release before the major version. On (b): every error string we've shipped is listed in the README, and callers match on them. About 300 known importers can only be reached through release notes and the changelog, so nothing may change silently.

t8:
- A: A large account can list every order, page by page, without timing out.
- ListOrders retirement: ListOrders is marked deprecated and points to the paged call, and the release notes and changelog announce its removal in the September major.
- B: Callers can check in code whether an error is not found, rate limited or invalid input, and the old strings still match.
- C: An invalid-input error gives every wrong field with its reason.
- D: A retry-with-backoff transport ships, existing custom transports still compile, and callers' tests with the recorded-response transport still pass.

t9:
- Keep "New API endpoints or fields."
- Strike "Automatic retry when rate limited." That is the third transport.
- Keep "Changes to the REST API itself."

t10: One markdown file for everything. The name and path are your call; tell me what you pick and why.

## Turn 2 (session)

The Goal is settled for all five epics: paged listing (A), retiring `ListOrders` (R), error kinds (B), field details (C) and the retry transport (D). Your t8 answers are the exit tests. This work changes code, so the architecture phase runs after this one.

This message is the verification phase. It has calls that the rules or your answers already settle, and questions that only you can answer. I'm not drafting any stories until these are answered.

**Closing the Goal**

t11 (call): The output file is `docs/orders-client-stories.md` in this directory, because t10 handed the name back (the session's pick, owner deferred: one file holds both the design and the stories).

**t12:** Your prompt says "list calls", plural. Does the library list anything other than orders? My pick: orders only, so epic A covers just the order listing.

**t13:** Here is my draft sentence for epic D, built from your t6 answer:
> As a developer whose calls get rate-limited, I need those calls retried with backoff, so that they recover without my code handling them.

Approve it, or reword it.

**Verification calls**

t14 (call): The tests that drive the entry point are written in Go, because the prompt: "We publish a Go client library".
t15 (call): The entry point is the library's exported API, called from a test package outside the library's own package, because testing__black-box-integration#enter-through-public-interface.
t16 (call): The orders REST API is stubbed as a local HTTP server that each test starts, and the library's HTTP transport runs for real, because testing__black-box-integration#real-inside-stub-outside.
t17 (call): Every transport the library ships passes one shared compliance suite written beside the transport interface, because compliance-test-suites#two-implementations-one-contract.
t18 (call): Each transport supplies its own factory to that suite, because compliance-test-suites#factory-per-implementation.
t19 (call): The README's list of shipped error strings is the contract that callers' code relies on, because t7.
t20 (call): A test checks every string on the README list against the error the library returns for it, and a failure blocks the release, because testing__contract#failing-contract-blocks-change.
t21 (call): Before each release, the exported API is compared with the last release's, and an incompatible change blocks the release, because t7.
t22 (call): That comparison uses Go's `gorelease`, because the session's pick: it is built for module compatibility.
t23 (call): Unit tests are written in Go, because the prompt: "a Go client library".
t24 (call): Unit tests run under `go test` with the standard `testing` package, because the session's pick: no added dependency.
t25 (call): Logic that decides something from a response without sending a request, such as turning a response into an error kind, is proven in unit tests and not through the entry point, because testing#push-tests-down.
t26 (call): The retry transport's black-box tests use a clock that the test controls and moves forward, because time-in-tests#how-tests-get-times.
t27 (call): That clock is passed in where the retry transport is built, because time-in-tests#controlled-clock-as-collaborator.
t28 (call): The wait before each retry is computed from values passed in, with no clock read, and is proven in unit tests, because time-in-tests#clock-in-coordination-only.

**Facts I need from you**

**t29:** Is the orders REST API built and deployed by your team, in the same pipeline as this library? If it is, black-box tests cover the API boundary on their own. If not, the library gets consumer contract tests for the parts of the API it uses (cursor fields, error bodies, rate-limit responses). Those tests are checked against the API's spec if one is published. Which is it, and does the API publish a spec?

**t30:** When the API rate-limits a request, is it guaranteed that it did nothing for that request? I mean every call, including ones that create or change orders. This decides whether the retry transport may retry writes. I'm not assuming an answer.

**t31:** When the API refuses a request as invalid input, does its response list each wrong field with a reason? If so, what does a field entry hold, for example its name and a message?

**t32:** Some callers write their own transports. Should they be able to run the compliance suite against them? The options I see:
- (a) Export the suite from a test-helper subpackage.
- (b) Keep the suite internal to the library.

My pick is (a): callers write transports, and t7(d) promises those transports keep working.

**What the developer does with each output next**

**t33:** A listing hands the developer orders. What does the developer do with it next? My guess: they process each order as it arrives, for example syncing it into their own store. That means the library hands orders over as each page lands instead of holding all of them.

**t34:** What does the developer do with the cursor next? My guess: they keep it so they can resume a listing after their process stops, which means the cursor is exposed to them. The alternative is that they never see it because the library follows it internally.

**t35:** What does the developer do with a not-found error next? My guess: they treat the order as gone, so they need the order id carried in the error.

**t36:** What does the developer do with a rate-limited error next? My guess: they wait and try again, so they need to know how long the API asked them to wait, if it says.

**t37:** What does the developer do with an invalid-input error next? My guess: they read which fields are wrong (epic C).

**t38:** What does the developer do with each wrong field next? My guess: they show its reason to their own user beside the matching field, so they need the API's field name and the reason text.

**t39:** What does the developer do with the deprecation notice on `ListOrders` next? My guess: they move their call to the paged listing, so the notice names the replacement call.

**Happy and unhappy paths, one pair per epic, for your approval**

**t40:** Epic A.
- Happy: the API serves an account's 250 orders in pages of 100. The developer lists them page by page and receives all 250, each exactly once, in the API's order. The API received 3 requests, each for one page.
- Unhappy: the API fails on the second page. The developer gets the first 100 orders and then an error, never an end of listing.

I ranked the unhappy cases like this. A shortened list that looks complete is a wrong result nobody sees. Duplicated orders are a wrong result that is visible. Slowness only degrades. Approve the pair, or change it.

**t41:** Epic B.
- Happy: the developer fetches an order that doesn't exist. Their code can check that the error is "not found", and the error text still contains the not-found string the README lists.
- Unhappy: the API fails in a way that is none of the three kinds (a server error). The error checks as none of not found, rate limited or invalid input.

The unhappy case ranks first because reading a server error as "not found" is a wrong result: callers would act as if the order were gone. Approve the pair, or change it.

**t42:** Epic C. This pair assumes t31 is answered "yes".
- Happy: the API refuses an order with "quantity" 0 and an empty "ship_to". The invalid-input error lists both fields, each with the API's reason.
- Unhappy: the API refuses a request as invalid with a body the library cannot read field errors from. The developer still gets an invalid-input error, with an empty field list and the API's message, never a different kind.

Approve the pair, or change it.

**t43:** Epic D. This pair assumes t30 is answered "yes".
- Happy: the API rate-limits the first fetch of order "ord-1" and serves it on the second attempt. Through the retry transport, the developer gets "ord-1", and the second request comes after the backoff wait.
- Unhappy: I see two candidates, both a degraded experience:
  - (i) The API rate-limits every attempt. After the last retry, the developer gets a rate-limited error (B's kind) and no further request is sent.
  - (ii) The caller's context ends during a backoff wait. The call returns immediately and no further request is sent.

My pick is (i), because without it a call can wait forever. Which one?

**t44:** Epic R gets no black-box pair. The existing `ListOrders` tests pass without being changed. The deprecation notice and the changelog and release-notes entries are checked as facts you can see. Approve, or change it.

## Turn 2 (owner)

t12: Orders only. Epic A covers just the order listing.
t13: Approved as written.
t29: My team builds the orders API, but it ships in its own pipeline, separate from this library. It publishes an OpenAPI spec, so check the consumer contract tests against that spec.
t30: Yes. A rate-limited request is rejected before any processing, on every call, including creates and changes. Writes may be retried.
t31: Yes. Each wrong field comes back as its own entry, with the field name and a human-readable message.
t32: Yes, callers who write their own transports should be able to run the suite against them. How you package it is your call; tell me what you pick and why.
t33: Yes. They process each order as it arrives, so hand orders over page by page.
t34: Yes. They keep the cursor so they can resume after a stop, so expose it.
t35: Yes. They treat the order as gone, so carry the order id in the error.
t36: Yes. They wait and retry, so carry the wait the API asked for, when it gives one.
t37: Yes. They read which fields are wrong.
t38: Yes. They show the reason beside the matching field, so give them the API's field name and the reason text.
t39: Yes. The notice names the paged listing as the replacement. It also says `ListOrders` is removed in the major version planned for next September, not before.
t40: Approved, with your ranking.
t41: Approved.
t42: Approved.
t43: (i).
t44: Approved. The deprecation notice, the changelog and the release notes must state the September removal, since those are the only ways we reach our roughly 300 importers.

## Turn 3 (session)

The verification phase is closed: you approved all the pairs, and every thread up to t44 has an answer. That leaves the architecture phase. Below are the calls that a rule or your earlier answers already settle (correct any by its number), then the questions only you can answer. I'll start drafting stories once those questions are answered.

**Calls**

t45 (call): The compliance suite that callers can run (t32) is exported from a new subpackage beside the transport interface's package, named after that package with a `test` suffix, because t32 handed the packaging back (the session's pick, owner deferred: it follows Go's `httptest` convention).
t46 (call): The library has two capabilities, orders (calls on the orders API) and transport (how a request reaches the API), because domain-first-packaging#identify-domains.
t47 (call): Every new export goes in the package that already holds the client or the transport interface, and nothing that exists today moves, because t7.
t48 (call): Each capability keeps the name of its existing package, because t7; not a new noun: renaming breaks every importer.
t49 (call): New export names extend their package's name without repeating it, because domain-first-packaging#exports-extend-package-name.
t50 (call): Deciding an error kind from an API response is a function of the response alone, kept apart from the code that sends the request, because compute-or-coordinate#logic-apart-from-collaborators.
t51 (call): Working out the wait before each retry is a function kept apart from the transport that sends the request and waits, because compute-or-coordinate#logic-apart-from-collaborators.
t52 (call): The paged listing and the retry transport are each handed their transport ready to use, and the retry transport is handed its clock the same way, because testing__unit#collaborators-received-set-up.
t53 (call): No piece of data is changed by more than one part of the library, because boundary-communication#find-shared-data; orders and cursors belong to the API, and the library only reads them.
t54 (call): The retry transport is the third transport, and nothing is extracted from the three, because earned-abstraction#evaluate-at-three; the interface is already their shared contract.
t55 (call): `ListOrders` sends the same request it sends today and is not rebuilt on top of the paged listing, because t8: "callers' tests with the recorded-response transport still pass"; not paging inside it: that breaks callers' recordings.
t56 (call): The library keeps nothing between runs, and the cursor the developer keeps is the only point a listing resumes from, because t34.
t57 (call): Only a rate-limited response is retried, because t6.
t58 (call): A retried write cannot be applied twice, because t30.
t59 (call): Every instant the library reads, such as a wait the API asks for given as a date, is handled in UTC, because utc-computation#utc-unless-one-zone-matters.
t60 (call): Time spent waiting is measured with a monotonic clock, because utc-computation#convert-to-utc-on-entry.
t61 (call): Not found, rate limited and invalid input each get an identity that callers can check, because failure-identity#give-failure-identity.
t62 (call): A failure that is none of those three kinds gets no new identity and keeps today's text, because failure-identity#give-failure-identity.
t63 (call): Each kind is a Go error type that callers check with `errors.As`, carrying the values they need as data, because failure-identity#compare-identity-not-text; not sentinels for `errors.Is`: they carry no data.
t64 (call): An invalid-input refusal is one error that lists every wrong field, because failure-identity#split-by-what-caller-acts-on.
t65 (call): Every error whose text the README lists keeps exactly that text, with its kind added alongside, because t7.
t66 (call): The new transport method goes on a new interface that extends the existing one, so existing transports still satisfy the old interface, because grow-dont-break#add-new-alongside-old.
t67 (call): `ListOrders` is marked deprecated, names the paged listing as its replacement, and keeps working until the September major version, because grow-dont-break#deprecate-external-contracts.
t68 (call): The deprecation notice, the changelog and the release notes all state the September removal, because t44.
t69 (call): No feature flag is used, because flag-your-changes#decide-what-needs-flag.
t70 (call): The retry transport is opt-in and the default transport stays as it is, because flag-your-changes#decide-what-needs-flag.
t71 (call): Each story ships as its own change that can be reverted on its own, because many-more-much-smaller-steps#shared-rollback-fate.
t72 (call): The release-blocking checks from t17 to t21, together with the consumer contract tests, are the signal that a change is failing, because dont-fly-blind#no-failure-signals.
t73 (call): The consumer contract tests cover only the API fields and responses the library reads, and are checked against the API's OpenAPI spec, because t29.
t74 (call): The functions that decide things and the code that coordinates the listing and the retries stay unexported, because intentionally-public#default-unexported.
t75 (call): Each new export answers a need named in your answers t32 to t38, and nothing else is exported, because intentionally-public#promote-on-concrete-need.
t76 (call): The retry transport takes its clock as an exported option where it is built, because public-api-surface-testing#unreachable-behavior-is-signal.
t77 (call): The paged listing is one call that takes a cursor and returns one page of orders plus the next cursor, because the session's pick: it works on every Go version; not an iterator: needs Go 1.23 or later.
t78 (call): An empty cursor starts at the first page, and an empty next cursor means the listing has ended, because the session's pick: it is the common cursor convention.
t79 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
t80 (call): Epics A, C and R each stay one slice, because thin-vertical-slice#one-slice-not-split.
t81 (call): Epic D is cut into two vertical slices, the retry transport first and the suite callers can run second, because thin-vertical-slice#one-slice-not-split.
t82 (call): The shared compliance suite is first built, unexported, inside the retry transport's story, because t17.
t83 (call): This file's design section is the feature's design document, because say-it-once#feature-reasoning-in-design-doc.

**Questions**

**t84:** What does the new transport method do, and who calls it? The options I see:
- (a) The library calls it on every transport, so it must do something sensible when a transport lacks the method.
- (b) Only the retry transport calls it, on the transport it wraps.

I don't know the method, so I have no pick. Tell me what it does, and what should happen when a transport doesn't have it.

**t85:** Does the retry transport wrap any other transport, or is it a separate HTTP transport? The options I see:
- (a) It wraps any transport: HTTP, recorded-response, or a caller's own.
- (b) It is an HTTP transport of its own.

My pick is (a): callers could then use it over the recorded-response transport in their tests.

**t86:** Where does an API failure get turned into an error kind? The options I see:
- (a) Once, in the client above the transport, so every transport, callers' own included, produces the same kinds.
- (b) Inside each transport.

My pick is (a): callers' existing transports can't produce kinds (t7(d)).

**t87:** How many times does the retry transport retry before it returns the rate-limited error? Should callers be able to change that number? My pick: 3 retries by default, and callers can set the number.

**t88:** When the API gives no wait, how long does the retry transport wait between attempts? My pick: start at 1 second, double each time, cap at 30 seconds, with no randomness. The alternative is adding random jitter so many callers don't retry in step.

**t89:** When the API does give a wait, what happens? My pick:
- The retry transport waits exactly that long.
- If that wait ends after the caller's context deadline, it returns the rate-limited error immediately, without waiting.

**t90:** Who chooses the page size? My pick: the API's default, unless the caller sets one on the paged call.

**t91:** Does listing orders change anything in the API? And does anything there mark an order as handled? My pick:
- Listing changes nothing in the API.
- Nothing in the API marks an order as handled. Only the cursor the developer keeps records how far they got.

**t92:** Should the library keep any copy of the orders? My recommendation: no copy. The library hands each page to the developer and keeps nothing, and a resumed listing fetches again from the kept cursor. Do you accept that?

**t93:** An order deleted from the account while a listing is between pages is not returned by that listing. Do you accept that loss? Please answer in your own words.

**t94:** Does the API expire cursors, or remove or change orders on its own, for example through retention? If cursors expire, what should a developer get when they resume with one that has expired?

**t95:** An order that is gone by the time a resumed listing reaches it is not returned. Do you accept that loss? Please answer in your own words.

**t96:** Epic B splits into three slices, one per error kind. Which kind is most wanted, and so goes first? My pick: rate limited, because the retry transport (D) also returns that kind.

## Turn 3 (owner)

t84: The new method lets a transport send the same request again, so a retry can resend it, including the body of a write. Only the retry transport calls it, on the transport it wraps, so (b). If the wrapped transport doesn't have the method, the retry transport doesn't retry and returns the rate-limited error right away.

t85: (a), it wraps any transport. Callers want to use it over the recorded-response transport in their tests.

t86: Your call, tell me what you pick and why.

t87: Agreed: 3 retries by default, and callers can set the number.

t88: Start at 1 second, double each time, cap at 30 seconds. Do add random jitter, because many of our ~300 importers hit the same API and I don't want them retrying in step.

t89: Agreed on both: wait exactly what the API asks, and if that wait ends after the caller's context deadline, return the rate-limited error immediately.

t90: Agreed: the API's default, unless the caller sets a page size on the paged call.

t91: Agreed: listing changes nothing in the API, and nothing there marks an order as handled. Only the developer's cursor records how far they got.

t92: Yes, no copy. The library hands over each page and keeps nothing.

t93: I accept it. If an order is deleted mid-listing, it's gone from the account, so not returning it is correct and nobody loses anything they should still have.

t94: The API doesn't remove or change orders on its own, and there's no retention purge. Cursors expire after 24 hours. Resuming with an expired cursor should give an error callers can check in code, telling them to start the listing again from an empty cursor.

t95: I accept it. An order that's gone when the resumed listing reaches it no longer exists in the account, so leaving it out is the right result.

t96: Agreed, rate limited goes first, since the retry transport returns it too.

## Turn 4 (session)

I've written the design and all ten stories to `docs/orders-client-stories.md`. Every design choice there says what was decided and who decided it: one of your thread answers, the strategy step it cites, or a session pick. Nothing has been filed anywhere else.

The story skill asks me to run a feedback skill (`workflow:feedback`) over the session before showing stories. I had no way to load it here, so that step was skipped and there is no feedback count.

**The stories, in the order they land**
- **Epic A:** List a large account's orders a page at a time. This goes first, as you asked.
- **Epic R:** Tell callers to move off `ListOrders` before the September major. It waits for A.
- **Epic B:**
  - B1: rate limited.
  - B2: not found.
  - B3: invalid input.
  - These run one after another, because they and A all edit the one function that decides error kinds.
- **Epic C:** Show callers every field the API refused, with its reason. It waits for B3.
- **Epic D:**
  - D1: let rate-limited calls recover on their own. It waits for B1.
  - D2: wait as long as the API asks.
  - D3: let callers check their own transport against the library's contract.

R can run alongside the B chain, D1 alongside B2, B3 and C1, and D2 alongside D3.

**Calls I made while drafting.** Correct any of these by its number.

t97 (call): An API failure is turned into its error kind once, in the client above the transport, because t86 handed the question back (the session's pick, owner deferred: callers' own transports produce no kinds).
t98 (call): An expired cursor gets its own error kind, because t94.
t99 (call): The expired-cursor kind is part of epic A's story, because t94 makes it part of resuming a listing.
t100 (call): The library learns a cursor has expired only from the API's expired-cursor response, as the OpenAPI spec defines it, because t29.
t101 (call): The HTTP and recorded-response transports both get the resend method, because t85.
t102 (call): Each wait is drawn evenly between half and all of the doubled delay after the 30-second cap, because the session's pick: it keeps 30 seconds a hard ceiling; not extra added on top: that breaks the 30-second cap.
t103 (call): The random draw is passed into the wait computation as a value, because compute-or-coordinate#logic-apart-from-collaborators.
t104 (call): If a computed wait would end after the caller's context deadline, the rate-limited error is returned at once, because t89.
t105 (call): If the context ends during a wait, the context's error is returned at once and no further request is sent, because the session's pick: Go's context convention.
t106 (call): A retry count of zero means no retries, and a negative count is refused when the transport is built, because the session's pick: zero value stays meaningful.
t107 (call): A page size of zero means the API's default, and any other size is passed to the API unchecked, because the session's pick: the API owns its limits.
t108 (call): Waits the API asks for count toward the retry limit like computed ones, because the session's pick: one limit, one rule.
t109 (call): The retry-transport slice is cut in two, retrying without an asked wait first and honouring the API's asked wait second, because thin-vertical-slice#one-slice-not-split; the size reason is in the design.
t110 (call): The removal is written as "September 2027", because t39: "next September", read from today's date.

**Two things to check when you read the file:**
- **Size estimate behind t109.** The retry transport came out at about 700 changed lines uncut, against a limit of about 500. That number is my estimate without the source. If the real code makes it smaller, D2 merges back into D1.
- **Where the release checks land.** The README string check is built in B1, and the `gorelease` check (the compatibility comparison against the last release) in D1. A1 ships before either, so for A1 that protection is only a written constraint, not a test. If you want those checks in place from the first release, I'd move both into A1.

**t111:** Please read the stories and say what's missing or wrong. Answer with a thread number to correct a call, or name the story to correct a story.

## Turn 4 (owner)

t111: Nothing missing; September 2027 is right, and moving the release checks into A1 is your call, tell me what you pick and why. DONE

## Turn 5 (session)

I've moved both release checks into story A1 and updated `docs/orders-client-stories.md`, so the file is final.

t112 (call): The README string test and the `gorelease` comparison are both built in A1, because t111 handed the placement back (the session's pick, owner deferred: A1 is the first release of this work, and t7 covers every release).

Why I picked A1: A1 also changes how errors come back, because it adds the expired-cursor kind, and it adds new exports. Your t7 promise covers every release, so the checks should be in place from the first one.

What changed in the file:
- **A1:** its acceptance now lists both checks. They replace the constraint about not changing the README strings, which was only written down and not tested.
- **B1 and D1:** the checks are no longer built there. B1's scenarios still check the README strings, and D1 still checks that every transport passes the shared compliance suite.
- **Design:** a new row under "Verification (all epics)" records the decision as yours handed back.

The stories are only in that file; nothing has been filed in a tracker.

## Turn 5 (owner)

DONE

