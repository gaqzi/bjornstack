# Subscription history: design and stories

Each design choice below says what was decided and who decided it: a
strategy step (`<strategy>#<id>`), the owner's answer (by thread
number, tN), the owner's first prompt (quoted), or "the session's
pick" for a builder's choice the owner may correct.

---

# Epic: Keep every change to a subscription

As a support agent, I need every change to a subscription kept, so that
I can tell a customer what happened to their subscription.
*(t1, owner)*

Second feature, in this same file: as a finance analyst, I need the
revenue for any past month rebuilt, so that I can compare it with what
was booked for that month. *(t1, t22, owner)*

What is true after this ships that is not true today *(t5, owner)*:
every change to a subscription is kept, so support can say exactly what
happened to it and when, where today only its current state exists.

History starts at the migration. Each of the 400,000 existing
subscriptions starts from its current state, and nothing before that is
rebuilt. *(t2, owner)*

## Out of scope *(t3, owner)*

- Changing how prices are calculated, including proration and discounts.
- Deciding the new plan names or the mapping from old names to new.
- A view of the history for customers themselves.
- Finance reports beyond rebuilding one month's revenue.
- Undoing a change from the history: support reads the entries to
  explain them, and nothing more. *(t21, owner)*

- Charging again after a late failure or a chargeback: never done
  automatically. The subscription stays past due until support resolves
  it with the customer. *(t113, owner)*

---

## Verification

**Entry points**
- Support reads history through `GET /subscriptions/{id}/history` on
  billing, which the support dashboard calls. *(t17, owner)*
- Customers change subscriptions through billing's HTTP endpoints for
  change plan, cancel and reactivate. *(t18, owner)*
- New subscriptions are created through `POST /subscriptions`, which
  the signup flow calls. *(t64, owner)*
- The nightly charge run starts from a Kubernetes CronJob. *(t71, owner)*
- Invoicing and the dashboard write directly to the `subscriptions`
  table as their own database users. *(t65, owner)*
- The processor sends webhooks for late failures, chargebacks and
  refunds. *(t71, t96, owner)*

**Observed state:** the response of the history endpoint, the
`subscriptions` row that invoicing and the dashboard read, and the
requests the processor stub received.

**Real and stubbed**
- Black-box tests run the service with its own Postgres for real.
  *(t7, testing__black-box-integration#real-inside-stub-outside)*
- The card processor is stubbed. *(t8,
  testing__black-box-integration#real-inside-stub-outside)*
- The stub records every request with its idempotency key, and returns
  scripted results per call: success, decline, timeout or 5xx.

**Contract tests**
- Consumer contract tests for the processor cover only the charge
  calls and responses billing uses. *(t9, testing__contract#identify-what-you-use)*
- The same applies to the webhook fields billing uses. *(t90,
  testing__contract#tests-against-stub)*
- The history endpoint runs the dashboard team's consumer contracts.
  *(t63, testing__contract#run-contracts-against-implementation)*
- The new write endpoints run the contracts of invoicing and the
  dashboard. *(t89, testing__contract#run-contracts-against-implementation)*

There is no compliance suite. *(t10, guidance/index.md,
compliance-test-suites: skip, one implementation and no stateful double)*

**Languages and harness**
- The end-to-end tests are written in Kotlin. *(t6, "It is written in
  Kotlin with Spring and Postgres")*
- Unit tests are Kotlin with JUnit 5. *(t11, the session's pick)*
- Black-box tests use Spring Boot's test support with Postgres in
  Testcontainers. *(t12, the session's pick)*

**Time**
- Every decision that depends on a date is unit-tested with "now"
  passed in as data. *(t13, time-in-tests#how-tests-get-times)*
- Black-box tests use dates years away from any boundary and read the
  real clock. *(t14, time-in-tests#fixed-times-far-from-boundaries)*
- Due dates in the past use the 2020s, and dates not yet due use the
  2040s.

**How each fixture is provided**
- A direct write by invoicing or the dashboard is made by the test
  connecting as that service's database user and running an `UPDATE`.
- A stop part way through a run is set up by the test inserting the
  stored event as the billing database user before starting the run.
- A webhook is posted to billing's webhook endpoint as the processor
  posts it.
- Each test scopes its data by its own customer and subscription ids.
  *(testing__black-box-integration#scope-data-per-test)*

**What is proven where**
- Every rule that decides on data is proven in unit tests, not
  through the entry point. *(t16, testing#push-tests-down,
  testing#layer-by-what-you-verify)*
- That includes:
  - which events a request produces
  - applying an event to state
  - the kind of a direct write
  - whether a charge is due
  - the attempt key
  - the Stockholm month of a time

**What the actor does next with each output**
- Support agent, with each history entry: reads it to explain to the
  customer what happened. *(t21, owner)*
- Finance analyst, with a rebuilt month's revenue: compares it with
  what was booked for that month. *(t22, owner)*

**The feature's pair** *(t15, testing__black-box-integration#one-happy-one-unhappy,
testing#budget-each-layer)*

The unhappy path was picked by the owner from the top two failures:
a change lost, or personal data exposed. *(t20, owner)*

```gherkin
Scenario: support sees a plan change in a subscription's history
  Given subscription S created on plan "Basic" at 10.00 a month, active, next charge on 2040-01-15
  When the customer changes S to plan "Pro" through the change-plan endpoint
  Then GET /subscriptions/S/history returns 2 entries, oldest first
  And the first entry is created with plan "Basic", price 10.00, status active, next charge date 2040-01-15
  And the second entry is plan_changed from "Basic" at 10.00 to "Pro" at 20.00, by billing

Scenario: a price invoicing writes directly is not lost from the history
  Given subscription S created on plan "Basic" at 10.00 a month, status active
  When invoicing sets S's status to past_due directly in the subscriptions table
  Then GET /subscriptions/S/history returns 2 entries, oldest first
  And the second entry is status_changed from active to past_due, by invoicing
```

(The owner's t20 wording was a price; invoicing writes only `status`
(t65), so the scenario uses the write invoicing actually makes.)

---

## Architecture

### Shared contracts

These are decided once here, so parallel stories don't collide.

**History response.** `GET /subscriptions/{id}/history` returns 200
with a JSON array, oldest first. Each entry has:
- `kind`
- `at`: a UTC instant written with `Z`
- `by`: one of `billing`, `invoicing`, `support_dashboard`
- the fields its kind carries, below

An unknown id returns 404. *(t17, t19, t41, t42)*

**Entry kinds and their fields**

| kind | fields |
|------|--------|
| `created`, `brought_over` | `plan`, `price`, `status`, `next_charge_date` |
| `plan_changed` | `plan` {from, to}, `price` {from, to} |
| `cancelled`, `reactivated`, `status_changed` | `status` {from, to} |
| `next_charge_date_changed` | `next_charge_date` {from, to} |
| `charge_succeeded` | `amount`, `charge_date`, `attempt`, `charge_reference`, `next_charge_date` {from, to} |
| `charge_failed_late` | `amount`, `charge_reference`, `status` {from, to} |
| `chargeback` | `amount`, `charge_reference`, `status` {from, to} |
| `refund` | `amount`, `charge_reference` |
| `charge_declined` | `amount`, `charge_date`, `attempt`, `status` {from, to} |
| `charge_outcome_unknown` | `amount`, `charge_date`, `attempt` |
| `changed` | each changed column {from, to}, for a direct write that fits no kind above |

Each entry keeps the plan name it had at its time.
*(t19, t67, owner)*

**Kind of a direct write.** The trigger names each direct write by the
columns it changed:
- `plan` with or without `price`: `plan_changed`
- `status` to cancelled: `cancelled`
- `status` otherwise: `status_changed`
- `next_charge_date`: `next_charge_date_changed`
- anything else: `changed`

`by` comes from the writer's database user. *(t65, t66; mapping is the
session's pick: one rule for every writer)*

**Attempt key.** `<subscription id>:<charge date>:<attempt number>`,
such as `"8f2c…:2021-03-15:1"`. *(t83; format is the session's pick:
readable in processor logs)*

**Revenue CSV.** `GET /revenue/{yyyy-mm}` returns 200 with
`text/csv`.

- Header: `time_utc,stockholm_date,subscription_id,kind,amount,plan,charge_reference`.
- Lines, oldest first:
  - `kind` is `charge`, `refund`, `chargeback` or `late_failure`.
  - `amount` is negative for every kind but `charge`.
  - `plan` is the name the plan had at the charge.
- The last line: `total,,,,<sum of amounts>,,`.
- A month with nothing in it returns the header and `total,,,,0.00,,`.
- A malformed month returns 400.

*(t74, t112; columns are the session's pick, owner deferred: a line
traces to processor records)*

**Names**

| Thing | Name |
|-------|------|
| Event table | `subscription_events` |
| Projector checkpoint table | `projector_checkpoints` |
| Flag table | `feature_flags` |
| Trigger on `subscriptions` | `record_direct_write` |
| Database user the projector writes as | `billing_projector` |

*(the session's pick: one name each, fixed before parallel work)*

**Schema migrations.** Migration files follow the repository's existing
numbering. Story 1 creates the event and checkpoint tables, and story
2 creates the trigger.

### Capabilities and packages

| Thread | Decision | Decided by |
|---|---|---|
| t24 | Subscriptions and their history are one capability, `subscriptions` | "Every change to a subscription is kept" |
| t25 | Charging through the processor is `charges` | "Charges go to a card processor" |
| t26 | Rebuilding monthly revenue is `revenue` | "Finance can rebuild the revenue for any past month" |
| t81 | Plans are `plans` | "Plans are being renamed" |
| t80 | Personal data and its erasure are `customers` | the session's pick, owner deferred (t70): it names what the table holds |
| t27 | `revenue` gets events through a coordinator and imports no sibling package | domain-first-packaging#no-sibling-domain-imports |
| t28 | The migration script lives in `subscriptions` | the session's pick: it writes only subscription events |
| t59 | Each package exports only what another package or the HTTP layer calls | intentionally-public#default-unexported |
| t60 | The subscription event type is `subscriptions.Change` | domain-first-packaging#exports-extend-package-name |

### Logic apart from wiring

| Thread | Decision | Decided by |
|---|---|---|
| t29 | Deciding a request's events, and applying an event to state, are pure functions | compute-or-coordinate#logic-apart-from-collaborators |
| t30 | Whether a subscription is due is a pure function given "now" | time-in-tests#clock-in-coordination-only |
| t31 | Each coordinator receives its clock, event store and processor client set up | testing__unit#collaborators-received-set-up |

### Data ownership and replay

| Thread | Decision | Decided by |
|---|---|---|
| t32 | The billing service is the single owner of subscription data | boundary-communication#single-owner |
| t33 | Every change is stored as an event, and the events are the source of truth | design-for-replay#state-as-only-record |
| t34 | One append-only event table that `subscriptions` owns; `charges` appends through its contract | boundary-communication#explicit-contract |
| t35 | The `subscriptions` table keeps its columns and their meaning, so invoicing and the dashboard keep reading it | grow-dont-break#add-new-alongside-old |
| t36 | Billing's own changes reach `subscriptions` only through a projector that applies events in order and records a checkpoint | design-for-replay#state-only-from-projectors |
| t37 | Order for a change request, step 1: store the event | design-for-replay#act-only-after-stored |
| t38 | Step 2: the projector writes it to `subscriptions` | design-for-replay#state-only-from-projectors |
| t39 | Step 3: the HTTP response is sent once the checkpoint has passed the event | tenets/design-for-replay.md, Terms |
| t40 | The event store is built for subscriptions alone, with no general event framework | earned-abstraction#keep-duplication-under-three |
| t66 | A database trigger records each direct write to `subscriptions` as an event in the same transaction, naming the writer by its database user | owner |
| t82 | The projector writes as its own database user; the trigger records every write by any other user | t76, owner |
| t88 | Billing adds a write endpoint for each kind of direct write in t65 | t66, owner |
| t107 | Each t88 endpoint names its caller in `by` from that caller's service token | t100, owner |
| t66 | Once a service has switched to the endpoints, its write access to `subscriptions` is revoked | owner |
| t98 | The trigger refuses a plan name that is not in `plans` | owner |
| t99 | The dashboard's plan endpoint takes no price: the price comes from `plans` | owner |

t39: the rule has no id there.

The customer-facing endpoints (create, change plan, cancel, reactivate)
record `by` as `billing`. *(t23, owner)*

**Agreed exception: direct writes bypass the projector.**
- Breaks: design-for-replay#state-only-from-projectors. While the
  trigger bridges them, rows written by invoicing, by the dashboard, and
  by billing's old path with a flag off are written by the writer, not
  by the projector.
- Owner's reason (t66): "Both teams have told me they will move to
  endpoints if given a few weeks, so the trigger only has to bridge
  those weeks. Until then, their direct writes are allowed to bypass
  the projector, so the history stays complete and nothing breaks for
  them."
- The old-path case is the stop the owner asked for (t76).
- Each event still holds the written values, so a rebuild gives the
  same state.
- The nightly comparison (t56) catches any drift.

### Charges and the processor

| Thread | Decision | Decided by |
|---|---|---|
| t72 | "No customer charged twice" is a promise the system keeps; the case left to hand is a retry after the processor's 24-hour key window | owner, under practicality-beats-purity, "Robust in proportion to what a failure costs" |
| t83 | Each attempt's key is built from the subscription, the charge date and the attempt number | t71: a decline "retries the next night" |
| t84 | A new attempt for a charge date starts only after the previous attempt's failure is stored | t72 |
| t85 | A timeout or 5xx is retried with the same key within the same run | t72 |
| t86 | An attempt whose outcome is still unknown when the run ends is reported and left to be put right by hand | t72 |
| t72 | The old path sends the same keys, so turning `charges_from_events` off or on cannot charge twice | owner |
| t97 | The old path stores a charge-outcome event after each processor call, so revenue is complete from the migration | owner |
| — | Within a run, a timeout or 5xx is tried at most 3 times in all, with backoff | the session's pick: inside the 24-hour key window |
| t48 | Moving the charge run onto events is behind its own flag | flag-your-changes#decide-what-needs-flag |
| t49 | That flag is the rollout flag `charges_from_events` | flag-your-changes#name-and-classify-flag |

Today's behaviour, kept unless a line above changes it *(t71, owner)*:
on a decline, the run sets `past_due` and retries the next night.

What counts as transient and what as permanent:
- A timeout or 5xx is transient: retried within the run under the
  same key (t85).
- A decline is permanent for that attempt: stored, and the next
  night's attempt uses a new key (t83, t84).
- A transient failure still failing at the end of the run is an
  unknown outcome (t86).

### Processor webhooks

| Thread | Decision | Decided by |
|---|---|---|
| t93, t102 | A webhook is answered 2xx only after its event is stored; the processor resends on any non-2xx reply for up to 3 days | owner (acknowledgement); design-for-replay#act-only-after-stored |
| t103 | A webhook whose processor event id is already stored is answered 2xx, and nothing new is stored | design-for-replay#outside-effect-once-per-event |
| t94 | Billing keeps its own copy of what it needs: the processor's event id, type, amount, charge reference and UTC time, and nothing personal | owner: the processor keeps events for about 30 days only |
| t95 | Losses accepted (below) | owner |
| t96 | Refunds are made in the processor's console and reach billing only as a refund webhook | owner |
| t91 | Late failures and chargebacks show as history entries | t67, owner |
| t109 | A late failure sets the subscription to past due and comes off revenue in the Stockholm month it arrives | owner |
| t110 | A chargeback sets the subscription to past due | owner |
| t111 | A refund shows in the history with its amount and the charge it refunds | owner |
| — | A webhook line falls in the month of the processor's UTC time; a charge line falls in the month its outcome was stored | the session's pick: when each happened |

### Revenue

| Thread | Decision | Decided by |
|---|---|---|
| t74 | A month's revenue is amounts charged successfully, minus refunds, chargebacks and late failures, each in the Stockholm month it happens | owner |
| t112 | Finance gets a CSV for a Stockholm month, one line per charge and a total line | owner |
| t114 | It is served at `GET /revenue/{yyyy-mm}` | the session's pick, owner deferred: one month, one URL |
| t115 | Callers are authenticated with finance's own service token, the same scheme as t100 | the session's pick, owner deferred: reuses the existing auth |
| — | Revenue is read from stored events, never from the `subscriptions` table | design-for-replay, Terms (events are the truth) |

Revenue pair, for the second feature's boundary *(testing__black-box-integration#one-happy-one-unhappy)*:
- Happy: a month's CSV lists its charges and their total.
- Unhappy: a charge just after a Stockholm midnight is counted in the
  wrong month. This is the top failure: a wrong result in the books.

Losses accepted *(t95, owner's words)*:
- (a) A webhook the processor never delivers, or that is deleted at the
  processor before billing stores it: "Accepted. Finance checks
  monthly totals against the processor's settlement report, so any gap
  is caught there."
- (b) The processor drops events after about 30 days: "our own copy
  covers that."
- (c) Re-fetching events on a rebuild: does not apply, since billing
  keeps its own copy.

### Personal data and erasure

| Thread | Decision | Decided by |
|---|---|---|
| t69 | Name, email and card reference live in billing's `customers` table; erasure removes all three; amounts and dates stay under the customer id, which leads to no person after erasure | owner (legal accepted) |
| t87 | No event holds a name, email or card reference, including events built from processor responses and webhooks | t69, owner |
| t101 | The dashboard calls `POST /customers/{id}/erasure` when the privacy team handles a request | owner |
| t101 | A live subscription is cancelled first, then the customer is erased | owner |
| t101 | Billing asks the processor to delete the customer's stored card | owner |
| — | Erasure stores a "customer erased" event with no content first; clearing the `customers` row and deleting the card at the processor react to it | design-for-replay#act-only-after-stored |
| — | The card deletion is retried until recorded as done, and reported when it keeps failing | design-for-replay#outside-effect-once-per-event |

### Plan rename

| Thread | Decision | Decided by |
|---|---|---|
| t68 | Basic becomes Starter and Pro becomes Team, prices unchanged, run by the billing team | owner |
| t77 | The rename is stored as one "plan renamed" event per plan | the session's pick, owner deferred: one fact per plan, entries keep their old names |
| t78 | The projector applies it to `plans` and to the `plan` column of every subscription on that plan | design-for-replay#state-only-from-projectors |
| t67 | A rename adds no history entry | owner |
| t79 | The billing team runs the rename as a one-off command in a Kubernetes Job | the session's pick: reuses the existing Kubernetes setup |
| t98 | The dashboard team is told weeks before the rename, so it can switch to the new names | owner |

### Migration of the 400,000 subscriptions

What the script may skip, and why *(t75, owner, under
practicality-beats-purity#undocumented-deviation)*:
- **Skipped:** black-box and unit tests, a flag, and the review sizes.
- **Following the rules would cost:** days of test and flag work on
  code that runs once.
- **Skipping gains:** the script is written in hours.
- **Kept:**
  - exactly one `brought_over` event per subscription, holding the
    row's current state
  - a rerun skips subscriptions that already have one
  - it runs after the trigger from story 2 is in place
- **Checked instead by:** a count of 400,000 `brought_over` events, and
  the nightly comparison (t56) reporting zero differences against the
  old rows.

### Clock and zone

| Thread | Decision | Decided by |
|---|---|---|
| t41 | Every instant is UTC from where it enters, and history times are those instants | utc-computation#convert-to-utc-on-entry |
| t42 | The history endpoint writes times as UTC with the offset | utc-computation#local-time-only-for-people |
| t43 | Revenue months are computed in Europe/Stockholm, passed in as an input | t22, owner: "Months close in Stockholm time" |
| t44 | Next charge dates stay calendar dates with no time of day | utc-computation, MISAPPLICATIONS |
| t73 | No offset is kept: the processor returns UTC timestamps ending in "Z" | owner |

t44: the rule has no id there.

### Flags, shipping, rollback

| Thread | Decision | Decided by |
|---|---|---|
| t45 | The history endpoint ships with no flag | flag-your-changes#decide-what-needs-flag |
| t46 | Moving billing's own changes onto events is behind its own flag | flag-your-changes#decide-what-needs-flag |
| t47 | That flag is the rollout flag `subscription_changes_from_events` | flag-your-changes#name-and-classify-flag |
| t50 | Each flag is turned on for a list of internal test subscriptions, then a share of subscriptions, then all | flag-your-changes#activate-progressively |
| t51 | Each flag and its old path are removed in their own change once fully on | flag-your-changes#remove-rollout-flags |
| t52 | Flag values are read from `feature_flags` once per request and once per charge | the session's pick: flips need no redeploy |
| — | For `POST /subscriptions`, the flag's list of test subscriptions is matched on the customer id | the session's pick: no subscription id exists yet |
| t53 | Each story ships and rolls back on its own | many-more-much-smaller-steps#shared-rollback-fate |
| t54 | No story mixes structural and behavioural change | many-more-much-smaller-steps#mixed-structural-behavioral |
| t76 | Turning a flag off sends billing back to updating rows in place; the trigger keeps recording those writes; stored events stay; charges keep their keys | owner |

Each flag's removal condition sits in the code beside the flag.
*(flag-your-changes#name-and-classify-flag)*

### Failure signals

| Thread | Decision | Decided by |
|---|---|---|
| t55 | Alert when the projector's checkpoint stays behind the newest event | dont-fly-blind#no-failure-signals |
| t56 | A nightly check compares each `subscriptions` row with its state rebuilt from events and alerts on any difference | dont-fly-blind#no-failure-signals |
| t57 | Alert on any subscription with more than one successful charge for one charge date | dont-fly-blind#no-failure-signals |
| t58 | Alert on any subscription still due and uncharged after the nightly run | dont-fly-blind#no-failure-signals |

### Where the reasoning lives

This file's design section holds the feature's reasoning. *(t61,
say-it-once#feature-reasoning-in-design-doc)*

### Slices

- There is no slice 0: the new tables live in the existing Postgres,
  and the scheduler and deploy path already run. *(t62,
  thin-vertical-slice#needs-slice-zero)*
- The work is cut by part, each part a vertical slice with the most
  wanted first. *(t92, t104, thin-vertical-slice#one-slice-not-split,
  case 1)*
- No slice was cut because it was too large to review.
- Every slice below is vertical. Story 1 is slice 1, the walking
  skeleton.

Since t92 the charge part has been split, and the rest reordered:
- The charge part became "a retry cannot charge twice" (7), "each
  outcome is kept" (8) and "a stopped run resumes" (9). These are three
  rules, each shippable alone.
- Direct-write capture moved to story 2, because the stop (t76) relies
  on it.
- Revenue moved ahead of the webhook stories, because those stories
  are checked through it.

---

# Stories

## 1. A new subscription's history starts with its creation

Slice 1, the walking skeleton.

As a support agent, I need a new subscription's creation kept, so that
I can tell a customer what they signed up for.

Out of scope: the other kinds of change, which later stories add.

Acceptance:

```gherkin
Scenario: a new subscription's history holds its creation
  Given plan "Basic" at 10.00 a month in the plans table
  And subscription_changes_from_events on for customer C
  When the signup flow creates a subscription for C on plan "Basic" through POST /subscriptions
  Then GET /subscriptions/{the new id}/history returns 1 entry
  And the entry is created with plan "Basic", price 10.00, status active, by billing
  And the subscriptions row for the new id holds plan "Basic", price 10.00, status active
```

- `GET /subscriptions/{id}/history` for an unknown id returns 404.

Black-box: the new subscription's history.

Constraints:
- The event is stored, then the projector writes the row, then the
  response is sent once the checkpoint has passed the event.
- The projector applies events one at a time, in the order they were
  stored, as the `billing_projector` database user.

Notes:
- Creates `subscription_events`, `projector_checkpoints` and
  `feature_flags`.
- The flag's removal condition sits in the code beside it.

## 2. Keep changes other services write directly to a subscription

As a support agent, I need changes written directly to the
subscriptions table kept, so that I can tell a customer what invoicing
or support did to their subscription.

Out of scope: moving invoicing and the dashboard onto endpoints
(stories 14 and 15).

Acceptance:

```gherkin
Background:
  Given subscription S created on plan "Basic" at 10.00 a month, status active, next charge on 2040-01-15

Scenario Outline: a direct write is kept with its writer
  When <writer> sets <column> of S to <value> directly in the subscriptions table
  Then S's history ends with a <kind> entry
  And that entry has <column> from <from> to <value>, by <by>

  Examples:
    | writer               | column           | value      | from       | kind                     | by                |
    | invoicing            | status           | past_due   | active     | status_changed           | invoicing         |
    | the support dashboard | status          | cancelled  | active     | cancelled                | support_dashboard |
    | the support dashboard | next_charge_date | 2040-03-15 | 2040-01-15 | next_charge_date_changed | support_dashboard |

Scenario: a manual plan change by the dashboard is kept
  Given plan "Pro" at 20.00 a month in the plans table
  When the support dashboard sets S's plan to "Pro" and price to 20.00 directly in the subscriptions table
  Then S's history ends with a plan_changed entry from "Basic" at 10.00 to "Pro" at 20.00, by support_dashboard

Scenario: a direct write of a plan that does not exist is refused
  When the support dashboard sets S's plan to "Gold" directly in the subscriptions table
  Then the write fails with an error naming "Gold"
  And S's row still holds plan "Basic"
  And S's history has 1 entry

Scenario: with the flag off, billing's own change is still kept
  Given subscription_changes_from_events off for S
  When the customer changes S to plan "Pro" through the change-plan endpoint
  Then S's history ends with a plan_changed entry from "Basic" at 10.00 to "Pro" at 20.00, by billing
```

Black-box: the first Examples row (the epic's unhappy path) and the
flag-off scenario.

Constraints:
- The trigger records the event in the same transaction as the write,
  and records nothing for writes by `billing_projector`.
- The nightly comparison (t56) and its alert are in place before this
  ships.

Depends on: 1.

## 3. Keep a customer's plan change

As a support agent, I need a customer's plan change kept, so that I can
tell them when they moved plan and from what.

Acceptance:

```gherkin
Scenario: support sees a plan change in a subscription's history
  Given subscription S created on plan "Basic" at 10.00 a month, active, next charge on 2040-01-15
  And plan "Pro" at 20.00 a month in the plans table
  And subscription_changes_from_events on for S
  When the customer changes S to plan "Pro" through the change-plan endpoint
  Then GET /subscriptions/S/history returns 2 entries, oldest first
  And the first entry is created with plan "Basic", price 10.00, status active, next charge date 2040-01-15
  And the second entry is plan_changed from "Basic" at 10.00 to "Pro" at 20.00, by billing
  And S's subscriptions row holds plan "Pro", price 20.00
```

Black-box: this scenario (the epic's happy path).

Depends on: 1.

## 4. Keep a customer's cancellation

As a support agent, I need a cancellation kept, so that I can tell a
customer when their subscription ended.

Acceptance:

```gherkin
Scenario: a cancellation is kept
  Given subscription S created on plan "Basic" at 10.00 a month, status active
  And subscription_changes_from_events on for S
  When the customer cancels S through the cancel endpoint
  Then S's history ends with a cancelled entry from active to cancelled, by billing
  And S's subscriptions row holds status cancelled
```

Black-box: none.

Depends on: 1.

## 5. Keep a customer's reactivation

As a support agent, I need a reactivation kept, so that I can tell a
customer when their subscription came back.

Acceptance:

```gherkin
Scenario: a reactivation is kept
  Given subscription S cancelled through the cancel endpoint
  And subscription_changes_from_events on for S
  When the customer reactivates S through the reactivate endpoint
  Then S's history ends with a reactivated entry from cancelled to active, by billing
  And S's subscriptions row holds status active
```

Black-box: none.

Depends on: 4.

## 6. Bring the 400,000 existing subscriptions into the history

As a support agent, I need every existing subscription's history to
start from its state at the migration, so that I can explain what
happened to it since.

Out of scope: anything that happened before the migration (t2).

Acceptance:
- Each existing subscription has exactly one `brought_over` entry,
  holding the plan, price, status and next charge date its row held.
- `subscription_events` holds 400,000 `brought_over` events after the
  run.
- A second run of the script adds no event.
- The nightly comparison (t56) reports zero differences after the run.

Black-box: none (t75).

Constraints:
- Each row is read and its event stored in one transaction that locks
  the row, so a direct write cannot fall between them.
- The script is run only after story 2's trigger is in production.

Depends on: 2.

## 7. Charge each attempt under its own key so a retry cannot charge twice

As a customer, I need each charge attempt sent under one key, so that I
am never charged twice for one charge date.

(Actor: the customer being charged. This is point 7 of the request,
and the old path's half of t72.)

Out of scope: the charge run moving onto events (story 9).

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 10.00 a month, status active, next charge on 2021-03-15

Scenario: a timeout is retried under the same key in the same run
  Given the processor times out on its first charge request for S and accepts the second
  When the nightly charge run runs
  Then the processor received 2 charge requests for S
  And both carried key "S:2021-03-15:1"
  And S's next charge date is 2021-04-15

Scenario: a declined attempt is retried the next night under a new key
  Given S's attempt 1 for 2021-03-15 was declined
  When the nightly charge run runs
  Then the processor received 1 charge request for S, with key "S:2021-03-15:2"

Scenario: an attempt with an unknown outcome is not retried under a new key
  Given S's attempt 1 for 2021-03-15 ended with no outcome
  When the nightly charge run runs
  Then the processor received no charge request for S
  And the run reports S's charge for 2021-03-15 as outcome unknown
```

Black-box: the timeout retried under the same key.

Constraints:
- This applies to today's charge path, with `charges_from_events` off.
- The alerts in t57 and t58 are in place before this ships.

Depends on: 1.

## 8. Keep each charge outcome in the subscription's history

As a support agent, I need each charge attempt and its outcome kept, so
that I can tell a customer why and when they were charged.

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 10.00 a month, status active, next charge on 2021-03-15

Scenario Outline: each outcome is kept
  Given the processor answers S's charge request with <answer>
  When the nightly charge run runs
  Then S's history ends with a <kind> entry for amount 10.00, charge date 2021-03-15, attempt 1
  And that entry has <field> from <from> to <to>

  Examples:
    | answer  | kind             | field            | from       | to         |
    | success | charge_succeeded | next_charge_date | 2021-03-15 | 2021-04-15 |
    | decline | charge_declined  | status           | active     | past_due   |

Scenario: an attempt with no answer is kept as unknown
  Given the processor times out on all 3 of S's charge requests
  When the nightly charge run runs
  Then S's history ends with a charge_outcome_unknown entry for amount 10.00, charge date 2021-03-15, attempt 1
  And S's subscriptions row still holds next charge date 2021-03-15, status active
```

- No charge entry holds a name, email or card reference.

Black-box: none.

Constraints:
- On today's path the outcome event is stored after each processor
  call (t97), so revenue sees every charge from the migration on.

Depends on: 7.

## 9. Resume a stopped charge run without charging anyone twice

As a customer, I need a charge run that stopped part way to finish
under the same keys, so that I am charged once for one charge date.

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 10.00 a month, status active, next charge on 2021-03-15
  And charges_from_events on for S

Scenario: a run stopped before calling the processor sends attempt 1 when it runs again
  Given the previous run stored S's attempt 1 for 2021-03-15 as due and stopped before calling the processor
  When the nightly charge run runs
  Then the processor received 1 charge request for S, with key "S:2021-03-15:1"
  And S's history has 1 charge_succeeded entry for charge date 2021-03-15

Scenario: a run stopped after the processor accepted sends the same key again
  Given the previous run sent S's attempt 1 for 2021-03-15 and stopped before storing its outcome
  When the nightly charge run runs
  Then the processor received a second request with key "S:2021-03-15:1"
  And the processor holds 1 successful charge for S
  And S's history has 1 charge_succeeded entry for charge date 2021-03-15
```

- With `charges_from_events` on, every scenario of stories 7 and 8
  holds.
- With `charges_from_events` off, every scenario of stories 7 and 8
  still holds.

Black-box: the run stopped before calling the processor.

Constraints:
- Order: store "charge due", then call the processor with the
  attempt's key, then store the outcome, then the projector moves the
  next charge date.
- The store refuses a second "charge due" for the same attempt key.

Depends on: 8.

## 10. Rebuild a month's revenue

Second feature, its first slice.

As a finance analyst, I need the revenue for any past month rebuilt,
so that I can compare it with what was booked for that month.

Out of scope: months before the migration (t2). Refunds, chargebacks
and late failures arrive with stories 11 and 12.

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 10.00 a month

Scenario: a month's charges and their total
  Given S charged 10.00 at 2031-02-15T10:00:00Z with charge reference "ch_1"
  And S charged 10.00 at 2031-03-15T10:00:00Z with charge reference "ch_2"
  When finance asks for GET /revenue/2031-02 with its service token
  Then the CSV has 1 charge line: 2031-02-15T10:00:00Z, 2031-02-15, S, charge, 10.00, "Basic", "ch_1"
  And the total line is 10.00

Scenario Outline: a charge falls in its Stockholm month
  Given S charged 10.00 at <charged at>
  When finance asks for GET /revenue/<month> with its service token
  Then the CSV has 1 charge line, dated <stockholm date>

  Examples:
    | charged at           | month   | stockholm date |
    | 2031-01-31T22:30:00Z | 2031-01 | 2031-01-31     |
    | 2031-01-31T23:30:00Z | 2031-02 | 2031-02-01     |
    | 2031-03-31T21:30:00Z | 2031-03 | 2031-03-31     |
    | 2031-03-31T22:30:00Z | 2031-04 | 2031-04-01     |

Scenario: a declined attempt is not revenue
  Given S's attempt 1 for 2031-02-15 declined at 2031-02-15T10:00:00Z
  When finance asks for GET /revenue/2031-02 with its service token
  Then the CSV has no lines but the header and a total line of 0.00

Scenario: a charge after a plan rename keeps the name it was charged under
  Given S charged 10.00 at 2031-02-15T10:00:00Z
  And plan "Basic" renamed to "Starter"
  When finance asks for GET /revenue/2031-02 with its service token
  Then the CSV's charge line has plan "Basic"
```

- A caller with no known service token gets 401.
- A month written other than as `yyyy-mm` gets 400.

Black-box: the first scenario, and the 2031-01-31T23:30:00Z row (the
feature's unhappy path).

Constraints:
- The month is worked out in Europe/Stockholm, passed in as an input,
  from the UTC time of each event.
- Revenue is read from stored events only.

Notes:
- A charge "at" a time is set up by the test inserting the stored
  outcome event with that time, as story 9's fixtures do.

Depends on: 8.

## 11. Keep late failures and chargebacks from the processor

As a support agent, I need a late failure or a chargeback kept, so that
I can tell a customer why a charge that went through was taken back.

Out of scope: charging again after either; the subscription stays past
due until support resolves it with the customer (t113).

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 10.00 a month, status active
  And S charged 10.00 on 2021-03-15 with charge reference "ch_1"

Scenario Outline: a webhook taking a charge back is kept
  When the processor posts a <type> webhook "evt_1" for "ch_1", amount 10.00, at 2031-05-02T08:00:00Z
  Then the response is 200
  And S's history ends with a <kind> entry for amount 10.00, charge reference "ch_1", status from active to past_due
  And S's subscriptions row holds status past_due
  And GET /revenue/2031-05 has a <line kind> line of -10.00 for "ch_1"

  Examples:
    | type         | kind               | line kind    |
    | late failure | charge_failed_late | late_failure |
    | chargeback   | chargeback         | chargeback   |

Scenario: a webhook sent again stores nothing new
  Given the processor posted chargeback webhook "evt_1" for "ch_1"
  When the processor posts chargeback webhook "evt_1" again
  Then the response is 200
  And S's history has 1 chargeback entry
```

- The stored event holds the processor's event id, type, amount,
  charge reference and UTC time, and no name, email or card reference.

Black-box: the chargeback row.

Constraints:
- The webhook is answered 200 only after its event is stored; a stop
  before then gets a non-2xx reply, so the processor resends.

Depends on: 10.

## 12. Count a refund made in the processor's console

As a support agent, I need a refund kept with the charge it refunds, so
that I can tell a customer what was given back and when.

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 10.00 a month, status active
  And S charged 10.00 on 2021-03-15 with charge reference "ch_1"

Scenario: a refund is kept and counted
  When the processor posts a refund webhook "evt_2" for "ch_1", amount 4.00, at 2031-06-10T09:00:00Z
  Then the response is 200
  And S's history ends with a refund entry for amount 4.00, charge reference "ch_1"
  And S's subscriptions row still holds status active
  And GET /revenue/2031-06 has a refund line of -4.00 for "ch_1"
```

- A refund webhook sent again stores nothing new, as story 11's
  redelivery scenario shows.

Black-box: none.

Depends on: 11.

## 13. Rename a plan without rewriting what customers were on

As a support agent, I need each history entry to keep the plan name it
had at its time, so that I can tell a customer what they were on then.

Acceptance:

```gherkin
Scenario: entries before a rename keep the old name
  Given subscription S created on plan "Basic" at 10.00 a month
  When the billing team renames plan "Basic" to "Starter"
  Then S's history has 1 entry
  And that entry has plan "Basic"
  And S's subscriptions row holds plan "Starter", price 10.00
  And the plans table holds "Starter" at 10.00 and no "Basic"

Scenario: an entry after a rename carries the new name
  Given plan "Basic" renamed to "Starter"
  And subscription S on plan "Starter"
  When the customer changes S to plan "Pro" through the change-plan endpoint
  Then S's history ends with a plan_changed entry from "Starter" to "Pro"
```

Black-box: the first scenario.

Constraints:
- One "plan renamed" event per plan; the projector applies it to
  `plans` and to every subscription on that plan, as
  `billing_projector`.

Notes:
- The command runs as a Kubernetes Job, like the existing CronJob.

Depends on: 2.

## 14. Let invoicing set a subscription's status through billing

As a support agent, I need invoicing's status changes made through
billing and named as invoicing's, so that I can tell a customer why
their subscription went past due.

Out of scope: invoicing's own switch to the endpoint.

Acceptance:

```gherkin
Background:
  Given subscription S created on plan "Basic" at 10.00 a month, status active

Scenario: invoicing marks a subscription past due
  When invoicing sets S's status to past_due through PUT /internal/subscriptions/S/status with its service token
  Then S's history ends with a status_changed entry from active to past_due, by invoicing
  And S's subscriptions row holds status past_due

Scenario: a status invoicing does not set is refused
  When invoicing sets S's status to cancelled through PUT /internal/subscriptions/S/status with its service token
  Then the response is 422
  And S's history has 1 entry

Scenario: a call with no known service token is refused
  When a caller with token "not-a-service" sets S's status to past_due through PUT /internal/subscriptions/S/status
  Then the response is 401
  And S's history has 1 entry
```

- The statuses invoicing may set are past_due and active (t65).

Black-box: none.

Constraints:
- The endpoint stores the event first and responds once the projector
  has applied it, as story 1 does.

Depends on: 2.

## 15. Let the support dashboard change subscriptions through billing

As a support agent, I need the dashboard's changes made through billing
and named as the dashboard's, so that I can tell a customer what support
did and when.

Out of scope: the dashboard's own switch to the endpoints.

Acceptance:

```gherkin
Background:
  Given subscription S created on plan "Basic" at 10.00 a month, status active, next charge on 2040-01-15
  And plan "Pro" at 20.00 a month in the plans table

Scenario: support changes the plan
  When the support dashboard changes S to plan "Pro" through POST /internal/subscriptions/S/plan with its service token
  Then S's history ends with a plan_changed entry from "Basic" at 10.00 to "Pro" at 20.00, by support_dashboard

Scenario: support cancels
  When the support dashboard cancels S through POST /internal/subscriptions/S/cancellation with its service token
  Then S's history ends with a cancelled entry from active to cancelled, by support_dashboard

Scenario: support pauses or extends
  When the support dashboard sets S's next charge date to 2040-03-15 through PUT /internal/subscriptions/S/next-charge-date with its service token
  Then S's history ends with a next_charge_date_changed entry from 2040-01-15 to 2040-03-15, by support_dashboard

Scenario: a plan that does not exist is refused
  When the support dashboard changes S to plan "Gold" through POST /internal/subscriptions/S/plan with its service token
  Then the response is 422
  And S's history has 1 entry
```

- The plan endpoint takes no price; the price comes from `plans` (t99).

Black-box: none.

Depends on: 2.

## 16. Refuse direct writes from a service that has moved to billing's endpoints

As a support agent, I need a service that has moved to the endpoints
unable to write the table directly, so that every change it makes goes
through billing and is kept.

Acceptance:

```gherkin
Scenario: invoicing can no longer write directly once moved
  Given subscription S created on plan "Basic" at 10.00 a month, status active
  And invoicing's write access to subscriptions revoked
  When invoicing sets S's status to past_due directly in the subscriptions table
  Then the write fails with a permission error
  And S's subscriptions row still holds status active
```

- Invoicing's and the dashboard's database users can still read
  `subscriptions`.

Black-box: none.

Constraints:
- Each service's write access is revoked in its own migration, shipped
  only once that service has switched (t66).

Depends on: 14, 15.

## 17. Erase a customer and keep the books

As a privacy team member, I need a customer's personal data erased
while their amounts and dates stay, so that billing obeys an erasure
request without breaking finance's months.

Acceptance:

```gherkin
Background:
  Given customer C named "Ada Lindqvist" with email "ada@example.org" and a stored card
  And subscription S for C on plan "Basic" at 10.00 a month, status active
  And S charged 10.00 on 2021-03-15

Scenario: a customer with a live subscription is erased
  When the support dashboard asks to erase C through POST /customers/C/erasure with its service token
  Then C's customers row holds no name, no email and no card reference
  And S's history has a cancelled entry from active to cancelled, by support_dashboard
  And S's history still has the charge_succeeded entry for amount 10.00 on 2021-03-15
  And the processor received a request to delete C's stored card

Scenario: a customer with no live subscription is erased without a cancellation
  Given S cancelled
  When the support dashboard asks to erase C through POST /customers/C/erasure with its service token
  Then C's customers row holds no name, no email and no card reference
  And S's history has exactly 1 cancelled entry

Scenario: a card deletion the processor fails is retried
  Given the processor answers 5xx to the first request to delete C's stored card
  When the support dashboard asks to erase C through POST /customers/C/erasure with its service token
  Then the processor received a second request to delete C's stored card
```

- Nothing left in billing's database leads from C's id to "Ada
  Lindqvist" or "ada@example.org".
- After the erasure, GET /revenue/2021-03 still has S's charge line of
  10.00.
- `POST /customers/{id}/erasure` for an unknown id returns 404.

Black-box: the customer with a live subscription.

Constraints:
- A "customer erased" event with no content is stored first, after the
  cancellation's event.
- Clearing the row and deleting the card react to that event.
- A card deletion that keeps failing is reported.

Depends on: 4, 10.

---

## Dependency summary

- 1 first.
- After 1, these can run in parallel: 2, 3, 4, 7.
  - 2, 3 and 4 all touch the subscription write path. Land them one at
    a time, in that order.
- 5 after 4. 6 after 2. 13, 14 and 15 after 2.
  - 14 and 15 both add internal endpoints: serial.
- 8 after 7. 9 after 8. 10 after 8. 11 after 10. 12 after 11.
- 16 after 14 and 15, and only once each service has switched.
- 17 after 4 and 10.
- 11 and 12 add the webhook endpoint and its lines to revenue: serial.
- Shared names (tables, trigger, flag table, attempt key, entry kinds)
  are fixed in the Architecture contracts above. No story names its
  own.
