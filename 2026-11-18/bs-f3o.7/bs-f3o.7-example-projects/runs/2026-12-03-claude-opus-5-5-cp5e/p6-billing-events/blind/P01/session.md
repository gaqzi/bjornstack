# Session P01

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find any code in the working directory: there's no `build.gradle.kts` and no `README.md`. Before I make any design choice I need to read the billing service, so t3 asks where it is.

Your list has two reasons behind it. Support wants to see what happened to a subscription, and finance wants to rebuild past revenue. Each of those is its own feature, so I'll write them as two epics in the same file. The other six items are checks on the history: migrating the 400,000 subscriptions, invoicing and the dashboard keeping working, the plan rename, erasure, correct charges, and being able to stop the change. They'll go in the acceptance and design, not become features of their own.

**t1.** What's the goal sentence for the support feature? My pick:
> As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription and when.

Is the actor right, and is that the reason support wants it? If the reason is something else, such as settling disputes or checking that the agent's own changes landed, what is it?

**t2.** What's the goal sentence for the finance feature? My draft:
> As a finance analyst, I need the revenue of any past month rebuilt from the subscription history, so that ___.

Why does finance want this? For example: closing the books, answering auditors, or correcting reports after the fact. Please give the one reason that matters most.

**t3.** Where is the billing service's code? I'd also like the invoicing and support dashboard code, or at least the SQL they run against `subscriptions`. I'll read them before asking anything they can answer.

**t4.** Exit test: in one sentence, what will be true after this ships that isn't true today?

Here are some draft out-of-scope lines. None of them decides anything about the design, so you can strike or reword any of them:
- No change to how prices or plans are set. Only the record of them changes.
- No change to when a charge is due. Only how it's recorded and kept.
- No history for tables other than subscriptions.
- No new reports for finance beyond the monthly revenue rebuild.

Whether this changes invoicing, the dashboard or the card processor integration is a design question for later. I'll ask it after the goal is settled.

## Turn 1 (owner)

t1: The actor is right, and so is the reason: telling a customer what happened to their subscription and when, including when they dispute a charge.

t2: "...so that I can close the books for that month and get the same revenue figure whenever it is rebuilt." Finance closes each month in Stockholm time.

t3: There's no code in this session, so work from the description in my first prompt. Invoicing and the support dashboard both read the subscriptions table and sometimes update it directly. Two other teams own those services, and they will change their code if given a few weeks.

t4: Every change to every subscription, including the 400,000 we bring over, is kept and readable. Support can see it and finance can rebuild any past month from it, and no charge goes out wrongly or twice.

Out of scope: keep all four. Reword the first one to: "No change to prices. Plans are only renamed, Basic to Starter and Pro to Team, with prices unchanged."

## Turn 2 (session)

The goal is settled, and phase 3 (architecture) will run because this builds code. This step covers verification only: how we'll know each feature works. The design questions come next.

Your answers give two epics:
- **A.** As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription and when, including when they dispute a charge.
- **B.** As a finance analyst, I need the revenue of any past month rebuilt from the subscription history, so that I can close the books for that month and get the same revenue figure whenever it is rebuilt.

**Calls** (correct any of them by its number):

- t5 (call): The black-box tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t6 (call): The unit tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t7 (call): The unit tests run on JUnit 5, because the session's pick: Spring's default test runner.
- t8 (call): Billing and its own Postgres run for real in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): The card processor is stubbed at its network boundary in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t10 (call): Invoicing and the support dashboard are not started in the black-box tests, and each test makes their calls itself, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): Consumer contract tests cover only the card-processor calls and responses billing uses, run against a stub, because testing__contract#identify-what-you-use.
- t12 (call): Invoicing's and the dashboard's expectations of billing run against billing as contract tests, because testing__contract#run-contracts-against-implementation.
- t13 (call): If one of those contracts fails, the change is blocked, because testing__contract#failing-contract-blocks-change.
- t14 (call): No compliance suite, because guidance/index.md, compliance-test-suites.
- t15 (call): Every rule over events and amounts is proven in unit tests, not through the entry points, because testing#push-tests-down.
- t16 (call): Every decision that depends on a time is unit-tested with the times passed in as data, because time-in-tests#how-tests-get-times.
- t17 (call): The API's unhappy path is a change whose history entry cannot be stored: it is refused and the subscription stays as it was, because testing__black-box-integration#one-happy-one-unhappy.
- t18 (call): The unhappy path for direct writes is a direct write whose history entry cannot be stored: it fails and the row stays as it was, because testing__black-box-integration#one-happy-one-unhappy.
- t19 (call): The charge run's unhappy path is a rerun after a stop between the card processor accepting a charge and billing recording it, because testing__black-box-integration#one-happy-one-unhappy.
- t20 (call): The unhappy path for the finance rebuild is a rebuild after a customer in that month was erased, which must give the same figure, because t2.

**Questions.** Each of these needs your answer.

**t21.** Which entry points does billing have today for changing a subscription? My pick for the tests:
- billing's HTTP API for changes such as a plan change or a cancel;
- a new `GET /subscriptions/{id}/history` for reading history;
- the existing scheduled charge run, triggered by the test.

What actually exists?

**t22.** All amounts below are written without a currency. Are all plans billed monthly, or do some plans use other periods? I need this to know where the next charge date moves after a charge.

**t23.** Do you approve this happy path for the support history read through billing's API? It assumes my pick in t21.
```gherkin
Given subscription S on plan Starter at 99.00, active
When the customer moves S to plan Team at 199.00 through billing's API
Then S's history, read through billing's API, has as its newest entry
  "plan changed" from Starter at 99.00 to Team at 199.00, with its time and source "billing API"
```

**t24.** Do you approve this happy path for direct writes during the transition?
```gherkin
Given subscription S on plan Starter, active
When invoicing sets S's status to cancelled directly in the subscriptions table
Then S's history has as its newest entry "status changed" from active to cancelled, with source "invoicing"
```

**t25.** Do you approve this happy path for the charge run? It assumes my picks in t21 and t22.
```gherkin
Given subscription S on plan Team at 199.00, active, with its next charge date passed
When the charge run runs
Then the card processor has received one charge of 199.00 for S
And S's history has a "charged" entry of 199.00
```

**t26.** Do you approve this happy path for the migration?
```gherkin
Given three subscriptions in the subscriptions table with no history
When the migration runs
Then each has one "brought over" entry holding its row's plan, price, status and next charge date
```

**t27.** Which is the migration's unhappy path? The top two failures:
- **(a)** A row the script can't bring over, such as one whose plan is unknown, is left without history and never reported. This is data lost: that subscription has no history and drops out of finance's rebuild.
- **(b)** A second run brings rows over again. This is a wrong result: double "brought over" entries would double revenue.

I'd pick (a), because data lost ranks above a wrong result. Which do you choose?

**t28.** What's finance's entry point? Options:
- **(a)** `GET /revenue/{year-month}` on billing, returning the month's figure;
- **(b)** a command run as a Kubernetes job that prints the figure.

I'd pick (a): it's the same entry point as the support history read. Which do you choose?

**t29.** What counts as revenue for a month? Options:
- **(a)** the successful charges made that month;
- **(b)** revenue recognised over the period each charge pays for, spread across months.

I'd pick (a): a successful charge is the only fact billing holds about money. Which counts for finance?

**t30.** History starts at the migration, because nothing earlier was kept. What happens to months before it? Options:
- **(a)** Only months from the migration onward can be rebuilt. Earlier months stay with finance's current source.
- **(b)** The migration also seeds past months from another system, such as invoicing's records or the card processor's charge records.

I'd pick (a). Option (b) depends on data that billing doesn't own. Which do you choose?

**t31.** A correction can arrive after a month is closed, such as a charge recorded late. Where does it land? Options:
- **(a)** In the month it is recorded, so a closed month's figure never changes.
- **(b)** In the month it applies to, so a closed month's figure can change.

I'd pick (a), because you want the same figure whenever a month is rebuilt. Which do you choose?

**t32.** Do you approve this happy path for the finance rebuild? It assumes my picks in t28, t29 and t31, with months in Stockholm time as you said in t2.
```gherkin
Given a charge of 99.00 for S1 on 2020-03-10
And a charge of 199.00 for S2 on 2020-03-20
When finance rebuilds the revenue for 2020-03
Then the figure is 298.00
And rebuilding 2020-03 again gives 298.00
```

**t33.** What does the support agent do next with each history entry? My guess: they read it to the customer, and in a dispute they match it against the charge the customer is asking about.

**t34.** What does the finance analyst do next with the month's figure? My guess: they post it to the ledger as that month's closed revenue. Do they also need it broken down per plan or per subscription?

**t35.** The rebuild test needs charges dated in a month that's already over. How does it get them? Options:
- **(a)** Test data dated long before any run date, such as March 2020, stored before the service starts.
- **(b)** A clock the tests control.

I'd pick (a), from time-in-tests#how-tests-get-times. Which do you choose?

## Turn 2 (owner)

t21: Yes, billing's HTTP API handles plan changes and cancels today. The nightly scheduled charge run also exists. The history read is new. Your three entry points match what we have.
t22: All plans are billed monthly. After a charge, the next charge date moves one month on.
t23: Approved.
t24: Approved.
t25: Approved. Also cover that a charge must never go out twice.
t26: Approved. The script runs once and can skip the usual tests, but its result must be checked against the old rows.
t27: (a).
t28: (a).
t29: (a), successful charges made that month.
t30: (a).
t31: (a). A closed month's figure never changes.
t32: Approved.
t33: Yes, that's right.
t34: Yes, they post it to the ledger as that month's closed revenue. They also need it broken down per plan. Per-subscription detail isn't needed.
t35: Your call, tell me what you pick and why.

## Turn 3 (session)

Phase 2 is settled. Your answers to t21 to t34 are recorded as given. This step is the architecture. It begins with the calls that the strategies or your answers already settle; correct any of them by its number. The questions that only you can answer come after. I won't draft any story until all of them are answered.

**Calls: verification**

- t35 (call): The rebuild test uses charges dated March 2020, stored before the service starts, because time-in-tests#how-tests-get-times; not a controlled clock: nothing here unfolds over time.
- t36 (call): "A charge must never go out twice" is the charge run's unhappy path, the rerun from t19, because t25.
- t37 (call): The migration gets no black-box pair and no unit tests, and its check against the old rows proves t26 and t27, because t26.

**Calls: capabilities and structure**

- t38 (call): Billing's capabilities are subscriptions, charges and revenue, because domain-first-packaging#identify-domains.
- t39 (call): The subscription capability is named `subscriptions`, because "each customer's subscription is one row".
- t40 (call): The charging capability is named `charges`, because "Charges go to a card processor".
- t41 (call): The revenue capability is named `revenue`, because "rebuild the revenue for any past month".
- t42 (call): Each capability is a top-level package of billing, because structure-is-intent#tree-shows-boundaries.
- t43 (call): `charges` and `revenue` never import `subscriptions`, and a coordinator hands them stored events, because domain-first-packaging#no-sibling-domain-imports.
- t44 (call): A stored change is exported as `subscriptions.Change`, because domain-first-packaging#exports-extend-package-name.
- t45 (call): A month's figure is exported as `revenue.Month`, because domain-first-packaging#exports-extend-package-name.
- t46 (call): Everything else in each package starts unexported, because intentionally-public#default-unexported.
- t47 (call): Every rule is a pure function, kept apart from the code that touches the database, the processor or the clock, because compute-or-coordinate#logic-apart-from-collaborators.
- t48 (call): Coordinators receive the event store, the card processor client and the clock already set up, because testing__unit#collaborators-received-set-up.

**Calls: data, ordering and time**

- t49 (call): The subscriptions table is data shared by billing, invoicing and the dashboard, because boundary-communication#find-shared-data.
- t50 (call): Changes are stored as events in a new table in billing's Postgres, because tenets/design-for-replay.md, Small systems too.
- t51 (call): The existing subscriptions table stays as current state, and billing writes it only through a projector, because "Invoicing and the support dashboard keep working throughout".
- t52 (call): A change made through the API is stored as an event, then projected, then answered, because design-for-replay#act-only-after-stored.
- t53 (call): The API answers only after the projector has applied the change's event, because tenets/design-for-replay.md, Terms.
- t54 (call): The charge run stores "charge requested" before it calls the card processor, because design-for-replay#act-only-after-stored.
- t55 (call): Each processor outcome is stored as its own event before the next charge date moves, because design-for-replay#act-only-after-stored.
- t56 (call): A charge is only ever retried from its stored "charge requested" event, using that event's id as the idempotency key, because design-for-replay#outside-effect-once-per-event.
- t57 (call): Revenue months are cut in Europe/Stockholm, because t2.
- t58 (call): Every other time is kept and computed in UTC, because utc-computation#utc-unless-one-zone-matters.
- t59 (call): When a charge falls due stays as it is today, because "No change to when a charge is due".
- t60 (call): A charge counts in the Stockholm month in which billing stores its success, because t31.

**Calls: failures and flags**

- t61 (call): A refused change is answered with 422, with the reason as data, because failure-identity#give-failure-identity.
- t62 (call): A change made against a stale version of a subscription is answered with 409, because failure-identity#give-failure-identity.
- t63 (call): The card processor client turns the processor's errors into billing's own failures, because failure-identity#translate-at-entry.
- t64 (call): The history and revenue endpoints ship without a flag, because flag-your-changes#decide-what-needs-flag.
- t65 (call): Billing changing subscriptions through events sits behind its own flag, `subscription_changes_from_events`, because flag-your-changes#decide-what-needs-flag.
- t66 (call): Charging through events sits behind its own flag, `charges_from_events`, because flag-your-changes#decide-what-needs-flag.
- t67 (call): Both flags are rollout flags with their removal date written in code, because flag-your-changes#name-and-classify-flag.
- t68 (call): Each flag goes on for a small share of subscriptions first and widens while the signals hold, because flag-your-changes#activate-progressively.
- t69 (call): Each flag and its dead path are removed in their own change once the flag is fully on, because flag-your-changes#remove-rollout-flags.
- t70 (call): Turning `subscription_changes_from_events` off returns billing to updating the row in place, because "I can stop the change if something goes wrong".
- t71 (call): Each story ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t72 (call): No story mixes structural and behavioural change, because many-more-much-smaller-steps#mixed-structural-behavioral.

**Calls: signals, slicing and records**

- t73 (call): An alert fires when the projector's checkpoint falls behind the newest event, because dont-fly-blind#no-failure-signals.
- t74 (call): An alert fires when one subscription has two successful charges in one month, because dont-fly-blind#no-failure-signals.
- t75 (call): An alert fires when a charge reaction keeps failing, because dont-fly-blind#no-failure-signals.
- t76 (call): A nightly check compares each subscriptions row with its projection from events and alerts on any difference, because dont-fly-blind#no-failure-signals.
- t77 (call): The signals measure lag and mismatches, not counts of events processed, because dont-fly-blind#vanity-metrics.
- t78 (call): The event store is built for billing alone, with no shared bus, because earned-abstraction#keep-duplication-under-three.
- t79 (call): The feature's reasoning lives in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t80 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero; not one for the event table: Postgres already runs.
- t81 (call): Epic B is cut into the month's figure first, then the per-plan breakdown, because thin-vertical-slice#one-slice-not-split.
- t82 (call): Epic A is cut into one vertical slice for each way a subscription changes, because thin-vertical-slice#one-slice-not-split.
- t83 (call): The migration skips the usual tests and is checked against every old row instead, because t26.

**Questions.** Each of these needs your answer.

**t84.** Where does erasure live? Options:
- **(a)** In `subscriptions`, as an erasure event that removes the customer's personal data from their subscription's history.
- **(b)** In a capability of its own.

I'd pick (a). Which do you choose?

**t85.** What should the package that wraps the card processor be called? Candidates:
- `cardpayments`: says it takes money from cards. It could suggest it also handles refunds and disputes.
- `processor`: your own word. It's generic and easy to confuse with an event processor.
- `acquiring`: the banking term for it. Few developers know it.
- `cardcharges`: matches your word "charge". It overlaps with `charges`.

I'd pick `cardpayments` (domain-first-packaging#name-for-domain). Which name?

**t86.** Do invoicing and the dashboard move all their reads and writes to billing's API within those few weeks, with their direct table access removed afterwards? I'd pick yes (boundary-communication#remove-back-doors). The alternative is that they keep reading the table permanently, as a projection we promise to keep.

**t87.** What do invoicing and the dashboard write to the table today, and under what rules? My guess: invoicing writes status, and the dashboard writes plan, price and next charge date. I need this to settle who owns each field (boundary-communication#single-owner).

**t88.** Until they move, their direct writes have to be kept too. My pick is a database trigger that stores an event in the same transaction as each direct write, recording which service made it.

This breaks design-for-replay#state-only-from-projectors: the row changes first, and code other than billing's projector writes it. Following that rule would mean blocking direct writes, which would break invoicing and the dashboard (your item 4). Breaking it buys a complete history from day one. Do you accept this exception until both teams have moved? If you'd rather handle it differently, how?

**t89.** Does a subscriptions row store the plan's name ("Basic") or a plan id?

**t90.** How does the rename land? My pick:
- One "plan renamed" event for the plan, not one per subscription.
- Invoicing or the dashboard may still write "Basic" or "Pro" until they move, and those names are accepted as the renamed plan.

Is that how you want it?

**t91.** Which plan name does a history entry show? Options:
- **(a)** The name the plan had at the time of the change, with today's name beside it when it differs.
- **(b)** Only today's name.

I'd pick (a), because the customer was on "Pro" at the time. Which do you choose?

**t92.** What does the finance analyst do next with each per-plan line? My guess: they post it to that plan's own revenue account in the ledger.

**t93.** If a rename falls inside a month, which name does that month's per-plan line carry? My pick: the plan's name when the month closes, with a closed month keeping its names for good (t31). The alternative is one line per name used during the month. Which do you choose?

**t94.** Facts about the card processor:
- Does it accept an idempotency key? If so, for how long does it remember one?
- Does billing learn a charge's outcome in the reply, or later through a webhook?

**t95.** If the outcome comes by webhook: what marks a webhook as handled? My pick is that billing answers 2xx only after it has stored the outcome event. If it comes in the reply, this question doesn't apply. Which is it?

**t96.** What does the charge run do today when a charge is declined? For example, does it retry the next night, set a status, or move the date?

**t97.** You said never twice. Under practicality-beats-purity, "never" has to name any rare case that's left to be fixed by hand. My pick, assuming the processor keeps keys for a limited time (t94): the run never retries a request older than the key window. It raises an alert, and someone resolves that subscription by hand. With that rule, no double charge can come from billing itself. Do you accept this?

**t98.** What personal data does billing hold about a customer, such as a customer id, a card token, a name or an email? What does erasure do today?

**t99.** What remains after an erasure? My pick:
- The personal data is removed from the events.
- The customer id is replaced with an anonymous id.
- Plans, amounts and dates stay, so finance's closed months don't change.

Is that acceptable under your privacy obligations?

**t100.** In what order should epic A's slices land? My pick:
1. A plan change through the API shows in the history (the walking skeleton).
2. Direct writes are kept.
3. Erasure. This comes early because events containing a customer id reach production from slice 1.
4. Charges are kept and never go out twice.
5. The migration.
6. The rename.

What order do you want?

**t101.** Does this feature change anything on the card processor's side, beyond sending an idempotency key with each charge? I'd pick no. Is that right?

## Turn 3 (owner)

t84: Your call, tell me what you pick and why.

t85: Your call, tell me what you pick and why.

t86: Yes. Both teams move all their reads and writes to billing's API within those few weeks, and their direct table access is removed afterwards.

t87: Your guess is right. Invoicing writes status, for example past due or cancelled after an unpaid invoice. The dashboard writes plan, price and next charge date when support changes a subscription for a customer.

t88: I accept the exception until both teams have moved. How you capture their writes is your call, tell me what you pick and why.

t89: Today the row stores the plan's name, for example "Basic".

t90: Yes. Basic becomes Starter and Pro becomes Team, with prices unchanged. "Basic" and "Pro" written by invoicing or the dashboard are accepted as the renamed plan.

t91: (a).

t92: Yes. Finance posts each per-plan line to that plan's own revenue account in the ledger.

t93: Use the plan's name when the month closes. A closed month keeps its names for good.

t94: It accepts an idempotency key and remembers it for 24 hours. Billing learns the outcome in the reply.

t95: The outcome comes in the reply, so this doesn't apply.

t96: Today a declined charge sets the status to past due and is retried the next night, up to three tries. After that the status becomes unpaid. The next charge date doesn't move until a charge succeeds.

t97: I accept. A request older than the key window is never retried; it raises an alert and someone resolves it by hand.

t98: Billing holds a customer id, name, email and card reference. Today erasure is done by hand: support blanks the name, email and card reference on the row.

t99: Yes, that's acceptable. Name, email and card reference must go. Amounts and dates stay for the books under an anonymous id.

t100: Your call, tell me what you pick and why.

t101: Right, no other change on the processor's side.

## Turn 4 (session)

Here are my picks for the four items you handed back, followed by the calls that follow from your answers. Three questions remain open (t123 to t125), and I won't draft stories until they're answered. All three are about wiring.

**Your handed-back items, settled**

- t84 (call): Erasure lives in `subscriptions`, as an erasure event on the subscription, because the session's pick, owner deferred: erasure acts on one subscription's data.
- t85 (call): The card processor wrapper is `cardpayments`, because the session's pick, owner deferred: it names the job, not the vendor.
- t88 (call): Direct writes are captured by a Postgres trigger on the subscriptions table, which stores an event in the same transaction, because the session's pick, owner deferred: invoicing's and the dashboard's writes keep working unchanged.
- t100 (call): Epic A lands in the order below, because the session's pick, owner deferred: each slice needs the ones before it.

  The order:
  1. Plan change through the API is kept (the walking skeleton).
  2. Cancel is kept.
  3. Writes made straight to the table are kept.
  4. Successful charges are kept, and never go out twice.
  5. Declined charges are kept.
  6. The migration.
  7. Erasure.
  8. The rename.
  9. Invoicing writes status through the API.
  10. Support writes price and next charge date through the API.
  11. Direct table access is removed.

**Calls that follow from your answers**

- t102 (call): Billing owns every subscription field, and invoicing and the dashboard change them only through billing's API, because boundary-communication#single-owner.
- t103 (call): Billing's API gains a write for each field invoicing and the dashboard write directly today, because t87.
- t104 (call): Their direct table access, and the capture trigger with it, are removed once both teams have moved, because t86.
- t105 (call): The trigger captures every write that billing's projector didn't make, which includes billing's own in-place writes while the flag is off, because "Every change to a subscription is kept".
- t106 (call): Events never hold the customer id, name, email or card reference, which live in a personal-data record that erasure deletes, because t99; not editing events: stored events are never edited.
- t107 (call): Erasure stores an erasure event, and its reaction deletes the personal-data record and blanks those fields on the row, because design-for-replay#events-unedited-tombstone-removal.
- t108 (call): Erasure becomes a request to billing's API, replacing the blanking support does by hand today, because t86.
- t109 (call): Each event records a stable plan id with the plan's name at that time, because t91.
- t110 (call): The subscriptions table shows "Starter" and "Team" from the moment of the rename, because t90.
- t111 (call): Both charge paths store "charge succeeded" for every successful charge, because "Finance can rebuild the revenue for any past month".
- t112 (call): Charge recording goes live before the migration runs, because t30.
- t113 (call): The capture trigger goes live before the migration, and the migration skips rows that already have events, because the session's pick: captured events hold the whole row.
- t114 (call): A declined charge keeps today's rule from t96, with each step stored as an event, because t96.
- t115 (call): Each nightly retry of a declined charge is a new "charge requested" with its own idempotency key, because t96.
- t116 (call): A "charge requested" more than 24 hours old with no outcome is never retried; it raises an alert and waits for a person, because t97.
- t117 (call): A month's per-plan line carries the plan's name as it was when the month closed, because t93.
- t118 (call): A rebuild of a month before the migration is refused, with a reason naming the first month that can be rebuilt, because t30.
- t119 (call): Tests of which month a time falls in use times east and west of Stockholm, on each side of midnight, because utc-computation#test-east-and-west.
- t120 (call): Each black-box test creates its own subscriptions, because testing__black-box-integration#scope-data-per-test.
- t121 (call): The history endpoint and the revenue endpoint use the same service authentication as billing's existing API, because t21.
- t122 (call): The migration gets no tests, because the owner wants it "written quickly"; instead, every brought-over entry is compared with its old row, because t26.

**Questions.** Each needs your answer.

**t123.** Do invoicing and the dashboard each connect to Postgres with their own database role today? The trigger needs this to record which service made a direct write, so that the history shows source "invoicing" as approved in t24. Options:
- **(a)** Each already has its own role, and the trigger records the role.
- **(b)** They share a role. Each team then sets `application_name` on its connection, which is a one-line change on their side, and the trigger records that.

Which is it today?

**t124.** Does billing's API already offer a read of one subscription that invoicing and the dashboard can switch their table reads to? If it doesn't, I'll add a story for one, before slice 9.

**t125.** Can finance rebuild a month that isn't over yet? My pick is to refuse until the month has ended in Stockholm, because only closed months are promised never to change. The alternative is to return a provisional figure. Which do you want?

## Turn 4 (owner)

t123: Today they share one role with billing, so (b) applies. Both teams can make the one-line `application_name` change.
t124: No, billing's API has no single-subscription read today. Add the story before slice 9.
t125: Refuse until the month has ended in Stockholm time. No provisional figures.

## Turn 5 (session)

All 125 threads are settled. Here are the last few calls, then the draft stories for your review.

- t126 (call): The capture trigger records the connection's `application_name` as the source of each change, because t123.
- t127 (call): Billing's projector connects as `application_name` "billing-projector", and the trigger skips writes from that connection, because t105.
- t128 (call): A direct write with no `application_name` is recorded with source unknown and raises an alert, because dont-fly-blind#no-failure-signals.
- t129 (call): Name, email and card reference move to a personal-data table keyed by subscription id, which the projector reads to fill the row, because t106.
- t130 (call): The trigger also captures inserts, so a subscription created through any path is kept, because "Every change to a subscription is kept".
- t131 (call): The first month that can be rebuilt is a setting, filled in once charge recording has been live for a whole Stockholm month, because t30.
- t132 (call): The rename is a request to billing's API that stores one "plan renamed" event, because t90.
- t133 (call): Direct access is removed by rotating billing's database credentials so that only billing holds them, because t123.
- t134 (call): A rebuild of a month that hasn't ended in Stockholm is refused, because t125.
- t135 (call): A change whose event can't be stored is answered with 503, because failure-identity#give-failure-identity.

I couldn't run workflow:feedback over the session because it isn't available here, so there's no counts line.

---

## Epic A: Subscription history

**Verification**
- **Entry points:** billing's HTTP API, direct writes to the subscriptions table, the nightly charge run and the migration command.
- **What the tests observe:** `GET /subscriptions/{id}/history`, the subscriptions row and the card processor stub's record of the calls it received.
- **Runs for real:** billing and its Postgres.
- **Stubbed:** the card processor. The stub answers a repeated idempotency key with its first result.
- **Making the event store fail:** a test installs a rule in the test database that rejects events for its own subscription.
- **Old charge requests:** the test stores a "charge requested" event dated hours before the run.
- **Black-box pairs:**
  - API: t23 and t17.
  - Direct writes: t24 and t18.
  - Charge run: t25 and t19.
  - Migration: none; t26 and t27 are proven by the check against the old rows (t37).
- **Unit tests:** event decisions, applying events to state, due charges, decline counting and the age of a charge request, in Kotlin on JUnit 5.

**A1. Keep each plan change so support can read it back** (slice 1, the walking skeleton)
As a support agent, I need each plan change kept, so that I can tell a customer what plan they moved from and when.
Out of scope: cancels, direct writes and charges.
```gherkin
Background:
  Given subscription S on plan Starter at 99.00, active

Scenario: a plan change is kept and read back
  Given subscription_changes_from_events is on for S
  When the customer moves S to plan Team at 199.00 through billing's API
  Then S's history has as its newest entry "plan changed" from Starter at 99.00 to Team at 199.00, source billing-api
  And S's row shows plan Team at 199.00

Scenario: a change whose history cannot be stored is refused
  Given subscription_changes_from_events is on for S
  And the event store refuses S's events
  When the customer moves S to plan Team at 199.00 through billing's API
  Then the response is 503
  And S's row shows plan Starter at 99.00

Scenario: with the flag off, billing changes the row as today
  Given subscription_changes_from_events is off for S
  When the customer moves S to plan Team at 199.00 through billing's API
  Then S's row shows plan Team at 199.00
```
Black-box: the plan change read back; the refused change.
Constraints: Storing an event checks S's last version in the same transaction, so that two changes at the same time can't both apply. The API answers only after the projector has applied the event.

**A2. Keep a cancel** (vertical)
As a support agent, I need each cancel kept, so that I can tell a customer when their subscription was cancelled.
```gherkin
Scenario: a cancel is kept
  Given subscription S, active
  When the customer cancels S through billing's API
  Then S's history has as its newest entry "status changed" from active to cancelled, source billing-api

Scenario: a cancelled subscription cannot be cancelled again
  Given subscription S, cancelled
  When the customer cancels S through billing's API
  Then the response is 422 with reason "already cancelled"
```
Black-box: none. Depends on: A1.

**A3. Keep changes written straight to the subscriptions table** (vertical)
As a support agent, I need changes that other services write straight to the table kept, so that the history has no gaps while they move.
```gherkin
Scenario Outline: a direct write is kept with its source
  Given subscription S on plan Starter at 99.00, active, next charge date 2027-02-01
  When a connection named <app> sets S's <field> to <value> directly
  Then S's history has as its newest entry "<entry>" from <before> to <value>, source <app>
  Examples:
    | app               | field            | value      | entry                   | before     |
    | invoicing         | status           | past_due   | status changed          | active     |
    | support-dashboard | price            | 89.00      | price changed           | 99.00      |
    | support-dashboard | next charge date | 2027-03-01 | next charge date changed | 2027-02-01 |
    | billing           | plan             | Team       | plan changed            | Starter    |

Scenario: a write from an unnamed connection is kept and raises an alert
  Given subscription S, active
  When a connection with no name sets S's status to cancelled directly
  Then S's history has as its newest entry "status changed" from active to cancelled, source unknown
  And an alert names S

Scenario: a subscription inserted straight into the table is kept
  When a connection named billing inserts subscription S on plan Starter at 99.00
  Then S's history has as its first entry "created" on plan Starter at 99.00, source billing

Scenario: personal data written directly never enters the history
  Given subscription S with email "ada@example.com"
  When a connection named support-dashboard sets S's email to "ada.l@example.com" directly
  Then no entry in S's history holds "ada@example.com"
  And no entry in S's history holds "ada.l@example.com"

Scenario: the projector's own writes are not kept twice
  Given subscription_changes_from_events is on for S
  When the customer moves S to plan Team at 199.00 through billing's API
  Then S's history has exactly one "plan changed" entry

Scenario: a direct write whose history cannot be stored fails
  Given subscription S, active
  And the event store refuses S's events
  When a connection named invoicing sets S's status to cancelled directly
  Then the write fails
  And S's row shows status active
```
Black-box: invoicing's direct status write; the refused direct write.
Constraints: The trigger's code records the exception to design-for-replay#state-only-from-projectors, your acceptance in t88, and that the trigger is removed by A12.
Notes: Status values are written here as the row spells them today. The invoicing and dashboard teams each make their one-line `application_name` change (t123).
Depends on: A1.

**A4. Charge a due subscription once and keep the charge** (vertical)
As a support agent, I need each successful charge kept, so that I can match a disputed charge to what happened.
```gherkin
Background:
  Given subscription S on plan Team at 199.00, active, with next charge date 2020-01-01

Scenario: a due charge is made once and kept
  Given charges_from_events is on for S
  When the charge run runs
  Then the card processor has received one charge of 199.00 for S
  And S's history has a "charge succeeded" entry of 199.00

Scenario: a rerun after a stop does not charge again
  Given charges_from_events is on for S
  And a "charge requested" for S stored 1 hour before the run, with no outcome
  And the card processor already accepted that request's key
  When the charge run runs
  Then the card processor receives S's charge with that same key
  And the card processor has made one charge for S
  And S's history has one "charge succeeded" entry

Scenario Outline: an unanswered request is retried only inside the key window
  Given charges_from_events is on for S
  And a "charge requested" for S stored <age> before the run, with no outcome
  When the charge run runs
  Then the card processor <outcome>
  Examples:
    | age       | outcome                                      |
    | 23h59m    | receives S's charge with that same key        |
    | 24h01m    | receives no charge for S, and an alert names S |

Scenario: with the flag off, a successful charge is still kept
  Given charges_from_events is off for S
  When the charge run runs
  Then S's history has a "charge succeeded" entry of 199.00
```
Black-box: the due charge made once; the rerun after a stop.
Constraints: "Charge requested" is stored before the processor is called, with that event's id and the reaction's name as the idempotency key. Alerts fire for two successes in one month and for a reaction that keeps failing.
Depends on: A1.

**A5. Keep declined charges and their retries** (vertical)
As a support agent, I need declined charges kept, so that I can tell a customer why their subscription is past due.
```gherkin
Scenario Outline: a declined charge is kept and moves the status
  Given subscription S, due, with <prior> declines in a row
  When the charge run runs and the card processor declines S's charge
  Then S's status is <status>
  And S's history has a "charge declined" entry
  And S's next charge date is unchanged
  Examples:
    | prior | status   |
    | 0     | past_due |
    | 1     | past_due |
    | 2     | unpaid   |

Scenario: each night's retry is a new charge
  Given subscription S, past_due, declined the night before
  When the charge run runs
  Then the card processor receives a key different from the night before's

Scenario: an unpaid subscription is not charged
  Given subscription S, unpaid
  When the charge run runs
  Then the card processor receives no charge for S

Scenario: an unavailable processor is not a decline
  Given subscription S, due
  When the charge run runs and the card processor is unavailable
  Then S's history has no "charge declined" entry
  And the next run sends S's charge with the same key
```
Black-box: none. Depends on: A4.

**A6. Bring the existing subscriptions over** (vertical)
As a support agent, I need every existing subscription in the history, so that I can answer for customers who signed up before this change.
- Each row without events has exactly one "brought over" entry holding its plan, price, status and next charge date.
- A row that already has events is skipped.
- A row that can't be brought over is listed by its id in the run's report.
- The check compares each brought-over entry with its old row and reports zero differences.

Black-box: none.
Constraints: The script skips the usual tests, which was your choice to get it written quickly (t26). The check against the old rows replaces those tests, recorded per practicality-beats-purity#undocumented-deviation.
Depends on: A3, A4.

**A7. Erase a customer while keeping the books** (vertical)
As a support agent, I need a customer erased on request, so that billing complies with privacy law.
```gherkin
Background:
  Given subscription S with email "ada@example.com"
  And a "charge succeeded" of 199.00 for S on 2020-03-10

Scenario: erasure removes the person and keeps the charges
  When support erases S through billing's API
  Then S's row has no name, email or card reference
  And S's history has an "erased" entry
  And S's history still has the "charge succeeded" of 199.00 on 2020-03-10
  And no stored event holds "ada@example.com"
```
- Erasing an unknown subscription returns 404.

Black-box: none. Depends on: A1.

**A8. Keep what a customer was on across the plan rename** (vertical)
As a support agent, I need the plan a customer was on shown as it was named then, so that the history matches what the customer saw.
```gherkin
Scenario: an entry made before the rename keeps the old name
  Given subscription S with a "plan changed" entry to Pro
  When the operator renames Pro to Team through billing's API
  Then S's history shows that entry with plan Pro, now called Team
  And S's row shows plan Team

Scenario: an old name written after the rename is accepted as the new plan
  Given subscription S on plan Starter at 99.00
  And Basic has been renamed Starter
  When a connection named support-dashboard sets S's plan to Basic directly
  Then S's row shows plan Starter at 99.00
```
Black-box: none. Depends on: A3.

**A9. Read one subscription through billing** (vertical)
As the invoicing or dashboard service, I need to read a subscription through billing's API, so that I no longer read billing's table.
- `GET /subscriptions/{id}` returns 200 with plan, price, status, next charge date, name and email.
- An unknown id returns 404.

Black-box: none. Depends on: A1.

**A10. Let invoicing set a subscription's status through billing** (vertical)
As the invoicing service, I need to set a subscription's status through billing's API, so that I stop writing billing's table.
```gherkin
Scenario Outline: a status set by invoicing is kept
  Given subscription S, active
  When invoicing sets S's status to <status> through billing's API
  Then S's history has as its newest entry "status changed" from active to <status>, source invoicing
  Examples:
    | status    |
    | past_due  |
    | cancelled |

Scenario: an unknown status is refused
  Given subscription S, active
  When invoicing sets S's status to "paused" through billing's API
  Then the response is 422 with reason "unknown status"
```
Black-box: none. Depends on: A9.

**A11. Let support change a subscription's price or next charge date through billing** (vertical)
As a support agent, I need to change a customer's price or next charge date through billing, so that the change is kept with the dashboard as its source.
```gherkin
Scenario: a price set by support is kept
  Given subscription S at 99.00
  When the dashboard sets S's price to 89.00 through billing's API
  Then S's history has as its newest entry "price changed" from 99.00 to 89.00, source support-dashboard

Scenario: a next charge date set by support is kept
  Given subscription S with next charge date 2027-02-01
  When the dashboard sets S's next charge date to 2027-03-01 through billing's API
  Then S's history has as its newest entry "next charge date changed" from 2027-02-01 to 2027-03-01, source support-dashboard
```
Black-box: none. Depends on: A9.

**A12. Remove the direct table access** (vertical)
As a support agent, I need every change to come through billing, so that no change can skip the history.
- Billing's database credentials have been rotated, and only billing holds the new ones.
- The capture trigger and its exception note are gone.

Depends on: A10, A11, and both teams having moved (t86).

## Epic B: Monthly revenue rebuild

**Verification**
- **Entry point:** `GET /revenue/{yyyy-mm}`.
- **What the tests observe:** the response, `{month, total, plans:[{plan, total}]}`.
- **Runs for real:** billing and its Postgres. Nothing is stubbed.
- **Test data:** charges dated March 2020, stored before the service starts (t35), with the first rebuildable month set to 2020-01.
- **Black-box pair:** t32 and t20.
- **Unit tests:** the month cut in Europe/Stockholm, refusals and sums, using times passed in as data.

**B1. Rebuild a closed month's revenue** (slice 1, the walking skeleton)
As a finance analyst, I need a closed month's revenue rebuilt, so that I can close the books with a figure that never changes.
```gherkin
Background:
  Given a charge of 99.00 for S1 on 2020-03-10
  And a charge of 199.00 for S2 on 2020-03-20

Scenario: a closed month is rebuilt
  When finance rebuilds the revenue for 2020-03
  Then the figure is 298.00
  And rebuilding 2020-03 again gives 298.00

Scenario: an erasure does not change a closed month
  Given S1's customer has been erased
  When finance rebuilds the revenue for 2020-03
  Then the figure is 298.00

Scenario Outline: a charge counts in its Stockholm month
  Given a charge of 50.00 for S3 stored at <time>
  When finance rebuilds the revenue for <month>
  Then the figure includes 50.00
  Examples:
    | time                      | month   |
    | 2020-04-01T01:30:00+03:00 | 2020-04 |
    | 2020-03-31T16:30:00-05:00 | 2020-03 |

Scenario: a month before the first rebuildable month is refused
  When finance rebuilds the revenue for 2019-12
  Then the response is 422 with reason "first rebuildable month is 2020-01"

Scenario: a month not yet ended in Stockholm is refused
  Given it is 2027-03-31T21:59:00Z
  When finance rebuilds the revenue for 2027-03
  Then the response is 422 with reason "month not ended"
```
Black-box: the closed month rebuilt; the erasure that changes nothing.
Depends on: A4, A7.

**B2. Break a month's revenue down per plan** (vertical)
As a finance analyst, I need the month's revenue per plan, so that I can post each line to that plan's revenue account.
```gherkin
Scenario: each plan gets its own line, under its name when the month closed
  Given a charge of 99.00 on plan Basic on 2020-03-10
  And Basic was renamed Starter on 2020-03-20
  And a charge of 199.00 on plan Team on 2020-03-25
  When finance rebuilds the revenue for 2020-03
  Then the line for Starter is 99.00
  And the line for Team is 199.00

Scenario: a later rename leaves a closed month's names alone
  Given a charge of 99.00 on plan Basic on 2020-03-10
  And Basic was renamed Starter on 2020-04-05
  When finance rebuilds the revenue for 2020-03
  Then the line for Basic is 99.00
```
Black-box: none. Depends on: B1, A8.

**Dependencies:**
- A1 comes first.
- A2, A3, A4, A7 and A9 each need only A1.
- A5 needs A4.
- A6 needs A3 and A4.
- A8 needs A3.
- A10 and A11 need A9.
- A12 needs A10 and A11.
- B1 needs A4 and A7, and B2 needs B1 and A8.

Stories that edit the write path or the trigger run one after another: A1, A3, A8 and A12, and also A4 and A5. A2, A7 and A9 can run in parallel once A1 has landed.

The file will open with a design section. It lists each decision from t5 to t135, what was decided, and who decided it: the strategy step cited, your answer, or my pick where you handed it back.

**t136.** Do you approve these stories as drafted? If not, tell me what to change.

**t137.** What should the file be called? I'd suggest `subscription-history-stories.md` in the working directory.

## Turn 5 (owner)

t136: Approved, with one change: in A7, the kept charges must sit under an anonymous id that can't be traced back to the erased customer, not under anything that still identifies them.

t137: Put it all in one markdown file. The name is your call; tell me what you pick and why.

DONE

## Turn 6 (session)

The design and all 14 stories are written to `subscription-history-stories.md`. I picked the name because it covers both epics' subject.

For each design choice, the file records what was decided and who decided it: the strategy step cited, your answer, or my pick where you handed the choice back.

**Your A7 change, and what it changed in the design:**
- t138 (call): Events are keyed by a random history key, and only the personal-data record links that key to the subscription and its customer, because t136.
- t139 (call): Erasure deletes that record, so the kept charges sit under a key that nothing in billing links to the erased customer, because t136.
- t141 (call): A rebuild of current state shows an erased subscription with only its id and status, because t136. Nothing links it to its events any more.

As a result, A7 now checks:
- the customer id is gone from the row, along with name, email and card reference;
- the subscription's history read shows only the "erased" entry;
- the March 2020 charge is still stored, and no record links it to the erased subscription.

**Things you should know:**
- **Erased subscriptions lose their history view.** After an erasure, support can't see the past history of that subscription. That follows from the charges being untraceable.
- **B1 depends on A7.** Its unhappy black-box test erases a customer, so finance's first slice waits on erasure.
- **Two outside dependencies.** A3 relies on the invoicing and dashboard teams setting `application_name` on their connections. A12 can't land until both teams have moved to billing's API.
- **No feedback counts.** I couldn't run workflow:feedback because it isn't available here, so the session has no counts line.

Nothing was filed as beads. The file is the only output.

## Turn 6 (owner)

DONE

