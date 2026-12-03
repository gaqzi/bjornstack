# Subscription history and month rebuild

Status: approved by the owner (t150).

Two epics share one architecture: **Epic A, support history** and **Epic B,
finance month rebuild**. Each design choice below names what was decided and
who decided it: a strategy step (`<strategy>#<id>`), the owner's answer
(`owner, t<n>`), the request's own words, or "the session's pick" (a
builder's choice; "owner deferred" where the owner handed the item back).
Thread numbers (t<n>) refer to the definition session.

Exit test (owner, t8): every change to every subscription is kept, so
support can see what happened and finance can rebuild any past month's
billed revenue, while charges still never go out twice.

---

# Epic A: support history

As a support agent, I need every change to a customer's subscription kept,
so that I can settle a customer's dispute about what happened to their
subscription. (owner, t4)

## Out of scope

- No customer-facing view of the history. (owner, t7)
- No change to what plans cost or which plans exist, beyond carrying the
  rename Basic to Starter and Pro to Team, prices unchanged. (owner, t7)
- No change to how a subscription's price is calculated. (owner, t7)
- No new reporting beyond rebuilding a month's revenue. (owner, t7)
- Card processor webhooks such as chargebacks. (owner, t102)
- Asking the card processor to delete an erased customer's card; the
  privacy team keeps doing that by hand. (owner, t105)
- Refunds; they are handled outside billing. (owner, t35)

## Verification

**Boundaries and their black-box pairs** (testing#budget-each-layer,
testing__black-box-integration#one-happy-one-unhappy):

| Boundary | Entry point | Happy | Unhappy |
|---|---|---|---|
| Billing HTTP API | the plan-change and cancel endpoints, `GET /subscriptions/{id}/history` | a plan change is kept in the history (owner approved, t45) | an earlier change is still listed after a later one (owner, t38) |
| Direct SQL | SQL on the `subscriptions` table as invoicing's and the dashboard's database users (request; t13) | invoicing's status write is listed with invoicing as its source | billing's own change is listed once, not again by the capture (t132) |
| Nightly charge run | the scheduled run, started by its schedule in test configuration (t43) | a due subscription is charged once (owner approved, t45) | a run that lost the processor's answer runs again and sends the same key (t29) |
| Erasure | `POST /erasures` (t47) | the customer's name, email and card reference are deleted (A8) | a request for a customer billing does not know is answered 2xx and recorded (t145) |
| Plan rename | `POST /plans/{id}/rename` (t118) | a renamed plan reads "Basic (now Starter)" in history (A6) | a rename of an unknown plan is refused (t146) |

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan "Team" at 30.00 a month, active
  When the customer changes S1 to plan "Starter" through the plan-change endpoint
  Then GET /subscriptions/S1/history lists an entry with plan from "Team" to "Starter"
  And that entry has price from 30.00 to 10.00
  And that entry names "web app" as its source

Scenario: a due subscription is charged once
  Given subscription S1 on plan "Team" at 30.00 a month, active, next charge date 2024-03-15
  When the nightly charge run runs
  Then the processor received one charge of 30.00 for S1
  And GET /subscriptions/S1/history lists the charge of 30.00
```

The charge happy path's first Then reads "received one charge" rather than
"holds one charge": the stub records requests and keeps no state (t148).

**What runs for real and what is stubbed**
- The billing service and its own Postgres run for real.
  (testing__black-box-integration#real-inside-stub-outside; t10)
- The card processor is stubbed with WireMock; invoicing and the support
  dashboard do not run. (testing__black-box-integration#real-inside-stub-outside; t11, t12)
- Harness: Spring Boot test with Postgres in Testcontainers and WireMock for
  the processor. (the session's pick, t20)
- "The processor accepted but its answer never reached billing" is a WireMock
  stub that records the request and resets the connection. (the session's pick)
- Invoicing's and the dashboard's direct writes are driven by connecting as
  their own database users, created in the test database. (owner, t100)
- Each scenario runs once; nothing in it is nondeterministic.

**Contract tests**
- Card processor, consumer side: only the calls the charge code makes, the
  charge with its idempotency key and the accepted, declined and 5xx
  answers. (testing__contract#identify-what-you-use; t14)
- Invoicing and the dashboard, provider side: their actual queries, which the
  owner is collecting from both teams, run against billing in its suite, and a
  failing one blocks the change. (testing__contract#collect-consumer-contracts,
  testing__contract#failing-contract-blocks-change; t15, t16, owner t136)
- No compliance suite: one implementation, no stateful double.
  (guidance/index.md, compliance-test-suites; t17)

**Languages and layers**
- Black-box tests in Kotlin. (request: "written in Kotlin"; t18)
- Unit tests in Kotlin on JUnit 5. (the session's pick, t19)
- Every decision on data is proven in unit tests, not through an entry point:
  which events a request produces, applying an event, whether a subscription
  is due, the charge key, the month a charge falls in, the billed amount.
  (testing#push-tests-down, testing#layer-by-what-you-verify; t21)

**Time** (strategies/time-in-tests.md)
- Whether a subscription is due and which month a charge falls in are
  decided by pure functions with "now" passed in, tested as data with no
  clock. (time-in-tests#how-tests-get-times; t22, t23)
- Black-box tests read the real clock and use data dated years back or
  mid-month in a past year. (time-in-tests#fixed-times-far-from-boundaries; t24)
- Past charges for the revenue test are stored events written before the
  service starts. (time-in-tests#how-tests-get-times; t44)
- No setting in the shipped program replaces the clock.

**What the actor does next with each output**
- A history entry: the support agent quotes it to the customer to settle the
  dispute; if it shows a mistake was ours, they correct it with the tools
  they already have, outside this work. (owner, t36)

## Architecture

### Capabilities and packages
| Decision | Decided by |
|---|---|
| Capabilities: `subscriptions` (every change and current state), `charges` (what is due, charging the processor), `revenue` (a month's billed amounts), `plans` (stable plan id, name, price), `erasure` (erasure requests) | domain-first-packaging#identify-domains (t48–t52) |
| subscriptions, charges, revenue, plans keep the request's nouns | the request's words: "subscription", "Charges", "revenue", "Plans" (t53) |
| The erasure capability is named `erasure` | the session's pick, owner deferred: names the legal act plainly (t113) |
| One top-level package per capability | structure-is-intent#tree-shows-boundaries (t54) |
| No capability imports another; an application layer wires them | domain-first-packaging#no-sibling-domain-imports (t55) |
| The processor's types stay inside `charges`, behind its own types | domain-first-packaging#wrap-external-at-boundary (t56) |
| Exports: `subscriptions.Change`, `charges.Outcome`, `revenue.BilledMonth`, `plans.Offering` | domain-first-packaging#exports-extend-package-name (t57–t60) |
| Everything else unexported until a caller outside needs it | intentionally-public#default-unexported (t61) |

### Computation apart from coordination
| Decision | Decided by |
|---|---|
| Pure: the events a request produces; applying an event to state; whether a subscription is due; the charge key; the month a charge falls in; a month's billed amount | compute-or-coordinate#logic-apart-from-collaborators (t62–t65) |
| HTTP handlers, the projector loop, the nightly run and the charge step only coordinate | compute-or-coordinate#logic-apart-from-collaborators (t66) |
| Clock, zone and processor client are handed to coordinators set up at wiring | testing__unit#collaborators-received-set-up (t67) |

### Shared data and its owner
| Decision | Decided by |
|---|---|
| The `subscriptions` table is shared by billing, invoicing and the dashboard | boundary-communication#find-shared-data (t68) |
| Billing owns status and next charge date; others' writes become requests checked by billing's rules | owner, t99 (boundary-communication#single-owner) |
| Invoicing's and the dashboard's direct reads and writes are replaced by billing's API | boundary-communication#remove-back-doors (t69) |
| Their teams change their code | owner, t3 |
| The table keeps its columns while they move | grow-dont-break#add-new-alongside-old (t70) |
| Direct access is removed once both moved | grow-dont-break#grow-then-prune-internal; the request calls them "internal services" (t71) |
| Callers of billing's API are identified by one service credential per caller, and the caller is recorded as the source; other callers get 401 | the session's pick, owner deferred: owner said it is fine (t139) |

### Events, replay and charges
| Decision | Decided by |
|---|---|
| A change through the API: checked, its event stored, the projector writes the row, then the response is sent | design-for-replay#act-only-after-stored (t73) |
| With t87's flag on, only the projector writes billing's own changes to the row | design-for-replay#state-only-from-projectors (t74) |
| Capture mechanism (A): a trigger on `subscriptions` stores each direct write, and each in-place write billing makes with the flag off, as a change event in the same transaction | design-for-replay#state-only-from-projectors over permanent capture (t114) |
| The trigger is a temporary deviation from design-for-replay#state-only-from-projectors. Owner's reason: "invoicing and the support dashboard must keep working, including their writes, during the few weeks those teams need to move to billing's API, and no change may be missing from the history meanwhile." Reviewers: the owner and the invoicing and support dashboard team leads | owner, t98; practicality-beats-purity#self-approved-deviation (t115) |
| Until they move, direct writes are recorded as written, without billing's checks | owner's t98 words (t116) |
| Events record plan id and the plan's name at the time | design-for-replay#fact-not-request-recorded (t75) |
| Events are never edited; erasure removes only through a tombstone | design-for-replay#events-unedited-tombstone-removal (t76) |
| Subscription events carry an anonymous customer id, never name, email or card reference | owner, t104 (t131) |
| Events about a subscription, charge outcomes included, go in one `subscription_events` table; plans has `plan_events`; no shared event framework | earned-abstraction#keep-duplication-under-three (t72) |
| The nightly run stores one "charge due" per subscription, due date and attempt; the store refuses a second | tenets/design-for-replay.md, Terms (t128) |
| The processor's answer is stored as an event before the next charge date moves | design-for-replay#outside-effect-once-per-event (t78) |
| Rebuilding a projection never sends a charge | design-for-replay#outside-effect-once-per-event (t79) |
| Charge idempotency key: `<subscription id>:<due date>:<attempt>`, the attempt rising only after a stored decline | owner, t110 (t127, replacing t39 and t80) |
| Both the existing job and the event-driven charge step send this key, so switching between them cannot charge twice | the request: "customers' billing stays correct when I do" (t127) |
| A decline stores its outcome, sets the subscription past due, and is retried next night; a timeout, connection error or 5xx stores no outcome and is retried next night with the same key | owner, t110 (t129) |
| Erasure: the tombstone is stored, then a reaction deletes name, email and card reference from `customers`, then billing answers 2xx | owner, t101, t134 |
| An erasure for a customer billing does not know is answered 2xx and stored as "nothing to erase" | owner, t134 |
| A rename is one stored "plan renamed" event per plan, through `POST /plans/{id}/rename`, and adds no subscription history entry | design-for-replay#state-as-only-record (t117); the session's pick, owner deferred (t118); owner t107 (t119) |

### Clock and zone
| Decision | Decided by |
|---|---|
| Every instant is UTC from where it enters | utc-computation#convert-to-utc-on-entry (t81) |
| "Today" for the charge run is the UTC date | utc-computation#utc-unless-one-zone-matters: the request names no clock the run is read against (t120) |
| Next charge date stays a calendar date, not an instant | utc-computation, MISAPPLICATIONS (t82) |
| A charge carries billing's own recording time in UTC; no offset is kept | owner, t103 |

utc-computation has no id for the calendar-date rule; it is cited by section.

### Shipping, flags and signals
| Decision | Decided by |
|---|---|
| Each slice ships and rolls back alone; schema additions deploy before the code that uses them | many-more-much-smaller-steps#shared-rollback-fate (t84) |
| Structural and behavioural changes are separate stories | many-more-much-smaller-steps#mixed-structural-behavioral (t85) |
| New endpoints (history, revenue, erasure, rename, the reads and writes for invoicing and the dashboard) have no flag | flag-your-changes#decide-what-needs-flag (t86) |
| Rollout flag `subscription_changes_through_events`: true means API changes are stored as events and the projector writes the row | flag-your-changes#decide-what-needs-flag, flag-your-changes#name-and-classify-flag (t87) |
| Rollout flag `charges_from_events`: true means charges are sent from stored "charge due" events; false keeps the existing job | flag-your-changes#decide-what-needs-flag (t88) |
| Sending the key from the existing job ships without a flag | flag-your-changes#decide-what-needs-flag: a known fix ships directly (t130) |
| Flags live in a `flags` table in billing's Postgres, read once per request or per run; each row holds state, removal condition and owner | the session's pick, owner deferred (t124); flag-your-changes#name-and-classify-flag (t126) |
| Flags widen by share of subscriptions, starting small | flag-your-changes#activate-progressively (t89) |
| Each flag is removed in its own change once fully on | flag-your-changes#remove-rollout-flags (t90) |
| Stopping the change means turning the flags off: billing writes in place again, the trigger keeps the history whole, the existing job charges with the same keys | owner's item 8; t87, t88, t114, t127 |
| Alert when the projector's checkpoint lags the newest event | dont-fly-blind#no-failure-signals (t91) |
| Alert when a "charge due" has no stored outcome after the run | dont-fly-blind#no-failure-signals (t92) |
| Nightly check: a projection rebuilt from events against the live table; alert on any differing row | dont-fly-blind#no-failure-signals (t93) |
| Charge signals count accepted against due, not events stored | dont-fly-blind#vanity-metrics (t94) |
| The feature's reasoning lives in this file's design sections | say-it-once#feature-reasoning-in-design-doc (t95) |

### First-slice decisions
| Decision | Decided by |
|---|---|
| No slice 0: new tables in a database already wired | thin-vertical-slice#needs-slice-zero (t125) |
| Cut by part, each part a vertical slice, most wanted first | thin-vertical-slice#one-slice-not-split (t96) |
| Slice 1 (a plan change kept and shown) is cut by layer into 1a, horizontal behind `subscription_changes_through_events`, and 1b, vertical | thin-vertical-slice#one-slice-not-split (t133) |

Size reason for the slice 1 cut: about 550 changed lines uncut, against
about 250 for code that handles money.

Slice marks: A1a horizontal; A1b, A2–A11 and B1 vertical; A12, A13
structural.

### The one-off migration (A7)
| Decision | Decided by |
|---|---|
| Skips black-box and unit tests; checked instead against the old rows | owner, t111 |
| No flag | the session's pick, owner deferred: it runs once (t121) |
| One SQL file outside the capability packages | the session's pick, owner deferred: belongs to no capability (t122) |
| Checked by comparing every row of a projection rebuilt from its events against the old rows | owner, t111 (t123) |

Deviation recorded (practicality-beats-purity#undocumented-deviation):
following the testing rules would cost about a week of harness work for
code that runs once; skipping them gains that week; a bad mapping is caught
instead by the row-by-row comparison, run first against a copy of
production and then against production.

### Shared contracts
- **History entry** (`GET /subscriptions/{id}/history`, 200, oldest first):
  `at` (UTC instant), `kind`, `source`, and for each changed field
  `{from, to}`. Kinds: `brought over`, `plan changed`, `status changed`,
  `next charge date changed`, `charge due`, `charge accepted`,
  `charge declined`, `customer erased`. Sources: `web app`, `invoicing`,
  `support dashboard`, `charge run`, `migration`, `privacy`. A plan renamed
  since the entry reads `"<name then> (now <name now>)"`. (t147)
- **Statuses**: active, past due, cancelled.
- **Charge key**: `<subscription id>:<due date>:<attempt>`, attempt from 1.
- **Refusals on new endpoints**: the status code and a body
  `{"reason": "<text>"}`.
- **Collisions**: A1a to A11 all change the write path, the projector or the
  `subscriptions` table, so they land one after another. Each adds its own
  schema migration in dependency order. The constraint refusing a second
  "charge due" is named `subscription_events_charge_due_once` and is created
  by A5.

---

# Epic B: finance month rebuild

As a finance controller, I need any past month's revenue rebuilt from the
subscription history, so that I can reconcile it against what was booked.
(owner, t5)

## Out of scope

- Months before go-live. (owner, t106)
- Recognised revenue spread over service periods; this is billed amounts.
  (owner, t6)
- Refunds. (owner, t35)
- Totals per plan or any other report. (owner, t7)

## Verification

Entry point: `GET /revenue/billed?month=YYYY-MM`, answering `text/csv` with
columns `subscription_id,billed_amount`, one row per subscription (t34, t41,
t42). Observed: the CSV body. Stubbed: nothing; it reads billing's own
Postgres. Harness, languages and time approach as Epic A.

| Boundary | Happy | Unhappy |
|---|---|---|
| Revenue endpoint | a past month's billed amount per subscription (owner approved, t45) | an erased customer's billed amount is still in the month (t30; lands in A8) |

```gherkin
Scenario: a past month's billed revenue is rebuilt per subscription
  Given subscription S1 had a charge of 30.00 accepted by the processor on 2025-10-15
  When finance asks GET /revenue/billed?month=2025-10
  Then the CSV has a row for S1 with billed amount 30.00
```

What the finance controller does next with each row: matches it to what the
ledger booked for that subscription and month, and investigates any
difference. (owner, t37)

## Architecture

Epic A's architecture holds. In addition:

| Decision | Decided by |
|---|---|
| Billed = charges the processor accepted, by billing's recording time | owner, t35, t103 |
| The month is cut in Europe/Stockholm | owner, t5 (utc-computation#utc-unless-one-zone-matters; t25) |
| Month tests use times that fall on different dates in UTC and Stockholm | utc-computation#test-east-and-west (t83) |
| A month before the first month that can be rebuilt is refused with 422, naming that month | owner, t137 |
| A month that has not ended in Stockholm is refused with 422 | owner, t137 |
| A subscription with no accepted charge in the month has no row | owner, t149 |
| The first month that can be rebuilt is a setting, `revenue.first-month`, filled at go-live with the first Stockholm month that starts after A4 is deployed | the session's pick: data is complete from then (t141) |

---

# Stories

## A1a. Store each plan change as an event, behind a flag

Slice 1a, horizontal (Epic A).

As a support agent, I need each plan change made through billing stored as
an event, so that I can later settle a dispute from the full history.

Out of scope: showing the history (A1b); cancellations (A2).

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan "Team" at 30.00 a month, active

Scenario: with the flag on, a plan change is stored and the projector writes the row
  Given subscription_changes_through_events is on for S1
  When the customer changes S1 to plan "Starter" through the plan-change endpoint
  Then subscription_events holds a "plan changed" event for S1 from "Team" to "Starter"
  And the subscriptions row of S1 holds plan "Starter" at 10.00

Scenario: with the flag off, the plan change lands on the row as today
  Given subscription_changes_through_events is off for S1
  When the customer changes S1 to plan "Starter" through the plan-change endpoint
  Then the subscriptions row of S1 holds plan "Starter" at 10.00
```

- A plan change the endpoint refuses today is still refused, and no event
  is stored for it.
- The `flags` table holds `subscription_changes_through_events`, off, with
  its removal condition ("removed once A11 has landed and the flag has been
  fully on for a full billing month") and its owner.
- An alert fires when the projector's checkpoint lags the newest event.

Black-box: none.

Constraints:
- With the flag on, the event is stored, then the projector writes the row,
  then the response is sent, and nothing but the projector writes the row.
- The flag is read once per request, and its share of subscriptions is
  chosen by a stable hash of the subscription id.

Notes: the epic's "History entry" kinds name the events; the "plan changed"
event records the plan id and the plan's name at the time.

## A1b. Show a plan change in the subscription's history

Slice 1b, vertical, the walking skeleton's last layer (Epic A).

As a support agent, I need to read a subscription's plan changes in order,
so that I can settle a customer's dispute about what plan they were on.

Out of scope: changes other than plan changes (A2, A3, A4).

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan "Team" at 30.00 a month, active
  And subscription_changes_through_events is on for S1

Scenario: a plan change is kept in the subscription's history
  When the customer changes S1 to plan "Starter" through the plan-change endpoint
  Then GET /subscriptions/S1/history lists an entry with plan from "Team" to "Starter"
  And that entry has price from 30.00 to 10.00
  And that entry names "web app" as its source

Scenario: an earlier change is still listed after a later one
  Given the customer changed S1 to plan "Starter" through the plan-change endpoint
  When the customer changes S1 to plan "Team" through the plan-change endpoint
  Then GET /subscriptions/S1/history lists an entry with plan from "Team" to "Starter"
  And it lists an entry with plan from "Starter" to "Team" after it
```

- `GET /subscriptions/{id}/history` for an unknown subscription answers 404.
- A caller without a service credential gets 401.
- The support dashboard's credential is accepted.

Black-box: both scenarios, the billing HTTP API pair.

Depends on: A1a.

## A2. Keep a cancellation in the history

Vertical (Epic A).

As a support agent, I need a cancellation kept in the subscription's
history, so that I can settle a dispute about when a customer cancelled.

Acceptance:

```gherkin
Scenario: a cancellation is listed with its source
  Given subscription S1 on plan "Team" at 30.00 a month, active
  And subscription_changes_through_events is on for S1
  When the customer cancels S1 through the cancel endpoint
  Then GET /subscriptions/S1/history lists an entry with status from active to cancelled
  And that entry names "web app" as its source
```

Black-box: none.

Depends on: A1b.

## A3. Keep invoicing's and the dashboard's direct writes in the history

Vertical (Epic A).

As a support agent, I need changes that invoicing and the dashboard make
directly in the table kept in the history, so that no change is missing
when I settle a dispute.

Out of scope: checking those writes against billing's rules (t116; A9 does
that through the API).

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan "Team" at 30.00 a month, active, next charge date 2026-01-15

Scenario Outline: a direct write is listed with its writer as source
  When <writer> sets S1's <field> from <from> to <to> by SQL on the subscriptions table
  Then GET /subscriptions/S1/history lists an entry with <field> from <from> to <to>
  And that entry names "<source>" as its source

  Examples:
    | writer               | field             | from       | to         | source            |
    | invoicing            | status            | active     | past due   | invoicing         |
    | the support dashboard | next charge date | 2026-01-15 | 2026-02-15 | support dashboard |

Scenario: billing's own change through the projector is listed once
  Given subscription_changes_through_events is on for S1
  When the customer changes S1 to plan "Starter" through the plan-change endpoint
  Then GET /subscriptions/S1/history lists exactly one entry with plan from "Team" to "Starter"

Scenario: with the flag off, billing's in-place change is still kept
  Given subscription_changes_through_events is off for S1
  When the customer changes S1 to plan "Starter" through the plan-change endpoint
  Then GET /subscriptions/S1/history lists an entry with plan from "Team" to "Starter"
  And that entry names "web app" as its source
```

- A comment at the trigger names design-for-replay#state-only-from-projectors,
  the owner's reason from t98, its reviewers, and A11 as the change that
  removes it for invoicing and the dashboard.
- The nightly check compares a projection rebuilt from the events against
  the live table and alerts on any differing row.

Black-box: the outline's invoicing row and the listed-once scenario, the
direct SQL pair.

Constraints:
- The trigger stores the event in the writer's own transaction, so a write
  rolled back leaves no entry.
- The trigger recognises the projector's writes and records nothing for
  them.
- With the flag off, billing names the source of its own in-place write on
  the transaction, so the trigger can record it.

Depends on: A1b.

## A4. Charge each due subscription once, even after a lost answer

Vertical (Epic A).

As a support agent, I need every charge and its outcome kept in the
subscription's history, so that I can settle a dispute about what a
customer was charged.

Out of scope: charging from stored "charge due" events (A5).

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan "Team" at 30.00 a month, active, next charge date 2024-03-15

Scenario: a due subscription is charged once
  When the nightly charge run runs
  Then the processor received one charge of 30.00 for S1
  And GET /subscriptions/S1/history lists the charge of 30.00

Scenario: a run that lost the processor's answer charges with the same key
  Given the processor accepted S1's charge in the last run but its answer never reached billing
  When the nightly charge run runs
  Then every charge the processor received for S1 carries key "S1:2024-03-15:1"
  And GET /subscriptions/S1/history lists one accepted charge of 30.00

Scenario: a declined charge sets the subscription past due
  Given the processor declines S1's card
  When the nightly charge run runs
  Then GET /subscriptions/S1/history lists a declined charge of 30.00
  And S1's status is past due

Scenario: a past-due subscription is retried with the next attempt's key
  Given S1's charge for 2024-03-15 was declined in the last run
  When the nightly charge run runs
  Then the processor received a charge of 30.00 for S1 with key "S1:2024-03-15:2"
```

- A consumer contract test covers the charge call with its idempotency key
  and the processor's accepted, declined and 5xx answers.
- A signal counts accepted charges against due subscriptions per run.

Black-box: the first two scenarios, the nightly charge run pair.

Constraints:
- Timeouts, connection errors and 5xx answers are transient: no outcome is
  stored and the next run sends the same key; a decline is final for that
  night.
- No charge is sent without its key, and the outcome is stored before the
  next charge date or status changes.

Depends on: A1b.

Notes: moving the next charge date forward after an accepted charge stays
as the existing job does it.

## A5. Charge only from a stored "charge due", behind a flag

Vertical (Epic A).

As a support agent, I need each charge's due decision kept before the card
is charged, so that I can settle a dispute about why a charge was made.

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan "Team" at 30.00 a month, active, next charge date 2024-03-15

Scenario: the due decision is listed before the charge
  Given charges_from_events is on for S1
  When the nightly charge run runs
  Then GET /subscriptions/S1/history lists a "charge due" entry for 2024-03-15
  And it lists the accepted charge of 30.00 after it

Scenario: a stored due decision not yet charged is charged once, not decided again
  Given charges_from_events is on for S1
  And the last run stored a "charge due" for S1 and 2024-03-15 and stopped before charging
  When the nightly charge run runs
  Then the processor received one charge of 30.00 for S1
  And GET /subscriptions/S1/history lists one "charge due" entry for 2024-03-15

Scenario: turning the flag off after a lost answer does not charge twice
  Given charges_from_events was on for S1 in the last run
  And the processor accepted S1's charge in that run but its answer never reached billing
  And charges_from_events is now off for S1
  When the nightly charge run runs
  Then every charge the processor received for S1 carries key "S1:2024-03-15:1"
```

- The `flags` table holds `charges_from_events`, off, with its removal
  condition ("removed once fully on for a full billing month") and its owner.
- An alert fires when a "charge due" has no stored outcome after the run.

Black-box: none.

Constraints:
- The constraint `subscription_events_charge_due_once` refuses a second
  "charge due" for the same subscription, due date and attempt.
- Rebuilding a projection sends no charge.

Depends on: A4.

## A6. Show the plan a customer was on across a rename

Vertical (Epic A).

As a support agent, I need history to show the plan name a customer was on
at the time, so that I can settle a dispute after plans are renamed.

Out of scope: changing any price (owner, t7).

Acceptance:

```gherkin
Background:
  Given plan P1 named "Basic" at 10.00 a month
  And subscription S1 on plan "Team" at 30.00 a month, active
  And subscription_changes_through_events is on for S1

Scenario: a plan change made before the rename reads with both names
  Given the customer changed S1 to plan "Basic" through the plan-change endpoint
  When a billing engineer renames P1 to "Starter" through POST /plans/P1/rename
  Then GET /subscriptions/S1/history lists an entry with plan from "Team" to "Basic (now Starter)"
  And it lists no entry for the rename
  And the subscriptions row of S1 holds plan "Starter" at 10.00

Scenario: renaming an unknown plan is refused
  When a billing engineer renames plan P9 to "Starter" through POST /plans/P9/rename
  Then the response is 404
  And plan_events holds no "plan renamed" event
```

Black-box: both scenarios, the plan rename pair.

Depends on: A1b.

Notes: the rename itself is Basic to Starter and Pro to Team (owner, t108).

## A7. Bring the 400,000 existing subscriptions into the history

Vertical (Epic A). One-off; see the epic's "The one-off migration".

As a support agent, I need every existing subscription to have a history
that starts from its state at go-live, so that I can settle disputes about
customers who subscribed before this change.

Out of scope: any history from before go-live; none was kept.

Acceptance:
- Each existing subscription's history starts with one `brought over` entry,
  source `migration`, holding its plan, price, status and next charge date.
- Running the script again adds no entry.
- The comparison of a projection rebuilt from the events against the old
  rows reports zero differing rows, first on a copy of production and then
  on production, and its output is kept with the change.

Black-box: none.

Constraints:
- The script runs only after A3's trigger is installed, and a row written
  while it runs gets its `brought over` entry before that write's entry.
- The script writes in batches, each in one transaction, so a stop part way
  leaves whole batches.

Depends on: A3.

## A8. Erase a customer while their billed amounts stay

Vertical (Epic A).

As a support agent, I need an erased customer's history kept without their
personal data, so that I can still settle disputes on the subscription
while the law is followed.

Acceptance:

```gherkin
Background:
  Given customer C1 with name "Ada Lund", email "ada@example.com" and card reference "card_123"
  And subscription S1 of C1 on plan "Team" at 30.00 a month, active

Scenario: an erasure deletes the customer's personal data
  When the privacy tool sends erasure request R1 for C1 to POST /erasures
  Then the response is 2xx
  And the customers table holds no name, email or card reference for C1
  And GET /subscriptions/S1/history lists a "customer erased" entry with source "privacy"

Scenario: an erased customer's billed amount stays in the month
  Given S1 had a charge of 30.00 accepted by the processor on 2025-10-15
  And the privacy tool sent erasure request R1 for C1
  When finance asks GET /revenue/billed?month=2025-10
  Then the CSV has a row for S1 with billed amount 30.00

Scenario: a request for a customer billing does not know is answered and recorded
  When the privacy tool sends erasure request R2 for customer C9 to POST /erasures
  Then the response is 2xx
  And a "nothing to erase" record for R2 is stored

Scenario: a repeated request is answered as the first
  Given the privacy tool sent erasure request R1 for C1
  When the privacy tool sends erasure request R1 for C1 again
  Then the response is 2xx
  And one tombstone for R1 is stored
```

Black-box: the first and third scenarios, the erasure pair; the second, the
revenue endpoint's unhappy scenario.

Constraints:
- The tombstone is stored before the three fields are deleted and before
  the 2xx; a stop after the store is redone from the tombstone.
- No subscription event holds the name, email or card reference.

Depends on: A4, B1.

## A9. Let invoicing and the dashboard change status and next charge date through billing's checks

Vertical (Epic A).

As a support agent, I need invoicing's and the dashboard's changes checked
by billing and kept with their source, so that the history I settle
disputes from holds only changes billing accepts.

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan "Team" at 30.00 a month, active

Scenario: invoicing sets a status through billing's API
  When invoicing sets S1's status to past due through PUT /subscriptions/S1/status
  Then GET /subscriptions/S1/history lists an entry with status from active to past due
  And that entry names "invoicing" as its source

Scenario: an unknown status is refused
  When invoicing sets S1's status to "frozen" through PUT /subscriptions/S1/status
  Then the response is 422 with reason "unknown status"
  And GET /subscriptions/S1/history lists no status change
```

- `PUT /subscriptions/{id}/next-charge-date` applies the same checks billing
  applies to the next charge date today, and records the caller as source.
- A caller without a service credential gets 401.

Black-box: none.

Depends on: A3.

Notes: the checks are those billing's own API already applies to status and
next charge date (owner, t99); endpoint paths are the session's pick (t143).

## A10. Serve invoicing's and the dashboard's reads through billing's API

Vertical (Epic A).

As a support agent, I need the dashboard and invoicing to read
subscriptions through billing, so that billing can keep the history
without breaking what they read.

Acceptance:
- `GET /subscriptions/{id}` answers id, plan (current name), price, status
  and next charge date.
- `GET /subscriptions?nextChargeFrom=YYYY-MM-DD&nextChargeTo=YYYY-MM-DD`
  answers the same rows invoicing's own query answers for that range.
- The provider contract tests built from both teams' queries pass.

Black-box: none.

Depends on: A1b.

Notes: endpoint paths are the session's pick (t144).

## A11. Close direct access to the table once both teams have moved

Vertical (Epic A).

As a support agent, I need every change to come through billing, so that
no change can reach a subscription without billing's checks.

Acceptance:

```gherkin
Scenario: a direct write by invoicing is refused
  Given subscription S1 on plan "Team" at 30.00 a month, active
  When invoicing sets S1's status to past due by SQL on the subscriptions table
  Then the write is refused for lack of permission
  And GET /subscriptions/S1/history lists no status change
```

- The support dashboard's database user can neither read nor write the
  `subscriptions` table.

Black-box: none.

Depends on: A9, A10.

Notes: lands only after both teams confirm their code uses billing's API.

## A12. Remove the flag `subscription_changes_through_events`

Structural (Epic A): removes the flag and billing's in-place write path,
which no story needs once A11 has landed and the flag is fully on.

Acceptance:
- The flag and its off path are gone from code and tests; every other test
  passes unchanged.
- The `flags` row is marked retired with when, why and owner.

Depends on: A11.

## A13. Remove the flag `charges_from_events`

Structural (Epic A): removes the flag and the existing charge job's path,
which no story needs once the flag is fully on.

Acceptance:
- The flag and its off path are gone from code and tests; every other test
  passes unchanged.
- The `flags` row is marked retired with when, why and owner.

Depends on: A5.

## B1. Rebuild a past month's billed amounts per subscription

Slice 1, vertical (Epic B).

As a finance controller, I need a past month's billed amount for each
subscription, so that I can reconcile it against what was booked.

Acceptance:

```gherkin
Scenario: a past month's billed revenue is rebuilt per subscription
  Given subscription S1 had a charge of 30.00 accepted by the processor on 2025-10-15
  When finance asks GET /revenue/billed?month=2025-10
  Then the CSV has a row for S1 with billed amount 30.00

Scenario: a declined charge is not billed
  Given subscription S1 had a charge of 30.00 declined on 2025-10-15
  And S1 had a charge of 30.00 accepted by the processor on 2025-10-16
  When finance asks GET /revenue/billed?month=2025-10
  Then the CSV has a row for S1 with billed amount 30.00

Scenario: a subscription with no accepted charge in the month has no row
  Given subscription S1 had a charge of 30.00 declined on 2025-10-15
  When finance asks GET /revenue/billed?month=2025-10
  Then the CSV has no row for S1

Scenario Outline: a charge falls in the month it was accepted in Stockholm
  Given subscription S1 had a charge of 30.00 accepted at <accepted at>
  When finance asks GET /revenue/billed?month=<month>
  Then the CSV has a row for S1 with billed amount 30.00

  Examples:
    | accepted at          | month   |
    | 2025-10-31T22:30:00Z | 2025-10 |
    | 2025-10-31T23:30:00Z | 2025-11 |
    | 2025-09-30T21:30:00Z | 2025-09 |
    | 2025-09-30T22:30:00Z | 2025-10 |

Scenario: a month before the first month that can be rebuilt is refused
  Given revenue.first-month is 2026-02
  When finance asks GET /revenue/billed?month=2026-01
  Then the response is 422 with reason "the first month that can be rebuilt is 2026-02"

Scenario Outline: a month is refused until it has ended in Stockholm
  Given it is <now>
  When finance asks GET /revenue/billed?month=2026-11
  Then the response is <answer>

  Examples:
    | now                  | answer                                                         |
    | 2026-11-30T22:59:59Z | 422 with reason "2026-11 has not ended in Stockholm time"      |
    | 2026-11-30T23:00:00Z | 200                                                            |
```

- A malformed month answers 400.
- A caller without a service credential gets 401.

Black-box: the first scenario, the revenue endpoint's happy path.

Depends on: A4.

Notes: a subscription with no accepted charge in the month has no row
(owner, t149).

---

# Dependency summary

- A1a, then A1b.
- After A1b, one after another, because each touches the write path or
  the projector: A2, A3, A4, A5, A6, A7, A9, A10, then A11, A12.
- A13 follows A5.
- B1 follows A4. It only reads, so it can run alongside A5 to A7.
- A8 follows A4 and B1.
