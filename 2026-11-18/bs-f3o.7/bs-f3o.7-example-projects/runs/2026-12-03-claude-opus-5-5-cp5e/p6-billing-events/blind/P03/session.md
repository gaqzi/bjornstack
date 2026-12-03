# Session P03

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory (`/private/var/folders/.../story-eval.wJyznJ`) for the service's code, but it is empty. There is no Kotlin source, schema or Kubernetes manifest I can read, so I can't yet answer anything the code would normally settle. I also read the strategy index, ready for the design choices later.

This session starts by pinning the goal. Your request gives two different reasons, so it reads as two features. Each will get its own epic in this file, because you asked for both:

- **Support**: every change is kept, "so support can see what happened to it."
- **Finance**: "Finance can rebuild the revenue for any past month."

Finance would want month-by-month revenue even if support never had a history view, so these are two sentences rather than one. Items 3 to 8 (migrating the 400,000, invoicing and the dashboard keep working, the plan rename, erasure, correct charges, being able to stop) are checks on those features. They will become acceptance lines, constraints, or questions in the architecture phase. I'm not deciding any of them now.

**t1:** Where is the code? I need the subscription service's repository: entity, schema and migrations, the charge scheduler, and the card-processor client. Read access to invoicing's and the support dashboard's queries against `subscriptions` would also help, so I can see what they read and write. Please give me paths. Otherwise, tell me none of it is available and I'll treat those facts as questions for you.

**t2:** Why does support need to see what happened to a subscription? Please give a single reason. My guess is to answer a customer who disputes a charge or a status. My draft sentence is: *As a support agent, I need every change to a subscription kept, so that I can tell a customer exactly what happened to their subscription.* Please confirm it or rework it.

**t3:** Why does finance need to rebuild a past month's revenue? For example: to produce figures for an audit, to restate a closed month after a correction, or to reconcile against the card processor's settlements. Please give the one reason that matters most. If two of them truly matter, say so and they become two sentences.

**t4:** Which of the two features (t2 support, t3 finance) is the one this session builds first, with the other filed beside it? I would pick support's history first, because finance's monthly rebuild reads from that history.

**t5:** Exit test. In one sentence, what is true after this ships that is not true today?

## Turn 1 (owner)

t1: None of it is available; treat those facts as questions for me.
t2: Confirmed: to answer a customer who disputes a charge or a status change.
t3: To restate a closed month after a correction; finance closes each month in Stockholm time.
t4: Support's history first, finance's monthly rebuild filed beside it.
t5: Every change to every subscription, including the 400,000 brought over, is kept and visible to support, where today only the latest state exists.

## Turn 2 (session)

Both goals are now pinned. Your t5 answer is the exit test for support's history. Finance's monthly rebuild is the second epic, filed alongside it, and still needs its own goal sentence and exit test. All of this work changes code, so the architecture phase will run after verification.

**Finance epic, goal**

**t6:** Do you approve this sentence? *As a finance controller, I need the revenue of any past month rebuilt from the kept history, so that I can restate a closed month after a correction.* I'd also like to know whether "finance controller" is the right role.

**t7:** Finance's exit test. In one sentence, what will finance be able to do after this ships that it cannot do today?

**t8:** Should these out-of-scope lines stay? Strike or reword any of them.
- Support: customers don't see the history; only support does.
- Support: support can't undo or edit a past change from the history.
- Both: how prices and next charge dates are calculated stays the same.

**Facts I can't read from code**

**t9:** Does your team own the code and deploys for invoicing and the support dashboard? Or does another team own them?

**t10:** Which actions change a subscription today, and through what? For example: a customer changes plan through an HTTP endpoint, the charge scheduler moves the next charge date, invoicing marks a subscription past due, or support cancels one in the dashboard. Please list the actions and which service makes each one.

**Verification, support epic**

**t11:** How does support read the history? Option (a): a history endpoint on billing, such as `GET /subscriptions/{id}/history`, which the dashboard calls. Option (b): the dashboard reads a history table directly. I'd pick (a), because a direct read is the kind of back door that boundary-communication#remove-back-doors removes. Either option means changing the dashboard.

**t12:** When a support agent has a history entry in front of them, such as "plan changed from Basic to Pro on 3 March", what does the agent do with it next? My guess: they quote it to the customer, and they also need to know who or what made the change (the customer, the scheduler, invoicing, a support agent). They may also need the charge that the change led to.

**t13:** Which unhappy path should the black-box pair test? The top two failures rank equally:
- **Data lost:** invoicing or the dashboard writes the table directly and no history entry is kept. Support then tells a disputing customer the wrong story, and it can never be recovered.
- **Data exposed:** an erased customer's personal data stays readable in the history.

I'd pick data lost, because it is the failure that requirements 1 and 4 together make likely.

**Verification, finance epic**

**t14:** What counts as a month's revenue? Option (a): what was successfully charged in that month. Option (b): each charge spread across the service period it pays for (recognised revenue). Option (c): what was invoiced in that month. I'd pick (b), because restating a closed month is usually an accrual exercise. This is your decision.

**t15:** What is a "correction"? Option (a): a backdated change recorded in the history that takes effect in a past month, with the original entry kept. Option (b): a refund or chargeback from the card processor. Option (c): both. I'd pick (a).

**t16:** How does finance ask for the rebuild? Option (a): an HTTP endpoint on billing that returns the month's revenue per subscription as CSV. Option (b): a command run in the cluster. I'd pick (a).

**t17:** Finance gets a month's revenue, one line per subscription. What does finance do with each line next? My guess: compares it with the figure booked at close, and books the difference as the restatement.

**Calls**
t18 (call): The E2E tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
t19 (call): The unit tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
t20 (call): The unit tests run on JUnit 5, because the session's pick: Spring Boot's default test runner.
t21 (call): Postgres runs for real in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
t22 (call): The card processor is stubbed in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
t23 (call): Invoicing and the support dashboard are not run in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
t24 (call): Consumer-side contract tests cover only the card-processor calls billing makes, because testing__contract#identify-what-you-use.
t25 (call): No compliance suite, because guidance/index.md, compliance-test-suites.
t26 (call): Each boundary gets one happy and one unhappy black-box scenario, because testing#budget-each-layer.
t27 (call): Support's history needs no approach to time in tests, because guidance/whole/time-in-tests.md, SKIP WHEN.
t28 (call): Which month a charge's revenue falls in is unit-tested with the times passed in as data, because time-in-tests#how-tests-get-times.
t29 (call): Finance's black-box tests use charges dated far from any month boundary, because time-in-tests#fixed-times-far-from-boundaries.
t30 (call): Revenue sums, month assignment and plan-name lookups are proven in unit tests, not through the entry point, because testing#push-tests-down.

Once you've answered these, I'll draft both happy paths for your approval and then move to the architecture questions.

## Turn 2 (owner)

t6: Approved. "Finance controller" is the right role.

t7: Finance will be able to produce the revenue for any past month from billing's own records, instead of relying only on the figures frozen at close.

t8: Keep all three.

t9: Another team owns each one. Invoicing and the support dashboard belong to two other teams in the company. They will change their code if given a few weeks.

t10:
- Customers change plan and cancel through billing's HTTP endpoints.
- The nightly charge run moves the next charge date and sets the status when a charge fails.
- Invoicing marks subscriptions past due or paid by writing the table directly.
- Support cancels, pauses and corrects plan or price in the dashboard, also by writing the table directly.

t11: Your call. Tell me what you pick and why.

t12: Your guess is right. They quote it to the customer, and they need to see who made the change and which charge it led to, so they can settle disputes and refund requests.

t13: Your call. Tell me what you pick and why.

t14: (b), recognised revenue spread over the service period. Months are cut in Stockholm time, because that is when finance closes.

t15: (c), both. Refunds and chargebacks from the processor change a closed month just as much as backdated changes do.

t16: Your call. Tell me what you pick and why.

t17: Yes. They compare each line with the figure booked at close and book the difference as the restatement.

t18–t30: Noted, these are your calls.

## Turn 3 (session)

Here is how I settled the three questions you handed back, and the happy path for support's history.

**Your three handed-back questions, settled**
t31 (call): Support reads the history through a billing endpoint that the dashboard calls, because boundary-communication#remove-back-doors.
t32 (call): The support epic's unhappy black-box scenario is a direct table write from invoicing that leaves no history entry, because the session's pick, owner deferred: a lost entry can never be rebuilt.
t33 (call): Finance rebuilds a month through an HTTP endpoint on billing that returns CSV, one line per subscription, because the session's pick, owner deferred: it opens in a spreadsheet, with no cluster access.
t34 (call): The history endpoint is `GET /subscriptions/{id}/history`, because the session's pick: it follows the subscription resource.

**Support history: happy path draft**

```gherkin
Scenario: a customer's plan change is kept in the subscription's history
  Given plan "Pro" priced 20.00
  And customer C
  And subscription S of C on plan "Basic" at 10.00, active
  When C changes S to plan "Pro" through billing's plan-change endpoint
  Then S's history has an entry from plan "Basic" at 10.00 to plan "Pro" at 20.00
  And that entry names C as who made the change
```

In the test, the history is read through `GET /subscriptions/{id}/history`, Postgres is real, and the card processor is stubbed.

**t35:** Do you approve this happy path draft? Strike or reword anything.

I'll draft the unhappy scenario (a direct write from invoicing that leaves no entry) once t36 is answered, because it has to say who made the change.

**t36:** Who made a change that arrives as a direct table write?
- Do invoicing and the dashboard connect to Postgres with their own database users, or with billing's?
- Does the dashboard know which support agent made the change?

My pick: until each team switches to billing's API, a direct write names the service (invoicing or the support dashboard) but not the agent. After the dashboard calls billing, the entry names the agent.

**t37:** For the charge a history entry led to, what does the support agent do next? Option (a): issue the refund themselves outside billing, for example in the processor's dashboard. Option (b): issue the refund through billing. I'd pick (a), since this goal is about seeing history, not refunding. If you choose (b), it's a new capability that needs its own epic.

**t38:** How does billing learn about refunds and chargebacks today? Option (a): the processor calls a webhook. Option (b): billing polls the processor. Option (c): billing doesn't learn about them at all. Your t15 answer needs these events in the history, so I need to know where they come from.

**Finance rebuild: questions before the happy path draft**

**t39:** How is a charge spread over its service period? Option (a): by day, so a month gets the period's days that fall in it. Option (b): equal monthly parts. I'd pick (a), because it handles periods that start mid-month without a special case.

**t40:** Which months does a refund or chargeback reduce? Option (a): the months whose service it covers, spread the same way as the charge, whenever it arrives. Option (b): the month it arrives in. Your t15 answer ("change a closed month") suggests (a), and that is my pick.

**t41:** Which unhappy path should finance's black-box pair test? The top two failures rank equally:
- **Data lost:** an erased customer's revenue disappears from the rebuilt month.
- **Data exposed:** an erased customer's personal data appears in the CSV.

I'd pick lost revenue, because requirement 6 says the history must still serve finance after erasure. Finance's CSV would also carry no personal data at all, only subscription ids.

## Turn 3 (owner)

t35: Approved, but use the new plan names (Starter for Basic, Team for Pro, prices unchanged) unless the scenario is deliberately about a pre-rename subscription.

t36: Invoicing and the dashboard each connect with their own database users. The dashboard knows which agent is logged in. Your pick stands: a direct write names the service, and once the dashboard calls billing, the entry names the agent.

t37: (a). The agent refunds outside billing, in the processor's dashboard.

t38: (a). The processor calls a webhook on billing.

t39: (a). Spread by day, with days and month boundaries counted in Stockholm time, since finance closes each month in Stockholm time.

t40: (a). A refund or chargeback reduces the months whose service it covers, spread the same way as the charge, whenever it arrives.

t41: Lost revenue. Agreed that finance's CSV carries only subscription ids and no personal data.

## Turn 4 (session)

Here are the remaining verification drafts. Plans use the new names (Starter, Team) unless a scenario is about a subscription from before the rename.

**Support history**

The happy path, updated for the rename as you asked in t35:

```gherkin
Scenario: a customer's plan change is kept in the subscription's history
  Given plan "Team" priced 20.00
  And customer C
  And subscription S of C on plan "Starter" at 10.00, active
  When C changes S to plan "Team" through billing's plan-change endpoint
  Then S's history has an entry from plan "Starter" at 10.00 to plan "Team" at 20.00
  And that entry names C as who made the change
```

The unhappy path. It tests the top failure from t32: a direct write that leaves no entry.

```gherkin
Scenario: a change invoicing writes directly to the table is kept
  Given subscription S on plan "Team" at 20.00, active
  When invoicing sets S's status to past_due by writing the subscriptions table directly
  Then S's history has an entry from status active to status past_due
  And that entry names invoicing as who made the change
```

In the test, invoicing's write is made with invoicing's own database user, as you said in t36.

**t42:** Do you approve the support unhappy path draft?

**Finance rebuild**

Both scenarios use one test charge: 365.00 for 365 days of service, so it is worth 1.00 per Stockholm day. March 2025 has 31 days, so it gets 31.00.

```gherkin
Scenario: a past month's recognised revenue is rebuilt
  Given subscription S on plan "Team"
  And a charge of 365.00 on S, made on 2025-01-15, for service from 2025-01-15 to 2026-01-14
  When the finance controller asks for the revenue of 2025-03
  Then the CSV has a line for S with revenue 31.00

Scenario: an erased customer's revenue stays in the month
  Given customer C
  And subscription S of C on plan "Team"
  And a charge of 365.00 on S, made on 2025-01-15, for service from 2025-01-15 to 2026-01-14
  And C has been erased under privacy law
  When the finance controller asks for the revenue of 2025-03
  Then the CSV has a line for S with revenue 31.00
```

How the tests get their data:
- The charge is stored data, dated years back with times at midday. That follows time-in-tests#how-tests-get-times step 2 and #fixed-times-far-from-boundaries, so the result is the same whatever day the test runs.
- The processor is stubbed. Postgres is real.

**t43:** Do you approve the finance pair? Change the amounts or dates if you'd rather the tests used real plan prices.

These are recorded in each epic's verification:
- Support quotes a history entry to the customer, using who made the change and which charge it led to, and refunds in the processor's dashboard (t12, t37).
- Finance compares each line with the figure booked at close and books the difference (t17).

Once you've approved t42 and t43, I'll send the architecture calls and questions in one message. Those include:
- erasure
- the processor webhook
- the 400,000-row migration and which rules a one-off script may skip
- the plan rename
- the stop switch
- how invoicing and the dashboard are moved off direct writes

## Turn 4 (owner)

t42: Approved. Invoicing's direct status write landing in history under invoicing's own name is exactly the failure I care about.

t43: Approved as drafted. The 365.00 test charge is fine, and the tests don't need real plan prices. Go ahead and send the architecture calls.

## Turn 5 (session)

The architecture phase comes next. Below are the decisions I'm treating as already settled by your answers or by a project rule (each with its source, correct any by its number), followed by the questions only you can answer. No story gets drafted until every question is answered.

The core shape: billing keeps a stored event for every change to a subscription. The `subscriptions` table becomes the current state, rebuilt from those events. Support's history and finance's revenue are both read from the events.

## Calls

**Capabilities**
t44 (call): Billing owns a capability for subscriptions and every change made to them, because domain-first-packaging#identify-domains.
t45 (call): That capability is named `subscription`, because "each customer's subscription is one row".
t46 (call): Support's history is part of `subscription` rather than a capability of its own, because "Every change to a subscription is kept".
t47 (call): Billing owns a capability for charges to the card processor, because domain-first-packaging#identify-domains.
t48 (call): That capability is named `charge`, because "Charges go to a card processor".
t49 (call): Refunds and chargebacks belong to `charge`, because the session's pick: they reverse a charge.
t50 (call): Billing owns a capability for revenue by month, because domain-first-packaging#identify-domains.
t51 (call): That capability is named `revenue`, because "Finance can rebuild the revenue for any past month".
t52 (call): Billing owns a capability for erasing a customer, because domain-first-packaging#identify-domains.
t53 (call): `revenue` reads charge and refund events through a coordinating layer and never imports `charge`, because domain-first-packaging#no-sibling-domain-imports.
t54 (call): Billing's source tree has one top-level package per capability, because structure-is-intent#tree-shows-boundaries.

**Compute and coordinate**
t55 (call): Every decision in this feature is a pure function of the data passed to it, kept apart from code that reads, writes or calls out, because compute-or-coordinate#logic-apart-from-collaborators.
t56 (call): Each coordinator receives its collaborators already set up and never builds them itself, because testing__unit#collaborators-received-set-up.

**Shared data**
t57 (call): The `subscriptions` table is data shared by billing, invoicing and the support dashboard, because boundary-communication#find-shared-data.
t58 (call): Only billing reads and writes the new event store, because boundary-communication#single-owner.
t59 (call): The event store, the projector (the process that rebuilds current state from the events) and the reactions are written for subscriptions alone, with no general event bus, because earned-abstraction#keep-duplication-under-three.
t60 (call): The event store is a table in billing's existing Postgres, because the session's pick: already wired, no new store.
t61 (call): The projector runs inside billing's existing service process, because the session's pick: no new deploy path.

**Order of steps (replay)**
t62 (call): A billing endpoint first stores the change's event, then waits until the projector has applied it, then answers, because design-for-replay#act-only-after-stored.
t63 (call): Billing's projector writes the `subscriptions` table from the stored events, because design-for-replay#state-only-from-projectors.
t64 (call): A stored event is never edited, and events are only ever removed by a tombstone event, because design-for-replay#events-unedited-tombstone-removal.
t65 (call): The charge run first stores a charge-due event, then calls the processor, then stores the outcome as its own event, because design-for-replay#act-only-after-stored.
t66 (call): A refund or chargeback arriving by webhook is stored as an event before anything acts on it, because design-for-replay#act-only-after-stored.
t67 (call): Each subscription's events carry a version number, and the store refuses a second event with the same version, because tenets/design-for-replay.md, Terms.
t68 (call): A webhook event keeps only the processor's id, the amount, the charge it reverses and the service period it covers, because scrub-on-entry#discard-unused-fields.
t69 (call): A webhook's acted-on fields are validated on entry, because scrub-on-entry#validate-at-boundary.
t70 (call): A brought-over subscription's history starts with one entry holding its state when it was brought over, because "No history is kept".

**Time**
t71 (call): Revenue counts days and months in Europe/Stockholm, because t39.
t72 (call): Every other time is computed and stored in UTC, because utc-computation#utc-unless-one-zone-matters.
t73 (call): The history endpoint returns times in UTC with the offset written out, leaving local time to the dashboard, because utc-computation#local-time-only-for-people.
t74 (call): A service period's start and end are calendar dates, not instants, because guidance/whole/utc-computation.md, MISAPPLICATIONS.

**Failures**
t75 (call): The processor client translates the processor's errors into billing's own "declined" and "unavailable", because failure-identity#translate-at-entry.
t76 (call): A change that loses the version race gets a 409 answer so that the caller retries, because failure-identity#give-failure-identity.

**Shipping and stopping**
t77 (call): Each story ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
t78 (call): Structural changes ship as commits separate from behaviour changes, because many-more-much-smaller-steps#mixed-structural-behavioral.
t79 (call): Schema changes only add, and nothing invoicing or the dashboard reads is removed or renamed while they still read it, because grow-dont-break#deprecate-external-contracts.
t80 (call): Billing's own subscription changes going through stored events sit behind a rollout flag, because flag-your-changes#decide-what-needs-flag.
t81 (call): The charge run going through stored events sits behind a rollout flag of its own, because flag-your-changes#decide-what-needs-flag.
t82 (call): The first flag is named `subscription_changes_from_events`, because flag-your-changes#name-and-classify-flag.
t83 (call): The second flag is named `charges_from_events`, because flag-your-changes#name-and-classify-flag.
t84 (call): Each flag is turned on first for billing's own test subscriptions, then for a widening share of subscriptions, because flag-your-changes#activate-progressively.
t85 (call): The new endpoints (history, revenue, the other teams' changes) have no flag, because flag-your-changes#decide-what-needs-flag.
t86 (call): Each flag is removed together with its old code path, in a change of its own, once it is fully on, because flag-your-changes#remove-rollout-flags.

**Signals**
t87 (call): An alert fires when the projector falls behind the newest stored event, because dont-fly-blind#no-failure-signals.
t88 (call): An alert fires when one subscription has two successful charges for the same charge date, because dont-fly-blind#no-failure-signals.
t89 (call): An alert fires when a webhook fails to be stored, because dont-fly-blind#no-failure-signals.
t90 (call): A daily check compares each subscription's row with the state its events produce, and alerts on any difference, because dont-fly-blind#no-failure-signals.

**Exports and records**
t91 (call): Each package exports only what its handlers or the coordinating layer call, because intentionally-public#default-unexported.
t92 (call): The history entry type is exported as `subscription.Change`, because domain-first-packaging#exports-extend-package-name.
t93 (call): A revenue CSV line is exported as `revenue.Line`, because domain-first-packaging#exports-extend-package-name.
t94 (call): The feature's reasoning is kept in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.

**Slicing**
t95 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
t96 (call): Support's history is cut into one vertical slice per source of change, because thin-vertical-slice#one-slice-not-split.
t97 (call): Finance's rebuild is cut into one vertical slice per kind of revenue movement, because thin-vertical-slice#one-slice-not-split.

## Questions

**t98: Direct writes during the transition.** Until invoicing and the dashboard call billing, their direct writes still have to land in the history. Billing's old write path, which is what runs when a flag is off, needs the same.
- (a) A Postgres trigger records an event in the same transaction for every write made by any database user other than billing's projector. The event names the database user, plus an actor that billing sets on its own transactions (customer C, the charge run).
- (b) Turn `subscriptions` into a view whose writes become events. This avoids the exception below, but it quietly changes what the other teams' writes do.
- (c) Change data capture, such as Debezium. This adds new infrastructure (a slice 0), and it can't see which database user made the write.

I'd pick (a). It breaks design-for-replay#act-only-after-stored and #state-only-from-projectors for those writes: the row changes first and the event is written after it. Under practicality-beats-purity#undocumented-deviation, that exception needs your agreement in your own words, with the reason, and it will be recorded in the design. Do you agree? If so, why?

**t99: Who owns subscription data.** My proposal:
- Billing becomes the single owner.
- Billing offers endpoints for invoicing (mark past due, mark paid) and for the dashboard (cancel, pause, correct plan or price, each naming the agent).
- Both teams move their reads and writes to billing's endpoints.
- Once each team has moved, billing revokes that team's database access (boundary-communication#remove-back-doors).

Is that the change you want to ask of the two teams? Also: do invoicing or the dashboard enforce rules of their own on these fields that billing doesn't? For example, the dashboard allowing a price that billing would refuse.

**t100: Card processor idempotency.** Does the processor accept an idempotency key on a charge? And which failures does the charge run retry today? My pick: key = subscription id + charge date. That key is the same whichever flag path is running, so stopping mid-run can't charge anyone twice. Timeouts and 5xx errors would be retried with the same key, and declines never retried.

**t101: Webhook acknowledgement.** What marks a webhook as handled for the processor? My pick: billing answers 2xx only after the event is stored. A redelivery whose processor id is already stored also gets a 2xx, and nothing new is stored. Does the processor retry on a non-2xx answer?

**t102: Webhook losses.** Please accept or reject each of these in your own words:
- (a) Someone deletes or edits a refund in the processor after billing stored it. Billing keeps what it stored, so the history and revenue no longer match the processor.
- (b) The processor stops retrying a webhook after some period while billing is down. That refund is then never stored. Does the processor do this, and over what period?
- (c) A rebuild never fetches a webhook again, because billing keeps what it needs. I see nothing lost here.

**t103: Processor timestamps.** Refund and chargeback webhooks may carry a time with the processor's own offset. Should history entries keep that offset beside the UTC instant (utc-computation#keep-offset-people-read)? My pick: no. Keep the UTC instant billing received it at, plus the processor's UTC time.

**t104: Erasure.**
- Which personal data does billing hold today?
- How does an erasure request reach billing?
- After erasure, what must be gone and what may stay?

My pick:
- Events carry no personal data, only customer and subscription ids.
- Erasure stores a tombstone that removes the customer's personal data and the link from customer id to the person.
- Support's history then shows "erased customer" as who made a change.
- Amounts, dates, plans and subscription ids stay for finance, if your legal and finance rules on keeping records allow that.

**t105: Name of the erasure capability.**
- `erasure`: stresses the act the law requires. Misleads by suggesting everything is deleted, finance's data included.
- `privacy`: stresses the legal area. Misleads by being broad enough to collect consent, exports and more.
- `forgetting`: stresses the right to be forgotten. Misleads by being informal and vague about what is kept.
- `dataprotection`: names the law's own field. Misleads by being long and as broad as `privacy`.

I'd recommend `erasure` (domain-first-packaging#name-for-domain): it names the one job and nothing else.

**t106: Plan rename.** Does the subscription row hold the plan's name or an id into a plan table? Who owns the plan list? For history entries from before the rename, should support see:
- (a) the name at the time ("Basic"),
- (b) the current name ("Starter"), or
- (c) both ("Basic, now Starter")?

My pick: events keep a stable plan id plus the name at the time, and support sees (c).

**t107: Months before go-live.** Billing has no charge records from before this ships. How far back must finance be able to rebuild?
- (a) Only from go-live onward.
- (b) Import past charges and refunds from the processor as events, if they carry the subscription id.
- (c) Import them from invoicing's records.

I'd pick (b). This choice decides whether "any past month" holds.

**t108: A charge's service period.** Does a charge pay for the days from its charge date to the day before the next charge date? That's my pick.

**t109: Backdated corrections.** When support corrects a plan or price back in time, how does revenue change?
- (a) The correction carries an effective date, and revenue for each day from that date uses the corrected price, even before any money moves.
- (b) Revenue moves only through the refund or extra charge that settles the correction.

I'd pick (b), so that a month's revenue never differs from money actually charged and refunded. Your t15 answer may point to (a).

**t110: The quick one-off migration.** Which usual rules may the script skip?
- My pick for what it skips: the black-box pair and unit tests. Instead, its result is checked by a query showing that each of the 400,000 rows has exactly one brought-over entry that matches the row.
- What it keeps: one write for all events, a dry run that reports counts, and a rerun that skips subscriptions already brought over.
- If some rows fail the checks (for example, no price), should the whole run be refused, or should the valid rows be saved and the rest reported (scrub-on-entry#validate-at-boundary)?

**t111: Flags.** Does the company have a flag service billing can read? If not, my pick is a flag table in billing's database that an operator flips without a deploy. And when is each flag removed? My pick: after a full month fully on with no alert.

## Turn 5 (owner)

t98: Yes, I agree to the exception. Invoicing and the dashboard need a few weeks to move, and every change still has to land in the history until then. It's temporary and ends once both teams call billing. Which mechanism you use is your call; tell me what you pick and why.

t99: Yes, that's the change I want to ask of both teams. They own their code and will make the change if given a few weeks. As far as I know, neither enforces rules of its own on these fields; billing's rules are the ones that count.

t100: Yes, the processor accepts an idempotency key on a charge. Today the charge run retries timeouts only and never retries declines. The key and retry policy are your call; tell me what you pick and why. The fixed rule is that a charge never goes out twice, on either flag path.

t101: Yes, the processor retries on a non-2xx answer. How billing acknowledges is your call; tell me what you pick and why.

t102: (a) Accepted. Edits on the processor side are rare, and finance reconciles against the processor statement anyway. (b) The processor retries for 3 days and then stops. I accept that risk, because billing being down for more than 3 days is an incident we'd handle by hand. (c) Agreed, nothing is lost.

t103: Your call; tell me what you pick and why.

t104: Billing holds the customer's name, email and card reference. Erasure requests come in through support, who raise them from the dashboard. The name, email and card reference must go. Amounts and dates must stay for the books, kept under an anonymous id. Your pick matches that.

t105: Your call; tell me what you pick and why.

t106: The row holds the plan's name as text. Billing owns the plan list. The renames are Basic to Starter and Pro to Team, with prices unchanged. Support should see (c), "Basic, now Starter".

t107: (b). Import past charges and refunds from the processor; they carry the subscription id in their metadata. "Any past month" means as far back as the processor holds.

t108: Yes.

t109: (b). A month's revenue must match money actually charged and refunded.

t110: Skipping the usual tests is fine, as long as the result is checked against the old rows, as you describe. Save the valid rows and report the rest, so we can fix those and rerun.

t111: There's no company flag service. How flags are stored is your call; tell me what you pick and why. A full month fully on with no alert before removal is fine, as long as that month includes a finance month close.

## Turn 6 (session)

Thanks. Below, I've settled the questions you handed back to me, with a short reason for each. Your answers also raised three new questions, which I need answered before I draft the stories.

## Questions you handed back
t112 (call): Direct writes from invoicing and the dashboard are captured by a Postgres trigger that stores an event inside the writer's own transaction, naming its database user, because the session's pick, owner deferred: no new infrastructure, and it names the writer.
t113 (call): Billing's old write path, which runs when a flag is off, sets the actor (customer C, the charge run) on its transaction so the trigger can record who made the change, because the session's pick, owner deferred: history still names who after a stop.
t114 (call): Every charge on both flag paths uses subscription id plus charge date as its idempotency key, because "a charge never goes out twice, on either flag path".
t115 (call): Timeouts and processor-unavailable errors are retried with the same key, and declines never are, because the session's pick, owner deferred: the key makes a retry safe.
t116 (call): Billing answers a webhook with 2xx only after its event is stored, and a redelivered processor id is answered with 2xx without storing anything new, because design-for-replay#act-only-after-stored.
t117 (call): Entries keep no processor offset, only the UTC time billing received the webhook and the processor's time converted to UTC, because the session's pick, owner deferred: nobody reads the processor's clock.
t118 (call): The erasure capability is named `erasure`, because the session's pick, owner deferred: it names the one job.
t119 (call): Flags live in a table in billing's database, read on every request and every charge and flipped by an operator without a deploy, because the session's pick, owner deferred: no flag service exists.

## Settled by your answers
t120 (call): Billing is the single owner of subscription data, because t99.
t121 (call): Billing revokes each team's database access once that team has moved to billing's endpoints, because boundary-communication#remove-back-doors.
t122 (call): Billing owns a capability for the plan list, because t106.
t123 (call): That capability is named `plan`, because "Plans are being renamed".
t124 (call): Events keep a stable plan id as well as the plan's name at the time, because the session's pick: names change, ids don't.
t125 (call): Support sees a renamed plan as "Basic, now Starter", because t106.
t126 (call): An erasure request reaches billing through an endpoint the dashboard calls, because t99.
t127 (call): Erasure removes the name, email and card reference, and keeps amounts and dates under an anonymous id, because t104.
t128 (call): The migration saves the valid rows and reports the rest for a rerun, because t110.
t129 (call): The migration skips the usual tests and is checked instead by comparing every brought-over entry against its old row, because t110.
t130 (call): Past charges and refunds are imported from the processor and matched to subscriptions by the id in their metadata, because t107.
t131 (call): A charge pays for the days from its charge date to the day before the next charge date, because t108.
t132 (call): A correction changes revenue only through the refund or extra charge that settles it, because t109.
t133 (call): A flag is removed after a full month fully on with no alert, and that month must include a finance month close, because t111.
t134 (call): Support's slice 1 is the changes invoicing and the dashboard write directly, because t42.
t135 (call): Finance's slice 1 is charges spread over their service days, because the session's pick: refunds reverse charges.

## New questions

**t136: The processor import, acknowledgement.** Does the import change or mark anything in the processor? My pick is no: the import marks nothing there, and an imported charge counts as handled once its event, naming the processor's charge id, is stored.

**t137: The processor import, what billing keeps.** The project rule is to keep no copy when the other system holds the record and can return it by its id. Under that rule, an imported charge's event keeps:
- the processor's charge id
- the subscription id
- the service period billing works out

A rebuild of a month from before go-live would then fetch amounts from the processor by id. I recommend this. Charges made after go-live store their amount as billing's own fact, so they don't depend on the processor. If you don't accept the losses in t138, the design changes so that imported amounts are copied in.

**t138: The processor import, losses.** Please accept or reject each in your own words:
- (a) Someone deletes or edits an old charge in the processor. A rebuild then shows what the processor holds now.
- (b) The processor drops old charges after some retention period. Months older than that can no longer be rebuilt. Does it drop them, and after how long?
- (c) A charge is gone when a rebuild fetches it. My pick: that month's rebuild is refused, listing the missing charge ids, rather than returning a short total.

**t139: The rename and the column other teams read.** `subscriptions.plan` holds the name as text, and invoicing and the dashboard read it.
- (a) After the rename, existing rows show "Starter" in that column. You agree the date with both teams.
- (b) The column keeps "Basic" until both teams have moved to billing's endpoints, and a new column carries the current name.

I'd pick (a), because the rename is meant to show everywhere. Also: who performs the rename? My pick is an operator command in billing that stores one "plan renamed" event per plan.

## Turn 6 (owner)

t136: Agreed, the import changes nothing in the processor, and an imported charge counts as handled once its event is stored.

t137: Accepted. Imported charges keep only the processor's charge id, the subscription id and the service period, and amounts are fetched by id on a rebuild.

t138: (a) Accepted: a rebuild shows what the processor holds now. (b) I don't know of any retention limit at our processor. If one exists, I accept that months older than it can't be rebuilt. (c) Accepted: refuse that month's rebuild and list the missing charge ids. Never return a short total.

t139: (a): existing rows show "Starter" and "Team". The invoicing and dashboard teams need a few weeks' notice, and I'll agree the date with them. An operator in billing performs the rename, and your operator-command approach is fine.

## Turn 7 (session)

Every architecture item now has an answer, and you'll find its source next to each one in the design. Before I write the file I need three more answers (t146 to t148). Here are the remaining calls and the story set I'll write.

## Calls
t140 (call): The charge run takes the date it charges for as an input, because time-in-tests#controlled-clock-as-collaborator.
t141 (call): The rename, the migration and the import of past charges are commands in billing's own executable, run in billing's pod, because the session's pick: no new deploy path.
t142 (call): Billing offers `GET /subscriptions/{id}` for the other teams' reads of current state, because t99.
t143 (call): A history entry names who made the change by kind and id, because t12.
t144 (call): Every billing endpoint returns errors as JSON with an `error` identity and a `detail` message, because the session's pick: one shape for every endpoint.
t145 (call): Each slice is kept to about 250 changed lines, because thin-vertical-slice#one-slice-not-split.

## Questions
**t146: Rounding.** If a charge is spread by day, its months will not always come to whole cents. For example, 20.00 over 31 days. Which do you want?
- (a) Round each month to cents and put the leftover cents on the last month, so the months always add up to the charge exactly.
- (b) Round each month on its own and accept that the total can be a cent off.

I'd pick (a), because finance compares totals against money actually charged.

**t147: The import of past charges.** Can this one-off import skip the usual tests, the way the migration does (t110)? My pick is yes. Its result would be checked instead by comparing each imported month's total with the processor's statement for that month.

**t148: The file.** What should the file be called, and where should it go? My pick is `docs/subscription-history-and-revenue.md`.

## The story set I'll write
**Epic A: support's subscription history**
1. Keep the changes invoicing and the dashboard write directly. Slice 1, the walking skeleton.
2. Keep a customer's own changes, naming the customer. Uses the `subscription_changes_from_events` flag and covers it both on and off. Depends on 1.
3. Keep the charge run's changes along with the charge each one led to. Uses the `charges_from_events` flag and covers the idempotency key and retries. Depends on 2.
4. Keep refunds and chargebacks from the processor. Covers the webhook. Depends on 3.
5. Show a renamed plan as it was called then and now. Depends on 2.
6. Bring over the 400,000 existing subscriptions. Depends on 1.
7. Let invoicing mark a subscription past due or paid through billing. Depends on 2.
8. Let support cancel, pause or correct through billing, naming the agent. Depends on 7, because both change the same write path.
9. Let the other teams read a subscription's current state from billing. Depends on 1.
10. Refuse direct table access once both teams have moved. Depends on 7, 8 and 9.
11. Remove the `subscription_changes_from_events` flag and its old path. A structural change, after a month that includes a finance month close.
12. Remove the `charges_from_events` flag and its old path. Structural, on the same condition.

**Epic B: finance's monthly revenue rebuild**
1. Rebuild a month's revenue from billing's charges. Slice 1. Depends on A3.
2. Reduce the months a refund or chargeback covers. Depends on A4 and B1.
3. Rebuild months before go-live from the processor's records. Depends on B1.
4. Erase a customer while keeping their revenue for the books. Depends on B1 and A2.

Two things to flag:
- The skill asks me to run workflow:feedback before showing the stories. That skill isn't available in this session, so its counts line is missing here.
- Neither the code nor your answers say which status the charge run sets after a decline. So the stories check the charge entry and who made it, and leave the status as it is today.

Once you've answered t146 to t148, I'll write the full design and stories to that file. You can then review them before anything is treated as final.

## Turn 7 (owner)

t146: (a). Put the leftover cents on the last month, so the months always add up exactly to what was charged.

t147: Yes, the import of past charges can skip the usual tests. Each imported month's total must match the processor's statement for that month.

t148: Keep the design and stories in one markdown file. The name and location are your call; tell me what you pick and why.

## Turn 8 (session)

I've written the design and all 16 stories to `docs/subscription-history-and-revenue.md`. Each design decision records what was decided and who decided it: the strategy step it rests on, your answer and thread number, or my pick where you handed the choice back. No code was available, so every fact about the current system comes from your answers. I couldn't load the workflow:feedback skill in this session, so that review hasn't been run and its counts line is missing.

**Calls made while writing**
t149 (call): The file is `docs/subscription-history-and-revenue.md`, because the session's pick, owner deferred: one file, named for both epics.
t150 (call): The invoicing and dashboard teams supply contract tests for billing's endpoints, and those tests run in billing's suite, because testing__contract#collect-consumer-contracts.
t151 (call): Every month except the last is rounded half up to cents, because the session's pick: the usual cent rounding.
t152 (call): A rebuild refused for missing charges answers 409 `charges_missing`, because the session's pick: the processor's state conflicts with the request.

**What's in the file**
- **The design, shared by both epics.** It includes:
  - the trigger exception you agreed in t98, recorded with your reason and with the stories where it ends (A10, A11);
  - the waivers of the usual tests for the migration (t110) and for the import of past charges (t147), each with how its result is checked instead;
  - your words accepting each loss on the webhook (t102) and the import (t138).
- **Epic A, support's history: 12 stories.** A1 is the walking skeleton, covering direct writes from invoicing and the dashboard. A11 and A12 remove the two flags once each has been fully on for a month that includes a finance close.
- **Epic B, finance's rebuild: 4 stories.** B1 is the walking skeleton. B4 erases a customer and holds your approved unhappy path.
- **What stopping does (requirement 8).** It is covered by flag-off scenarios in A2 and A3. With a flag off, billing writes in place as today, the trigger still records who made each change, and every charge keeps the same idempotency key. No charge can go out twice.

**Two gaps I found while writing.** Two stories each leave one point marked as waiting until you answer:

**t153:** Some imported processor charges may have no subscription id in their metadata. What should happen to them? Option (a): report them and import the rest, as the migration does (t110). Option (b): refuse the whole import. I'd pick (a). This affects B3.

**t154:** When a customer is erased, should billing also ask the processor to delete the customer's stored card? Or does deleting billing's card reference meet your rule? I'd pick deleting billing's reference only, because erasure at the processor is the processor's own process. This affects B4.

**Assumption to check:** the status values in the scenarios (`past_due`, `paid`, `cancelled`, `paused`) are spellings I used in this session. A1 tells the implementer to use the table's own spellings.

**t155:** Do you approve the stories as written? Name any story or line by its number to change it.

## Turn 8 (owner)

t153: (a). Report the charges with no subscription id and import the rest, the same as the migration does. Finance and I will review that report by hand.

t154: Deleting billing's card reference meets my rule. The processor's own erasure stays with the processor.

t155: Approved as written.

## Turn 9 (session)

The design and the 16 stories you approved are final in `docs/subscription-history-and-revenue.md`.

I added your last two answers:

- **t153 (import, story B3):**
  - A charge with no subscription id in its metadata is now reported and left out, and the rest are imported. Finance and you review that report by hand.
  - B3 has a new scenario for this, and the design's import section records the decision as yours.
- **t154 (erasure, story B4):**
  - Billing deletes only its own card reference and asks nothing of the processor.
  - That is now an out-of-scope line in B4 and a line in the design's erasure section, both credited to you.

Nothing in the file is waiting on an answer now.

When the work starts, check three things:

- **Status spellings:** the scenarios use `past_due`, `paid`, `cancelled` and `paused`, which were my spellings, not the table's. A1 tells the implementer to use the table's real values.
- **Two flags:** A11 and A12, which remove the flags, can only land once each flag has been fully on for a month that includes a finance month close.
- **Timing with the other teams:** the plan rename (A5) and cutting off direct table access (A10) both depend on dates you agree with the invoicing and dashboard teams.

The file is plain markdown and nothing has been put into a story tracker. If you use beads, each story maps onto a bead with its dependencies.

## Turn 9 (owner)

DONE

