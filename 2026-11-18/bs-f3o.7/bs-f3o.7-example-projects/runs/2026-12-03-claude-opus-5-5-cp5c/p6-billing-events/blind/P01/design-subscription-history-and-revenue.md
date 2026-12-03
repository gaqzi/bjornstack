# Subscription history and month revenue

Two epics from one request, defined in one session with the owner.
Thread numbers (t1, t2, …) are the session's; every design choice below
says what was decided and who decided it: a strategy step
(`<strategy>#<id>`), a tenet section, the first prompt's words in quotes,
the owner's answer under a thread number, "the session's pick, owner
deferred" for an item the owner handed back, or "the session's pick" for
a builder's choice the owner may correct.

A story names another by its title.

---

## Shared by both epics

### Assumptions (facts only the code could confirm; t1: no code was readable in this session)

- Subscription changes (start, plan, price, status, next charge date,
  cancel) reach billing through its HTTP API, and billing's existing
  authentication decides who may call each endpoint.
- Billing has no events table and no feature-flag system today.
- The subscriptions row holds the plan by its name.
- Billing holds each customer's name, email and card reference, and
  today's erasure deletes them.
- Billing, invoicing and the support dashboard each connect to Postgres
  with their own database role, named `billing`, `invoicing` and
  `support_dashboard`.
- The nightly charge run charges every subscription whose next charge
  date is on or before the run's date, and is started by a Kubernetes
  CronJob calling an internal billing endpoint.
- Billing sends the decline email itself through an email service.
- The decline count is the number of declines in a row since the last
  successful charge; a successful charge sets a past_due subscription
  back to active.
- The processor lists refunds by date with billing's charge reference.
- The processor signs its webhooks.
- Schema changes are Flyway migrations.

### Out of scope (owner, t5)

- Any change to plan prices or to the rules that set the next charge
  date. The rename changes names only: Basic becomes Starter, Pro
  becomes Team, prices stay the same (t5).
- Reporting screens for finance: the revenue endpoint gives the figures,
  not a dashboard (t5).
- Any change to which customers can ask to be erased or how they ask;
  only what erasure removes from billing is in scope (t5).
- Recognised revenue spread over a service period; revenue here is the
  amount charged (t4).
- Months before go-live (t84).

### Shared contracts

Decided once here so parallel stories agree.

- **Stored change events** (`subscriptions`): `SubscriptionStarted`,
  `SubscriptionImported`, `PlanChanged`, `PriceChanged`,
  `StatusChanged`, `NextChargeDateChanged`, `ChangedDirectly` (written
  by the transition trigger), `CustomerErased` (the tombstone). Each
  carries its own id, the subscription id, the time billing stored it
  in UTC, and `by`: `customer`, `invoicing`, `support dashboard`,
  `billing`, `charge run`, `migration`, or for `ChangedDirectly` the
  writer's database role.
- **Plan events** (`plans`): `PlanRenamed`, keyed by a plan id that never
  changes (t109).
- **Charge events** (`charges`): `ChargeDue`, `ChargeSucceeded`,
  `ChargeDeclined`, `ChargeOutcomeUnknown`, `DeclineEmailSent`,
  `RefundRecorded`, `ChargeRunCompleted`. Charge and refund events carry
  an anonymous id, the plan id, the currency, the amount and the time,
  never a customer id (t106).
- **History entry** (`subscriptions.Change`), as the history endpoint
  returns it: `at` (UTC instant), `change` (`started`, `imported`,
  `plan changed`, `price changed`, `status changed`, `next charge date
  changed`), `from`, `to`, `by`. A plan shows as its name at the time,
  with today's name beside it when they differ, written
  `"Pro (now Team)"` (t108).
- **Month total** (`revenue.MonthTotal`): month (`yyyy-MM`, Stockholm
  calendar month), and one amount per currency.
- **Endpoints** (t127): `GET /subscriptions/{id}/history`,
  `GET /revenue/{yyyy-MM}`, `POST /customers/{id}/erasure`,
  `PUT /plans/{id}/name`, the refund webhook `POST /processor/refunds`,
  and the internal job endpoints the CronJobs call for the nightly
  charge run and the nightly refund lookup.
- **Refusal texts**: a month not answerable is refused with
  `"charged revenue is not available for <Month yyyy>: charges were not
  recorded for the whole month"`; a month not yet ended with
  `"<Month yyyy> has not ended in Stockholm time"`.
- **Schema migrations** are named by timestamp, not by sequence number
  (t128), so parallel stories don't collide.
- **Flags** live in one Postgres table (t65): `subscription_changes_from_events`
  and `charges_from_events` (t64).

---

## Architecture

The architecture phase ran because this work changes code (t7).

### Capabilities and packages

- t32: `subscriptions` owns each subscription and its kept changes —
  domain-first-packaging#identify-domains and "each customer's
  subscription is one row".
- t33: `charges` owns each charge and its outcome —
  domain-first-packaging#identify-domains and "Charges go to a card
  processor".
- t34: `revenue` owns a month's charged revenue —
  domain-first-packaging#identify-domains and "Finance can rebuild the
  revenue for any past month".
- t35: `plans` owns each plan's name over time —
  domain-first-packaging#identify-domains and "Plans are being renamed".
- t90: the erasure capability is named `erasure` — the session's pick,
  owner deferred (t76): it names what the customer asks for; not
  `anonymisation`, which names the technique, not the request.
- t36: the card processor's client sits inside `charges` and its types
  never leave it — domain-first-packaging#wrap-external-at-boundary.
- t37: a coordinating layer hands stored events to each capability's
  projector; no capability imports a sibling —
  domain-first-packaging#no-sibling-domain-imports.
- t38: top-level packages carry the capabilities' names —
  structure-is-intent#tree-shows-boundaries.
- t39: `subscriptions.Change` is the exported history entry —
  domain-first-packaging#exports-extend-package-name.
- t40: `revenue.MonthTotal` is the exported result for one month —
  domain-first-packaging#exports-extend-package-name.
- t41: everything else starts unexported —
  intentionally-public#default-unexported.

### Logic apart from collaborators

- t42: deciding the events a request produces and applying an event to
  current state are pure functions —
  compute-or-coordinate#logic-apart-from-collaborators.
- t43: picking the night's due subscriptions, a charge's month and a
  month's sum are pure functions given "now" and the data —
  compute-or-coordinate#logic-apart-from-collaborators.
- t44: each coordinator (API handlers, the projector runner, the nightly
  charge run, the refund lookup, the webhook handler) reads the clock
  once per piece of work and receives its store, clock and processor
  client set up — testing__unit#collaborators-received-set-up,
  time-in-tests#clock-in-coordination-only.

### Shared data and its owner

- t45: the subscriptions table is shared data needing one owner —
  boundary-communication#find-shared-data.
- t77 (owner): invoicing writes status; the dashboard writes status,
  price and next charge date; both follow the same rules billing
  applies, so billing owns this one set of data —
  boundary-communication#single-owner.
- t46: invoicing and the dashboard move their reads and writes onto
  billing's API — boundary-communication#remove-back-doors and t26
  (owner: both teams will change their code given a few weeks).
- t95: invoicing's status writes and the dashboard's status, price and
  next-charge-date writes become billing API requests, each stored as a
  change naming its caller — t77.
- t47: the subscriptions table keeps its columns and their meaning until
  both teams have moved — grow-dont-break#add-new-alongside-old.
- t28: invoicing and the dashboard each give billing their contract
  tests, which run in billing's suite and block a change that would break
  them — testing__contract#collect-consumer-contracts and t26.

### Events, replay and outside effects

- t48: billing gets one events table and one in-process loop of its own,
  no general event framework —
  earned-abstraction#keep-duplication-under-three.
- t49: a change request is checked, its event stored, the event applied
  to the table, then the caller answered —
  design-for-replay#act-only-after-stored.
- t50: only the projector applying stored events writes the
  subscriptions table — design-for-replay#state-only-from-projectors.
- t51: the API answers a change only once the projector's checkpoint has
  passed its event — tenets/design-for-replay.md, Terms ("Lag").
  This rule has no id there.
- t91: until direct access is refused, a Postgres trigger stores each
  write to the subscriptions table that the projector did not make as a
  `ChangedDirectly` change naming the writer's database role — the
  session's pick, owner deferred (t78): the only option that keeps every
  change, including billing's own writes while a flag is off.
  This is an exception to design-for-replay#state-only-from-projectors:
  the table is written before its event. Following the rule would cost
  weeks of missing history (point 1) or holding billing's switch until
  both teams move; the exception buys complete history from day one and
  a safe flag-off path. It ends when the story "Refuse direct access to
  the subscriptions table once both teams use billing" lands.
  practicality-beats-purity#self-approved-deviation: signed off by the
  owner (t132) until direct access is refused.
- t52: the nightly run stores a `ChargeDue` per subscription and due date
  before anything calls the processor —
  design-for-replay#act-only-after-stored.
- t53: the store refuses a second `ChargeDue` for the same subscription
  and due date — design-for-replay#outside-effect-once-per-event.
- t99: a charge's idempotency key is the `ChargeDue` event's id plus the
  reaction's name — t79 (owner: the processor accepts an idempotency
  key).
- t100: before retrying a charge whose outcome is unknown, the reaction
  looks it up by billing's reference — t25 (owner: "No customer is ever
  charged twice").
- t92: timeouts, connection errors and processor server errors are
  retried with the same key until the night's run ends, then left for
  the next night's run — the session's pick, owner deferred (t80): the
  key makes each retry safe.
- t80 (owner): a decline is permanent.
- t54: each processor outcome is stored as its own event before the next
  charge date moves — design-for-replay#act-only-after-stored.
- t96: a decline is stored as `ChargeDeclined`, then the subscription is
  projected past_due with a retry three days later — t80.
- t97: the third decline in a row stores a cancellation — t80.
- t98: the decline email is a reaction that records each email sent and
  skips one already recorded —
  design-for-replay#outside-effect-once-per-event.
  A crash between sending and recording can send one email twice; this
  is accepted, as the tenet's "Outside work that cannot be undone" says.
- t55: rebuilding the table or the revenue runs projectors only, never
  the charge reaction — design-for-replay#outside-effect-once-per-event.
- t56: a stored event is never edited; erasure removes events only
  through a tombstone — design-for-replay#events-unedited-tombstone-removal.

### Refund webhook (an input from a system billing does not own)

- t81 (owner): support refunds from the dashboard, which calls the
  processor; the processor sends billing a webhook per refund.
- t119 (owner): billing answers the webhook with success only after the
  `RefundRecorded` event is stored. Order: check the webhook, store the
  event, answer success. The processor retries unanswered webhooks with
  backoff for up to three days.
- t120 (owner): no copy; the processor keeps each refund findable by its
  id. The event keeps only the refund id, the anonymous id, the amount
  and the currency.
- t121 (owner) losses:
  - (a) accepted: a refund reversed or deleted at the processor after
    billing stored it stands in the month's figure until a new webhook
    arrives.
  - (b) accepted: the processor expires old refund records under its own
    retention rules.
  - (c) accepted: a refund gone at the processor before a rebuild loses
    nothing, since a rebuild reads only billing's events.
  - (d) not accepted: a nightly lookup of recent refunds by billing's
    reference stores any refund whose webhook never arrived.
- t102: the webhook's acted-on fields are checked before its event is
  stored — scrub-on-entry#validate-at-boundary.
- t103: a webhook is refused unless the processor's signature checks out
  — the session's pick: forged refunds would falsify revenue.
- t104: a webhook whose refund id is already stored stores nothing new —
  tenets/design-for-replay.md, Terms ("Unique values").
  This rule has no id there.
- t130: a refund of a charge billing has no record of, such as one made
  before go-live, still counts in the month billing stores it, with no
  plan — t23 (owner: refunds count in the month the refund is made).
- t131: the nightly refund lookup covers refunds made in the last three
  days — the session's pick: matches the processor's retry window.
- t124–t131 were confirmed by the owner in t132.

### Erasure

- t93: an erasure request is a call to billing's API, answered with a
  confirmation once the tombstone is stored and applied — the session's
  pick, owner deferred (t82: handled once the personal data is gone and
  the requester gets a confirmation).
- t83 (owner): name, email and card reference must go; amounts and dates
  stay under an anonymous id; plan and currency may stay.
- t105: name, email and card reference are kept only where a tombstone
  removes them — t83.
- t106: charge and refund events carry the anonymous id, plan, currency,
  amount and time, never a customer id — t83.
- t107: the tombstone removes the link from the customer to the anonymous
  id, so erasure leaves a month's revenue unchanged — t83.
- t122 (owner): the erased customer's subscription change events are
  removed too.

### Plan rename

- t109: a rename is one `PlanRenamed` event keyed by a plan id that never
  changes — "The plan rename does not break the history of what a
  customer was on".
- t108: a change made before the rename shows the plan's name at the
  time with today's name beside it, as `"Pro (now Team)"` — t85 (owner).
- t85 (owner): prices are unchanged by the rename.

### Clock and zone

- t16 / t3 (owner): which month a charge or refund falls in is computed
  in `Europe/Stockholm`, because finance closes each month in Stockholm
  time — utc-computation#utc-unless-one-zone-matters.
- t86 (owner): a charge's month is decided by when billing stores the
  success.
- t101: a refund's month is decided by when billing stores the refund —
  t86.
- t87 (owner): no processor offset is kept.
- t57: a subscription change's time is billing's clock when the event is
  stored, in UTC — utc-computation#convert-to-utc-on-entry.
- t58: the next charge date stays a calendar date with no time —
  utc-computation.md, MISAPPLICATIONS. This rule has no id there.
- t59: which date the nightly run treats as today is unchanged — t5.
- t60: month assignment is unit-tested with instants that fall in
  different months east and west of Stockholm —
  utc-computation#test-east-and-west.

### Revenue answers

- t29: finance reads a month from an endpoint on billing's HTTP API —
  t8; not a command-line job, which needs cluster access.
- t27: one total per currency, never summed across currencies — the
  session's pick, owner deferred (t22).
- t23 (owner): refunds count, as negative amounts, in the month they are
  made; a closed month must not change.
- t123 (owner): a month before go-live is refused.
- t124: a month is answered only when every nightly run in it charged
  with `charges_from_events` on for every subscription; otherwise it is
  refused like a month before go-live — t123; not a partial total,
  which the ledger would take as complete.
- t125: a month not yet ended in Stockholm time is refused — "rebuild
  the revenue for any past month".

### Rollout, stopping and flags

- t61: writing subscription changes through stored events sits behind
  `subscription_changes_from_events` — flag-your-changes#decide-what-needs-flag.
- t62: charging from stored events sits behind `charges_from_events` —
  flag-your-changes#decide-what-needs-flag (each independent behaviour
  change is its own flag).
- t63: the history, revenue, erasure, rename and webhook endpoints carry
  no flag — flag-your-changes#decide-what-needs-flag (new endpoints are
  opt-in).
- t64: both are rollout flags with their removal condition in code —
  flag-your-changes#name-and-classify-flag.
- t65: flags live in a Postgres table read once per piece of work — the
  session's pick: no new infrastructure.
- t66: each flag is turned on for a share of subscriptions by id and
  widened while the signals stay healthy —
  flag-your-changes#activate-progressively.
- t67: each flag's removal, with its off path, is its own change once
  fully on — flag-your-changes#remove-rollout-flags.
- t68: with a flag off, billing writes the table directly as today, so
  every next charge date stays current and stopping leaves billing
  correct — "customers' billing stays correct when I do". With t91's
  trigger, those writes are still kept in the history.
- t69: any move of existing code lands as its own structural change
  before the behaviour that needs it —
  many-more-much-smaller-steps#mixed-structural-behavioral.
- Order of turning on, from many-more-much-smaller-steps#shared-rollback-fate:
  `subscription_changes_from_events` is widened only after the story
  "Start the history of every existing subscription" has run;
  `charges_from_events` is turned on only after "Handle a declined charge
  as billing does today" has landed.

### Failure signals

- t70: an alert fires when the projector's checkpoint falls behind the
  newest stored event — dont-fly-blind#no-failure-signals.
- t71: a nightly check rebuilds the table from stored events into a fresh
  copy and alerts on any row that differs —
  dont-fly-blind#no-failure-signals.
- t72: an alert fires when one subscription has two `ChargeSucceeded`
  for one due date — dont-fly-blind#no-failure-signals.
- t73: the charge run's health signal is the share of due subscriptions
  with a stored outcome by morning — dont-fly-blind#vanity-metrics; not
  calls made, which is activity, not health.

### Design record

- t74: the feature's reasoning is kept once, in this file's design
  sections — say-it-once#feature-reasoning-in-design-doc.
- t94: this file is `subscription-history-and-revenue.md` in the working
  directory — the session's pick, owner deferred (t89): it names both
  epics, and there is no repository here.

### The one-off migration (t88, owner)

Each skip is recorded under practicality-beats-purity#undocumented-deviation.

- t110: no black-box or unit tests. Following the rule would cost a test
  harness for code that runs once; skipping it saves that time. Checked
  instead by comparing every old row with its `SubscriptionImported`
  event and with the table rebuilt from stored events.
- t111: the script may mix logic and coordination. Following
  compute-or-coordinate would cost a split nobody reuses; skipping it
  keeps the script short. Checked by the same comparison.
- t112: records are stored in batches, each in its own transaction, and a
  rerun skips imported rows, instead of one write for every record
  (tenets/design-for-replay.md, "Many records at once"). One write for
  400,000 rows would hold locks for the whole run; batches keep billing
  serving. Checked by the comparison reporting every row imported once.
- t113 (kept, not skipped): each row is locked while its import event is
  stored, so a write running at the same time lands after it.

### Testing

- t8: black-box tests enter through billing's HTTP API —
  testing__black-box-integration#enter-through-public-interface.
- t9: Postgres runs for real —
  testing__black-box-integration#real-inside-stub-outside.
- t10: the card processor is stubbed, and so is the email service the
  decline email goes through —
  testing__black-box-integration#real-inside-stub-outside.
- t11: the processor gets consumer-side contract tests covering only the
  calls billing makes (charge with idempotency key, look up a charge by
  reference, list refunds) — testing__contract#identify-what-you-use.
- t12: no compliance suite — compliance-test-suites index skip: one
  implementation, the stub only answers and records.
- t13: E2E tests are in Kotlin — "It is written in Kotlin with Spring and
  Postgres".
- t14: unit tests are Kotlin on JUnit 5 — the session's pick: Spring
  Boot's default runner.
- t15: black-box tests start Postgres in Testcontainers — the session's
  pick: real Postgres, fresh per run.
- t19: month assignment, summing, picking due subscriptions, the decline
  count and deciding events are unit-tested, not through the API —
  testing#push-tests-down, testing#layer-by-what-you-verify.
- t17: decisions on the time (which month, which subscriptions are due,
  the retry date, whether a month has ended) are unit-tested with "now"
  and the other times passed in as data — time-in-tests#how-tests-get-times.
- t18: black-box tests use stored data dated years before any run date,
  written before the service starts — time-in-tests#fixed-times-far-from-boundaries.
- Black-box budget: one happy and one unhappy path per boundary —
  testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy.

### First-slice decisions

- t75: no slice 0 — thin-vertical-slice#needs-slice-zero.
  The events table and flags live in the Postgres billing already runs,
  and the nightly run already exists (t25).
- t114: Epic A is cut by the parts the prompt names: billing's own
  changes, invoicing's and the dashboard's changes, the existing
  subscriptions, the rename and erasure —
  thin-vertical-slice#one-slice-not-split.
- t115: Epic A's slice 1 is cut by layer behind
  `subscription_changes_from_events` into 1a and 1b —
  thin-vertical-slice#one-slice-not-split.
  About 400 changed lines uncut, against about 250 for code that decides
  charges.
- t116: price, status and next-charge-date changes form their own slice
  after slice 1, cut by coverage — thin-vertical-slice#one-slice-not-split.
  All fields in slice 1 would be about 550 changed lines, against about
  250.
- t117: Epic B is cut into charges, declines and refunds —
  thin-vertical-slice#one-slice-not-split; t121(d) adds the missed
  refund as a second trigger of refunds.
- t118: Epic B's slice 1 is cut by layer behind `charges_from_events`
  into 1a and 1b — thin-vertical-slice#one-slice-not-split.
  About 500 changed lines uncut, against about 250.

Slice marks:

| Story | Slice | Mark |
|---|---|---|
| Keep each plan change billing makes as a stored change | A 1a | horizontal |
| Show support what happened to a subscription | A 1b | vertical (shows use) |
| Keep every other change billing makes | A 2 | vertical |
| Keep the changes invoicing and the dashboard write directly | A 3 | vertical |
| Let invoicing and the dashboard change a subscription through billing | A 4 | vertical |
| Let invoicing and the dashboard read a subscription through billing | A 5 | vertical |
| Refuse direct access to the subscriptions table once both teams use billing | A 6 | vertical |
| Start the history of every existing subscription | A 7 | vertical |
| Show what a customer was on before the plan rename | A 8 | vertical |
| Erase a customer while their charges still count | A 9 | vertical |
| Charge each due subscription once from stored charges | B 1a | horizontal |
| Give finance a month's charged revenue | B 1b | vertical (shows use) |
| Handle a declined charge as billing does today | B 2 | vertical |
| Count a refund in the month it is made | B 3 | vertical |
| Catch a refund whose webhook never arrived | B 4 | vertical |

---

# Epic A: Support sees what happened to a subscription

As a support agent, I need every change to a subscription kept with when
it happened and what caused it, so that I can tell a customer what
happened to their subscription. (t2)

Out of scope: see "Out of scope" above; also a plan rename is not itself
an entry in any subscription's history.

## Verification

- Entry points: billing's HTTP API (changes and the history endpoint);
  the database itself, where invoicing and the dashboard write directly
  until they move (t91).
- Observed: the history endpoint's response; the stored events in
  Postgres where a story says "stored".
- Stubbed: nothing at this epic's boundaries (t9).
- What support does next with each history entry: reads it to the
  customer; no further action in billing (t20).
- Happy path (t30, owner-approved):

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan "Team" at price 20.00
  And subscription_changes_from_events is on for S1
  When the customer changes S1 to plan "Starter"
  Then S1's history ends with an entry: plan changed from "Team" to "Starter", by customer
```

- Unhappy path (t24, owner): a change written directly by invoicing is
  kept, not lost.

```gherkin
Scenario: a status invoicing writes directly is kept in the history
  Given subscription S1 with status active
  When invoicing sets S1's status to unpaid directly in the subscriptions table
  Then S1's history ends with an entry: status changed from active to unpaid, by invoicing
```

---

## Keep each plan change billing makes as a stored change

Slice 1a of Epic A, horizontal, behind `subscription_changes_from_events`.

As a support agent, I need each plan change kept as it is made, so that I
can tell a customer what happened to their subscription.

Out of scope: showing the history (the next story); other kinds of change.

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan "Team" at price 20.00

Scenario: with the flag on, a plan change is stored, then applied
  Given subscription_changes_from_events is on for S1
  When the customer changes S1 to plan "Starter"
  Then the stored changes for S1 end with plan changed from "Team" to "Starter", by customer
  And S1 reads plan "Starter" through billing's API

Scenario: with the flag off, a plan change is applied as today
  Given subscription_changes_from_events is off for S1
  When the customer changes S1 to plan "Starter"
  Then S1 reads plan "Starter" through billing's API
```

- An alert fires when the projector's checkpoint falls behind the newest
  stored change.
- A nightly check rebuilds the subscriptions table from stored changes
  into a fresh copy and alerts on each row that differs, for every
  subscription whose stored changes start with `SubscriptionStarted` or
  `SubscriptionImported`.

Black-box: none.

Constraints:
- With the flag on, the change is stored, then applied by the projector,
  then answered once the checkpoint passes it, and nothing else writes
  the table on that path.
- The flag is read once per request, and its removal condition sits
  beside it in code.

Notes:
- This story introduces the events table, the projector and its
  checkpoint, and the flags table.

---

## Show support what happened to a subscription

Slice 1b of Epic A, the walking skeleton's visible end.

As a support agent, I need a subscription's kept changes listed oldest
first, so that I can tell a customer what happened to their subscription.

Out of scope: who may read the history beyond billing's existing API
authentication.

Acceptance:

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan "Team" at price 20.00
  And subscription_changes_from_events is on for S1
  When the customer changes S1 to plan "Starter"
  Then S1's history ends with an entry: plan changed from "Team" to "Starter", by customer

Scenario: two changes are listed oldest first
  Given subscription S1 on plan "Team" at price 20.00
  And subscription_changes_from_events is on for S1
  And the customer changed S1 to plan "Starter"
  When the customer changes S1 to plan "Team"
  Then S1's history's last two entries are plan changed from "Team" to "Starter", then plan changed from "Starter" to "Team"
```

- An unknown subscription id returns 404.

Black-box: the epic's happy path, the plan change kept in the history.

Depends on: Keep each plan change billing makes as a stored change.

---

## Keep every other change billing makes

Slice 2 of Epic A, vertical, cut by coverage.

As a support agent, I need every change billing's API makes kept, so that
I can tell a customer what happened to their subscription.

Out of scope: changes invoicing and the dashboard make; the charge run's
changes (Epic B).

Acceptance:

```gherkin
Background:
  Given subscription_changes_from_events is on

Scenario Outline: a change to <field> made through billing's API is kept
  Given subscription S1 with <field> <from>
  When the customer changes S1's <field> to <to> through billing's API
  Then S1's history ends with an entry: <field> changed from <from> to <to>, by customer

  Examples:
    | field            | from       | to         |
    | price            | 20.00      | 15.00      |
    | status           | active     | cancelled  |
    | next charge date | 2030-05-01 | 2030-06-01 |

Scenario: a new subscription starts its history
  When the customer starts subscription S2 on plan "Starter" at price 10.00
  Then S2's history holds one entry: started on plan "Starter" at price 10.00, by customer
```

Black-box: none.

Constraints:
- Each change is refused or accepted by billing's existing rules for that
  field, unchanged.

Depends on: Keep each plan change billing makes as a stored change.

---

## Keep the changes invoicing and the dashboard write directly

Slice 3 of Epic A, vertical. Transitional: removed by "Refuse direct
access to the subscriptions table once both teams use billing".

As a support agent, I need changes written straight into the
subscriptions table kept too, so that I can tell a customer what happened
to their subscription.

Out of scope: moving invoicing and the dashboard onto billing's API.

Acceptance:

```gherkin
Scenario: a status invoicing writes directly is kept in the history
  Given subscription S1 with status active
  When invoicing sets S1's status to unpaid directly in the subscriptions table
  Then S1's history ends with an entry: status changed from active to unpaid, by invoicing

Scenario Outline: a change the dashboard writes directly is kept
  Given subscription S1 with <field> <from>
  When the support dashboard sets S1's <field> to <to> directly in the subscriptions table
  Then S1's history ends with an entry: <field> changed from <from> to <to>, by support dashboard

  Examples:
    | field            | from       | to         |
    | status           | past_due   | active     |
    | price            | 20.00      | 15.00      |
    | next charge date | 2030-05-01 | 2030-05-15 |

Scenario: a change billing applies from a stored change is kept once
  Given subscription S1 on plan "Team"
  And subscription_changes_from_events is on for S1
  When the customer changes S1 to plan "Starter"
  Then S1's history holds exactly one entry of plan changed from "Team" to "Starter"

Scenario: a change billing writes with its flag off is kept
  Given subscription S1 on plan "Team"
  And subscription_changes_from_events is off for S1
  When the customer changes S1 to plan "Starter"
  Then S1's history ends with an entry: plan changed from "Team" to "Starter", by billing
```

Black-box: the epic's unhappy path, the status invoicing writes directly.

Constraints:
- The trigger stores the change in the same transaction as the write, and
  skips writes the projector marks as its own.
- The trigger is the exception recorded under t91, signed off by the
  owner (t132), and lives only until direct access is refused.

Depends on: Keep every other change billing makes.

---

## Let invoicing and the dashboard change a subscription through billing

Slice 4 of Epic A, vertical.

As a support agent, I need changes from invoicing and the dashboard kept
with who made them, so that I can tell a customer what happened to their
subscription.

Out of scope: changing invoicing's or the dashboard's code; their teams
do that (t26).

Acceptance:

```gherkin
Background:
  Given subscription_changes_from_events is on

Scenario Outline: <caller> changes <field> through billing's API
  Given subscription S1 with <field> <from>
  When <caller> changes S1's <field> to <to> through billing's API
  Then S1's history ends with an entry: <field> changed from <from> to <to>, by <caller>

  Examples:
    | caller            | field            | from       | to         |
    | invoicing         | status           | active     | unpaid     |
    | invoicing         | status           | unpaid     | cancelled  |
    | support dashboard | status           | past_due   | active     |
    | support dashboard | price            | 20.00      | 15.00      |
    | support dashboard | next charge date | 2030-05-01 | 2030-05-15 |
```

- Invoicing's and the dashboard's contract tests run in billing's build,
  and a failing one blocks the merge.

Black-box: none.

Constraints:
- These requests are refused or accepted by the same rules billing
  applies to its own changes of the same field (t77).

Depends on: Keep every other change billing makes.

---

## Let invoicing and the dashboard read a subscription through billing

Slice 5 of Epic A, vertical.

As the invoicing or support dashboard team, I need a subscription's
current state from billing's API, so that our service keeps working once
the table is closed to us.

Out of scope: history through this endpoint (it has its own).

Acceptance:
- `GET /subscriptions/{id}` returns the plan, price, status and next
  charge date the subscriptions table holds for it.
- An unknown subscription id returns 404.
- Invoicing's and the dashboard's contract tests for this read run in
  billing's build, and a failing one blocks the merge.

Black-box: none.

Depends on: Keep every other change billing makes.

---

## Refuse direct access to the subscriptions table once both teams use billing

Slice 6 of Epic A, vertical.

As a support agent, I need every change to come through billing, so that
no change can skip the history.

Out of scope: when both teams release; this story lands after they both
have.

Acceptance:

```gherkin
Scenario: invoicing's direct write is refused
  Given subscription S1 with status active
  When invoicing sets S1's status to unpaid directly in the subscriptions table
  Then the database refuses the write
  And S1 reads status active through billing's API

Scenario: the dashboard's direct read is refused
  Given subscription S1 with status active
  When the support dashboard reads S1 directly from the subscriptions table
  Then the database refuses the read
```

- The trigger from "Keep the changes invoicing and the dashboard write
  directly" is gone, and the t91 exception is marked closed in this
  file's design.

Black-box: none.

Depends on: Keep the changes invoicing and the dashboard write directly;
Let invoicing and the dashboard change a subscription through billing;
Let invoicing and the dashboard read a subscription through billing.

Notes:
- Lands only once both teams confirm their services no longer use the
  table.

---

## Start the history of every existing subscription

Slice 7 of Epic A, vertical. One-off migration (t88).

As a support agent, I need each existing subscription's history to start
from what it held when imported, so that I can tell its customer what has
happened since.

Out of scope: anything before the import; billing kept no history (t84).

Acceptance:
- Every existing subscription has exactly one "subscription imported"
  stored change, holding the plan, price, status and next charge date its
  row held when imported, by migration.
- A rerun stores no second import for any subscription.
- A comparison of every old row with its import and with the table
  rebuilt from stored changes reports no difference.
- An imported subscription's history begins with an entry: imported,
  with its plan, price, status and next charge date, by migration.

Black-box: none (t110).

Constraints:
- Each row is locked while its import is stored, so a write running at
  the same time lands after it (t113).
- Rows are imported in batches, each in its own transaction (t112).

Depends on: Keep the changes invoicing and the dashboard write directly.

Notes:
- The tests and the compute/coordinate split it skips are recorded under
  "The one-off migration" in the design (t110, t111).

---

## Show what a customer was on before the plan rename

Slice 8 of Epic A, vertical.

As a support agent, I need a change from before the rename shown with
both names, so that I can tell a customer what they were on.

Out of scope: the rename as an entry in a subscription's history; any
price change (t85).

Acceptance:

```gherkin
Scenario: a change made before the rename shows both names
  Given subscription S1 changed from plan "Basic" to plan "Pro"
  And an operator renamed plan "Basic" to "Starter"
  And an operator renamed plan "Pro" to "Team"
  When support reads S1's history
  Then its last entry reads plan changed from "Basic (now Starter)" to "Pro (now Team)"

Scenario: a renamed plan keeps its price
  Given subscription S1 on plan "Pro" at price 20.00
  When an operator renames plan "Pro" to "Team"
  Then S1 reads plan "Team" through billing's API
  And S1 reads price 20.00 through billing's API

Scenario: a change after the rename shows only the new names
  Given an operator renamed plan "Pro" to "Team"
  And an operator renamed plan "Basic" to "Starter"
  And subscription S1 on plan "Team"
  When the customer changes S1 to plan "Starter"
  Then S1's history ends with an entry: plan changed from "Team" to "Starter", by customer
```

Black-box: none.

Depends on: Show support what happened to a subscription.

Notes:
- The rename enters through `PUT /plans/{id}/name`.

---

## Erase a customer while their charges still count

Slice 9 of Epic A, vertical.

As a customer who asked to be erased, I need my name, email and card
reference gone from billing, so that billing no longer holds who I am.

Out of scope: who may ask for erasure and how (t5).

Acceptance:

```gherkin
Background:
  Given customer K1 with name "Kim Example", email "k1@example.com" and card reference "card_k1_0001"
  And subscription S1 of K1 on plan "Team" at price 20.00
  And a charge of 20.00 to S1 succeeded at 2019-03-15T10:00:00Z
  And charges were recorded from stored events every night of March 2019

Scenario: an erased customer is gone and their charge still counts
  When the privacy team asks billing to erase K1
  Then the response confirms K1 is erased
  And nothing billing stores holds "Kim Example"
  And nothing billing stores holds "k1@example.com"
  And nothing billing stores holds "card_k1_0001"
  And S1's history is not found
  And a charge of 20.00 at 2019-03-15T10:00:00Z on plan "Team" is stored under an anonymous id that leads to no customer
  And the charged revenue for March 2019 holds 20.00

Scenario: a refund for an erased customer's charge still counts
  Given the privacy team had billing erase K1
  When the processor sends a refund of 5.00 of S1's charge of 2019-03-15
  Then a refund of 5.00 is stored under that charge's anonymous id
  And nothing billing stores holds "k1@example.com"
```

- The tombstone records K1's erasure, its reason and its time, without
  the removed content.

Black-box: both scenarios, the erasure boundary's pair.

Constraints:
- The tombstone removes K1's name, email and card reference, the link
  from K1 to the anonymous id, and S1's change events; charge and refund
  events keep the anonymous id, plan, currency, amount and time (t105,
  t106, t107, t122).

Depends on: Show support what happened to a subscription; Give finance a
month's charged revenue; Count a refund in the month it is made.

---

# Epic B: Finance closes the month

As a finance analyst, I need the charged revenue for any past month
rebuilt from the kept subscription changes, so that I can close the books
for that month. (t3)

Out of scope: see "Out of scope" above.

## Verification

- Entry points: billing's revenue endpoint; the internal endpoint the
  nightly charge run's CronJob calls; the refund webhook; the internal
  endpoint the nightly refund lookup's CronJob calls.
- Observed: the revenue endpoint's response; the stored charge and refund
  events in Postgres; the charge requests the processor stub received;
  billing's API reading a subscription.
- Stubbed: the card processor and the email service (t10).
- What finance does next with a month's figure: enters it into the
  general ledger to close the month (t21).
- Happy path (t31, owner-approved; the coverage Given was added after
  t124):

```gherkin
Scenario: a past month's charged revenue is rebuilt
  Given charges were recorded from stored events every night from 2019-03-01 to 2019-04-30
  And a charge of 20.00 to subscription S1 succeeded at 2019-03-15T10:00:00Z
  And a charge of 30.00 to subscription S2 succeeded at 2019-03-20T10:00:00Z
  And a charge of 40.00 to subscription S1 succeeded at 2019-04-15T10:00:00Z
  When the finance analyst asks for the charged revenue for March 2019, the calendar month in Stockholm time
  Then the response holds 50.00 for March 2019
```

- Unhappy path (t25, owner): a charge retried after a timeout is charged
  once.

```gherkin
Scenario: a charge whose first attempt timed out is charged once
  Given subscription S1 on a monthly plan at price 20.00 with next charge date 2019-03-15
  And charges_from_events is on for S1
  And the processor does not answer S1's first charge request in time
  When the nightly charge run runs
  Then every charge request for S1 the processor received carries the same idempotency key
  And one charge of 20.00 to S1 is stored as succeeded
```

---

## Charge each due subscription once from stored charges

Slice 1a of Epic B, horizontal, behind `charges_from_events`.

As a finance analyst, I need each charge's outcome kept as it happens, so
that I can close the books for that month.

Out of scope: declines (their own story); the revenue endpoint.

Acceptance:

```gherkin
Background:
  Given subscription S1 on a monthly plan at price 20.00 with next charge date 2019-03-15

Scenario: a due subscription is charged and its outcome kept
  Given charges_from_events is on for S1
  When the nightly charge run runs
  Then the processor receives one charge request of 20.00 for S1
  And one charge of 20.00 to S1 is stored as succeeded

Scenario: a charge whose first attempt timed out is charged once
  Given charges_from_events is on for S1
  And the processor does not answer S1's first charge request in time
  When the nightly charge run runs
  Then every charge request for S1 the processor received carries the same idempotency key
  And one charge of 20.00 to S1 is stored as succeeded

Scenario: an outcome still unknown at the run's end is looked up the next night
  Given charges_from_events is on for S1
  And S1's charge outcome was unknown when the previous night's run ended
  And the processor holds a successful charge of 20.00 under billing's reference for that charge
  When the nightly charge run runs
  Then the processor receives no new charge request for S1
  And one charge of 20.00 to S1 is stored as succeeded

Scenario: turning the flag off after a charge does not charge again
  Given charges_from_events was on for S1 when the previous night's run charged it
  And charges_from_events is now off for S1
  When the nightly charge run runs
  Then the processor receives no charge request for S1

Scenario: turning the flag off while a charge's outcome is unknown neither loses nor repeats it
  Given charges_from_events was on for S1 when the previous night's run left its charge outcome unknown
  And the processor holds a successful charge of 20.00 under billing's reference for that charge
  And charges_from_events is now off for S1
  When the nightly charge run runs
  Then the processor receives no new charge request for S1
  And one charge of 20.00 to S1 is stored as succeeded

Scenario: with the flag off, a due subscription is charged as today
  Given charges_from_events is off for S1
  When the nightly charge run runs
  Then the processor receives one charge request of 20.00 for S1
```

- An alert fires when one subscription has two stored successful charges
  for one due date.
- The charge run reports the share of due subscriptions with a stored
  outcome by morning.
- The processor's contract tests cover a charge with an idempotency key,
  a repeated key answered with the first result, and a lookup by
  billing's reference.

Black-box: the epic's unhappy path, the timed-out first attempt.

Constraints:
- `ChargeDue` is stored before any call to the processor, and the store
  refuses a second one for the same subscription and due date, so two
  runs at once cannot both charge (t52, t53).
- Only timeouts, connection errors and processor server errors are
  retried, with the same key, until the run ends (t92).
- A rebuild runs projectors only and never this reaction (t55).
- Each night's run stores `ChargeRunCompleted` with the share of
  subscriptions `charges_from_events` was on for.

Depends on: Keep every other change billing makes.

---

## Give finance a month's charged revenue

Slice 1b of Epic B, vertical, the walking skeleton's visible end.

As a finance analyst, I need a past month's charged revenue per currency,
so that I can close the books for that month.

Out of scope: months before go-live (t84); recognised revenue (t4).

Acceptance:

```gherkin
Background:
  Given charges were recorded from stored events every night from 2019-01-01 to 2019-05-31

Scenario: a past month's charged revenue is rebuilt
  Given a charge of 20.00 to subscription S1 succeeded at 2019-03-15T10:00:00Z
  And a charge of 30.00 to subscription S2 succeeded at 2019-03-20T10:00:00Z
  And a charge of 40.00 to subscription S1 succeeded at 2019-04-15T10:00:00Z
  When the finance analyst asks for the charged revenue for March 2019, the calendar month in Stockholm time
  Then the response holds 50.00 for March 2019

Scenario Outline: a charge near a month's edge counts in its Stockholm month
  Given a charge of 20.00 to subscription S1 succeeded at <stored at>
  When the finance analyst asks for the charged revenue for <month>
  Then the response holds <total> for <month>

  Examples:
    | stored at            | month         | total |
    | 2019-02-28T23:30:00Z | March 2019    | 20.00 |
    | 2019-02-28T23:30:00Z | February 2019 | 0.00  |
    | 2019-03-31T21:30:00Z | March 2019    | 20.00 |
    | 2019-03-31T22:30:00Z | March 2019    | 0.00  |
    | 2019-03-31T22:30:00Z | April 2019    | 20.00 |

Scenario: each currency has its own total
  Given a charge of 20.00 in currency C1 to subscription S1 succeeded at 2019-03-15T10:00:00Z
  And a charge of 30.00 in currency C2 to subscription S2 succeeded at 2019-03-20T10:00:00Z
  When the finance analyst asks for the charged revenue for March 2019
  Then the response holds 20.00 in C1 for March 2019
  And the response holds 30.00 in C2 for March 2019

Scenario Outline: a month whose charges were not all recorded is refused
  When the finance analyst asks for the charged revenue for <month>
  Then the response is refused with "charged revenue is not available for <month>: charges were not recorded for the whole month"

  Examples:
    | month         |
    | December 2018 |
    | June 2019     |

Scenario: a month not yet ended is refused
  Given it is 2030-03-31T21:00:00Z
  When the finance analyst asks for the charged revenue for March 2030
  Then the response is refused with "March 2030 has not ended in Stockholm time"
```

Black-box: the epic's happy path, the March 2019 rebuild.

Constraints:
- A month is answered only when every night's `ChargeRunCompleted` in it
  shows `charges_from_events` on for every subscription (t124).

Depends on: Charge each due subscription once from stored charges.

---

## Handle a declined charge as billing does today

Slice 2 of Epic B, vertical.

As a finance analyst, I need a declined charge kept as declined and
retried as today, so that I can close the books for that month.

Out of scope: changing the decline rules (t80, t5).

Acceptance:

```gherkin
Background:
  Given subscription S1 on a monthly plan at price 20.00 with next charge date 2030-03-15
  And charges_from_events is on for S1

Scenario: a first decline marks past_due and retries three days later
  Given the processor declines S1's charge
  When the nightly charge run for 2030-03-15 runs
  Then S1 reads status past_due
  And S1 reads next charge date 2030-03-18
  And one decline email for S1 is sent

Scenario: a second decline in a row still retries
  Given S1's previous charge was declined
  And the processor declines S1's charge
  When the nightly charge run for 2030-03-15 runs
  Then S1 reads status past_due
  And S1 reads next charge date 2030-03-18

Scenario: the third decline in a row cancels
  Given S1's two previous charges were declined
  And the processor declines S1's charge
  When the nightly charge run for 2030-03-15 runs
  Then S1 reads status cancelled

Scenario: a successful charge after a decline restores the subscription
  Given S1's previous charge was declined
  When the nightly charge run for 2030-03-15 runs
  Then S1 reads status active
```

Black-box: none.

Constraints:
- A rerun of the night sends no second decline email for one decline,
  except after a crash between sending and recording (t98).

Depends on: Charge each due subscription once from stored charges.

Notes:
- The run's date is "now" passed in, so these scenarios are unit tests
  (t17).

---

## Count a refund in the month it is made

Slice 3 of Epic B, vertical.

As a finance analyst, I need each refund counted as a negative amount in
the month billing stores it, so that I can close the books for that month.

Out of scope: making refunds; support makes them from the dashboard (t81).

Acceptance:

```gherkin
Scenario: a refund webhook is stored
  Given a charge of 20.00 to subscription S1 succeeded at 2019-03-15T10:00:00Z
  When the processor sends a signed refund webhook R1 of 5.00 of that charge
  Then the response is success
  And a refund R1 of 5.00 is stored under that charge's anonymous id

Scenario: a retried refund webhook is counted once
  Given a refund R1 of 5.00 of S1's charge is stored from its webhook
  When the processor sends the signed refund webhook R1 again
  Then the response is success
  And exactly one refund R1 is stored

Scenario: an unsigned refund webhook is refused
  When a refund webhook R2 of 5.00 arrives without a valid processor signature
  Then the response is refused
  And no refund R2 is stored

Scenario Outline: a refund counts against the month billing stores it
  Given charges were recorded from stored events every night from 2019-03-01 to 2019-04-30
  And a charge of 20.00 to subscription S1 succeeded at 2019-03-15T10:00:00Z
  And a refund of 5.00 of that charge stored at <refund stored at>
  When the finance analyst asks for the charged revenue for <month>
  Then the response holds <total> for <month>

  Examples:
    | refund stored at     | month      | total |
    | 2019-03-20T10:00:00Z | March 2019 | 15.00 |
    | 2019-04-10T10:00:00Z | March 2019 | 20.00 |
    | 2019-04-10T10:00:00Z | April 2019 | -5.00 |

Scenario: a refund of a charge billing never recorded still counts
  When the processor sends a signed refund webhook R3 of 5.00 of a charge made before go-live
  Then a refund R3 of 5.00 is stored with no plan
```

- A webhook missing the refund id, the amount or the currency, or with an
  amount that is not above zero, is refused, naming each field at fault,
  and nothing is stored.

Black-box: the webhook boundary's pair, the stored refund and the retried
webhook counted once (t126).

Constraints:
- The webhook is answered with success only after `RefundRecorded` is
  stored; any failure before that answers with an error so the processor
  retries (t119).

Depends on: Give finance a month's charged revenue.

---

## Catch a refund whose webhook never arrived

Slice 4 of Epic B, vertical.

As a finance analyst, I need refunds the processor made counted even when
their webhook never came, so that I can close the books for that month.

Out of scope: refunds older than the lookup's window (t131).

Acceptance:

```gherkin
Background:
  Given a charge of 20.00 to subscription S1 succeeded at 2019-03-15T10:00:00Z

Scenario: a refund whose webhook never arrived is stored
  Given the processor holds a refund R1 of 5.00 of S1's charge, made yesterday
  When the nightly refund lookup runs
  Then a refund R1 of 5.00 is stored under that charge's anonymous id

Scenario: a refund already stored from its webhook is not stored again
  Given the processor holds a refund R1 of 5.00 of S1's charge, made yesterday
  And refund R1 is stored from its webhook
  When the nightly refund lookup runs
  Then exactly one refund R1 is stored
```

- The processor's contract tests cover listing refunds by date with
  billing's charge reference.

Black-box: both scenarios, the refund lookup boundary's pair.

Depends on: Count a refund in the month it is made.

---

## Dependencies

| Story | Depends on |
|---|---|
| Keep each plan change billing makes as a stored change | — |
| Show support what happened to a subscription | Keep each plan change billing makes as a stored change |
| Keep every other change billing makes | Keep each plan change billing makes as a stored change |
| Keep the changes invoicing and the dashboard write directly | Keep every other change billing makes |
| Let invoicing and the dashboard change a subscription through billing | Keep every other change billing makes |
| Let invoicing and the dashboard read a subscription through billing | Keep every other change billing makes |
| Refuse direct access to the subscriptions table once both teams use billing | Keep the changes invoicing and the dashboard write directly; Let invoicing and the dashboard change a subscription through billing; Let invoicing and the dashboard read a subscription through billing |
| Start the history of every existing subscription | Keep the changes invoicing and the dashboard write directly |
| Show what a customer was on before the plan rename | Show support what happened to a subscription |
| Erase a customer while their charges still count | Show support what happened to a subscription; Give finance a month's charged revenue; Count a refund in the month it is made |
| Charge each due subscription once from stored charges | Keep every other change billing makes |
| Give finance a month's charged revenue | Charge each due subscription once from stored charges |
| Handle a declined charge as billing does today | Charge each due subscription once from stored charges |
| Count a refund in the month it is made | Give finance a month's charged revenue |
| Catch a refund whose webhook never arrived | Count a refund in the month it is made |

What can run in parallel:

- After "Keep each plan change billing makes as a stored change": "Show
  support what happened to a subscription" and "Keep every other change
  billing makes".
- After "Keep every other change billing makes": the trigger story, the
  two "Let invoicing and the dashboard …" stories, and "Charge each due
  subscription once from stored charges". The trigger story and the
  charge story both touch how the table is written, so they share the
  projector's "mark my own writes" setting fixed in the trigger story;
  the charge story uses it, it does not redefine it.
- "Show what a customer was on before the plan rename" can run alongside
  Epic B once "Show support what happened to a subscription" has landed.
- Shared resources fixed above: event names, history entry shape,
  endpoints, refusal texts, timestamp-named migrations, the flags table.

Order of turning flags on: `subscription_changes_from_events` is widened
past its first share only after "Start the history of every existing
subscription" has run; `charges_from_events` is turned on only after
"Handle a declined charge as billing does today" has landed.
