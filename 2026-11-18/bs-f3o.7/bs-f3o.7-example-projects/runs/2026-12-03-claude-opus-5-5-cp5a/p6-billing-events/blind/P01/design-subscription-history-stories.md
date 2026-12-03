# Subscription history: design and stories

Two features built on one history of every change to a subscription.
Every design choice below says what was decided and who decided it:
the owner's answer under its thread number, the strategy step cited as
`<strategy>#<id>`, or the session's pick with its reason. Thread
numbers (t1, t2, ...) refer to the definition session.

---

## Feature 1: Support sees every change

As a support agent answering a customer's question, I need every
change to a subscription kept, so that I can tell the customer what
happened to it.

Exit test (owner, t5): after this ships, support can see every change
made to any subscription from the migration onward, where today they
only see its current state.

### Out of scope (owner, t11, t15, t105)

- History before the migration: each subscription's history starts
  with one entry showing its state on that day (t4).
- Any change to how plans are priced or what a customer is charged.
  The plan rename (Basic to Starter, Pro to Team) is in scope as a
  rename only; prices do not change.
- Escalating a wrong change to finance for a refund or correction.
- Changing how a declined charge is retried (dunning stays as today).

### Verification

- Entry points: billing's HTTP API (create subscription, change plan,
  cancel, pause/resume, the new `GET /subscriptions/{id}/history`, and
  the new endpoints for invoicing, the dashboard and erasure), the
  nightly charge run, the processor callback endpoint, and the
  database itself for direct writes and reads.
- Observed: the history endpoint's response; the processor stub's
  recorded charges; the database's answer to a direct write or read.
- Runs for real: billing's Postgres and the projector; stubbed: the
  card processor (testing__black-box-integration#real-inside-stub-outside, t7).
  The processor stub records each charge by its idempotency key and
  answers a repeated key with the first result; tests set it to
  decline, time out, answer 503 or reject a charge.
- Contract tests: consumer-side on the card processor, covering only
  the calls billing makes: a charge with an idempotency key, the
  callback fields billing reads, and the list of charges, refunds and
  chargebacks by date (testing__contract#identify-what-you-use, t8).
  Provider-side: invoicing and the support dashboard each give billing
  consumer contracts for the endpoints they call, run in billing's
  suite (testing__contract#collect-consumer-contracts, t96).
- No shared compliance suite: the processor stub only records calls
  (guidance index, compliance-test-suites "Skip when", t9).
- E2E tests in Kotlin (prompt: "written in Kotlin with Spring and
  Postgres", t6); unit tests in Kotlin on JUnit 5 (the session's pick:
  the standard JVM runner, t10).
- Time: the black-box tests check the order and fields of entries, not
  their times (time-in-tests#fixed-times-far-from-boundaries, t18).
  Charge tests use subscriptions whose charge date is years in the
  past; the due decision and the "not in the past" check are unit
  tested with "today" passed in (time-in-tests#how-tests-get-times,
  t97). No setting in the shipped service replaces the clock.
- Flags: every test that touches a flagged path runs with the flag on
  and off (flag-your-changes#wire-behind-flag-off).
- Plan names in scenarios follow the rename; until the rename ships,
  tests use Basic and Pro in place of Starter and Team.
- What the actor does with an entry next (owner, t15): reads it to the
  customer to explain a charge or a status change, and escalates a
  wrong change to finance (a separate feature).

Happy path (owner approved, t19):

```gherkin
Scenario: a plan change shows in the subscription's history
  Given subscription S created through the API on plan Starter
  When the customer changes S to plan Team through the API
  Then S's history has 2 entries, oldest first
  And the second entry shows plan changed from Starter to Team, made by billing-api
```

Unhappy path, lost history ranked top (owner, t16; approved, t60):

```gherkin
Scenario: a direct write that would bypass the history is refused
  Given subscription S created through the API on plan Starter
  When invoicing sets S's status to paused by writing the subscriptions table directly
  Then the write is refused
  And S's history has 1 entry
```

---

## Feature 2: Finance rebuilds a past month

As a finance controller, I need the revenue for any past month rebuilt
from the history, so that I can reconcile it with the books.
(owner, t75)

Exit test (owner, t77): finance can rebuild any past month's revenue
from billing's history and match it to the books, including for erased
customers.

### Out of scope

- Months before January 2025 (t106).
- The current, unfinished month: finance only reconciles closed
  months (t121).
- Revenue spread over the service period a charge pays for (t76).

### Verification

- Entry point: `GET /revenue/{yyyy-mm}`, answering the total and one
  line per charge, refund or chargeback with the subscription id, kind,
  amount and Stockholm date (owner, t100).
- What the actor does next (owner, t100): checks the total against the
  books, and walks the lines only on a mismatch.
- Test data: charge, refund and customer-details events dated in 2025
  are written to the store before billing starts; erasure goes through
  the erasure endpoint (time-in-tests#how-tests-get-times, step 1.2).
- The month computation is unit tested with now passed in and with
  times on both sides of Stockholm's month boundaries, including an
  input carrying an offset east of Stockholm
  (utc-computation#test-east-and-west, t98).

Happy path (owner approved, t101):

```gherkin
Scenario: a past month's revenue is rebuilt from the history
  Given subscription S charged 100.00 on 2025-03-10
  And S refunded 30.00 on 2025-03-20
  When the controller asks for the revenue of 2025-03
  Then the total is 70.00
```

Unhappy path, exposure ranked top (owner approved, t102):

```gherkin
Scenario: an erased customer's charge counts without their details
  Given subscription S of customer "Ada Lind" charged 100.00 on 2025-03-10
  And the customer has been erased
  When the controller asks for the revenue of 2025-03
  Then the total is 100.00
  And no line holds "Ada Lind"
```

---

## Architecture

Facts given by the owner (no code was available in the session, t1):
the HTTP API is called by the customer web app and signup flow
(create, change plan, cancel, pause/resume); a nightly job charges
cards and moves the next charge date; processor callbacks report
declines, refunds and chargebacks (t12). Invoicing and the support
dashboard are owned and deployed by two other teams, who will change
their code given a few weeks (t13). Both connect today as billing's
Postgres user and can move to their own (t20). Invoicing writes status
past_due/active; the dashboard changes plan, pauses, cancels and moves
the next charge date later; neither enforces a rule billing lacks
(t61). Invoicing reads one subscription by id and a list by next charge
date; the dashboard reads by id, by customer and lists by status (t108).
The processor accepts idempotency keys (t62) and lists charges, refunds
and chargebacks by date; billing's charges carry the subscription id in
metadata, and refunds and chargebacks point to their charge (t120).
Billing holds each customer's name, email and card reference (t69).

### Decisions

| #   | Decision | Decided by |
|-----|----------|------------|
| t21 | Once invoicing and the dashboard use billing's API for what they read and write, their own database users lose access to the subscriptions table. | boundary-communication#remove-back-doors |
| t22 | Billing's subscriptions capability owns subscription data and is the only part that accepts changes to it. | boundary-communication#single-owner |
| t23 | The new endpoints for invoicing and the dashboard are added alongside the table, which keeps working until each has moved. | grow-dont-break#grow-then-prune-internal |
| t24 | Capability named subscriptions. | prompt: "Every change to a subscription" (domain-first-packaging#identify-domains) |
| t25 | Capability named plans. | prompt: "Plans are being renamed" |
| t26 | Capability named charges. | prompt: "Charges go to a card processor" |
| t27 | Capability named revenue. | prompt: "rebuild the revenue for any past month" |
| t82 | Capability named erasure carries out erasure requests. | the session's pick, owner deferred: the legal term support and lawyers use |
| t83 | The package wrapping the card processor is named cardpayments. | the session's pick, owner deferred: says what it does (domain-first-packaging#wrap-external-at-boundary) |
| t28 | A subscription's history is its stored events read in order, kept inside subscriptions. | design-for-replay.md, Terms ("Truth") |
| t29 | Every change to a subscription is stored first as an event in an append-only Postgres table. | design-for-replay#state-as-only-record |
| t30 | The subscriptions table becomes current state, written only by a projector and keeping its columns. | design-for-replay#state-only-from-projectors |
| t31 | Billing stores the event before anything acts on it. | design-for-replay#act-only-after-stored |
| t32 | After the event is stored, the projector writes the subscriptions row. | design-for-replay#state-only-from-projectors |
| t33 | The API answers once the projector has applied the event. | design-for-replay.md, Terms ("Lag") |
| t34 | Deciding events from a request and applying an event to a row are pure functions; storing, projecting and calling the processor are coordinators. | compute-or-coordinate#logic-apart-from-collaborators |
| t35 | Charges reacts to stored subscription events through a coordinating layer and never imports subscriptions. | domain-first-packaging#no-sibling-domain-imports |
| t36 | The feature writes its own event table and projector loop, not a general event bus. | design-for-replay.md, Cross-references ("Earned Abstraction") |
| t37 | Each capability exports only what the HTTP layer or the coordinator calls. | intentionally-public#default-unexported |
| t38 | The projector runs inside billing's existing Spring service. | the session's pick: no new deploy path |
| t40 | Each subscription's first event is "migrated", holding its row as it was that day. | owner, t4 |
| t41 | The store refuses a second "migrated" event for the same subscription. | design-for-replay.md, Terms ("Unique values") |
| t42 | A write to a subscription with no "migrated" event first stores one from its current row. | the session's pick: script and live writes agree |
| t43 | Instants are stored in UTC and shown to support in the viewer's zone. | utc-computation#local-time-only-for-people |
| t44 | A history entry names the person when the caller passes one. | owner, t14 |
| t59 | Erasure removes stored events only through a tombstone event. | design-for-replay#events-unedited-tombstone-removal |
| t78 | A processor callback is acknowledged by billing's 2xx answer, sent only after its event is stored. | the session's pick, owner deferred: a 2xx is what a webhook's sender reads as handled; order from design-for-replay#act-only-after-stored |
| t79 | A callback's event keeps every field billing uses: kind, amount, reason, time, and the processor's charge, refund and callback ids. | the session's pick, owner deferred: the owner rejected every loss (t65) |
| t65 | Billing does not rely on the processor keeping records: deletions there, its own retention, and records gone before a rebuild are all rejected as losses. | owner, t65 |
| t80 | The processor's UTC offset is not kept. | utc-computation#keep-offset-people-read (owner: no one reads these times by the processor's clock, t66) |
| t81 | The nightly charge run decides "today" in UTC. | utc-computation#utc-unless-one-zone-matters (owner handed back, t67) |
| t84 | Revenue months are Europe/Stockholm months, an input to the revenue computation. | owner, t68; utc-computation#utc-unless-one-zone-matters |
| t85 | Name, email and card reference live only in "customer details" events, apart from subscription and charge events. | owner, t69 |
| t86 | Erasure stores a tombstone that removes the customer's "customer details" events; their subscription and charge events remain under a subscription id that no longer links to a person. | owner, t69 |
| t87 | A callback event never keeps the customer's name, email or card reference. | owner, t69 |
| t104 | Erasing a customer with an active subscription cancels it first, with no refund, then erases. | owner, t104 |
| t103 | The support dashboard calls `POST /customers/{id}/erasure` when an agent processes a verified request. | owner, t103 |
| t88 | The charge's idempotency key is the subscription id plus the charge date. | owner, t73; not the event id: the old path has none |
| t112 | The key is written `<subscription id>:<charge date>`. | the session's pick: readable in the processor's records |
| t89 | The old nightly job also sends that key before `charges_from_events` goes live. | owner, t73 |
| t91 | A timeout or 5xx from the processor is retried with the same key; any other error is stored as failed and alerted. | design-for-replay.md, "Storing the event is the moment of change" |
| t113 | Retries: up to 3 within the run, then left with the same key for the next night's run, and alerted. | the session's pick: keeps a night's run bounded |
| t92 | A callback whose processor callback id is already stored is answered 2xx without storing anything. | design-for-replay.md, Terms ("Unique values") |
| t93 | A rename is a "plan renamed" event in plans; history shows "<old>, now <new>". | owner, t72 |
| t117 | The rename is applied by a one-off command in billing that stores one "plan renamed" event per plan. | the session's pick, from t93 |
| t72 | Invoicing and the dashboard see the new plan names on the day of the rename. | owner, t72 |
| t94 | Invoicing gets an endpoint to set past_due or active; the dashboard gets endpoints to change plan, pause, cancel and move the next charge date. | owner, t61 |
| t107 | An agent may only move a next charge date later, and never into the past. | owner, t107 |
| t123 | A next charge date of today counts as not in the past. | owner, t107 |
| t95 | Each of those endpoints records its caller as the source; the dashboard's endpoints take the agent. | owner, t14 |
| t114 | Invoicing's endpoint is `POST /invoicing/subscriptions/{id}/status`. | owner, t95 |
| t115 | The dashboard's endpoints are under `/support/subscriptions/{id}/` and take the agent in the body. | owner, t95 |
| t111 | Direct read access is removed too, once billing serves invoicing's and the dashboard's reads. | t21 |
| t116 | A refused request answers 422 in the API's existing error shape. | the session's pick: one error shape for callers |
| t99 | The history endpoint is `GET /subscriptions/{id}/history`. | the session's pick: matches the resource's existing name |
| t118 | A history entry carries kind, time (UTC), source, person and its field changes. | owner, t14 |
| t106 | Past charges, refunds and chargebacks are imported once from the processor back to January 2025, month boundaries in Stockholm time. | owner, t106 |
| t119 | January 2025 is the earliest month the revenue endpoint serves. | owner, t106 |
| t121 | The current month is refused until it has closed in Stockholm time. | owner, t121 |
| t76 | A month's revenue is successful charges in the month they happened, minus refunds and chargebacks in the month they happened. | owner, t76 |
| t45 | Each slice ships and rolls back on its own. | many-more-much-smaller-steps#shared-rollback-fate |
| t46 | No story mixes structural and behavioural change. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t47 | The history endpoint and the endpoints for invoicing and the dashboard ship without a flag. | flag-your-changes#decide-what-needs-flag |
| t48 | Moving billing's writes to events and the projector sits behind one rollout flag. | flag-your-changes#decide-what-needs-flag |
| t49 | That flag is named `subscriptions_event_sourced`. | flag-your-changes#name-and-classify-flag |
| t90 | Moving charging to a reaction on stored events sits behind its own rollout flag, `charges_from_events`. | flag-your-changes#decide-what-needs-flag |
| t50 | Flags widen by share of subscriptions. | flag-your-changes#activate-progressively |
| t51 | Each flag and its old path are removed in their own change once fully on. | flag-your-changes#remove-rollout-flags |
| t73 | Stopping the change: `subscriptions_event_sourced` off returns writes to the old row with no lost charges; on resuming, each subscription changed meanwhile gets a "history paused" entry and a "resynced" entry. No second write path. | owner, t73 |
| t52 | Alert when the projector's checkpoint falls behind the newest event. | dont-fly-blind#no-failure-signals |
| t53 | Alert when a subscription's row differs from its events replayed. | dont-fly-blind#no-failure-signals |
| t54 | Alert on more than one successful charge for one subscription and charge date. | dont-fly-blind#no-failure-signals |
| t55 | Alert on any refused write to the subscriptions table. | dont-fly-blind#no-failure-signals |
| t56 | No signal only counts events stored or requests served. | dont-fly-blind#vanity-metrics |
| t57 | The feature's reasoning is kept once, in this file's design sections. | say-it-once#feature-reasoning-in-design-doc |
| t39 | No slice 0. | thin-vertical-slice#needs-slice-zero |
| t58 | Cut by part, support's history first; every slice is vertical. | thin-vertical-slice#one-slice-not-split |
| t110 | This file is `subscription-history-stories.md`. | the session's pick, owner deferred: names the history both features rest on |

Notes on decisions:

- t39: the event table lives in the Postgres billing already runs, and
  the projector runs in the existing service (t38), so nothing on the
  path is new infrastructure.
- t58: the cut is by part (case 1), so no slice was cut for size and
  none carries a size reason. Every slice is marked vertical.
- design-for-replay.md's Terms, Cross-references and "Storing the event
  is the moment of change" sections have no step id; they are cited by
  section.
- Rule entries were cited only for what their text says; every other
  choice names the owner's thread or the session's pick.

### Exception recorded: the migration script (owner, t74)

Under practicality-beats-purity#undocumented-deviation, the one-off
migration script skips unit tests and package structure.

- **What following the rules costs:** a script run once over 400,000 rows would
  need the same test layers and domain packaging as production code.
- **What skipping them gains:** the owner wants the script written quickly.
- **How its result is checked instead:** after it runs, a check compares every subscription
  row with its "migrated" event and reports any row without exactly
  one matching event. The script keeps everything else: one "migrated"
  event per subscription, safe to re-run (t41), and it never writes
  the subscriptions table.
- Agreed by the owner in t74.

### Shared contracts

- **History response** (`GET /subscriptions/{id}/history`): a list of entries,
  oldest first, each with `kind`, `at` (UTC), `source`, `person` (when
  known) and `changes`, a list of `{field, from, to}`. A renamed plan's
  value reads `"<old>, now <new>"` where it was the old name.
- **Entry kinds:** created, changed, migrated, charge-attempted, charged,
  declined, charge-failed, refund, chargeback, history-paused,
  resynced, erased.
- **Sources:** billing-api, charges, card-processor, invoicing,
  support-dashboard, migration, import, erasure.
- **Revenue response** (`GET /revenue/{yyyy-mm}`): `total` and `lines`, each
  line `{subscription, kind, amount, date}` with the Stockholm date;
  refunds and chargebacks are negative. Amounts are exact decimals.
- **Refusals:** 422 in the API's existing error shape with the reason text
  the stories give; unknown resources answer 404.
- **Charge key:** `<subscription id>:<charge date>`, built the same way by the
  old job and the charges reaction.
- **Flags:** `subscriptions_event_sourced` and `charges_from_events`, both
  rollout flags with a removal condition recorded beside them in code.
- **Database changes:** go through billing's existing migration tool, one
  numbered migration per story, numbered in the order stories land.
  Ownership of what each creates:
  - "Show support each change made through billing's API": the event
    table, the projector checkpoint, the flag.
  - "Keep each nightly charge in the subscription's history": the unique
    processor charge id on stored charges.
  - "Keep processor callbacks in the history": the unique processor
    callback id.
  - "Start each existing subscription's history on the migration day":
    the one-"migrated"-per-subscription constraint.
  - "Refuse direct access to the subscriptions table": the grant changes.

### Rollout order

1. Ship the history, the endpoints for invoicing and the dashboard, and
   the read endpoints with `subscriptions_event_sourced` off.
2. Invoicing and the dashboard move to their own database users and to
   billing's endpoints.
3. Remove their access to the table.
4. Run the migration script and its check.
5. Widen `subscriptions_event_sourced`.
6. Turn on `charges_from_events` after the charge key has shipped in
   the old job.
7. Import past charges.
8. Rename plans.

A direct write to a switched subscription would bypass its events, so
`subscriptions_event_sourced` is not widened beyond a canary until
step 3 is done.

---

## Stories: Feature 1

### Show support each change made through billing's API

Slice 1, the walking skeleton.

As a support agent answering a customer's question, I need each change
made through billing's API kept in the subscription's history, so that
I can tell the customer what happened to it.

Out of scope: changes made by the charge run, processor callbacks,
invoicing and the dashboard; the first entry of existing subscriptions.

Notes: this story creates the event table, the projector and its
checkpoint, the history endpoint and the `subscriptions_event_sourced`
flag.

Acceptance:

```gherkin
Scenario: a new subscription's history starts with its creation
  Given subscription S created through the API on plan Starter
  When support asks for S's history
  Then S's history has 1 entry
  And the entry is created, made by billing-api, with plan Starter and status active

Scenario Outline: each change through the API adds one entry
  Given subscription S created through the API on plan Starter
  And S has status <before>, set through the API
  When the customer <action> through the API
  Then the last entry of S's history shows <field> changed from <from> to <to>
  And the last entry is made by billing-api

  Examples:
    | before | action                 | field  | from    | to        |
    | active | changes S to plan Team | plan   | Starter | Team      |
    | active | pauses S               | status | active  | paused    |
    | paused | resumes S              | status | paused  | active    |
    | active | cancels S              | status | active  | cancelled |

Scenario: a refused change adds no entry
  Given subscription S created through the API on plan Starter
  When the customer changes S to plan Gold, which does not exist, through the API
  Then the request is refused
  And S's history has 1 entry
```

- A plan change's entry also shows price changed from Starter's price
  to Team's price, as the plans hold them.
- Entries come back oldest first, each with its time in UTC.
- The history of an unknown subscription answers 404.

Black-box: the plan-change row, which is the feature's happy path.

Constraints:
- The event is stored before the projector writes the row, and the API answers only after the projector has applied it.
- The subscriptions table keeps its columns, so invoicing and the dashboard read it as before.
- With `subscriptions_event_sourced` off for a subscription, its writes go to the row as they do today.

### Charge a subscriber at most once per charge date

As a subscriber, I need each charge date charged at most once, so that
I am never charged twice for one period.

Out of scope: how a declined charge is retried.

Acceptance:

```gherkin
Scenario: a charge carries its subscription and date as its key
  Given subscription S on plan Starter with next charge date 2020-01-15
  When the nightly charge run runs
  Then the processor holds 1 charge for S, keyed by S's id and "2020-01-15"

Scenario: a run stopped after charging does not charge again
  Given subscription S on plan Starter with next charge date 2020-01-15
  And the processor already holds a charge for S keyed for 2020-01-15
  When the nightly charge run runs
  Then the processor holds 1 charge for S for 2020-01-15
  And S's next charge date has moved one billing period past 2020-01-15
```

Black-box: the stopped run.

Constraints:
- The old nightly job and the charges reaction build the same key, so switching between them never charges a date twice.
- This story ships before `charges_from_events` is turned on.

### Keep each nightly charge in the subscription's history

As a support agent answering a customer's question, I need each charge
the nightly run makes kept in the history, so that I can tell the
customer when they were charged and how much.

Out of scope: how a declined charge is retried.

Acceptance:

```gherkin
Background:
  Given subscription S on plan Starter with next charge date 2020-01-15

Scenario: a successful charge is an entry and moves the date
  When the nightly charge run runs
  Then the last entry of S's history is charged, made by charges, for Starter's price
  And the entry shows next charge date changed from 2020-01-15 to one billing period later

Scenario: a declined charge is an entry with its reason
  Given the processor will decline S's charge with reason "insufficient_funds"
  When the nightly charge run runs
  Then the last entry of S's history is declined, made by charges, with reason "insufficient_funds"

Scenario: a timeout followed by success charges once
  Given the processor will time out once on S's charge and then accept it
  When the nightly charge run runs
  Then the processor holds 1 charge for S for 2020-01-15
  And S's history has 1 charged entry

Scenario: a charge still failing after the last retry waits for the next run
  Given the processor will answer S's charge with 503 four times
  When the nightly charge run runs
  Then S's history has no charged entry
  And S's next charge date is 2020-01-15
  And the charge-failure alert fires

Scenario: a charge rejected as invalid is not retried
  Given the processor will reject S's charge as invalid
  When the nightly charge run runs
  Then the processor was asked once
  And the last entry of S's history is charge-failed, made by charges

Scenario: a subscription with history recording stopped is still charged once
  Given history recording is stopped for S
  When the nightly charge run runs
  Then the processor holds 1 charge for S for 2020-01-15
```

Black-box: the successful charge.

Constraints:
- "Charge attempted" is stored before the processor is called, and the outcome is stored before the date moves.
- `charges_from_events` charges only subscriptions with `subscriptions_event_sourced` on, and the old job charges the rest.

Depends on: Show support each change made through billing's API;
Charge a subscriber at most once per charge date.

### Keep processor callbacks in the history

As a support agent answering a customer's question, I need each
refund, chargeback and decline the processor reports kept in the
history, so that I can tell the customer what happened to their money.

Acceptance:

```gherkin
Scenario Outline: each callback is an entry
  Given subscription S charged 100.00 with processor charge "ch_1"
  When the processor reports a <kind> of <amount> on "ch_1" with callback id "cb_1"
  Then the processor gets a 2xx answer
  And the last entry of S's history is <kind>, made by card-processor, for <amount>

  Examples:
    | kind       | amount |
    | refund     | 30.00  |
    | chargeback | 100.00 |

Scenario: a callback delivered twice is kept once
  Given subscription S charged 100.00 with processor charge "ch_1"
  And the processor reported a refund of 30.00 on "ch_1" with callback id "cb_1"
  When the processor reports callback "cb_1" again
  Then the processor gets a 2xx answer
  And S's history has 1 refund entry
```

- A decline callback's entry, made by card-processor, shows the status
  change that today's decline handling makes.

Black-box: the refund row.

Constraints:
- The callback's event is stored before the 2xx answer.
- The event keeps the fields t79 lists and none of the customer's name, email or card reference.

Depends on: Show support each change made through billing's API.

### Keep invoicing's status changes in the history

As a support agent answering a customer's question, I need each status
change invoicing makes kept in the history, so that I can tell the
customer why their subscription went past due.

Notes: invoicing's consumer contract for this endpoint runs in
billing's suite.

Acceptance:

```gherkin
Scenario Outline: invoicing sets past_due or active
  Given subscription S with status <from>
  When invoicing sets S's status to <to> through its endpoint
  Then the last entry of S's history shows status changed from <from> to <to>
  And the last entry is made by invoicing

  Examples:
    | from     | to       |
    | active   | past_due |
    | past_due | active   |

Scenario: invoicing cannot set any other status
  Given subscription S with status active
  When invoicing sets S's status to cancelled through its endpoint
  Then the request is refused with "invoicing may set only past_due or active"
  And S's history has no entry made by invoicing
```

Black-box: none.

Depends on: Show support each change made through billing's API.

### Keep support agents' changes in the history, naming the agent

As a support agent answering a customer's question, I need each change
an agent makes kept with the agent's name, so that I can tell the
customer who changed it.

Notes: "today" is the UTC date (t81). The dashboard's consumer
contracts for these endpoints run in billing's suite.

Acceptance:

```gherkin
Scenario Outline: an agent's change is an entry naming the agent
  Given subscription S on plan Starter, status active, next charge date 2027-03-01
  When agent "Sam Berg" <action> through the dashboard's endpoint
  Then the last entry of S's history shows <field> changed from <from> to <to>
  And the last entry is made by support-dashboard, person "Sam Berg"

  Examples:
    | action                                   | field            | from       | to         |
    | changes S to plan Team                   | plan             | Starter    | Team       |
    | pauses S                                 | status           | active     | paused     |
    | cancels S                                | status           | active     | cancelled  |
    | moves S's next charge date to 2027-03-15 | next charge date | 2027-03-01 | 2027-03-15 |

Scenario Outline: a next charge date only moves later, never into the past
  Given today is <today>
  And subscription S with next charge date <current>
  When agent "Sam Berg" moves S's next charge date to <new>
  Then the answer is <answer>

  Examples:
    | today      | current    | new        | answer                                                 |
    | 2026-06-10 | 2026-07-01 | 2026-07-02 | accepted                                               |
    | 2026-06-10 | 2026-07-01 | 2026-07-01 | refused with "next charge date may only move later"    |
    | 2026-06-10 | 2026-07-01 | 2026-06-30 | refused with "next charge date may only move later"    |
    | 2026-06-10 | 2026-05-01 | 2026-06-09 | refused with "next charge date may not be in the past" |
    | 2026-06-10 | 2026-05-01 | 2026-06-10 | accepted                                               |
```

Black-box: none.

Depends on: Show support each change made through billing's API.

### Serve invoicing and the dashboard their reads through billing's API

As a team whose service reads subscriptions, I need billing's API to
serve every read we make on the table, so that our service keeps
working when table access ends.

Notes: both teams' consumer contracts for these reads run in billing's
suite.

Acceptance:

```gherkin
Background:
  Given subscription S of customer C on plan Starter, status past_due, next charge date 2027-01-07

Scenario: invoicing reads one subscription
  When invoicing asks billing for S
  Then the answer has plan Starter, Starter's price, status past_due and next charge date 2027-01-07

Scenario: invoicing lists subscriptions due up to a date
  Given subscription T with next charge date 2027-02-20
  When invoicing asks for subscriptions with next charge date up to 2027-01-07
  Then the answer lists S
  And the answer leaves out T

Scenario: the dashboard finds subscriptions by customer
  When the dashboard asks for C's subscriptions
  Then the answer lists S with plan, price, status, next charge date and customer C

Scenario: the dashboard lists subscriptions by status
  When the dashboard asks for subscriptions with status past_due
  Then the answer lists S
```

Black-box: none.

### Refuse direct access to the subscriptions table

As a support agent answering a customer's question, I need no service
to change a subscription behind billing's back, so that the history I
read holds every change.

Notes: this lands once both teams run on their own database users and
call billing's endpoints.

Acceptance:

```gherkin
Scenario Outline: a direct write is refused
  Given subscription S created through the API on plan Starter
  When <service> sets S's status to paused by writing the subscriptions table directly
  Then the write is refused
  And S's history has 1 entry

  Examples:
    | service           |
    | invoicing         |
    | support-dashboard |

Scenario Outline: a direct read is refused
  Given subscription S created through the API on plan Starter
  When <service> reads S from the subscriptions table directly
  Then the read is refused

  Examples:
    | service           |
    | invoicing         |
    | support-dashboard |
```

- A refused write raises the refused-write alert.

Black-box: the invoicing write row, which is the feature's unhappy path.

Constraints:
- Only billing's database user can read or write the subscriptions table.

Depends on: Keep invoicing's status changes in the history; Keep
support agents' changes in the history, naming the agent; Serve
invoicing and the dashboard their reads through billing's API.

### Start each existing subscription's history on the migration day

As a support agent answering a customer's question, I need each
existing subscription's history to start with its state on the
migration day, so that I can tell the customer what they were on when
history began.

Acceptance:

```gherkin
Background:
  Given subscription S existing before the migration, on plan Starter, status active, next charge date 2027-01-15

Scenario: the script starts S's history
  When the migration script runs
  Then S's history has 1 entry
  And the entry is migrated, made by migration, with plan Starter, status active and next charge date 2027-01-15

Scenario: running the script again adds nothing
  Given the migration script has run
  When the migration script runs
  Then S's history has 1 entry

Scenario: a change before the script reaches S starts its history first
  When the customer changes S to plan Team through the API
  Then S's history has 2 entries
  And the first entry is migrated with plan Starter
  And the second entry shows plan changed from Starter to Team
```

- The script's check reports every subscription row with exactly one
  migrated entry matching it, and lists none that differ.
- Each customer's name, email and card reference are brought over as
  "customer details" events.

Black-box: none.

Constraints:
- The script never writes the subscriptions table.
- The script skips unit tests and package structure, and its check against the old rows stands in for them (t74, recorded under Architecture).

Depends on: Show support each change made through billing's API.

### Rename plans without losing what a customer was on

As a support agent answering a customer's question, I need a renamed
plan shown with its old and new names, so that I can tell the customer
what they were on.

Out of scope: any price change.

Acceptance:

```gherkin
Scenario Outline: a renamed plan shows both names in the history
  Given subscription S migrated on plan <old>
  When the plan <old> is renamed <new>
  Then S's migrated entry shows plan "<old>, now <new>"
  And S's plan, as invoicing and the dashboard read it, is <new>
  And S's price is what it was before the rename

  Examples:
    | old   | new     |
    | Basic | Starter |
    | Pro   | Team    |

Scenario: a change after the rename shows the name of the time
  Given subscription S migrated on plan Basic
  And the plan Basic renamed Starter
  When the customer changes S to plan Team through the API
  Then the last entry shows plan changed from Starter to Team
```

Black-box: none.

Depends on: Start each existing subscription's history on the migration
day.

### Show support the gap while history recording was stopped

As a support agent answering a customer's question, I need to see when
history recording was stopped and what changed meanwhile, so that I
can explain the subscription across the gap.

Acceptance:

```gherkin
Scenario: a subscription changed while recording was stopped shows the gap
  Given subscription S on plan Starter
  And history recording stopped
  And S changed to plan Team through the API while recording was stopped
  When history recording resumes
  Then S's history gains a history-paused entry with the times recording stopped and resumed
  And after it a resynced entry showing plan changed from Starter to Team

Scenario: a subscription unchanged while recording was stopped gains nothing
  Given subscription S with 2 history entries
  And history recording stopped
  When history recording resumes
  Then S's history has 2 entries
```

Black-box: none.

Constraints:
- "History recording stopped" means `subscriptions_event_sourced` is off, and billing records when the flag turns off and on.
- The resync compares each subscription's row with its events replayed, before that subscription's writes go back to events.

Depends on: Show support each change made through billing's API.

### Erase a customer and keep their money for the books

As a support agent handling a verified erasure request, I need the
customer's personal data erased from billing, so that billing no
longer holds who they were.

Notes: the endpoint is `POST /customers/{id}/erasure`, called by the
support dashboard (t103).

Acceptance:

```gherkin
Background:
  Given customer C named "Ada Lind" with email "ada@example.com" and card reference "card_ref_123"
  And subscription S of C on plan Starter, status active
  And S charged 100.00 on 2025-03-10

Scenario: an active subscription is cancelled before the erasure
  When agent "Sam Berg" asks billing to erase C
  Then S's history has an entry showing status changed from active to cancelled, made by erasure, person "Sam Berg"
  And the processor received no refund for S

Scenario: the details are gone and the charge stays
  When agent "Sam Berg" asks billing to erase C
  Then no table in billing's database holds "Ada Lind"
  And none holds "ada@example.com"
  And none holds "card_ref_123"
  And S's history still has the charged entry for 100.00 on 2025-03-10
  And the last entry of S's history is erased, made by erasure, person "Sam Berg"

Scenario: erasing an erased customer changes nothing
  Given C erased by agent "Sam Berg"
  When agent "Sam Berg" asks billing to erase C
  Then the request succeeds
  And S's history has the same entries as before
```

- Erasing an unknown customer answers 404.

Black-box: the details are gone and the charge stays.

Constraints:
- The tombstone records what was removed and why, without the removed content (t86).

Depends on: Show support each change made through billing's API; Keep
support agents' changes in the history, naming the agent; Start each
existing subscription's history on the migration day.

---

## Stories: Feature 2

### Rebuild a past month's revenue

As a finance controller, I need the revenue for any past month rebuilt
from the history, so that I can reconcile it with the books.

Acceptance:

```gherkin
Scenario: a past month's revenue is rebuilt from the history
  Given subscription S charged 100.00 on 2025-03-10
  And S refunded 30.00 on 2025-03-20
  When the controller asks for the revenue of 2025-03
  Then the total is 70.00
  And the answer has a line for S, charge, 100.00, 2025-03-10
  And the answer has a line for S, refund, -30.00, 2025-03-20

Scenario: an erased customer's charge counts without their details
  Given subscription S of customer "Ada Lind" charged 100.00 on 2025-03-10
  And the customer has been erased
  When the controller asks for the revenue of 2025-03
  Then the total is 100.00
  And no line holds "Ada Lind"

Scenario Outline: a refund or chargeback counts in its own month
  Given subscription S charged 100.00 on 2025-03-10
  And S had a <kind> of 30.00 on 2025-04-02
  When the controller asks for the revenue of 2025-04
  Then the total is -30.00

  Examples:
    | kind       |
    | refund     |
    | chargeback |

Scenario Outline: a charge falls in its Stockholm month
  Given subscription S charged 100.00 at <instant>
  When the controller asks for the revenue of <month>
  Then the total is 100.00

  Examples:
    | instant                   | month   |
    | 2025-03-31T21:30:00Z      | 2025-03 |
    | 2025-03-31T22:30:00Z      | 2025-04 |
    | 2025-01-31T23:30:00Z      | 2025-02 |
    | 2025-04-01T01:30:00+03:00 | 2025-04 |

Scenario Outline: revenue starts at January 2025
  When the controller asks for the revenue of <month>
  Then the answer is <answer>

  Examples:
    | month   | answer                                   |
    | 2024-12 | refused with "revenue starts at 2025-01" |
    | 2025-01 | served                                   |

Scenario Outline: only a closed Stockholm month is served
  Given it is <now>
  When the controller asks for the revenue of <month>
  Then the answer is <answer>

  Examples:
    | now                  | month   | answer                                   |
    | 2026-11-30T22:59:00Z | 2026-11 | refused with "2026-11 has not closed"    |
    | 2026-11-30T23:00:00Z | 2026-11 | served                                   |
    | 2026-11-30T23:00:00Z | 2026-12 | refused with "2026-12 has not closed"    |
```

Black-box: the two scenarios of the feature's verification, the
rebuilt month and the erased customer's charge.

Constraints:
- Amounts are exact decimals.

Depends on: Keep each nightly charge in the subscription's history;
Keep processor callbacks in the history; Erase a customer and keep
their money for the books.

### Import past charges back to January 2025

As a finance controller, I need the charges, refunds and chargebacks
since January 2025 brought into billing's history, so that I can
reconcile the months before the migration.

Out of scope: subscription changes before the migration (t4).

Notes: the processor lists charges, refunds and chargebacks by date;
each charge carries billing's subscription id in its metadata, and
each refund and chargeback points back to its charge (t120).

Acceptance:

```gherkin
Scenario: a past charge is imported to its subscription
  Given subscription S
  And the processor holds charge "ch_9" of 100.00 at 2025-02-10T09:00:00Z for S
  When the import runs
  Then S's history has a charged entry for 100.00 at 2025-02-10T09:00:00Z, made by import

Scenario: a past refund is imported to its charge's subscription
  Given subscription S
  And the processor holds charge "ch_9" of 100.00 at 2025-02-10T09:00:00Z for S
  And the processor holds a refund of 30.00 on "ch_9" at 2025-02-20T09:00:00Z
  When the import runs
  Then S's history has a refund entry for 30.00 at 2025-02-20T09:00:00Z, made by import

Scenario Outline: the import starts at January 2025 in Stockholm time
  Given subscription S
  And the processor holds a charge of 100.00 at <instant> for S
  When the import runs
  Then S's history has <count> charged entries

  Examples:
    | instant              | count |
    | 2024-12-31T22:30:00Z | 0     |
    | 2024-12-31T23:30:00Z | 1     |

Scenario: running the import again adds nothing
  Given subscription S
  And the processor holds charge "ch_9" of 100.00 at 2025-02-10T09:00:00Z for S
  And the import has run
  When the import runs
  Then S's history has 1 charged entry

Scenario: a charge the nightly run already recorded is not imported again
  Given subscription S with a charged entry for processor charge "ch_9"
  And the processor holds charge "ch_9" for S
  When the import runs
  Then S's history has 1 charged entry for "ch_9"

Scenario: a charge without billing's subscription id is skipped and reported
  Given the processor holds charge "ch_x" with no subscription id
  When the import runs
  Then the import's report lists "ch_x" as skipped
```

Black-box: a past charge is imported to its subscription.

Constraints:
- Imported events keep the fields billing uses from the processor's records and none of the customer's name, email or card reference.

Depends on: Keep each nightly charge in the subscription's history;
Keep processor callbacks in the history.

---

## Dependency summary

| Story | Depends on |
|-------|------------|
| Show support each change made through billing's API | none |
| Charge a subscriber at most once per charge date | none |
| Serve invoicing and the dashboard their reads through billing's API | none |
| Keep each nightly charge in the subscription's history | Show support each change...; Charge a subscriber at most once... |
| Keep processor callbacks in the history | Show support each change... |
| Keep invoicing's status changes in the history | Show support each change... |
| Keep support agents' changes in the history, naming the agent | Show support each change... |
| Refuse direct access to the subscriptions table | Keep invoicing's status changes...; Keep support agents' changes...; Serve invoicing and the dashboard their reads... |
| Start each existing subscription's history on the migration day | Show support each change... |
| Rename plans without losing what a customer was on | Start each existing subscription's history... |
| Show support the gap while history recording was stopped | Show support each change... |
| Erase a customer and keep their money for the books | Show support each change...; Keep support agents' changes...; Start each existing subscription's history... |
| Rebuild a past month's revenue | Keep each nightly charge...; Keep processor callbacks...; Erase a customer... |
| Import past charges back to January 2025 | Keep each nightly charge...; Keep processor callbacks... |

Parallel work: "Show support each change made through billing's API",
"Charge a subscriber at most once per charge date" and "Serve invoicing
and the dashboard their reads through billing's API" can run at the
same time. Several stories change the event write path and the
projector, so they run one after another in this order:
1. "Keep each nightly charge in the subscription's history"
2. "Keep processor callbacks in the history"
3. "Keep invoicing's status changes in the history"
4. "Keep support agents' changes in the history, naming the agent"
5. "Start each existing subscription's history on the migration day"
6. "Rename plans without losing what a customer was on"
7. "Show support the gap while history recording was stopped"
8. "Erase a customer and keep their money for the books"

"Rebuild a past month's revenue" only reads stored events, so it can
run beside the import once its dependencies have landed.
