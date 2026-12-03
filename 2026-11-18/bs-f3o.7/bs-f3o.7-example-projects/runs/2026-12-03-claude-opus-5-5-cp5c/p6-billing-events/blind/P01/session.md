# Session P01

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the service's code in the working directory first, but it holds no source, not even `build.gradle.kts` or a README. So I can't check how the subscriptions table, the charge run or the erasure path are wired today.

We're in phase 1 (Goal). Your eight points describe two features, each with its own actor and reason:

- **Support** wants each subscription's history (point 1).
- **Finance** wants to rebuild past months' revenue (point 2).

The other six points are checks on those two features, not separate features:

- The migration of the 400,000 subscriptions (point 3)
- Invoicing and the support dashboard keep working, including their writes (point 4)
- The plan rename (point 5)
- Erasure (point 6)
- Charge correctness (point 7)
- Being able to stop the change (point 8)

Points 4 and 8 also raise architecture questions, which I'll take up in phase 3, not here.

So both features go in the one file as two epics. Before I can write them, I need these answered:

**t1.** Where is the billing service's code? Is there a path or repo I can read? The design depends on facts only the code holds: what writes the row, how the charge run picks subscriptions, and what erasure deletes today.

**t2.** Draft sentence for the support feature:
> As a support agent, I need every change to a subscription kept with when it happened and what caused it, so that I can tell a customer what happened to their subscription.

Is "tell the customer what happened" the real reason, or is it something else (settling disputes, chargebacks)? Correct the sentence or confirm it.

**t3.** Why does finance rebuild a past month's revenue? For example: closing the books, an audit, restating after a correction, or reconciling with the card processor. I need the single reason to finish this sentence:
> As a finance analyst, I need the revenue for any past month rebuilt from the kept subscription changes, so that ___.

**t4.** For finance, does "revenue for a month" mean:
- (a) the amount charged in that month,
- (b) the amount billed (invoiced) in that month, or
- (c) revenue recognised over the service period (a yearly plan spread over twelve months)?

I'd pick (a), since charges are the record this service owns. But this is your decision; please give an answer.

**t5.** Proposed out-of-scope lines. Strike or keep each one:
- (a) No change to plan prices or to the rules that set the next charge date.
- (b) No new reporting screens for finance; the rebuild produces the figures, not a dashboard.
- (c) No change to which customers can ask to be erased or how they ask; only what erasure removes is in scope.

**t6.** Exit test: in one sentence, what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: There's no code you can read in this session; work from the prompt and my answers, and write down as assumptions anything that only the code could confirm.

t2: Confirmed as written. Telling the customer what happened is the reason.

t3: "...so that I can close the books for that month." Finance closes each month in Stockholm time.

t4: (a), the amount charged in that month.

t5: (a) keep. The plan rename changes names only: Basic becomes Starter, Pro becomes Team, and prices stay the same. (b) keep. (c) keep.

t6: Every change to every subscription is kept, so support can see what happened to it and finance can rebuild any past month's charged revenue, while no customer is charged wrongly or twice.

## Turn 2 (session)

**t7:** The architecture phase will run, since this work changes code. First, phase 2 (Verification): how we'll know each feature works.

I'm running this as two epics in one file:
- **Epic A:** "As a support agent, I need every change to a subscription kept with when it happened and what caused it, so that I can tell a customer what happened to their subscription."
- **Epic B:** "As a finance analyst, I need the charged revenue for any past month rebuilt from the kept subscription changes, so that I can close the books for that month."

**Assumption (only the code could confirm):** subscription changes such as a plan change or a cancellation reach the billing service through an HTTP API.

**Calls** (each stands on its source; reply "t<n>: ..." to rework one):

- t8 (call): The black-box tests enter through the billing service's HTTP API, because testing__black-box-integration#enter-through-public-interface.
- t9 (call): Postgres runs for real in those tests, because testing__black-box-integration#real-inside-stub-outside.
- t10 (call): The card processor is stubbed in those tests, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): The card processor gets consumer-side contract tests that cover only the calls billing makes, because testing__contract#identify-what-you-use.
- t12 (call): No compliance suite, because compliance-test-suites' index entry says to skip it when there is one implementation and no stateful fake.
- t13 (call): The E2E tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t14 (call): Unit tests are in Kotlin on JUnit 5, because the session's pick: Spring Boot's default runner.
- t15 (call): Black-box tests start Postgres in Testcontainers, because the session's pick: real Postgres, fresh per run.
- t16 (call): Which month a charge falls in is computed in Europe/Stockholm, because t3.
- t17 (call): Which month a charge falls in is unit-tested with the times passed in as data, because time-in-tests#how-tests-get-times.
- t18 (call): The black-box revenue test uses charges stored before the service starts and dated years before any run, because time-in-tests#fixed-times-far-from-boundaries.
- t19 (call): Month assignment and summing are unit-tested, not tested through the API, because testing#push-tests-down.

**Questions** (each needs an answer from you):

**t20.** When a support agent reads one history entry, such as "plan changed from Pro to Team on 3 March, by the invoicing service", what do they do with it next?
- My pick: read it to the customer, with no further action in billing.
- Other possibilities: start a refund from it, or escalate it.

**t21.** When the finance analyst has a month's charged revenue, what do they do with it next?
- My pick: enter it into the general ledger to close the month.
- Another possibility: reconcile it against the card processor's payout report first. That would need each charge listed, not only a total.

**t22.** Are charges made in more than one currency?
- My pick: one total per currency, never summed across currencies.

**t23.** Do refunds exist, and if so, which month do they count against?
- (a) the month the refund is made, as a negative amount
- (b) the original charge's month
- (c) not counted, because refunds don't go through this service

My pick is (a): a closed month's figure must not change after the close. But this is your decision.

**t24.** The unhappy path for Epic A. Its top two failures are in the same tier (data lost or exposed):
- (a) A change that invoicing or the dashboard writes directly is missing from the history. Support then tells the customer something false. Data lost.
- (b) An erased customer's personal data can still be read in the history. Data exposed under privacy law.

My pick is (a), because it is the feature's core promise. Erasure would still get its own story either way.

**t25.** The unhappy path for Epic B:
- (a) An erased customer's charges drop out of a rebuilt month, so a closed month no longer adds up. Data lost.
- (b) A charge retried after a timeout from the processor is counted, or charged, twice. Wrong result, with money involved.

My pick is (b). It is the only failure that harms a customer, and point 7 says it must not happen. That said, (a) ranks higher by the usual order.

**t26.** Are invoicing and the support dashboard built by your team and shipped in the same deploy pipeline as billing?
- Yes: their use of billing is covered by billing's own tests.
- No: they get provider-side contract tests (testing__contract#collect-consumer-contracts).

Once these are answered, I'll show the happy-path drafts for both epics for your approval, then move to phase 3 (architecture).

## Turn 2 (owner)

t20: They read it to the customer; no further action in billing.
t21: They enter it into the general ledger to close the month.
t22: The currency question isn't decided yet. Leave it to the session's rules or a later decision.
t23: (a). Refunds count in the month the refund is made, as a negative amount. A closed month must not change.
t24: (a). Erasure gets its own story.
t25: (b). No customer is ever charged twice; charges run nightly.
t26: No. Invoicing and the support dashboard are owned by two other teams. They will change their code if given a few weeks.

## Turn 3 (session)

Here is phase 2 (Verification), continued.

**Calls from your answers:**

- t27 (call): A month's charged revenue is one total per currency, never summed across currencies, because the session's pick, owner deferred: different currencies can't be added.
- t28 (call): Invoicing and the support dashboard each give billing their contract tests, which run in billing's suite and block a change that would break them, because t26 and testing__contract#collect-consumer-contracts.
- t29 (call): Finance reads a month's charged revenue from an endpoint on billing's HTTP API, because t8; not a command-line job: that needs cluster access.

**Happy-path drafts for approval** (amounts are shown without a currency because the currency is still open):

Epic A, support history. The boundary is billing's HTTP API, where a subscription is changed and its history is read.

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan "Pro" at price 20.00
  When the customer changes S1 to plan "Basic"
  Then S1's history ends with an entry: plan changed from "Pro" to "Basic", by the customer, with the time it was made
```

Epic B, finance revenue. The boundary is the revenue endpoint.

```gherkin
Scenario: a past month's charged revenue is rebuilt
  Given a charge of 20.00 to subscription S1 succeeded at 2019-03-15T10:00:00Z
  And a charge of 30.00 to subscription S2 succeeded at 2019-03-20T10:00:00Z
  And a charge of 40.00 to subscription S1 succeeded at 2019-04-15T10:00:00Z
  When the finance analyst asks for the charged revenue for 2019-03
  Then the response holds 50.00 for 2019-03
```

The unhappy scenarios are still to come. You chose the missing direct write for A (t24) and the retried charge for B (t25). I'll draft both once phase 3 has settled two things: how invoicing's writes reach billing, and how a charge is kept from repeating.

**Questions:**

**t30.** Do you approve the Epic A happy path as drafted? If not, what should change?

**t31.** Do you approve the Epic B happy path as drafted? If not, what should change?

## Turn 3 (owner)

t30: Approved, but use the new plan names (Team to Starter), since after the rename those are what customers change between.

t31: Approved, with one note: "2019-03" means the calendar month in Stockholm time, since that's how finance closes. Say so in the scenario.

## Turn 4 (session)

Both happy paths are updated:

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan "Team" at price 20.00
  When the customer changes S1 to plan "Starter"
  Then S1's history ends with an entry: plan changed from "Team" to "Starter", by the customer, with the time it was made
```

```gherkin
Scenario: a past month's charged revenue is rebuilt
  Given a charge of 20.00 to subscription S1 succeeded at 2019-03-15T10:00:00Z
  And a charge of 30.00 to subscription S2 succeeded at 2019-03-20T10:00:00Z
  And a charge of 40.00 to subscription S1 succeeded at 2019-04-15T10:00:00Z
  When the finance analyst asks for the charged revenue for March 2019, the calendar month in Stockholm time
  Then the response holds 50.00 for March 2019
```

With both approved, phase 2 is done. Next is phase 3, Architecture. Below are the calls that a rule or your words settle, then the questions only you can answer. I'll state how the work is cut into slices once these are answered.

**More assumptions (only the code could confirm):**
- Billing has no events table and no feature-flag system today.
- The subscriptions row holds the plan by its name.
- Billing's existing API authentication already decides who may call it.

**Calls**

Capabilities and packages:
- t32 (call): `subscriptions` is a capability owning each subscription and its kept changes, because domain-first-packaging#identify-domains and "each customer's subscription is one row".
- t33 (call): `charges` is a capability owning each charge and its outcome, because domain-first-packaging#identify-domains and "Charges go to a card processor".
- t34 (call): `revenue` is a capability owning a month's charged revenue, because domain-first-packaging#identify-domains and "Finance can rebuild the revenue for any past month".
- t35 (call): `plans` is a capability owning each plan's name over time, because domain-first-packaging#identify-domains and "Plans are being renamed".
- t36 (call): The card processor's client sits inside `charges` and its types never leave it, because domain-first-packaging#wrap-external-at-boundary; not its own package: only one consumer.
- t37 (call): A coordinating layer hands stored events to each capability's projector, and no capability imports a sibling, because domain-first-packaging#no-sibling-domain-imports.
- t38 (call): The top-level packages carry the capabilities' names, because structure-is-intent#tree-shows-boundaries.
- t39 (call): `subscriptions.Change` is the exported history entry, because domain-first-packaging#exports-extend-package-name.
- t40 (call): `revenue.MonthTotal` is the exported result for one month and currency, because domain-first-packaging#exports-extend-package-name.
- t41 (call): Everything else starts unexported, because intentionally-public#default-unexported.

Logic kept apart from collaborators:
- t42 (call): Deciding the events a request produces and applying an event to current state are pure functions, because compute-or-coordinate#logic-apart-from-collaborators.
- t43 (call): Picking the night's due subscriptions, finding a charge's month and summing a month are pure functions given "now" and the data, because compute-or-coordinate#logic-apart-from-collaborators.
- t44 (call): Each coordinator receives its store, clock and processor client already set up, because testing__unit#collaborators-received-set-up.

Shared data:
- t45 (call): The subscriptions table is shared data that needs one owner, because boundary-communication#find-shared-data.
- t46 (call): Invoicing and the dashboard move their reads and writes onto billing's API, because boundary-communication#remove-back-doors and t26.
- t47 (call): The table keeps its columns and their meaning until both teams have moved, because grow-dont-break#add-new-alongside-old.
- t48 (call): Billing gets one events table and one in-process loop of its own, no general event framework, because earned-abstraction#keep-duplication-under-three.

Replay and charging:
- t49 (call): A change request is checked, then its event is stored, then the event is applied to the table, then the caller is answered, because design-for-replay#act-only-after-stored.
- t50 (call): Only the projector that applies stored events writes the subscriptions table, because design-for-replay#state-only-from-projectors.
- t51 (call): The API answers a change only once the projector's checkpoint has passed its event, because tenets/design-for-replay.md, Terms.
  (That rule has no id there.)
- t52 (call): The nightly run stores a "charge due" event per subscription and due date before anything calls the processor, because design-for-replay#act-only-after-stored.
- t53 (call): The store refuses a second "charge due" for the same subscription and due date, because design-for-replay#outside-effect-once-per-event.
- t54 (call): Each processor outcome is stored as its own event before the next charge date moves, because design-for-replay#act-only-after-stored.
- t55 (call): Rebuilding the table or the revenue runs projectors only, never the charge reaction, because design-for-replay#outside-effect-once-per-event.
- t56 (call): A stored event is never edited, and erasure removes events only through a tombstone event, because design-for-replay#events-unedited-tombstone-removal.

Clock and zone:
- t57 (call): A subscription change's time is billing's clock when the event is stored, in UTC, because utc-computation#convert-to-utc-on-entry.
- t58 (call): The next charge date stays a calendar date with no time of day, because utc-computation.md, MISAPPLICATIONS.
  (That rule has no id there.)
- t59 (call): Which date the nightly run treats as today stays as it is, because t5.
- t60 (call): Month assignment is unit-tested with times from a zone east and one west of Stockholm that fall in different months there, because utc-computation#test-east-and-west.

Rollout and stopping:
- t61 (call): Writing subscription changes through stored events sits behind its own code-level flag, because flag-your-changes#decide-what-needs-flag.
- t62 (call): Charging from stored events sits behind a second flag, because flag-your-changes#decide-what-needs-flag.
- t63 (call): The history and revenue endpoints carry no flag, because flag-your-changes#decide-what-needs-flag.
- t64 (call): The flags are rollout flags named `subscription_changes_from_events` and `charges_from_events`, because flag-your-changes#name-and-classify-flag.
- t65 (call): The flags live in a Postgres table that is read once per piece of work, because the session's pick: no new infrastructure needed.
- t66 (call): Each flag is turned on for a share of subscriptions by id, and the share is widened while the signals stay healthy, because flag-your-changes#activate-progressively.
- t67 (call): Removing each flag and its off path is its own change, made once the flag is fully on, because flag-your-changes#remove-rollout-flags.
- t68 (call): With a flag off, billing writes the table directly as it does today, so the next charge dates stay current, because "customers' billing stays correct when I do".
- t69 (call): Any move of existing code lands as its own structural change before the behaviour that needs it, because many-more-much-smaller-steps#mixed-structural-behavioral.

Failure signals:
- t70 (call): An alert fires when the projector's checkpoint falls behind the newest stored event, because dont-fly-blind#no-failure-signals.
- t71 (call): A nightly check rebuilds the table from stored events and alerts on any row that differs, because dont-fly-blind#no-failure-signals.
- t72 (call): An alert fires when one subscription has two "charge succeeded" events for one due date, because dont-fly-blind#no-failure-signals.
- t73 (call): The charge run's health signal is the share of due subscriptions with a stored outcome by morning, because dont-fly-blind#vanity-metrics; not calls made: activity, not health.

Design record and slicing:
- t74 (call): The feature's reasoning is kept once, in the file's design section, because say-it-once#feature-reasoning-in-design-doc.
- t75 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
  (The events table and flags live in the Postgres billing already runs, and the nightly run already exists, per t25.)

**Questions** (each needs your answer):

**t76.** What should the erasure capability be called? The candidates:
- `erasure`: stresses the legal act. Its risk: it can suggest deleting everything, finance's charges included.
- `forgetting`: stresses the right to be forgotten. Its risk: it is informal and sounds like a cache.
- `privacy`: broad. Its risk: it invites consent and data-export work into the package.
- `dataSubjectRequests`: the legal term. Its risk: it also covers access requests, which nobody asked for.
- `anonymisation`: stresses that finance data stays. Its risk: it names the technique, not the request.

I recommend `erasure` (domain-first-packaging#name-for-domain): it names what the customer asks for.

**t77.** Which changes do invoicing and the dashboard write directly today (status, price, next charge date)? Do they follow the same rules billing applies to those changes?
- My pick: billing owns all subscription data, and each kind of direct write becomes a billing API request.
- If one of them applies different rules, boundary-communication#single-owner treats that as separate data that happens to share a name.

**t78.** For the few weeks before both teams move, and whenever a flag is off, how are direct writes kept in the history?
- (a) A Postgres trigger stores each write the projector didn't make as a change, naming the writer by its database role. This keeps every change. Its cost is that the table is written before its event, an exception to design-for-replay#state-only-from-projectors that I'd record with your agreement.
- (b) Nothing captures them. Direct writes are missing from the history until the teams move.
- (c) Billing's own writes switch only after both teams have moved.

My pick is (a). It assumes each service connects with its own database role.

**t79.** Does the card processor accept an idempotency key on a charge? If it doesn't, can billing look up a charge by billing's own reference before retrying it?

**t80.** Which charge failures are retried?
- My pick: timeouts, connection errors and processor server errors are retried with the same key until the night's run ends. A decline is permanent: it is stored, and handled as it is today.

What does billing do after a decline today?

**t81.** Where are refunds made today: the dashboard, invoicing, or the processor's own console? If it's the processor, does it notify billing, and how?

**t82.** How does an erasure request reach billing, and what marks it handled?
- (a) a call to billing's API, answered once the tombstone is stored
- (b) a message on a queue or topic
- (c) a person running a command

My pick is (a).

**t83.** What must erasure remove from billing?
- My pick: the tombstone removes the customer's subscription events and the link from the customer to their subscription id. Charge and refund events keep amount, currency, time and plan, with no customer id, so a closed month stays unchanged.

This is a legal decision.

**t84.** Billing keeps no charge history today. What does "any past month" cover?
- (a) months from the go-live onward
- (b) earlier months too, backfilled from the processor's records
- (c) earlier months too, backfilled from invoicing

My pick is (a).

**t85.** How does the history show a change made before the rename?
- (a) the name at the time
- (b) today's name
- (c) both, such as "Pro (now Team)"

My pick is (c).

**t86.** Which time decides a charge's month?
- (a) when billing stores the success
- (b) the processor's own timestamp

My pick is (a): billing controls it.

**t87.** If the processor's timestamp is used and arrives with its own offset, is that offset kept beside the UTC time (utc-computation#keep-offset-people-read)? My pick is no: nobody reads charges by the processor's clock.

**t88.** You want the one-off migration of the 400,000 subscriptions written quickly. Which usual rules may it skip?
- My pick for what it may skip:
  - Black-box and unit tests. Instead, a count checks that every row has exactly one "subscription imported" event, and a rebuild from events matches the table.
  - Keeping computation apart from coordination.
  - Storing all records in one write. Instead, batches with their own transactions, where a rerun skips rows already imported.
- My pick for what it must keep:
  - One stored event per subscription.
  - Each row locked while it is imported, so a write running at the same time lands after its import event.

I'd record each skip with its cost and what it gains (practicality-beats-purity#undocumented-deviation).

**t89.** What should the markdown file be called, and where should it go?

## Turn 4 (owner)

t76: Your call, tell me what you pick and why.

t77: Invoicing writes status (marks a subscription unpaid or cancelled after failed invoices), and the dashboard writes status, price (goodwill discounts) and next charge date (pushing a date back for a customer). They follow the same rules billing applies, so treat it as one set of data that billing owns. Both teams will change their code if given a few weeks.

t78: Your call, tell me what you pick and why.

t79: Yes, the processor accepts an idempotency key on a charge, and billing can also look up a charge by its own reference.

t80: Retrying timeouts, connection errors and processor server errors is your call, tell me what you pick and why. A decline is permanent. Today billing marks the subscription past_due, emails the customer, and tries again three days later. After three declines it cancels the subscription.

t81: Support makes refunds from the dashboard, which calls the processor directly. The processor sends billing a webhook for each refund.

t82: Your call, tell me what you pick and why. It counts as handled once the customer's personal data is gone from billing and the requester gets a confirmation.

t83: The customer's name, email and card reference must go. Amounts and dates must stay for the books, kept under an anonymous id. Keeping plan and currency with them is fine.

t84: (a), months from go-live onward.

t85: (c), for example "Pro (now Team)". Prices are unchanged by the rename.

t86: (a), when billing stores the success. Finance closes each month in Stockholm time.

t87: No.

t88: Agreed. The usual tests can be skipped, as long as the result is checked against the old rows. Record each skip as you describe.

t89: Put the design and the stories in one markdown file. The file's name and location are your call, tell me what you pick and why.

## Turn 5 (session)

These items you handed back (t76, t78, t80, t82, t89) are now settled. My picks for them are marked "owner deferred". Alongside them are the calls that follow from your other answers, and the slice cut. Only the refund webhook and two smaller questions are still open.

**Assumption (only the code could confirm):** the decline count is the number of consecutive declines since the last successful charge.

**Calls**

Items you handed back:
- t90 (call): The erasure capability is named `erasure`, because the session's pick, owner deferred: it names what the customer asks for; not `anonymisation`: names the technique, not the request.
- t91 (call): Direct writes are kept by a Postgres trigger that stores every write the projector didn't make as a change naming its database role, because the session's pick, owner deferred: only option that keeps every change.
  (The design records this as an exception to design-for-replay#state-only-from-projectors, in force until direct writes are refused. practicality-beats-purity#self-approved-deviation asks for one reviewer besides me to sign it off.)
- t92 (call): Timeouts, connection errors and processor server errors are retried with the same idempotency key until the night's run ends, and are then left for the next night's run, because the session's pick, owner deferred: the key makes each retry safe.
- t93 (call): An erasure request is a call to billing's API, answered with a confirmation once the tombstone is stored and applied, because the session's pick, owner deferred: t82 makes the confirmation the mark that it's handled.
- t94 (call): The file is `subscription-history-and-revenue.md` in the working directory, because the session's pick, owner deferred: it names both epics, and there is no repo here.

Charging:
- t95 (call): Invoicing's status writes, and the dashboard's status, price and next-charge-date writes, become billing API requests, each stored as a change naming its caller, because t77.
- t96 (call): A decline is stored as a "charge declined" event, and the subscription is then projected as past_due with a retry three days later, because t80.
- t97 (call): The third decline in a row stores a cancellation, because t80.
- t98 (call): The decline email is a reaction that records each email it sends and skips any already recorded, because design-for-replay#outside-effect-once-per-event.
  (A crash between sending an email and recording it can send that email twice. That is accepted, per the tenet's "Outside work that cannot be undone".)
- t99 (call): A charge's idempotency key is the "charge due" event's id plus the reaction's name, because t79.
- t100 (call): Before retrying a charge whose outcome is unknown, the reaction looks it up by billing's reference, because t25.

Refunds:
- t101 (call): A refund's month is when billing stores the refund event, read in Stockholm time, because t86.
- t102 (call): A refund webhook's acted-on fields are checked before its event is stored, because scrub-on-entry#validate-at-boundary.
- t103 (call): A refund webhook is refused unless the processor's signature checks out, because the session's pick: forged refunds would falsify revenue.
- t104 (call): A refund webhook whose refund id is already stored stores nothing new, because tenets/design-for-replay.md, Terms.
  (That rule has no id there.)

Erasure:
- t105 (call): Name, email and card reference are kept only in events that a tombstone removes, because t83.
- t106 (call): Charge and refund events carry an anonymous id, the plan, the currency, the amount and the time, never a customer id, because t83.
- t107 (call): The tombstone removes the link from the customer to the anonymous id, so erasure leaves a month's revenue unchanged, because t83.

Plan rename:
- t108 (call): A change made before the rename shows the plan's name at the time with today's name beside it, because t85.
- t109 (call): A rename is one "plan renamed" event keyed by a plan id that never changes, because "The plan rename does not break the history of what a customer was on".

Migration:
- t110 (call): The migration skips black-box and unit tests, and is checked instead by comparing every old row with its "subscription imported" event and with the rebuilt table, because t88.
- t111 (call): The migration script may mix logic and coordination, because t88.
- t112 (call): The migration stores in batches, each in its own transaction, and a rerun skips rows already imported, because t88.
- t113 (call): Each row is locked while its import event is stored, so a write running at the same time lands after it, because t88.

How the work is cut:
- t114 (call): Epic A is cut by the parts the prompt names: billing's own changes, invoicing's and the dashboard's changes, the existing subscriptions, the rename and erasure, because thin-vertical-slice#one-slice-not-split.
- t115 (call): Epic A's slice 1 is cut by layer behind t61's flag into storing a plan change (1a) and showing the history (1b), because thin-vertical-slice#one-slice-not-split.
  (Uncut, it's about 400 changed lines against about 250 for code that decides charges.)
- t116 (call): Price, status and next-charge-date changes form their own slice after slice 1, cut by coverage, because thin-vertical-slice#one-slice-not-split.
  (All fields in slice 1 would be about 550 changed lines against about 250.)
- t117 (call): Epic B is cut into charges, declines and refunds, because thin-vertical-slice#one-slice-not-split.
- t118 (call): Epic B's slice 1 is cut by layer behind t62's flag into storing charge outcomes (1a) and the revenue endpoint (1b), because thin-vertical-slice#one-slice-not-split.
  (Uncut, it's about 500 changed lines against about 250.)

**Questions** (each needs your answer):

**t119.** What marks a refund webhook as handled at the processor?
- My pick: billing answers with success only after the refund event is stored.

Does the processor retry a webhook that wasn't answered with success? If so, for how long?

**t120.** Does the processor keep each refund findable by its id for as long as billing may need it? This assumes my pick for t119.
- Recommended: the event keeps only the refund id, the anonymous id, and the amount and currency counted. A month's figure then never depends on the processor.
- The other option keeps the whole webhook body. I'd offer it only if the processor can't return some part of it later.

**t121.** These losses need your acceptance, in your own words:
- (a) Support reverses or deletes a refund at the processor after billing has stored it. The month's figure stands until a new webhook arrives.
- (b) The processor removes or expires refund records under its own retention rules. Does it?
- (c) A refund is gone at the processor before a rebuild. Nothing is lost, because a rebuild reads billing's events and doesn't fetch from the processor.
- (d) A webhook the processor gives up on never reaches billing, so that refund is missing from revenue. Accept it, or add a nightly lookup of the day's refunds by billing's reference?

**t122.** When a customer is erased, are their subscription change events removed, or kept under the anonymous id?
- My pick: removed. Support has nobody to tell, and t83 needs only amounts and dates kept.

**t123.** What does finance get when they ask for a month before go-live (t84)?
- (a) a refusal saying no charges were recorded before the go-live month
- (b) 0.00

My pick is (a): 0.00 could be entered in the ledger by mistake.

## Turn 5 (owner)

t119: Agreed, success only after the refund event is stored. Yes, the processor retries unanswered webhooks, with backoff, for up to three days.

t120: Yes, refunds stay findable by id for as long as we need them. Take your recommendation: keep only the refund id, anonymous id, amount and currency.

t121: (a) Accepted. The month's figure stands until the processor sends a new webhook. (b) Yes, the processor expires old refund records under its own retention rules, and I accept that. (c) Accepted, since a rebuild reads only our events. (d) Don't accept the gap: add the nightly lookup of the day's refunds by billing's reference.

t122: Removed. Only amounts and dates need to stay, under the anonymous id.

t123: (a), the refusal.

## Turn 6 (session)

I've written the design and all 15 stories to `subscription-history-and-revenue.md` in the working directory. No code was readable in this session, so nothing has been built or tested. Every fact only the code could confirm is under "Assumptions" at the top of the file, and each design choice there names its source: a strategy step or one of your answers.

**How the work is split:**

**Epic A, support history (9 stories):**
1. Store plan changes.
2. Show the history (the first thing support can use).
3. Keep billing's other kinds of change.
4. Capture changes that invoicing and the dashboard write directly.
5. Their changes through billing's API.
6. Their reads through billing's API.
7. Refuse direct table access once both teams have moved.
8. The migration of the 400,000 subscriptions.
9. The plan rename, then erasure.

**Epic B, month revenue (5 stories):**
1. Charge once from stored charges.
2. The revenue endpoint (the first thing finance can use).
3. Declines handled as today.
4. Refunds counted from the webhook.
5. The nightly lookup for refunds whose webhook never arrived.

**Stopping the change (your point 8):** there are two flags. With either one off, billing writes the subscriptions table directly as it does today, so every next charge date stays correct. One scenario checks that turning `charges_from_events` off after a charge does not charge that customer again.

**Two things for you to act on:**
- **The direct-write trigger (t91) needs a sign-off.** It breaks the "only stored events write the table" rule until direct access is refused, and the rules require someone besides me to agree to that before it ships.
- **I changed your approved Epic B happy path.** It now also says that charges were recorded every night of the month. That follows from t124 below.

**Calls I made while drafting.** Each stands on its source; reply "t<n>: ..." to change one:
- t124 (call): A month is answered only if every night in it ran with `charges_from_events` on for every subscription; otherwise it is refused like a month before go-live, because t123; not a partial total, which the ledger would treat as complete.
- t125 (call): A month that hasn't ended in Stockholm time is refused, because "rebuild the revenue for any past month".
- t126 (call): The refund webhook's unhappy path is a retried webhook counted once, because t119.
- t127 (call): Endpoint paths are named after the resources they serve, as listed in the file, because the session's pick: nouns from the capabilities.
- t128 (call): Schema migrations are named by timestamp, because the session's pick: avoids number clashes between parallel stories.
- t129 (call): Event names, the history entry's shape and the refusal texts are fixed once in the file's "Shared contracts" section, because the session's pick: parallel stories must agree on them.
- t130 (call): A refund of a charge billing never recorded, such as one from before go-live, still counts, with no plan, because t23.
- t131 (call): The nightly refund lookup covers the last three days, because the session's pick: matches the processor's retry window.

**Not done:** the skill asks me to run `workflow:feedback` over the session before showing the stories. I couldn't load it here, so there is no counts line.

**t132.** Please read the stories and tell me what the session missed. I'll revise the file from your answer.

## Turn 6 (owner)

t132: Check these against the file:
- The story counts are 9 + 5 = 14, not 15.
- Story A9 bundles the rename and erasure. Please split it.
- The rename must be Basic→Starter and Pro→Team, with prices unchanged.
- Erasure must remove name, email and card reference, and keep amounts and dates under an anonymous id.
- The import result must be checked against the old rows.
- Stopping must lose no charges, as well as charge none twice.

I sign off on the direct-write trigger (t91) until direct access is refused, and the calls t124–t131 stand. DONE

## Turn 7 (session)

I checked each point against `subscription-history-and-revenue.md`. Two needed changes to the file; for the other four the file was already right, but my last message described it wrongly.

**Count and A9 (the first two points):** my summary was wrong, not the file. The rename and erasure were already two separate stories: "Show what a customer was on before the plan rename" (A8) and "Erase a customer while their charges still count" (A9). That makes Epic A 10 stories (1a, 1b, then 2 to 9), and 15 in total with Epic B's 5. My summary listed only 9 for Epic A and put the rename and erasure on one line.

**Rename:** already in the file. The out-of-scope section says Basic→Starter and Pro→Team with prices unchanged. The rename story's scenarios use exactly those two renames, and one of them checks the price stays at 20.00.

**Erasure: fixed.** Only the email was checked before, so code that removed just the email would have passed. The erasure scenario now gives customer K1 a name, an email and a card reference, and checks each one is gone. It also checks that the charge's amount, date and plan are still stored under an anonymous id that leads to no customer, and that March's revenue stays at 20.00.

**Import check:** already in the file. The migration story requires a comparison of every old row with its import and with the table rebuilt from the stored changes, reporting no difference. Each import must also hold the plan, price, status and next charge date its old row held.

**Stopping: fixed.** One gap could have lost or repeated a charge. If `charges_from_events` was turned off while a charge's outcome was still unknown, the old path could charge that customer again. The charging story now has a scenario for this: the charge is looked up by billing's reference, no new charge request goes to the processor, and the charge is stored as succeeded. For revenue, a month in which the flag wasn't on every night is refused, not shown as a partial total (t124), so finance never gets an incomplete figure without being told.

**Your sign-offs:** I've recorded your approval of the direct-write trigger (t91), until direct access is refused, in both the design section and the trigger story. Calls t124–t131 are marked as confirmed by you.

The file is final. There's nothing to file anywhere else: without beads, this one file is the output.

## Turn 7 (owner)

DONE

