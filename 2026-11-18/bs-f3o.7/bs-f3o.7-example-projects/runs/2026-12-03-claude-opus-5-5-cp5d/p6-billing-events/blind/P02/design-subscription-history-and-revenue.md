# Subscription history and revenue

Two epics from one session: **Epic A**, support sees what happened to a
subscription, and **Epic B**, finance rebuilds any past month's revenue.
The architecture is shared and comes first. Each decision names its
thread (tN) and who decided it: the owner's answer, a strategy step
(`<strategy>#<id>`), a tenet section, or the session's pick for a
builder's choice.

What is true after this ships (owner, t6): every change to every
subscription is kept, so support can see what happened and finance can
rebuild any past month's revenue, while charges stay correct and erased
customers stay erased.

---

## Architecture (both epics)

### Capabilities and structure

| # | Decision | Decided by |
|---|----------|-----------|
| t39 | The capabilities are subscriptions, charges, revenue and plans; t119 adds customers | domain-first-packaging#identify-domains |
| t40 | Package `subscriptions` | the prompt: "each customer's subscription is one row" |
| t41 | Package `charges` | the prompt: "Charges go to a card processor" |
| t42 | Package `revenue` | the prompt: "rebuild the revenue for any past month" |
| t43 | Package `plans` | the prompt: "Plans are being renamed" |
| t119 | Package `customers` | the prompt: "Customers can ask to be erased" |
| t44 | Each capability is a top-level package | structure-is-intent#tree-shows-boundaries |
| t45 | Capabilities never import one another; the HTTP controllers, the charge job and the webhook handler coordinate between them | domain-first-packaging#no-sibling-domain-imports |
| t46 | `subscriptions.Change` is the stored event that changed a subscription | domain-first-packaging#exports-extend-package-name |
| t47 | `charges.Attempt` is one charge attempt and its outcome | domain-first-packaging#exports-extend-package-name |
| t48 | `revenue.Month` is one month's lines and per-plan totals | domain-first-packaging#exports-extend-package-name |
| t49 | `plans.Catalog` holds each plan's id and its names over time | domain-first-packaging#exports-extend-package-name |
| t50 | Each package exports only what the controllers and the charge job call | intentionally-public#default-unexported |
| t51 | Every decision on data is a pure function given state and the time: which events a request produces, applying an event to the row, which subscriptions are due, a plan's name on a date, which month a time falls in, a month's totals. Controllers, the projector, the charge job and the processor reactions only coordinate | compute-or-coordinate#logic-apart-from-collaborators |
| t52 | Coordinators receive their collaborators already set up | testing__unit#collaborators-received-set-up |
| t68 | Revenue's CSV writing is not shared with other exports | earned-abstraction#keep-duplication-under-three |
| t88 | The feature's reasoning lives in this design section | say-it-once#feature-reasoning-in-design-doc |

### Data ownership and the write path

| # | Decision | Decided by |
|---|----------|-----------|
| t53 | The subscriptions table is shared data, read and written by our service, invoicing and the support dashboard | boundary-communication#find-shared-data |
| t54 | The `subscriptions` capability owns subscriptions | boundary-communication#single-owner |
| t55 | A change request is checked, then stored as an event in the Postgres table `subscription_events` before anything acts on it | design-for-replay#act-only-after-stored |
| t56 | A projector then writes the subscriptions row, keeping its present columns | design-for-replay#state-only-from-projectors |
| t57 | The API answers after the projector's checkpoint passes the event | tenets/design-for-replay.md, Terms (Lag) |
| t58 | The store refuses a second event at the same subscription version; the caller gets 409 | the session's pick: optimistic concurrency per subscription |
| t59 | One projector runs at a time, holding a Postgres advisory lock | the session's pick: Postgres is already wired |
| t62 | A rebuild runs only the projector, never a reaction that reaches the processor | design-for-replay#outside-effect-once-per-event |
| t63 | Erasure removes stored data only through a tombstone event | design-for-replay#events-unedited-tombstone-removal |
| t120 | Name, email and card token live only in `customers`, never in an event | the session's pick: erasure then touches one place |
| t121 | Subscription and charge events name the subscription; only a "customer linked" event names the customer | design-for-replay#events-unedited-tombstone-removal |
| t122 | Erasure's tombstone removes the "customer linked" event, and a new event links the subscription to an anonymous id | owner, t101 and t26 |
| t90, t102 | Invoicing and the dashboard get endpoints for what they read and write, then lose their table access | owner, t90 |
| t103 | Those endpoints run invoicing's and the dashboard's consumer contracts | testing__contract#run-contracts-against-implementation |
| t66 | The history endpoint runs the support dashboard team's consumer contract | testing__contract#run-contracts-against-implementation |
| t104 | Until then, a Postgres trigger records each direct write to the subscriptions table as an event with its source | owner, t91 (exception, below) |
| t105 | The trigger names the source by the database user that wrote | owner, t92 |
| t106 | The trigger skips the projector's own writes | the session's pick: avoids recording each change twice |
| t107 | The trigger and its exception are removed once table access is revoked and the subscriptions flag is fully on | owner, t91 |
| t117 | After the rename the table's plan column shows "Starter" and "Team" | owner, t100 |
| t118 | The rename is stored as "plan renamed" events by a one-time migration: "Basic" to "Starter", "Pro" to "Team", prices unchanged | the session's pick: a single catalog change; names from owner, t5 |
| t32 | History shows the plan's name at the time of the entry; revenue groups under the current name | owner, t32 |
| t64 | An existing subscription's history starts with one "imported" entry holding its state at import | the prompt: "No history is kept" |
| t65 | The import's events for one run are stored in one write | tenets/design-for-replay.md, Many records at once |
| t67 | New endpoints use the existing API's authentication | owner, t31 |

**Exception to design-for-replay#state-only-from-projectors (t91).** In
the owner's words: "Accepted for the transition only. The reason:
invoicing and the dashboard are owned by other teams who need a few
weeks to move, and until then no write to a subscription may go
unrecorded. The trigger goes away when their table access is revoked
and our flag is fully on." What it costs: the row changes before its
event exists. What it gains: the other services keep working unchanged
and no write goes unrecorded.

### The processor

| # | Decision | Decided by |
|---|----------|-----------|
| t60 | The charge job stores a "charge requested" event for each due subscription before calling the processor | design-for-replay#act-only-after-stored |
| t108 | The processor call passes the "charge requested" event's id, with "charge" added, as its idempotency key | design-for-replay#outside-effect-once-per-event; owner, t93 (key accepted) |
| t61 | The outcome is stored as its own event before the next charge date moves | design-for-replay#act-only-after-stored |
| t111 | An outcome that settles late arrives by webhook and is stored as that charge's outcome event | owner, t93 |
| t114 | Refunds enter through the processor's refund webhook; support issues them in the processor's own dashboard | owner, t97 |
| t126 | Disputes and their results enter by webhook and appear in the history; a lost dispute is subtracted in the Stockholm month it was lost | owner, t126 |
| t109 | A webhook gets its 2xx only after its event is stored; that 2xx is the acknowledgement | owner, t93 |
| t110 | A webhook whose processor event id is already stored gets a 2xx and stores nothing new | design-for-replay#outside-effect-once-per-event |
| t94, t112 | Events keep our decision (amount, plan) plus the processor's charge id and outcome, nothing else | owner, t94 |
| t95 | Losses accepted: a charge voided at the processor by someone else is not seen unless the processor reports it; the processor keeps charge records indefinitely and only adds refunds or disputes, reported by webhook; a rebuild fetches nothing from the processor | owner, t95 |
| t74 | The processor client turns the processor's errors into Declined (permanent, stored as the outcome) and Unavailable (transient: the attempt stays requested and the next run retries it with the same key) | failure-identity#translate-at-entry |
| t137 | When deleting a card at the processor, "no such card" counts as done | failure-identity#give-failure-identity |
| t124 | Deleting the card at the processor is a reaction that runs after the erasure's tombstone is stored | design-for-replay#act-only-after-stored |
| t125 | That deletion passes the tombstone's id, with "card" added, as its idempotency key | design-for-replay#outside-effect-once-per-event |
| t115 | The one-off script also imports past charges and refunds from the processor | owner, t98 |
| t127 | What marks a past charge as handled: our stored event with the processor's charge id; a rerun skips ids already stored; nothing at the processor is marked | owner, t127 |
| t128 | A past charge files under the subscription id in its metadata, with the plan the subscription was on at import, marked "plan inferred" | owner, t128 |
| t140 | A past charge with no subscription id goes to an unmatched CSV; each month's revenue shows an "unmatched" line until finance's matches are fed back into a rerun of the import | owner, t128 and t140 |
| t136 | While the charges flag rolls out, rerunning the processor import fills in charges for subscriptions still on the old path | owner, t127 |

### Clock and zone

| # | Decision | Decided by |
|---|----------|-----------|
| t69 | Every instant is stored in UTC | utc-computation#convert-to-utc-on-entry |
| t30, t70 | The revenue month is the calendar month in Europe/Stockholm, passed to the revenue computation as its zone, because finance closes its months in Stockholm time | owner, t3 and t23; utc-computation#utc-unless-one-zone-matters |
| t113, t96 | A charge, refund or dispute falls in the Stockholm month of the time the processor reports for it; the processor's offset is not kept | owner, t96 |
| t138 | "As known on D" counts every event recorded up to the end of D in Stockholm time | owner, t138 |
| t29 | `asKnownOn` defaults to today | owner, t25 |
| t73 | A month that has not ended is answered with what is known so far | owner, t25 |
| t71 | The API returns times in UTC with the offset written out; the dashboard shows them in local time | utc-computation#local-time-only-for-people |
| t72 | Revenue month tests use instants that fall on different dates in UTC and Stockholm, with offsets east and west | utc-computation#test-east-and-west |
| t5 | When a charge is due and the retry schedule are unchanged | owner, t5 |

### Failures

| # | Decision | Decided by |
|---|----------|-----------|
| t75 | The API answers 404 for an unknown subscription, 409 for a version conflict, 400 for a refused change | failure-identity#give-failure-identity |
| t74 | Processor Declined / Unavailable, as above | failure-identity#translate-at-entry |

### Rollout, rollback and signals

| # | Decision | Decided by |
|---|----------|-----------|
| t76 | Each story ships and rolls back on its own | many-more-much-smaller-steps#shared-rollback-fate |
| t77 | Structural moves are stories of their own | many-more-much-smaller-steps#mixed-structural-behavioral |
| t78, t80 | Our service's event-first writes through its API are behind the rollout flag `subscription_writes_from_events` | flag-your-changes#decide-what-needs-flag; flag-your-changes#name-and-classify-flag |
| t130 | Recording charges as events is behind its own rollout flag, `charges_recorded_as_events` | flag-your-changes#decide-what-needs-flag |
| t79 | The history, revenue and erasure endpoints have no flag | flag-your-changes#decide-what-needs-flag (new endpoints are opt-in) |
| t81 | Each flag is turned on for a growing share of subscriptions, internal test subscriptions first | flag-your-changes#activate-progressively |
| t82 | With a flag off, our service writes the row in place as it does today, and the row stays correct. This is how the change is stopped (prompt item 8) | flag-your-changes#wire-behind-flag-off |
| t83 | The flags and the in-place paths are removed in their own change once fully on | flag-your-changes#remove-rollout-flags |
| t84 | An alert fires when the projector's checkpoint lags the newest event | dont-fly-blind#no-failure-signals |
| t85 | During rollout, a nightly check counts rows that differ from a rebuild of their events and alerts on any | dont-fly-blind#no-failure-signals |
| t86 | A charge request with no stored outcome after the run is counted and alerted | dont-fly-blind#no-failure-signals |
| t87 | No signal counts events stored | dont-fly-blind#vanity-metrics |

### The one-off import (t99)

Deviation recorded per practicality-beats-purity#undocumented-deviation,
agreed by the owner (t99):
- **Rule skipped:** the import script has no unit or black-box tests.
- **What following the rule would cost:** a test harness for a script
  that runs once, when the owner wants it "written quickly".
- **What skipping gains:** the script is written quickly.
- **How the result is checked instead:** a dry run on a copy of
  production. The count of events stored equals the count of rows read.
  Every row rebuilt from its "imported" event equals the original row,
  field by field. For past charges, each month's imported sum plus its
  unmatched sum equals what the processor reports.

### First-slice decisions

| # | Decision | Decided by |
|---|----------|-----------|
| t89 | No slice 0: the event table, the trigger, the endpoints and the CronJob all run on Postgres, Spring and Kubernetes, which already run | thin-vertical-slice#needs-slice-zero |
| t131 | Each epic is cut into the parts named in the prompt and the answers, most wanted first | thin-vertical-slice#one-slice-not-split |
| t132 | Epic A's slice 1 is charges and their outcomes in the history | owner, t129 |
| t133 | Slice 1 is cut by layer behind `charges_recorded_as_events` into 1a (record) and 1b (show) | thin-vertical-slice#one-slice-not-split |
| t134 | Changes through our API are cut by coverage: plan changes, then starts and cancellations | thin-vertical-slice#one-slice-not-split |
| t135 | Epic B's slice 1 is one month's revenue from recorded charges | owner, t3 |

Size reasons:
- t133: about 600 changed lines uncut, against about 250 for code that
  handles money.
- t134: about 450 changed lines uncut, against about 250.

Slice marks:
- **Epic A:** A1a is slice 1a, horizontal. A1b is slice 1b, vertical.
  A2 to A9 are vertical. A10 is structural.
- **Epic B:** B1 is slice 1, vertical. B2 to B5 are vertical.

### Shared contracts (parallel work collides on these)

- **`subscription_events`:** id, subscription id, version (unique with
  subscription id), type, payload, source, processor event id (unique
  when present), recorded at (UTC). It is created by
  *Record each charge attempt and its outcome so no customer is charged
  twice*. Later stories add types only, never columns, without changing
  this list here.
- **Source values:** `billing` (our service), `invoicing`,
  `support dashboard`, `processor`, `import`.
- **A history entry:** at (UTC with offset), what, plan (name at the
  time), amount, outcome or reason where there is one, processor charge
  id where there is one, source.
- **Revenue CSV columns:** date (Stockholm), subscription id, customer
  (customer id, or the anonymous id after erasure), plan (current name),
  plan inferred (yes/no), kind, amount.
  - `kind` is one of `charge`, `refund`, `dispute lost`, `total`,
    `unmatched`.
  - A `total` line carries a plan and that plan's sum.
  - An `unmatched` line carries the month's unmatched sum.
- **Errors:** the existing API's error shape.
- **Migrations:** each story takes the next migration number when it
  merges. The session's pick: numbers are taken in merge order.
- **The projector function:** every Epic A story from A2 onward touches
  it, so those stories are serial.

---

## Epic A: Keep every change to a subscription for support

As a support agent, I need every change to a customer's subscription
kept, so that I can tell the customer what happened to it, including
when they dispute a charge.

Out of scope:
- No change to how prices, proration or discounts are calculated.
- No new pricing plans. The rename changes names only: Basic to
  Starter, Pro to Team, prices unchanged.
- No reporting UI for finance beyond producing the month's revenue.
- No change to when a charge is due or how often it is retried.

### Verification

- **Entry point:** `GET /subscriptions/{id}/history` on our service.
  The support dashboard team calls it (t19, t27).
- **Observed:** that endpoint's response.
- **Stubbed:** the card processor (t7). Invoicing and the support
  dashboard are not run; the tests act in their place, writing to the
  table or calling our endpoints (t8).
- **Runs for real:** the service's own Postgres, in Testcontainers
  (t13).
- **Languages:** E2E tests in Kotlin (t11). Unit tests in Kotlin on
  JUnit 5 (t12).
- **Time:**
  - Givens dated in the past (changes, charges) are built as stored
    events before the service starts (t36,
    time-in-tests#how-tests-get-times).
  - Which subscriptions the nightly run charges is tested with "today"
    passed in as data (t37, time-in-tests#clock-in-coordination-only).
  - Black-box data is dated far from month boundaries (t15).
- **Contracts:**
  - Consumer contract tests pin the processor calls we make, against
    its stub (t9).
  - The history endpoint runs the support dashboard team's contract
    (t66).
  - The endpoints invoicing and the dashboard move to run their
    contracts (t103).
  - No shared compliance suite (t10, compliance-test-suites index
    entry).
- **Unit layer:** these are proven in unit tests, not through the entry
  point (t16, testing#push-tests-down, testing#layer-by-what-you-verify):
  - which events a request produces
  - applying an event to the row
  - which subscriptions are due
  - a plan's name on a date
- **What support does next with an entry (t21):** they read it to the
  customer, and in a dispute they match it to the disputed charge.
- **Black-box budget:** one happy and one unhappy scenario per boundary
  (t17, testing#budget-each-layer,
  testing__black-box-integration#one-happy-one-unhappy). Stories add
  pairs only for the boundaries this epic has none for: the nightly
  charge run, the processor webhook, our change API and the erasure
  endpoint.
- **Unhappy pick (owner, t20):** a direct write missing from the
  history. It outranks the other candidates as data lost. Erasure gets
  its own story.

```gherkin
Scenario: support reads what happened to a subscription
  Given subscription S started on plan "Pro" at 199.00 on 2026-03-10, before the rename
  And S changed to plan "Basic" at 99.00 on 2026-05-10, before the rename
  And a charge of 99.00 captured for S on 2026-06-10, before the rename
  And a refund of 99.00 for S on 2026-06-12
  When the support agent asks for S's history
  Then the history lists, oldest first:
    | on         | what            | plan    | amount |
    | 2026-03-10 | started         | "Pro"   | 199.00 |
    | 2026-05-10 | plan changed    | "Basic" | 99.00  |
    | 2026-06-10 | charge captured | "Basic" | 99.00  |
    | 2026-06-12 | refunded        | "Basic" | 99.00  |

Scenario: a change invoicing writes straight to the table is kept
  Given subscription S on plan "Team" with status active
  When invoicing sets S's status to cancelled by writing to the subscriptions table
  Then S's history ends with a status change from active to cancelled
```

---

## Epic B: Rebuild any past month's revenue for the accountant

As the accountant who closes each month, I need any past month's
revenue rebuilt, so that I can close the month, and restate it later.

Out of scope: the same four lines as Epic A.

### Verification

- **Entry point:** `GET /revenue/{month}?asKnownOn={date}` on our
  service. It returns CSV (t28). `asKnownOn` defaults to today (t29).
- **Observed:** the CSV.
- **Revenue for a month (owner, t23, t126):** charges captured in the
  Stockholm month, less refunds and lost disputes in that month.
- **What the accountant does next with it (t24):** they check each
  plan's total against the ledger and book it, using the lines to
  explain a total.
- **Stubbed, languages and time:** as in Epic A.
- **Unit layer:**
  - Which Stockholm month an instant falls in, and a month's totals,
    are proven in unit tests, with times east and west of the zone
    (t14, t72, time-in-tests#how-tests-get-times,
    utc-computation#test-east-and-west).
  - The as-known-on cut is proven in unit tests too.
- **Unhappy pick (t18):** an erased customer's revenue dropping out of
  a month. It is data lost, which ranks above a charge counted in the
  wrong month (wrong result).

```gherkin
Scenario: the accountant rebuilds a closed month
  Given a charge of 199.00 captured for subscription S1 on plan "Team" on 2026-10-15
  And a charge of 99.00 captured for subscription S2 on plan "Starter" on 2026-10-16
  And a refund of 99.00 for S2 on 2026-10-20
  When the accountant asks for the revenue for 2026-10
  Then the CSV's total for "Team" is 199.00
  And the CSV's total for "Starter" is 0.00
  And the CSV has one line each for the two charges and the refund

Scenario: an erased customer's revenue stays in the month
  Given a charge of 199.00 captured for subscription S of customer C on plan "Team" on 2026-10-15
  And C erased on 2026-11-20
  When the accountant asks for the revenue for 2026-10
  Then the CSV's total for "Team" is 199.00
  And the line for that charge names S's anonymous id in its customer column
```

---

## Stories: Epic A

### A1a. Record each charge attempt and its outcome so no customer is charged twice

Slice 1a of the walking skeleton (horizontal, behind
`charges_recorded_as_events`).

As a support agent, I need every charge attempt kept with its outcome,
so that I can match a disputed charge to what happened.

Out of scope: showing the attempts (*Show support a subscription's
charges and their outcomes*); outcomes and refunds reported later by
webhook.

Acceptance:

```gherkin
Scenario: a due subscription is charged once and its outcome kept
  Given subscription S on plan "Team" at 199.00, due to be charged today
  And the processor will capture S's charge
  When the nightly charge run runs
  Then the processor holds one charge of 199.00 for S
  And S has one charge attempt stored with outcome captured and the processor's charge id
  And S's next charge date has moved to its next period

Scenario: a run stopped after the processor call charges no one twice
  Given subscription S on plan "Team" at 199.00, due to be charged today
  And a charge attempt for S requested today with no outcome stored
  And the processor already captured that attempt's charge
  When the nightly charge run runs
  Then the processor holds one charge of 199.00 for S
  And S has one charge attempt stored with outcome captured

Scenario: a declined charge is kept as declined
  Given subscription S on plan "Team" at 199.00, due to be charged today
  And the processor will decline S's charge with reason "insufficient funds"
  When the nightly charge run runs
  Then S has one charge attempt stored with outcome declined and reason "insufficient funds"

Scenario: an unavailable processor leaves the attempt to be retried
  Given subscription S on plan "Team" at 199.00, due to be charged today
  And the processor is unavailable
  When the nightly charge run runs
  Then S has one charge attempt stored as requested with no outcome
  And the count of attempts without an outcome is 1

Scenario: with the flag off, the run charges as it does today
  Given subscription S on plan "Team" at 199.00, due to be charged today
  And recording charges as events is off for S
  And the processor will capture S's charge
  When the nightly charge run runs
  Then the processor holds one charge of 199.00 for S
  And S has no charge attempt stored
```

Black-box: the nightly charge run's pair, "a due subscription is
charged once and its outcome kept" and "a run stopped after the
processor call charges no one twice".

Constraints:
- The "charge requested" event is committed before the processor is
  called.
- Two runs at once cannot store two attempts for the same subscription
  and due date.
- The event table's shape is the one under Shared contracts, and later
  stories add types only.

Notes:
- The nightly run is the existing Kubernetes CronJob. Use its name as
  found in the code (t38).
- Rerunning the processor import fills in charges made while the flag
  was off for a subscription (t136).

### A1b. Show support a subscription's charges and their outcomes

Slice 1b, the walking skeleton's visible end.

As a support agent, I need a subscription's charges and their outcomes
listed, so that I can tell the customer what happened to a charge.

Out of scope: changes other than charges, which later stories add to
the same list.

Acceptance:

```gherkin
Scenario: support reads a subscription's charges
  Given subscription S on plan "Team"
  And a charge of 199.00 captured for S on 2026-06-10 with processor charge id "ch_1"
  And a charge of 199.00 declined for S on 2026-07-10 with reason "insufficient funds"
  When the support agent asks for S's history
  Then the history lists, oldest first:
    | on         | what            | plan   | amount | outcome              | processor charge id | source  |
    | 2026-06-10 | charge captured | "Team" | 199.00 |                      | "ch_1"              | billing |
    | 2026-07-10 | charge declined | "Team" | 199.00 | "insufficient funds" |                     | billing |
```

- Each entry's time is returned in UTC with the offset written out.
- An unknown subscription id returns 404.

Black-box: none.

Depends on: Record each charge attempt and its outcome so no customer
is charged twice.

Notes: This is the first step toward Epic A's happy path, which passes
once *Keep plan changes made through our API* and *Keep what the
processor reports later about a charge* land.

### A2. Keep what the processor reports later about a charge

As a support agent, I need refunds, disputes and late outcomes on the
subscription's history, so that I can explain a disputed charge from
start to end.

Out of scope: issuing refunds. Support does that in the processor's
own dashboard (t97).

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Team"
  And a charge of 199.00 captured for S with processor charge id "ch_1"

Scenario Outline: a later report on a charge is kept on its subscription
  When the processor reports <report> on "ch_1"
  Then the webhook is answered with 2xx
  And S's history ends with "<what>" of <amount> for "ch_1"

  Examples:
    | report             | what           | amount |
    | a refund of 50.00  | refunded       | 50.00  |
    | a dispute opened   | dispute opened | 199.00 |
    | a dispute lost     | dispute lost   | 199.00 |
    | a dispute won      | dispute won    | 199.00 |

Scenario: a charge that settles late gets its outcome
  Given a charge of 99.00 for S pending at the processor with processor charge id "ch_2"
  When the processor reports "ch_2" captured
  Then S's history shows the charge "ch_2" with outcome captured

Scenario: a report sent twice is kept once
  Given the processor's refund report "evt_9" on "ch_1" already kept
  When the processor sends "evt_9" again
  Then the webhook is answered with 2xx
  And S's history has one refund entry for "ch_1"

Scenario: a report on a charge we never recorded is kept under the subscription its metadata names
  Given a charge "ch_3" captured at the processor with subscription id S in its metadata and no attempt stored here
  When the processor reports a refund of 30.00 on "ch_3"
  Then S's history ends with "refunded" of 30.00 for "ch_3"
```

Black-box: the webhook's pair, "a later report on a charge is kept on
its subscription" (the refund row) and "a report sent twice is kept
once".

Constraints:
- The 2xx is sent only after the report's event is stored. A report
  that cannot be stored is answered with an error, so the processor
  sends it again.
- The webhook's signature is checked as the existing webhook handler
  checks it, before anything is read from the report.

Depends on: Show support a subscription's charges and their outcomes.

### A3a. Keep plan changes made through our API

Behind `subscription_writes_from_events`.

As a support agent, I need every plan change kept, so that I can tell
the customer which plan they were on and when.

Out of scope: starts and cancellations (*Keep starts and cancellations
made through our API*).

Acceptance:

```gherkin
Scenario: a plan change is kept and the row shows it
  Given subscription S on plan "Team" at 199.00
  When S's plan is changed to "Starter" through our API
  Then the response shows S on plan "Starter" at 99.00
  And the subscriptions row for S holds plan "Starter" and price 99.00
  And S's history ends with "plan changed" to "Starter" at 99.00 from source billing

Scenario: a change to a plan that does not exist keeps nothing
  Given subscription S on plan "Team" at 199.00
  When S's plan is changed to "Gold" through our API
  Then the response is 400 naming "Gold"
  And the subscriptions row for S holds plan "Team"
  And S's history has no plan change

Scenario: with the flag off, the row is written in place as today
  Given subscription S on plan "Team" at 199.00
  And writes from events are off for S
  When S's plan is changed to "Starter" through our API
  Then the subscriptions row for S holds plan "Starter" and price 99.00

Scenario: turning the flag off keeps billing correct
  Given subscription S changed to plan "Starter" at 99.00 while writes from events were on
  And writes from events are now off for S
  When S's plan is changed to "Team" through our API
  Then the subscriptions row for S holds plan "Team" and price 199.00
```

Black-box: our change API's pair, "a plan change is kept and the row
shows it" and "a change to a plan that does not exist keeps nothing".

Constraints:
- The event is stored before the projector writes the row.
- The API answers only after the projector's checkpoint passes that
  event.
- Two concurrent changes to one subscription cannot both be stored: the
  second gets 409.
- Only one projector runs at a time.
- The row the projector writes is identical, column for column, to
  what the in-place path would write for the same change, so the flag
  can be turned off at any time.

Depends on: Keep what the processor reports later about a charge.

### A3b. Keep starts and cancellations made through our API

Behind `subscription_writes_from_events`.

As a support agent, I need a subscription's start and cancellation
kept, so that I can tell the customer when it began and ended.

Acceptance:

```gherkin
Scenario: a started subscription's history begins with its start
  Given customer C
  When a subscription is started for C on plan "Team" through our API
  Then the new subscription's row holds plan "Team" and status active
  And its history begins with "started" on plan "Team" at 199.00 from source billing

Scenario: a cancellation is kept
  Given subscription S on plan "Team" with status active
  When S is cancelled through our API
  Then the subscriptions row for S holds status cancelled
  And S's history ends with a status change from active to cancelled from source billing
```

- A start stores a "customer linked" event naming C, the only event
  that names the customer.

Black-box: none.

Depends on: Keep plan changes made through our API.

### A4. Keep changes invoicing and the dashboard write straight to the table

As a support agent, I need changes the other services make directly
kept too, so that no change to a subscription is missing when I explain
it.

Out of scope: moving those services off the table (*Let invoicing and
the dashboard read and change subscriptions through our API*).

Acceptance:

```gherkin
Scenario Outline: a direct write is kept with its source
  Given subscription S on plan "Team" at 199.00 with status active
  When <writer> sets S's <column> to <to> by writing to the subscriptions table
  Then S's history ends with a <column> change from <from> to <to> from source <source>

  Examples:
    | writer               | column | from   | to        | source            |
    | invoicing            | status | active | cancelled | invoicing         |
    | the support dashboard| price  | 199.00 | 149.00    | support dashboard |
    | our service, flag off| status | active | cancelled | billing           |

Scenario: a change through our API is kept once
  Given subscription S on plan "Team" with writes from events on
  When S's plan is changed to "Starter" through our API
  Then S's history has one plan change to "Starter"
```

Black-box: Epic A's unhappy path, the invoicing row.

Constraints:
- The trigger records the event in the same transaction as the write.
- The trigger carries a comment naming the exception to
  design-for-replay#state-only-from-projectors and the owner's reason
  (t91).
- The trigger stores a fact ("status changed"), never the request.

Depends on: Keep starts and cancellations made through our API.

### A5. Bring the 400,000 existing subscriptions into the history

As a support agent, I need every existing subscription in the history,
so that I can explain one that started before this shipped.

Out of scope: past charges and refunds (*Bring past charges and refunds
from the processor into revenue*).

Acceptance:
- A dry run on a copy of production reports the number of rows read
  and the number of "imported" events. The two numbers are equal.
- The dry run reports every row whose rebuild from its "imported" event
  differs from the original, field by field. The list is empty.
- After the real run, each existing subscription's history begins with
  one "imported" entry holding its plan, price, status and next charge
  date at import, from source import.
- A second run stores nothing for a subscription already imported.
- The script's header records the t99 deviation: the rule skipped,
  what following it would cost, what skipping gains, and the dry-run
  check that replaces it.

Black-box: none (t99).

Constraints:
- One run's events are stored in one write.
- A write to a subscription during the run is neither lost nor
  overwritten by its "imported" event.

Depends on: Keep changes invoicing and the dashboard write straight to
the table.

Notes: The trigger is live before the import runs, so a change made
during or after the import is recorded.

### A6. Show the plan's name as it was when the change was made

As a support agent, I need each entry to show the plan's name at the
time, so that what I read matches what the customer saw.

Acceptance:

```gherkin
Scenario: entries before and after the rename keep their own names
  Given subscription S started on plan "Pro" at 199.00 on 2026-03-10
  And the plans renamed on 2026-07-01
  And a charge of 199.00 captured for S on 2026-07-10
  When the support agent asks for S's history
  Then the 2026-03-10 entry shows plan "Pro"
  And the 2026-07-10 entry shows plan "Team"
  And the subscriptions row for S holds plan "Team"
```

- After the rename migration, the plans are "Starter", formerly
  "Basic", and "Team", formerly "Pro", each at its unchanged price.

Black-box: none.

Depends on: Bring the 400,000 existing subscriptions into the history.

### A7. Erase a customer while keeping the books

As a support agent, I need a customer who asks to be erased to be
erased, so that we meet the privacy law while finance keeps its
figures.

Out of scope: erasing data held by invoicing or the support dashboard;
scrubbing Postgres backups, which keep an erased customer's data until
their normal retention expires (owner, t143).

Acceptance:

```gherkin
Background:
  Given customer C with name "Ada Berg" and email "ada@example.org"
  And subscription S of C on plan "Team" with status active
  And a charge of 199.00 captured for S on 2026-10-15

Scenario: an erased customer's personal data is gone
  When support files C's erasure through the support dashboard
  Then no stored record and no history response holds "Ada Berg"
  And no stored record and no history response holds "ada@example.org"
  And the processor received a deletion of C's stored card

Scenario: an erased customer's subscriptions stop and their books stay
  When support files C's erasure through the support dashboard
  Then the subscriptions row for S holds status cancelled
  And S's history names an anonymous id as its customer
  And S's history still lists the charge of 199.00 on 2026-10-15

Scenario: a processor that cannot be reached still gets the card deleted
  Given the processor is unavailable
  When support files C's erasure through the support dashboard
  Then no stored record holds "ada@example.org"
  And the processor received a deletion of C's stored card once it was reachable again

Scenario: a card the processor no longer holds counts as deleted
  Given the processor answers that C's card does not exist
  When support files C's erasure through the support dashboard
  Then C's erasure is recorded as done
```

- Erasing an unknown customer returns 404.

Black-box: the erasure endpoint's pair, "an erased customer's personal
data is gone" and "a processor that cannot be reached still gets the
card deleted".

Constraints:
- S's cancellation is stored before the tombstone.
- The tombstone is stored before the card deletion is attempted.
- The deletion passes the tombstone's id, with "card" added, as its
  idempotency key.

Depends on: Show the plan's name as it was when the change was made.

### A8. Let invoicing and the dashboard read and change subscriptions through our API

As a support agent, I need the other services' changes to pass through
our service, so that every change is checked and kept the same way.

Acceptance:

```gherkin
Scenario: a change invoicing makes through our API is kept with its source
  Given subscription S on plan "Team" with status active
  When invoicing sets S's status to cancelled through our API
  Then S's history ends with a status change from active to cancelled from source invoicing
```

- For each read and each write invoicing and the support dashboard make
  on the subscriptions table today, an endpoint on our service serves
  it.
- Invoicing's and the support dashboard's consumer contracts pass
  against those endpoints.

Black-box: none.

Depends on: Erase a customer while keeping the books.

Notes: The reads and writes to cover come from the two teams' contracts
and their current queries; both teams have agreed to move within a few
weeks (t1).

### A9. Revoke direct table access and remove the trigger

As a support agent, I need direct writes to be impossible, so that no
change can bypass the history.

Acceptance:

```gherkin
Scenario: a direct write is refused
  Given invoicing and the support dashboard have moved to our API
  When invoicing's database user writes to the subscriptions table
  Then Postgres refuses the write
```

- Neither invoicing's nor the support dashboard's database user has any
  grant on the subscriptions table.
- The trigger and its exception comment are gone.

Black-box: none.

Depends on: Let invoicing and the dashboard read and change
subscriptions through our API.

Notes: Lands only once both teams have shipped their move and
`subscription_writes_from_events` is fully on (t107).

### A10. Remove the rollout flags and the in-place paths

Structural: removes `subscription_writes_from_events`,
`charges_recorded_as_events` and the in-place write paths. With both
flags fully on, behaviour does not change. Needed by none. It finishes
the rollout of *Keep plan changes made through our API* and *Record each
charge attempt and its outcome so no customer is charged twice*
(flag-your-changes#remove-rollout-flags).

Acceptance:
- Every existing test passes unchanged, with the flag-off cases
  removed.

Depends on: Revoke direct table access and remove the trigger.

---

## Stories: Epic B

### B1. Rebuild a month's revenue as CSV with per-plan totals

Slice 1 of Epic B.

As the accountant who closes each month, I need a month's revenue with
a total per plan and a line per charge, so that I can close the month
against the ledger.

Out of scope: restating as known on an earlier date; months before
go-live.

Acceptance:

```gherkin
Scenario: the accountant rebuilds a closed month
  Given a charge of 199.00 captured for subscription S1 on plan "Team" on 2026-10-15
  And a charge of 99.00 captured for subscription S2 on plan "Starter" on 2026-10-16
  And a refund of 99.00 for S2 on 2026-10-20
  When the accountant asks for the revenue for 2026-10
  Then the CSV's total for "Team" is 199.00
  And the CSV's total for "Starter" is 0.00
  And the CSV has one line each for the two charges and the refund

Scenario Outline: a lost dispute counts in the month it was lost
  Given a charge of 199.00 captured for subscription S on plan "Team" on 2026-09-20
  And a dispute on that charge lost on 2026-10-05
  When the accountant asks for the revenue for <month>
  Then the CSV's total for "Team" is <total>

  Examples:
    | month   | total   |
    | 2026-09 | 199.00  |
    | 2026-10 | -199.00 |

Scenario Outline: a capture falls in its Stockholm month
  Given a charge of 10.00 captured for subscription S on plan "Team" at <captured at>
  When the accountant asks for the revenue for <month>
  Then the CSV's total for "Team" is 10.00

  Examples:
    | captured at                | month   |
    | 2026-10-31T22:30:00Z       | 2026-10 |
    | 2026-10-31T23:30:00Z       | 2026-11 |
    | 2026-11-01T01:30:00+03:00  | 2026-10 |
    | 2026-10-31T19:00:00-05:00  | 2026-11 |
    | 2026-06-30T21:59:59Z       | 2026-06 |
    | 2026-06-30T22:00:00Z       | 2026-07 |
```

- Each line carries date (Stockholm), subscription id, customer, plan,
  plan inferred, kind and amount, as under Shared contracts.
- A month that has not ended returns what is recorded so far.
- A month that is not a calendar month, such as "2026-13", returns
  400.

Black-box: Epic B's happy path.

Depends on: Keep what the processor reports later about a charge.

### B2. Restate a month as known on a date

As the accountant who closes each month, I need a month rebuilt as it
was known on a given day, so that I can reproduce the figure I closed
and see what has changed since.

Acceptance:

```gherkin
Scenario Outline: what was recorded by the end of the day counts
  Given a charge of 199.00 captured for subscription S on plan "Team" on 2026-10-15
  And a refund of 199.00 for S dated 2026-10-28, recorded at <recorded at>
  When the accountant asks for the revenue for 2026-10 as known on <as known on>
  Then the CSV's total for "Team" is <total>

  Examples:
    | recorded at          | as known on | total  |
    | 2026-11-20T22:30:00Z | 2026-11-20  | 0.00   |
    | 2026-11-20T23:30:00Z | 2026-11-20  | 199.00 |
    | 2026-11-20T23:30:00Z | 2026-11-21  | 0.00   |
```

- Without a date, the month is answered as known today.

Black-box: none.

Depends on: Rebuild a month's revenue as CSV with per-plan totals.

Notes: 23:30Z on 2026-11-20 is 00:30 on 2026-11-21 in Stockholm (t138).

### B3. Bring past charges and refunds from the processor into revenue

As the accountant who closes each month, I need months before go-live
rebuilt too, so that I can restate any past month.

Acceptance:

```gherkin
Scenario: a past charge without a plan is filed under the plan at import
  Given subscription S imported on plan "Team"
  And a past charge of 199.00 captured at the processor for S on 2025-05-03, with no plan in its metadata
  When the accountant asks for the revenue for 2025-05
  Then the CSV's line for that charge shows plan "Team" with plan inferred yes

Scenario: a past charge with no subscription is shown as unmatched
  Given a past charge of 49.00 captured at the processor on 2025-05-03, with no subscription id in its metadata
  When the accountant asks for the revenue for 2025-05
  Then the CSV's unmatched line is 49.00
```

- The import writes each past charge without a subscription id to an
  unmatched CSV with its processor charge id, capture time and amount.
- A rerun given finance's matches (processor charge id to subscription
  id) stores the matched charges and skips every processor charge id
  already stored.
- The dry run reports, per month, the processor's captured total less
  refunds and lost disputes, and the imported sum plus the unmatched
  sum. The two are equal.

Black-box: none (t99).

Depends on: Restate a month as known on a date; Bring the 400,000
existing subscriptions into the history.

### B4. Keep an erased customer's revenue in its month

As the accountant who closes each month, I need an erased customer's
charges still counted, so that an erasure never changes a closed month.

Acceptance:

```gherkin
Scenario: an erased customer's revenue stays in the month
  Given a charge of 199.00 captured for subscription S of customer C on plan "Team" on 2026-10-15
  And C erased on 2026-11-20
  When the accountant asks for the revenue for 2026-10
  Then the CSV's total for "Team" is 199.00
  And the line for that charge names S's anonymous id in its customer column
```

Black-box: Epic B's unhappy path.

Depends on: Erase a customer while keeping the books; Bring past
charges and refunds from the processor into revenue.

### B5. Total revenue under the plan's current name

As the accountant who closes each month, I need a month that spans the
rename to total under one name, so that each plan's total matches one
ledger line.

Acceptance:

```gherkin
Scenario: charges before and after the rename total together
  Given a charge of 199.00 captured for subscription S1 on plan "Pro" on 2026-06-10
  And the plans renamed on 2026-06-15
  And a charge of 199.00 captured for subscription S2 on plan "Team" on 2026-06-20
  When the accountant asks for the revenue for 2026-06
  Then the CSV's total for "Team" is 398.00
  And the CSV has no total for "Pro"
```

Black-box: none.

Depends on: Keep an erased customer's revenue in its month; Show the
plan's name as it was when the change was made.

---

## Dependency summary

```
A1a → A1b → A2 → A3a → A3b → A4 → A5 → A6 → A7 → A8 → A9 → A10
                  A2 → B1 → B2 → B3 (also after A5) → B4 (also after A7) → B5 (also after A6)
```

- **Epic A runs in one lane.** Every Epic A story from A2 onward
  changes the projector and the event types, so they are serial.
- **Epic B runs in a second lane.** Once *Keep what the processor
  reports later about a charge* lands, B1 and B2 run beside A3a to A5.
  They read `subscription_events` and add the revenue package and its
  endpoint, and they change no projector code.
- **Where the lanes meet:** B3 waits for A5, B4 for A7 and B5 for A6.
  The event table's shape and the migration numbering are settled
  under Shared contracts.
- **Operational gates outside the code:**
  - A9 lands only after both teams have moved and
    `subscription_writes_from_events` is fully on.
  - Turn `charges_recorded_as_events` fully on before finance relies on
    a month. For subscriptions still off, rerun the processor import
    (t136).
