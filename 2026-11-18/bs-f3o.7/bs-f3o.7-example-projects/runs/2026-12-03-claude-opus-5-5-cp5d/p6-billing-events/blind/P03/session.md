# Session P03

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before asking anything, I looked for the codebase so I wouldn't ask you things the code can answer. Nothing in this session's working directory is readable as a project. I loaded the strategy index, which I'll use for the design choices later. Everything below is the **Goal** phase. The design and stories come after it.

**t1.** I can't see the Kotlin service here. Where is the code? Options:
- (a) Point me at a path and I'll read the subscriptions model, its writers, and the processor client before the design phase.
- (b) There's no code access, and I record the facts I need as assumptions.

I'd pick (a). Facts like who writes `next_charge_date` and how a charge is keyed are cheaper to read than to guess.

**Goal.** Your list has two separate reasons in it: support seeing what happened, and finance rebuilding a month. Either would still be wanted without the other, so I'm drafting them as two epics in the same file. I read your items 3–8 as checks on those two, not separate features:
- the migration
- invoicing and the dashboard keep working
- the rename
- erasure
- correct charges
- being able to stop

**t2.** Is this the support sentence?
> As a support agent, I need every change to a customer's subscription kept, so that I can tell the customer what happened to their subscription.

I need a single reason. Why does support want the history: to answer a customer's question, to settle a billing dispute, or something else? I'd pick "settle a billing dispute", but it's your call.

**t3.** Is this the finance sentence?
> As a finance analyst, I need each subscription's billing as it stood on any past date, so that I can rebuild the revenue for a past month.

Again, I need one reason. Why rebuild a past month: an audit, reconciling against the card processor's settlements, or restating after a correction? I'd pick reconciliation.

**t4.** Is my sorting of items 3–8 as checks on these two epics right? If any of them is something you'd want even without the history, it's its own feature, and I'll make it a third epic.

**t5.** I'm offering these out-of-scope lines. Strike or keep each:
- No change to plans, prices, or how a price is chosen; the rename only changes names.
- No new revenue reporting or dashboards for finance beyond rebuilding a month's figures.
- No change to who may request erasure or how the request is received.

I've left out any line about changing invoicing, the support dashboard, or the processor integration on purpose. That's decided in the architecture phase, not here.

**t6.** The exit test: in one sentence, what is true after this ships that is not true today?

## Turn 1 (owner)

t1: (b). There's no code access this session, so record what you need as assumptions and list them in the file. Facts you already have from me: charges run nightly, and a charge must never go out twice.

t2: Yes, with the reason "so that I can settle a customer's billing dispute."

t3: Yes, with reconciliation as the reason: "so that I can reconcile a past month's revenue against the card processor's settlements." Months close in Stockholm time.

t4: Yes, the sorting is right. Items 3–8 are checks on the two epics, so there's no third epic.

t5: Keep all three. The rename is Basic → Starter and Pro → Team, with prices unchanged.

t6: Every change to every subscription, including the 400,000 migrated ones, is kept and can be read back as of any past date. Billing, invoicing and the dashboard still charge and work correctly while that happens.

## Turn 2 (session)

I've read the testing strategies (`testing`, `testing__black-box-integration`, `testing__contract`, `time-in-tests`). Before the architecture phase, this round settles **Verification**: how we'll know each of the two features works. As you asked in t1, I'm recording code facts as assumptions.

**Code facts I'm assuming (from t1).** Correct any of these by number:
- **t7.**
  - The billing service has an HTTP API through which plan changes and cancellations are made today.
  - The nightly charge run is code in this service, and it charges each subscription whose next charge date has come.
  - The service keeps no record of a charge beyond moving the next charge date forward.
  - Subscription rows hold a customer id, not names or emails. Personal data lives elsewhere in the service.

**Calls.** Each of these is settled by your words or a rule. Reply with its number to change it.
- **t8 (call):** The black-box tests are written in Kotlin, because the prompt says "It is written in Kotlin with Spring and Postgres".
- **t9 (call):** The unit tests are Kotlin on JUnit 5, because the session's pick: Spring's default test runner.
- **t10 (call):** The black-box tests run the service and its Postgres for real, because testing__black-box-integration#real-inside-stub-outside.
- **t11 (call):** The card processor is stubbed at its HTTP boundary in black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- **t12 (call):** Consumer contract tests cover only the processor calls and responses the charge run uses, because testing__contract#identify-what-you-use.
- **t13 (call):** Invoicing's and the dashboard's expectations of subscription data run as provider-side contract tests in this service's suite, because testing__contract#collect-consumer-contracts.
- **t14 (call):** No shared compliance suite is written, because guidance/index.md, compliance-test-suites: the processor stub only records calls.
- **t15 (call):** Rebuilding a subscription's state as of a date is tested as a computation with the date passed in, because time-in-tests#how-tests-get-times.
- **t16 (call):** Deciding which Stockholm month a charge falls in is tested as a computation with the instant passed in, because time-in-tests#how-tests-get-times.
- **t17 (call):** The black-box tests start the charge run for a business date given as input, never by setting a clock, because time-in-tests#controlled-clock-as-collaborator.
- **t18 (call):** Black-box test data is dated years back and far from month ends, because time-in-tests#fixed-times-far-from-boundaries.
- **t19 (call):** Rebuilding state as of a date, the month a charge falls in, and summing revenue are proven in unit tests, not through the entry points, because testing#push-tests-down.
- **t20 (call):** The charge run's unhappy path is a run that stopped after the processor accepted a charge and is run again, and the processor receives no second charge, because t1 says "a charge must never go out twice".
- **t21 (call):** The finance read's unhappy path is a month that includes an erased customer's charges, which are still counted, because testing__black-box-integration#one-happy-one-unhappy ranks data lost first.

Invoicing and the dashboard write straight to the table, which is a second way in. Its happy and unhappy test pair waits for the architecture phase, which decides who owns that table.

**Questions**
- **t22.** How does support read a subscription's history?
  - (a) A new HTTP endpoint on the billing service, which the dashboard calls.
  - (b) A history table the dashboard reads directly.
  - (c) Both.

  I'd pick (a).
- **t23.** How does finance get a month's revenue?
  - (a) An HTTP endpoint that returns the month's charge lines and their total.
  - (b) A CSV export.
  - (c) An as-of read of subscription state, with finance doing the sums.

  I'd pick (a).
- **t24.** What is "the revenue for a month"?
  - (a) Successful charges whose charge time falls in that Stockholm month (cash basis).
  - (b) Each charge spread over the period it pays for (accrual).

  Also, do refunds exist in this service today? If they do, does a refund count against the month it's made in? I'd pick (a), because you match the figures against settlements.
- **t25.** A support agent gets each history entry. What does the support agent do with it next? My guess: they quote it to the customer in the dispute, including when the change happened and who made it (the customer, billing, invoicing, or the dashboard). That would mean every entry records where the change came from.
- **t26.** Finance gets each charge line. What does finance do with it next? My guess: they match it to a settlement line by the processor's charge id. That would mean every charge line carries the processor's id.
- **t27.** After the rename, what does the history show for an old change: the plan's name at the time ("Basic"), today's name ("Starter"), or both? I'd pick both: the name at the time, with today's name beside it.
- **t28.** What's the top unhappy path for the support history? The two highest-ranked failures:
  - (a) A change that invoicing or the dashboard wrote straight to the table is missing from the history. That's data lost.
  - (b) An erased customer's personal data is shown in the history. That's data exposed.

  I'd pick (a), because direct writes are the most likely way the history goes wrong.
- **t29.** Do you approve these happy-path drafts? They assume my picks for t22–t24 and t27.

```gherkin
Scenario: support reads every change to a subscription
  Given subscription S on plan "Basic" at 99.00, created 2019-03-04
  And S moved to plan "Pro" at 199.00 on 2019-05-10 through the billing API
  When a support agent asks for S's history
  Then the history lists S's creation and the plan change, oldest first
  And the plan change shows "Basic" (now "Starter") to "Pro" (now "Team"), 99.00 to 199.00, on 2019-05-10, made through the billing API

Scenario: a due subscription is charged once and the charge is kept
  Given subscription S active on plan "Pro" at 199.00 with next charge date 2020-02-15
  When the charge run runs for 2020-02-15
  Then the processor receives one charge of 199.00 for S
  And S's history has a charge of 199.00 carrying the processor's charge id
  And S's next charge date is 2020-03-15

Scenario: finance reads a past month's revenue
  Given S was charged 199.00 on 2020-02-15, processor charge id "ch_1"
  When finance asks for the revenue for February 2020
  Then the month lists charge "ch_1" of 199.00 for S
  And the month's total is 199.00
```

## Turn 2 (owner)

t7: Correct, keep them as assumptions.
t8–t21: No changes.
t22: Your call, tell me what you pick and why. The dashboard team will change their code if given a few weeks.
t23: Your call, tell me what you pick and why.
t24: (a), cash basis by Stockholm month, since finance closes each month in Stockholm time. This service has no refunds today.
t25: Yes, your guess is right. Every entry records when the change happened and who made it.
t26: Yes, they match each line to a settlement by the processor's charge id.
t27: Both: the name at the time, with today's name beside it.
t28: (a).
t29: Approved.

## Turn 3 (session)

I've read the rule files for the architecture phase. t22 and t23 came back to me, so I've settled them first: one from a rule, one as my own pick. Below are the architecture calls that a rule or your answers settle, then the questions only you can answer. I won't draft any stories until every one of these is answered.

**t22 and t23, settled**
- **t30 (call):** Support reads history through a new HTTP endpoint on the billing service, which the dashboard calls, because boundary-communication#remove-back-doors (t22).
- **t31 (call):** Finance gets a month's charge lines and total from a new HTTP endpoint on the billing service, because the session's pick, owner deferred: each line must carry its charge id (t23).

**Capabilities**
- **t32 (call):** The service has a capability for subscriptions and every change made to them, because domain-first-packaging#identify-domains.
- **t33 (call):** It is named `subscriptions`, because the prompt uses "subscription" for one thing throughout.
- **t34 (call):** The service has a capability for charging cards on the nightly run, because domain-first-packaging#identify-domains.
- **t35 (call):** It is named `charges`, because the prompt says "Charges go to a card processor".
- **t36 (call):** The service has a capability for plans and their names over time, because domain-first-packaging#identify-domains.
- **t37 (call):** It is named `plans`, because the prompt says "Plans are being renamed".
- **t38 (call):** The service has a capability for a month's revenue, because domain-first-packaging#identify-domains.
- **t39 (call):** It is named `revenue`, because the prompt says "rebuild the revenue for any past month".
- **t40 (call):** The card processor's client lives inside `charges`, and no processor type leaves it, because domain-first-packaging#wrap-external-at-boundary.
- **t41 (call):** No capability imports another; the HTTP handlers and the charge run coordinate between them, because domain-first-packaging#no-sibling-domain-imports.

**Computation and coordination**
- **t42 (call):** Deciding which events a request produces, and applying an event to state, are pure functions kept apart from storing, because compute-or-coordinate#logic-apart-from-collaborators.
- **t43 (call):** The charge run and the HTTP handlers receive their event store, processor client and clock already set up, because testing__unit#collaborators-received-set-up.

**Who owns the data**
- **t44 (call):** The billing service is the one owner of subscription data, because boundary-communication#single-owner and the prompt's "We run a subscription billing service".
- **t45 (call):** The dashboard moves its reads and writes to billing's HTTP API, because you said in t22 that "The dashboard team will change their code if given a few weeks".

**Replay, and never charging twice**
- **t46 (call):** Every change is stored as an event before anything reads or acts on it, because design-for-replay#act-only-after-stored.
- **t47 (call):** Each change event carries the whole subscription as it stood after the change, because the session's pick: an as-of read needs no fold.
- **t48 (call):** The charge run first stores a ChargeDue event, because design-for-replay#act-only-after-stored.
- **t49 (call):** It then calls the processor with that event's id plus "charge-run" as the idempotency key, because design-for-replay#outside-effect-once-per-event.
- **t50 (call):** It then stores the processor's result as ChargeSucceeded or ChargeDeclined, because design-for-replay#act-only-after-stored.
- **t51 (call):** Only after that result event does the next charge date move forward, because design-for-replay#state-only-from-projectors.
- **t52 (call):** The store refuses a second ChargeDue for the same subscription and charge date, because design-for-replay, Terms, "Unique values" (that rule has no id).
- **t53 (call):** Erasure removes events only through a tombstone event, because design-for-replay#events-unedited-tombstone-removal.

**Clock and zone**
- **t54 (call):** Every instant is stored in UTC, because utc-computation#convert-to-utc-on-entry.
- **t55 (call):** The month a charge falls in is worked out in Europe/Stockholm, passed in as an input, because t24 says "finance closes each month in Stockholm time".

**Failures**
- **t56 (call):** The processor client turns the processor's errors into Declined and Unavailable, and nothing above it sees the processor's own errors, because failure-identity#translate-at-entry.
- **t57 (call):** The history endpoint answers 404 for an unknown subscription, because failure-identity#give-failure-identity.

**Rollback, flags and signals**
- **t58 (call):** History recording, the charge run's change, the migration and each endpoint ship and roll back on their own, because many-more-much-smaller-steps#shared-rollback-fate.
- **t59 (call):** The two new endpoints get no flag, because flag-your-changes#decide-what-needs-flag.
- **t60 (call):** The charge run's change sits behind the rollout flag `charge_run_keyed_charges`, because flag-your-changes#decide-what-needs-flag.
- **t61 (call):** History recording sits behind the rollout flag `subscription_history_recording`, because flag-your-changes#decide-what-needs-flag.
- **t62 (call):** Each flag widens by share of subscriptions, from one percent to all, because flag-your-changes#activate-progressively.
- **t63 (call):** Each flag and its off path are removed once fully on, because flag-your-changes#remove-rollout-flags.
- **t64 (call):** Each charge run reports how many subscriptions were due and how many were charged, declined or unavailable, and alerts when they don't add up, because dont-fly-blind#vanity-metrics.
- **t65 (call):** A nightly check compares every subscription row with the state in its latest event and alerts on any mismatch, because dont-fly-blind#no-failure-signals.

**Code organisation**
- **t66 (call):** Each package exports only what the handlers and the charge run call, because intentionally-public#default-unexported.
- **t67 (call):** The feature's reasoning is kept in this file's design section, because say-it-once#feature-reasoning-in-design-doc.
- **t68 (call):** The implementer searches the code for an existing event store and, with fewer than three, writes this one specifically, because earned-abstraction#search-before-implementing.

**Slicing**
- **t69 (call):** There is no slice 0, because thin-vertical-slice#needs-slice-zero: the event tables live in the Postgres already wired.
- **t70 (call):** Each epic is cut into the parts your list names, most wanted first, because thin-vertical-slice#one-slice-not-split.

**Questions**
- **t71.** Does this feature change anything in invoicing?
  - (a) Invoicing moves to billing's API, like the dashboard.
  - (b) Invoicing keeps writing to the table for now.

  Also: do invoicing and the dashboard connect to Postgres under their own database roles? I'd pick (a), with a few weeks of runway.
- **t72.** Until the last direct writer has moved, how are its writes kept as history?
  - (a) A trigger on `subscriptions` stores an event for every write, from any writer, in the same transaction. The writer comes from the database role.
  - (b) `subscriptions` becomes a view with the same name and columns. Its triggers store the event first, and a SQL projector writes the state.

  Both break design-for-replay#state-only-from-projectors for as long as they stand: (a) lets the writer change state before any event exists; (b) runs a second projector beside the Kotlin one. Under practicality-beats-purity that needs your agreement and a reason. I'd pick (a): invoicing and the dashboard notice nothing, and turning it off leaves billing as it is today.
- **t73.** Assuming (a) in t72: the unhappy test for direct writes. I'd pick invoicing deleting a subscription row, with the history still keeping the whole row and who deleted it. That's the "data lost" failure.
- **t74.** Does the processor accept an idempotency key, and for how long does it remember one? A rule says to state which rare double-charge cases are left to be put right by hand. My pick: none while the key is remembered; after that, only a run re-started after that window.
- **t75.** When the processor is unavailable, what does the charge run do?
  - (a) Retry with the same key up to 3 times within the run, then leave it for the next night.
  - (b) Leave it for the next night straight away.

  Also, for a declined card: does the run only record it and leave the next step to whatever happens today? I'd pick (a), and only record the decline.
- **t76.** The nightly run decides "today" by some clock. Which zone should decide whether a subscription is due: Stockholm, UTC, or whatever today's code uses? I'd pick whatever today's code uses, unchanged.
- **t77.** Which time puts a charge in a month: when our run stored the processor's acceptance, or the time the processor stamps on the charge? I'd pick the processor's time, because settlements carry it.
- **t78.** The processor's timestamp arrives with its own offset, and a reader may care about it (utc-computation#keep-offset-people-read). Should charge entries keep that offset beside the UTC instant? I'd pick no.
- **t79.** The 400,000 migrated subscriptions have no history before the migration. What does "any past date" give for them?
  - (a) The history starts at the migration, and an earlier date answers "no history before <date>".
  - (b) Also bring over past charges from the processor's records, so finance can rebuild months before the migration.

  I'd pick (a). Option (b) would be its own part.
- **t80.** After a customer is erased:
  - Support sees only "erased on <date>" for that subscription.
  - Finance keeps each charge's amount, time, plan, processor charge id and subscription id, with the customer id removed.

  Is that right, and does finance have the legal basis to keep the processor charge id? Those are my picks.
- **t81.** Where do erasure requests come from?
  - (a) An HTTP call to billing, answered once the tombstone is stored.
  - (b) A queue or another team's system, which billing reads from.

  If (b), say what marks a request as handled there. I'd pick (a).
- **t82.** Only if t81 is (b): do you accept these losses?
  - A request deleted or moved out of that system before billing reads it.
  - A request the system expires on its own.
  - A request gone when billing fetches it again by id.
- **t83.** How does the row hold the plan today: a stable code whose name is looked up elsewhere, or the name itself? And does this feature carry out the rename (Basic → Starter, Pro → Team), or does another change? I'd pick: a stable code, and this feature records the rename as a dated name change in `plans`.
- **t84.** What should the capability that handles erasure requests be called?
  - `erasure`: stresses the legal act. Misleading because finance keeps charges.
  - `forgetting`: stresses the right to be forgotten. Vague about what is kept.
  - `privacyRequests`: stresses the incoming request. Misleading because it suggests access requests too.
  - `anonymisation`: stresses what happens to kept data. Misleading because support history is removed, not anonymised.

  I'd pick `erasure` (domain-first-packaging#name-for-domain).
- **t85.** Can finance ask for the current month, which hasn't closed yet?
  - (a) Yes, it answers with the month so far.
  - (b) No, it's refused until the month has ended in Stockholm.

  I'd pick (b).
- **t86.** If you turn `subscription_history_recording` off, changes made while it's off aren't recorded.
  - (a) Accept the gap, with a "recording paused" and "recording resumed" marker so as-of reads can say they're unsure.
  - (b) Recording may never be turned off after full rollout.

  I'd pick (a).
- **t87.** The quick one-off migration: which usual rules may it skip? My pick:
  - It skips its own black-box and unit tests, and the flag.
  - It keeps a re-run that skips subscriptions already brought over.
  - It writes a batch's events in one write.
  - It's checked afterwards by a query showing 400,000 baseline events, each equal to its row.

## Turn 3 (owner)

t71: (a). Invoicing moves to billing's API like the dashboard; their team will change their code given a few weeks. Yes, each connects under its own database role.

t72: Your call, tell me what you pick and why.

t73: Your call, tell me what you pick and why.

t74: Yes, it accepts an idempotency key and remembers it for 24 hours. I accept your pick: no hand-fixed cases while the key is remembered, and after that only a run restarted outside the window.

t75: (a), retry up to 3 times with the same key and then leave it for the next night. For a declined card, only record it; today's handling stays as it is.

t76: Whatever today's code uses, unchanged.

t77: The processor's time.

t78: No.

t79: (a).

t80: Yes, that's right. The name, email and card reference go; amounts and dates stay under an anonymous id. Finance may keep the processor charge id, because bookkeeping law requires us to keep transaction records.

t81: (a).

t82: Not applicable, since t81 is (a).

t83: The row holds a stable code. This feature records the rename as a dated name change: Basic becomes Starter, Pro becomes Team, with prices unchanged.

t84: Your call, tell me what you pick and why.

t85: (b).

t86: (a). Turning it off must leave billing reading the old row with no lost charges.

t87: I accept that it skips the usual tests, as long as its result is checked against the old rows. The re-run, batching and flag are your call; tell me what you pick and why.

## Turn 4 (session)

Here are your four hand-backs, settled, plus the calls your answers lead to. Four new questions came out of your answers (t100–t103). Once those are answered, I'll draft the stories.

**Hand-backs (t72, t73, t84, t87)**
- **t88 (call):** For t72, a trigger on `subscriptions` stores every write as an event in the same transaction, with the writer taken from its database role, because the session's pick, owner deferred: invoicing and the dashboard notice nothing.
- **t89 (call):** That trigger stays only until invoicing and the dashboard write through the API, because grow-dont-break#grow-then-prune-internal.

  While the trigger stands, it breaks design-for-replay#state-only-from-projectors. Practicality-beats-purity#self-approved-deviation requires one reviewer to agree besides the two of us, so the design records it as an exception awaiting that sign-off.
- **t90 (call):** For t73, the unhappy test for direct writes is invoicing deleting a subscription row, with the history keeping the whole row and "invoicing" as the deleter, because the session's pick, owner deferred: a lost row ranks first.
- **t91 (call):** For t84, the capability is named `erasure`, because the session's pick, owner deferred: it names the legal act.
- **t92 (call):** For t87, the migration gets no flag, because flag-your-changes#decide-what-needs-flag: it only adds events.
- **t93 (call):** The migration stores one SubscriptionMigrated event per subscription, and the store refuses a second one, so a re-run skips the ones already done, because design-for-replay, Terms, "Unique values".
- **t94 (call):** The migration works in batches of 1,000 rows, each batch locked while its events are stored, because the session's pick, owner deferred: a writer waits one batch at most; not one write: it would block invoicing for minutes.

  This departs from design-for-replay's section "Many records at once" (no id), which stores one import in a single write. It also needs that reviewer's agreement.
- **t95 (call):** The migration's result is checked by a query that finds no subscription without a baseline, and no baseline that differs from its row, because t87 says "checked against the old rows".

**From your other answers**
- **t96 (call):** Invoicing and the dashboard move their reads to the API as well. Their database grants are revoked once both have moved, because boundary-communication#remove-back-doors.
- **t97 (call):** In one write, erasure stores a tombstone naming the customer's events, plus an event that re-records each charge under a new anonymous id, because design-for-replay#events-unedited-tombstone-removal.
- **t98 (call):** Each re-recorded charge keeps its amount, processor time, plan and processor charge id. The name, email, card reference and customer id are dropped, because t80 says "The name, email and card reference go; amounts and dates stay under an anonymous id".
- **t99 (call):** The design states that no double charge is fixed by hand while the processor remembers the key (24 hours). Only a run restarted after that window is put right by hand, because of t74.

**Questions**
- **t100.** Which writes do invoicing and the dashboard make on the table today, and what rules should billing's API hold them to? I'd pick the four fields you named (plan, price, status, next charge date), accepted with exactly the checks the table enforces today. That way nothing they do now is refused when they move over.
- **t101.** If `charge_run_keyed_charges` is turned off, charges go out through today's path and no charge events are recorded, so the month's revenue misses them.
  - (a) Store "charge recording paused" and "charge recording resumed" markers, and the month read says which days it can't account for. This mirrors t86.
  - (b) The old path also records charge events. Then turning the flag off no longer means running today's code.

  I'd pick (a).
- **t102.** On erasure, does the subscription id go too, so kept charges carry only the anonymous id? I'd pick yes, because invoicing can link the subscription id back to the customer.
- **t103.** How does billing's API know who is calling, so it can record "who made it"?
  - (a) Each calling service has its own credential and passes along the support agent or customer acting.
  - (b) There is no caller identity today, and this feature adds one.

  I'd pick (a).

## Turn 4 (owner)

t100: Yes. Today they update plan, price, status and next charge date, and invoicing sometimes deletes rows. Hold them to exactly the checks the table enforces today, so nothing they do now gets refused.

t101: (a). Store the paused and resumed markers, and have the month read say which days it can't account for.

t102: Yes, the subscription id goes too. Kept charges carry only the anonymous id.

t103: Your call. Tell me what you pick and why; (a) for the reason you gave is fine with me.

## Turn 5 (session)

Here's your hand-back (t103) settled, followed by the last calls the drafts rest on.

Your answers to t86, t101 and t80 add new things for actors to see: an as-of state, the periods a month can't account for, a "recording paused" entry, and an "erased" entry. Before I draft the story that delivers each one, I need to ask what the actor does with it next. Those questions are t118–t121, and the file name is t122. After that I write the file.

**t103, settled**
- **t104 (call):** Billing's API records the calling service from its credential, plus the agent or customer the caller says is acting, because the session's pick, owner deferred: each caller has its own credential.

**Calls from t100–t102 and the earlier answers**
- **t105 (call):** Once invoicing and the dashboard write through the API, billing stores each of its own changes as an event first, and its projector writes the row, because design-for-replay#state-only-from-projectors.
- **t106 (call):** That change ships with no flag, as a structural change, because guidance/index.md, flag-your-changes (skip: purely structural changes).
- **t107 (call):** Each change to `charge_run_keyed_charges` stores a marker carrying the new share, and the month read lists the periods when fewer than all charges were recorded, because of t101 and t62.
- **t108 (call):** Each change to `subscription_history_recording` stores a marker carrying the new share, and history reads show where recording was paused or partial, because of t86 and t62.
- **t109 (call):** The billing API's write endpoints accept exactly the values the table accepts today, including deletes, because t100 says "Hold them to exactly the checks the table enforces today".
- **t110 (call):** The as-of read takes an instant with its offset, not a date, because the session's pick: no zone to choose.
- **t111 (call):** History is read at `GET /subscriptions/{id}/history`, because the session's pick: the capability's noun.
- **t112 (call):** The as-of state is read at `GET /subscriptions/{id}/as-of/{instant}`, because the session's pick: the capability's noun.
- **t113 (call):** A month's revenue is read at `GET /revenue/{yyyy-mm}`, because the session's pick: the capability's noun.
- **t114 (call):** Every error is JSON with an `error` identity and a `message`, because the session's pick: one shape everywhere.
- **t115 (call):** The black-box tests run Postgres in Testcontainers, because the session's pick: real Postgres per run.
- **t116 (call):** The processor stub is WireMock, because the session's pick: records calls, fixed responses.
- **t117 (call):** Epic B's slice 1 is cut by layer into 1a, recording charges behind `charge_run_keyed_charges`, and 1b, the month read, because thin-vertical-slice#one-slice-not-split.

  The size reason for that cut: about 550 changed lines uncut, against about 250 for code that handles money.

**Questions**
- **t118.** Finance gets a subscription's state as of an instant. What does finance do with it next? My guess: they check the plan and price a charge should have had against the charge line.
- **t119.** Finance gets each period a month can't account for. What does finance do with it next? My guess: they pull the processor's settlements for those days and reconcile them by hand.
- **t120.** Support sees a "recording paused" entry in a history. What does support do with it next? My guess: they tell the customer the record for those days is incomplete, and check invoicing's invoices for the period.
- **t121.** Support sees "erased on <date>" for a subscription. What does support do with it next? My guess: they tell the customer that billing holds nothing more about them.
- **t122.** What should the stories file be called? I'd pick `subscription-history-stories.md` in the working directory.

## Turn 5 (owner)

t118: Yes. Finance compares the plan and price the subscription had at that instant against the charge line, and raises a correction if they differ.

t119: Yes. Finance pulls the processor's settlements for those periods and reconciles them by hand before closing the month, which closes in Stockholm time.

t120: Yes. Support tells the customer the record for those days is incomplete, then checks invoicing's invoices for that period to fill the gap.

t121: Mostly. Support tells the customer that billing no longer holds their name, email or card reference. Amounts and dates are kept for the books under an anonymous id, and support says so if asked.

t122: Put all of it in one markdown file. The name is your call; tell me what you pick and why.

## Turn 6 (session)

I've written the design and stories to `subscription-history-stories.md` in the working directory. Each design line names who decided it: your answer by thread number, the rule step cited, or my pick when you handed a question back.

Two calls I made while writing:
- **t123 (call):** The file is `subscription-history-stories.md` in the working directory, because the session's pick, owner deferred: it names both the history and the stories.
- **t124 (call):** The one-off migration runs only once history recording covers every subscription, because the session's pick: then no change after a subscription's starting snapshot goes unrecorded.

**What's in the file**
- **Two epics.** Support settles billing disputes from the history (A). Finance reconciles a past month against the processor's settlements (B). Each has its verification and the happy and unhappy black-box tests that define done.
- **The architecture**, grouped by question.
- **16 stories.** Epic A runs from A1 (the walking skeleton) to A8, where A6 only restructures code. Epic B runs from B1a and B1b to B7.
- **A dependency table** showing which stories can run in parallel.

**Things to look at before you approve**
- **One change to an approved draft (t29).** The support happy path had 2019 dates. A change made through the API carries the real time of the request, so the black-box test now checks the change's time instead of a fixed date. The dated cases moved to unit-level scenarios (B6).
- **Three exceptions to the guidance, written up in the design:**
  - The table trigger that keeps invoicing and the dashboard working until they move.
  - The migration writing in batches of 1,000 rather than one write.
  - The one-off script skipping its tests, which you accepted in t87.

  The guidance asks that one reviewer besides you agree to the first two. They're marked "awaiting a reviewer".
- **New assumptions.** AS5: billing already receives erasure requests over HTTP and removes the name, email and card reference. AS6: statuses `active` and `cancelled` exist; the scenarios use them as example values. B7 depends on AS5, so it changes if that's wrong.
- **Ordering.** A7 can only land after both other teams have moved to billing's API. That's the few weeks you mentioned.

The skill asks me to run a workflow:feedback check over the session before showing stories. That check isn't available here, so it wasn't run and there's no counts line.

**t125.** Do you approve these stories as written, or which story or design line should change?

## Turn 6 (owner)

t125: Approved as written. DONE

## Turn 7 (session)

Thanks, the stories are approved as written in `subscription-history-stories.md`.

Two things are still open from the file:
- **Reviewer sign-off.** Two exceptions to the guidance need one reviewer's agreement besides yours, and they're marked "awaiting a reviewer" in the design. One is the table trigger that keeps invoicing and the dashboard working until they move. The other is the migration writing in batches of 1,000 rather than one write.
- **Ordering.** A7, which closes the table to direct reads and writes, can only land after both other teams have moved to billing's API.

## Turn 7 (owner)

DONE

