# Session P01

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm starting with phase 1, the Goal. I tried to read the service's code first, but the working directory has no source I can reach, so I can't settle any facts from it yet.

Your eight wants have more than one reason behind them. Wants 1 and 2 are two different people wanting two different things: support wants to see what happened, and finance wants to rebuild revenue. The goal sentence keeps one reason, and the other becomes a second feature in the same file. Wants 3 to 8 read as checks on the capability: migration, compatibility, the plan rename, erasure, charge correctness and rollback. They will go into acceptance and the architecture phase, not into the sentence.

**t1.** Which reason is the goal? The options I see:
- (a) "As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription."
- (b) "As a finance analyst, I need every change to a subscription kept, so that I can rebuild the revenue for any past month."

I would pick (b). Revenue rebuilt from kept history makes the stronger demands: the history must be complete, priced correctly, and still usable after an erasure. Support's view then reads the same history. Which do you keep, and is the role right?

**t2.** Here are out-of-scope lines that don't settle anything the architecture phase will ask. Please strike, keep or rewrite each:
- Choosing the new plan names, or when the rename happens.
- Changing prices, plans or billing rules.
- New screens in the support dashboard or new finance reports, beyond what is needed to read the history.
- Changing which card processor is used.

**t3.** Exit test: in one sentence, what is true after this ships that is not true today?

**t4.** Where is the billing service's code? I'd like to read the subscriptions schema, the charge path and the processor client before the architecture phase. I also want to see how invoicing and the support dashboard write to the table, if their code can be reached.

## Turn 1 (owner)

**t1:** Keep (b); the role is right. Support's view is the second feature, reading the same history.

**t2:**
- **Plan names / rename timing:** rewrite to "When the rename happens." The names are already set: Basic becomes Starter, Pro becomes Team, prices unchanged.
- **Changing prices, plans or billing rules:** keep.
- **New screens or reports:** keep.
- **Changing the card processor:** keep.

**t3:** Finance can rebuild any past month's revenue from the kept history, even for erased customers, while charges stay correct and never go out twice.

**t4:** The code isn't available to this session, so work from the prompt and my answers. Invoicing and the support dashboard belong to two other teams, and they will change their code if given a few weeks.

## Turn 2 (session)

The goal is set from t1 and t3:

> As a finance analyst, I need every change to a subscription kept, so that I can rebuild the revenue for any past month.

The support view of the same history becomes the second feature in the file. The out-of-scope lines are now: when the rename happens (Basic becomes Starter and Pro becomes Team, with prices unchanged); changing prices, plans or billing rules; new screens or reports beyond reading the history; changing the card processor.

The next step is verification: how we'll know the feature works, before deciding how to build it. These calls follow from your prompt or from the project's rules. Correct any of them by its number:

- t5 (call): The tests that drive the entry point are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t6 (call): Black-box tests run the billing service and its Postgres for real and stub the card processor, because testing__black-box-integration#real-inside-stub-outside.
- t7 (call): The card processor gets consumer-side contract tests covering only the calls billing makes, because testing__contract#identify-what-you-use.
- t8 (call): Invoicing and the support dashboard each get a provider-side contract that runs in billing's test suite, because testing__contract#collect-consumer-contracts.
- t9 (call): There is no shared compliance suite, because guidance/index.md, compliance-test-suites; not needed: only one processor and no stateful fake.
- t10 (call): Unit tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t11 (call): Unit tests run on JUnit 5, because the session's pick: the standard runner for Spring Kotlin.
- t12 (call): Black-box tests start Postgres with Testcontainers, because the session's pick: real Postgres, one per run.
- t13 (call): The card processor is stubbed with WireMock at its HTTP boundary, because the session's pick: records calls and replies over HTTP.
- t14 (call): The revenue calculation is proven in unit tests on literal history, because testing#push-tests-down.

I need these answered before I can draft the happy path for you to approve:

**t15.** Where does finance rebuild a month?
- (a) An HTTP endpoint on billing, such as `GET /revenue/2026-03`, returning one line per charge plus a total.
- (b) A read-only database view that finance queries with SQL.
- (c) A job that writes one file per month.

I'd pick (a). Billing then stays the only reader of its own history, which phase 3 will want.

**t16.** What counts as a month's revenue?
- (a) Charges the card processor accepted in that month, minus refunds made in that month.
- (b) Charged amounts spread over the service period each charge covers (recognised revenue).

I'd pick (a). Please also say whether billing issues refunds today.

**t17.** Today there is no history, so months before this ships have nothing to rebuild from. Which do you want?
- (a) Rebuilding starts with the month of the migration, and an earlier month is answered "no history".
- (b) Past charges are also brought in from the card processor's records, so earlier months can be rebuilt too.

I'd pick (a). Option (b) makes the migration much bigger.

**t18.** What does the finance analyst do with the month's total next? My guess is that they compare it with the books for that month.

**t19.** What does the finance analyst do with each revenue line next? My guess is that they match it to the card processor's records by the processor's charge id, so each line carries that id.

**t20.** How do charges start today? My guess is a scheduled job inside billing that charges each active subscription whose next charge date has arrived, then moves that date on. Is that right, and if not, what triggers a charge?

**t21.** How are subscriptions changed today, apart from the direct table writes by invoicing and the dashboard? My guess is billing's own HTTP API, for example to change plan or cancel.

**t22.** Which failure should be the unhappy path at the revenue boundary? The top two candidates are close, because both are about lost or exposed data:
- (A) Exposure: an erased customer's identity can still be read in a month's rebuilt revenue.
- (B) Data lost: an erased customer's charges drop out of the month, so revenue is understated.

I'd pick one scenario that observes both. An erased customer's charge stays in the month with its amount, and the line no longer carries anything that identifies them. Which do you want?

## Turn 2 (owner)

t5–t14: no corrections.

t15: (a), an HTTP endpoint on billing. Months are calendar months in Stockholm time, because finance closes each month in Stockholm time.

t16: (a), charges accepted in the month minus refunds made in the month. Yes, billing issues refunds today. Support triggers them through billing, and billing sends them to the card processor.

t17: (a). Rebuilding starts with the migration month, and earlier months are answered "no history".

t18: Yes. They compare the total with the books for that month at month-end close.

t19: Yes. They match each line to the processor's records by the processor's charge id.

t20: Yes. A nightly job inside billing charges each active subscription whose next charge date has arrived, then moves that date on. A charge must never go out twice.

t21: Yes. Billing's own HTTP API handles plan changes, cancellations and similar changes.

t22: Use one scenario that observes both. The erased customer's charge stays in the month with its amount and date, under an anonymous id. Their name, email and card reference no longer appear on the line.

## Turn 3 (session)

Your answers are in. Revenue is per Stockholm calendar month (t15). It counts charges accepted in the month minus refunds made in the month (t16). Rebuilding starts from the migration month (t17). Each line carries the processor's charge id (t19). The nightly charge run must never charge twice (t20).

These calls cover how the tests get their times:

- t23 (call): A charge counts in the month the card processor accepted it, by the acceptance time in the processor's reply, because t16; not billing's send time: acceptance is the processor's.
- t24 (call): A month is a calendar month in Europe/Stockholm, because t15.
- t25 (call): Which month a time falls in is unit-tested with the times passed in as data, because time-in-tests#how-tests-get-times.
- t26 (call): Black-box charges take their acceptance time from the stubbed processor reply, dated mid-month in 2041, because time-in-tests#fixed-times-far-from-boundaries; not long-past dates: those fall before history starts.
- t27 (call): The nightly charge run takes the date it runs as of as input, because time-in-tests#controlled-clock-as-collaborator.
- t28 (call): Black-box tests start a charge run through the same entry the nightly job uses, because testing__black-box-integration#enter-through-public-interface.

The happy path below is the draft for t29:

```gherkin
Scenario: finance rebuilds a month from its charges and refunds
  Given subscription S
  And charge "ch_1" of 120.00 on S, accepted by the card processor at 2041-03-14 10:00 Stockholm time
  And refund "re_1" of 20.00 against "ch_1", accepted at 2041-03-20 10:00 Stockholm time
  When the finance analyst asks billing for the revenue of 2041-03
  Then the response has a line for "ch_1" of 120.00 at 2041-03-14 10:00
  And the response has a line for "re_1" of -20.00 at 2041-03-20 10:00
  And the response's total is 100.00
```

**t29.** Do you approve this happy path? In particular, should a refund show as its own negative line carrying the processor's refund id?

**t30.** How does an erasure request reach billing today? I need this before I can draft the unhappy path from t22.
- (a) Through an HTTP endpoint on billing that a privacy process calls.
- (b) As a message from a central privacy service.
- (c) Support carries it out by hand.

I'd pick (a). If no path exists today, say so, because one of the stories then has to build it.

**t31.** When a past month is rebuilt after the rename, which plan name does a line show for a customer who was charged on Pro?
- (a) The name the plan had when the charge was made: "Pro".
- (b) Today's name: "Team".
- (c) Both: the plan's stable id plus the name it had at the time.

I'd pick (c). The history then never depends on a name, and the line still reads as it did at the time.

## Turn 3 (owner)

t29: Approved. Yes, a refund shows as its own negative line carrying the processor's refund id, counted in the month the processor accepted the refund.

t30: (c) today. Support carries erasures out by hand, and billing has no endpoint or message for it, so one of the stories has to build that path.

t31: (c). Each line shows the plan's stable id plus the name it had when the charge was made, so a Pro charge reads "Pro". Prices did not change with the rename.

## Turn 4 (session)

Phase 2 is done: the happy path is approved (t29) and the test harnesses are named (t10–t13). Next is the architecture phase. Below are the calls the rules or your answers settle; correct any of them by its number. The questions after them are the ones I need answered before I draft any story.

**Capabilities and names**
- t32 (call): Subscriptions is a capability that keeps every change to a subscription and its current state, because domain-first-packaging#identify-domains.
- t33 (call): Plans is a capability that holds each plan's stable id and its names over time, because domain-first-packaging#identify-domains.
- t34 (call): Taking charges and refunds through the card processor is a capability, named in t96, because domain-first-packaging#identify-domains.
- t35 (call): Revenue is a capability that builds a month's revenue from the kept changes, because domain-first-packaging#identify-domains.
- t36 (call): Erasing a customer is a capability, named in t97, because domain-first-packaging#identify-domains.
- t37 (call): The subscriptions package is `subscription`, because "Today each customer's subscription is one row".
- t38 (call): The plans package is `plan`, because "Plans are being renamed".
- t39 (call): The revenue package is `revenue`, because "Finance can rebuild the revenue for any past month".
- t40 (call): `subscription.Change` is one kept change, because domain-first-packaging#exports-extend-package-name.
- t41 (call): `revenue.Line` is one line of a month's revenue, because domain-first-packaging#exports-extend-package-name.
- t42 (call): `plan.Id` is a plan's stable id, because domain-first-packaging#exports-extend-package-name.
- t43 (call): Each capability is a top-level package under billing's source root, because structure-is-intent#tree-shows-boundaries.
- t44 (call): Revenue reads stored changes through a small event-contract package and never imports another capability, because domain-first-packaging#no-sibling-domain-imports.
- t45 (call): New Kotlin declarations are `internal` unless something outside their package uses them, because intentionally-public#default-unexported.

**Logic kept apart from outside calls**
- t46 (call): Deciding which changes a request produces is a pure function of the request and the current state, because compute-or-coordinate#logic-apart-from-collaborators.
- t47 (call): Applying a change to the current state is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t48 (call): Building a month's revenue lines is a pure function of the stored changes, the month and the zone, because compute-or-coordinate#logic-apart-from-collaborators.
- t49 (call): Picking the subscriptions due on a charge run is a pure function of the current state and the as-of date, because compute-or-coordinate#logic-apart-from-collaborators.
- t50 (call): Handlers, the projector, the charge run and the processor client are coordinators that receive their collaborators already built, because testing__unit#collaborators-received-set-up.

**Shared data**
- t51 (call): Every change to a subscription is stored as an event and never edited, because design-for-replay#state-as-only-record.
- t52 (call): Only billing's projector writes the subscriptions table, because design-for-replay#state-only-from-projectors.
- t53 (call): Billing is the single owner of subscription data, because t52.
- t54 (call): Invoicing's and the dashboard's direct reads and writes of the table are removed and replaced by billing's HTTP API, because boundary-communication#remove-back-doors.
- t55 (call): The subscriptions table keeps its current columns, kept up to date by the projector, until both readers have moved to the API, because grow-dont-break#add-new-alongside-old.
- t56 (call): The plan's stable id is added as a new column beside the existing plan column, not in place of it, because grow-dont-break#add-new-alongside-old.

**What happens when a run stops part way**
- t57 (call): A change request is answered only after its event is stored, because design-for-replay#act-only-after-stored.
- t58 (call): The charge run stores a "charge due" event before calling the processor, because design-for-replay#act-only-after-stored.
- t59 (call): The processor's answer is stored as "charge accepted" or "charge declined" before the next charge date moves on, because design-for-replay#act-only-after-stored.
- t60 (call): A charge is due at most once per subscription and charge date, and the store refuses a second one, because t20.
- t61 (call): A refund is stored as "refund requested" before the processor is called, and its answer is stored as "refund accepted", because design-for-replay#act-only-after-stored.
- t62 (call): Erasure removes personal data only through a tombstone event that names what it removed and why, because design-for-replay#events-unedited-tombstone-removal.

**Clock and zone**
- t63 (call): Revenue months are computed in Europe/Stockholm, with the zone passed in as an input, because t15.
- t64 (call): Every instant is converted to UTC where it enters billing, because utc-computation#convert-to-utc-on-entry.

**Shipping, flags and signals**
- t65 (call): Each story ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t66 (call): No story mixes structural and behavioural change, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t67 (call): The revenue endpoint ships without a flag, because flag-your-changes#decide-what-needs-flag.
- t68 (call): The erasure endpoint ships without a flag, because flag-your-changes#decide-what-needs-flag.
- t69 (call): Storing subscription changes as events sits behind its own rollout flag, `subscription_changes_as_events`, because flag-your-changes#decide-what-needs-flag.
- t70 (call): Running charges through stored events sits behind its own rollout flag, `charges_as_events`, because flag-your-changes#decide-what-needs-flag.
- t71 (call): Each flag widens from test subscriptions, to a share of subscriptions, to all of them, because flag-your-changes#activate-progressively.
- t72 (call): Each flag is removed in its own change once fully on, with its removal date written beside it in code, because flag-your-changes#remove-rollout-flags.
- t73 (call): The projector's lag, meaning the newest stored event compared with its checkpoint, is measured and alerted on, because dont-fly-blind#no-failure-signals.
- t74 (call): Each charge run alerts on any due charge that has no stored outcome, because dont-fly-blind#no-failure-signals.
- t75 (call): A daily check compares the table with the state rebuilt from events and alerts on any difference, because dont-fly-blind#no-failure-signals.
- t76 (call): A daily check alerts on any subscription with two accepted charges for one charge date, because dont-fly-blind#no-failure-signals.
- t77 (call): The design's reasoning is kept once, in this file's design section, because say-it-once#feature-reasoning-in-design-doc.
- t78 (call): The event store, projector and checkpoint are written for billing alone, with no general-purpose event bus, because earned-abstraction#keep-duplication-under-three.
- t79 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero; not one for the event table: Postgres already runs.
- t80 (call): The import is a Kotlin command in billing's repository, because the session's pick: reuses billing's event types.
- t81 (call): The import stores no events at all if any row fails its checks, because tenets/design-for-replay.md, Many records at once.

**Questions**

**t82.** How do invoicing and the dashboard keep their writes working through the change?
- (a) A database trigger captures their direct writes, and billing turns each one into a stored change.
- (c) Billing first adds write endpoints for what they do today. Both teams move to them during their few weeks. `subscription_changes_as_events` is turned on only after both have moved.

I'd pick (c). Option (a) builds machinery that only lives until they move.

**t83.** Which updates do invoicing and the dashboard make directly today? My guess is that invoicing sets the status and the dashboard changes the plan, the status and the next charge date.

**t84.** Does the plan column hold a name ("Basic") or an id today?

**t85.** Where do a customer's name, email and card reference live today?
- (a) In a billing table.
- (b) In another service.
- (c) Somewhere else; please say where.

**t86.** A customer who asks to be erased still has an active subscription. What happens?
- (a) The subscription is cancelled, then the customer is erased.
- (b) The erasure is refused until the subscription has been cancelled.

I'd pick (a).

**t87.** After erasure, does a revenue line keep the processor's charge id? I'd keep it, because finance matches lines to the processor by it (t19).

**t88.** Who calls the new erasure endpoint, and how does billing authorise callers of the erasure and revenue endpoints today? My guess: support calls erasure and finance calls revenue, each using a role that billing's existing authentication checks.

**t89.** Does the card processor accept an idempotency key on charges and refunds? If it does, the key will be the "charge due" event's id plus the reaction's name. If it doesn't, the design needs another guard against charging twice.

**t90.** Does billing learn any charge outcome later than the reply to the charge call, for example through a webhook or a chargeback? My guess is no.

**t91.** What happens today when a charge fails? My guess:
- A timeout or a 5xx from the processor is transient and is retried with the same key.
- A decline is permanent: it is recorded and the subscription is marked past due.

Please correct the guess, including what retries happen and how many.

**t92.** The processor's acceptance time may arrive with its own offset. Should entries keep that offset beside the UTC instant (utc-computation#keep-offset-people-read)? I'd pick no: keep only the UTC instant, since finance reads months in Stockholm time.

**t93.** When you stop the change (want 8), what does billing do while `subscription_changes_as_events` is off?
- (a) It writes the table in place, as today, and also stores each change as an event in the same transaction. History has no gap and turning the flag back on needs no catch-up. This breaks design-for-replay#state-only-from-projectors while the flag is off, and the design records that as an exception.
- (b) It writes the table in place with no events. Changes made while stopped are lost from history, and any month that includes a stop cannot be fully rebuilt.

I'd pick (a).

**t94.** Does billing have a feature-flag system today? If not, I'd keep the flags in billing's Postgres and read them once per run or request.

**t95.** The import is wanted quickly. Which usual rules may it skip? My pick: it skips the black-box test and the unit tests. Instead it is checked by one run against a copy of production that compares every row with its imported state. It still stores events and still rejects the whole import if any row fails (t81).

**t96.** Name the package that takes charges and refunds through the card processor (domain-first-packaging#name-for-domain):
- `payment`: stresses money moving; misleads by suggesting money comes in from any source.
- `charging`: stresses billing taking money; misleads because refunds are not charges.
- `collection`: stresses collecting what is owed; misleads by suggesting debt collection.
- `settlement`: stresses what the processor settles; misleads because settlement is the processor's own payout step.

I'd recommend `payment`. It covers both directions, and it names what the package does rather than who the processor is.

**t97.** Name the package that erases a customer:
- `erasure`: matches the legal term and the request; narrow, but that is the job.
- `privacy`: stresses the law behind it; misleads by suggesting consent or access requests.
- `anonymisation`: stresses what happens to the history; misleads because personal data is deleted, not only masked.
- `forgetting`: stresses the right to be forgotten; it reads oddly as a noun.

I'd recommend `erasure`.

**t98.** The import runs part way through a month, so the migration month will be missing the charges made before the import. Which do you want?
- (a) The import runs on the 1st of a month, before that night's charge run.
- (b) The first month answered is the first full month after the import, and the migration month is answered "no history".

I'd pick (a).

**t99.** Support's view of the history is the second feature. Should its stories go in this file, or in a later session? I'd pick a later session, so this file stays on finance's goal.

## Turn 4 (owner)

No corrections to t32–t81.

t82: Both teams will change their code if given a few weeks, so (c) fits that. The mechanism is your call; tell me what you pick and why.
t83: Your guess is right. Invoicing sets the status. The dashboard changes the plan, the status and the next charge date.
t84: It holds the name, for example "Basic".
t85: (a), in a billing customers table.
t86: (a). Cancel the subscription, then erase the customer.
t87: Yes, keep the charge id. Only the name, email and card reference must go.
t88: Your guess is right. Support calls erasure and finance calls revenue, each with a role that billing's existing authentication checks.
t89: Yes, the processor accepts an idempotency key on both charges and refunds.
t90: No. There are no webhooks today, and chargebacks are handled manually outside billing.
t91: Mostly right. Transient failures are retried up to 3 times within the same run, with the same key. A decline is recorded, the subscription goes past due, and it is not retried automatically.
t92: Your call; tell me what you pick and why.
t93: (a). Stopping must not cost us history or charges.
t94: No, billing has no flag system today. Where the flags live is your call; tell me what you pick and why.
t95: Agreed. The import may skip the usual tests, as long as its result is checked against every old row.
t96: Your call; tell me what you pick and why.
t97: Your call; tell me what you pick and why.
t98: (a). Run the import on the 1st, before that night's charge run.
t99: Put them in this file. Support seeing the history is want 1, and I want everything in the one markdown file.

## Turn 5 (session)

Your answers settle most of the design. I've made the five decisions you handed back (t82, t92, t94, t96, t97) below, each with its reason. The answers also settle how the feature is cut into slices. A few new questions came up, mostly about support's history view, which now goes in this file (t99).

**Your hand-backs**
- t82 (call): Invoicing and the dashboard move their writes to new billing endpoints, and `subscription_changes_as_events` turns on only after both have moved, because the session's pick, owner deferred: both teams can move within weeks, so no trigger machinery is needed.
- t92 (call): Entries keep the processor's acceptance time as a UTC instant only, with no offset, because the session's pick, owner deferred: finance reads months in Stockholm time, never on the processor's clock.
- t94 (call): Flags live in a billing Postgres table and are read once per request or per charge run, because the session's pick, owner deferred: no new infrastructure, and a run never switches part way.
- t96 (call): The charges and refunds package is `payment`, because the session's pick, owner deferred: it covers both directions of money, per domain-first-packaging#name-for-domain.
- t97 (call): The erasure package is `erasure`, because the session's pick, owner deferred: it is the legal term for the job, per domain-first-packaging#name-for-domain.

**Calls that follow from your answers**
- t100 (call): Billing stores no events until the import has run, because t17.
- t101 (call): The existing plan column keeps the old name ("Basic"), and the stable id and the current name are new columns beside it, because grow-dont-break#add-new-alongside-old.
- t102 (call): Subscription events carry a random customer key, and only the customers table links that key to a name, email and card reference, because t85.
- t103 (call): Erasure first stores the cancellation, then deletes the customer's row from the customers table, and stores a tombstone naming the fields it removed, because t86.
- t104 (call): After erasure, a revenue line shows the customer key as its anonymous id and keeps its amount, date and charge id, because t87.
- t105 (call): With `subscription_changes_as_events` off, billing writes the table in place and stores the change event in the same transaction, because t93.
- t106 (call): With `charges_as_events` off, the charge run works as it does today and stores each outcome event in the same transaction as its row update, because t93.
- t107 (call): The design records t105 and t106 as your exception to design-for-replay#state-only-from-projectors, with your reason, "Stopping must not cost us history or charges", because practicality-beats-purity#undocumented-deviation.
- t108 (call): The import skips its own tests and is instead checked by a comparison of every old row with its imported state, recorded as a deviation, because practicality-beats-purity#undocumented-deviation.
- t109 (call): A transient processor failure is retried up to 3 times in the same run with the same key, because t91.
- t110 (call): A decline is stored, the subscription goes past due, and the charge is not retried automatically, because t91.
- t111 (call): The processor key is the "charge due" or "refund requested" event's id plus the reaction's name, because design-for-replay#outside-effect-once-per-event.
- t112 (call): The new write endpoints get provider-side contracts that invoicing and the dashboard write, because testing__contract#collect-consumer-contracts.
- t113 (call): The feature is cut into parts, with charges first, because thin-vertical-slice#one-slice-not-split.
- t114 (call): Slice 1 is cut by layer behind its flags into 1a, 1b and 1c, because thin-vertical-slice#one-slice-not-split.

The slices this cut gives:
- 1a, horizontal: changes made through billing's API are stored as events.
- 1b, horizontal: the charge run goes through stored events.
- 1c, vertical: the revenue endpoint, which shows use.
- Then, each vertical: the import, refunds, the write endpoints for invoicing and the dashboard, closing direct writes, the plan rename, erasure, and support's history.

Slice 1 uncut would be about 1,200 changed lines, against about 250 for money code.

**Questions**

**t115.** Which status values exist, and which of them may invoicing set? My guess: `active`, `past_due` and `cancelled`, and invoicing sets `active` and `past_due`.

**t116.** May the dashboard set a next charge date in the past? I'd pick no: such a request is refused, so a past date never triggers a charge that same night.

**t117.** A charge has failed transiently on all 3 tries in a run. What happens next?
- (a) "Charge failed" is stored, and the next night's run tries again with the same key.
- (b) It is treated like a decline: the subscription goes past due.

I'd pick (a), with the alert from t74 raised.

**t118.** How will a rename be carried out? My pick: a billing endpoint, called by an admin role, that stores "plan renamed" with the time the new name takes effect.

**t119.** After erasure, what do invoicing and the dashboard see in the subscription's customer column?
- (a) The anonymous customer key.
- (b) The row is removed from the table.

I'd pick (a), because the subscription stays visible as cancelled.

Support's history view is a second feature, so it needs its own goal:

**t120.** Is this the sentence? "As a support agent, I need every change to a subscription shown in order, so that I can tell a customer what happened to it."

**t121.** Its exit test: in one sentence, what is true for support after it ships that is not true today?

**t122.** For each change support reads, what does the support agent do with it next? My guess is that they explain it to the customer. For that, each change shows what changed, from what value to what value, when, and who made it: billing's API, invoicing, a dashboard user, the charge run or the import.

**t123.** Does billing's part end at a history endpoint, `GET /subscriptions/{id}/changes`, with the dashboard team building the screen? I'd pick yes, because new screens are out of scope (t2).

## Turn 5 (owner)

t115: Yes: `active`, `past_due` and `cancelled`. Invoicing may set `active` and `past_due`, never `cancelled`.

t116: No. A next charge date in the past is refused.

t117: (a). Store "charge failed", raise the t74 alert, and retry the next night with the same key.

t118: Yes. An admin-only billing endpoint stores "plan renamed" with the time the new name takes effect.

t119: (a). They see the anonymous customer key, and the subscription stays visible as cancelled.

t120: Yes, that's the sentence.

t121: Today a support agent cannot see what happened to a subscription. After it ships, they can see every change to it, in order, with who made it and when.

t122: Yes. They explain it to the customer, so each change shows what changed, the old and new values, when, and who made it (API, invoicing, dashboard user, charge run or import).

t123: Yes. Billing's part ends at `GET /subscriptions/{id}/changes`, and the dashboard team builds the screen.

## Turn 6 (session)

Your answers to t115–t123 are in, and support's goal and exit test are set from t120 and t121. These calls cover how support's history is built and tested:

- t124 (call): Each change records who made it: `api`, `invoicing`, `dashboard` with the user, `charge-run` or `import`, because t122.
- t125 (call): Each change shows the old and new value of every field it changed, worked out by a pure function from the state before and after, because compute-or-coordinate#logic-apart-from-collaborators.
- t126 (call): `GET /subscriptions/{id}/changes` reads a history table kept by its own projector, because tenets/design-for-replay.md, Terms.
- t127 (call): The history endpoint ships without a flag, because flag-your-changes#decide-what-needs-flag.
- t128 (call): Support's history is one slice, because thin-vertical-slice#one-slice-not-split.
- t129 (call): Black-box tests of the history check the order of the changes and who made them, and when each happened is unit-tested with the times passed in, because time-in-tests#fixed-times-far-from-boundaries.
- t130 (call): An unknown subscription id returns 404, because t123.

Before I draft the stories I need these four answers:

**t131.** Do you approve this happy path for support?

```gherkin
Scenario: support reads what happened to a subscription, in order
  Given subscription S created through billing's API on plan Basic
  And dashboard user "agent-7" changed S's plan from Basic to Pro
  When the support agent asks billing for S's changes
  Then the first change is "subscription created" by api
  And the second change is plan from Basic to Pro by dashboard user "agent-7"
```

**t132.** Which failure should be support's unhappy path? The failures a support agent could hit, worst first:
- A change is missing from the history (data lost).
- Changes are shown out of order, or with the wrong person (wrong result).

I'd pick: a plan change made while `subscription_changes_as_events` is off still appears in the history. That is the main risk t105 guards against.

**t133.** How does the dashboard tell billing which user made a change? My pick: every dashboard write carries the agent's user id in a header. Billing refuses a dashboard write without it, and the header goes into the dashboard's contract (t112).

**t134.** What should the file be called? I'd pick `subscription-history-stories.md` in the working directory.

## Turn 6 (owner)

t131: Yes, approved. The history should show the plan names that were in use when each change happened. Basic and Pro stay as they were in older changes, even after they are renamed to Starter and Team.

t132: Agreed. A missing change is the worst failure, so use a plan change made while the flag is off still appearing in the history.

t133: That's your call; tell me what you pick and why. Whatever you choose, the dashboard team owns that code and needs a few weeks' notice to change it.

t134: Put the design and all the stories in one markdown file. What to name it is your call; tell me what you pick and why.

## Turn 7 (session)

I've written the design and all ten stories to `subscription-history-stories.md` in the working directory. Each design choice in it names its thread number and source, or says it was your answer. One question about processor errors is still open (t147, below) and needs your answer before the charge story is final. I couldn't load the workflow:feedback skill in this session, so there is no feedback counts line.

**What's in the file**
- **Feature 1 (finance revenue):** the goal sentence, out of scope, verification with the approved pair (t29, t22), the architecture tables, the shared contracts and the slice table.
- **Feature 2 (support history):** its own goal, verification with its pair (t131, t132), and its architecture.
- **Ten stories:**
  - Slices 1a, 1b and 1c: changes through billing's API, the charge run, and the revenue endpoint.
  - The import.
  - Refunds.
  - The write endpoints for invoicing and the dashboard.
  - Refusing direct writes.
  - The plan rename.
  - Erasure.
  - Support's history.
- **Dependencies:** a serial lane through the write path, and a parallel lane for the import and refunds.

**Your hand-backs, decided**
- t133 (call): The dashboard sends the agent's user id in an `X-Dashboard-User` header, and billing refuses a dashboard write without it, because the session's pick, owner deferred: it lands in the endpoints the dashboard moves to anyway (t82).
- t134 (call): The file is `subscription-history-stories.md`, because the session's pick, owner deferred: it names the feature.

**New calls made while drafting** (correct any by its number):
- t135 (call): A scenario that needs a flag on or off writes the flag's row before it acts, because the session's pick: flags are stored state (t94).
- t136 (call): Each revenue line carries its kind, processor id, amount, UTC acceptance time, plan id and name, and customer, because the session's pick: carries what t18 and t19 need.
- t137 (call): Each change carries its time, kind, who made it, the dashboard user, and each field's old and new value, because the session's pick: carries what t122 needs.
- t138 (call): A refusal is 422 with `{"reason": ...}`, and when several errors apply the order is 400, then 403, then 404, then 422, because the session's pick: one shape for all refusals.
- t139 (call): A month before history started returns 404 with the reason "no history before <first month>", because the session's pick: tells finance why nothing is there.
- t140 (call): The store refuses a second change stored at the same subscription version, because the session's pick: one writer wins per subscription.
- t141 (call): A next charge date is "in the past" when it falls before the next nightly run's as-of date, because t116.
- t142 (call): The new endpoints are the paths listed in the file under Shared contracts, because the session's pick: they follow billing's resource paths.
- t143 (call): There is one migration per story, numbered in landing order, because the session's pick: avoids clashes between parallel stories.
- t144 (call): Reading a subscription's history needs the support role, because t120.
- t145 (call): Plan ids are seeded from the distinct plan names in the table, because t31.

**Dependency change:** the plan rename, erasure and support's history no longer wait for the other teams to finish moving. Only "Refuse direct writes to the subscriptions table" waits for them.

**Questions**

**t146.** Do the stories cover what you need? Point at any story by its title if something is missing or wrong.

**t147.** The processor answers a charge or refund with an error that is neither a timeout, a 5xx nor a decline, such as a 400. What should happen?
- (a) Store "charge failed", raise the alert, and don't retry.
- (b) Treat it as transient.

I'd pick (a). Retrying a request the processor rejected as malformed won't succeed. The charge story covers only timeouts, 5xx and declines until you answer.

## Turn 7 (owner)

t146: Yes, the stories cover what I need; nothing missing that I can see.
t147: (a) — store "charge failed", raise the alert, don't retry; a charge must never go out twice.

## Turn 8 (session)

I've applied t147 to `subscription-history-stories.md`. With your t146 approval the design and all ten stories are final, and nothing is left open.

What changed in the file:

- **Architecture:** a new row records your t147 answer. Any processor error other than a timeout, a 5xx or a decline stores "charge failed", raises the alert, and is never retried.
- **Charge story** ("Charge each due subscription once, from stored charges"): two new scenarios. A charge the processor answers with a 400 is sent once and stored as "charge failed" with reason "processor refused the request". The next night's run does not send it again. The constraint now says such errors are permanent.
- **Refund story:** the same rule now covers refunds.

Two follow-on decisions came out of applying t147:

- t148 (call): "Charge failed" records its reason, either "processor unavailable" or "processor refused the request", and only "processor unavailable" is tried again the next night, because t117 and t147 together need the two kinds of failure told apart.
- t149 (call): A refund the processor answers with such an error is stored as "refund declined" and not retried, because t147; not "refund failed": it would be a new change kind with the same outcome.

The charge story now has ten scenarios. That is over the usual size, but they all show one rule: each due charge goes out at most once, with its outcome kept. So I kept it as one story rather than splitting it.

## Turn 8 (owner)

DONE

