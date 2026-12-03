# Subscription history and month rebuild

Two epics, filed together. Epic A keeps every change to a subscription
for support. Epic B rebuilds a past month's card charges for finance and
reads the history Epic A keeps. The design section is shared by both:
one service, one event store, one set of decisions.

Thread numbers (t1, t2, ...) point to the session that settled each
decision. "Decided by" says who settled it: the owner's answer, a
strategy step (`<strategy>#<id>`), or the session's pick, with a note
when the owner handed the item back ("owner deferred").

---

## Epic A: Keep every change to a subscription

As a support agent, I need every change to a subscription kept, so that
I can tell a customer what happened to their subscription.

Out of scope:
- Not changing plan prices or what a plan includes, beyond the rename
  already under way.
- Not switching card processor.
- Not adding new kinds of subscription, such as usage-based or
  multi-item.

### Verification (Epic A)

- Entry point: the billing service's HTTP API (the existing signup,
  plan change, cancel and pause/resume operations, plus the new history
  read). Observed: the subscription's history and current state, read
  through that API.
- Other entry points, each with a pair added by the story that reaches
  it: the old `subscriptions` table written directly by invoicing and
  the dashboard (Keep every write to an existing subscription), the
  nightly charge run (Charge each due subscription once and keep the
  outcome), the processor webhook (Settle a held charge from the
  processor's word) and the stop migration (Stop the event path and
  keep billing correct).
- Runs for real: the billing service and its Postgres. Stubbed: the
  card processor (testing__black-box-integration#real-inside-stub-outside, t8).
- Happy path (approved, t17):

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S, active, on plan "Basic" at 99.00 a month
  When S's plan is changed to "Pro" at 199.00 a month
  Then S's history ends with a change from "Basic" at 99.00 to "Pro" at 199.00
  And S is on plan "Pro" at 199.00
```

- Unhappy path (owner's pick U2, t18): an erased customer's personal
  data is not shown in the subscription's history. It is the first
  scenario of Erase a customer and keep the books.
- What the support agent does next with each history entry: reads it
  out to the customer. Refunds are not driven from the history (t20).
- Unit tests prove every rule that decides on data (testing#push-tests-down,
  testing#layer-by-what-you-verify, t11). Black-box tests cover only the
  pairs above (testing#budget-each-layer).
- Black-box tests are Kotlin (t6). Unit tests are Kotlin on JUnit 5 (t7).
  Postgres runs in Testcontainers and the processor stub is WireMock
  (t148, the session's pick).
- The processor stub answers a repeated idempotency key with the first
  call's result, records every call, and can send webhooks signed with
  the shared secret.
- Time: decisions that depend on time take "now" as an argument and are
  unit-tested with times passed in (time-in-tests#how-tests-get-times,
  t12). Black-box tests use data dated far from any boundary, with the
  real clock (time-in-tests#fixed-times-far-from-boundaries, t131). The
  nightly run is started through its existing schedule setting (t130).
- Contracts: billing collects the invoicing and dashboard teams'
  consumer contracts for the old table and the new API, and runs them in
  its build (testing__contract#collect-consumer-contracts, t24). A
  failing one blocks billing's change
  (testing__contract#failing-contract-blocks-change, t25). Consumer
  contract tests cover only the processor calls billing makes
  (testing__contract#identify-what-you-use, t9). There is no compliance
  suite (guidance index, compliance-test-suites, t10).

---

## Epic B: Rebuild a past month's card charges

As a finance analyst, I need every charge to a card kept with when it
happened, so that I can close any past month on what was charged in it.

Out of scope: the same three lines as Epic A, and:
- Not rebuilding months before the cutover; history starts at the
  cutover (t16).

### Verification (Epic B)

- Entry point: `GET /revenue/{month}` on the billing service's HTTP API.
  Observed: its response. Runs for real and stubbed as for Epic A.
- Happy path (approved, t19):

```gherkin
Scenario: a past month's charges are rebuilt
  Given subscription S charged 99.00 on 2019-03-15 at 12:00 Stockholm time
  When finance asks for the charges of 2019-03
  Then the month's total is 99.00
  And the month lists S's charge of 99.00
```

- Unhappy path (t13): an erased customer's charge still counts in its
  month, under the anonymous id. It is a scenario of See a month's card
  charges for the close.
- What the finance analyst does next: matches each charge to the
  processor's settlement report by the processor's charge reference
  (t21), and posts the month's total to the ledger as that month's card
  revenue (t22).
- Charge events dated 2019 are stored before the service starts
  (time-in-tests#how-tests-get-times, t23).
- Which month a charge falls in is unit-tested with the charge time
  passed in (t12), with times on both sides of Stockholm's month
  boundary (utc-computation#test-east-and-west).

---

## Design (both epics)

### Architecture

| #    | Decision | Decided by |
|------|----------|------------|
| t26  | Billing has a `subscriptions` capability that keeps every subscription change. | domain-first-packaging#identify-domains |
| t27  | Named `subscriptions`. | Prompt: "subscription" used throughout |
| t28, t29 | Billing has a `charges` capability that charges cards. | domain-first-packaging#identify-domains; prompt: "Charges go to a card processor" |
| t30, t83 | Rebuilding a month's charges is the `revenue` capability. | identify-domains; name: session's pick, owner deferred (finance's word, as t2 defines it) |
| t31, t84 | Erasing a customer is the `erasure` capability. | identify-domains; name: session's pick, owner deferred (names the act asked for) |
| t85, t86 | Billing has a `plans` capability, the plan catalogue. | identify-domains; prompt: "Plans are being renamed" |
| t129 | The top-level packages are `subscriptions`, `charges`, `revenue`, `erasure` and `plans`. | structure-is-intent#tree-shows-boundaries |
| t32  | The capabilities don't import one another; a coordinating layer mediates. | domain-first-packaging#no-sibling-domain-imports |
| t33  | The processor client lives inside `charges` and exposes no processor types. | domain-first-packaging#wrap-external-at-boundary |
| t112–t116 | Main exports: `subscriptions.Event`, `subscriptions.History`, `charges.Outcome`, `revenue.Month`, `erasure.Tombstone`, `plans.Catalogue`. | domain-first-packaging#exports-extend-package-name |
| t52  | Declarations default to `internal` and become public only when an outside caller needs them. | intentionally-public#default-unexported |
| t34  | The billing service is the single owner of subscription data. | boundary-communication#single-owner |
| t35  | Invoicing's and the dashboard's direct table access goes, replaced by calls to billing's HTTP API. Both teams move within a few weeks (t15, t70). | boundary-communication#remove-back-doors |
| t36  | The old `subscriptions` table shape keeps working for both teams until they have moved. | grow-dont-break#deprecate-external-contracts |
| t91  | The old `subscriptions` table becomes an updatable view over the state rows. A trigger on the view stores each write as an event, and the projector applies it. | design-for-replay#state-only-from-projectors (settles t70's handback) |
| t92  | The projector is woken by Postgres NOTIFY on each stored event. | Session's pick, owner deferred: keeps the dashboard's reload lag short |
| t93  | Billing's API answers a change only after the projector's checkpoint has passed its event. | design-for-replay.md, Terms (this rule has no id there) |
| t94  | An event written through the view names its source by the database user: `invoicing`, `support-dashboard`, or `billing` for billing's own old code. | Owner, t71 |
| t72  | History names the source of a change, not a person. Sources: `billing-api`, `invoicing`, `support-dashboard`, `billing`, `charge-run`, `old-charge-run`, `bring-over`, `processor-webhook`, `erasure`. | Owner, t72 |
| t73, t127 | Two changes to one subscription at once: the second is refused with HTTP 409 naming the subscription, and can be retried. | Owner, t73; failure-identity#give-failure-identity |
| t37  | Every accepted change is stored as an event before current state or anything outside changes. | design-for-replay#act-only-after-stored |
| t38  | Current subscription state is written only by the projector, which applies stored events in order. | design-for-replay#state-only-from-projectors |
| t39  | A stored event is never edited. Erasure removes data only through a tombstone event. | design-for-replay#events-unedited-tombstone-removal |
| t138 | Events hold the customer's anonymous id, never the customer id, name, email or card reference. | design-for-replay#events-unedited-tombstone-removal (so an erasure edits no event) |
| t126 | Signup through billing's API stores a "subscription created" event, which starts the history. | Owner, t122 |
| t44  | Each plan-change event keeps the plan's name and price as they were then. | Owner, t17 |
| t87  | The plan catalogue lives in billing. | Session's pick, owner deferred: billing already prices every charge |
| t88  | Each subscription holds a stable plan id, not the plan's name. | Session's pick, owner deferred: a rename touches one row |
| t89  | A rename is one "plan renamed" event in the catalogue, with no entry on any subscription. | Owner, t69 |
| t90  | The old table's `plan` column shows the plan's current name. | Owner, t68: invoicing and the dashboard only print it |
| t146 | A rename is applied by a migration step that stores "plan renamed" events. | Session's pick: two renames, no screen needed |
| t147 | The Basic→Starter and Pro→Team renames wait until Keep what a customer was on through a plan rename has landed. | Owner, t69 |
| t40  | The nightly run first stores a "charge due" event for each subscription it picks. | design-for-replay#act-only-after-stored |
| t41  | A charge reaction calls the processor with the "charge due" event's id plus the reaction's name as the idempotency key. | design-for-replay#outside-effect-once-per-event |
| t42  | The reaction stores the outcome event, with the processor's charge reference, before anything else acts on it. | design-for-replay#act-only-after-stored |
| t43  | The next charge date advances only when the projector applies a "charged" event. | design-for-replay#state-only-from-projectors |
| t101 | The processor client reports two failures: `Declined` and `Unavailable`. | failure-identity#give-failure-identity |
| t51  | The processor client turns the processor's errors into those two failures where it calls out. | failure-identity#translate-at-entry |
| t144 | Timeouts, connection errors, HTTP 5xx and 429 are `Unavailable`. Every decline code is `Declined`. | Owner, t76 |
| t143 | `Unavailable` is retried twice more in the same run with the same key. | Session's pick: covers brief processor outages |
| t75  | A charge still `Unavailable` after those retries, or any other processor answer, is held: not retried, and resolved by hand. A charge never goes out twice. | Owner, t75 |
| t102 | A decline is retried on the next three nightly runs, and then the subscription goes past due. | Owner, t76 |
| t99  | A held charge is settled by its webhook outcome when one arrives. | Owner, t75 (only unconfirmed charges are held) |
| t123 | A webhook is answered with success only after its outcome event is stored, or found already stored. | design-for-replay#act-only-after-stored (settles t118's handback) |
| t100 | A webhook whose outcome is already stored stores nothing new. | design-for-replay#outside-effect-once-per-event |
| t124 | A webhook whose signature fails against the shared secret is refused and stores nothing. | Owner, t120 |
| t119 | Loss accepted: if a charge's response is lost and the processor stops retrying its webhook, the charge stays held until support resolves it by hand. The outcome event keeps the processor's whole result, so nothing else is lost. | Owner, t119 |
| t45, t103 | A charge's month is its processor charge time, read in Europe/Stockholm, which is passed in as an input. Finance closes each month in Stockholm time. | Owner, t2, t77, t19; utc-computation#utc-unless-one-zone-matters |
| t150 | A month that ends before the cutover is refused, naming the cutover. The cutover month is marked as starting at the cutover instant. Month boundaries are in Stockholm time. | Owner, t150 |
| t152 | The cutover instant is the commit time of the bring-over's first run. | Session's pick: the moment history starts |
| t153 | A refused month answers 422 with `{"error": "before-cutover", "cutover": <UTC instant>}`. | Session's pick: request valid, data absent |
| t46  | Every instant is stored in UTC, converted where it enters. | utc-computation#convert-to-utc-on-entry |
| t104 | No UTC offset is kept beside charge times. | Owner, t78 |
| t47  | The next charge date stays a calendar date with no time. | utc-computation.md, MISAPPLICATIONS (no id there) |
| t105 | An erasure stores a tombstone, removes the customer's name, email and card reference, and removes the link from the customer to the anonymous id. | Owner, t80 |
| t106 | Amounts, dates, plan and processor charge reference stay after an erasure, under the anonymous id. | Owner, t80 |
| t134 | An erasure cancels an active subscription first, then stores the tombstone. A held charge stays held under the anonymous id. | Owner, t134 |
| t135 | The erasure answer says the customer was erased and when. | Owner, t135 |
| t79  | An erasure request arrives as an HTTP call to billing's API. | Owner, t79 |
| t117 | The history, month and erasure endpoints use billing's existing API authentication. | Session's pick: no new mechanism needed |
| t48  | Every decision on data is a pure function, kept apart from the code that calls Postgres or the processor. | compute-or-coordinate#logic-apart-from-collaborators |
| t49  | Coordinators receive their collaborators already set up. | testing__unit#collaborators-received-set-up |
| t50  | The event table, projector loop and charge reaction are written for this feature alone, with no general event bus. | earned-abstraction#keep-duplication-under-three |
| t54  | The history and month endpoints ship without a flag. | flag-your-changes#decide-what-needs-flag |
| t55, t56 | Moving the charge run onto events sits behind the rollout flag `charge_run_from_events`, off by default, with its removal condition in code. | flag-your-changes#wire-behind-flag-off, #name-and-classify-flag |
| t97  | The flag is read once at the start of each nightly run. | Session's pick, owner deferred: no run mixes the two paths |
| t57  | It is turned on for a few subscriptions first, chosen by id, and widened while the signals hold. | flag-your-changes#activate-progressively |
| t58  | It is removed in its own change once fully on. | flag-your-changes#remove-rollout-flags |
| t98  | With the flag off, the old job skips any subscription that has an unresolved charge from the new path. | Owner, t75 |
| t125 | With the flag off, the old job stores each outcome as an event (source `old-charge-run`) right after the processor call, in the same transaction that advances the next charge date. | Owner, t121 |
| t145 | Outcome events with source `old-charge-run` change no state. The old job's date change arrives through its write to the view. | Owner, t121 (the old job advances the date itself) |
| t95  | Stopping the event path is a tested reverse migration that puts back a plain `subscriptions` table from the state rows. | Session's pick, owner deferred (t81): one switch covers every writer |
| t96  | Restarting re-runs the bring-over, which stores one event for each row that changed while stopped and is safe to run again. | Session's pick, owner deferred (t81): history resumes from the real rows |
| t81  | Stopping puts billing back on reading the old row, with no lost charges. | Owner, t81 |
| t61  | An alert fires when the projector's checkpoint falls behind the newest event. | dont-fly-blind#no-failure-signals |
| t62  | An alert fires when a "charge due" event has no stored outcome by the end of the nightly run. | dont-fly-blind#no-failure-signals |
| t128 | An alert fires for each charge held without a confirmed result. | dont-fly-blind#no-failure-signals |
| t59, t60 | Each slice ships and rolls back on its own, and no slice mixes structural and behavioural change. | many-more-much-smaller-steps#shared-rollback-fate, #mixed-structural-behavioral |
| t53  | The feature's reasoning is kept in this design section. | say-it-once#feature-reasoning-in-design-doc |

Decided against a tenet step, by the owner (t121): the old charge path
stores its outcome after the processor call, which breaks
design-for-replay#act-only-after-stored on the rollback path only. The
owner's reason: "Finance has to be able to rebuild every month,
including months when we've rolled back. The old path only runs during
a rollback, so the one exception is limited and worth it. Patching
months by hand from the processor's report is exactly what I'm trying
to get rid of." This is recorded as a code comment on the old path
(practicality-beats-purity#undocumented-deviation).

Lag left by t91: until the dashboard moves to the API, a reload made
within milliseconds of a support edit can show the row from before the
edit. Invoicing doesn't read back (t70).

earned-abstraction#search-before-implementing could not be run: the
code was not available in this session.

### The one-off bring-over (t82)

| #    | Decision | Decided by |
|------|----------|------------|
| t107 | It skips the usual tests and is checked field by field against every old row before it commits. | Owner, t82 |
| t108 | It also skips the pure-function split. | Session's pick, owner deferred: one-off code, checked by its result |
| t109 | It still stores one "brought over" event per subscription, in the same transaction as the view swap. | design-for-replay#act-only-after-stored |
| t110 | It runs outside the nightly charge window and holds writers for at most five minutes. | Owner, t82 |

Cost and gain (practicality-beats-purity#undocumented-deviation):
following the rules would mean unit tests and a pure decider for code
that runs once, maybe twice (t96). Skipping them gets it written
quickly. The field-by-field check against every old row catches what
those tests would. The record goes in the script's header comment.

### Slicing

| #    | Decision | Decided by |
|------|----------|------------|
| t63  | No slice 0: the same service, the same Postgres and the existing scheduled job. | thin-vertical-slice#needs-slice-zero |
| t132 | Epic A's slice 1 is cut by layer into 1a (horizontal) and 1b (vertical). | thin-vertical-slice#one-slice-not-split, case 3 |
| t133 | The rest of Epic A is one vertical slice per part. | thin-vertical-slice#one-slice-not-split, case 1 |
| t65  | Epic B is one vertical slice. | thin-vertical-slice#one-slice-not-split, case 4 |

Size reason for t132: slice 1 uncut (event table, projector, history
read, view swap with its trigger, bring-over) is about 600 changed
lines, against about 250 for code that touches money.

### Shared contracts (stories refer here)

- `GET /subscriptions/{id}/history` (t140) returns 200 with
  `subscription`, `customer` (`name` and `email` while the customer is
  not erased; `anonymousId` always) and `entries`, oldest first. Each
  entry has `at` (UTC), `source`, `kind` and `changes`, a map from field
  to `{from, to}`. An unknown id returns 404.
- `GET /revenue/{yyyy-MM}` (t141) returns 200 with `month`, `zone`
  (`Europe/Stockholm`), `startsAt` (UTC: the month's Stockholm start,
  or the cutover instant for the cutover month), `total` and `charges`.
  A month that ends before the cutover returns 422 (t153). Each charge has
  `processorReference`, `amount`, `chargedAt` (UTC), `subscription`,
  `customer` (the anonymous id) and `plan` (the name at the time). A
  malformed month returns 400.
- `POST /customers/{id}/erasure` (t142) returns 200 with `customer`
  (the anonymous id), `erased: true` and `erasedAt` (UTC). Repeating it
  returns the same body.
- Event kinds: `brought-over`, `created`, `plan-changed`, `cancelled`,
  `paused`, `resumed`, `changed-through-table`, `charge-due`, `charged`,
  `declined`, `held`, `went-past-due`, `plan-renamed` (catalogue),
  `customer-erased` (tombstone).
- Error body for 409: `{"error": "conflict", "subscription": <id>}`.
- Amounts are written with two decimals, as the old table stores them.
  No currency is named.
- Schema changes go through the service's existing migration tool, in
  the order of the dependency summary (t149, the session's pick).

---

## Stories

### Slice 1a (horizontal): Read a subscription's history from stored events

Builds the event store, the projector and the history read that slice
1b needs. Nothing writes events in production until 1b lands.

Out of scope: writing events from any path; the view swap.

Acceptance:

```gherkin
Background:
  Given subscription S brought over on plan "Basic" at 99.00 a month, active, next charge date 2027-01-15
  And S's plan changed to "Pro" at 199.00 a month by source billing-api

Scenario: the history lists every stored change, oldest first
  When support asks for S's history
  Then the history has 2 entries
  And the first entry is brought-over with plan "Basic" at 99.00
  And the second entry is plan-changed from "Basic" at 99.00 to "Pro" at 199.00, source billing-api

Scenario: current state follows the stored events
  When the projector has applied S's events
  Then S's state row holds plan "Pro" at 199.00, active, next charge date 2027-01-15
```

- A history request for an unknown subscription returns 404.

Black-box: none; slice 1b carries the pair.

Constraints:
- Only the projector writes state rows, and it records its checkpoint in the same transaction as each row it applies (t38).

Notes:
- The two Background events are stored in the test database before the service starts (t23's approach).

### Slice 1b, the walking skeleton: See an existing subscription's history, whoever changes it

As a support agent, I need every existing subscription to have a history
that records each write to it, so that I can tell a customer what happened
to their subscription.

Out of scope: billing's API storing its own events (later stories); charges.

Acceptance:

```gherkin
Scenario: an existing subscription starts its history when brought over
  Given an old row for subscription S: plan "Basic", 99.00, active, next charge date 2027-01-15
  When the bring-over runs
  Then S's history has 1 entry, brought-over, source bring-over, with plan "Basic", 99.00, active, 2027-01-15
  And the old table's row for S reads plan "Basic", 99.00, active, 2027-01-15

Scenario Outline: a write through the old table is kept with its source
  Given subscription S brought over, active
  When <writer> sets S's status to "past_due" through the old table
  Then S's history ends with changed-through-table, status from "active" to "past_due", source <source>
  And the old table's row for S reads status "past_due"

  Examples:
    | writer                  | source            |
    | invoicing               | invoicing         |
    | the support dashboard   | support-dashboard |
    | billing's old code      | billing           |

Scenario: a write through the old table to no subscription keeps nothing
  When invoicing sets status "past_due" through the old table for subscription id 999999999
  Then no row changes
  And no event is stored
```

- The bring-over's report lists every old row it compared and states that none differed. When any differs, it commits nothing and names the subscription ids.

Black-box: the first outline row and the no-subscription write, through Postgres as the entry point.

Constraints:
- The bring-over, the swap of the table for the view and the trigger commit in one transaction, outside the nightly charge window, holding writers for at most five minutes (t109, t110).
- The trigger stores the event and the projector writes the state row; the trigger writes no state (t91).
- Running the bring-over again stores nothing for rows that match their state (t96).
- The script's header records the skipped tests, what that costs and gains, and the row check that replaces them (t107, t108).

Depends on: Read a subscription's history from stored events.

### Keep a plan change with the names and prices the customer had then

As a support agent, I need each plan change kept with the plan names and
prices of the time, so that I can tell a customer what they moved from and to.

Out of scope: renames (Keep what a customer was on through a plan rename).

Acceptance:

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S, active, on plan "Basic" at 99.00 a month
  When S's plan is changed to "Pro" at 199.00 a month
  Then S's history ends with a change from "Basic" at 99.00 to "Pro" at 199.00
  And S is on plan "Pro" at 199.00
```

- A change to a plan the catalogue does not hold is refused as the API refuses it today, and stores no event.

Black-box: the plan change above, the epic's happy path.

Constraints:
- When two changes to one subscription are stored at once, the second is refused with the 409 body from Shared contracts (t73).
- The API answers only after the projector's checkpoint has passed the change's event (t93).

Depends on: Keep what a customer was on through a plan rename.

### Keep a cancellation in the subscription's history

As a support agent, I need a cancellation kept, so that I can tell a
customer when their subscription ended.

Out of scope: changing what cancelling does to charges or dates.

Acceptance:

```gherkin
Scenario: a cancellation is kept
  Given subscription S, active, on plan "Pro"
  When S is cancelled through billing's API
  Then S's history ends with cancelled, status from "active" to "cancelled", source billing-api
  And S's status is "cancelled"
```

- Cancelling a cancelled subscription is refused as the API refuses it today, and stores no event.

Black-box: none.

Depends on: Keep a plan change with the names and prices the customer had then.

### Keep pauses and resumes in the subscription's history

As a support agent, I need pauses and resumes kept, so that I can tell a
customer when their billing stopped and started again.

Out of scope: changing what a pause does to the next charge date.

Acceptance:

```gherkin
Scenario: a pause is kept
  Given subscription S, active
  When S is paused through billing's API
  Then S's history ends with paused, status from "active" to "paused", source billing-api

Scenario: a resume is kept
  Given subscription S, paused
  When S is resumed through billing's API
  Then S's history ends with resumed, status from "paused" to "active", source billing-api
```

Black-box: none.

Depends on: Keep a cancellation in the subscription's history.

### Start a new subscription's history at signup

As a support agent, I need a new subscription's history to start at
signup, so that I can tell a customer what they signed up for.

Out of scope: changes to web checkout.

Acceptance:

```gherkin
Scenario: a signup starts the history
  Given customer C with no subscription
  When C signs up for plan "Basic" at 99.00 a month through billing's signup API
  Then C's new subscription's history has 1 entry, created, source billing-api, with plan "Basic" at 99.00
  And the old table holds a row for that subscription on plan "Basic"
```

Black-box: none.

Constraints:
- The created event holds C's anonymous id and no name, email or card reference (t138).

Depends on: Keep pauses and resumes in the subscription's history.

### Keep what a customer was on through a plan rename

As a support agent, I need a plan rename to leave past entries as they
were, so that I can tell a customer what the plan was called when they
had it.

Out of scope: changing prices; renames applied from a screen.

Acceptance:

```gherkin
Scenario: a rename leaves the history as it was
  Given subscription S brought over on plan "Pro" at 199.00
  When plan "Pro" is renamed "Team"
  Then S's history has 1 entry, brought-over with plan "Pro" at 199.00
  And the old table's row for S reads plan "Team"
  And S's history response shows S on plan "Team"
```

Black-box: none.

Constraints:
- The catalogue gives each plan a stable id, built from the plan names in the old rows, and each state row holds that id (t88).
- The Basic→Starter and Pro→Team renames are migration steps that this story ships and does not run (t146, t147).

Depends on: See an existing subscription's history, whoever changes it.

### Charge each due subscription once and keep the outcome

As a support agent, I need each charge attempt kept in the subscription's
history, so that I can tell a customer what they were charged and when.

Out of scope: the old job (Keep charges made while the event path is
stopped); webhooks (Settle a held charge from the processor's word).

Acceptance:

```gherkin
Background:
  Given `charge_run_from_events` is on

Scenario: a due subscription is charged once
  Given subscription S, active, on plan "Pro" at 199.00, next charge date 2019-03-15
  When the nightly run runs
  Then the processor received 1 charge of 199.00 for S
  And S's history ends with charged 199.00, processor reference "ch_1", source charge-run
  And S's next charge date is 2019-04-15

Scenario: a run that stopped after charging does not charge again
  Given subscription S, active, on plan "Pro" at 199.00, next charge date 2019-03-15
  And S's charge-due event is stored with no outcome
  And the processor already charged that event's key with reference "ch_1"
  When the nightly run runs
  Then the processor's call for S carries the charge-due event's key
  And S's history has 1 charged entry, processor reference "ch_1"

Scenario Outline: a decline is retried for three nights, then the subscription goes past due
  Given subscription S, active, next charge date 2019-03-15, with <earlier> earlier declines for that date
  And the processor declines S's card
  When the nightly run runs
  Then S's history ends with declined
  And S's status is "<status>"
  And S's next charge date is 2019-03-15

  Examples:
    | earlier | status   |
    | 0       | active   |
    | 2       | active   |
    | 3       | past_due |

Scenario: a charge the processor never confirms is held
  Given subscription S, active, next charge date 2019-03-15
  And the processor times out on every call
  When the nightly run runs
  Then the processor received 3 calls for S, all with the same key
  And S's history ends with held
  And S's next charge date is 2019-03-15

Scenario: a held charge is not tried again
  Given subscription S with a held charge for 2019-03-15
  When the nightly run runs
  Then the processor received no call for S
```

Black-box: the first two scenarios, through the nightly run as the entry point.

Constraints:
- The charge-due event is stored before the processor is called, and the key is that event's id plus the reaction's name (t40, t41).
- The flag is read once per run, and a subscription is charged by exactly one path in a run (t97).
- The processor client turns every processor error into `Declined` or `Unavailable`, and any other answer holds the charge (t51, t144, t75).
- An alert fires when a charge-due event has no outcome at the end of the run, and for each held charge (t62, t128).

Depends on: See an existing subscription's history, whoever changes it.

### Settle a held charge from the processor's word

As a support agent, I need a held charge settled when the processor
confirms it, so that I only resolve by hand what nobody confirmed.

Out of scope: resolving held charges by hand.

Acceptance:

```gherkin
Scenario: a webhook settles a held charge
  Given subscription S with a held charge for 2019-03-15
  When the processor sends a signed webhook: charged 199.00, reference "ch_9", for that charge's key
  Then the webhook is answered with success
  And S's history ends with charged 199.00, processor reference "ch_9", source processor-webhook
  And S's next charge date is 2019-04-15

Scenario: a webhook for an outcome already stored adds nothing
  Given subscription S charged 199.00 with processor reference "ch_1"
  When the processor sends a signed webhook: charged 199.00, reference "ch_1"
  Then the webhook is answered with success
  And S's history has 1 charged entry

Scenario: a webhook with a bad signature is refused
  Given subscription S with a held charge for 2019-03-15
  When a webhook arrives for that charge's key, signed with a different secret
  Then the webhook is answered with 401
  And S's history ends with held
```

Black-box: the first and third scenarios, through the webhook endpoint.

Constraints:
- The webhook is answered only after its outcome event is stored, or found already stored (t123).
- The outcome event keeps the processor's whole result (t119).

Depends on: Charge each due subscription once and keep the outcome.

### Keep charges made while the event path is stopped

As a finance analyst, I need charges from the old job kept as events, so
that months closed during a rollback still rebuild.

Out of scope: retiring the old job (it goes with `charge_run_from_events`, t58).

Acceptance:

```gherkin
Background:
  Given `charge_run_from_events` is off

Scenario: the old job's charge is kept
  Given subscription S, active, on plan "Pro" at 199.00, next charge date 2019-03-15
  When the nightly run runs
  Then the processor received 1 charge of 199.00 for S
  And S's history has a charged entry of 199.00, processor reference "ch_1", source old-charge-run
  And S's next charge date is 2019-04-15

Scenario: the old job leaves a charge from the new path alone
  Given subscription S with a held charge for 2019-03-15
  When the nightly run runs
  Then the processor received no call for S
```

Black-box: both scenarios, the nightly run's pair with the flag off (flag-your-changes#wire-behind-flag-off).

Constraints:
- The outcome event is stored in the same transaction that advances the next charge date, and a code comment there records the owner's exception and reason (t125).
- Outcome events from `old-charge-run` change no state (t145).

Depends on: Charge each due subscription once and keep the outcome.

### Stop the event path and keep billing correct

As billing's on-call engineer, I need to put billing back on the old row
without losing a charge, so that I can stop the change when something
goes wrong.

Out of scope: stopping the charge flag (a flag flip, t55).

Acceptance:

```gherkin
Scenario: stopping puts the old row back
  Given subscription S on plan "Pro" at 199.00, active, next charge date 2027-01-15, through the event path
  When the engineer runs the stop migration
  Then the plain subscriptions table holds S on plan "Pro" at 199.00, active, next charge date 2027-01-15

Scenario: restarting records what changed while stopped
  Given the event path stopped
  And invoicing set S's status to "past_due" in the plain table
  When the engineer restarts the event path
  Then S's history ends with brought-over, status from "active" to "past_due", source bring-over

Scenario: restarting with nothing changed adds nothing
  Given the event path stopped
  And no row changed while stopped
  When the engineer restarts the event path
  Then S's history has no new entry
```

- The runbook in the repository says to turn `charge_run_from_events` off and wait for the nightly run to finish before running the stop migration.

Black-box: the first two scenarios, through the migration tool as the entry point.

Constraints:
- The stop migration and the restart each hold writers for at most five minutes, outside the nightly charge window (t110).

Depends on: Keep charges made while the event path is stopped.

### Erase a customer and keep the books

As a support agent, I need an erased customer's personal data gone from
every history, so that I never read it out after they asked to be forgotten.

Out of scope: erasure in invoicing or the dashboard; telling the customer.

Acceptance:

```gherkin
Background:
  Given customer C named "Ada Lind" with email "ada@example.com" and card reference "card_77"
  And C's subscription S, active, charged 199.00 with processor reference "ch_1"

Scenario: an erased customer's personal data is not shown
  When C's erasure is requested
  Then the answer says C was erased, with the time
  And S's history response holds no "Ada Lind"
  And S's history response holds no "ada@example.com"
  And S's history still lists charged 199.00, processor reference "ch_1"

Scenario: an erasure cancels the subscription first
  When C's erasure is requested
  Then S's history ends with cancelled, then customer-erased, source erasure

Scenario: no stored row or event keeps the personal data
  When C's erasure is requested
  Then no table in billing's database holds "Ada Lind", "ada@example.com" or "card_77"

Scenario: a held charge stays held under the anonymous id
  Given S has a held charge for 2019-03-15
  When C's erasure is requested
  Then S's held charge for 2019-03-15 is still held

Scenario: a second request answers the same
  Given C's erasure was requested
  When C's erasure is requested again
  Then the answer is the same as the first
  And no new event is stored
```

Black-box: the first scenario, the epic's unhappy path.

Constraints:
- The tombstone is stored before the name, email, card reference and the customer's link to the anonymous id are removed (t39, t105).

Depends on: Settle a held charge from the processor's word; Start a new subscription's history at signup.

### See a month's card charges for the close (Epic B)

As a finance analyst, I need any past month's card charges with their
total, so that I can close the month on what was charged in it.

Out of scope: months before the cutover (t16).

Acceptance:

```gherkin
Background:
  Given billing's history starts at 2019-01-10T09:00:00Z

Scenario: a past month's charges are rebuilt
  Given subscription S charged 99.00 on 2019-03-15 at 12:00 Stockholm time
  When finance asks for the charges of 2019-03
  Then the month's total is 99.00
  And the month lists S's charge of 99.00

Scenario Outline: a month is answered only from where the history starts
  When finance asks for the charges of <month>
  Then the answer is <answer>

  Examples:
    | month   | answer                                                  |
    | 2018-12 | refused with 422, cutover "2019-01-10T09:00:00Z"        |
    | 2019-01 | 200, startsAt "2019-01-10T09:00:00Z"                    |
    | 2019-02 | 200, startsAt "2019-01-31T23:00:00Z"                    |

Scenario: an erased customer's charge still counts
  Given subscription S charged 99.00 on 2019-03-15 at 12:00 Stockholm time, processor reference "ch_1"
  And S's customer was erased
  When finance asks for the charges of 2019-03
  Then the month's total is 99.00
  And the month lists "ch_1" for 99.00 under S's anonymous id

Scenario Outline: a charge counts in the Stockholm month of its processor time
  Given a charge of 99.00 with processor time <time>
  When finance asks for the charges of <month>
  Then the month's total is <total>

  Examples:
    | time                 | month   | total |
    | 2019-03-31T21:30:00Z | 2019-03 | 99.00 |
    | 2019-03-31T22:30:00Z | 2019-03 | 0.00  |
    | 2019-03-31T22:30:00Z | 2019-04 | 99.00 |
    | 2019-02-28T23:30:00Z | 2019-03 | 99.00 |

Scenario Outline: only confirmed charges count
  Given subscription S with a <outcome> attempt of 99.00 on 2019-03-15
  When finance asks for the charges of 2019-03
  Then the month's total is <total>

  Examples:
    | outcome            | total |
    | charged            | 99.00 |
    | charged by old run | 99.00 |
    | declined           | 0.00  |
    | held               | 0.00  |
```

- A malformed month returns 400.

Black-box: the first two scenarios, the epic's pair.

Constraints:
- The month computation takes Europe/Stockholm as an input and converts each processor time itself (t45, utc-computation#compute-in-its-zone).
- A month whose Stockholm end is at or before the cutover instant is refused, including when the cutover falls exactly on a month start (t150); the unit tests of the month computation cover that edge.

Depends on: Erase a customer and keep the books; Keep charges made while the event path is stopped.

---

## Dependency summary

1. Read a subscription's history from stored events
2. See an existing subscription's history, whoever changes it
3. Keep what a customer was on through a plan rename
4. Keep a plan change with the names and prices the customer had then
5. Keep a cancellation in the subscription's history
6. Keep pauses and resumes in the subscription's history
7. Start a new subscription's history at signup
8. Charge each due subscription once and keep the outcome (after 2)
9. Settle a held charge from the processor's word (after 8)
10. Keep charges made while the event path is stopped (after 8)
11. Stop the event path and keep billing correct (after 10)
12. Erase a customer and keep the books (after 9 and 7)
13. See a month's card charges for the close (after 12 and 10)

After story 2 there are two lanes: 3→4→5→6→7 (the API write path) and
8→9, 8→10→11 (the charge path). Within a lane the stories are serial,
because each one adds event kinds to the one projector. Across the
lanes, the projector file and the migration sequence are shared: a
story takes the next migration number when it merges and rebases on
conflict, and the projector gets one function per event kind so the
lanes don't edit the same function. Story 12 needs both lanes.
