# Subscription history and revenue: design and stories

Billing service: Kotlin, Spring, Postgres, on Kubernetes. Today each
subscription is one row (plan, price, status, next charge date),
updated in place, with no history.

There are two epics. E1 keeps the history of every change to a
subscription. E2 rebuilds a past month's revenue. Erasure, bringing the
400,000 existing subscriptions over, the plan rename, keeping invoicing
and the support dashboard working, and being able to stop are all checks
on these two epics, so they appear as stories inside them.

Every design choice below names who decided it. The source is one of
these:
- the owner's answer, with its thread number;
- a rule entry, cited as `<strategy>#<id>`;
- "the session's pick", for a builder's choice that changes nothing
  the actor can do;
- "the session's pick, owner deferred", for an item the owner handed back.

No code was available (t4), so everything here comes from the owner's
descriptions.

What is true when both epics ship (owner, t7): every change to every
subscription, including the 400,000 brought over, is kept and can be
read by support and finance, and no customer is charged wrongly or
twice along the way.

## Shared contracts (both epics)

| Decision | Who decided |
|---|---|
| Changes are stored as events in an append-only table in billing's Postgres before anything acts on them | design-for-replay#act-only-after-stored (t58) |
| The subscriptions row is written from the events by a projector, once the switch is made | design-for-replay#state-only-from-projectors (t59) |
| A stored event is never edited; erasure removes events only through a "customer erased" tombstone | design-for-replay#events-unedited-tombstone-removal (t65) |
| No general event bus: billing writes its own event table and loop | earned-abstraction#keep-duplication-under-three (t66) |
| Every instant is UTC from the point it enters billing | utc-computation#convert-to-utc-on-entry (t67) |
| The next charge date stays a date with no time | whole/utc-computation.md, MISAPPLICATIONS (t69); this rule has no id there |
| History is read at `GET /subscriptions/{id}/history` | the session's pick: one resource per subscription (t25) |
| History entries are listed oldest first | the session's pick: reads as a story (t130) |
| Each entry has `at` (UTC, offset written out), `by` and `what` | utc-computation#local-time-only-for-people (t131) |
| `by` is one of `customer`, `invoicing`, `support:<agent id>` or `billing` | owner, t1 ("who or what made it") (t132) |
| A change made through the dashboard names the agent id the dashboard sends | owner, t1 (t133) |
| Errors are an HTTP status code with the body `{"error": "<reason>"}` | the session's pick: one shape for all endpoints (t134) |
| Test amounts use the currency code XTS | the session's pick: ISO's code reserved for tests (t140) |
| Schema migrations take the next number when they merge, and stories that touch the subscriptions write path land one at a time | the session's pick: avoids collisions (t141) |
| The feature's reasoning is kept in this file | say-it-once#feature-reasoning-in-design-doc (t85) |

Status values in the scenarios (active, past due, cancelled) are the
values the subscriptions row already holds. The history's `what` text
spells them as written here.

---

# Epic E1: Keep every change to a subscription

As a support agent, I need every change to a customer's subscription
kept, with when it happened and who or what made it, so that I can
tell the customer what happened to their subscription.

Out of scope:
- Changing how a subscription's price or next charge date is calculated (owner, t6).
- New plans, or price changes to existing plans (owner, t6).
- Refunds and chargebacks (owner, t34).

## Verification

- **Entry points:** billing's HTTP endpoints. The customer-facing app
  already calls endpoints to change plan and to cancel (owner, t28).
  New endpoints for invoicing and the dashboard are in t136 to t138.
  There are also billing app commands for the rename and for
  reconciling after a stop (t135).
- **What is observed:** the `GET /subscriptions/{id}/history` response,
  and the subscriptions row as invoicing and the dashboard read it.
- **What is stubbed:** the card processor, over HTTP with WireMock. The
  billing service runs against a real Postgres in Testcontainers
  (testing__black-box-integration#real-inside-stub-outside; t10, t11,
  t12). Invoicing and the dashboard are not run (t13).
- **Languages:** the end-to-end tests are in Kotlin (prompt: "It is
  written in Kotlin with Spring and Postgres"; t8). Unit tests are in
  Kotlin with JUnit 5 (the session's pick; t9).
- **Contract tests:** invoicing's and the dashboard's contracts for
  billing's new endpoints run in billing's build, and a failing contract
  blocks the change (testing__contract#collect-consumer-contracts,
  testing__contract#failing-contract-blocks-change; t38, t39; owner t29:
  other teams, other pipelines). There is no compliance suite
  (compliance-test-suites index skip; t15).
- **Black-box budget:** one happy and one unhappy test per boundary
  (testing#budget-each-layer; t22).
  - The subscription API boundary has the happy path below and the
    unhappy path below. The unhappy path is t27 (owner), reworded by
    t111 once t109 was decided.
  - The rename command and the reconcile command are their own
    boundaries, and their stories add their pairs.
- **Proven in unit tests, not through the entry point**
  (testing#push-tests-down, testing#layer-by-what-you-verify; t21):
  - deciding which events a request produces;
  - applying an event to the row;
  - the history entry texts;
  - the rename;
  - the reconcile comparison.
- **Time:** black-box data is dated far from every boundary
  (time-in-tests#fixed-times-far-from-boundaries; t18).
- **What the actor does next:** the support agent reads each history
  entry to the customer, and nothing more happens in billing (owner, t30).

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan Starter at 100.00 XTS a month
  When the customer changes S1 to plan Team
  Then S1's history ends with an entry "plan changed from Starter to Team"
  And that entry's by is customer

Scenario: invoicing writing straight into the table is refused after the switch
  Given the switch to events has been made
  And subscription S1, active
  When invoicing's database role sets S1's status to past due in the subscriptions table
  Then the write is refused
  And S1's subscriptions row still holds status active
  And S1's history has no entry "status changed from active to past due"
```

## Architecture

| Question | Decision | Who decided |
|---|---|---|
| Capabilities | `subscriptions` keeps every change and serves the history | domain-first-packaging#identify-domains; prompt: "Every change to a subscription is kept" (t40) |
| | `plans` holds each plan's name and price | prompt: "Plans are being renamed" (t41) |
| | Directory tree: one top-level directory per capability | structure-is-intent#tree-shows-boundaries (t46) |
| | No capability imports another; a coordinating layer mediates | domain-first-packaging#no-sibling-domain-imports (t45) |
| Exports | A history entry is `subscriptions.Change` (not `subscriptions.SubscriptionEvent`, which repeats the package name) | domain-first-packaging#exports-extend-package-name (t47) |
| | Everything else is unexported until a caller outside the capability needs it | intentionally-public#default-unexported (t49) |
| Compute or coordinate | Deciding events is a pure function | compute-or-coordinate#logic-apart-from-collaborators (t50) |
| | Applying an event to state is a pure function | compute-or-coordinate#logic-apart-from-collaborators (t51) |
| | Endpoints, commands and the projector only coordinate, and receive their collaborators already set up | testing__unit#collaborators-received-set-up (t52) |
| Shared data | The subscriptions table and the event table | boundary-communication#find-shared-data (t53) |
| | Billing is the one owner of subscription data, since neither other team applies rules of its own | boundary-communication#single-owner; owner, t92 (t108) |
| | Invoicing and the dashboard move their reads and writes to billing's endpoints | owner, t29 (t54) |
| | Their direct access ends once each has moved | boundary-communication#remove-back-doors (t55) |
| | The table keeps its columns and their meanings until both have moved | grow-dont-break#add-new-alongside-old (t56) |
| | Both teams are told, ahead of time, the date direct access ends | grow-dont-break#announce-major-break (t57) |
| | Billing switches to events only once both teams write through its endpoints, and their write grants are revoked at the switch (not a trigger on direct writes, which would break the rule) | design-for-replay#state-only-from-projectors (t109; owner deferred on t93) |
| | Until the switch, the new endpoints write the row in place as today | follows t109 (t110) |
| New endpoints | Invoicing sets status at `POST /subscriptions/{id}/status` | the session's pick: one resource per subscription (t136) |
| | The dashboard moves a next charge date at `POST /subscriptions/{id}/next-charge-date` | the session's pick (t137) |
| | Both teams read the current subscription at `GET /subscriptions/{id}` | the session's pick (t138) |
| Replay | Order for each change: store the event, then the projector writes the row, then the response is sent | design-for-replay#act-only-after-stored (t58) |
| | Each event holds the plan's name as it was at that time | design-for-replay#fact-not-request-recorded (t60) |
| Plan rename | It runs after the 400,000 are brought over | owner, t5 (t89) |
| | Each renamed subscription gets one entry, "plan renamed from Basic to Starter" or "plan renamed from Pro to Team" | owner, t99 (t124) |
| | The rename, the reconcile and the migration run as commands of the billing app inside a pod that already runs | the session's pick: no new deploy path (t87, t135) |
| Clock and zone | Change times are UTC, and no zone turns them into dates in E1 | utc-computation#utc-unless-one-zone-matters |
| Rollback | History, the migration and the rename each ship and roll back on their own | many-more-much-smaller-steps#shared-rollback-fate (t70) |
| | Structural moves ship as commits of their own | many-more-much-smaller-steps#mixed-structural-behavioral (t71) |
| Flags | Storing subscription changes as events is behind a code-level flag, `subscription_changes_as_events` | flag-your-changes#decide-what-needs-flag, flag-your-changes#name-and-classify-flag (t72, t75) |
| | It is a rollout flag with its removal date in the code | flag-your-changes#name-and-classify-flag (t77) |
| | It defaults to off and is tested both on and off | flag-your-changes#wire-behind-flag-off (t78) |
| | It goes on first for named test subscriptions, then for a growing percentage | flag-your-changes#activate-progressively (t79) |
| | It and its off path are removed in a change of their own once fully on | flag-your-changes#remove-rollout-flags (t80) |
| | The history endpoints get no flag | flag-your-changes#decide-what-needs-flag (t74) |
| Stop (item 8) | While stopped, billing writes the row in place as today | owner, t94 (t126) |
| | Before the flag goes back on, each subscription whose row changed during the stop gets one entry, "changed while history was stopped" | owner, t128 |
| | Accepted loss, in the owner's words (t128): "I accept that support won't see who made each change during a stop or exactly when. Stops should be rare and short, so a gap like that is a fair price for keeping the rule." | |
| Signals | An alert fires when the projector's checkpoint lags behind the newest event | dont-fly-blind#no-failure-signals (t81) |
| | A nightly check alerts on any row that differs from what its events give | dont-fly-blind#no-failure-signals (t82) |
| Migration (one-off) | It skips black-box tests, unit tests and a flag. Following the rules would cost a test harness for code that runs once. Skipping them gets it written quickly (prompt). It is checked instead by a comparison of all 400,000 rows. | practicality-beats-purity#undocumented-deviation; owner, t105 (t125) |
| First slice | There is no slice 0: the event table lives in the Postgres already wired | thin-vertical-slice#needs-slice-zero (t86) |
| | Cut into the parts the prompt names, most wanted first. All slices are vertical, and no cut was made for size. | thin-vertical-slice#one-slice-not-split (t88) |

Every E1 story is a vertical slice. E1.1 is slice 1, the walking skeleton.

---

## E1.1 Keep a plan change in the subscription's history

Slice 1, the walking skeleton.

As a support agent, I need a plan change kept with when and who made
it, so that I can tell the customer when their plan changed.

Out of scope: other kinds of change, and changes from invoicing or the dashboard.

Acceptance:

```gherkin
Background:
  Given subscription S1 on plan Starter at 100.00 XTS a month, active

Scenario: a plan change is kept in the subscription's history
  Given subscription_changes_as_events is on for S1
  When the customer changes S1 to plan Team
  Then S1's history ends with an entry "plan changed from Starter to Team"
  And that entry's by is customer
  And S1's subscriptions row holds plan Team

Scenario: with the flag off the row changes as it does today
  Given subscription_changes_as_events is off for S1
  When the customer changes S1 to plan Team
  Then S1's subscriptions row holds plan Team
  And S1's history has no entry "plan changed from Starter to Team"
```

- `GET /subscriptions/{id}/history` for an unknown id answers 404 with `{"error": "subscription not found"}`.
- Each entry's `at` is the instant billing stored the change, in UTC with the offset written out.

Black-box: the plan change kept in the history (E1's happy path).

Constraints:
- With the flag on, the event is stored before the projector writes the row, and only the projector writes the row.
- The event table is append-only: nothing updates or deletes a row in it except removal by a tombstone.
- The flag carries its removal date in the code beside it.

Notes: the projector records its checkpoint, which the lag alert (t81) reads.

## E1.2 Keep a cancellation in the subscription's history

As a support agent, I need a cancellation kept with when and who made
it, so that I can tell the customer when their subscription ended.

Acceptance:

```gherkin
Scenario: a cancellation is kept in the subscription's history
  Given subscription S1 on plan Starter, active
  And subscription_changes_as_events is on for S1
  When the customer cancels S1
  Then S1's history ends with an entry "cancelled"
  And that entry's by is customer
  And S1's subscriptions row holds status cancelled
```

Black-box: none.

Depends on: E1.1 Keep a plan change in the subscription's history.

## E1.3 Keep the status changes invoicing makes

As a support agent, I need invoicing's past-due and paid-again
changes kept, so that I can tell the customer why their subscription
was past due.

Out of scope: refusing invoicing's direct writes (E1.5).

Acceptance:

```gherkin
Scenario Outline: a status set by invoicing is kept in the history
  Given subscription S1 with status <from>
  And subscription_changes_as_events is on for S1
  When invoicing sets S1's status to <to> through billing
  Then S1's history ends with an entry "status changed from <from> to <to>"
  And that entry's by is invoicing
  And S1's subscriptions row holds status <to>

  Examples:
    | from     | to       |
    | active   | past due |
    | past due | active   |

Scenario: with the flag off a status set by invoicing changes the row as today
  Given subscription S1 with status active
  And subscription_changes_as_events is off for S1
  When invoicing sets S1's status to past due through billing
  Then S1's subscriptions row holds status past due
```

- Invoicing's contract for `POST /subscriptions/{id}/status` runs in billing's build and passes.

Black-box: none.

Constraints: the endpoint applies the same checks billing applies to its own status changes today (t92).

Depends on: E1.2 Keep a cancellation in the subscription's history (same write path).

## E1.4 Keep the changes a support agent makes, naming the agent

As a support agent, I need a change I make for a customer kept with my
id, so that a colleague can tell the customer who changed it.

Acceptance:

```gherkin
Scenario Outline: a change made through the dashboard names the agent
  Given subscription S1 on plan Starter, active, with next charge date 2027-01-15
  And subscription_changes_as_events is on for S1
  When support agent A7 <change> through the dashboard
  Then S1's history ends with an entry "<what>"
  And that entry's by is support:A7

  Examples:
    | change                                   | what                                                  |
    | changes S1 to plan Team                  | plan changed from Starter to Team                     |
    | cancels S1                               | cancelled                                             |
    | moves S1's next charge date to 2027-02-01 | next charge date moved from 2027-01-15 to 2027-02-01 |

Scenario: with the flag off a date moved by an agent changes the row as today
  Given subscription S1 with next charge date 2027-01-15
  And subscription_changes_as_events is off for S1
  When support agent A7 moves S1's next charge date to 2027-02-01 through the dashboard
  Then S1's subscriptions row holds next charge date 2027-02-01
```

- The dashboard's contract for the plan change, cancel and `POST /subscriptions/{id}/next-charge-date` endpoints runs in billing's build and passes.

Black-box: none.

Depends on: E1.3 Keep the status changes invoicing makes (same write path).

## E1.5 Refuse direct writes once invoicing and the dashboard write through billing

As a support agent, I need no change to reach a subscription outside
billing, so that the history I read holds every change.

Acceptance:

```gherkin
Scenario Outline: a direct write to the subscriptions table is refused after the switch
  Given the switch to events has been made
  And subscription S1, active
  When <role>'s database role sets S1's status to past due in the subscriptions table
  Then the write is refused
  And S1's subscriptions row still holds status active
  And S1's history has no entry "status changed from active to past due"

  Examples:
    | role      |
    | invoicing |
    | dashboard |
```

- After the switch, invoicing's and the dashboard's database roles can still read the subscriptions table.

Black-box: the direct write by invoicing (E1's unhappy path).

Constraints:
- At the switch, the write grants are revoked before `subscription_changes_as_events` goes on for any subscription.
- The switch is made only after both teams' contracts (E1.3, E1.4) pass against their released code.

Depends on: E1.4 Keep the changes a support agent makes, naming the agent.

## E1.6 Serve the current subscription to invoicing and the dashboard

As a support agent, I need the dashboard to read a subscription from
billing, so that what I see stays right when billing's storage changes.

Acceptance:
- `GET /subscriptions/{id}` answers with the plan, price, status and next charge date that the subscriptions row holds.
- An unknown id answers 404 with `{"error": "subscription not found"}`.
- Invoicing's and the dashboard's contracts for `GET /subscriptions/{id}` run in billing's build and pass.

Black-box: none.

Depends on: E1.1 Keep a plan change in the subscription's history.

## E1.7 Refuse direct reads once both teams read through billing

As a support agent, I need nothing reading subscriptions behind
billing's back, so that billing can change how it stores them without
breaking the dashboard.

Acceptance:
- Invoicing's and the dashboard's database roles hold no privilege on the subscriptions table.
- A read of the subscriptions table by either role is refused.

Black-box: none.

Constraints: this ships only after both teams have released their move to `GET /subscriptions/{id}`, on the date announced to them (t57).

Depends on: E1.6 Serve the current subscription to invoicing and the dashboard.

## E1.8 Bring over the 400,000 existing subscriptions

As a support agent, I need every existing subscription to start its
history from what it holds today, so that I can answer for a customer
who signed up before history existed.

Out of scope: history from before the migration. None exists.

Acceptance:
- A dry run writes a file listing, for each subscription, the "brought over" event it would store, and stores nothing.
- The real run stores one event per subscription, and S1's history then begins with an entry "history began: plan Basic at 100.00 XTS a month, active, next charge 2027-01-15" for a subscription S1 holding those values.
- A second run stores nothing for a subscription already brought over.
- The comparison report lists every subscription whose row differs from what its events give, and it lists none after the run.

Black-box: none (t105).

Constraints:
- Each batch of events is stored in one write.
- The script runs with `subscription_changes_as_events` off for every subscription.

Notes: rows that change after a subscription is brought over are caught by E1.10's reconcile before the flag goes on.

Depends on: E1.1 Keep a plan change in the subscription's history.

## E1.9 Keep what a customer was on through the plan rename

As a support agent, I need earlier entries to keep the plan name of
their time, so that I can tell the customer what they were actually on.

Acceptance:

```gherkin
Scenario Outline: a renamed plan keeps its old name in earlier entries
  Given subscription S1 brought over on plan <old> at 100.00 XTS a month
  When the plan rename renames <old> to <new>
  Then S1's history still has an entry "history began: plan <old> at 100.00 XTS a month, active, next charge 2027-01-15"
  And S1's history ends with an entry "plan renamed from <old> to <new>"
  And S1's subscriptions row holds plan <new>
  And S1's subscriptions row holds price 100.00 XTS

  Examples:
    | old   | new     |
    | Basic | Starter |
    | Pro   | Team    |

Scenario: renaming a plan that does not exist changes nothing
  Given subscription S1 on plan Basic
  When the plan rename renames Gold to Platinum
  Then the command fails with "no plan named Gold"
  And S1's history has no entry "plan renamed from Gold to Platinum"
```

Black-box: the Basic to Starter rename, and the rename of a plan that does not exist.

Constraints: the rename runs only after E1.8's comparison report lists no differences (t89).

Depends on: E1.8 Bring over the 400,000 existing subscriptions.

## E1.10 Keep the history whole across a stop

As a support agent, I need a change made while history was stopped to
show up, so that I am never told a subscription is unchanged when it
changed.

Acceptance:

```gherkin
Scenario: a change made during a stop shows as one entry
  Given subscription S1 on plan Starter with history
  And subscription_changes_as_events is off for S1
  And the customer changed S1 to plan Team
  When the reconcile runs for S1
  Then S1's history ends with an entry "changed while history was stopped: plan Team"
  And that entry's by is billing
  And S1's history has no entry "plan changed from Starter to Team"

Scenario: a subscription unchanged during a stop gets no entry
  Given subscription S1 on plan Starter with history
  And subscription_changes_as_events is off for S1
  When the reconcile runs for S1
  Then S1's history ends with the same entry as before the reconcile
```

Black-box: both scenarios.

Constraints: `subscription_changes_as_events` goes back on for a subscription only after the reconcile has run for it.

Depends on: E1.4 Keep the changes a support agent makes, naming the agent (same write path).

---

# Epic E2: Rebuild a past month's revenue

As a finance analyst, I need the amounts actually charged in any past
month rebuilt, so that a closed month can be checked or restated when
it is questioned.

Out of scope:
- Refunds and chargebacks (owner, t34).
- Converting between currencies (t37).
- Restating a month inside billing. Finance restates in its own ledger (owner, t31).

## Verification

- **Entry points:**
  - the nightly charge run inside billing (owner, t28);
  - `GET /revenue/{yyyy-MM}` (the session's pick; t26);
  - `POST /customers/{id}/erasure`, called by the dashboard (owner, t101; t119);
  - a billing command that fetches charges captured at the processor (t135).
- **What is observed:**
  - the revenue response;
  - the requests the processor stub received;
  - the history;
  - the customers row.
- **What is stubbed:** the card processor (t11). Billing runs against a
  real Postgres (t10).
- **Contract tests:** consumer-side contract tests cover only the
  processor calls billing makes: charge, list captured charges, delete
  card (testing__contract#identify-what-you-use; t14). They are checked
  against the processor's published spec
  (testing__contract#validate-against-artifact; owner t95; t115).
- **Black-box budget:** one pair per boundary (t22). The pairs live in
  the stories:
  - the charge run's pair in E2.1 (t24);
  - revenue's happy path in E2.3;
  - revenue's unhappy path in E2.5 (t23);
  - the fetch command's pair in E2.4;
  - erasure's pair in E2.5.
- **Time:**
  - Which charges fall in a month is tested as a computation with the
    times passed in (time-in-tests#how-tests-get-times; t16).
  - The charge run reads the clock once per run and passes "now" to the
    due decision and the 23-hour decision
    (time-in-tests#clock-in-coordination-only; t17).
  - Black-box data is dated far from month ends
    (time-in-tests#fixed-times-far-from-boundaries; t18).
  - The month computation is tested at moments that fall in different
    months in UTC and in Stockholm, and with inputs from east and west
    of Stockholm (utc-computation#test-east-and-west; t20).
- **Proven in unit tests:** the due decision, the 23-hour decision, the
  month cut, the totals per currency, and deciding the erasure events
  (testing#push-tests-down; t21).
- **What the actor does next:** finance matches each line to the
  processor's payout report by the processor's charge id, and compares
  each total with the booked figure (owner, t31).

```gherkin
Scenario: a past month's revenue is the charges captured in it
  Given a charge "ch_1" of 100.00 XTS to S1 captured at 2026-03-10T12:00:00Z
  And a charge "ch_2" of 40.00 XTS to S2 captured at 2026-04-10T12:00:00Z
  When finance asks for the revenue of 2026-03
  Then the total for XTS is 100.00
  And the month lists one line: "ch_1", S1, 100.00 XTS, captured 2026-03-10T12:00:00Z

Scenario: an erased customer's charge still counts and names nobody
  Given customer C named "Ada Lind" with email "ada@example.com" and card reference "card_77"
  And C's subscription S1, cancelled
  And a charge "ch_1" of 100.00 XTS to S1 captured at 2026-03-10T12:00:00Z
  And a support agent has erased C
  When finance asks for the revenue of 2026-03
  Then the total for XTS is 100.00
  And the month lists "ch_1" under an id other than S1
  And the response holds none of "Ada Lind", "ada@example.com" or "card_77"
```

## Architecture

| Question | Decision | Who decided |
|---|---|---|
| Capabilities | `charges` charges due subscriptions at the card processor | domain-first-packaging#identify-domains; prompt: "Charges go to a card processor" (t42) |
| | `revenue` rebuilds a past month | prompt: "Finance can rebuild the revenue for any past month" (t43) |
| | `erasure` erases a customer on request; the name stresses the legal act asked for | domain-first-packaging#name-for-domain; the session's pick, owner deferred (t106) |
| | `cardprocessor` is the package that talks to the processor, named for exactly who it talks to | domain-first-packaging#name-for-domain; the session's pick, owner deferred (t107) |
| | The processor's types stay inside `cardprocessor` | domain-first-packaging#wrap-external-at-boundary (t44) |
| | A coordinating layer hands captured charges to `revenue` | domain-first-packaging#no-sibling-domain-imports (t45) |
| Exports | A month's revenue is `revenue.Month` | domain-first-packaging#exports-extend-package-name (t48) |
| Charge path, in order | The nightly run stores one "charge due" event per subscription and due date, and the store refuses a second | tenets/design-for-replay.md, Terms (t61); this rule has no id there |
| | The one exception: when every earlier "charge due" for that pair is recorded as "never sent", a new one is stored. A captured charge, or one whose outcome is unknown, still blocks. | owner, t152 |
| | The new attempt's idempotency key is the new "charge due" event's id plus the reaction's name | design-for-replay#outside-effect-once-per-event; the session's pick, owner deferred (t151) |
| | Then the charge reaction calls the processor | design-for-replay#act-only-after-stored (t62) |
| | The idempotency key is the "charge due" event's id plus the reaction's name | design-for-replay#outside-effect-once-per-event (t112) |
| | The processor's answer is stored as "charge captured" or "charge declined", with charge id, amount, currency and capture time, before the next charge date moves | tenets/design-for-replay.md, Outside work that cannot be undone (t63); this rule has no id there |
| | A reaction that keeps failing raises an alert, never a silent retry | tenets/design-for-replay.md, Storing the event is the moment of change (t64); this rule has no id there |
| | A "charge due" still unanswered 23 hours after its first call is not retried and goes to a person. The processor remembers keys for 24 hours (owner, t95), and "a charge must never go out twice" (owner, t28). | tenets/practicality-beats-purity.md, Robust in proportion to what a failure costs (t113); this rule has no id there |
| | A flag is switched only while the nightly run is not running | owner, t28 (t114) |
| Processor inputs | The processor answers in the same call, so nothing is acknowledged there | owner, t95, t96 (t116) |
| | Finance works from what billing stored, even if the processor later changes or drops its record (accepted loss, owner t97: "Finance works from what billing stored … if it did, billing's stored record still stands.") | owner, t97 |
| | Charges fetched from the processor are matched by its charge id, so a second fetch stores nothing new | the session's pick: processor charge ids are unique (t142) |
| | A fetch period is given as Stockholm dates | owner, t31 (t148) |
| Clock and zone | A month is cut in Europe/Stockholm, because finance closes each month in Stockholm time | utc-computation#utc-unless-one-zone-matters; owner, t2, t31 (t19) |
| | The charge month is set by the processor's capture time | owner, t32 |
| | The capture time is kept without its offset | owner, t33 (t68) |
| | The nightly run takes today's date in Europe/Stockholm | owner, t98 (t117) |
| Revenue | Successful charges only | owner, t34 |
| | One total per currency, and each charge keeps the processor's currency | the session's pick, owner deferred (t37) |
| Erasure | Name, email and card reference stay in the customers table and never go into an event | the session's pick: erasure touches fewer events (t118); the data lives in billing's customers table (owner, t100) |
| | A support agent asks for it through the dashboard | owner, t101 (t119) |
| | It is refused while the customer has an active subscription | owner, t102 (t120) |
| | It deletes the stored card at the processor, as a reaction after the tombstone, recorded as "card deleted" | owner, t103 (t121); design-for-replay#act-only-after-stored (t143) |
| | The customer's charges move to one new random id, with no link kept between the two ids. Subscription ids sit beside names in invoicing and the dashboard, so they could be linked back. | the session's pick, owner deferred (t122, t144) |
| | The tombstone and the charges stored again under the new id go in one write | the session's pick: there is never a moment with neither (t123) |
| | An erased customer's subscription history answers 404 | follows t65 (t139) |
| Stop | While stopped, today's nightly job charges as it does now | owner, t94 (t126) |
| | Before `charges_from_stored_events` goes back on, the charges captured during the stop are fetched from the processor and stored | owner, t127 |
| Rollback | The charge path, revenue and erasure each ship and roll back on their own | many-more-much-smaller-steps#shared-rollback-fate (t70) |
| Flags | The nightly run through stored charge events is behind `charges_from_stored_events` | flag-your-changes#decide-what-needs-flag, flag-your-changes#name-and-classify-flag (t73, t76) |
| | It is a rollout flag | flag-your-changes#name-and-classify-flag (t77) |
| | It defaults to off and is tested both on and off | flag-your-changes#wire-behind-flag-off (t78) |
| | It is activated progressively | flag-your-changes#activate-progressively (t79) |
| | It is removed once fully on | flag-your-changes#remove-rollout-flags (t80) |
| | The revenue and erasure endpoints get no flag | flag-your-changes#decide-what-needs-flag (t74) |
| Signals | An alert fires on two captured charges for one subscription and due date | dont-fly-blind#no-failure-signals (t83) |
| | An alert fires on "charge due" events still without an answer an hour after the run | dont-fly-blind#vanity-metrics (t84) |
| First slice | There is no slice 0 | thin-vertical-slice#needs-slice-zero (t86) |
| | Cut into the parts the prompt names, most wanted first. All slices are vertical, and no cut was made for size. | thin-vertical-slice#one-slice-not-split (t88) |

E2.1 is slice 1, the walking skeleton. Every other E2 story is vertical.

---

## E2.1 Charge a due subscription once and keep the processor's answer

Slice 1, the walking skeleton.

As a finance analyst, I need each charge kept with the processor's
answer, so that a month can later be rebuilt from what was actually
captured.

Out of scope: a charge left without an answer (E2.2).

Acceptance:

```gherkin
Background:
  Given subscription S1 active at 100.00 XTS a month with next charge date 2020-01-15

Scenario: a due subscription is charged once
  Given charges_from_stored_events is on
  When the nightly run runs
  Then the card processor received one charge of 100.00 XTS for S1
  And S1's history ends with an entry "charged 100.00 XTS"

Scenario: a run stopped after the processor accepted charges once
  Given charges_from_stored_events is on
  And the processor accepted S1's charge for 2020-01-15 before billing stored its answer
  When the nightly run runs again
  Then the card processor captured one charge for S1
  And S1's history has one entry "charged 100.00 XTS"

Scenario: a declined charge is kept with the processor's reason
  Given charges_from_stored_events is on
  And the processor declines charges for S1 with "insufficient funds"
  When the nightly run runs
  Then S1's history ends with an entry "charge of 100.00 XTS declined: insufficient funds"

Scenario: with the flag off the nightly job charges as today
  Given charges_from_stored_events is off
  When the nightly run runs
  Then the card processor received one charge of 100.00 XTS for S1 with S1's id in its metadata
```

```gherkin
Scenario Outline: a subscription is due once its date has come in Stockholm
  Given subscription S2 with next charge date <date>
  When the nightly run runs at <now>
  Then S2 is <outcome>

  Examples:
    | date       | now                  | outcome     |
    | 2026-01-15 | 2026-01-14T23:30:00Z | charged     |
    | 2026-01-15 | 2026-01-14T22:30:00Z | not charged |
    | 2026-07-15 | 2026-07-14T22:30:00Z | charged     |
    | 2026-07-15 | 2026-07-14T21:30:00Z | not charged |
```

Black-box: the charge run's pair, the first two scenarios.

Constraints:
- The store refuses a second "charge due" for the same subscription and due date, except as E2.7 allows after "never sent".
- The processor call passes the "charge due" event's id plus the reaction's name as its idempotency key.
- The next charge date moves only after "charge captured" is stored.

Notes: the processor stub records each request with its idempotency key, and it answers a repeated key with the first answer, as the processor does.

Depends on: E1.1 Keep a plan change in the subscription's history (event table, history endpoint).

## E2.2 Stop retrying a charge the processor has not answered after 23 hours

As a customer, I need billing to stop sending a charge it cannot
confirm once the processor would forget it, so that I am never charged
twice.

Out of scope: what the person records after checking at the processor (E2.6).

Acceptance:

```gherkin
Scenario Outline: an unanswered charge is retried until 23 hours have passed
  Given S1's "charge due" for 2026-01-15 first sent at 2026-01-15T01:00:00Z with no answer stored
  When the nightly run runs at <now>
  Then <outcome>

  Examples:
    | now                  | outcome                                                                                       |
    | 2026-01-15T23:59:59Z | the processor receives S1's charge again with the same idempotency key                        |
    | 2026-01-16T00:00:00Z | S1's history ends with an entry "charge of 100.00 XTS handed to a person: no answer from the processor" |
```

- At 2026-01-16T00:00:00Z the processor receives no charge for S1, and an alert names S1 and the due date.

Black-box: none.

Depends on: E2.1 Charge a due subscription once and keep the processor's answer.

## E2.3 Rebuild a past month's revenue

As a finance analyst, I need a past month's captured charges and their
totals, so that I can check the month against the books.

Acceptance:

```gherkin
Scenario: a past month's revenue is the charges captured in it
  Given a charge "ch_1" of 100.00 XTS to S1 captured at 2026-03-10T12:00:00Z
  And a charge "ch_2" of 40.00 XTS to S2 captured at 2026-04-10T12:00:00Z
  When finance asks for the revenue of 2026-03
  Then the total for XTS is 100.00
  And the month lists one line: "ch_1", S1, 100.00 XTS, captured 2026-03-10T12:00:00Z

Scenario: a declined charge is not revenue
  Given a charge of 40.00 XTS to S2 declined at 2026-03-12T12:00:00Z
  When finance asks for the revenue of 2026-03
  Then the month lists no line for S2

Scenario Outline: a charge falls in the Stockholm month of its capture
  Given a charge of 10.00 XTS captured at <captured>
  When finance asks for the revenue of <month>
  Then the month lists that charge

  Examples:
    | captured                  | month   |
    | 2026-03-31T21:59:59Z      | 2026-03 |
    | 2026-03-31T22:00:00Z      | 2026-04 |
    | 2026-01-31T22:59:59Z      | 2026-01 |
    | 2026-01-31T23:00:00Z      | 2026-02 |
    | 2026-02-28T19:30:00-05:00 | 2026-03 |
    | 2026-03-01T01:30:00+03:00 | 2026-02 |

Scenario Outline: a month that has not closed in Stockholm is refused
  When finance asks for the revenue of 2026-03 at <now>
  Then the response is <response>

  Examples:
    | now                  | response                                    |
    | 2026-03-31T21:59:59Z | 400 with "month has not ended"              |
    | 2026-03-31T22:00:00Z | 200 with the month's lines and totals       |
```

- Each line holds the processor's charge id, the subscription id, the amount, the currency and the capture time in UTC.
- With charges in two currencies, the month has one total per currency.
- `GET /revenue/2026-13` answers 400 with `{"error": "not a month"}`.

Black-box: the first scenario (revenue's happy path).

Depends on: E2.1 Charge a due subscription once and keep the processor's answer.

## E2.4 Bring in the charges the processor captured in a period

As a finance analyst, I need charges captured while billing was not
recording them brought in, so that a month with a stop in it still
adds up.

Acceptance:

```gherkin
Scenario: a charge captured during a stop is brought in
  Given the processor holds charge "ch_9" of 100.00 XTS for S1 captured at 2026-03-10T12:00:00Z
  And billing has no record of "ch_9"
  When the fetch runs for 2026-03-01 to 2026-03-31
  Then the revenue of 2026-03 lists "ch_9" for 100.00 XTS
  And S1's history has an entry "charged 100.00 XTS"

Scenario: a second fetch stores nothing new
  Given billing already holds charge "ch_9" for S1
  When the fetch runs for 2026-03-01 to 2026-03-31
  Then the revenue of 2026-03 lists "ch_9" once
```

Black-box: both scenarios (the fetch command's pair).

- Run once from the processor's earliest record up to the switch, the fetch brings in every charge captured before go-live, so months before the switch can be rebuilt (owner, t146).

Constraints: `charges_from_stored_events` goes back on only after the fetch has run for the stop's period (t127).

Depends on: E2.3 Rebuild a past month's revenue.

## E2.5 Erase a customer while their amounts stay for the books

As a customer who asked to be erased, I need my name, email and card
gone from billing, so that billing no longer holds who I am.

Acceptance:

```gherkin
Background:
  Given customer C named "Ada Lind" with email "ada@example.com" and card reference "card_77"
  And a charge "ch_1" of 100.00 XTS to C's subscription S1 captured at 2026-03-10T12:00:00Z

Scenario: an erased customer is gone and their charge still counts
  Given S1 is cancelled
  When a support agent asks billing to erase C
  Then C's customers row holds none of "Ada Lind", "ada@example.com" or "card_77"
  And the card processor received a deletion of card "card_77"
  And S1's history answers 404
  And the revenue of 2026-03 lists "ch_1" for 100.00 XTS under an id other than S1
  And the revenue of 2026-03 holds none of "Ada Lind", "ada@example.com" or "card_77"

Scenario: a customer with an active subscription is not erased
  Given S1 is active
  When a support agent asks billing to erase C
  Then the response is 409 with "customer has an active subscription"
  And C's customers row still holds "Ada Lind"
  And the card processor received no card deletion
```

Black-box: both scenarios. The first is also revenue's unhappy path (t23).

Constraints:
- The tombstone and the charges stored again under the new id are stored in one write.
- No table, log or event holds both the old and the new id.
- The card deletion is a reaction after the tombstone, passes an idempotency key and is recorded as "card deleted".

Depends on: E2.3 Rebuild a past month's revenue.

## E2.6 Record what the processor shows for a charge handed to a person

As a finance analyst, I need the outcome of a charge billing could not
confirm recorded from the processor's own record, so that the month
holds exactly what was captured.

Out of scope: charging again after "never sent" (E2.7).

Acceptance:

```gherkin
Background:
  Given S1's charge of 100.00 XTS for 2020-01-15 handed to a person

Scenario: a charge the processor captured is recorded as captured
  When the person records the charge as captured with charge id "ch_5"
  Then S1's history ends with an entry "charged 100.00 XTS"
  And the revenue of the charge's capture month lists "ch_5"

Scenario: a charge the processor never received is recorded as never sent
  When the person records the charge as never sent
  Then S1's history ends with an entry "charge of 100.00 XTS never sent"
  And the card processor received no charge for S1
```

- Recording an outcome for a charge that already has one answers 409 with `{"error": "charge already has an answer"}`.

Black-box: none.

Constraints: the capture time and amount stored for "captured" come from the processor's record of "ch_5", fetched by billing, not typed by the person.

Notes: the outcome is recorded at `POST /charges/{charge due id}/outcome` (t150).

Depends on: E2.2 Stop retrying a charge the processor has not answered after 23 hours.

## E2.7 Charge again a charge that was never sent

As a finance analyst, I need a charge that never reached the processor
sent again, so that the month holds the money that was owed.

Acceptance:

```gherkin
Scenario: a charge recorded as never sent is charged again
  Given subscription S1 active at 100.00 XTS a month with next charge date 2020-01-15
  And S1's charge for 2020-01-15 recorded as never sent
  When the nightly run runs
  Then the card processor received one charge of 100.00 XTS for S1 with a new idempotency key
  And S1's history ends with an entry "charged 100.00 XTS"

Scenario Outline: an earlier attempt that may have moved money blocks a second charge
  Given subscription S1 active at 100.00 XTS a month with next charge date 2020-01-15
  And S1's charge for 2020-01-15 <earlier>
  When the nightly run runs
  Then the card processor received no new charge for S1 for 2020-01-15

  Examples:
    | earlier                               |
    | captured                              |
    | handed to a person, no outcome stored |
```

Black-box: none.

Constraints:
- The store refuses a second "charge due" for a subscription and due date unless every earlier one for that pair is recorded as "never sent".
- The new attempt is a new "charge due" event, so its idempotency key is that event's id plus the reaction's name (t151).

Depends on: E2.6 Record what the processor shows for a charge handed to a person.

---

# Dependencies

- E1.1 comes first.
- The subscriptions write-path chain is serial, because each story edits the same deciding code and projector:
  - E1.2 → E1.3 → E1.4 → E1.5;
  - E1.10 follows E1.4;
  - E2.1 also changes the projector (moving the next charge date), so it lands after E1.1 in that same serial chain.
- These can run in parallel with that chain once E1.1 has landed:
  - E1.6, then E1.7 (read path);
  - E1.8 (one-off script), then E1.9;
  - E2.3 and E2.4 (revenue capability).
- E2.2 follows E2.1, E2.6 follows E2.2, and E2.7 follows E2.6.
- E2.5 follows E2.3.
- Shared resources are settled above: schema migration numbering and the serial write path (t141), the error shape (t134), and the history entry shape (t130 to t133).

# Late decisions

| Decision | Who decided |
|---|---|
| Revenue for a month that has not closed in Stockholm time is refused with 400 "month has not ended" | owner, t145 |
| Charges captured before go-live are fetched back to the processor's earliest record | owner, t146 |
| A person looks up a handed-over charge at the processor by its idempotency key and records "captured" with its charge id, or "never sent" (E2.6) | owner, t147 |
| The outcome is recorded at `POST /charges/{charge due id}/outcome` | the session's pick: one resource per charge (t150) |
| The stories are approved as written, with E2.6 added | owner, t149 |
| A charge recorded as "never sent" is charged again by the next nightly run for the same due date, because no money moved. Only "never sent" lifts the block; a captured charge, or one whose outcome is unknown, still blocks a second (E2.7) | owner, t152 |
| The new attempt is a new "charge due" event, so its key is that event's id plus the reaction's name | design-for-replay#outside-effect-once-per-event; the session's pick, owner deferred (t151) |
