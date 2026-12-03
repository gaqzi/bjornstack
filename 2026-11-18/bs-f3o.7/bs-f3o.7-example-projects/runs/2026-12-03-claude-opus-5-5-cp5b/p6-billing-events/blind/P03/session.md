# Session P03

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory first so I wouldn't ask you anything the code can answer. I couldn't find a codebase there, so I have nothing to read yet (t4 asks where it is).

Your eight wants have two reasons behind them. Support wants to see what happened to a subscription (want 1). Finance wants to rebuild past revenue (want 2). Wants 3 to 8 are checks on whichever one we choose. The method keeps one reason per feature, so that choice comes first.

**t1.** Which actor and reason is this feature for? The other reason becomes a second feature that uses the same history.
- (a) As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.
- (b) As a finance analyst, I need every change to a subscription kept, so that I can rebuild the revenue for any past month.

I'd pick (a). It's your first want, and finance's month rebuild then reads the same kept history as a second feature. If finance is what's pushing this work, (b) is just as valid.

**t2.** I'd add these out-of-scope lines. Strike any, keep any or add your own:
- Changing how prices are calculated or when charges fall due.
- Changing card processor, or how card details are stored.
- Choosing the new plan names. This work keeps history readable across the rename but doesn't decide the rename.

I've left out lines about invoicing, the support dashboard, erasure and the charge path. Each of those settles a design question, so it gets answered in the architecture phase, either by you or by a cited strategy step.

**t3.** In one sentence: what is true after this ships that isn't true today?

**t4.** Where is the billing service's code (repo path or checkout)? I need it for the entry points, the subscriptions table's schema, the charge job and how invoicing and the dashboard connect, before I ask you anything about design.

## Turn 1 (owner)

**t1:** (a), support agent. Finance's month rebuild comes as the second feature on the same history.

**t2:** Keep the first two. Strike the third, because the names are already decided: Basic becomes Starter and Pro becomes Team, with prices unchanged. This work must keep history readable across that rename.

**t3:** Every change to every subscription is kept with when it happened, so support can see a subscription's full past and finance can rebuild any month's revenue.

**t4:** You won't get a checkout for this session. Work from the prompt and my answers, and note anything you'd normally confirm in code as an assumption.

## Turn 2 (session)

The goal is settled (t3), and since this work builds code, the architecture phase will run after verification. You confirmed there's no code to read (t4), so anything I'd normally check in the code is recorded as an assumption:

- **A1.** The billing service has an HTTP API that creates and changes subscriptions (plan, price, status).
- **A2.** A customer has one subscription, which is one row in `subscriptions` with plan, price, status and next charge date.

**Goal (from t1, t2, t3)**
> As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.

Out of scope: changing how prices are calculated or when charges fall due; changing the card processor or how card details are stored.

**Verification calls**

t5 (call): The E2E tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
t6 (call): The tests run the billing service and its Postgres for real, because testing__black-box-integration#real-inside-stub-outside.
t7 (call): The card processor is stubbed at the network boundary, because testing__black-box-integration#real-inside-stub-outside.
t8 (call): Invoicing and the support dashboard don't run in the tests, and the test acts in their place, because testing__black-box-integration#real-inside-stub-outside.
t9 (call): Contract tests cover only the card-processor calls billing makes, because testing__contract#identify-what-you-use.
t10 (call): Billing runs invoicing's and the support dashboard's expectations of subscription data as contract tests, because testing__contract#collect-consumer-contracts.
t11 (call): No compliance suite, because guidance/index.md, compliance-test-suites (one implementation, no stateful double).
t12 (call): Decisions that depend on time get "now" passed in as data and are proven in unit tests, because time-in-tests#how-tests-get-times.
t13 (call): Each request reads the clock once and hands that instant to the history entry, because time-in-tests#clock-in-coordination-only.
t14 (call): Black-box tests check the order and values of entries, never a time worked out from today, because time-in-tests#fixed-times-far-from-boundaries.
t15 (call): Unit tests run in Kotlin on JUnit 5, because the session's pick: usual Kotlin and Spring runner.
t16 (call): Decisions on data, such as what a change records and which plan a past entry shows, are proven in unit tests, because testing#push-tests-down.
t17 (call): The history boundary gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.

**Questions**

**t18.** Do you approve this happy path as the feature's definition of done? (Plans are shown under their new names, since your t2 answer said the rename is decided.)

```gherkin
Scenario: support sees each change to a subscription in order
  Given customer C's subscription S created through the billing API on plan Starter at 10.00
  When S's plan is changed to Team at 20.00 through the billing API
  Then S's history, read through the billing API, holds 2 entries, oldest first
  And the first entry is S created on Starter at 10.00
  And the second entry is S changed from Starter at 10.00 to Team at 20.00, with the time it was made
```

**t19.** Which failure should the unhappy path show? The top two are tied, because both are "data lost or exposed":
- (A) **Lost:** invoicing changes S's status to past_due and the change is missing from S's history. A missed change can never be recovered later.
- (B) **Exposed:** an erased customer's name or email can still be read in S's history. That's a privacy-law breach.

I'd pick (A). It breaks the promise this feature exists for, and erasure (B) will get its own story with both sides of its rule.

**t20.** A support agent reads one history entry (what changed, from what to what, and when). What do they do with it next?
- (a) They only read it to explain things to the customer.
- (b) They also need to know who made the change: the customer, invoicing, the support dashboard, or the charge run.
- (c) They act on the entry, for example by reverting it.

I'd pick (b). "What happened" usually comes with "who did it", and an entry can only record that when it's written.

**t21.** Where does finance's month rebuild go?
- (a) A second epic in the same file, defined after this one.
- (b) A later session.

I'd pick (a). Your list asks for it, and it builds on the same history design.

## Turn 2 (owner)

t18: Yes, approved as the definition of done.
t19: (A), the lost invoicing change; erasure gets its own story.
t20: (b), support needs to see who made each change.
t21: (a), a second epic in the same file.

## Turn 3 (session)

The verification phase is done: the happy path (t18) and the unhappy path (t19, a lost invoicing change) are fixed. Next is the architecture phase. Below are the decisions the rules already settle (calls, which you can correct by number), then the ones only you can make (questions).

One more assumption, because there's no code to check (t4):

- **A3.** Billing already has a scheduled charge run that charges each subscription whose next charge date has come.
- **A4.** Billing has no event store today.
- **A5.** Invoicing and the support dashboard connect to Postgres under their own database logins, so a write can be traced to the service that made it.

**Capabilities and structure**

t22 (call): `subscriptions` is a capability, because "each customer's subscription is one row".
t23 (call): `plans` is a capability, because "Plans are being renamed".
t24 (call): `charges` is a capability, because "Charges go to a card processor".
t25 (call): `revenue` is a capability, because "Finance can rebuild the revenue for any past month".
t26 (call): Capabilities never import each other, and a coordinating layer mediates between them, because domain-first-packaging#no-sibling-domain-imports.
t27 (call): Each capability is a top-level package named after it, because structure-is-intent#tree-shows-boundaries.
t28 (call): A package exports nothing until a caller outside it needs it, because intentionally-public#default-unexported.
t29 (call): The stored change is exported as `subscriptions.Event`, because domain-first-packaging#exports-extend-package-name.
t30 (call): `revenue` reads events only through what `subscriptions` exports, never its tables, because boundary-communication#remove-back-doors.

**Events and state**

t31 (call): Every change to a subscription is stored as an event before anything acts on it, because design-for-replay#act-only-after-stored.
t32 (call): An event records the accepted fact, such as "plan changed", not the request, because design-for-replay#fact-not-request-recorded.
t33 (call): Only a projector applying stored events writes the `subscriptions` table, because design-for-replay#state-only-from-projectors.
t34 (call): A stored event is never edited and is removed only through a tombstone event, because design-for-replay#events-unedited-tombstone-removal.
t35 (call): A change through the API stores its event, then the projector writes the row, then the API answers, because design-for-replay#act-only-after-stored.
t36 (call): Deciding the events for a request and applying an event to a subscription are pure functions, kept apart from storage, because compute-or-coordinate#logic-apart-from-collaborators.
t37 (call): Coordinators receive the clock, the event store and the card-processor client already set up, because testing__unit#collaborators-received-set-up.
t38 (call): The store is one plain events table in billing's Postgres with one projector loop and a stored checkpoint, no general bus, because earned-abstraction#keep-duplication-under-three.
t39 (call): The `subscriptions` table's existing columns keep their shape while anyone reads it, and anything new is added as new columns, because grow-dont-break#add-new-alongside-old.
t40 (call): Each plan gets a stable id that a rename never changes, because grow-dont-break#add-new-alongside-old.
t41 (call): History times are stored and returned as UTC instants, because utc-computation#utc-unless-one-zone-matters.
t42 (call): Support reads history at `GET /subscriptions/{id}/history`, because the session's pick: plain REST under the existing resource.

**Charges**

t43 (call): A charge is a reaction to a stored "charge due" event and never runs inside a save, because design-for-replay#act-only-after-stored.
t44 (call): The charge reaction passes the charge-due event's id plus its own name as the processor's idempotency key, because design-for-replay#outside-effect-once-per-event.
t45 (call): Each charge outcome is stored as an event before any next step acts on it, because design-for-replay#outside-effect-once-per-event.

**Slicing, rollout and signals**

t46 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
t47 (call): Each part your request names is its own vertical slice, starting with the history of changes made through billing, because thin-vertical-slice#one-slice-not-split.
t48 (call): Each slice ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
t49 (call): No story mixes structural and behavioural change, because many-more-much-smaller-steps#mixed-structural-behavioral.
t50 (call): The history endpoint ships without a flag, because flag-your-changes#decide-what-needs-flag.
t51 (call): Writing subscription changes through events goes behind its own code-level flag, `subscription_writes_via_events`, because flag-your-changes#decide-what-needs-flag.
t52 (call): Charging from events goes behind its own code-level flag, `charges_via_events`, because flag-your-changes#decide-what-needs-flag.
t53 (call): Both flags are rollout flags, removed in their own change once they are fully on, because flag-your-changes#remove-rollout-flags.
t54 (call): Each flag is turned on for a small share of subscriptions first and widened as the signals stay healthy, because flag-your-changes#activate-progressively.
t55 (call): An alert fires when the projector's checkpoint falls behind the newest event, because dont-fly-blind#no-failure-signals.
t56 (call): A nightly check compares the `subscriptions` rows against a rebuild from events and alerts on any mismatch, because dont-fly-blind#no-failure-signals.
t57 (call): An alert fires on any subscription with two successful charges for one period, because dont-fly-blind#no-failure-signals.
t58 (call): An alert fires on the charge failure rate, because dont-fly-blind#no-failure-signals.
t59 (call): An alert fires on charge-due events still waiting after their date, because dont-fly-blind#no-failure-signals.
t60 (call): Signals measure rates and lags, not event counts, because dont-fly-blind#vanity-metrics.
t61 (call): The feature's reasoning is kept once, in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.

**Questions: invoicing and the support dashboard**

**t62.** Does this work change invoicing and the support dashboard so they read and write through billing's API instead of the table?
- (a) Yes, this work moves both onto billing's API, and their table access ends once both have moved.
- (b) Their own teams move them onto the new API on their own schedule.
- (c) They keep direct table access permanently.

I'd pick (a): it removes the back door (boundary-communication#remove-back-doors) while they keep working.

**t63.** Until they've moved, how does one of their direct writes reach the history? Your t19 answer needs this.
- (a) A database trigger stores an event for each direct write, naming the service from its database login (A5). For those writes this breaks design-for-replay#state-only-from-projectors until they've moved, so I'd need you to accept that in your own words.
- (b) Revoke their write access now and make them use the API from day one. That breaks want 4 until they've switched.

I'd pick (a).

**t64.** Which changes do invoicing and the dashboard write today (for example status, plan, next charge date)? Do they follow the same rules as billing, or rules of their own? This decides whether billing alone owns subscription data (boundary-communication#single-owner). My guess is same rules, but you know this and I don't.

**Questions: plan rename**

**t65.** For an entry from before the rename, which name does the history show?
- (a) The name then, with today's name beside it: "Basic (now Starter)".
- (b) Only the name it had then.
- (c) Only today's name.

I'd pick (a).

**t66.** Does this work carry out the rename?
- (a) Yes, as a "plan renamed" event in `plans`. The old `plan` column keeps the old name until invoicing and the dashboard read the new plan id.
- (b) No, it happens elsewhere, and this work only keeps the history readable across it.

I'd pick (a).

**Questions: erasure**

**t67.** Where does a customer's personal data (name, email and so on) live today?
- (a) In billing. It would move to a `customers` capability, erasure would be a tombstone there, and subscription events would carry only the customer id.
- (b) In another service, and billing holds only the customer id.

**t68.** After erasure, finance would keep amounts and dates under a customer id that no longer leads to a person. Is that acceptable under your privacy obligations? Only you or your counsel can answer this.

**t69.** Does erasure change anything at the card processor?
- (a) Yes, billing asks the processor to delete the customer's stored card.
- (b) No.

I'd pick (a).

**Questions: card processor**

**t70.** How does the processor report a charge's outcome, and what marks that report as handled?
- (a) Only in the response to the charge call.
- (b) By webhook, handled once billing answers 2xx, which it does only after storing the outcome event.
- (c) Both.

I'd pick (c).

**t71.** Does the processor accept an idempotency key on a charge? If not, billing records "charge requested" before calling, and a crash between the call and recording its result could charge twice.

**t72.** Should billing keep a copy of the processor's response? I'd keep no copy (recommended): the outcome event holds the processor's charge id plus what billing decided (amount, period, outcome), and the full response is fetched again by that id when needed.

**t73.** These are the losses that no-copy accepts. Do you accept each one, in your own words?
- (a) A charge someone deletes at the processor.
- (b) A charge the processor itself expires or removes. Does it have a retention limit?
- (c) A charge gone by the time a rebuild fetches it by id.

**t74.** You said no customer is charged wrongly or twice. Which rare cases, if any, may be put right by hand rather than prevented? I'd pick only one: the processor failing to honour its own idempotency key.

**t75.** What do we call the card processor's wrapper in the code (domain-first-packaging#wrap-external-at-boundary)?
- `cardprocessor`: your own words, and says what it is, but doesn't say what it does for us.
- The vendor's name: precise, but ties the code to one vendor.
- `acquirer`: a domain term, but misleading if the vendor is a gateway rather than an acquirer.
- `paymentgateway`: familiar, but suggests a gateway we run ourselves.

I recommend `cardprocessor`, per domain-first-packaging#name-for-domain.

**Question: the quick migration**

**t76.** Which usual rules may the one-off migration skip? I'd skip two:
- Unit tests.
- The service's package structure (it would be a standalone script).

Instead, a check would confirm that every row has exactly one "brought over" event matching its values. I'd keep three rules:
- Events are stored in one transaction.
- Rerunning it skips subscriptions already brought over.
- Writes to the table are held for that transaction.

Each skip would be recorded per practicality-beats-purity#undocumented-deviation.

**Questions: the second epic (finance)**

**t77.** Do you approve this goal sentence: "As a finance analyst, I need any past month's revenue rebuilt from the kept history, so that I can check the month's books"?

**t78.** In one sentence: what is true after the finance epic ships that isn't true today?

**t79.** What counts as a month's revenue?
- (a) The sum of successful charges whose charge time falls in that month.
- (b) Each charge spread over the period it pays for.

I'd pick (a).

**t80.** Which time zone's calendar do finance's months follow? Please name it, or say UTC.

**t81.** History starts when the 400,000 subscriptions are brought over. What about months before that?
- (a) They're out of scope.
- (b) Past charges are brought over too (from the processor or invoicing) so earlier months can be rebuilt.

I'd pick (a).

## Turn 3 (owner)

A3–A5: correct; the charge run is nightly.

t62: (b), with a deadline. Billing ships the API, and the invoicing and dashboard teams move onto it themselves; they need a few weeks' notice. Their table access ends once both have moved.

t63: (a). I accept that until invoicing and the dashboard have moved to the API, their direct writes reach the history through a database trigger rather than the projector.

t64: Invoicing writes status (marking a subscription paid or past due) and the next charge date. The dashboard writes status (cancel, pause, reactivate) and plan changes support makes for a customer. Both follow the same rules as billing, so billing alone owns the data.

t65: (a), for example "Basic (now Starter)".

t66: (a). Basic becomes Starter and Pro becomes Team, with prices unchanged.

t67: (a). Name, email and card reference live in billing today.

t68: Yes. The name, email and card reference must go, and amounts and dates stay for the books under an anonymous id.

t69: (a).

t70: (c).

t71: Yes, it accepts an idempotency key on a charge.

t72: Your call. Tell me what you pick and why.

t73: (a) I accept it. (b) I accept it, whatever their retention limit is, because our events keep the amount, period and outcome finance needs. (c) I accept it for the same reason.

t74: Agreed, only the processor failing to honour its own idempotency key.

t75: Your call. Tell me what you pick and why.

t76: Skipping unit tests is fine, as long as the result is checked against the old rows. The rest is your call; tell me what you pick and why.

t77: Approved.

t78: Finance can rebuild the revenue for any month since the import from kept history, instead of having nothing to rebuild from.

t79: (a).

t80: Stockholm time; finance closes each month in Stockholm.

t81: (a).

## Turn 4 (session)

Your answers settle the remaining architecture items. Three items you handed back (t72, t75, t76) are now my picks, each with its reason. The finance epic still needs its verification questions answered, and I need a file name. After that I'll draft the stories.

**Picks for the items you handed back**

t82 (call): Billing keeps no copy of the processor's response, so an outcome event holds the processor's charge id, the amount, the period and the outcome, because the session's pick, owner deferred: t73 accepted the losses and finance needs only those values.
t83 (call): The card processor's wrapper is named `cardprocessor`, because the session's pick, owner deferred: it's your own words, and the vendor name would tie the code to one vendor.
t84 (call): The migration is a standalone script outside the service packages, because the session's pick, owner deferred: it runs once and is deleted afterwards.
t85 (call): The migration stores all its events in one transaction, because the session's pick, owner deferred: a failure part-way then leaves none stored.
t86 (call): A rerun of the migration skips subscriptions that already have a "brought over" event, because the session's pick, owner deferred: a rerun is then safe.
t87 (call): The migration holds writes to `subscriptions` for the length of its transaction, because the session's pick, owner deferred: a direct write can't then slip between reading a row and storing its event.
t88 (call): The migration has no unit tests, and a check that compares each old row with its "brought over" event replaces them, because t76.

**Calls that follow from your answers**

t89 (call): `customers` is a capability holding name, email and card reference, because t67.
t90 (call): Billing alone owns subscription data, because boundary-communication#single-owner.
t91 (call): Billing ships write endpoints covering invoicing's and the dashboard's changes, because t62.
t92 (call): Direct table access and the trigger end once both services have moved, because t62.
t93 (call): Until then, a trigger stores an event for each direct write, naming the writing service, because t63.
t94 (call): Erasure is a tombstone that removes name, email and card reference and keeps amounts and dates under an anonymous id, because t68.
t95 (call): Erasure asks the processor to delete the customer's stored card, as a reaction recorded as an event, because t69.
t96 (call): A charge's outcome is taken from the charge response and also from the webhook, because t70.
t97 (call): The webhook is answered 2xx only after its outcome event is stored, because design-for-replay#act-only-after-stored.
t98 (call): A webhook outcome already stored under the same processor charge id stores nothing new, because design-for-replay#outside-effect-once-per-event.
t99 (call): The nightly charge run takes its "as of" date as input, and the scheduler passes today's date, because time-in-tests#controlled-clock-as-collaborator.
t100 (call): Deciding which subscriptions are due is a pure function of the subscriptions and that date, because time-in-tests#how-tests-get-times.
t101 (call): Each flag state of `subscription_writes_via_events` and `charges_via_events` gets the same scenarios, because flag-your-changes#wire-behind-flag-off.
t102 (call): Charges are cut in two slices: one for the outcome in the charge response, one for an outcome arriving by webhook, because thin-vertical-slice#one-slice-not-split.

**Calls for the finance epic**

t103 (call): Revenue is computed in Europe/Stockholm and the zone is passed to the computation as an input, because t80.
t104 (call): That computation is tested with times east and west of Stockholm that fall on different dates there, because utc-computation#test-east-and-west.
t105 (call): The revenue read ships without a flag, because flag-your-changes#decide-what-needs-flag.
t106 (call): The finance epic stays one slice, because thin-vertical-slice#one-slice-not-split.
t107 (call): The revenue read's error rate is alerted on, because dont-fly-blind#no-failure-signals.
t108 (call): The finance epic's black-box tests run in Kotlin against real Postgres with the card processor stubbed, because testing__black-box-integration#real-inside-stub-outside.

**Questions**

**t109.** Which time puts a charge in a month?
- (a) The time the processor reports success.
- (b) The charge date the nightly run charged for.

I'd pick (b). It doesn't move when an outcome arrives late. With (a), a run at 23:50 on 31 March that succeeds at 00:10 lands in April.

**t110.** Finance asks for one month's revenue and gets a total plus one line per successful charge (anonymous id, subscription, amount, charge date). What does finance do with it next?
- (a) Read it in a JSON endpoint, `GET /revenue/{yyyy-mm}`.
- (b) Download the same as CSV to reconcile in a spreadsheet against the processor's payouts.
- (c) Only the total is needed.

I'd pick (b).

**t111.** Do you approve this happy path as the finance epic's definition of done? It assumes (b) for t109.

```gherkin
Scenario: finance rebuilds a past month's revenue
  Given subscription S charged 10.00 by the nightly run for 2019-03-10
  And subscription T charged 20.00 by the nightly run for 2019-03-20
  And subscription U charged 20.00 by the nightly run for 2019-04-10
  When finance asks for the revenue of 2019-03
  Then the revenue is 30.00
  And the lines are S at 10.00 and T at 20.00
```

**t112.** Which failure should the finance epic's unhappy path show? Both of the top two give a wrong result:
- (A) An erased customer's charge drops out of the month, so the books no longer match.
- (B) A charge near midnight lands in the wrong Stockholm month.

I'd pick (A). (B) is a computation and is proven in unit tests per testing#push-tests-down, while (A) only shows through the real erasure and revenue paths.

**t113.** What should the output file be called, and where should it go? I'd suggest `subscription-history-stories.md` in the working directory.

## Turn 4 (owner)

t109: (b), the charge date the nightly run charged for.
t110: (b), CSV download so finance can reconcile against the processor's payouts.
t111: Yes, approved as the finance epic's definition of done.
t112: (A), an erased customer's charge must still count in its month.
t113: One markdown file, `subscription-history-stories.md` in the working directory is fine.

## Turn 5 (session)

Thanks, the finance epic's verification is settled. Before I draft, three erasure questions are still open. The story can't be written correctly until they're answered. Your answers also lead to these calls:

t114 (call): Because a charge's month comes from its charge date (t109), Stockholm time (t80) is used in one place: the nightly scheduler works out "today" in Europe/Stockholm and passes it to the charge run as its "as of" date. This replaces t103's wording, and t104's east-and-west tests apply to that date.
t115 (call): Finance downloads a month's revenue as CSV at `GET /revenue/{yyyy-mm}`, because the session's pick: one URL per month.
t116 (call): The CSV has one row per successful charge (anonymous id, subscription, amount, charge date) and ends with a `total` row, because the session's pick: matches the approved happy path.
t117 (call): The rename is made through an operator endpoint, `POST /plans/{id}/rename`, which stores a "plan renamed" event, because the session's pick: one audited entry point.
t118 (call): When `subscription_writes_via_events` is off, the old write path names its caller in a transaction-local setting, and the trigger copies that caller into the event, because the session's pick: history still says who.

**t119.** A customer with an active subscription asks to be erased. What happens?
- (a) Erasure is refused until the subscription is cancelled.
- (b) Erasure first cancels the subscription, recorded in its history as by erasure, so no further charge can run. Then it erases.

I'd pick (b). A charge can't run anyway once the card reference is gone.

**t120.** Who asks billing to erase a customer?
- (a) Support, through the support dashboard calling a billing endpoint.
- (b) A privacy or compliance tool calling the same endpoint.

I'd pick (a). That makes the support agent the actor, as in this epic.

**t121.** Invoicing and the dashboard may keep their own copies of a customer's personal data. Does billing's erasure do anything about those?
- (a) No. Each service erases its own copies, and that's outside this work.
- (b) Billing records an event that tells them to erase.

I'd pick (a). That keeps billing's erasure to the name, email and card reference you listed in t68.

## Turn 5 (owner)

t119: (b). Cancel first, recorded in history as by erasure, then erase. No charge may run after an erasure request.

t120: (a). Support asks through the dashboard, and the support agent is the actor.

t121: (a). Each service erases its own copies, and that is outside this work.

## Turn 6 (session)

I've written the design and both epics' stories to `subscription-history-stories.md` in the working directory. Every design entry says what was decided and its source: a strategy step, your answer to a thread, or a choice I made.

**Epic 1: support sees every change.** Nine stories, all vertical slices:
- **S1** (walking skeleton): show support each change made through billing.
- **S2**: keep the changes invoicing and the dashboard write straight to the table, using the database trigger you accepted in t63.
- **S3**: show "Basic (now Starter)" across the rename.
- **S4**: bring over the 400,000 existing subscriptions with a one-off SQL script, checked against the old rows.
- **S5**: charge each subscription once per charge date.
- **S6**: keep an outcome the card processor reports by webhook, once.
- **S7**: erase a customer and keep their charges for the books.
- **S8**: give invoicing and the dashboard billing endpoints for the changes they make.
- **S9**: refuse direct table writes once both services have moved.

**Epic 2: finance.** One story, **R1**: download a past month's revenue as CSV.

The dependency summary at the end of the file says which stories can run in parallel.

**Calls I made while drafting** (correct any by its number):
- t122: one shape for every history entry: `at`, `by`, `kind`, `from`, `to`.
- t123: support asks for erasure through `POST /customers/{id}/erasure`.
- t124: processor webhooks arrive at `POST /cardprocessor/webhooks`.
- t125: the migration is one SQL script run with psql.
- t126: schema migration files are named by timestamp, and each story creates its own tables, so parallel stories don't collide.
- t127: CSV rows are ordered by charge date, then subscription id.
- t128: a charge that times out or gets a 5xx is retried with the same idempotency key; a decline is final.
- t129: a repeated erasure request is answered 200 and stores nothing new.
- t130: card-deletion failures follow the same pattern as t128, except that "card not found" counts as done and any other refusal raises an alert.

**Assumptions you haven't confirmed yet** (A6 to A11):
- **A6:** billing's API can tell which service is calling it.
- **A7:** every plan is charged monthly.
- **A8:** the statuses are active, past_due, paused and cancelled.
- **A9:** the processor signs its webhooks.
- **A10:** billing already has an error response shape.
- **A11:** schema changes go through a migration tool.

A7 matters most: S5's "next charge date is 2019-04-10" depends on it.

Two smaller things:
- From your t121 answer, I added an out-of-scope line to epic 1: erasing the customer's copies held by other services.
- The skill asks me to run `workflow:feedback` over the session before showing you the stories. That skill isn't available here, so it didn't run and I have no counts line to give you.

Please read the stories and point out anything the session missed, especially S5's charge scenarios and S7's erasure scenarios, since those touch money and privacy law.

## Turn 6 (owner)

t122–t130: Your calls, and they stand. t128 and t130 are fine provided the same idempotency key means a charge never goes out twice.

A6: Yes, each service calls billing with its own credentials.
A7: Yes, every plan is charged monthly.
A8: Yes, those four are the statuses.
A9: Yes, the processor signs its webhooks.
A10: Yes, billing already has an error shape. Reuse it.
A11: Yes, schema changes go through a migration tool. Which one is your call; tell me what you pick and why.

Review:
- **S5:** Add a nightly run that crosses midnight or is rerun after a crash; it must still charge once. Add a rollback mid-cycle: billing goes back to the old row, and no charge is lost or doubled.
- **S7:** Name, email and card reference must go. Amounts and dates stay under an anonymous id, and R1's CSV must show only that id.
- **R1:** Month boundaries are Stockholm time.

DONE

## Turn 7 (session)

I've updated `subscription-history-stories.md` with your review and the confirmed assumptions. The design now has entries t131 to t137.

**S5: a run that crosses midnight or is rerun.** I found a real double-charge hole here. A run still going past midnight could overlap the next night's run, and each would store its own "charge due" event with a different key.
- **t132:** the store now refuses a second "charge due" for the same subscription, charge date and attempt. A charge's date is the subscription's due date, not the run's date.
- **t133:** the idempotency key is now built from subscription, charge date, attempt and the reaction's name, replacing "event id plus name" (t44).
- **New scenarios:** a crash after the processor took the money, a run overlapping the next night, and a declined charge whose next attempt gets a new key.
- **t128 and t130 stand on your condition:** a retry with the same key never charges twice. The one exception is the processor not honouring its own key (t74).

**Rollback mid-cycle is a new story, S10** (t135). This needs a small change to the old charge run (t134). It sends the same key as the new path and records its outcomes in the same charge records. Without that change, switching the flag could double a pending charge, and charges taken while the flag was off would be missing from finance's revenue. S10 covers four cases:
- switching on after the old run charged;
- switching off after the new path charged;
- a charge pending when the flag goes off;
- an old-run charge still reaching finance.

**S7: the anonymous id.**
- **t136:** every customer gets a random anonymous id when created or brought over. Subscription and charge records name the customer only by that id. The only link from it to the customer's id is in the customer's own records, which erasure removes.
- **This reaches S1 and S4,** because stored records are never edited: the anonymous id has to be there from the very first record.
- **t137:** R1's CSV is now `anonymous_id,amount,charge_date` plus a total row. The customer id and subscription id are gone, because either could lead back to a person through another service. This changes the wording of the finance happy and unhappy paths you approved (t111, t112), as your review asked.

**R1: Stockholm month boundaries.** A charge's date already comes from "today" in Stockholm (t114), so a month never cuts at UTC midnight. R1 now has a scenario for a run starting at 00:30 Stockholm on 1 April (still 31 March in UTC) counting in April. S5 has the matching scheduler scenarios with times east and west of Stockholm.

**Migration tool (t131):** Flyway with plain SQL files, allowing files to apply out of order so stories built in parallel can land in any order. If billing already runs another tool, keep that one.

**Still open:** one new assumption is unconfirmed. **A12:** a declined charge is tried again on a later nightly run, as billing does today. S5's decline scenario and the attempt number in the key depend on it. If billing doesn't retry declines today, that scenario changes.

S5 is near the size where a story usually splits. It holds one rule, charge once per due date, so I've left it whole.

## Turn 7 (owner)

A12: Yes, confirmed. Billing today retries a declined charge on a later nightly run, so keep S5's decline scenario and the attempt number in the key.

## Turn 8 (session)

I've recorded A12 as confirmed in `subscription-history-stories.md`. S5's decline scenario and the attempt number in the idempotency key (t133) stay as written, and nothing else in the file needed to change.

All twelve assumptions are now confirmed, and nothing in the design or stories is still waiting on you. The file is ready to hand to whoever builds it:

- **Epic 1** has stories S1 to S10.
- **Epic 2** has R1.
- **Order:** the dependency summary at the end says which stories run in order and which can run in parallel.

One thing to know before work starts: S9, which ends direct table access, can't land until the invoicing and dashboard teams confirm they've moved to the API. Those teams need a few weeks' notice of that date.

## Turn 8 (owner)

DONE

