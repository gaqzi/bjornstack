# Session P03

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I tried to read the working directory first, and it doesn't hold the billing service's source, so I can't answer anything from the code yet. Before verification or design, the goal has to be pinned down. Please answer each thread as "t<n>: ...".

**What I take from the request**

Your list gives two reasons for this work, and each one needs its own goal sentence. Items 3 to 8 are checks that apply to those goals. They are not separate features.

- t1 (call): The work is two epics in one file: the support history, and the finance month rebuild. This is because the request says both "so support can see what happened to it" and "Finance can rebuild the revenue for any past month", and SKILL.md, Goal, says two remaining reasons make two sentences, and a second feature the prompt asks for stays in the session as its own epic.
- t2 (call): Items 3 to 8 (migration, invoicing and dashboard compatibility, plan rename, erasure, charge correctness, stopping the change) are acceptance, constraints or stories inside those epics, not features of their own. This is because SKILL.md, Goal, says "A kind, case or trigger of the same capability is a part of this feature".

**Questions**

- **t3: Where is the codebase?** I need the path to the Kotlin service, and to the invoicing and support dashboard code if you have it. I'll read the subscriptions schema, the entity and repository, the charge job and processor client, the erasure handling, and how the other two services query the table. I'll do that before I ask anything the code can answer.

- **t4: Who is the support actor, and why do they want the history?** My draft is:
  > As a support agent, I need every change to a customer's subscription kept, so that I can tell the customer why they were charged what they were.

  Other reasons I can see are "so that I can settle a dispute" and "so that I can undo a wrong change". Which single reason is it? Or reword it.

- **t5: Who in finance, and why do they rebuild a past month?** My draft is:
  > As a finance controller, I need any past month's revenue rebuilt from the subscription history, so that I can reconcile it against what was booked.

  Other reasons would be audit evidence, or restating a month after a correction. Which one is it?

- **t6: What does "rebuild the revenue" produce?** The options are: billed amounts per subscription for the month, a total per plan, or recognised revenue (spread over the service period). I'd pick billed amounts per subscription, because the plan totals can be summed from those. Which is it?

- **t7: Are these out-of-scope lines right?** For each one, tell me to strike it, keep it or reword it.
  - No customer-facing view of the history.
  - No change to what plans cost or which plans exist, beyond carrying the rename.
  - No change to how a subscription's price is calculated.
  - No new reporting beyond rebuilding a month's revenue.

- **t8: Exit test.** In one sentence, what is true once this ships that isn't true today?

## Turn 1 (owner)

t1: Agreed, two epics in one file: support history and finance month rebuild.
t2: Agreed, items 3 to 8 sit inside those two epics as constraints, acceptance or stories.
t3: I don't have the code to give you in this session, so work from the prompt and my answers. Invoicing and the support dashboard belong to two other teams, and they will change their code if given a few weeks.
t4: Settling a dispute. "As a support agent, I need every change to a customer's subscription kept, so that I can settle a customer's dispute about what happened to their subscription."
t5: Reconciliation. Your draft stands. Finance closes each month in Stockholm time.
t6: Billed amounts per subscription for the month, as you proposed.
t7: Keep all four. On the second one, the rename is Basic to Starter and Pro to Team, and prices don't change.
t8: Every change to every subscription is kept, so support can see what happened and finance can rebuild any past month's billed revenue, while charges still never go out twice.

## Turn 2 (session)

Status: I've read the session guide and the testing, replay, time, boundary and slicing strategies. I'm now on verification (phase 2). The architecture questions come in my next message.

t9 (call): The architecture phase runs, because the request changes code "written in Kotlin with Spring and Postgres".

## Verification: settled calls

t10 (call): The black-box tests run the billing service's own Postgres for real, because testing__black-box-integration#real-inside-stub-outside.
t11 (call): The card processor is stubbed in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
t12 (call): Invoicing and the support dashboard do not run in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
t13 (call): The black-box tests also drive SQL on the subscriptions table, as invoicing and the dashboard do, because "They sometimes update it directly too".
t14 (call): The card processor gets consumer-side contract tests that cover only the calls the charge code makes, because testing__contract#identify-what-you-use.
t15 (call): Invoicing's and the dashboard's reads and writes on the subscriptions table become provider-side contract tests in the billing suite, because testing__contract#collect-consumer-contracts.
t16 (call): A failing invoicing or dashboard contract test blocks the change, because testing__contract#failing-contract-blocks-change.
t17 (call): There is no compliance suite, because guidance/index.md, compliance-test-suites ("Only one implementation exists with no stateful test double").
t18 (call): The black-box tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
t19 (call): Unit tests run in Kotlin on JUnit 5, because the session's pick: Spring Boot's default test harness.
t20 (call): The black-box harness is Spring Boot with Postgres in Testcontainers and the processor stubbed by WireMock, because the session's pick: real Postgres, common Spring setup.
t21 (call): Every decision on data is proven in unit tests rather than through an entry point, because testing#push-tests-down.
t22 (call): Which month a charge falls in is proven in unit tests with the times passed in, because time-in-tests#how-tests-get-times.
t23 (call): Whether a subscription is due for a charge is proven in unit tests with the current time passed in, because time-in-tests#how-tests-get-times.
t24 (call): Black-box data uses dates in the middle of a month in a past year, because time-in-tests#fixed-times-far-from-boundaries.
t25 (call): Months are cut in Europe/Stockholm, because t5 ("Finance closes each month in Stockholm time").
t26 (call): Support reads the history through a new HTTP endpoint on the billing service, because boundary-communication#explicit-contract.
t27 (call): The dashboard team builds its history view on that endpoint, because t3 ("they will change their code if given a few weeks").
t28 (call): Each boundary gets one happy and one unhappy black-box scenario, because testing#budget-each-layer.
t29 (call): The unhappy scenario at the charge boundary is a charge run that stops after calling the processor and runs again, and the customer is still charged once, because t8 ("charges still never go out twice").
t30 (call): The unhappy scenario at finance's boundary is a month that still carries an erased customer's billed amounts, because references/session.md, 2. Verification (data lost ranks first).

The pair for direct SQL writes waits on the architecture phase, because whether those writes stay open depends on it.

## Questions

- **t31: How do changes reach the billing service today?** The options I see are HTTP endpoints, a message consumer, or an admin UI. I'd pick HTTP endpoints. Please name the ones that change plan, price, status or next charge date, and who calls them.

- **t32: What starts a charge today?** I'd pick a scheduled job inside the billing service. It picks up subscriptions whose next charge date has arrived, charges them, and moves the date forward. Is that how it works?

- **t33: Does the card processor accept an idempotency key on a charge?** I'd pick yes. Then the key is the stored event's id plus the charging step's name.

- **t34: How does finance ask for a month?** The options are:
  - a billing HTTP endpoint that returns a CSV with one row per subscription
  - a command an engineer runs
  - a file written after each month closes

  I'd pick the HTTP endpoint.

- **t35: What counts as "billed" for a month?** The options are:
  - (a) charges the processor accepted, by charge time in Stockholm
  - (b) amounts due on charge dates in the month, whatever the outcome
  - (c) (a) minus refunds

  I'd pick (a). Does this system issue refunds at all?

- **t36: What does the support agent do next with a history entry?** I'd pick: they quote it to the customer to settle the dispute. If the entry shows the mistake was ours, they correct it with the tools they already have, which is not part of this work.

- **t37: What does the finance controller do next with one subscription's billed amount for a month?** I'd pick: they match it against what the ledger booked for that subscription and month, and investigate any difference.

- **t38: Which unhappy scenario goes at the history endpoint?** Two failures rank equally at the top:
  - (a) A change is missing from the history. Data is lost, and the dispute can't be settled.
  - (b) An erased customer's personal data still shows. Data is exposed.

  I'd pick (a), because (b) gets its own erasure story either way. Which one?

When t31 and t34 are answered, I'll show the happy-path drafts for your approval.

## Turn 2 (owner)

t31: Yes, HTTP endpoints. The customer-facing web app calls them for plan changes and cancellations, and our nightly charge job moves the next charge date. Invoicing and the dashboard also change status and next charge date by direct SQL, as you know.

t32: Yes. A scheduled job inside the billing service runs nightly, charges what is due, and moves the date forward.

t33: Yes, the processor accepts an idempotency key on a charge. What the key is made of is your call; tell me what you pick and why.

t34: Yes, the billing HTTP endpoint returning a CSV with one row per subscription.

t35: (a). This system doesn't issue refunds; any refund is handled outside it.

t36: Yes, as you describe.

t37: Yes, as you describe.

t38: (a).

## Turn 3 (session)

## Settled calls

t39 (call): The charge's idempotency key is the id of the stored event the charge acts on plus the charging step's name. A retry after a crash then sends the same key and gets the first call's result back, because tenets/design-for-replay.md, Outside work that cannot be undone.
t40 (call): The history endpoint is `GET /subscriptions/{id}/history`, because the session's pick: a resource under its subscription.
t41 (call): The revenue endpoint is `GET /revenue/billed?month=YYYY-MM` and returns `text/csv`, because the session's pick: one month per request.
t42 (call): The CSV columns are subscription id and billed amount, because t37 (finance matches per subscription and month).
t43 (call): In the black-box tests, the nightly charge run is started through its scheduler, with the schedule set in the test configuration, because the session's pick: no test-only trigger path.
t44 (call): Past charges in the revenue test are written as stored data before the service starts, because time-in-tests#how-tests-get-times.

## Happy paths, for approval

**t45: Do you approve these three happy paths, one per boundary?** Approve them, or tell me what to change.

```gherkin
# Boundary: billing HTTP API (support history)
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan Team at 30.00 a month, active
  When the customer changes S1 to plan Starter through the plan-change endpoint
  Then GET /subscriptions/S1/history lists an entry with plan from Team to Starter
  And that entry has price from 30.00 to 10.00
  And that entry names the web app as its source

# Boundary: nightly charge run
Scenario: a due subscription is charged once
  Given subscription S1 on plan Team at 30.00 a month, active, next charge date 2024-03-15
  When the nightly charge run runs
  Then the processor holds one charge of 30.00 for S1
  And GET /subscriptions/S1/history lists the charge of 30.00

# Boundary: finance revenue endpoint
Scenario: a past month's billed revenue is rebuilt per subscription
  Given subscription S1 had a charge of 30.00 accepted by the processor on 2025-10-15
  When finance asks GET /revenue/billed?month=2025-10
  Then the CSV has a row for S1 with billed amount 30.00
```

I made up Starter's price of 10.00 for this example. Give me the real one if you want it in the scenario.

The unhappy scenarios follow the picks you gave or I stated: t38 (a), t29 and t30. I'll draft them once t46 is answered, because t30's scenario needs to know how an erasure arrives.

**t46: How does an erasure request reach billing today?** The options I see are:
- an HTTP endpoint that a privacy team or tool calls
- a message from a customer or identity service
- a manual job run by an engineer

I'd pick an HTTP endpoint on billing. Is that how it works today, or is erasure not reaching billing yet?

## Turn 3 (owner)

t45: Approved. Starter is 10.00 a month and Team is 30.00, so keep those numbers.

t46: Erasure doesn't reach billing today; the privacy team handles requests by hand. Going forward, the privacy team's tool will send each request to billing. Whether that's an HTTP endpoint is your call; tell me what you pick and why.

## Turn 4 (session)

Verification is settled. You approved the happy paths and the unit-test harness is named, so I'm moving on to architecture. Below are the calls I'm making from your answers and the strategies, then the questions I need answered before I draft any stories. Answer the questions as "t<n>: …". You can also rework any call by its number.

## Calls

**Entry points and capabilities**
t47 (call): Erasure requests from the privacy team's tool arrive at a billing HTTP endpoint, `POST /erasures`, because boundary-communication#explicit-contract; not a message queue: no broker runs today.
t48 (call): One capability is subscriptions, which keeps every change to a subscription and its current state, because domain-first-packaging#identify-domains.
t49 (call): One capability is charges, which decides what is due and charges the card processor, because domain-first-packaging#identify-domains.
t50 (call): One capability is revenue, which rebuilds a month's billed amounts, because domain-first-packaging#identify-domains.
t51 (call): One capability is plans, which keeps each plan's stable id, its name and its price, because domain-first-packaging#identify-domains.
t52 (call): One capability takes erasure requests, and its name is asked in t83, because domain-first-packaging#identify-domains.
t53 (call): subscriptions, charges, revenue and plans keep your own nouns, because the request says "subscription", "Charges", "revenue" and "Plans" for each.
t54 (call): Each capability is a top-level package named for it, because structure-is-intent#tree-shows-boundaries.
t55 (call): No capability imports another, and an application layer wires them together, because domain-first-packaging#no-sibling-domain-imports.
t56 (call): The card processor's types stay inside charges, behind charges' own types, because domain-first-packaging#wrap-external-at-boundary.
t57 (call): subscriptions exports `subscriptions.Change`, its stored event, because domain-first-packaging#exports-extend-package-name.
t58 (call): charges exports `charges.Outcome`, what the processor answered, because domain-first-packaging#exports-extend-package-name.
t59 (call): revenue exports `revenue.BilledMonth`, because domain-first-packaging#exports-extend-package-name.
t60 (call): plans exports `plans.Offering`, because domain-first-packaging#exports-extend-package-name; not `plans.Plan`: repeats the package name.
t61 (call): Everything else is unexported until a caller outside the package needs it, because intentionally-public#default-unexported.

**Logic apart from wiring**
t62 (call): Deciding which change events a request produces is a pure function in subscriptions, because compute-or-coordinate#logic-apart-from-collaborators.
t63 (call): Applying a change event to current state is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
t64 (call): Whether a subscription is due, given its next charge date and today's date, is a pure function in charges, because compute-or-coordinate#logic-apart-from-collaborators.
t65 (call): Which month a charge falls in, and a month's billed amount per subscription, are pure functions in revenue, because compute-or-coordinate#logic-apart-from-collaborators.
t66 (call): The HTTP handlers, the projector loop, the nightly run and the charge step only coordinate, because compute-or-coordinate#logic-apart-from-collaborators.
t67 (call): The clock, the zone and the processor client are handed to the coordinators already set up, because testing__unit#collaborators-received-set-up.

**Shared data**
t68 (call): The subscriptions table is shared data, because boundary-communication#find-shared-data.
t69 (call): The direct reads and writes from invoicing and the dashboard are replaced by calls to billing's API, because boundary-communication#remove-back-doors.
t70 (call): The table keeps its current columns while those two teams move, so their reads and writes keep working, because grow-dont-break#add-new-alongside-old.
t71 (call): Direct access is removed once both teams have moved, because grow-dont-break#grow-then-prune-internal.
t72 (call): Events about a subscription, including charge outcomes, go in one subscription events table, and plans has its own, with no shared event framework, because earned-abstraction#keep-duplication-under-three.

**Replay and charges**
t73 (call): A change through the API is checked first, its event is stored, the projector writes the row, and only then is the response sent, because design-for-replay#act-only-after-stored.
t74 (call): Once t87's flag is on, only the projector writes the billing service's own changes to the subscriptions row, because design-for-replay#state-only-from-projectors.
t75 (call): Each event records the plan's id and its name as they were at the time, because design-for-replay#fact-not-request-recorded.
t76 (call): Stored events are never edited, and erasure removes them only through a tombstone event, because design-for-replay#events-unedited-tombstone-removal.
t77 (call): The nightly run stores one "charge due" event per subscription and due date, and the store refuses a second one for the same pair before anything is charged, because design-for-replay#act-only-after-stored.
t78 (call): The processor's answer is stored as an event before the next charge date moves, because design-for-replay#outside-effect-once-per-event.
t79 (call): Rebuilding a projection never sends a charge, because design-for-replay#outside-effect-once-per-event.
t80 (call): This replaces t39: the idempotency key is the subscription id plus the due date being charged, because "customers' billing stays correct when I do" requires the old and new charge paths to send the same key; not an event id: the old path has none.

**Time**
t81 (call): Every instant is converted to UTC where it enters the code, because utc-computation#convert-to-utc-on-entry.
t82 (call): The next charge date stays a calendar date, not an instant, because utc-computation, MISAPPLICATIONS ("A calendar date with no time … stays a date").
t83 (call): The month-of-charge tests use times east and west of Stockholm that fall on different dates, because utc-computation#test-east-and-west.

**Shipping, flags, signals**
t84 (call): Each slice ships and rolls back on its own, and schema additions deploy before the code that uses them, because many-more-much-smaller-steps#shared-rollback-fate.
t85 (call): Structural and behavioural changes are separate stories, because many-more-much-smaller-steps#mixed-structural-behavioral.
t86 (call): The new endpoints for history, revenue and erasure get no flag, because flag-your-changes#decide-what-needs-flag; they are opt-in by nature.
t87 (call): A rollout flag `subscription_changes_through_events` turns on storing API changes as events and having the projector write the row, because flag-your-changes#decide-what-needs-flag.
t88 (call): A separate rollout flag `charges_from_events` turns on charging from stored "charge due" events, while off keeps the existing job, because flag-your-changes#decide-what-needs-flag.
t89 (call): Both flags widen by share of subscriptions, starting small, because flag-your-changes#activate-progressively.
t90 (call): Each flag is removed in its own change once it is fully on, because flag-your-changes#remove-rollout-flags.
t91 (call): An alert fires when the projector's checkpoint lags the newest event, because dont-fly-blind#no-failure-signals.
t92 (call): An alert fires when a "charge due" event still has no stored outcome after the run, because dont-fly-blind#no-failure-signals.
t93 (call): A nightly check compares the subscriptions table against a projection rebuilt from the events and alerts on any row that differs, because dont-fly-blind#no-failure-signals.
t94 (call): Charge signals count charges accepted against charges due, not events stored, because dont-fly-blind#vanity-metrics.
t95 (call): The feature's reasoning lives in this markdown file's design section, because say-it-once#feature-reasoning-in-design-doc.
t96 (call): The feature is cut so that each part is its own vertical slice, the most wanted first, because thin-vertical-slice#one-slice-not-split.

## Questions

- **t97: What should the erasure capability be called?**
  - `erasure`: names the legal act. It could be misread as deleting whole subscriptions.
  - `privacy`: broad. It invites unrelated work such as consent or data export.
  - `forgetting`: echoes the "right to be forgotten". Informal, and vague in code.
  - `redaction`: suggests that records stay and only parts go. It misleads if whole events are removed.

  I'd pick `erasure`, per domain-first-packaging#name-for-domain.

- **t98: How do invoicing's and the dashboard's direct writes become history while they still write the table?**
  - (A) Billing's own API stores events first and the projector writes the row. A Postgres trigger stores each direct write by invoicing or the dashboard as a change event, in the same transaction, until they move to the API. The trigger part breaks design-for-replay#state-only-from-projectors, temporarily. When t87's flag is off, billing's own in-place writes are captured the same way, so stopping the change never leaves a gap in the history.
  - (B) Capture only: every writer keeps updating the row in place and the trigger records each write. This is cheapest, but it breaks the same rule permanently.

  I'd pick (A). Either way the deviation needs your agreement and a reason in your words (practicality-beats-purity#undocumented-deviation). Who else reviews it?

- **t99: Do invoicing's and the dashboard's writes follow billing's rules for status and next charge date, or rules of their own?** For example, invoicing might set a status that billing never sets. I'd pick: billing owns these fields, and their writes become requests to billing that are checked against billing's rules (boundary-communication#single-owner).

- **t100: Do invoicing and the dashboard connect to Postgres with their own database users?** The trigger names the source of each change from that. I'd pick yes. If not, they'd set `application_name`, which needs a change on their side.

- **t101: What marks an erasure request as handled in the privacy team's tool?** I'd pick: billing's 2xx response, sent after the tombstone event is stored. Does the tool retry on anything else?

- **t102: Does anything change at the card processor beyond sending the key?** I'd pick nothing else. Does the processor also report outcomes later by webhook, such as chargebacks? I'd pick: not in scope.

- **t103: Which time does a charge carry?** Our time when we recorded the processor's answer, or a timestamp in the processor's answer? If the processor's own time comes with an offset, a reader may care about that offset (utc-computation#keep-offset-people-read). Should entries keep it? I'd pick our own recording time in UTC, with no offset kept.

- **t104: What personal data does billing hold, and what does erasure remove?** I'd pick: the events refer to subscriptions by subscription id only. A separate customer-to-subscription link, and any card token, are the personal data. Erasure removes those through a tombstone, so finance keeps rows of subscription id and amount. Does bookkeeping need anything that identifies the customer to stay?

- **t105: Does billing ask the card processor to delete an erased customer's card?** I'd pick no, and the privacy team keeps handling the processor by hand.

- **t106: "Any past month": does that mean months from go-live onward, or also months before it?** Today no history is kept, so months before go-live can only be rebuilt from the processor's own charge records. I'd pick from go-live onward, with earlier months out of scope. This changes what "any past month" promises, so I need your answer.

- **t107: What should support see for a plan that was later renamed?** The options are the name at the time, the current name, or the name at the time with the current name beside it. I'd pick the last: "Basic (now Starter)".

- **t108: How is the rename carried out?** I'd pick an admin request to billing that stores one "plan renamed" event for each plan, so that no subscription gets a change entry. Or is it done some other way?

- **t109: Which zone decides "today" for the nightly charge run?** The options are UTC, the Stockholm zone you gave for finance, or another one.

- **t110: What does today's job do when a charge is declined or the processor doesn't answer?** I'd pick: a decline is stored as an outcome and is final for that night, and a timeout or 5xx is retried in the next run with the same key. What does the job do after a decline: change the status, or retry the next night?

- **t111: Which of the usual rules may the one-off migration script skip?** I'd pick that it skips:
  - the black-box and unit tests
  - the flag
  - the package structure

  It would be a single SQL script that stores one "subscription brought over" event per row, after the capture trigger is installed. It can be rerun and skips rows it has already brought over. It is checked instead by a run against a copy and a row-by-row comparison of the projection with the table. Cost: no automated tests catch a bad mapping. Gain: about a day instead of a week.

- **t112: Do you already run a feature-flag system?** If not, I'd pick a flags table in the billing database that is read once per request or per run. That means there is no slice 0 (thin-vertical-slice#needs-slice-zero).

## Turn 4 (owner)

t97: Your call. Tell me what you pick and why.

t98: The capture mechanism is your call; tell me what you pick and why. If you pick (A), I accept the temporary deviation. In my words: "invoicing and the support dashboard must keep working, including their writes, during the few weeks those teams need to move to billing's API, and no change may be missing from the history meanwhile." The invoicing and support dashboard team leads review it with me.

t99: Billing owns status and next charge date. Their writes become requests to billing and are checked against billing's rules.

t100: Yes. Invoicing and the dashboard each connect with their own database user.

t101: Billing's 2xx response, sent after the tombstone is stored, marks the request as handled. The tool retries on anything else.

t102: Nothing else changes at the processor. Webhooks such as chargebacks are out of scope.

t103: Our own recording time in UTC, with no offset kept.

t104: Erasure removes the customer's name, email and card reference. Amounts and dates stay for the books under an anonymous id. Bookkeeping needs nothing that identifies the customer.

t105: No. The privacy team keeps handling the processor by hand.

t106: From go-live onward. Earlier months are out of scope.

t107: "Basic (now Starter)".

t108: The rename is Basic to Starter and Pro to Team, with prices unchanged. How it's carried out is your call; tell me what you pick and why.

t109: Not decided yet. Finance closing in Stockholm time is the only zone I've given, and it isn't decided for the charge run. Leave it to your rules or a later decision.

t110: A decline is stored and final for that night. The subscription goes past due and is retried in the next nightly run. Timeouts and 5xx errors are retried next run with the same key.

t111: Skipping the tests is fine, as long as the result is checked against the old rows. Skipping the flag and the package structure is your call; tell me what you pick and why.

t112: No, we don't run a feature-flag system. How to add flags is your call; tell me what you pick and why.

## Turn 5 (session)

Every question from the last round is now answered or handed back. For the ones you handed back, I've picked from a rule where one decides it, and otherwise made my own pick and marked it "owner deferred". Four answers also changed earlier calls. Four new questions came up, and I'm asking them before I draft the stories that depend on them. The slice plan is below so you can see where everything lands.

## Picks for what you handed back, and reworked calls

t113 (call): The erasure capability is named `erasure`, because the session's pick, owner deferred: it names the legal act plainly.
t114 (call): Capture mechanism (A): billing's own API stores events first, and a trigger captures direct writes until invoicing and the dashboard move, because design-for-replay#state-only-from-projectors; not (B): breaks it permanently.
t115 (call): The temporary deviation is recorded with your t98 words, and the invoicing and dashboard leads are its reviewers, because practicality-beats-purity#self-approved-deviation.
t116 (call): Until invoicing and the dashboard move to the API, their direct writes are recorded as written, without billing's checks, because t98 ("must keep working, including their writes").
t117 (call): A rename is stored as one "plan renamed" event per plan, in plans, because design-for-replay#state-as-only-record.
t118 (call): Renames are sent through `POST /plans/{id}/rename`, because the session's pick, owner deferred: an admin request, not hand-run SQL.
t119 (call): A rename adds no entry to any subscription's history, because t107 ("Basic (now Starter)") reads the name at the time from the entry itself.
t120 (call): "Today" for the charge run is the UTC date, because utc-computation#utc-unless-one-zone-matters; the request names no clock it is read against.
t121 (call): The migration script has no flag, because the session's pick, owner deferred: it runs once, with nothing to switch off.
t122 (call): The migration script is one SQL file outside the capability packages, because the session's pick, owner deferred: a one-off belongs to no capability.
t123 (call): The script's result is checked by comparing every row of a projection rebuilt from its events against the old rows, because t111 ("checked against the old rows").
t124 (call): Flags live in a `flags` table in billing's Postgres and are read once per request or per nightly run, because the session's pick, owner deferred: nothing new to run.
t125 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
t126 (call): Each flag row carries its state, its removal condition and its owner, because flag-your-changes#name-and-classify-flag.
t127 (call): This replaces t80: the charge key is the subscription id, the due date and the attempt number, and the attempt number rises only after a stored decline, because t110 (a decline is retried the next night, a timeout with the same key).
t128 (call): This replaces t77's pair: the store refuses a second "charge due" for the same subscription, due date and attempt, because tenets/design-for-replay.md, Terms ("the store refuses a second event for the same key").
t129 (call): A decline stores its outcome and sets the subscription to past due, because t110.
t130 (call): Sending the key from the existing nightly job ships without a flag, because flag-your-changes#decide-what-needs-flag (a known fix ships directly).
t131 (call): Subscription events carry an anonymous customer id and never the name, email or card reference, because t104.
t132 (call): The unhappy scenario at the SQL boundary is a write by billing's projector that the trigger records a second time, because references/session.md, 2. Verification (wrong result ranks next after the data loss the happy path covers).
t133 (call): Slice 1, a plan change kept and shown, is cut by layer into 1a and 1b, with 1a behind t87's flag, because thin-vertical-slice#one-slice-not-split.

My size estimate for slice 1 uncut is about 550 changed lines, against a limit of about 250 for code that handles money. The cut by part (plan change, cancellation and so on) still leaves the event store, the projector, the flags table and the endpoint in that one slice.

## New questions

- **t134: Erasure.**
  - (a) A request for a customer that billing has no data for: I'd pick 2xx, with a stored "nothing to erase" record. A 404 would make the privacy tool retry forever, because it retries on anything but 2xx.
  - (b) Where does billing keep the name, email and card reference today? I'd pick a customers table in billing's Postgres. Erasure stores the tombstone first, and then a reaction deletes those three fields.

- **t135: How do invoicing and the dashboard authenticate to billing's HTTP API?** I'd pick a service credential for each one that billing already accepts. Billing then records the caller as the source of the change.

- **t136: What do invoicing and the dashboard read from the table?** I'd pick:
  - the dashboard reads one subscription by id
  - invoicing reads all subscriptions whose next charge date falls in a range

  Their actual queries become the provider contract tests (t15). Can the two teams send them to you?

- **t137: What should the revenue endpoint answer for a month it can't rebuild?**
  - (a) A month before go-live: I'd pick 422, with a reason that names the first month that can be rebuilt.
  - (b) The current month, which hasn't ended yet in Stockholm: I'd pick 422 until the month has ended.

- **t138: Which file should the design and stories go in?** I'd pick `docs/stories/subscription-history.md`.

## Slice plan

**Epic A: support history.** As a support agent, I need every change to a customer's subscription kept, so that I can settle a customer's dispute about what happened to their subscription.

| # | Story | Slice | Depends on |
|---|-------|-------|------------|
| A1a | Store each plan change as an event, behind `subscription_changes_through_events` | 1a, horizontal | none |
| A1b | Show a plan change in the subscription's history | 1b, vertical | A1a |
| A2 | Keep a cancellation in the history | vertical | A1b |
| A3 | Keep invoicing's and the dashboard's direct writes in the history | vertical | A1b |
| A4 | Charge each due subscription once, even after a lost answer | vertical | A1b |
| A5 | Charge only from a stored "charge due", behind `charges_from_events` | vertical | A4 |
| A6 | Show the plan a customer was on across a rename | vertical | A1b |
| A7 | Bring the 400,000 existing subscriptions into the history | vertical | A3 |
| A8 | Erase a customer while their billed amounts stay (waits on t134) | vertical | A4, B1 |
| A9 | Let invoicing and the dashboard change status and next charge date through billing's checks (waits on t135) | vertical | A3 |
| A10 | Serve invoicing's and the dashboard's reads through billing's API (waits on t136) | vertical | A1b |
| A11 | Close direct access to the table once both teams have moved | vertical | A9, A10 |
| A12 | Remove `subscription_changes_through_events` | structural | A11 |
| A13 | Remove `charges_from_events` | structural | A5 |

**Epic B: finance rebuild.** As a finance controller, I need any past month's revenue rebuilt from the subscription history, so that I can reconcile it against what was booked.

| # | Story | Slice | Depends on |
|---|-------|-------|------------|
| B1 | Rebuild a past month's billed amounts per subscription (waits on t137) | 1, vertical | A4 |

A2 to A7, A9 and A10 all touch the write path or the projector, so they run one after another. B1 only reads, so it can run alongside A5 to A7 once A4 has landed.

When t134 to t138 are answered, I'll draft every story in full, run the handoff checklist, and show them to you before writing the file.

## Turn 5 (owner)

t134: (a) Yes: a 2xx with a stored "nothing to erase" record, so the privacy tool stops retrying. (b) Yes, they sit in a customers table in billing's Postgres. Tombstone first, then delete the three fields. Amounts and dates stay under the anonymous id.

t135: Your call. Tell me what you pick and why. A service credential per team, with the caller recorded as the source, is fine by me.

t136: Yes, that matches what they read: one subscription by id for the dashboard, and a next-charge-date range for invoicing. I'll ask both teams to send their actual queries. They can change their code given a few weeks.

t137: (a) Yes, 422, naming the first month that can be rebuilt. (b) Yes, 422 until the month has ended in Stockholm time, since that's when finance closes it.

t138: Put the design and all the stories in one markdown file. The path is your call.

## Turn 6 (session)

I've written the design and all 15 stories to `docs/stories/subscription-history.md`. I'm treating it as a draft until you answer t150. Each design choice is in a table showing what was decided and who decided it: the strategy step, your answer by thread number, or my own pick.

I couldn't run the `workflow:feedback` step because it can't be loaded in this session, so there is no feedback counts line.

## Calls made while drafting

t139 (call): Invoicing, the dashboard, the privacy tool and finance each call billing with their own service credential, the caller is recorded as the source, and any other caller gets 401, because the session's pick, owner deferred: you said it's fine.
t140 (call): The file is `docs/stories/subscription-history.md`, because the session's pick, owner deferred: stories beside the code.
t141 (call): The first month that can be rebuilt is a setting, `revenue.first-month`. It is filled at go-live with the first Stockholm month that starts after A4 is deployed, because the session's pick: data is complete from then.
t142 (call): The charge key is written as `<subscription id>:<due date>:<attempt>`, because the session's pick: readable in the processor's dashboard.
t143 (call): Invoicing and the dashboard write through `PUT /subscriptions/{id}/status` and `PUT /subscriptions/{id}/next-charge-date`, because the session's pick: one endpoint per field billing owns.
t144 (call): Their reads go through `GET /subscriptions/{id}` and `GET /subscriptions?nextChargeFrom=…&nextChargeTo=…`, because t136.
t145 (call): The unhappy scenario at the erasure endpoint is a request for a customer billing doesn't know, because t134 (a 404 would make the tool retry forever).
t146 (call): The unhappy scenario at the rename endpoint is renaming an unknown plan, because references/session.md, 2. Verification; not a duplicate name: no such rule given.
t147 (call): The history entry carries `at`, `kind`, `source` and a `{from, to}` for each changed field, oldest first, because t36 (the agent quotes an entry to the customer).
t148 (call): In the approved charge happy path, "the processor holds one charge" now reads "the processor received one charge", because t17 (the stub keeps no state).

## Questions

- **t149: Does a subscription with no accepted charge in the month get a row in the revenue CSV?** This covers subscriptions that were only declined, and subscriptions that weren't due that month. The options are:
  - (a) no row
  - (b) a row with billed amount 0.00

  I'd pick (a), because the CSV lists billed amounts and nothing was billed. Every other part of B1 is drafted; this one scenario is left out until you answer.

- **t150: Do you approve the stories as drafted?** Name any story or scenario to change. These are the places I'd look first:
  - **A4 and A5**: the charge keys and the rollback scenario, where turning the flag off after a lost answer must not charge twice.
  - **A3**: the trigger runs as a temporary deviation from the replay rule, with the invoicing and dashboard leads as reviewers.
  - **A7**: the migration skips tests and is checked by a row-by-row comparison against the old rows, first on a copy of production.

**Order:** A1a and A1b come first, then A2 to A11 one at a time, because they all touch the write path. B1 can run alongside A5 to A7 once A4 has landed. A8 waits for both A4 and B1.

## Turn 6 (owner)

t149: (a), no row. The CSV is for billed amounts, so a month with nothing accepted adds nothing.
t150: Approved as drafted, including A3, A4/A5 and A7 as described. Add the t149 scenario to B1 as "no row".

## Turn 7 (session)

I've added the t149 scenario to B1 and marked the file as approved. It's at `docs/stories/subscription-history.md`.

**The t149 change:**
- B1 has a new scenario: a subscription whose only charge in the month was declined gets no row in that month's CSV.
- The same decision is recorded in Epic B's design table as yours (t149), and B1's note now points to it.

**What the file holds:**
- **Epic A (support history):** the verification, the architecture decisions with who made each one, the shared contracts, and stories A1a to A13.
- **Epic B (finance month rebuild):** its own verification and design, and story B1.
- A dependency summary at the end.

There are no open decisions left in the file.

**Before work starts:**
- A10's contract tests need the real queries from the invoicing and dashboard teams, which you said you'd collect.
- A11 should land only after both teams confirm their code uses billing's API.
- The temporary capture trigger in A3 still needs its review with you and the invoicing and dashboard team leads.

## Turn 7 (owner)

DONE

