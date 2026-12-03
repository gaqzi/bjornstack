# Subscription history and monthly revenue rebuild

Two epics from one session, filed together. Epic A keeps every change to a
subscription; Epic B rebuilds a closed month's revenue from what Epic A keeps.

Every design choice below names who decided it: a strategy step cited as
`<strategy>#<id>`, the owner's answer as "owner (tN)", the owner's first
prompt in quotes, "the session's pick, owner deferred" for an item the owner
handed back, or "the session's pick" for a builder's choice no actor would
notice. The thread numbers (tN) are the session's.

---

## Epic A: Subscription history

As a support agent, I need every change to a subscription kept, so that I can
tell a customer what happened to their subscription and when, including when
they dispute a charge.

Out of scope:
- No change to prices. Plans are only renamed, Basic to Starter and Pro to
  Team, with prices unchanged.
- No change to when a charge is due. Only how it's recorded and kept.
- No history for tables other than subscriptions.

What is true after Epics A and B ship (owner, t4): every change to every
subscription, including the 400,000 brought over, is kept and readable;
support can see it and finance can rebuild any past month from it, and no
charge goes out wrongly or twice.

## Epic B: Monthly revenue rebuild

As a finance analyst, I need the revenue of any past month rebuilt from the
subscription history, so that I can close the books for that month and get
the same revenue figure whenever it is rebuilt.

Out of scope:
- No new reports for finance beyond the monthly revenue rebuild and its
  per-plan breakdown.
- Months before the migration; they stay with finance's current source
  (owner, t30).
- Provisional figures for a month not yet ended (owner, t125).

---

## Design

### Verification decisions

| t | Decision | Decided by |
|---|----------|------------|
| t5 | The black-box tests are written in Kotlin. | "It is written in Kotlin with Spring and Postgres" |
| t6 | The unit tests are written in Kotlin. | "It is written in Kotlin with Spring and Postgres" |
| t7 | The unit tests run on JUnit 5. | the session's pick: Spring's default test runner |
| t8 | Billing and its own Postgres run for real in black-box tests. | testing__black-box-integration#real-inside-stub-outside |
| t9 | The card processor is stubbed at its network boundary in black-box tests. | testing__black-box-integration#real-inside-stub-outside |
| t10 | Invoicing and the support dashboard are not started in black-box tests; each test makes their calls itself. | testing__black-box-integration#real-inside-stub-outside |
| t11 | Consumer contract tests cover only the card-processor calls and responses billing uses, against a stub. | testing__contract#identify-what-you-use |
| t12 | Invoicing's and the dashboard's expectations of billing run against billing as contract tests. | testing__contract#run-contracts-against-implementation |
| t13 | A failing contract from invoicing or the dashboard blocks the change. | testing__contract#failing-contract-blocks-change |
| t14 | No compliance suite: one card processor, stubs only. | guidance/index.md, compliance-test-suites (skip) |
| t15 | Every rule over events and amounts is proven in unit tests, not through the entry points. | testing#push-tests-down |
| t16 | Every decision that depends on a time is unit-tested with the times passed in as data. | time-in-tests#how-tests-get-times |
| t17 | API unhappy path: a change whose history entry cannot be stored is refused, and the subscription stays as it was. | testing__black-box-integration#one-happy-one-unhappy |
| t18 | Direct-write unhappy path: a direct write whose history entry cannot be stored fails, and the row stays as it was. | testing__black-box-integration#one-happy-one-unhappy |
| t19 | Charge-run unhappy path: a rerun after a stop between the processor accepting a charge and billing recording it. | testing__black-box-integration#one-happy-one-unhappy |
| t20 | Rebuild unhappy path: a rebuild after a customer in that month was erased gives the same figure. | owner (t2) |
| t21 | Entry points: billing's HTTP API (plan changes and cancels exist today), the nightly charge run (exists), and a new history read. | owner (t21) |
| t22 | All plans are billed monthly; after a charge the next charge date moves one month on. | owner (t22) |
| t23–t26 | Happy paths for the API, direct writes, the charge run and the migration, as drafted. A charge must never go out twice. | owner (t23–t26) |
| t27 | Migration unhappy path: a row that can't be brought over is reported, not silently left without history. | owner (t27) |
| t28 | Finance's entry point is `GET /revenue/{yyyy-mm}` on billing. | owner (t28) |
| t29 | A month's revenue is the successful charges made that month. | owner (t29) |
| t30 | Only months from the migration onward can be rebuilt. | owner (t30) |
| t31 | A late correction lands in the month it is recorded; a closed month's figure never changes. | owner (t31) |
| t32 | The rebuild happy path, as drafted. | owner (t32) |
| t33 | Support reads each history entry to the customer and, in a dispute, matches it against the charge in question. | owner (t33) |
| t34 | Finance posts the month's figure to the ledger as that month's closed revenue, broken down per plan; no per-subscription detail. | owner (t34) |
| t35 | The rebuild test uses charges dated March 2020, stored before the service starts; not a controlled clock: nothing here unfolds over time. | time-in-tests#how-tests-get-times (owner deferred, settled by the rule) |
| t36 | "A charge must never go out twice" is the charge run's unhappy path (t19). | owner (t25) |
| t37 | The migration has no black-box pair and no unit tests; its check against the old rows proves t26 and t27. | owner (t26) |
| t92 | Finance posts each per-plan line to that plan's own revenue account. | owner (t92) |

### Architecture

#### Capabilities and structure

| t | Decision | Decided by |
|---|----------|------------|
| t38 | Billing's capabilities are subscriptions, charges and revenue. | domain-first-packaging#identify-domains |
| t39 | The subscription capability is named `subscriptions`. | "each customer's subscription is one row" |
| t40 | The charging capability is named `charges`. | "Charges go to a card processor" |
| t41 | The revenue capability is named `revenue`. | "rebuild the revenue for any past month" |
| t42 | Each capability is a top-level package of billing. | structure-is-intent#tree-shows-boundaries |
| t43 | `charges` and `revenue` never import `subscriptions`; a coordinator hands them stored events. | domain-first-packaging#no-sibling-domain-imports |
| t44 | A stored change is exported as `subscriptions.Change`. | domain-first-packaging#exports-extend-package-name |
| t45 | A month's figure is exported as `revenue.Month`. | domain-first-packaging#exports-extend-package-name |
| t46 | Everything else in each package starts unexported. | intentionally-public#default-unexported |
| t47 | Every rule is a pure function, kept apart from the code that touches the database, the processor or the clock. | compute-or-coordinate#logic-apart-from-collaborators |
| t48 | Coordinators receive the event store, the card processor client and the clock already set up. | testing__unit#collaborators-received-set-up |
| t84 | Erasure lives in `subscriptions`, as an erasure event on the subscription: erasure acts on one subscription's data. | the session's pick, owner deferred |
| t85 | The card processor wrapper is `cardpayments`: it names the job, not the vendor. | the session's pick, owner deferred |

#### Who owns the subscription data

| t | Decision | Decided by |
|---|----------|------------|
| t49 | The subscriptions table is data shared by billing, invoicing and the support dashboard. | boundary-communication#find-shared-data |
| t86 | Invoicing and the dashboard move all their reads and writes to billing's API within a few weeks; their direct table access is removed afterwards. | owner (t86) |
| t87 | Invoicing writes status (past due or cancelled after an unpaid invoice); the dashboard writes plan, price and next charge date when support changes a subscription. | owner (t87) |
| t102 | Billing owns every subscription field; invoicing and the dashboard change them only through billing's API. | boundary-communication#single-owner |
| t103 | Billing's API gains a write for each field invoicing and the dashboard write directly today. | owner (t87) |
| t104 | Their direct table access, and the capture trigger with it, are removed once both teams have moved. | owner (t86) |
| t124 | Billing's API has no single-subscription read today; one is added before invoicing moves (A9). | owner (t124) |
| t133 | Direct access is removed by rotating billing's database credentials so only billing holds them. | owner (t123) |

#### Events, current state and capture

| t | Decision | Decided by |
|---|----------|------------|
| t50 | Changes are stored as events in a new table in billing's Postgres. | tenets/design-for-replay.md, Small systems too |
| t51 | The existing subscriptions table stays as current state; billing writes it only through a projector. | "Invoicing and the support dashboard keep working throughout" |
| t52 | An API change is stored as an event, then projected, then answered. | design-for-replay#act-only-after-stored |
| t53 | The API answers only after the projector has applied the change's event. | tenets/design-for-replay.md, Terms |
| t88 | Until both teams have moved, direct writes are captured by a Postgres trigger on the subscriptions table that stores an event in the same transaction. The owner accepts the exception to design-for-replay#state-only-from-projectors for that period; the mechanism keeps invoicing's and the dashboard's writes working unchanged. | owner (t88) for the exception; the session's pick, owner deferred, for the mechanism |
| t105 | The trigger captures every write billing's projector didn't make, including billing's own in-place writes while the flag is off. | "Every change to a subscription is kept" |
| t123 | Invoicing, the dashboard and billing share one database role today; each team sets `application_name` on its connection (a one-line change on their side). | owner (t123) |
| t126 | The trigger records the connection's `application_name` as the change's source. | owner (t123) |
| t127 | Billing's projector connects as `application_name` "billing-projector", and the trigger skips its writes. | "Every change to a subscription is kept" (t105) |
| t128 | A direct write with no `application_name` is recorded with source unknown and raises an alert. | dont-fly-blind#no-failure-signals |
| t130 | The trigger also captures inserts, so a subscription created through any path is kept. | "Every change to a subscription is kept" |
| t113 | The capture trigger is live before the migration, and the migration skips rows that already have events: a captured event holds the whole row. | the session's pick |

The design-for-replay tenet has no id for its "Small systems too" and "Terms" sections.

#### Personal data and erasure

| t | Decision | Decided by |
|---|----------|------------|
| t98 | Billing holds a customer id, name, email and card reference; today erasure is support blanking name, email and card reference on the row by hand. | owner (t98) |
| t99 | After erasure, name, email and card reference are gone; amounts and dates stay for the books under an anonymous id. | owner (t99) |
| t106 | Stored events never hold the customer id, name, email or card reference; not editing events: stored events are never edited. | owner (t99); design-for-replay#events-unedited-tombstone-removal |
| t129 | Customer id, name, email and card reference live in a personal-data table keyed by subscription id, which the projector reads to fill the row. | owner (t106) |
| t138 | Events are keyed by a random history key; only the personal-data record maps that key to the subscription and its customer. | owner (t136) |
| t139 | Erasure deletes the personal-data record, mapping included, so the kept charges sit under a history key that nothing in billing links to the erased customer or their subscription. | owner (t136) |
| t107 | Erasure stores an erasure event naming the subscription, with no history key and no personal data; its reaction deletes the personal-data record and blanks customer id, name, email and card reference on the row. | design-for-replay#events-unedited-tombstone-removal |
| t108 | Erasure is a request to billing's API, replacing support blanking the row by hand. | owner (t86) |
| t141 | A rebuild of current state shows an erased subscription with its id and status only, since nothing links it to its events any more. | owner (t136) |

#### Plans and the rename

| t | Decision | Decided by |
|---|----------|------------|
| t89 | Today a subscriptions row stores the plan's name, such as "Basic". | owner (t89) |
| t90 | Basic becomes Starter and Pro becomes Team, prices unchanged, as one "plan renamed" event per plan. "Basic" and "Pro" written by invoicing or the dashboard are accepted as the renamed plan. | owner (t90) |
| t91 | A history entry shows the plan's name at the time of the change, with today's name beside it when it differs. | owner (t91) |
| t109 | Each event records a stable plan id along with the plan's name at the time. | owner (t91) |
| t110 | The subscriptions table shows "Starter" and "Team" from the moment of the rename. | owner (t90) |
| t132 | The rename is a request to billing's API that stores one "plan renamed" event. | owner (t90) |
| t93 | A month's per-plan line carries the plan's name when the month closes; a closed month keeps its names for good. | owner (t93) |
| t117 | A month's per-plan line carries the plan's name as it was when the month closed. | owner (t93) |

#### Charges and replay

| t | Decision | Decided by |
|---|----------|------------|
| t54 | The charge run stores "charge requested" before it calls the card processor. | design-for-replay#act-only-after-stored |
| t55 | Each processor outcome is stored as its own event before the next charge date moves. | design-for-replay#act-only-after-stored |
| t56 | A charge is only ever retried from its stored "charge requested" event, with that event's id and the reaction's name as the idempotency key. | design-for-replay#outside-effect-once-per-event |
| t94 | The card processor accepts an idempotency key and remembers it for 24 hours; billing learns the outcome in the reply. | owner (t94) |
| t95 | No webhook, so there is no acknowledgement to settle. | owner (t95) |
| t101 | Nothing changes on the processor's side beyond sending an idempotency key. | owner (t101) |
| t96 | Today a declined charge sets status past due and is retried the next night, up to three tries; then status becomes unpaid. The next charge date moves only when a charge succeeds. | owner (t96) |
| t114 | A declined charge keeps today's rule (t96), with each step stored as an event. | owner (t96) |
| t115 | Each nightly retry of a declined charge is a new "charge requested" with its own key. | owner (t96) |
| t97 / t116 | "No customer is charged twice" is a statement the owner holds billing to (practicality-beats-purity, "Robust in proportion to what a failure costs", case 1). A "charge requested" more than 24 hours old with no outcome is never retried; it raises an alert, and a person resolves that subscription by hand. That is the one case left to hand. | owner (t97) |
| t111 | Both charge paths, flag on and flag off, store "charge succeeded" for every successful charge. | "Finance can rebuild the revenue for any past month" |
| t112 | Charge recording is live before the migration runs. | owner (t30) |

#### Clock and zone

| t | Decision | Decided by |
|---|----------|------------|
| t57 | Revenue months are cut in Europe/Stockholm: finance closes each month in Stockholm time. | owner (t2); utc-computation#utc-unless-one-zone-matters |
| t58 | Every other time is kept and computed in UTC. | utc-computation#utc-unless-one-zone-matters |
| t59 | When a charge falls due stays as it is today. | "No change to when a charge is due" (out-of-scope line, owner t4) |
| t60 | A charge counts in the Stockholm month in which billing stores its success. | owner (t31) |
| t119 | Month tests use times east and west of Stockholm, on each side of midnight. | utc-computation#test-east-and-west |
| t125 / t134 | A rebuild of a month not yet ended in Stockholm is refused; no provisional figures. | owner (t125) |
| t131 | The first month that can be rebuilt is a setting, filled in once charge recording has been live for a whole Stockholm month. | owner (t30) |
| t118 | A rebuild of an earlier month is refused, with a reason naming the first month that can be rebuilt. | owner (t30) |

No time enters billing carrying a source offset people read, so no offset is kept.

#### Failures

| t | Decision | Decided by |
|---|----------|------------|
| t61 | A refused change is answered with 422, with the reason as data. | failure-identity#give-failure-identity |
| t62 | Storing an event checks the subscription's last version in the same transaction; a change against a stale version is answered with 409. | failure-identity#give-failure-identity |
| t135 | A change whose event can't be stored is answered with 503. | failure-identity#give-failure-identity |
| t63 | `cardpayments` turns the processor's errors into billing's own failures: declined (permanent: today's decline rule, t96) and unavailable (transient: no outcome is stored, and the next run retries with the same key inside the 24-hour window). | failure-identity#translate-at-entry |

Error shape on every endpoint: `{"error": <identity>, "reason": <text>, "subscription": <id>}`. A 404 is answered for an unknown subscription.

#### Flags, rollback and signals

| t | Decision | Decided by |
|---|----------|------------|
| t64 | The history and revenue endpoints ship without a flag: new endpoints are opt-in. | flag-your-changes#decide-what-needs-flag |
| t65 | Billing changing subscriptions through events sits behind its own flag, `subscription_changes_from_events`. | flag-your-changes#decide-what-needs-flag |
| t66 | Charging through events sits behind its own flag, `charges_from_events`. | flag-your-changes#decide-what-needs-flag |
| t67 | Both are rollout flags with their removal date written in code. | flag-your-changes#name-and-classify-flag |
| t68 | Each flag goes on for a small share of subscriptions first and widens while the signals hold. | flag-your-changes#activate-progressively |
| t69 | Each flag and its dead path are removed in their own change once fully on. | flag-your-changes#remove-rollout-flags |
| t70 | Turning `subscription_changes_from_events` off returns billing to updating the row in place; the trigger (t105) still keeps those changes, and the flag-off charge path still records successes (t111), so billing and the history both stay correct when the change is stopped. | "I can stop the change if something goes wrong" |
| t71 | Each story ships and rolls back on its own. | many-more-much-smaller-steps#shared-rollback-fate |
| t72 | No story mixes structural and behavioural change. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t73 | An alert fires when the projector's checkpoint falls behind the newest event. | dont-fly-blind#no-failure-signals |
| t74 | An alert fires when one subscription has two successful charges in one month. | dont-fly-blind#no-failure-signals |
| t75 | An alert fires when a charge reaction keeps failing. | dont-fly-blind#no-failure-signals |
| t76 | A nightly check compares each subscriptions row with its projection from events and alerts on any difference. | dont-fly-blind#no-failure-signals |
| t77 | The signals measure lag and mismatches, not counts of events processed. | dont-fly-blind#vanity-metrics |

Starting share for each flag: one percent of subscriptions, chosen by subscription id, after staging.

#### Reuse, records and slicing

| t | Decision | Decided by |
|---|----------|------------|
| t78 | The event store is built for billing alone, with no shared bus. | earned-abstraction#keep-duplication-under-three |
| t79 | The feature's reasoning lives in this design section. | say-it-once#feature-reasoning-in-design-doc |
| t80 | No slice 0; not one for the event table: Postgres already runs. | thin-vertical-slice#needs-slice-zero |
| t82 | Epic A is cut into one vertical slice per way a subscription changes. | thin-vertical-slice#one-slice-not-split |
| t81 | Epic B is cut into the month's figure first, then the per-plan breakdown. | thin-vertical-slice#one-slice-not-split |
| t100 | Epic A lands in the order A1 to A12 below; each slice needs the ones before it. | the session's pick, owner deferred |
| t83 / t122 | The migration skips the usual tests because the owner wants it "written quickly". Following the rule would cost a test suite for code that runs once; skipping buys a script written fast. Instead, every brought-over entry is compared with its old row. The owner agreed (t26). | practicality-beats-purity#undocumented-deviation; owner (t26) |
| t140 | This file is `subscription-history-stories.md`: it names both epics' subject. | the session's pick, owner deferred |

Slice marks: every story in both epics is a vertical slice; A1 and B1 are each their epic's slice 1. No cut was made for size.

#### Shared contracts

- `GET /subscriptions/{id}/history`: entries newest first. Each entry is `{kind, at, source, before, after}`. `at` is UTC with its offset written out. Plan fields are `{planId, planName, planNameNow}`. Kinds: created, brought over, plan changed, status changed, price changed, next charge date changed, charge requested, charge succeeded, charge declined, erased.
- `GET /revenue/{yyyy-mm}`: `{month, total, plans: [{plan, total}]}`, with amounts as decimal strings.
- Sources: billing-api, billing, invoicing, support-dashboard, unknown.
- Collisions: the stories that edit the write path or the trigger (A1, A3, A8, A12) run one after another, as do A4 and A5 (charge run). Migrations are numbered in landing order.

---

## Epic A verification

- **Entry points:** billing's HTTP API, direct writes to the subscriptions table, the nightly charge run, and the migration command.
- **Observed:** `GET /subscriptions/{id}/history`, the subscriptions row, and the card processor stub's record of the calls it received.
- **Runs for real:** billing and its Postgres. **Stubbed:** the card processor. The stub answers a repeated idempotency key with its first result.
- **Mechanisms:**
  - The event store's refusal is a rule the test installs in the test database that rejects events for its own subscription; no shipped code reads a test setting.
  - A "charge requested" of a given age is stored by the test with that age before the run.
  - Each black-box test creates its own subscriptions (testing__black-box-integration#scope-data-per-test).
- **Black-box pairs, one per boundary:**
  - API: the plan change read back (t23) / the refused change (t17).
  - Direct writes: invoicing's direct status write (t24) / the refused direct write (t18).
  - Charge run: the due charge made once (t25) / the rerun after a stop (t19).
  - Migration: none (t37).
- **Unit tests** (Kotlin, JUnit 5): deciding events, applying events to state, which charges are due, decline counting, and the age of a charge request.

```gherkin
Scenario: a plan change is kept and read back
  Given subscription S on plan Starter at 99.00, active
  When the customer moves S to plan Team at 199.00 through billing's API
  Then S's history, read through billing's API, has as its newest entry "plan changed" from Starter at 99.00 to Team at 199.00, source billing-api

Scenario: a change whose history cannot be stored is refused
  Given subscription S on plan Starter at 99.00, active
  And the event store refuses S's events
  When the customer moves S to plan Team at 199.00 through billing's API
  Then the response is 503
  And S's row shows plan Starter at 99.00
```

## Epic B verification

- **Entry point:** `GET /revenue/{yyyy-mm}`. **Observed:** the response.
- **Runs for real:** billing and its Postgres; nothing is stubbed.
- **Mechanism:** charges dated March 2020 are stored before the service starts (t35), with the first rebuildable month set to 2020-01.
- **Black-box pair:** the closed month rebuilt (t32) / the erasure that changes nothing (t20).
- **Unit tests** (Kotlin, JUnit 5): the month cut in Europe/Stockholm, the refusals, and the sums, with times passed in as data.

```gherkin
Scenario: a closed month is rebuilt
  Given a charge of 99.00 for S1 on 2020-03-10
  And a charge of 199.00 for S2 on 2020-03-20
  When finance rebuilds the revenue for 2020-03
  Then the figure is 298.00
  And rebuilding 2020-03 again gives 298.00

Scenario: an erasure does not change a closed month
  Given a charge of 99.00 for S1 on 2020-03-10
  And a charge of 199.00 for S2 on 2020-03-20
  And S1's customer has been erased
  When finance rebuilds the revenue for 2020-03
  Then the figure is 298.00
```

---

## Epic A stories

### A1. Keep each plan change so support can read it back

Slice 1, the walking skeleton.

As a support agent, I need each plan change kept, so that I can tell a
customer what plan they moved from and when.

Out of scope: cancels, direct writes, charges.

Acceptance:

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

Constraints:
- Storing an event checks S's last version in the same transaction, so two changes at once cannot both apply.
- The API answers only after the projector has applied the change's event.

Notes: The history read is `GET /subscriptions/{id}/history`.

### A2. Keep a cancel

As a support agent, I need each cancel kept, so that I can tell a customer
when their subscription was cancelled.

Acceptance:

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

Black-box: none.

Depends on: A1.

### A3. Keep changes written straight to the subscriptions table

As a support agent, I need changes other services write straight to the
table kept, so that the history has no gaps while they move to billing's API.

Out of scope: moving invoicing or the dashboard to the API (A10, A11).

Acceptance:

```gherkin
Scenario Outline: a direct write is kept with its source
  Given subscription S on plan Starter at 99.00, active, next charge date 2027-02-01
  When a connection named <app> sets S's <field> to <value> directly
  Then S's history has as its newest entry "<entry>" from <before> to <value>, source <app>

  Examples:
    | app               | field            | value      | entry                    | before     |
    | invoicing         | status           | past_due   | status changed           | active     |
    | support-dashboard | price            | 89.00      | price changed            | 99.00      |
    | support-dashboard | next charge date | 2027-03-01 | next charge date changed | 2027-02-01 |
    | billing           | plan             | Team       | plan changed             | Starter    |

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
  Then no stored event holds "ada@example.com"
  And no stored event holds "ada.l@example.com"

Scenario: the projector's own writes are not kept twice
  Given subscription S on plan Starter at 99.00, active
  And subscription_changes_from_events is on for S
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

Constraints:
- The trigger's code records the exception to design-for-replay#state-only-from-projectors, the owner's acceptance (t88), and that A12 removes it.

Notes:
- Status values are written as the row spells them today.
- The invoicing and dashboard teams each set `application_name` on their connection (t123).

Depends on: A1.

### A4. Charge a due subscription once and keep the charge

As a support agent, I need each successful charge kept, so that I can match
a disputed charge to what happened.

Out of scope: declined charges (A5); when a charge falls due.

Acceptance:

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
    | age    | outcome                                        |
    | 23h59m | receives S's charge with that same key         |
    | 24h01m | receives no charge for S, and an alert names S |

Scenario: with the flag off, a successful charge is still kept
  Given charges_from_events is off for S
  When the charge run runs
  Then S's history has a "charge succeeded" entry of 199.00
```

Black-box: the due charge made once; the rerun after a stop.

Constraints:
- "Charge requested" is stored before the processor is called, and its id with the reaction's name is the idempotency key.
- An alert fires when S has two successful charges in one month, and when a charge reaction keeps failing.

Depends on: A1.

### A5. Keep declined charges and their retries

As a support agent, I need declined charges kept, so that I can tell a
customer why their subscription is past due.

Out of scope: what a success after declines sets, which is unchanged.

Acceptance:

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

Black-box: none.

Depends on: A4.

### A6. Bring the existing subscriptions over

As a support agent, I need every existing subscription in the history, so
that I can answer for customers who subscribed before this change.

Acceptance:
- Each row without events has exactly one "brought over" entry holding its plan, price, status and next charge date.
- A row that already has events is skipped.
- A row that can't be brought over is listed by its id in the run's report.
- The check compares every brought-over entry with its old row and reports zero differences.

Black-box: none.

Constraints:
- The script skips the usual tests, as the owner chose (t26): following the rule would cost a test suite for code that runs once; skipping buys a script written fast; the check against the old rows replaces the tests (practicality-beats-purity#undocumented-deviation).
- Name, email, card reference and customer id are copied into the personal-data table, never into an event.

Depends on: A3, A4.

### A7. Erase a customer while keeping the books

As a support agent, I need a customer erased on request, so that billing
complies with privacy law.

Acceptance:

```gherkin
Background:
  Given subscription S with email "ada@example.com"
  And a "charge succeeded" of 199.00 for S on 2020-03-10

Scenario: erasure removes the person and keeps the charge untraceable
  When support erases S through billing's API
  Then S's row has no customer id
  And S's row has no name
  And S's row has no email
  And S's row has no card reference
  And S's history has only an "erased" entry
  And a "charge succeeded" of 199.00 on 2020-03-10 is still stored
  And no record in billing's database links that charge to S
  And no stored event holds "ada@example.com"
```

- Erasing an unknown subscription returns 404.

Black-box: none.

Constraints:
- The charge stays under its random history key; the only link from that key to S or its customer is the personal-data record erasure deletes (t138, t139).

Depends on: A1.

### A8. Keep what a customer was on across the plan rename

As a support agent, I need the plan a customer was on shown as it was named
then, so that the history matches what the customer saw.

Acceptance:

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

Black-box: none.

Depends on: A3.

### A9. Read one subscription through billing

As the invoicing or dashboard service, I need to read a subscription through
billing's API, so that I no longer read billing's table.

Acceptance:
- `GET /subscriptions/{id}` returns 200 with plan, price, status, next charge date, name and email.
- An unknown id returns 404.

Black-box: none.

Depends on: A1.

### A10. Let invoicing set a subscription's status through billing

As the invoicing service, I need to set a subscription's status through
billing's API, so that I stop writing billing's table.

Acceptance:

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

Black-box: none.

Depends on: A9.

### A11. Let support change a subscription's price or next charge date through billing

As a support agent, I need to change a customer's price or next charge date
through billing, so that the change is kept with the dashboard as its source.

Acceptance:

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

Black-box: none.

Depends on: A9.

### A12. Remove the direct table access

As a support agent, I need every change to come through billing, so that no
change can skip the history.

Acceptance:
- Billing's database credentials are rotated and only billing holds them.
- The capture trigger and its exception note are gone.

Depends on: A10, A11, and both teams having moved to billing's API (t86).

---

## Epic B stories

### B1. Rebuild a closed month's revenue

Slice 1, the walking skeleton.

As a finance analyst, I need a closed month's revenue rebuilt, so that I can
close the books with a figure that never changes.

Out of scope: the per-plan breakdown (B2).

Acceptance:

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

### B2. Break a month's revenue down per plan

As a finance analyst, I need the month's revenue per plan, so that I can post
each line to that plan's revenue account.

Acceptance:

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

Black-box: none.

Depends on: B1, A8.

---

## Dependencies

- A1 Keep each plan change so support can read it back: first.
- A2 Keep a cancel; A3 Keep changes written straight to the subscriptions table; A4 Charge a due subscription once and keep the charge; A7 Erase a customer while keeping the books; A9 Read one subscription through billing: each after A1.
- A5 Keep declined charges and their retries: after A4.
- A6 Bring the existing subscriptions over: after A3 and A4.
- A8 Keep what a customer was on across the plan rename: after A3.
- A10 Let invoicing set a subscription's status through billing; A11 Let support change a subscription's price or next charge date through billing: after A9.
- A12 Remove the direct table access: after A10, A11 and both teams' move.
- B1 Rebuild a closed month's revenue: after A4 and A7.
- B2 Break a month's revenue down per plan: after B1 and A8.

Run one after another, because they edit the same path: A1, A3, A8, A12 (write path and trigger), and A4, A5 (charge run).
Can run in parallel once A1 has landed: A2, A7, A9.
