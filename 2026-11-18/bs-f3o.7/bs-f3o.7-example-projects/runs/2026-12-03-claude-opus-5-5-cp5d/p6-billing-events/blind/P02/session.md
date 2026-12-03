# Session P02

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm starting with the Goal phase. The working directory has no code I can read, so first I need to know where the service is:

**t1:** Where is the billing service's code (and, if you can share them, the invoicing and support dashboard repos)? I'll read it to find the subscriptions table, its entry points and the charge job before asking anything the code can answer.

**Goal.** Your list asks for two things that each stand on their own reason: support seeing what happened, and finance rebuilding past revenue. Items 3 to 8 (migration, the other services keep working, the rename, erasure, correct charges, being able to stop the change) read as checks on those capabilities, not separate features. My drafts:

**t2:** Epic A sentence. Here is my draft:
> As a support agent, I need every change to a customer's subscription kept, so that I can tell the customer what happened to it.

Is that the right actor and the right reason? If support wants it for another reason (for example settling disputes, or answering chargebacks), say which. That reason becomes the outcome.

**t3:** Epic B sentence. Here is my draft:
> As a finance analyst, I need the revenue for any past month rebuilt from the subscriptions, so that I can close or restate that month.

Which role in finance does this, and what do they do with the rebuilt number: close the month, restate it, audit it, or something else? If it's more than one, which matters most?

**t4:** Should Epic B be its own epic in the same file (my pick), or is it one capability together with Epic A, i.e. finance would not want it without the full history?

**t5:** Out of scope. I'd propose these lines. Strike, keep or add:
- No change to how prices, proration or discounts are calculated.
- No new pricing plans. The rename changes names only.
- No reporting UI for finance beyond producing the month's revenue.
- No change to when a charge is due or how often it is retried.

**t6 (exit test):** In one sentence, what is true after this ships that is not true today?

## Turn 1 (owner)

t1: The code isn't available to you in this session. Work from the prompt and my answers. Invoicing and the support dashboard belong to two other teams, who will change their code if given a few weeks.

t2: Yes, a support agent, so they can tell the customer what happened, including when a customer disputes a charge.

t3: The finance accountant who closes each month, which is done in Stockholm time. Closing the month matters most. Restating a past month is second.

t4: Its own epic in the same file.

t5: Keep all four. One addition: the plan rename is Basic to Starter and Pro to Team, with prices unchanged.

t6: Every change to every subscription is kept, so support can see what happened and finance can rebuild any past month's revenue, while charges stay correct and erased customers stay erased.

## Turn 2 (session)

The Goal is settled. Epic A: *As a support agent, I need every change to a customer's subscription kept, so that I can tell the customer what happened to it.* Epic B: *As the accountant who closes each month, I need any past month's revenue rebuilt, so that I can close the month.* Out of scope: your four lines from t5, plus the rename Basic→Starter and Pro→Team with prices unchanged.

The work builds code, so the architecture phase runs after this one. This is Verification: how we'll know it works. These follow from the prompt or the strategies:

- t7 (call): The black-box tests run the service's own Postgres for real and stub the card processor, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): Invoicing and the support dashboard are not run in the black-box tests, and the tests act in their place, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): The card processor calls we make are pinned by consumer contract tests against its stub, because testing__contract#tests-against-stub.
- t10 (call): No shared compliance suite, because compliance-test-suites, index entry (one implementation, no stateful double).
- t11 (call): The E2E tests are written in Kotlin, because the prompt says "written in Kotlin with Spring and Postgres".
- t12 (call): Unit tests run in Kotlin on JUnit 5, because the session's pick: Spring's default test runner.
- t13 (call): Black-box tests run Postgres in Testcontainers, because the session's pick: real Postgres per test run.
- t14 (call): Which month a charge's revenue falls in is tested with the times passed in as data, because time-in-tests#how-tests-get-times.
- t15 (call): Black-box test data is dated far from every month boundary, because time-in-tests#fixed-times-far-from-boundaries.
- t16 (call): Rules shown as tables, like month assignment and plan names, are proven in unit tests, because testing#push-tests-down.
- t17 (call): Each epic gets one happy and one unhappy black-box scenario per boundary, because testing#budget-each-layer.
- t18 (call): Epic B's unhappy path is an erased customer's revenue dropping out of a month, because testing__black-box-integration#one-happy-one-unhappy; not a charge in the wrong month: wrong result ranks lower.

Questions:

**t19:** How does a support agent see a subscription's history?
- (a) A new history endpoint on our service, which the support dashboard team calls and displays. This is my pick.
- (b) The dashboard reads a history table directly.
- (c) A page served by our own service.

**t20:** Epic A's unhappy path. The top two failures both rank as "data lost or exposed":
- (a) A change that invoicing or the dashboard writes straight to the table is missing from the history, so support tells the customer the wrong story.
- (b) An erased customer's personal data still shows in the history.

My pick is (a): it is the core failure of this capability, and erasure gets its own story either way. Which do you want?

**t21:** What does the support agent do with a history entry next? My guess: they read it to the customer, and in a dispute they match it to the disputed charge.

**t22:** Do the processor's charge attempts and their outcomes appear in a subscription's history, alongside plan, price, status and date changes? My pick is yes, since disputes are about charges. Are there refunds too?

**t23:** What is "revenue for a month"?
- (a) Charges the processor captured in that month (Stockholm time), less refunds in that month. This is my pick.
- (b) Recognised revenue: each charge spread over the days of the service period it pays for.

**t24:** What does the accountant do with the month's revenue next? My guess: they check a total per plan against the ledger and book it. That would mean the output is the per-plan totals plus one line per charge, exportable as CSV.

**t25:** When restating: if a refund or correction lands after a month closed, what should rebuilding that month give?
- (a) The month as known now.
- (b) The month as known on a date the accountant gives, which defaults to today. This is my pick, because it reproduces both the figure that was closed and the corrected one.

**t26:** When a customer is erased, what is removed from their subscription's history and what stays? My pick: the link to the customer, plus anything naming them or their card, is removed. The subscription id, plans, prices, charge amounts and dates stay, so finance's totals don't change. Support would see the history as belonging to an erased customer.

## Turn 2 (owner)

t19: (a). The dashboard team can take on calling a new endpoint if they get a few weeks' notice.

t20: (a). Erasure gets its own story.

t21: Yes. They read it to the customer, and in a dispute they match it to the disputed charge.

t22: Yes, show charge attempts and their outcomes in the history. Yes, there are refunds, and they belong there too.

t23: (a). Captured charges less refunds, by month in Stockholm time, since that's when finance closes.

t24: Yes. Per-plan totals plus one line per charge, exportable as CSV.

t25: (b). Use the "as known on" date, defaulting to today.

t26: Agreed. The customer's name, email and card reference must go. Amounts and dates stay for the books, kept under an anonymous id.

## Turn 3 (session)

Thanks. Below are the happy and unhappy drafts for both epics for you to approve, plus three questions that came out of your answers.

These calls follow from your answers:

- t27 (call): Support reads history through a new history endpoint on our service, `GET /subscriptions/{id}/history`, because t19.
- t28 (call): Finance gets a month's revenue from a new endpoint, `GET /revenue/{month}?asKnownOn={date}`, which returns CSV, because t24.
- t29 (call): `asKnownOn` defaults to today, because t25.
- t30 (call): The revenue month is the calendar month in Stockholm time, because t23.

**t31:** How do subscriptions change through our own service today? Is there an HTTP API for starting a subscription, changing its plan and cancelling? What starts the charge run (a scheduler, a cron job in Kubernetes, something else), and does it take an "as of" date? The black-box tests will build the Given states through these entry points, so I need to name them.

**t32:** Plan names across the rename. My pick:
- Each history entry shows the name the plan had when the entry was made. A change made in May reads "Pro".
- Revenue groups by plan under its current name, so a month that spans the rename gives one "Team" total.

Do you want that, or something else, such as history showing both names ("Pro, now Team")?

**t33:** Should each history entry say what made the change: our service, invoicing, or the support dashboard? My pick is yes, the source system only. Direct table writes don't say which agent made them.

**t34:** Do you approve these four scenarios as the definition of done? They are the tests written first.

```gherkin
# Epic A, happy
Scenario: support reads what happened to a subscription
  Given subscription S started on plan "Team" at 199.00 on 2026-03-10
  And S changed to plan "Starter" at 99.00 on 2026-05-10
  And a charge of 99.00 captured for S on 2026-06-10
  And a refund of 99.00 for S on 2026-06-12
  When the support agent asks for S's history
  Then the history lists, oldest first:
    | on         | what            | plan      | amount |
    | 2026-03-10 | started         | "Team"    | 199.00 |
    | 2026-05-10 | plan changed    | "Starter" | 99.00  |
    | 2026-06-10 | charge captured | "Starter" | 99.00  |
    | 2026-06-12 | refunded        | "Starter" | 99.00  |

# Epic A, unhappy (t20 a)
Scenario: a change invoicing writes straight to the table is kept
  Given subscription S on plan "Team" with status active
  When invoicing sets S's status to cancelled by writing to the subscriptions table
  Then S's history ends with a status change from active to cancelled
```

```gherkin
# Epic B, happy
Scenario: the accountant rebuilds a closed month
  Given a charge of 199.00 captured for subscription S1 on plan "Team" on 2026-10-15
  And a charge of 99.00 captured for subscription S2 on plan "Starter" on 2026-10-16
  And a refund of 99.00 for S2 on 2026-10-20
  When the accountant asks for the revenue for 2026-10
  Then the CSV's total for "Team" is 199.00
  And the CSV's total for "Starter" is 0.00
  And the CSV has one line each for the two charges and the refund

# Epic B, unhappy (t18)
Scenario: an erased customer's revenue stays in the month
  Given a charge of 199.00 captured for subscription S of customer C on plan "Team" on 2026-10-15
  And C erased on 2026-11-20
  When the accountant asks for the revenue for 2026-10
  Then the CSV's total for "Team" is 199.00
  And the line for that charge names an anonymous id, not C
```

Each CSV line would carry: date, subscription id, customer (the customer id, or the anonymous id after erasure), plan, kind (charge or refund) and amount. Each plan's total is a line of its own.

## Turn 3 (owner)

t31: Yes, our service has an HTTP API to start a subscription, change its plan and cancel it. The charge run is a nightly Kubernetes CronJob that charges whatever is due "today", and it takes no as-of date. Name the endpoints and job as you find them in the code.

t32: Yes, take your pick. History shows the name the plan had at the time, and revenue groups under the current name (Basic→Starter, Pro→Team, prices unchanged).

t33: Yes, record the source system only.

t34: Approved, with one fix. Epic A happy uses "Team" and "Starter" in March and May. Under t32 those entries should read "Pro" and "Basic" if they were made before the rename. Either move the dates after the rename or show the old names.

## Turn 4 (session)

Phase 2 is done: the drafts are approved, with the history scenario using the old names. Next is the architecture. Calls first; correct any of them by number. Then the questions this phase needs answered.

**Verification**
- t35 (call): Epic A's happy path shows "Pro" and "Basic" for the March and May entries, made before the rename, because t34.
- t36 (call): Black-box tests that need past-dated changes or charges build them as stored events before the service starts, because time-in-tests#how-tests-get-times.
- t37 (call): Which subscriptions the nightly run charges is tested with "today" passed in as data, because time-in-tests#clock-in-coordination-only.
- t38 (call): Endpoints and the job are named as the implementer finds them in the code, because t31.

**Capabilities and structure**
- t39 (call): The capabilities are subscriptions, charges, revenue and plans, because domain-first-packaging#identify-domains.
- t40 (call): The subscriptions capability is named `subscriptions`, because the prompt says "each customer's subscription is one row".
- t41 (call): The charges capability is named `charges`, because the prompt says "Charges go to a card processor".
- t42 (call): The revenue capability is named `revenue`, because the prompt says "rebuild the revenue for any past month".
- t43 (call): The plans capability is named `plans`, because the prompt says "Plans are being renamed".
- t44 (call): Each capability is a top-level package, because structure-is-intent#tree-shows-boundaries.
- t45 (call): The capabilities never import one another, and the controllers and the charge job coordinate between them, because domain-first-packaging#no-sibling-domain-imports.
- t46 (call): `subscriptions.Change` is the stored event that changed a subscription, because domain-first-packaging#exports-extend-package-name.
- t47 (call): `charges.Attempt` is one charge attempt and its outcome, because domain-first-packaging#exports-extend-package-name.
- t48 (call): `revenue.Month` is one month's lines and per-plan totals, because domain-first-packaging#exports-extend-package-name.
- t49 (call): `plans.Catalog` holds each plan's id and its names over time, because domain-first-packaging#exports-extend-package-name.
- t50 (call): Each package exports only what the controllers and the charge job call, because intentionally-public#default-unexported.
- t51 (call): Every decision on data is a pure function given state and the time, and the controllers, projector, charge job and processor reaction only coordinate, because compute-or-coordinate#logic-apart-from-collaborators.
- t52 (call): Coordinators receive their collaborators already set up, because testing__unit#collaborators-received-set-up.

**Shared data and the write path**
- t53 (call): The subscriptions table is shared data, read and written by our service, invoicing and the support dashboard, because boundary-communication#find-shared-data.
- t54 (call): The `subscriptions` capability owns subscriptions, because boundary-communication#single-owner.
- t55 (call): A change request is checked, then stored as an event in a Postgres `subscription_events` table before anything acts on it, because design-for-replay#act-only-after-stored.
- t56 (call): A projector then writes the subscriptions row, keeping its present columns, because design-for-replay#state-only-from-projectors.
- t57 (call): The API answers after the projector's checkpoint passes the event, because tenets/design-for-replay.md, Terms.
- t58 (call): The store refuses a second event at the same subscription version, and the caller gets 409, because the session's pick: optimistic concurrency per subscription.
- t59 (call): One projector runs at a time and holds a Postgres advisory lock, because the session's pick: Postgres is already wired.
- t60 (call): The charge job stores a "charge requested" event for each due subscription before calling the processor, because design-for-replay#act-only-after-stored.
- t61 (call): The processor's outcome is stored as its own event before the next charge date moves, because design-for-replay#act-only-after-stored.
- t62 (call): A rebuild runs only the projector and never the charge reaction, because design-for-replay#outside-effect-once-per-event.
- t63 (call): Erasure removes stored data only through a tombstone event, because design-for-replay#events-unedited-tombstone-removal.
- t64 (call): History for an existing subscription starts with one "imported" entry holding its state at import, because the prompt says "No history is kept".
- t65 (call): The import's events for one run are stored in one write, because tenets/design-for-replay.md, Many records at once.
- t66 (call): The history endpoint runs the support dashboard team's consumer contract, because testing__contract#run-contracts-against-implementation.
- t67 (call): The new endpoints use the existing API's authentication, because t31.
- t68 (call): Revenue's CSV writing is not shared with other exports, because earned-abstraction#keep-duplication-under-three.

**Clock**
- t69 (call): Every instant is stored in UTC, because utc-computation#convert-to-utc-on-entry.
- t70 (call): The revenue computation takes Europe/Stockholm as its zone input, because t23.
- t71 (call): The API returns times in UTC with the offset written out, and the dashboard shows them in local time, because utc-computation#local-time-only-for-people.
- t72 (call): Revenue month tests use instants that fall on different dates in UTC and Stockholm, east and west, because utc-computation#test-east-and-west.
- t73 (call): A month that has not ended is answered with what is known so far, because t25.

**Failures**
- t74 (call): The processor client turns the processor's errors into Declined and Unavailable, because failure-identity#translate-at-entry.
- t75 (call): The API answers 404 for an unknown subscription, 409 for a version conflict and 400 for a refused change, because failure-identity#give-failure-identity.

**Rollout, rollback and signals**
- t76 (call): Each slice ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t77 (call): Structural moves are stories of their own, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t78 (call): Our service's event-first writes, from its API and the charge job, are behind a code-level flag, because flag-your-changes#decide-what-needs-flag.
- t79 (call): The history and revenue endpoints have no flag, because flag-your-changes#decide-what-needs-flag; new endpoints are opt-in.
- t80 (call): The flag is `subscription_writes_from_events`, a rollout flag, because flag-your-changes#name-and-classify-flag.
- t81 (call): The flag is turned on for a growing share of subscriptions, internal test subscriptions first, because flag-your-changes#activate-progressively.
- t82 (call): With the flag off, our service writes the row in place as it does today, because flag-your-changes#wire-behind-flag-off.
- t83 (call): The flag and the in-place path are removed in their own change once fully on, because flag-your-changes#remove-rollout-flags.
- t84 (call): An alert fires when the projector's checkpoint lags the newest event, because dont-fly-blind#no-failure-signals.
- t85 (call): During rollout, a nightly check counts rows that differ from a rebuild of their events and alerts on any, because dont-fly-blind#no-failure-signals.
- t86 (call): A charge request with no stored outcome after the run is counted and alerted, because dont-fly-blind#no-failure-signals.
- t87 (call): No signal counts events stored, because dont-fly-blind#vanity-metrics.
- t88 (call): The feature's reasoning lives in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.
- t89 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero; Postgres, Spring and the CronJob already run.

How the feature is cut into slices waits on your answers below.

**Questions**

**t90:** Does this feature change anything in invoicing and the support dashboard? Options:
- (a) We offer endpoints for what they read and write today. They move to those within your few weeks, then their table access is revoked. This is my pick, per boundary-communication#remove-back-doors.
- (b) Writes move to endpoints, and reading the table stays as a published contract.
- (c) Nothing changes there.

**t91:** Until they move, their direct writes keep working only if a Postgres trigger on the subscriptions table records each write as an event, with its source. With the flag off, the trigger would also record our own in-place writes. This breaks design-for-replay#state-only-from-projectors: the row changes before the event exists. What it gains: the other services keep working with no change, and nothing goes unrecorded. Do you accept that exception for the transition? If you do, why, in your words? practicality-beats-purity asks for the reason to be recorded.

**t92:** Do invoicing and the dashboard connect to Postgres as database users of their own? The trigger needs that to tell the sources apart.

**t93:** Does the card processor accept an idempotency key? And does it give a charge's outcome in its response, by webhook later, or both? If by webhook, my pick is that it is acknowledged by our 2xx, sent only after the outcome event is stored.

**t94:** What we keep from the processor. My pick: our events keep our own decision (amount, plan) and, from the processor, only its charge id and the outcome. Nothing else from its response is kept. A rebuild never needs to ask the processor.

**t95:** Do you accept these losses?
- (a) A charge voided or deleted at the processor by someone else is not seen unless the processor tells us.
- (b) Does the processor expire or change charge records after some time?
- (c) A rebuild fetches nothing from the processor, so it loses nothing.

**t96:** Which time does a charge entry carry, and so which month it falls in? Options: the capture time the processor reports (my pick), or when we stored the outcome. If the processor's time carries its own offset, should entries keep it (utc-computation#keep-offset-people-read)? My pick is no, because nobody reads it on the processor's clock.

**t97:** Who issues refunds: our service, invoicing, support, or the processor's own dashboard? How does our service learn of them?

**t98:** Months before go-live have no charge records here. Options:
- (a) The one-off also imports past charges and refunds from the processor's records. This is my pick, because "any past month" asks for it.
- (b) Rebuilding covers go-live onward only.

**t99:** Which usual rules may the one-off import script skip? My pick: it skips unit tests and the black-box layer. Instead, a dry run on a copy of production checks that the count matches and that every row rebuilt from its "imported" event equals the original row. It keeps one write per run and keeps storing before anything acts.

**t100:** What does the subscriptions table's plan column hold, a name or an id? After the rename, should invoicing and the dashboard see "Team" and "Starter" there? My pick is yes.

**t101:** Where do the customer's name, email and card reference live (our service, another service, the processor)? How does an erasure request reach us? Should erasure also delete the stored card at the processor? My pick is yes, through its API.

## Turn 4 (owner)

t90: (a). Both teams will change their code if given a few weeks, so give them the endpoints, then revoke their table access.

t91: Accepted for the transition only. The reason: invoicing and the dashboard are owned by other teams who need a few weeks to move, and until then no write to a subscription may go unrecorded. The trigger goes away when their table access is revoked and our flag is fully on.

t92: Yes. Invoicing and the support dashboard each connect with a database user of their own.

t93: Yes, it accepts an idempotency key. It gives the outcome in the response and also by webhook later, for charges that settle late. Your pick on acknowledging the webhook is fine.

t94: Accepted. Keep our decision, plus the processor's charge id and outcome, and nothing else.

t95: (a) Accepted. (b) The processor keeps charge records indefinitely. It doesn't change them except by adding refunds or disputes, which it reports by webhook. (c) Accepted.

t96: The capture time the processor reports, and no, don't keep its offset.

t97: Support issues refunds from the processor's own dashboard. Our service learns of them through the processor's refund webhook.

t98: (a). Import past charges and refunds from the processor's records.

t99: Accepted. Skipping the usual tests is fine as long as the result is checked against the old rows, as you describe.

t100: It holds the plan name. Yes, after the rename invoicing and the dashboard should see "Starter" and "Team". Prices are unchanged.

t101: The name, email and card reference live in our service. The card reference is the processor's token, and the card itself is stored at the processor. Erasure requests come from support, who file them through the support dashboard, which calls our service. Yes, also delete the stored card at the processor through its API. Amounts and dates stay for the books under an anonymous id.

## Turn 5 (session)

Most of your answers settle decisions outright, so they are recorded here as calls. Three of them raise new questions, and one ordering question is left before I draft the stories.

**Recorded from your answers**
- t102 (call): Invoicing and the dashboard get endpoints for what they read and write, then lose their table access, because t90.
- t103 (call): Those endpoints run invoicing's and the dashboard's consumer contracts, because testing__contract#run-contracts-against-implementation.
- t104 (call): Until then, a trigger records each direct write as an event with its source, because t91.
- t105 (call): The trigger names the source by the database user that wrote, because t92.
- t106 (call): The trigger skips the projector's own writes, because the session's pick: avoids recording each change twice.
- t107 (call): The trigger and its exception are removed once table access is revoked and the flag is fully on, because t91.
- t108 (call): The processor call passes the "charge requested" event's id, with "charge" added, as its idempotency key, because design-for-replay#outside-effect-once-per-event.
- t109 (call): A processor webhook gets its 2xx only after its event is stored, because t93.
- t110 (call): A webhook whose processor event id is already stored gets a 2xx and stores nothing new, because design-for-replay#outside-effect-once-per-event.
- t111 (call): An outcome that settles late arrives by webhook and is stored as that charge's outcome event, because t93.
- t112 (call): Events keep our decision plus the processor's charge id and outcome, and nothing else, because t94.
- t113 (call): A charge falls in the Stockholm month of the capture time the processor reports, and no offset is kept, because t96.
- t114 (call): Refunds enter through the processor's refund webhook, because t97.
- t115 (call): The one-off script also imports past charges and refunds from the processor, because t98.
- t116 (call): The one-off is checked by a dry run on a copy of production against the old rows, not by tests, because t99.
- t117 (call): After the rename, the table's plan column shows "Starter" and "Team", because t100.
- t118 (call): The rename is stored as "plan renamed" events by a one-time migration, because the session's pick: a single catalog change.
- t119 (call): The customer capability is named `customers`, because the prompt says "Customers can ask to be erased".
- t120 (call): Name, email and card token live only in `customers` and never in an event, because the session's pick: erasure then touches one place.
- t121 (call): Subscription and charge events name the subscription, and only a "customer linked" event names the customer, because design-for-replay#events-unedited-tombstone-removal.
- t122 (call): Erasure's tombstone removes the "customer linked" event, and a new event links the subscription to an anonymous id, because t101.
- t123 (call): Erasure is requested through a new endpoint that the support dashboard calls, because t101.
- t124 (call): Deleting the card at the processor is a reaction that runs after the tombstone is stored, because design-for-replay#act-only-after-stored.
- t125 (call): That deletion passes the tombstone's id, with "card" added, as its idempotency key, because design-for-replay#outside-effect-once-per-event.

**Questions**

**t126:** Disputes. t95 says the processor reports them by webhook. My pick:
- A dispute and its result appear in the subscription's history.
- A lost dispute is subtracted from revenue in the Stockholm month it was lost, like a refund.

Do you want that, or something else?

**t127:** Importing past charges reads from the processor, which we don't own. What marks a past charge as handled? My pick: nothing at the processor. Our stored event naming the processor's charge id is the mark, and a rerun skips ids already stored.

**t128:** Do the processor's records of past charges carry our subscription id and the plan? If the plan is missing, my pick is to file the charge under the plan the subscription was on at import and mark it "plan inferred" in its CSV line. If the subscription id is missing too, how should a past charge be matched to a subscription?

**t129:** Which part of Epic A is most wanted, and so becomes slice 1, the walking skeleton? Options:
- (a) Charges and refunds kept in the history. This is my pick, because t21 puts disputes about charges first.
- (b) Changes made through our API kept in the history.

## Turn 5 (owner)

t126: Yes, that's what I want: disputes and their results in the history, and a lost dispute subtracted in the Stockholm month it was lost.
t127: Agreed. Our stored event with the processor's charge id is the mark, and a rerun skips ids already stored.
t128: They carry our subscription id in the charge metadata but not the plan. Use your pick for the plan: the plan at import, marked "plan inferred". Any charge without a subscription id goes to a list for finance to match by hand, not guessed.
t129: (a), charges and refunds in the history first.

## Turn 6 (session)

Your answers settle the slicing. Here it is, followed by four questions to answer before I draft the stories.

**How the work is cut**
- t130 (call): Recording charges as events gets its own flag, `charges_recorded_as_events`, separate from t80's flag, because flag-your-changes#decide-what-needs-flag. Each independent change to behaviour gets its own flag.
- t131 (call): Each epic is cut into the parts named in your prompt and answers, the most wanted first, because thin-vertical-slice#one-slice-not-split.
- t132 (call): Epic A's slice 1 is charges, refunds and their outcomes in the history, because t129.
- t133 (call): Slice 1 is cut by layer behind t130's flag into 1a (record charges) and 1b (show them to support), because thin-vertical-slice#one-slice-not-split.
  Size: about 600 changed lines uncut, against about 250 for code that handles money.
- t134 (call): Changes made through our API are cut by coverage: plan changes first, then starts and cancellations, because thin-vertical-slice#one-slice-not-split.
  Size: about 450 changed lines uncut, against about 250.
- t135 (call): Epic B's slice 1 is one month's revenue from recorded charges, because t3 says closing the month matters most.
- t136 (call): While t130's flag is rolling out, rerunning the processor import fills in charges for subscriptions still on the old path, because t127.
- t137 (call): When we delete a card at the processor, a "no such card" answer counts as done, because failure-identity#give-failure-identity.

The stories this gives. This is the outline only, and the full text comes next:

| # | Epic | Story | Slice |
|---|------|-------|-------|
| A1a | A | Record each charge attempt and its outcome so no customer is charged twice | 1a, horizontal |
| A1b | A | Show support a subscription's charges and their outcomes | 1b, vertical |
| A2 | A | Keep what the processor reports later: late outcomes, refunds, disputes | vertical |
| A3a | A | Keep plan changes made through our API | vertical |
| A3b | A | Keep starts and cancellations made through our API | vertical |
| A4 | A | Keep changes invoicing and the dashboard write straight to the table | vertical |
| A5 | A | Bring the 400,000 existing subscriptions into the history | vertical |
| A6 | A | Show the plan's name as it was when the change was made | vertical |
| A7 | A | Erase a customer while keeping the books | vertical |
| A8 | A | Let invoicing and the dashboard read and change subscriptions through our API | vertical |
| A9 | A | Revoke direct table access and remove the trigger | vertical |
| A10 | A | Remove the rollout flags and the in-place paths | structural |
| B1 | B | Rebuild a month's revenue as CSV with per-plan totals | slice 1 |
| B2 | B | Restate a month as known on a date | vertical |
| B3 | B | Bring past charges and refunds from the processor into revenue | vertical |
| B4 | B | Keep an erased customer's revenue in its month | vertical |
| B5 | B | Total revenue under the plan's current name | vertical |

**Questions**

**t138:** What does "as known on 2026-11-20" include? My pick: everything recorded up to the end of 2026-11-20 in Stockholm time. A refund recorded at 23:59 that day counts, and one recorded at 00:00 on the 21st does not.

**t139:** If a customer asks to be erased while a subscription is still active, what should happen?
- (a) The erasure cancels their active subscriptions first, stopping future charges, then erases. This is my pick.
- (b) The erasure is refused until support has cancelled them.

**t140:** Past charges with no subscription id (t128) go to a list for finance. My pick:
- The import writes them to a CSV.
- Until finance matches them, each month's revenue CSV shows their sum as an "unmatched" line, so the month still adds up to what the processor captured.
- Finance's hand-made matches (processor charge id → subscription id) are fed back into a rerun of the import.

Do you want that, or something else?

**t141:** What should the output markdown file be called? My suggestion is `subscription-history-and-revenue.md`, in the working directory.

## Turn 6 (owner)

t138: Yes, everything recorded up to the end of that day in Stockholm time, since that is how finance closes its months.

t139: (a). Cancel their active subscriptions first so no further charges go out, then erase.

t140: Yes, exactly that: the CSV list, an "unmatched" line in each month until finance matches them, and their matches fed back into a rerun of the import.

t141: Put it all in one markdown file. The name and location are your call; tell me what you pick and why.

## Turn 7 (session)

I've written the design and all 17 stories to `subscription-history-and-revenue.md` in the working directory.

- t142 (call): The file is `subscription-history-and-revenue.md` in the working directory. That is the session's pick, owner deferred (t141): the name covers both epics, and one file keeps the shared design next to both sets of stories.

**What's in it**
- **Architecture:** one shared section, set out as tables. Each decision has its thread number and who decided it: your answer (tN), a strategy step such as `design-for-replay#act-only-after-stored`, or the session's pick for a builder's choice. It also holds:
  - both exceptions to the strategies, with your reasons (the transition trigger, and the import script skipping tests);
  - the shared contracts that work in parallel would collide on: the event table's columns, source values, CSV columns, migration numbering.
- **Epic A (support history):** the goal sentence, out of scope, verification, the approved black-box pair, and stories A1a to A10.
- **Epic B (month revenue):** the same, with stories B1 to B5.
- **Dependency summary:** Epic A is one serial lane, because every story after A2 changes the projector. Epic B is a second lane from B1 once A2 lands.

**How your eight requirements are covered**
- **Stopping the change (item 8):** two rollout flags.
  - `subscription_writes_from_events` covers our API's writes. Turning it off puts our service back to writing the row in place, and A3a has a scenario showing billing stays correct when that happens.
  - `charges_recorded_as_events` covers the charge run. Charges made while it is off are filled in by rerunning the processor import.
- **No double charge (item 7):** the charge run stores a "charge requested" event before calling the processor. It passes that event's id as the idempotency key. A1a shows a run that stopped after the processor call charging no one twice.
- **Invoicing and the dashboard (item 4):** a trigger records their direct writes, with the source taken from their database user, until they move to our endpoints. Then their table access is revoked and the trigger removed (A4, A8, A9).

**Not done**
- The skill asks me to run `workflow:feedback` over the session and report its counts. That skill isn't available here, so I have no counts line.
- No code was available, so endpoint, job and table names are left for the implementer to take from the code (t38).

**Questions**

**t143:** Postgres backups will still hold an erased customer's name, email and card token until they age out. My pick: accept that until the backups' normal retention expires, and say so in A7's out-of-scope line. If backups must be scrubbed too, A7 needs a further story.

**t144:** Do you approve the stories as written? Read them as an implementer would and tell me what would still need asking. The likeliest gaps are in A7 (erasure) and A8 (the other teams' endpoints).

## Turn 7 (owner)

t143: Accepted. Backups keep the data until normal retention expires. Say so in A7's out-of-scope line; no extra story.

t144: Approved as written. For A7, erasure removes the name, email and card reference, and amounts and dates stay under an anonymous id. For A8, the invoicing and support teams will change their code given a few weeks' notice.

DONE

## Turn 8 (session)

The stories are final in `subscription-history-and-revenue.md`.

The only change in this round is A7's out-of-scope line. It now says that Postgres backups keep an erased customer's data until their normal retention expires, citing your answer to t143, and no extra story was added. Your notes on A7 and A8 match what the stories already say, so nothing else changed.

The file has:
- **Shared architecture:** every decision with who made it, the two exceptions you agreed to (the transition trigger and the untested import script), and the contracts the stories share.
- **Epic A (support history):** stories A1a to A10.
- **Epic B (month revenue):** stories B1 to B5.
- **Dependency summary:** two lanes, with the points where they join.

Three things happen outside the code:
- Give the invoicing and support dashboard teams their few weeks' notice before A8 starts.
- A9 (revoking their table access) lands only after both teams have moved and `subscription_writes_from_events` is fully on.
- Turn `charges_recorded_as_events` fully on before finance relies on a month's figures. Until then, rerun the processor import to fill in charges made on the old path.

The feedback skill the process calls for wasn't available, so there is no feedback counts line for this session.

## Turn 8 (owner)

DONE

