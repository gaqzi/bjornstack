# Subscription history and revenue rebuild

Two epics, filed together: support's subscription history (A) and
finance's monthly revenue rebuild (B). The design is shared and comes
first; then each epic; then the stories; then the dependency summary.

Every design decision says what was decided and who decided it. The
thread number (tN) is where it was settled in the definition session.

- **Owner, tN**: the owner's answer under that thread.
- **Session's pick, owner deferred, tN**: the owner handed the decision
  back.
- **Session's pick, tN**: a builder's choice the owner could correct.
- **`<strategy>#<id>`**: the strategy step cited.
- **Prompt**: the owner's first request, quoted.

No code was available in the session (owner, t1), so every fact about
the existing system below comes from the owner's answers.

---

## Design (both epics)

### Architecture

#### Facts about the system today
- Kotlin, Spring and Postgres, on Kubernetes. Source: prompt.
- Each subscription is one row in `subscriptions`, updated in place.
  The row holds plan (as text), price, status and next charge date.
  No history. Sources: prompt; owner, t106.
- Customers change plan and cancel through billing's HTTP endpoints.
  The nightly charge run moves the next charge date, and sets the
  status when a charge fails. Source: owner, t10.
- Invoicing marks subscriptions past due or paid by writing the table
  directly. The support dashboard cancels, pauses and corrects plan or
  price the same way. Source: owner, t10.
- Invoicing and the dashboard each connect with their own database
  user. The dashboard knows which agent is logged in. Source: owner,
  t36.
- Two other teams own invoicing and the dashboard. They will change
  their code given a few weeks. Source: owner, t9.
- The processor calls a webhook on billing for refunds and
  chargebacks, and retries on any non-2xx answer for 3 days. Sources:
  owner, t38, t101, t102.
- The processor accepts an idempotency key on a charge. Today the
  charge run retries timeouts only and never retries declines. Source:
  owner, t100.
- Billing holds each customer's name, email and card reference. Support
  raises erasure requests from the dashboard. Source: owner, t104.
- Billing owns the plan list. Basic is renamed Starter and Pro is
  renamed Team, with prices unchanged. Source: owner, t106.
- Processor charges and refunds carry the subscription id in their
  metadata. Source: owner, t107.
- There is no company flag service. Source: owner, t111.

#### Capabilities and packages

| Decision | Decided by |
|---|---|
| Billing owns a capability for subscriptions and every change made to them. | t44, domain-first-packaging#identify-domains |
| That capability is named `subscription`. | t45, prompt: "each customer's subscription is one row" |
| Support's history is part of `subscription`, not a capability of its own. | t46, prompt: "Every change to a subscription is kept" |
| Billing owns a capability for charges to the card processor. | t47, domain-first-packaging#identify-domains |
| That capability is named `charge`. | t48, prompt: "Charges go to a card processor" |
| Refunds and chargebacks belong to `charge`. | t49, session's pick: they reverse a charge |
| Billing owns a capability for revenue by month. | t50, domain-first-packaging#identify-domains |
| That capability is named `revenue`. | t51, prompt: "Finance can rebuild the revenue for any past month" |
| Billing owns a capability for erasing a customer. | t52, domain-first-packaging#identify-domains |
| That capability is named `erasure`. | t118, session's pick, owner deferred: it names the one job (candidates were erasure, privacy, forgetting, dataprotection) |
| Billing owns a capability for the plan list. | t122, owner, t106 |
| That capability is named `plan`. | t123, prompt: "Plans are being renamed" |
| `revenue` reads charge and refund events through a coordinating layer and never imports `charge`. | t53, domain-first-packaging#no-sibling-domain-imports |
| Billing's source tree has one top-level package per capability. | t54, structure-is-intent#tree-shows-boundaries |
| Each package exports only what its handlers or the coordinating layer call. | t91, intentionally-public#default-unexported |
| The history entry type is exported as `subscription.Change`. | t92, domain-first-packaging#exports-extend-package-name |
| A revenue CSV line is exported as `revenue.Line`. | t93, domain-first-packaging#exports-extend-package-name |

#### Compute and coordinate

| Decision | Decided by |
|---|---|
| Every decision is a pure function of the data passed to it, kept apart from code that reads, writes or calls out. These are: which events a request produces, applying an event to a subscription, spreading an amount over days, and the plan label at a date. | t55, compute-or-coordinate#logic-apart-from-collaborators |
| Each coordinator receives its collaborators already set up and never builds them. The coordinators are the handlers, the charge run, the webhook handler, the projector and the commands. | t56, testing__unit#collaborators-received-set-up |

#### Who owns the data

| Decision | Decided by |
|---|---|
| `subscriptions` is shared data: billing, invoicing and the dashboard all write it. | t57, boundary-communication#find-shared-data |
| Billing is the single owner of subscription data. Billing's rules are the ones that count. | t120, owner, t99 |
| Billing offers endpoints for invoicing (mark past due, mark paid) and for the dashboard (cancel, pause, correct plan or price, naming the agent; erase a customer). Both teams move their reads and writes to these endpoints. | owner, t99; t126 |
| Billing offers `GET /subscriptions/{id}` for the other teams' reads of current state. | t142, owner, t99 |
| Once each team has moved, billing revokes that team's database access. | t121, boundary-communication#remove-back-doors |
| Only billing reads and writes the event store. | t58, boundary-communication#single-owner |
| Schema changes only add. Nothing invoicing or the dashboard reads is removed or renamed while they read it. | t79, grow-dont-break#deprecate-external-contracts |

#### Events, the projector and replay

| Decision | Decided by |
|---|---|
| The event store is a table, `subscription_events`, in billing's existing Postgres. | t60, session's pick: already wired, no new store |
| The projector runs inside billing's existing service process. | t61, session's pick: no new deploy path |
| A billing endpoint stores the change's event, then waits until the projector has applied it, then answers. | t62, design-for-replay#act-only-after-stored |
| The projector writes `subscriptions` from the stored events. | t63, design-for-replay#state-only-from-projectors |
| A stored event is never edited. Events are removed only by a tombstone event. | t64, design-for-replay#events-unedited-tombstone-removal |
| Each subscription's events carry a version. The store refuses a second event with the same version (unique on subscription id and version). | t67, tenets/design-for-replay.md, Terms |
| A change that loses the version race is answered 409 `version_conflict`. | t76, failure-identity#give-failure-identity |
| Every billing endpoint answers errors as JSON `{"error": <identity>, "detail": <message>}`. | t144, session's pick: one shape for every endpoint |
| A brought-over subscription's history starts with one entry holding its state when it was brought over. | t70, prompt: "No history is kept" |
| Events keep a stable plan id as well as the plan's name at the time. | t124, session's pick: names change, ids don't |
| The projector's writes are marked by a transaction setting that the trigger skips. | session's pick: no new database user |

t67 cites a tenet section that has no id for this rule.

#### Direct writes during the transition: an agreed exception

| Decision | Decided by |
|---|---|
| Until invoicing and the dashboard call billing, their direct writes are captured by a Postgres trigger on `subscriptions`. The trigger stores an event in the writer's own transaction and names the writer by its database user. | t112, session's pick, owner deferred (owner agreed the exception in t98) |
| Billing's old write path, which runs while a flag is off, sets the actor (customer C, the charge run) on its transaction for the trigger to record. A billing write with no actor is refused. | t113, session's pick, owner deferred |

This breaks design-for-replay#act-only-after-stored and
design-for-replay#state-only-from-projectors for those writes: the row
changes first, and its event is stored after it in the same
transaction.

- **Owner's agreement and reason (t98)**: "Invoicing and the dashboard
  need a few weeks to move, and every change still has to land in the
  history until then. It's temporary and ends once both teams call
  billing."
- **What following the tenet would cost**: the two teams' code could
  not keep writing during the transition, which breaks the prompt's
  requirement 4.
- **When it ends**: for the other teams' writes, at story A10. For
  billing's own flag-off path, when its flag is removed (A11, A12). The
  trigger goes when both have happened.
- **Where it is recorded**: here, and in a comment at the trigger
  naming the tenet and this reason (practicality-beats-purity#undocumented-deviation).

#### Charges

| Decision | Decided by |
|---|---|
| The charge run stores a charge-due event, then calls the processor, then stores the outcome as its own event. | t65, design-for-replay#act-only-after-stored |
| Every charge, on both flag paths, carries the idempotency key "subscription id + charge date". | t114, owner, t100: "a charge never goes out twice, on either flag path" |
| Timeouts and processor-unavailable errors are retried with the same key. Declines are never retried. | t115, session's pick, owner deferred: the key makes a retry safe |
| The processor client turns the processor's errors into billing's own `declined` and `unavailable`. | t75, failure-identity#translate-at-entry |
| The charge run takes the date it charges for as an input. | t140, time-in-tests#controlled-clock-as-collaborator |

#### The processor webhook (refunds and chargebacks)

| Decision | Decided by |
|---|---|
| A webhook is stored as an event before anything acts on it. | t66, design-for-replay#act-only-after-stored |
| Order: store the event, then answer 2xx. A redelivered processor id gets 2xx and nothing new is stored. | t116, design-for-replay#act-only-after-stored (acknowledgement handed back by owner, t101) |
| The event keeps the processor's id, the amount, the charge it reverses and the service period it covers, and nothing else. | t68, scrub-on-entry#discard-unused-fields |
| Acted-on fields are validated on entry. A report missing one gets 400 `invalid_report`. | t69, scrub-on-entry#validate-at-boundary |
| No processor offset is kept. An entry keeps the UTC time billing received the report, and the processor's time converted to UTC. | t117, session's pick, owner deferred: nobody reads the processor's clock |

Losses the owner accepted (t102):
- **(a) An edit on the processor side after billing stored the report.**
  Owner: "Accepted. Edits on the processor side are rare, and finance
  reconciles against the processor statement anyway."
- **(b) A report the processor stops retrying after 3 days.** Owner: "I
  accept that risk, because billing being down for more than 3 days is
  an incident we'd handle by hand."
- **(c) A rebuild fetching a report again.** Owner: "Agreed, nothing is
  lost."

#### Past charges imported from the processor

| Decision | Decided by |
|---|---|
| Past charges and refunds are imported from the processor and matched to subscriptions by the id in their metadata. "Any past month" means as far back as the processor holds. | t130, owner, t107 |
| The import changes nothing in the processor. An imported charge counts as handled once its event is stored. | owner, t136 |
| An imported charge's event keeps only the processor's charge id, the subscription id and the service period. A rebuild fetches amounts by id. | owner, t137 |
| A charge billing already holds is not imported again. | t130, design-for-replay#outside-effect-once-per-event |
| A charge with no subscription id in its metadata is reported and not imported. The rest are imported, and finance and the owner review the report by hand. | owner, t153 |
| If a charge is gone when a rebuild fetches it, that month's rebuild is refused with 409 `charges_missing`, listing the missing charge ids. A short total is never returned. | owner, t138; status code: t152, session's pick |

Losses the owner accepted (t138):
- **(a)** Owner: "Accepted: a rebuild shows what the processor holds
  now."
- **(b)** Owner: "I don't know of any retention limit at our processor.
  If one exists, I accept that months older than it can't be rebuilt."
- **(c)** Owner: "Accepted: refuse that month's rebuild and list the
  missing charge ids. Never return a short total."

#### Plans and the rename

| Decision | Decided by |
|---|---|
| An operator renames a plan with a command in billing. The command stores one "plan renamed" event per plan. | t139, owner |
| After the rename, existing rows show the new name ("Starter", "Team") in `subscriptions.plan`. The owner agrees the date with both teams, who need a few weeks' notice. | owner, t139 |
| Support sees an entry from before the rename as "Basic, now Starter". | t125, owner, t106 |

#### Erasure

| Decision | Decided by |
|---|---|
| An erasure request reaches billing through an endpoint the dashboard calls, naming the agent. | t126, owner, t99 |
| Erasure stores a tombstone event. The name, email and card reference go. Amounts and dates stay under an anonymous id. | t127, owner, t104 |
| Events carry no personal data, only customer and subscription ids. Support's history shows "erased customer" as who made a change. | owner, t104 ("Your pick matches that") |
| Finance's CSV carries only subscription ids, with no personal data. | owner, t41 |
| Billing deletes its own card reference. Billing asks nothing of the processor, whose own erasure stays with the processor. | owner, t154 |

#### Migration of the 400,000

| Decision | Decided by |
|---|---|
| A command in billing's executable, run in billing's pod. | t141, session's pick: no new deploy path |
| It saves the valid rows and reports the rest, so they can be fixed and the command rerun. A rerun skips subscriptions already brought over. | t128, owner, t110 |
| It skips the usual tests (black-box pair and unit tests). | t129, owner, t110 |

Deviation record for t129 (practicality-beats-purity#undocumented-deviation):
- **What following the rule would cost**: a black-box pair and unit
  tests for a script that runs once.
- **What skipping gains**: the script is written quickly, as the prompt
  asks.
- **How the result is checked instead**: a query run after each run
  lists every subscription whose first history entry differs from its
  row. It must list none.
- **Agreed by**: owner, t110.

The import of past charges (t141, t147) skips the usual tests the same
way, agreed by the owner in t147.
- **How its result is checked instead**: each imported month's total
  must match the processor's statement for that month.
- **What is not skipped**: the rebuild's fetch by id is ordinary code
  and keeps its tests.

#### Time and zone

| Decision | Decided by |
|---|---|
| Revenue counts days and months in Europe/Stockholm, because finance closes each month in Stockholm time. | t71, owner, t14 and t39 |
| Every other time is computed and stored in UTC. | t72, utc-computation#utc-unless-one-zone-matters |
| The history endpoint writes times in UTC with the offset. Local time is left to the dashboard. | t73, utc-computation#local-time-only-for-people |
| A service period's start and end are calendar dates, not instants. | t74, guidance/whole/utc-computation.md, MISAPPLICATIONS |
| An imported charge's service period starts on the Stockholm date of its charge time. | t71, owner, t39 |

t74 cites a strategy section that has no id for this rule.

#### Revenue rules

| Decision | Decided by |
|---|---|
| Revenue is recognised revenue: each charge is spread over the service period it pays for. | owner, t14 |
| It is spread by day, with days and month boundaries in Stockholm time. | owner, t39 |
| A charge pays for the days from its charge date to the day before the next charge date. | t131, owner, t108 |
| A refund or chargeback reduces the months whose service it covers, spread the same way, whenever it arrives. | owner, t40, t15 |
| A correction changes revenue only through the refund or extra charge that settles it. | t132, owner, t109 |
| Each month is rounded to cents and the leftover cents go on the last month, so the months add up exactly to the amount. | owner, t146 |
| Months other than the last are rounded half up. | t151, session's pick: the usual cent rounding |
| Amounts are decimals, never floating point. | session's pick: money |

#### Failure signals

| Decision | Decided by |
|---|---|
| An alert fires when the projector falls behind the newest stored event. | t87, dont-fly-blind#no-failure-signals |
| An alert fires when one subscription has two successful charges for the same charge date. | t88, dont-fly-blind#no-failure-signals |
| An alert fires when a webhook fails to be stored. | t89, dont-fly-blind#no-failure-signals |
| A daily check compares each subscription's row with the state its events produce, and alerts on any difference. | t90, dont-fly-blind#no-failure-signals |

#### Flags, shipping and stopping

| Decision | Decided by |
|---|---|
| Billing's own subscription changes going through stored events sit behind the rollout flag `subscription_changes_from_events`. | t80, t82, flag-your-changes#decide-what-needs-flag, #name-and-classify-flag |
| The charge run going through stored events sits behind the rollout flag `charges_from_events`. | t81, t83, same steps |
| Flags live in a table in billing's database, read on every request and every charge, flipped by an operator without a deploy. | t119, session's pick, owner deferred: no flag service exists |
| Each flag is turned on first for billing's own test subscriptions, then for a widening share of subscriptions. | t84, flag-your-changes#activate-progressively |
| The new endpoints (history, revenue, the other teams' changes, current state, erasure) have no flag. | t85, flag-your-changes#decide-what-needs-flag |
| A flag is removed with its old path, in a change of its own, after a full month fully on with no alert. That month includes a finance month close. | t86, t133, flag-your-changes#remove-rollout-flags; owner, t111 |
| Each story ships and rolls back on its own. | t77, many-more-much-smaller-steps#shared-rollback-fate |
| Structural changes ship as commits separate from behaviour changes. | t78, many-more-much-smaller-steps#mixed-structural-behavioral |

Stopping the change, the prompt's requirement 8: an operator turns a
flag off.
- Billing's writes go back to updating the row in place, as today, and
  the trigger still records them, naming who made each one.
- The charge run goes back to its old path, using the same idempotency
  key, so no charge goes out twice.

#### Reasoning, abstraction, slicing

| Decision | Decided by |
|---|---|
| The feature's reasoning is kept in this design section. | t94, say-it-once#feature-reasoning-in-design-doc |
| The event store, projector and reactions are written for subscriptions alone, with no general event bus. | t59, earned-abstraction#keep-duplication-under-three |
| No slice 0: the event table lives in the existing Postgres, the projector runs in billing's process, the commands run in billing's executable, and the webhook endpoint exists. | t95, thin-vertical-slice#needs-slice-zero |
| Support's history is cut into one vertical slice per source of change. | t96, thin-vertical-slice#one-slice-not-split |
| Support's slice 1 is the changes invoicing and the dashboard write directly. | t134, owner, t42 |
| Finance's rebuild is cut into one vertical slice per kind of revenue movement. | t97, thin-vertical-slice#one-slice-not-split |
| Finance's slice 1 is charges spread over their service days. | t135, session's pick: refunds reverse charges |
| Each slice is kept to about 250 changed lines, because this code handles money. | t145, thin-vertical-slice#one-slice-not-split |

The stories are cut by part, not because a part was too large to
review, so no size reason is recorded.

Every slice is vertical. The exceptions are A11 and A12, which are
structural.

#### Shared contracts (decided once; stories refer here)

`GET /subscriptions/{id}/history` answers 200 with this shape:

```json
{
  "subscriptionId": "sub_…",
  "entries": [
    {
      "version": 1,
      "at": "2026-03-15T02:00:00Z",
      "by": {"kind": "customer|agent|service|chargeRun|operator|broughtOver|erasedCustomer", "id": "…"},
      "changes": [
        {"field": "plan", "from": {"id": "p_…", "name": "Basic", "currentName": "Starter", "label": "Basic, now Starter"}, "to": {…}},
        {"field": "price|status|nextChargeDate", "from": "…", "to": "…"}
      ],
      "charge": {"id": "ch_…", "amount": "20.00", "outcome": "succeeded|declined"},
      "reversal": {"kind": "refund|chargeback", "id": "re_…", "amount": "20.00", "charge": "ch_…"}
    }
  ]
}
```

- Entries are listed in version order, oldest first.
- A plan's `label` is its name at the time, followed by ", now" and its
  current name when the two differ.
- `by.kind` is `service` for invoicing and the support dashboard, with
  `id` `invoicing` or `support-dashboard`.
- An unknown id answers 404 `subscription_not_found`.

`GET /revenue/{yyyy-mm}` answers 200 with CSV:
- columns `subscription_id,revenue`
- one line per subscription with revenue in the month, in
  subscription id order
- revenue written with two decimals

Things parallel stories would collide on:
- **Schema migrations**: through billing's existing migration tool,
  numbered in merge order.
- **A1** creates `subscription_events` and its unique constraint on
  subscription id and version.
- **A2** creates the flag table and the projector checkpoint.
- **A5** adds the plan id.
- **The write path** (endpoints, trigger, projector) is touched by A1,
  A2, A3, A6, A7 and A8, so those run one after another.

### Test layers and harness (both epics)

| Decision | Decided by |
|---|---|
| E2E (black-box) tests are written in Kotlin. | t18, prompt: "It is written in Kotlin with Spring and Postgres" |
| Unit tests are written in Kotlin and run on JUnit 5. | t19, t20, session's pick: Spring Boot's default test runner |
| Postgres runs for real in black-box tests. The card processor is stubbed at the network. Invoicing and the dashboard are not run: tests act as them (their database users, their calls). | t21, t22, t23, testing__black-box-integration#real-inside-stub-outside |
| Consumer-side contract tests cover only the processor calls billing makes: charge with key, decline, timeout, fetch charge by id. | t24, testing__contract#identify-what-you-use |
| Provider-side contract tests are collected from the invoicing and dashboard teams for billing's endpoints and run in billing's suite. | t150, testing__contract#collect-consumer-contracts |
| No compliance suite. The processor stub returns scripted responses and keeps no state. | t25, guidance/index.md, compliance-test-suites |
| One happy and one unhappy black-box scenario per boundary. | t26, testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| Event decisions, applying events, plan labels, spreading by day, month assignment, rounding and webhook validation are proven in unit tests, not through the entry point. | t30, testing#push-tests-down, testing#layer-by-what-you-verify |

t25 cites an index entry that has no id for this rule.

---

## Epic A: Support's subscription history

### Description

As a support agent, I need every change to a subscription kept, so
that I can tell a customer exactly what happened to their subscription.
(Owner, t2.)

Exit test (owner, t5): every change to every subscription, including
the 400,000 brought over, is kept and visible to support, where today
only the latest state exists.

Out of scope (owner, t8):
- Customers don't see the history; only support does.
- Support can't undo or edit a past change from the history.
- How prices and next charge dates are calculated stays the same.

### Acceptance (verification)

- **Entry points**:
  - billing's HTTP endpoints (customer, invoicing, support, erasure)
  - direct writes to `subscriptions` by invoicing's and the dashboard's
    database users
  - the nightly charge run
  - the processor webhook
  - the rename and bring-over commands
- **Observed**: `GET /subscriptions/{id}/history` (t31, t34).
- **Stubbed**: the card processor. Postgres is real.
- **What the agent does next (owner, t12, t37)**: quotes the entry to
  the customer, uses who made the change and which charge it led to,
  and refunds in the processor's dashboard, outside billing.
- **Time**: support's history needs no time approach in tests (t27,
  guidance/whole/time-in-tests.md, SKIP WHEN; that rule has no id).
  The charge run's date is an input (t140).

Happy path (owner approved, t35):

```gherkin
Scenario: a customer's plan change is kept in the subscription's history
  Given plan "Team" priced 20.00
  And customer C
  And subscription S of C on plan "Starter" at 10.00, active
  When C changes S to plan "Team" through billing's plan-change endpoint
  Then S's history has an entry from plan "Starter" at 10.00 to plan "Team" at 20.00
  And that entry names C as who made the change
```

Unhappy path (top failure: a direct write lost; session's pick, owner
deferred, t32; approved, t42):

```gherkin
Scenario: a change invoicing writes directly to the table is kept
  Given subscription S on plan "Team" at 20.00, active
  When invoicing sets S's status to past_due by writing the subscriptions table directly
  Then S's history has an entry from status active to status past_due
  And that entry names invoicing as who made the change
```

---

## Epic B: Finance's monthly revenue rebuild

### Description

As a finance controller, I need the revenue of any past month rebuilt
from the kept history, so that I can restate a closed month after a
correction. (Owner, t6.)

Exit test (owner, t7): finance will be able to produce the revenue for
any past month from billing's own records, instead of relying only on
the figures frozen at close.

Out of scope (owner, t8): how prices and next charge dates are
calculated stays the same.

### Acceptance (verification)

- **Entry point**: `GET /revenue/{yyyy-mm}` returning CSV
  (session's pick, owner deferred, t33).
- **Observed**: the CSV.
- **Stubbed**: the card processor, for fetching imported charges by id.
  Postgres is real.
- **What the controller does next (owner, t17)**: compares each line
  with the figure booked at close and books the difference as the
  restatement.
- **Time**:
  - Month assignment is unit-tested with the times passed in as data
    (t28, time-in-tests#how-tests-get-times).
  - Black-box tests use stored charges dated years back, at midday,
    far from any month boundary (t29,
    time-in-tests#fixed-times-far-from-boundaries).
  - Unit tests of month assignment use times east and west of
    Stockholm that fall on different dates (utc-computation#test-east-and-west).

Happy and unhappy pair (owner approved, t43; unhappy pick, owner, t41):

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

In the black-box tests, the stored charge is data built before the
service starts.

---

## Stories, Epic A

### A1. Keep the changes invoicing and the dashboard write directly

Slice 1, the walking skeleton.

As a support agent, I need the changes invoicing and the dashboard
write straight into the subscriptions table kept under their names, so
that I can tell a customer what those services did to their
subscription.

Out of scope:
- changes billing itself makes (A2, A3)
- a subscription's state before its first kept change (A6)

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Team" at 20.00, active

Scenario Outline: a direct write is kept under the writer's name
  When <writer> sets S's <field> to <to> by writing the subscriptions table directly
  Then S's history has an entry from <field> <from> to <to>
  And that entry names <writer> as who made the change

  Examples:
    | writer            | field  | from   | to        |
    | invoicing         | status | active | past_due  |
    | support-dashboard | status | active | cancelled |
    | support-dashboard | status | active | paused    |
    | support-dashboard | price  | 20.00  | 18.00     |
    | support-dashboard | plan   | "Team" | "Starter" |
```

- `GET /subscriptions/{id}/history` for an id billing doesn't hold
  answers 404 with error `subscription_not_found`.
- The entries come in version order, oldest first.

Black-box: the epic's unhappy scenario (the invoicing row).

Constraints:
- The trigger stores the event in the writer's own transaction, so a
  write whose event cannot be stored is not made.
- Each event takes the next version for its subscription under the row
  lock the write already holds.
- The trigger names this design's exception to
  design-for-replay#act-only-after-stored and #state-only-from-projectors,
  with the owner's reason (t98), in a comment where it is defined.
- A plan written as text is recorded with the id of the plan that has
  that name.

Notes:
- The shape of an entry is in the design's shared contracts.
- The status spellings above are the ones used in this session. Use
  the table's own spellings.

### A2. Keep a customer's own changes, naming the customer

As a support agent, I need the changes a customer makes through
billing kept under the customer's name, so that I can tell them what
they changed themselves.

Out of scope: changes the charge run makes (A3).

Acceptance:

```gherkin
Background:
  Given plan "Team" priced 20.00
  And customer C
  And subscription S of C on plan "Starter" at 10.00, active

Scenario Outline: a customer's change is kept with the flag on or off
  Given the operator has turned subscription_changes_from_events <flag>
  When C <action> through billing's endpoint
  Then S's history has an entry from <from> to <to>
  And that entry names C as who made the change

  Examples:
    | flag | action                    | from                    | to                   |
    | on   | changes S to plan "Team"  | plan "Starter" at 10.00 | plan "Team" at 20.00 |
    | off  | changes S to plan "Team"  | plan "Starter" at 10.00 | plan "Team" at 20.00 |
    | on   | cancels S                 | status active           | status cancelled     |
    | off  | cancels S                 | status active           | status cancelled     |

Scenario: the row shows the change by the time the customer is answered
  Given the operator has turned subscription_changes_from_events on
  When C changes S to plan "Team" through billing's endpoint
  Then the subscriptions row for S holds plan "Team" when the answer arrives

Scenario: stopping the change keeps one history
  Given the operator has turned subscription_changes_from_events on
  And C has changed S to plan "Team"
  And the operator has turned subscription_changes_from_events off
  When C cancels S through billing's endpoint
  Then S's history has an entry from plan "Starter" at 10.00 to plan "Team" at 20.00
  And S's history has a later entry from status active to status cancelled
```

Black-box: the epic's happy scenario (the first row).

Constraints:
- With the flag on, billing stores the event, waits until the projector
  has applied it, then answers. The projector is the only billing code
  that writes the row.
- With the flag off, billing writes the row as today and sets the
  actor on its transaction. The trigger refuses a billing write that
  has no actor.
- When two changes race for one version, the loser answers 409
  `version_conflict`.

Depends on: A1.

Notes: this story creates the flag table and the projector checkpoint
(design, Things parallel stories would collide on).

### A3. Keep the charge run's changes with the charge they led to

As a support agent, I need each change the charge run makes kept with
the charge it led to, so that I can settle a dispute about a charge.

Out of scope:
- refunds and chargebacks (A4)
- how the amount and next charge date are worked out
- the status a decline sets, which stays as today

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Team" at 20.00, active, next charge date 2026-03-15

Scenario Outline: a successful charge is kept with the charge, with the flag on or off
  Given the operator has turned charges_from_events <flag>
  And the processor answers a charge on S with charge "ch_1" of 20.00, succeeded
  When the charge run runs for 2026-03-15
  Then S's history has an entry from next charge date 2026-03-15 to 2026-04-15
  And that entry names charge "ch_1" of 20.00, succeeded
  And that entry names the charge run as who made the change

  Examples:
    | flag |
    | on   |
    | off  |

Scenario: a declined charge is kept and not retried
  Given the processor answers a charge on S with charge "ch_2" of 20.00, declined
  When the charge run runs for 2026-03-15
  Then S's history has an entry naming charge "ch_2" of 20.00, declined
  And the processor received one charge request for S

Scenario: a charge retried after a timeout carries the same key
  Given the processor times out on the first charge request for S
  And the processor answers the next charge request for S with charge "ch_3" of 20.00, succeeded
  When the charge run runs for 2026-03-15
  Then both charge requests for S carry the same idempotency key
  And S's history has one entry naming charge "ch_3"

Scenario: a run repeated after a stop charges with the same key
  Given the operator has turned charges_from_events on
  And the charge run has run for 2026-03-15 and charged S as "ch_1"
  And the operator has turned charges_from_events off
  When the charge run runs for 2026-03-15
  Then every charge request for S carries the same idempotency key
  And S's history has one entry naming charge "ch_1"
```

Black-box: the pair for the charge-run boundary. The happy scenario is
the successful charge with the flag on; the unhappy one is the charge
retried after a timeout.

Constraints:
- Every charge on both flag paths carries the idempotency key
  "subscription id + charge date".
- Timeouts and `unavailable` are retried with the same key; `declined`
  never is.
- With the flag on, the charge-due event is stored before the
  processor call, and the outcome is stored as its own event after it.

Depends on: A2.

Notes:
- In tests, the processor stub at the network returns scripted
  answers per request and records the requests.
- The consumer contract tests cover charge-with-key, decline and
  timeout.

### A4. Keep refunds and chargebacks from the processor

As a support agent, I need the refunds and chargebacks the processor
reports kept against the charge they reverse, so that I can tell a
customer what happened to their money.

Out of scope:
- issuing refunds, which support does in the processor's dashboard
  (owner, t37)
- what a reversal does to revenue (B2)

Acceptance:

```gherkin
Background:
  Given subscription S with charge "ch_1" of 20.00 for service from 2026-03-15 to 2026-04-14

Scenario Outline: a reversal the processor reports is kept
  When the processor reports <kind> "<id>" of <amount> on charge "ch_1"
  Then the processor gets a 2xx answer
  And S's history has an entry naming <kind> "<id>" of <amount> on charge "ch_1"

  Examples:
    | kind       | id   | amount |
    | refund     | re_1 | 20.00  |
    | refund     | re_2 | 5.00   |
    | chargeback | dp_1 | 20.00  |

Scenario: a redelivered report is kept once
  Given the processor has reported refund "re_1" of 20.00 on charge "ch_1"
  When the processor reports refund "re_1" of 20.00 on charge "ch_1" again
  Then the processor gets a 2xx answer
  And S's history has one entry naming refund "re_1"

Scenario: a report with no amount is refused
  When the processor reports refund "re_3" on charge "ch_1" with no amount
  Then the processor gets a 400 answer with error invalid_report
  And S's history has no entry naming refund "re_3"
```

Black-box: the pair for the webhook boundary. The happy scenario is
refund "re_1" kept; the unhappy one is the redelivered report kept once.

Constraints:
- The event is stored before the 2xx answer is sent.
- The event keeps only the processor's id, the amount, the charge
  and the service period it covers.
- The subscription is the one in the processor's metadata.
- The webhook's existing check that a call comes from the processor
  stays in front of this.

Depends on: A3.

### A5. Show a renamed plan as it was called then and now

As a support agent, I need a plan shown by the name it had then and the
name it has now, so that I can tell a customer what they were on in
words they recognise.

Out of scope:
- prices, which the rename leaves unchanged
- the date the rename runs, which the owner agrees with both teams
  (t139)

Acceptance:

```gherkin
Background:
  Given plan P named "Basic" priced 10.00
  And subscription S on P
  And S's history has an entry to plan "Basic"

Scenario: an entry from before the rename shows both names
  When the operator renames P to "Starter"
  Then S's history shows that entry's plan as "Basic, now Starter"

Scenario: the table the other teams read shows the new name
  When the operator renames P to "Starter"
  Then the subscriptions row for S holds plan "Starter"

Scenario: a rename to a name another plan holds is refused
  Given plan "Team" priced 20.00
  When the operator renames P to "Team"
  Then the command fails naming "Team" as taken
  And the subscriptions row for S holds plan "Basic"
```

- An entry whose plan has not been renamed since shows only its name,
  such as "Team".

Black-box: the pair for the rename command. The happy scenario is the
entry shown as "Basic, now Starter"; the unhappy one is the refused
rename to "Team".

Constraints: the rename stores one "plan renamed" event, and the
projector rewrites the plan text on the rows.

Depends on: A2.

### A6. Bring over the 400,000 existing subscriptions

As a support agent, I need every existing subscription's history to
start from its state when it was brought over, so that no subscription
has a gap before its first kept change.

Out of scope: changes made before the bring-over. None were kept.

Acceptance:

```gherkin
Scenario: a subscription is brought over
  Given subscription S on plan "Team" at 20.00, active, next charge date 2026-04-15, with no history
  When the operator runs the bring-over command
  Then S's history starts with an entry bringing S over on plan "Team" at 20.00, active, next charge date 2026-04-15

Scenario: a subscription changed before the bring-over is not brought over twice
  Given subscription S on plan "Team" at 20.00, active, with no history
  And invoicing has set S's status to past_due by writing the subscriptions table directly
  When the operator runs the bring-over command
  Then S's history starts with an entry bringing S over with status active
  And the next entry is from status active to status past_due
  And S's history has two entries

Scenario: a row that fails its checks is reported and the rest are brought over
  Given subscription S1 with no price and no history
  And subscription S2 on plan "Team" at 20.00, active, with no history
  When the operator runs the bring-over command
  Then the command reports S1 with "price is missing"
  And S1 has no history
  And S2's history starts with an entry bringing S2 over on plan "Team" at 20.00, active

Scenario: a rerun brings over only what is left
  Given S2 has been brought over
  And S1 has been fixed to price 10.00
  When the operator runs the bring-over command again
  Then S1's history starts with an entry bringing S1 over at 10.00
  And S2's history has one entry
```

- A dry run prints how many rows would be brought over and how many
  fail, and stores nothing.
- After a run, the check query lists every subscription whose first
  history entry differs from its row, and it lists none.

Black-box: none.

Constraints:
- The first event on a subscription with no history, whether stored by
  the trigger or by billing, is preceded in the same write by its
  brought-over entry.
- The valid rows' events are stored in one write.
- This command skips the usual tests by the owner's agreement (t110),
  and the check query is how its result is checked.

Depends on: A1.

### A7. Let invoicing mark a subscription past due or paid through billing

As a support agent, I need invoicing's status changes made through
billing kept under invoicing's name, so that the history stays whole
once invoicing stops writing the table.

Out of scope: invoicing's own code change, which the invoicing team
makes (t99).

Acceptance:

```gherkin
Scenario Outline: invoicing's status change is kept
  Given subscription S, <from>
  When invoicing marks S <to> through billing's endpoint
  Then S's history has an entry from status <from> to status <to>
  And that entry names invoicing as who made the change

  Examples:
    | from     | to       |
    | active   | past_due |
    | past_due | paid     |
```

- Marking an id billing doesn't hold answers 404
  `subscription_not_found`.

Black-box: none.

Constraints:
- The endpoint accepts only invoicing's service identity, through the
  service-to-service authentication billing uses today.
- Provider contract tests from the invoicing team run in billing's
  suite.

Depends on: A2.

### A8. Let support cancel, pause or correct through billing, naming the agent

As a support agent, I need the changes I make in the dashboard kept
under my name, so that a colleague can tell a customer who changed
their subscription.

Out of scope:
- the dashboard's own code change, which the dashboard team makes
  (t99)
- what a correction does to revenue (B2, t109)

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Team" at 20.00, active
  And support agent A with id "agent-17"

Scenario Outline: an agent's change is kept under the agent's name
  When A <action> through billing's endpoint
  Then S's history has an entry from <from> to <to>
  And that entry names support agent "agent-17" as who made the change

  Examples:
    | action                    | from          | to                |
    | cancels S                 | status active | status cancelled  |
    | pauses S                  | status active | status paused     |
    | corrects S's price to 18.00 | price 20.00 | price 18.00       |
    | corrects S's plan to "Starter" | plan "Team" | plan "Starter" |
```

- A change for an id billing doesn't hold answers 404
  `subscription_not_found`.

Black-box: none.

Constraints:
- The endpoint accepts only the dashboard's service identity, and the
  agent id comes from the request.
- Provider contract tests from the dashboard team run in billing's
  suite.

Depends on: A7.

### A9. Let the other teams read a subscription's current state from billing

As a support agent, I need the dashboard to show a subscription's
current state as billing holds it, so that what I tell a customer
matches what billing will charge.

Out of scope: the history, which A1 serves.

Acceptance:
- `GET /subscriptions/{id}` answers 200 with the subscription's plan
  (as its current name), price, status and next charge date.
- An id billing doesn't hold answers 404 `subscription_not_found`.

Black-box: none.

Depends on: A1.

### A10. Refuse direct table access once both teams have moved

As a support agent, I need every change to reach billing through its
endpoints, so that each history entry names who really made it.

Out of scope: the date both teams finish moving, which the owner
agrees with them.

Acceptance:

```gherkin
Scenario Outline: a team's direct access is refused
  When <writer> <does> the subscriptions table directly
  Then the database refuses it

  Examples:
    | writer            | does         |
    | invoicing         | writes to    |
    | invoicing         | reads from   |
    | support-dashboard | writes to    |
    | support-dashboard | reads from   |
```

Black-box: none.

Constraints: this ends the design's direct-write exception for the
other teams. The trigger stays only for billing's own flag-off path,
until A11.

Depends on: A7, A8, A9.

### A11. Remove the `subscription_changes_from_events` flag and its old path

Structural: removes billing's flag-off write path and, once A10 has
landed, the trigger. Behaviour is unchanged with the flag on, and every
behavioural story above keeps passing.

Acceptance:
- No code reads `subscription_changes_from_events`, and the flag's
  entry is marked retired.
- No trigger is defined on `subscriptions`.

Constraints: this lands only after a full month with the flag fully on
and no alert, and that month includes a finance month close (owner,
t111).

Depends on: A2, A10.

### A12. Remove the `charges_from_events` flag and its old path

Structural: removes the charge run's flag-off path. Behaviour is
unchanged with the flag on, and A3's scenarios keep passing.

Acceptance: no code reads `charges_from_events`, and the flag's entry
is marked retired.

Constraints: this lands only after a full month with the flag fully on
and no alert, and that month includes a finance month close (owner,
t111).

Depends on: A3.

---

## Stories, Epic B

### B1. Rebuild a month's revenue from billing's charges

Slice 1, the walking skeleton.

As a finance controller, I need a month's revenue from billing's
charges, spread over the days they pay for, so that I can compare it
with what was booked at close.

Out of scope:
- refunds and chargebacks (B2)
- months before go-live (B3)

Acceptance:

```gherkin
Scenario: a past month's recognised revenue is rebuilt
  Given subscription S on plan "Team"
  And a charge of 365.00 on S, made on 2025-01-15, for service from 2025-01-15 to 2026-01-14
  When the finance controller asks for the revenue of 2025-03
  Then the CSV has a line for S with revenue 31.00

Scenario Outline: a charge is split across months, the last month taking the leftover cents
  Given subscription S
  And a charge of <amount> on S for service from <from> to <to>
  When the finance controller asks for the revenue of <month>
  Then the CSV has a line for S with revenue <revenue>

  Examples:
    | amount | from       | to         | month   | revenue |
    | 20.00  | 2025-01-15 | 2025-02-14 | 2025-01 | 10.97   |
    | 20.00  | 2025-01-15 | 2025-02-14 | 2025-02 | 9.03    |
    | 10.00  | 2025-01-30 | 2025-02-01 | 2025-01 | 6.67    |
    | 10.00  | 2025-01-30 | 2025-02-01 | 2025-02 | 3.33    |
```

- A month with no revenue answers a CSV holding only the header line
  `subscription_id,revenue`.
- A month such as "2025-13" answers 400 `invalid_month`.
- The CSV holds no name, email or card reference.

Black-box: the epic's happy scenario.

Constraints:
- Days and months are counted in Europe/Stockholm.
- Amounts are decimals throughout.

Depends on: A3.

### B2. Take refunds and chargebacks off the months they cover

As a finance controller, I need a refund or chargeback taken off the
months whose service it covers, whenever it arrives, so that a
restated month matches the money actually kept.

Out of scope: corrections, which move revenue only through the refund
or extra charge that settles them (t109).

Acceptance:

```gherkin
Scenario Outline: a reversal reduces the months it covers
  Given subscription S
  And charge "ch_1" of 365.00 on S for service from 2025-01-15 to 2026-01-14
  And the processor reported <kind> "<id>" of <amount> on charge "ch_1" on 2025-06-02
  When the finance controller asks for the revenue of 2025-03
  Then the CSV has a line for S with revenue <revenue>

  Examples:
    | kind       | id   | amount | revenue |
    | refund     | re_1 | 365.00 | 0.00    |
    | refund     | re_2 | 36.50  | 27.90   |
    | chargeback | dp_1 | 365.00 | 0.00    |
```

Black-box: none.

Constraints: a reversal is spread over its charge's service period by
the same day count and rounding as the charge.

Depends on: A4, B1.

### B3. Rebuild months before go-live from the processor's records

As a finance controller, I need months from before go-live rebuilt from
the processor's charges and refunds, so that I can restate any month
the processor still holds.

Out of scope:
- months older than the processor holds (accepted, t138)
- resolving the charges reported for having no subscription id, which
  finance and the owner review by hand (owner, t153)

Acceptance:

```gherkin
Background:
  Given subscription S

Scenario: a past month is rebuilt from imported charges
  Given the processor holds charge "ch_a" of 366.00 for S, made 2024-01-15T11:00:00Z
  And the processor holds charge "ch_b" for S, made 2025-01-15T11:00:00Z
  And the operator has imported past charges from the processor
  When the finance controller asks for the revenue of 2024-03
  Then the CSV has a line for S with revenue 31.00

Scenario Outline: a charge's service starts on its Stockholm date
  Given the processor holds charge "ch_c" of 31.00 for S, made 2024-12-31T23:30:00Z
  And the processor holds charge "ch_d" for S, made 2025-02-01T11:00:00Z
  And the operator has imported past charges from the processor
  When the finance controller asks for the revenue of <month>
  Then the CSV <holds>

  Examples:
    | month   | holds                               |
    | 2024-12 | has no line for S                   |
    | 2025-01 | has a line for S with revenue 31.00 |

Scenario: an imported refund reduces the month
  Given the processor holds charge "ch_a" of 366.00 for S, made 2024-01-15T11:00:00Z
  And the processor holds charge "ch_b" for S, made 2025-01-15T11:00:00Z
  And the processor holds refund "re_a" of 366.00 on charge "ch_a"
  And the operator has imported past charges from the processor
  When the finance controller asks for the revenue of 2024-03
  Then the CSV has a line for S with revenue 0.00

Scenario: a charge with no subscription id is reported and the rest imported
  Given the processor holds charge "ch_x" of 50.00 with no subscription id in its metadata
  And the processor holds charge "ch_a" of 366.00 for S, made 2024-01-15T11:00:00Z
  And the processor holds charge "ch_b" for S, made 2025-01-15T11:00:00Z
  When the operator imports past charges from the processor
  Then the import reports "ch_x" as having no subscription id
  And billing holds imported charge "ch_a"

Scenario: a month whose charge the processor no longer holds is refused
  Given the processor holds charge "ch_a" of 366.00 for S, made 2024-01-15T11:00:00Z
  And the processor holds charge "ch_b" for S, made 2025-01-15T11:00:00Z
  And the operator has imported past charges from the processor
  And the processor no longer holds "ch_a"
  When the finance controller asks for the revenue of 2024-03
  Then the answer is 409 with error charges_missing listing "ch_a"
```

- After the import, the check lists every imported month whose total
  differs from the processor's statement for that month, and it lists
  none.
- A rerun of the import imports nothing billing already holds.

Black-box: none.

Constraints:
- The import changes nothing in the processor.
- An imported charge's event keeps only the processor's charge id, the
  subscription id and the service period.
- The import skips the usual tests by the owner's agreement (t147),
  and the check against the processor's statement is how its result
  is checked.

Depends on: B1. The refund scenario also needs B2.

Notes: the last charge before go-live ends its service on the day
before the subscription's first charge after go-live, or before its
current next charge date.

### B4. Erase a customer and keep their revenue for the books

As a finance controller, I need an erased customer's revenue kept
under an anonymous id, so that a restated month still includes it.

Out of scope:
- how support decides to raise an erasure
- erasure at the processor: billing deletes its own card reference,
  and the processor's own erasure stays with the processor (owner,
  t154)

Acceptance:

```gherkin
Background:
  Given customer C with name "Ada Berg", email "ada@example.com" and card reference "card_77"
  And subscription S of C on plan "Team"
  And C has changed S to plan "Team"
  And support agent A with id "agent-17"

Scenario: an erased customer's revenue stays in the month
  Given a charge of 365.00 on S, made on 2025-01-15, for service from 2025-01-15 to 2026-01-14
  And A has erased C through billing's erasure endpoint
  When the finance controller asks for the revenue of 2025-03
  Then the CSV has a line for S with revenue 31.00

Scenario: an erased customer's personal data is gone from billing
  When A erases C through billing's erasure endpoint
  Then no billing table holds "Ada Berg"
  And no billing table holds "ada@example.com"
  And no billing table holds "card_77"

Scenario: the history names an erased customer and keeps the erasure
  When A erases C through billing's erasure endpoint
  Then S's history names "erased customer" as who changed S to plan "Team"
  And S's history has an entry naming the erasure, made by support agent "agent-17"
```

- Erasing a customer billing doesn't hold answers 404
  `customer_not_found`.
- Erasing an already erased customer answers 200 and adds no entry.

Black-box: the epic's unhappy scenario (the first scenario).

Constraints:
- Erasure is a tombstone event that records what was removed, why and
  when, without the removed content.
- A reaction removes the personal data from stored events, and the
  projector removes it from current state.
- Amounts and dates stay under the subscription id.

Depends on: B1, A2.

---

## Dependencies

| Story | Depends on |
|---|---|
| A1 | — |
| A2 | A1 |
| A3 | A2 |
| A4 | A3 |
| A5 | A2 |
| A6 | A1 |
| A7 | A2 |
| A8 | A7 |
| A9 | A1 |
| A10 | A7, A8, A9 |
| A11 | A2, A10 |
| A12 | A3 |
| B1 | A3 |
| B2 | A4, B1 |
| B3 | B1 (its refund scenario also needs B2) |
| B4 | B1, A2 |

What can run in parallel:
- A1 lands first.
- A9 can run beside anything after A1.
- A1, A2, A3, A6, A7 and A8 all change the write path, so they run one
  after another.
- A5 needs only A2's plan id work and touches the projector's plan
  handling, so it runs after A2, not beside A3.
- After A3, the B stories run in their own lane on the revenue code,
  beside A4 to A8. B2 waits for A4.
- Every lane shares the migration numbering and the error shape fixed
  in the design.
