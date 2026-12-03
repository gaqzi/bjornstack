# Subscription history: design and stories

Two epics. Epic 1 keeps every change to a subscription for support.
Epic 2 rebuilds a past month's revenue for finance from the same
history. Every design entry says what was decided and who decided it.
Threads are numbered t1 to t137, as in the session. The source is one
of three things: a strategy step written as `<strategy>#<id>`, the
owner's answer to a thread or review, or a choice the session made
("the session's pick"). There was no code to read (t4), so facts the
code would normally settle are listed as assumptions. The owner has
confirmed every one of them (A1 to A12).

## Assumptions (no code to read, per t4)

- A1. The billing service has an HTTP API that creates and changes
  subscriptions (plan, price, status). Confirmed by the owner.
- A2. A customer has one subscription, which is one row in
  `subscriptions` holding plan, price, status and next charge date.
  Confirmed by the owner.
- A3. Billing has a nightly charge run that charges each subscription
  whose next charge date has come. Confirmed by the owner, including
  that it runs nightly.
- A4. Billing has no event store today. Confirmed by the owner.
- A5. Invoicing and the support dashboard connect to Postgres under
  their own database logins. Confirmed by the owner.
- A6. Billing's API identifies each calling service (customer app,
  invoicing, support dashboard) by its service credentials.
- A7. Each plan is charged monthly: a successful charge moves the next
  charge date on by one month.
- A8. Statuses are active, past_due, paused and cancelled. Invoicing
  marks a subscription paid by setting it back to active.
- A9. The card processor signs its webhooks, and billing can check the
  signature.
- A10. Billing has an error response shape for its API already, and the
  new endpoints use it.
- A11. Billing's schema changes run through a migration tool. Which
  tool is t131.
- A12. A declined charge is tried again by a later nightly run, as
  billing does today. Confirmed by the owner. This work keeps that rule and
  only gives each new attempt its own idempotency key (t133).

---

## Epic 1: Support sees every change to a subscription

As a support agent, I need every change to a subscription kept, so that
I can tell a customer what happened to their subscription. (t1)

What is true after it ships (t3): every change to every subscription is
kept with when it happened, so support can see a subscription's full
past and finance can rebuild any month's revenue.

Out of scope (t2):
- Changing how prices are calculated or when charges fall due.
- Changing the card processor, or how card details are stored.
- Erasing a customer's copies held by invoicing, the support dashboard
  or any other service; each service erases its own (t121).

### Verification

- Entry point: billing's HTTP API. Changes go in through the existing
  subscription endpoints (A1). Support reads history at
  `GET /subscriptions/{id}/history` (t42, the session's pick: plain REST
  under the existing resource). Each history entry has the shape fixed
  by t122.
- Observed state: the history response, the subscription read through
  billing's API, and, where the guarantee lives in the database, the
  `subscriptions` table that invoicing and the dashboard read.
- What actor does next (t20, owner): the support agent reads each
  entry to explain to the customer what happened, and needs to see who
  made each change. So every entry carries `by`.
- E2E tests are written in Kotlin (t5, from "It is written in Kotlin
  with Spring and Postgres").
- Billing and its Postgres run for real (t6,
  testing__black-box-integration#real-inside-stub-outside).
- The card processor is stubbed at the network boundary (t7, same
  step). The stub records each call and answers each charge, card
  deletion and webhook the way the scenario says.
- Invoicing and the support dashboard do not run. The test acts in
  their place, through billing's API, or by writing the table under
  that service's database login (t8, same step).
- Contract tests:
  - Consumer side: only the card-processor calls billing makes (charge
    with idempotency key, delete stored card) and the webhook it
    receives (t9, testing__contract#identify-what-you-use).
  - Provider side: invoicing's and the support dashboard's expectations
    of the `subscriptions` table, and later of billing's API, run in
    billing's suite (t10, testing__contract#collect-consumer-contracts).
- No compliance suite (t11, guidance index, compliance-test-suites
  skip: one implementation, no stateful double).
- The definition of done is one happy path and one unhappy path at the
  history boundary (t17,
  testing__black-box-integration#one-happy-one-unhappy; the happy path
  was approved in t18 and the unhappy path chosen in t19):

```gherkin
Scenario: support sees each change to a subscription in order
  Given customer C's subscription S created through the billing API on plan Starter at 10.00
  When S's plan is changed to Team at 20.00 through the billing API
  Then S's history, read through the billing API, holds 2 entries, oldest first
  And the first entry is S created on Starter at 10.00
  And the second entry is S changed from Starter at 10.00 to Team at 20.00, with the time it was made

Scenario: a status change invoicing writes is kept in the history
  Given customer C's subscription S created through the billing API on plan Starter at 10.00
  When invoicing changes S's status to past_due
  Then S's history, read through the billing API, holds 2 entries, oldest first
  And the second entry is S's status changed from active to past_due, by invoicing
```

- Unhappy-path ranking (t19, owner). Two failures tied as "data lost or
  exposed": a lost invoicing change, and an erased customer's data
  still readable. The owner picked the lost change. Erasure is proven
  in its own story.
- Time:
  - Decisions that depend on time get "now" or the "as of" date passed
    in as data and are proven in unit tests (t12,
    time-in-tests#how-tests-get-times).
  - Each request reads the clock once (t13,
    time-in-tests#clock-in-coordination-only).
  - The nightly charge run takes its "as of" date as input (t99,
    time-in-tests#controlled-clock-as-collaborator). Black-box tests
    therefore run it for dates such as 2019-03-10 with no clock
    setting.
  - Black-box tests check order and values, never a time worked out
    from today (t14, time-in-tests#fixed-times-far-from-boundaries).
- Unit tests are in Kotlin on JUnit 5 (t15, the session's pick: usual
  Kotlin and Spring runner).
- Decisions on data are proven in unit tests, not through the API
  (t16, testing#push-tests-down and testing#layer-by-what-you-verify).
  These are:
  - which events a request produces;
  - applying an event to a subscription;
  - how a plan's name shows in an entry;
  - which subscriptions are due on a date;
  - how a charge outcome is classified.

### Architecture

**Capabilities and structure**
- t22 `subscriptions` is a capability. Source: the prompt, "each
  customer's subscription is one row".
- t23 `plans` is a capability. Source: the prompt, "Plans are being
  renamed".
- t24 `charges` is a capability. Source: the prompt, "Charges go to a
  card processor".
- t25 `revenue` is a capability (epic 2). Source: the prompt, "Finance
  can rebuild the revenue for any past month".
- t89 `customers` is a capability holding name, email and card
  reference. Source: t67, owner.
- t26 Capabilities never import each other, and a coordinating layer
  mediates. Source: domain-first-packaging#no-sibling-domain-imports.
- t27 Each capability is a top-level package named after it. Source:
  structure-is-intent#tree-shows-boundaries.
- t28 A package exports nothing until a caller outside it needs it.
  Source: intentionally-public#default-unexported.
- t29 The stored change is exported as `subscriptions.Event`. Source:
  domain-first-packaging#exports-extend-package-name.
- t83 The card processor's wrapper package is `cardprocessor`. Source:
  the session's pick, owner deferred. It is the owner's own words, and
  a vendor name would tie the code to one vendor.

**Ownership of shared data**
- t90 Billing alone owns subscription data. Source:
  boundary-communication#single-owner; t64, owner: invoicing and the
  dashboard follow billing's rules.
- t30 `revenue` reads events only through what `subscriptions` exports.
  Source: boundary-communication#remove-back-doors.
- t62 Billing ships the API. The invoicing and dashboard teams move
  onto it themselves, with a deadline and a few weeks' notice. Source:
  owner.
- t91 Billing's write endpoints cover invoicing's changes (status,
  next charge date) and the dashboard's (status, plan). Source: t62,
  t64.
- t92 Direct table access and the trigger end once both services have
  moved. Source: t62, owner.
- t93 Until then, a trigger stores an event for each direct write,
  naming the writing service from its database login (A5). Source:
  t63, owner. This breaks design-for-replay#state-only-from-projectors
  for those writes. The owner's words: "I accept that until invoicing
  and the dashboard have moved to the API, their direct writes reach
  the history through a database trigger rather than the projector."
- t118 With `subscription_writes_via_events` off, the old write path
  puts its caller in a transaction-local setting, and the trigger
  copies it into `by`. Source: the session's pick, so history still
  says who.
- t39 The `subscriptions` table's existing columns keep their shape
  while anyone reads it, and anything new is a new column. Source:
  grow-dont-break#add-new-alongside-old.

**Events and state**
- t31 Every change is stored as an event before anything acts on it.
  Source: design-for-replay#act-only-after-stored.
- t32 An event records the accepted fact, not the request. Source:
  design-for-replay#fact-not-request-recorded.
- t33 Only a projector applying stored events writes the
  `subscriptions` table. The exception is t93, until the services move.
  Source: design-for-replay#state-only-from-projectors.
- t34 A stored event is never edited, and is removed only through a
  tombstone event. Source:
  design-for-replay#events-unedited-tombstone-removal.
- t35 Order for a change through the API: store the event, then the
  projector writes the row, then the API answers. Source:
  design-for-replay#act-only-after-stored.
- t36 Deciding the events for a request and applying an event are pure
  functions. Source: compute-or-coordinate#logic-apart-from-collaborators.
- t37 Coordinators receive the clock, the event store and the
  `cardprocessor` client already set up. Source:
  testing__unit#collaborators-received-set-up.
- t38 One plain events table per capability in billing's Postgres, one
  projector loop and a stored checkpoint per reaction, no general bus.
  Source: earned-abstraction#keep-duplication-under-three (A4: first
  case).
- t41 History times are UTC instants. Source:
  utc-computation#utc-unless-one-zone-matters.
- t122 A history entry is one JSON object, the same shape for every
  kind. Source: the session's pick, one shape for every kind.
  - Fields: `at` (UTC), `by`, `kind`, `from`, `to`.
  - `by` is one of customer, invoicing, support_dashboard, charge_run,
    migration, erasure.
  - `kind` is one of created, plan_changed, status_changed,
    next_charge_date_changed, brought_over, charged, charge_failed,
    customer_erased.
  - `from` and `to` hold the values that changed.
- t131 Schema changes use Flyway with plain SQL files, and out-of-order
  applies are allowed. Source: the session's pick, owner deferred
  (A11).
  - Why Flyway: it is the default Spring Boot integration, and its
    files are plain SQL that a reviewer reads as is.
  - Why out of order: parallel stories land their timestamped files in
    any order.
  - If billing already runs another migration tool, keep that one: one
    tool beats a better second one.
- t126 Schema migration files are named by UTC timestamp, so stories
  built in parallel never collide on a number (A11). Source: the
  session's pick. Each story creates its own tables:
  - S1: `subscription_events`, `reaction_checkpoints`, `plans`.
  - S3: `plan_events`.
  - S5: `charge_events`.
  - S7: `customer_events`.

**Plans and rename**
- t40 Each plan has a stable id that a rename never changes. Source:
  grow-dont-break#add-new-alongside-old.
- t65 An entry from before a rename shows "Basic (now Starter)". Source:
  owner.
- t66 This work makes the rename as a "plan renamed" event: Basic
  becomes Starter, Pro becomes Team, prices unchanged. The old `plan`
  column keeps the old name until invoicing and the dashboard have
  moved. Source: owner.
- t117 The rename is made through the operator endpoint
  `POST /plans/{id}/rename`. Source: the session's pick, one audited
  entry point.

**Charges**
- t43 A charge is a reaction to a stored "charge due" event, never
  inside a save. Source: design-for-replay#act-only-after-stored.
- t132 The store refuses a second charge-due event for the same
  subscription, charge date and attempt. A charge's date is the
  subscription's next charge date when the run found it due, not the
  run's "as of" date. Source: design-for-replay#outside-effect-once-per-event,
  and the owner's review of S5 (a run that crosses midnight, or is
  rerun, still charges once).
  - Design-for-replay states the refusal of a second event for the same
    key under "Terms, Current state, Unique values". That section has
    no id.
- t133 The idempotency key is the subscription id, the charge date, the
  attempt number and the reaction's name. A charge-due event is
  identified by the same values, so this key stands for the stored
  event, and the old charge path can work out the same key. This
  replaces t44 ("the event's id plus the reaction's name"). The
  processor accepts such keys (t71, owner). Source:
  design-for-replay#outside-effect-once-per-event, and the owner's
  review of S5 (a rollback mid-cycle loses or doubles no charge).
  - The attempt number counts the final outcomes already stored for
    that subscription and date. It moves on only after a decline (A12).
  - A retry after a timeout, a 5xx or a crash uses the same key, so the
    processor answers it with the first call's result. A charge never
    goes out twice, and the one exception is the processor failing to
    honour its own key (t74, the owner's condition on t128).
- t134 The old charge path, still used while `charges_via_events` is
  off, also sends the t133 key and stores each outcome in
  `charge_events`. A rollback then neither doubles a charge nor drops
  one from finance's revenue. Source: the owner's review of S5.
- t45 Each outcome is stored as an event before any next step acts on
  it. Source: design-for-replay#outside-effect-once-per-event.
- t96 Outcomes come from the charge response and from the webhook.
  Source: t70, owner.
- t97 The webhook is answered 2xx only after its outcome event is
  stored. Source: design-for-replay#act-only-after-stored.
- t98 A webhook outcome already stored under the same processor charge
  id stores nothing new. Source:
  design-for-replay#outside-effect-once-per-event.
- t124 The webhook arrives at `POST /cardprocessor/webhooks`. Source:
  the session's pick, named for the sender.
- t82 No copy of the processor's response is kept. An outcome event
  holds the processor's charge id, amount, charge date and outcome.
  Source: the session's pick, owner deferred. t73 accepted the losses,
  and finance needs only those values.
- t73 Losses accepted by the owner, in their words:
  - (a) A charge deleted at the processor: "I accept it."
  - (b) A charge the processor expires or removes: "I accept it,
    whatever their retention limit is, because our events keep the
    amount, period and outcome finance needs."
  - (c) A charge gone before a rebuild fetches it: "I accept it for the
    same reason."
- t74 The rule-1 statement under tenets/practicality-beats-purity.md
  ("Robust in proportion to what a failure costs"): no customer is
  charged wrongly or twice. The one case left to be put right by hand
  is the processor failing to honour its own idempotency key. Source:
  owner.
- t128 Charge outcome failures are classified as follows. Source: t133
  and t71, since the key makes a retry safe. The owner accepted it on
  the condition that the same key means a charge never goes out twice,
  which t133 and t74 give.
  - A timeout or a 5xx is an unknown outcome. It is retried with the
    same key until the processor answers.
  - A decline is a final outcome and is stored.
- t99 The nightly run takes its "as of" date as input. Source:
  time-in-tests#controlled-clock-as-collaborator.
- t114 The scheduler works out "today" in Europe/Stockholm (t80,
  owner: finance closes each month in Stockholm) and passes it as the
  run's "as of" date. Source: t80 and
  utc-computation#utc-unless-one-zone-matters.
- t104 That date computation is tested east and west of Stockholm, at
  moments that fall on different dates there. Source:
  utc-computation#test-east-and-west.
- t100 Deciding which subscriptions are due is a pure function of the
  subscriptions and the date. Source: time-in-tests#how-tests-get-times.

**Erasure**
- t94 Erasure is a tombstone that removes name, email and card
  reference. Amounts and dates stay under the customer's anonymous id
  (t136). Source: t68, owner, and the owner's review of S7.
- t136 Each customer gets a random anonymous id when created, or when
  brought over by the migration. Subscription and charge events name
  the customer only by that id. The link between the customer id and
  the anonymous id lives only in `customer_events`, which the tombstone
  removes. Source: the owner's review of S7 ("Amounts and dates stay
  under an anonymous id, and R1's CSV must show only that id").
- t119 Erasure first cancels the subscription, recorded with `by`
  erasure, then erases. No charge may run after an erasure request.
  Source: owner.
- t120 Support asks for erasure through the dashboard, which calls
  `POST /customers/{id}/erasure` (t123, the session's pick: matches
  the resource). Source: owner.
- t95 Erasure asks the processor to delete the stored card, as a
  reaction recorded as an event. Source: t69, owner.
- t129 A repeated erasure request for an erased customer is answered
  200 and stores nothing new. Source: the session's pick, so dashboard
  retries are safe.
- t130 Card-deletion failures are classified as follows. Source: the
  session's pick, the same rule as t128.
  - A timeout or a 5xx is retried.
  - "card not found" counts as done.
  - Any other refusal raises an alert, and the erasure stays recorded.

**Migration (one-off)**
- t84 It is a standalone script outside the service packages, and
  t125 makes it one SQL script run with psql. Source: the session's
  pick, owner deferred, quickest for a one-off.
- t85 All its events are stored in one transaction. Source: the
  session's pick, owner deferred, so a failure stores none.
- t86 A rerun skips subscriptions already brought over. Source: the
  session's pick, owner deferred.
- t87 Writes to `subscriptions` are held for its transaction. Source:
  the session's pick, owner deferred.
- t88 There are no unit tests. A check compares every old row with its
  "brought over" event instead. Source: t76, owner, recorded under
  practicality-beats-purity#undocumented-deviation.
  - Following the rule would cost: a tested Kotlin importer, days of
    work for code run once.
  - Skipping it gains: the script is written quickly, as asked.
  - How the result is checked instead: the comparison check, which must
    report zero differing rows.

**Slicing, rollout and signals**
- t46 No slice 0: the events tables and projector live in the Postgres
  and process already running. Source:
  thin-vertical-slice#needs-slice-zero.
- t47 Each part the request names is its own vertical slice, starting
  with the history of changes made through billing. Source:
  thin-vertical-slice#one-slice-not-split.
- t102 Charges are two vertical slices, one per trigger: the outcome in
  the charge response, and an outcome arriving by webhook. Source:
  thin-vertical-slice#one-slice-not-split.
- t135 Switching `charges_via_events` off or on mid-cycle is its own
  vertical slice (S10), because stopping the change (want 8) is a part
  someone uses apart from charging. Source:
  thin-vertical-slice#one-slice-not-split.
- Every slice below is vertical. No cut was made for size.
- t48 Each slice ships and rolls back on its own. Source:
  many-more-much-smaller-steps#shared-rollback-fate.
- t49 No story mixes structural and behavioural change. Source:
  many-more-much-smaller-steps#mixed-structural-behavioral.
- t50 The history endpoint has no flag. Source:
  flag-your-changes#decide-what-needs-flag.
- t51 `subscription_writes_via_events` turns on writing changes
  through events. Source: flag-your-changes#decide-what-needs-flag.
- t52 `charges_via_events` turns on charging from events. Source: same
  step.
- t53 Both are rollout flags, removed in their own change once fully
  on. Source: flag-your-changes#remove-rollout-flags.
- t54 Both are turned on for a small share of subscriptions first and
  widened as the signals stay healthy. Source:
  flag-your-changes#activate-progressively.
- t101 Each flag state gets the same scenarios. Source:
  flag-your-changes#wire-behind-flag-off.
- Stopping the change (want 8) is turning a flag off.
  - With `subscription_writes_via_events` off, the old path writes the
    row and the trigger keeps the history.
  - With `charges_via_events` off, the old run charges with the same
    key as the new path and stores its outcomes too (t133, t134).
    Either path's charge is seen by the other, and the processor
    refuses to take one twice.
- t55 An alert fires when a projector's checkpoint falls behind the
  newest event. Source: dont-fly-blind#no-failure-signals.
- t56 A nightly check compares the `subscriptions` rows with a rebuild
  from events, and alerts on any mismatch. Source: same step.
- t57 An alert fires on any subscription with two successful charges
  for one charge date. Source: same step.
- t58 An alert fires on the charge failure rate. Source: same step.
- t59 An alert fires on charge-due events still waiting after their
  date. Source: same step.
- t60 Signals measure rates and lags, not event counts. Source:
  dont-fly-blind#vanity-metrics.
- t61 The feature's reasoning lives in this design section. Source:
  say-it-once#feature-reasoning-in-design-doc.

---

## Epic 2: Finance rebuilds a past month's revenue

As a finance analyst, I need any past month's revenue rebuilt from the
kept history, so that I can check the month's books. (t77)

What is true after it ships (t78): finance can rebuild the revenue for
any month since the import from kept history, instead of having nothing
to rebuild from.

Out of scope:
- Months before the import (t81, owner).
- Revenue spread over the period a charge pays for (t79, owner: a
  month's revenue is the sum of successful charges in it).

### Verification

- Entry point: `GET /revenue/{yyyy-mm}`, which returns CSV (t115, the
  session's pick: one URL per month; t110, owner: a CSV download).
- What actor does next (t110, owner): finance downloads the CSV and
  reconciles it in a spreadsheet against the processor's payouts.
- CSV shape (t137, replacing t116 and t127). Source: the owner's
  review of S7, "R1's CSV must show only that id".
  - A header line `anonymous_id,amount,charge_date`.
  - One row per successful charge, ordered by charge date and then
    anonymous id.
  - A last row `total,<sum>,`.
  - Amounts have two decimals and no currency.
  - No customer id or subscription id appears, since either could lead
    back to a person through another service.
- A charge's month is the month of its charge date (t109, owner). Month
  boundaries are Stockholm time (t80, and the owner's review of R1).
  - A charge date is a Stockholm calendar date: the scheduler works out
    "today" in Europe/Stockholm and passes it as the run's "as of" date
    (t114).
  - So a charge whose run starts at 00:30 Stockholm on 1 April counts
    in April, even though that moment is still 31 March in UTC.
  - The month of a calendar date needs no zone, so revenue never turns
    an instant into a month itself.
- E2E tests are in Kotlin against real Postgres, with the card
  processor stubbed (t108,
  testing__black-box-integration#real-inside-stub-outside). Charges
  enter through the nightly run with its "as of" date as input (t99).
- Unit tests are in Kotlin on JUnit 5 (t15). Summing a month and
  choosing which charges fall in it are unit-tested (t16).
- The definition of done is one happy and one unhappy scenario (t111
  approved; t112 chose the erased customer):

```gherkin
Scenario: finance rebuilds a past month's revenue
  Given subscription S charged 10.00 by the nightly run for 2019-03-10
  And subscription T charged 20.00 by the nightly run for 2019-03-20
  And subscription U charged 20.00 by the nightly run for 2019-04-10
  When finance asks for the revenue of 2019-03
  Then the revenue is 30.00
  And the lines are 10.00 under S's customer's anonymous id and 20.00 under T's

Scenario: an erased customer's charge still counts in its month
  Given customer C named "Ada Lund" with anonymous id A
  And C's subscription S charged 10.00 by the nightly run for 2019-03-10
  And C erased through the support dashboard
  When finance asks for the revenue of 2019-03
  Then the revenue is 10.00
  And the line for 10.00 carries A
  And the CSV holds no "Ada Lund", no C's customer id and no S's subscription id
```

- The owner's review of S7 changed what a line carries. These two
  scenarios now say "anonymous id" where the approved t111 and t112
  drafts said "S" and "C's id".
- Unhappy-path ranking (t112, owner). The two failures, both wrong
  results, are an erased customer's charge dropping out, and a charge
  near midnight landing in the wrong month. The owner picked the
  erased customer. The month boundary is computation, proven in unit
  tests (testing#push-tests-down).

### Architecture

- t25 Capability `revenue`. Source: the prompt.
- t30 It reads charge events only through `charges`' and
  `subscriptions`' exports. Source:
  boundary-communication#remove-back-doors.
- The month's revenue is a pure function of the charge events and the
  month. It holds no stored state, so a stop needs no replay. Source:
  compute-or-coordinate#logic-apart-from-collaborators.
- t105 No flag: it is a new endpoint. Source:
  flag-your-changes#decide-what-needs-flag.
- t106 It stays one slice. Source:
  thin-vertical-slice#one-slice-not-split.
- t107 An alert fires on the revenue read's error rate. Source:
  dont-fly-blind#no-failure-signals.
- t103 is replaced by t114: because a charge's month comes from a
  calendar date (t109), Stockholm time is used only where the scheduler
  works out "today".

---

## Epic 1 stories

### S1. Show support each change made through billing

Slice 1, the walking skeleton.

As a support agent, I need each change made through billing's API kept
with when and by whom, so that I can tell a customer what happened to
their subscription.

Out of scope: changes written straight to the table (S2), plan renames
(S3), existing subscriptions (S4).

Acceptance:

```gherkin
Background:
  Given plan Basic at 10.00
  And plan Pro at 20.00

Scenario Outline: a change through billing's API is kept with who made it
  Given customer C's subscription S created through the billing API on plan Basic at 10.00
  And subscription_writes_via_events is <flag>
  When <caller> changes S's <field> to <value> through the billing API
  Then S's history, read through the billing API, holds 2 entries, oldest first
  And the first entry is S created on Basic at 10.00, by customer
  And the second entry is S's <field> changed from <old> to <value>, by <caller>
  And S read through the billing API has <field> <value>

  Examples:
    | flag | caller            | field             | old        | value      |
    | on   | customer          | plan              | Basic      | Pro        |
    | on   | support_dashboard | status            | active     | paused     |
    | on   | invoicing         | next charge date  | 2027-01-05 | 2027-01-15 |

Scenario: with the flag off a change still takes effect
  Given customer C's subscription S created through the billing API on plan Basic at 10.00
  And subscription_writes_via_events is off
  When the customer changes S's plan to Pro through the billing API
  Then S read through the billing API has plan Pro at 20.00
```

- `GET /subscriptions/{id}/history` for an unknown subscription answers
  404.

Black-box: the plan row of the outline, with the flag on.

Constraints:
- With the flag on, the projector is the only writer of the row, and
  the API answers only after the projector has applied the event (t35).
- This story creates `subscription_events`, `reaction_checkpoints` and
  `plans`, each in its own timestamped migration (t126).
- Subscription events name the customer only by a random anonymous id
  minted when the customer is created. Events are never edited (t34),
  so this has to hold from the first event (t136).

Notes:
- The epic's happy path uses Starter and Team, so it passes once S3 has
  renamed the plans. This story is the first step toward it.
- The flag-off history of a change comes from S2's trigger.

### S2. Keep changes invoicing and the dashboard write straight to the table

As a support agent, I need changes written straight to the
subscriptions table kept with who made them, so that a subscription's
history has no gaps while invoicing and the dashboard still write
directly.

Out of scope: moving those services to the API (S8), ending their
access (S9).

Acceptance:

```gherkin
Scenario Outline: a direct write is kept with the service that made it
  Given customer C's subscription S created through the billing API on plan Basic at 10.00
  When <service> sets S's <column> to <value> in the subscriptions table
  Then S's history, read through the billing API, holds 2 entries, oldest first
  And the second entry is S's <field> changed from <old> to <value>, by <service>

  Examples:
    | service           | column            | field            | old        | value      |
    | invoicing         | status            | status           | active     | past_due   |
    | invoicing         | next_charge_date  | next charge date | 2027-01-05 | 2027-01-15 |
    | support_dashboard | status            | status           | active     | cancelled  |
    | support_dashboard | plan              | plan             | Basic      | Pro        |

Scenario: a change through billing's API is kept once
  Given customer C's subscription S created through the billing API on plan Basic at 10.00
  And subscription_writes_via_events is on
  When the customer changes S's plan to Pro through the billing API
  Then S's history holds 2 entries

Scenario: with the flag off a change through billing's API is kept with its caller
  Given customer C's subscription S created through the billing API on plan Basic at 10.00
  And subscription_writes_via_events is off
  When the customer changes S's plan to Pro through the billing API
  Then S's history holds 2 entries
  And the second entry is S's plan changed from Basic to Pro, by customer
```

Black-box: the invoicing status row, which is the epic's unhappy path.

Constraints:
- The trigger stores its event in the same transaction as the write it
  records.
- The trigger skips writes made by the projector's login.
- The trigger exists only until S9 (t63, recorded as an exception to
  design-for-replay#state-only-from-projectors).
- The old write path names its caller in a transaction-local setting
  that the trigger reads (t118).

Depends on: S1.

### S3. Show the plan a customer was on across the rename

As a support agent, I need a past entry to show the plan's name then
and its name now, so that I can tell a customer what they were on
before the rename.

Out of scope: prices, which the rename leaves unchanged (t66).

Acceptance:

```gherkin
Background:
  Given plan Basic at 10.00

Scenario: an entry from before the rename shows both names
  Given customer C's subscription S created through the billing API on plan Basic at 10.00
  And the operator renamed Basic to Starter
  When support reads S's history through the billing API
  Then the first entry shows plan "Basic (now Starter)"

Scenario: an entry after the rename shows only the new name
  Given the operator renamed Basic to Starter
  And customer C's subscription S created through the billing API on plan Starter at 10.00
  When support reads S's history through the billing API
  Then the first entry shows plan "Starter"

Scenario: the rename leaves subscriptions and their table columns as they were
  Given customer C's subscription S created through the billing API on plan Basic at 10.00
  When the operator renames Basic to Starter
  Then S read through the billing API has price 10.00
  And S's history holds 1 entry
  And the subscriptions table's plan column for S reads "Basic"
  And the subscriptions table's plan_id column for S reads basic
```

- Renaming a plan to a name another plan has is answered 409 and stores
  nothing.

Black-box: none.

Constraints:
- The rename is a "plan renamed" event in `plan_events`, made through
  `POST /plans/{id}/rename` (t117).
- The old `plan` column changes only in S9 (t66).

Notes:
- The production rename is Basic to Starter and Pro to Team (t66).

Depends on: S1.

### S4. Bring over the 400,000 existing subscriptions

As a support agent, I need every existing subscription's history to
start from its state at the import, so that a subscription from before
this work still has a past to read.

Out of scope: any history before the import (t81).

Acceptance:

```gherkin
Scenario: an existing subscription is brought over with its current values
  Given existing subscription S on plan Basic at 10.00, active, with next charge date 2027-01-05, and no history
  When the migration runs
  Then S's history, read through the billing API, holds 1 entry
  And that entry is S brought over on Basic at 10.00, active, with next charge date 2027-01-05, by migration

Scenario: a rerun brings nothing over twice
  Given existing subscription S brought over by the migration
  When the migration runs again
  Then S's history holds 1 entry
```

- After the production run, the comparison check reports zero rows
  whose brought-over event differs from the row in plan, price, status
  or next charge date.
- The comparison check lists each differing row by subscription id.

Black-box: none.

Constraints:
- All events are stored in one transaction, which holds writes to
  `subscriptions` for its length (t85, t87).
- No unit tests. The comparison check replaces them (t88, owner's
  exception recorded in the epic).
- One SQL script run with psql, outside the service packages (t84,
  t125).
- Each brought-over subscription's event names its customer only by a
  newly minted anonymous id (t136).

Depends on: S2, so writes after the import are kept.

### S5. Charge each subscription once for each charge date

As a support agent, I need each charge kept in a subscription's history
with its outcome, so that I can tell a customer what they were charged
and when.

Out of scope: outcomes that arrive only by webhook (S6).

Acceptance:

```gherkin
Background:
  Given plan Starter at 10.00

Scenario Outline: the nightly run charges only what is due
  Given subscription S on Starter at 10.00, <status>, with next charge date <next>
  And charges_via_events is on
  When the nightly charge run runs for 2019-03-10
  Then the processor received <count> charges for S

  Examples:
    | status    | next       | count |
    | active    | 2019-03-10 | 1     |
    | active    | 2019-03-09 | 1     |
    | active    | 2019-03-11 | 0     |
    | paused    | 2019-03-10 | 0     |
    | cancelled | 2019-03-10 | 0     |

Scenario: a successful charge is kept and moves the next charge date
  Given subscription S on Starter at 10.00, active, with next charge date 2019-03-10
  And charges_via_events is on
  When the nightly charge run runs for 2019-03-10
  Then S's history ends with S charged 10.00 for 2019-03-10, by charge_run
  And S's next charge date is 2019-04-10

Scenario: a second run for the same date charges nothing more
  Given subscription S charged 10.00 by the nightly run for 2019-03-10
  When the nightly charge run runs for 2019-03-10 again
  Then the processor received 1 charge for S in all

Scenario: a charge whose outcome was never stored is retried under the same key
  Given subscription S on Starter at 10.00, active, with next charge date 2019-03-10
  And the processor timed out on S's charge for 2019-03-10
  When the nightly charge run runs for 2019-03-10 again
  Then the processor received S's charge for 2019-03-10 twice, both times with the same idempotency key
  And S's history holds one charged entry for 2019-03-10

Scenario: a run stopped after the processor charged is rerun without charging twice
  Given subscription S on Starter at 10.00, active, with next charge date 2019-03-10
  And the nightly run for 2019-03-10 stopped after the processor took S's charge and before billing stored the outcome
  When the nightly charge run runs for 2019-03-10 again
  Then the processor received S's charge for 2019-03-10 twice, both times with the same idempotency key
  And the processor took 1 charge for S
  And S's history holds one charged entry for 2019-03-10

Scenario: a run that crosses midnight does not overlap the next night's run
  Given subscription S on Starter at 10.00, active, with next charge date 2019-03-10
  And the nightly run for 2019-03-10 stored S's charge due for 2019-03-10 and has not yet sent it
  When the nightly charge run runs for 2019-03-11
  Then the processor received 1 charge for S in all
  And S's history holds one charged entry for 2019-03-10

Scenario: a declined charge is kept and its next attempt gets a new key
  Given subscription S on Starter at 10.00, active, with next charge date 2019-03-10
  And the processor declined S's charge for 2019-03-10 with reason "insufficient_funds"
  When the nightly charge run runs for 2019-03-11
  Then S's history holds S's charge of 10.00 for 2019-03-10 failed with "insufficient_funds", by charge_run
  And the processor received a second charge for S for 2019-03-10 with a different idempotency key from the first

Scenario Outline: the nightly run is for today's date in Stockholm
  When the scheduler starts the nightly run at <instant>
  Then the run is for <date>

  Examples:
    | instant                   | date       |
    | 2019-04-01T00:30:00+03:00 | 2019-03-31 |
    | 2019-03-31T18:30:00-04:00 | 2019-04-01 |
    | 2019-01-02T01:30:00+03:00 | 2019-01-02 |
    | 2019-01-01T17:30:00-05:00 | 2019-01-01 |
```

Black-box: "a second run for the same date charges nothing more".

Constraints:
- A charge is a reaction to a stored charge-due event, and its key is
  the subscription id, charge date, attempt number and reaction name
  (t43, t133).
- The store refuses a second charge-due event for the same
  subscription, charge date and attempt (t132).
- A charge's date is S's next charge date when the run found it due,
  not the run's "as of" date (t132).
- Each outcome event is stored before the next charge date moves (t45).
- Only the processor failing to honour its key may be put right by hand
  (t74).
- This story creates `charge_events` in its own timestamped migration
  (t126).

Notes:
- The monthly move of the next charge date is A7.
- Trying again after a decline is billing's existing rule (A12).
- The Stockholm outline is proven in unit tests with the instant passed
  in (t12, t104). Its rows come from both sides of Stockholm, and from
  both summer and winter time.
- Signals t57, t58 and t59 go live with this story's flag.

Depends on: S2.

### S10. Keep billing correct when charging from events is switched off or on

As the owner stopping the change, I need charging switched between the
old run and the event path mid-cycle without a charge lost or doubled,
so that customers' billing stays correct when I stop the change.

Acceptance:

```gherkin
Background:
  Given plan Starter at 10.00
  And subscription S on Starter at 10.00, active, with next charge date 2019-03-10

Scenario: a date the old run charged is not charged again after the flag turns on
  Given charges_via_events is off
  And the nightly charge run ran for 2019-03-10
  When charges_via_events is turned on
  And the nightly charge run runs for 2019-03-10 again
  Then the processor took 1 charge for S

Scenario: a date the event path charged is not charged again after the flag turns off
  Given charges_via_events is on
  And the nightly charge run ran for 2019-03-10
  When charges_via_events is turned off
  And the nightly charge run runs for 2019-03-10 again
  Then the processor took 1 charge for S
  And S read through the billing API has next charge date 2019-04-10

Scenario: a charge due but not yet sent when the flag turns off is taken once
  Given charges_via_events is on
  And S's charge due for 2019-03-10 stored and not yet sent
  When charges_via_events is turned off
  And the old nightly run runs for 2019-03-10
  And charges_via_events is turned on again
  Then the processor took 1 charge for S
  And S's history holds one charged entry for 2019-03-10

Scenario: a charge the old run takes still reaches finance
  Given charges_via_events is off
  When the nightly charge run runs for 2019-03-10
  Then S's history ends with S charged 10.00 for 2019-03-10, by charge_run
```

Black-box: "a charge due but not yet sent when the flag turns off is
taken once".

Constraints:
- The old charge path sends the same key as the event path and stores
  its outcomes in `charge_events` (t133, t134).
- When the event path is switched back on, the charge reaction sends a
  pending charge-due only if no outcome is stored for that subscription,
  date and attempt.

Notes:
- "The processor took" means the stub answers a repeated key with the
  first call's result, as the real processor does (t71).
- Turning the flag on or off is how the owner stops the change (want 8).

Depends on: S5.

### S6. Keep a charge outcome the processor reports later

As a support agent, I need a charge outcome reported by webhook kept
once, so that a subscription's history shows every charge exactly once.

Acceptance:

```gherkin
Scenario: an outcome reported only by webhook is kept
  Given subscription S's charge of 10.00 for 2019-03-10 sent with no outcome in the response
  When the processor's webhook reports charge "ch_1" for it succeeded
  Then S's history ends with S charged 10.00 for 2019-03-10, by charge_run
  And the webhook is answered 200

Scenario: an outcome in both the response and the webhook is kept once
  Given subscription S charged 10.00 by the nightly run for 2019-03-10 as charge "ch_1"
  When the processor's webhook reports charge "ch_1" succeeded
  Then S's history holds one charged entry for 2019-03-10
  And the webhook is answered 200

Scenario: a webhook billing cannot store is not answered as handled
  Given subscription S's charge of 10.00 for 2019-03-10 sent with no outcome in the response
  And billing's event store is unavailable
  When the processor's webhook reports charge "ch_1" for it succeeded
  Then the webhook is answered 503
```

- A webhook with a bad signature is answered 401 and stores nothing
  (A9).
- A webhook naming a charge billing never requested is answered 400 and
  stores nothing.

Black-box: "an outcome in both the response and the webhook is kept
once".

Constraints:
- The outcome event is stored before the 200 is sent (t97).

Notes:
- The endpoint is `POST /cardprocessor/webhooks` (t124).

Depends on: S5.

### S7. Erase a customer and keep their charges for the books

As a support agent handling an erasure request, I need the customer's
name, email and card reference gone from billing, so that billing no
longer knows who they were.

Out of scope: the customer's copies in invoicing, the dashboard or any
other service (t121).

Acceptance:

```gherkin
Background:
  Given customer C named "Ada Lund" with email "ada@example.com" and card reference "card_123"
  And C's subscription S active on Starter at 10.00

Scenario: support erases a customer with an active subscription
  When a support agent asks for C's erasure through the support dashboard
  Then S's history ends with S's status changed from active to cancelled, by erasure
  And C read through the billing API answers 404
  And the processor received one request to delete card "card_123"
  And S's history holds no "Ada Lund", "ada@example.com" or "card_123"

Scenario: an erased customer's charges stay under the anonymous id only
  Given C's anonymous id A
  And S charged 10.00 by the nightly run for 2019-03-10
  When a support agent asks for C's erasure through the support dashboard
  Then billing's events hold S's charge of 10.00 for 2019-03-10 under A
  And no event in billing links A to C's customer id

Scenario: no charge runs after an erasure request
  Given S's charge of 10.00 for 2019-03-10 decided due and not yet sent
  And a support agent asked for C's erasure through the support dashboard
  When the charge reaction runs
  Then the processor received no charge for S

Scenario Outline: the card deletion is retried until the processor settles it
  Given a support agent asked for C's erasure through the support dashboard
  And the processor answers the card deletion with <answer>
  When the erasure reaction runs
  Then the card deletion is <state>

  Examples:
    | answer           | state              |
    | timeout          | waiting to retry   |
    | 503              | waiting to retry   |
    | "card not found" | done               |
    | 403              | failed and alerted |

Scenario: an existing customer brought over is erased the same way
  Given C brought over by the migration
  When a support agent asks for C's erasure through the support dashboard
  Then C read through the billing API answers 404
```

- A repeated erasure request for C is answered 200 and stores nothing
  new (t129).
- The tombstone stays, with when and "customer request" as the reason,
  and none of the removed content.

Black-box: "support erases a customer with an active subscription".

Constraints:
- The tombstone removes every event in `customer_events` that holds C's
  personal data or the link between C's customer id and C's anonymous
  id. A projector rebuild after it holds no name, email or card
  reference for C (t34, t94, t136).
- Subscription and charge events name the customer only by the
  anonymous id, which is minted at creation or bring-over (t136).
- The charge reaction checks for an erasure request before calling the
  processor, in the same step that reads the subscription's status
  (t119).
- The migration script brings customers over in its one transaction,
  and the comparison check covers them too (t85, t88).
- This story creates `customer_events` in its own timestamped migration
  (t126).

Notes:
- The endpoint is `POST /customers/{id}/erasure`, called by the
  dashboard (t120, t123).

Depends on: S4, S5.

### S8. Let invoicing and the dashboard make their changes through billing

As a support agent, I need changes from invoicing and the dashboard
made through billing's API to show who made them, so that the history
names who did what once those services stop writing the table.

Out of scope: changing invoicing's or the dashboard's code; their own
teams move them (t62).

Acceptance:

```gherkin
Scenario Outline: each change invoicing and the dashboard make is accepted through the API
  Given customer C's subscription S created through the billing API on plan Starter at 10.00
  When <caller> changes S's <field> to <value> through the billing API
  Then S's history ends with S's <field> changed from <old> to <value>, by <caller>

  Examples:
    | caller            | field            | old        | value      |
    | invoicing         | status           | active     | past_due   |
    | invoicing         | next charge date | 2027-01-05 | 2027-01-15 |
    | support_dashboard | status           | active     | cancelled  |
    | support_dashboard | status           | active     | paused     |
    | support_dashboard | plan             | Starter    | Team       |
```

- A change billing's existing rules refuse is answered with billing's
  error shape (A10) and stores no event.
- The API reference lists each endpoint invoicing and the dashboard
  use, with the date their direct table access ends.

Black-box: the support_dashboard plan row.

Constraints:
- Invoicing's and the dashboard's expectations of these endpoints run
  as contract tests in billing's suite (t10).
- The invoicing and dashboard teams get a few weeks' notice of the end
  date (t62).

Depends on: S2.

### S9. Refuse direct writes once invoicing and the dashboard have moved

As a support agent, I need every change to come through billing, so
that no change can reach a subscription without billing's rules and
its history.

Acceptance:

```gherkin
Scenario: a direct write from invoicing is refused
  Given customer C's subscription S on Starter at 10.00, active
  When invoicing sets S's status to past_due in the subscriptions table
  Then the write is refused for lack of permission
  And S's history holds 1 entry
```

- Invoicing's and the dashboard's database logins have no access to
  the `subscriptions` table.
- The trigger from S2 no longer exists.
- The `plan` column holds each plan's current name: "Starter", "Team".

Black-box: none.

Constraints:
- This lands only after both teams have confirmed they have moved to
  the API (t62, t92).

Depends on: S3, S8.

---

## Epic 2 stories

### R1. Download a past month's revenue

Slice 1, the walking skeleton; the epic's only slice (t106).

As a finance analyst, I need a past month's successful charges and
their total as CSV, so that I can check the month's books against the
processor's payouts.

Out of scope: months before the import (t81).

Acceptance:

```gherkin
Background:
  Given plan Starter at 10.00

Scenario Outline: a charge counts in the month of its charge date
  Given subscription S charged 10.00 by the nightly run for <date>
  When finance asks for the revenue of <month>
  Then the revenue is <total>

  Examples:
    | date       | month   | total |
    | 2019-03-31 | 2019-03 | 10.00 |
    | 2019-04-01 | 2019-03 | 0.00  |
    | 2019-03-01 | 2019-03 | 10.00 |
    | 2019-02-28 | 2019-03 | 0.00  |

Scenario Outline: a month's boundary is Stockholm midnight
  Given subscription S on Starter at 10.00, active, with next charge date <due>
  And the scheduler started the nightly run at <instant>
  When finance asks for the revenue of <month>
  Then the revenue is <total>

  Examples:
    | due        | instant              | month   | total |
    | 2019-04-01 | 2019-03-31T22:30:00Z | 2019-04 | 10.00 |
    | 2019-04-01 | 2019-03-31T22:30:00Z | 2019-03 | 0.00  |
    | 2019-03-31 | 2019-03-31T21:30:00Z | 2019-03 | 10.00 |

Scenario: a declined charge does not count
  Given subscription S's charge of 10.00 for 2019-03-10 declined with "insufficient_funds"
  When finance asks for the revenue of 2019-03
  Then the revenue is 0.00

Scenario: an erased customer's charge still counts in its month
  Given customer C named "Ada Lund" with anonymous id A
  And C's subscription S charged 10.00 by the nightly run for 2019-03-10
  And C erased through the support dashboard
  When finance asks for the revenue of 2019-03
  Then the revenue is 10.00
  And the line for 10.00 carries A
  And the CSV holds no "Ada Lund", no C's customer id and no S's subscription id
```

- The CSV starts with `anonymous_id,amount,charge_date`.
- Rows are ordered by charge date, then anonymous id.
- The last row is `total,<sum>,`, with amounts in two decimals and no
  currency.
- A month that isn't `yyyy-mm` is answered 400.

Black-box: the epic's pair, the happy path and "an erased customer's
charge still counts in its month".

Notes:
- In the Stockholm outline, 22:30Z on 31 March 2019 is 00:30 on 1 April
  in Stockholm (summer time began that night), and 21:30Z is 23:30 on
  31 March. The outline is proven with the instant passed in, as S5's
  outline is (t12).

Depends on: S5, S7.

---

## Dependency summary

- S1 comes first.
- After S1, S2 and S3 can run in parallel.
- After S2, S4, S5 and S8 can run in parallel.
- S6 and S10 follow S5. They can run in parallel: S6 touches the
  webhook, and S10 touches the old charge run.
- S7 follows S4 and S5.
- S9 follows S3 and S8, and lands only once both teams have moved to
  the API.
- R1 follows S5 and S7.
- Shared resources are settled in epic 1's design:
  - Migration file naming (t126).
  - Which story creates which table (t126).
  - The history entry shape (t122).
  - The error shape (A10).
- S2, S5 and S8 all reach the write path through the S1 projector, so
  whichever lands second rebases on the first.
