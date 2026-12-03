# Subscription history: design and stories

Every design line names who decided it:

- a thread number (tN) for the owner's answer in the definition session;
- a rule step as `<strategy>#<id>`, cited from the project's guidance;
- "the session's pick, owner deferred" for a question the owner handed back;
- "the session's pick" for a builder's choice that changes nothing an actor can do.

The two epics share one design, because they share one event store and one write path.

## Facts given by the owner

- The service is "written in Kotlin with Spring and Postgres, and it runs on Kubernetes" (prompt).
- Charges run nightly, and a charge must never go out twice (t1).
- The card processor accepts an idempotency key and remembers it for 24 hours (t74).
- Months close in Stockholm time (t3, t24).
- The service has no refunds (t24).
- The row holds a stable plan code. The rename is Basic → Starter and Pro → Team, with prices unchanged (t5, t83).
- Invoicing and the dashboard each connect to Postgres under their own database role (t71).
- Invoicing and the dashboard update plan, price, status and next charge date, and invoicing sometimes deletes rows (t100).

## Assumptions (no code access; recorded at the owner's request, t1, t7)

- **AS1.** The billing service has an HTTP API through which plan changes and cancellations are made today. Affects A1, A5.
- **AS2.** The nightly charge run is code in this service. It charges each subscription whose next charge date has come. Affects B1a, B2.
- **AS3.** Today the service keeps no record of a charge beyond moving the next charge date forward. Affects B1a, B5.
- **AS4.** Subscription rows hold a customer id. The customer's name, email and card reference live elsewhere in this service. Affects B7.
- **AS5.** Billing already receives erasure requests over HTTP (t81) and removes the name, email and card reference it keeps. Affects B7.
- **AS6.** The statuses `active` and `cancelled` exist. The scenarios use them as example values. Affects A2, A5.

## Open decisions for the user

None. Every question in the session was answered or handed back. Three tenet exceptions in the Architecture section still need one reviewer's agreement besides the owner's (practicality-beats-purity#self-approved-deviation).

---

# Epic A: Support can see everything that happened to a subscription

As a support agent, I need every change to a customer's subscription kept, so that I can settle a customer's billing dispute. (t2)

Out of scope (t5, t75, t79):

- No change to plans, prices, or how a price is chosen; the rename only changes names.
- No new revenue reporting or dashboards for finance beyond rebuilding a month's figures.
- No change to who may request erasure or how the request is received.
- What happens after a card is declined stays as it is today (t75).
- No import of past charges from the processor's records. History starts at the migration (t79).

## Verification

- **Entry points.**
  - `GET /subscriptions/{id}/history` (t30, t111).
  - Direct writes to the `subscriptions` table under the `invoicing` and `dashboard` database roles. Here the database itself is the entry point (t88), until A7 closes the table.
- **Observed state.** The history response. Each entry has these fields:
  - `at`: a UTC instant.
  - `kind`: one of created, changed, deleted, brought-over, charged, declined, recording-paused, recording-resumed or erased.
  - `source`: one of billing-api, invoicing, dashboard, migration, charge-run or erasure.
  - `actor`: the agent or customer the caller passed, if any (t104).
  - `before` and `after`: each holds plan (code, name then, name now), price, status and next charge date.
  - For charges: amount, processor charge id and processor time.
- **What runs for real.** The service and its Postgres run for real; Postgres runs in Testcontainers (t10, t115). Epic A stubs nothing, because the processor is not on its path.
- **Black-box pair, history endpoint** (testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy):
  - Happy: a plan change made through billing's API is listed, oldest first. It shows the plan's name then and now, the old and new price, its time, and its source and actor (t29).

    The approved draft in t29 used dates from 2019. A change made through the API carries the real time of the request, so the black-box test checks the time of the change instead (t18). The dated cases are proven in unit tests.
  - Unhappy: a plan change that invoicing wrote straight to the table is listed with source invoicing (t28).
- **Black-box pair, direct writes** (until A7):
  - Happy: the dashboard's direct status update is listed with source dashboard.
  - Unhappy: invoicing deletes a row, and the history keeps the whole row with source invoicing (t90).
- **What the actor does next.**
  - With each entry, support quotes when it happened and who made it to the customer (t25).
  - With a "recording paused" entry, support tells the customer the record for those days is incomplete, then checks invoicing's invoices for the period (t120).
  - With an "erased" entry, support tells the customer billing no longer holds their name, email or card reference, and says amounts and dates are kept for the books under an anonymous id if asked (t121).
- **Time.**
  - Rebuilding state as of an instant is a computation with the instant passed in (t15, time-in-tests#how-tests-get-times).
  - Black-box data is dated years back and far from month ends (t18, time-in-tests#fixed-times-far-from-boundaries).
  - The tests never set a clock (t17, time-in-tests#controlled-clock-as-collaborator).
- **Unit layer.** These are proven in unit tests, not through the entry point (t19, testing#push-tests-down, testing#layer-by-what-you-verify):
  - rebuilding state as of an instant;
  - picking a plan's name at an instant;
  - merging recording markers into a history.
- **Languages.** Unit tests are Kotlin on JUnit 5 (t9). Black-box tests are Kotlin (t8).
- **Contracts.** Invoicing's and the dashboard's expectations of billing's write API run as provider-side contract tests in billing's suite (t13, testing__contract#collect-consumer-contracts).

---

# Epic B: Finance can reconcile any past month

As a finance analyst, I need each subscription's billing as it stood on any past date, so that I can reconcile a past month's revenue against the card processor's settlements. (t3)

Out of scope: the same lines as Epic A.

## Verification

- **Entry points.**
  - The charge run, started for a business date given as input (t17).
  - `GET /revenue/{yyyy-mm}` (t31, t113).
  - `GET /subscriptions/{id}/as-of/{instant}` (t112).
  - The erasure request billing already receives (AS5).
- **Observed state.**
  - The calls the processor stub received.
  - The subscription's history and next charge date.
  - The month response: its lines (processor charge id, amount, processor time, plan, and the subscription id or an anonymous id), its total, and its unaccounted periods.
- **Stubs.** The card processor is stubbed at its HTTP boundary with WireMock (t11, t116). The service and Postgres run for real (t10).
- **Contracts.** Consumer contract tests cover only the processor calls and responses the charge run uses: the charge call with its idempotency key, an accepted charge, a decline, and an unavailable answer (t12, testing__contract#identify-what-you-use). There is no compliance suite (t14).
- **Black-box pair, charge run:**
  - Happy: a due subscription is charged once, the charge is kept, and the next charge date moves forward (t29).
  - Unhappy: a run stops after the processor accepted a charge and is run again, and the processor receives no second charge (t20).
- **Black-box pair, month read:**
  - Happy: a past month lists its charge and total (t29).
  - Unhappy: an erased customer's charge is still counted (t21). It lands with B7.
- **Black-box pair, as-of read:** B6 adds it, because no other story reaches that boundary.
- **Mechanism for the unhappy charge run.**
  - The test runs the charge run as a process.
  - The processor stub accepts the charge but holds its answer, and the test stops the process.
  - The stub answers a repeated idempotency key with the first result.
- **What the actor does next.**
  - With each charge line, finance matches it to a settlement by the processor's charge id (t26).
  - With an as-of state, finance compares the plan and price at that instant against the charge line, and raises a correction when they differ (t118).
  - With each unaccounted period, finance pulls the processor's settlements for it and reconciles by hand before the month closes in Stockholm time (t119).
- **Time.**
  - The month a charge falls in is a computation with the instant passed in (t16).
  - Month tests use instants with offsets east and west of Stockholm, per utc-computation#test-east-and-west.
  - Whether a month has closed is a computation with "now" passed in (time-in-tests#how-tests-get-times).
- **Unit layer.** These are proven in unit tests: the month a charge falls in, a month's total, unaccounted periods, the retry policy, and whether a month has closed (t19).
- **Languages.** The same as Epic A (t8, t9).

---

# Architecture (both epics)

## Capabilities and names

- `subscriptions` owns each subscription and every change to it. Decided by domain-first-packaging#identify-domains (t32). Named from the prompt's noun (t33).
- `charges` owns charging cards on the nightly run. Decided by domain-first-packaging#identify-domains (t34). Named from the prompt: "Charges go to a card processor" (t35).
- `plans` owns plans and their names over time. Decided by domain-first-packaging#identify-domains (t36). Named from the prompt: "Plans are being renamed" (t37).
- `revenue` owns a month's revenue. Decided by domain-first-packaging#identify-domains (t38). Named from the prompt: "rebuild the revenue for any past month" (t39).
- `erasure` owns handling erasure requests. Named by the session's pick, owner deferred: it names the legal act (t84, t91).
  - Candidates rejected: `forgetting` (vague about what is kept), `privacyRequests` (suggests access requests), `anonymisation` (support history is removed, not anonymised).
- The processor client lives inside `charges`, and no processor type leaves it (t40, domain-first-packaging#wrap-external-at-boundary).
- No capability imports another. The HTTP handlers and the charge run coordinate between them (t41, domain-first-packaging#no-sibling-domain-imports).
- Each package exports only what the handlers and the charge run call (t66, intentionally-public#default-unexported).

## Computation and coordination

- Deciding which events a request produces and applying an event to state are pure functions. So are state as of an instant, the month of a charge, a month's total and unaccounted periods. All are kept apart from storing (t42, compute-or-coordinate#logic-apart-from-collaborators).
- The charge run, the HTTP handlers and the erasure handler receive their event store, processor client and clock already set up (t43, testing__unit#collaborators-received-set-up).

## Ownership of subscription data

- The billing service is the one owner of subscription data (t44, boundary-communication#single-owner).
- The dashboard moves its reads and writes to billing's API. Owner: "The dashboard team will change their code if given a few weeks" (t22, t45).
- Invoicing moves to billing's API the same way (owner, t71).
- Once both have moved, their database grants are revoked (t96, boundary-communication#remove-back-doors). The rule's ordering comes from grow-dont-break#grow-then-prune-internal (t89).
- Billing's write API accepts exactly the values the table accepts today, including deletes (owner, t100; t109).
- Billing's API records the calling service from its credential, plus the agent or customer the caller passes (t104, the session's pick, owner deferred).
- **The bridge.** Until invoicing and the dashboard write through the API, a trigger on `subscriptions` stores an event for every write, from any writer, in the same transaction. The writer comes from the database role (t72, t88: the session's pick, owner deferred).
  - **Tenet exception 1, awaiting a reviewer.** The bridge breaks design-for-replay#state-only-from-projectors, because the writer changes state before its event exists.
    - What following the rule would cost: invoicing and the dashboard could not keep writing during the move, which requirement 4 forbids.
    - What breaking it gains: they notice nothing, and turning recording off leaves billing as it is today.
    - It ends when A7 lands.
- **After the move.** Billing stores each of its own changes as an event first, and its projector writes the row (t105, design-for-replay#state-only-from-projectors). This is a structural change with no flag (t106, guidance/index.md, flag-your-changes: skip for purely structural changes).

## Replay, and never charging twice

- Every change is stored as an event before anything reads or acts on it (t46, design-for-replay#act-only-after-stored).
- Each change event carries the whole subscription as it stood after the change (t47, the session's pick: an as-of read needs no fold).
- The charge run works in this order:
  1. Store ChargeDue (t48, design-for-replay#act-only-after-stored).
  2. Call the processor with the ChargeDue event's id plus "charge-run" as the idempotency key (t49, design-for-replay#outside-effect-once-per-event).
  3. Store ChargeSucceeded or ChargeDeclined (t50).
  4. Only then move the next charge date forward (t51, design-for-replay#state-only-from-projectors).
- The store refuses a second ChargeDue for the same subscription and charge date (t52, design-for-replay, Terms, "Unique values").

  This rule has no id.
- **The double-charge statement** (practicality-beats-purity, "Robust in proportion to what a failure costs", rule 1; owner t74, t99). No double charge is fixed by hand while the processor remembers the key, which is 24 hours. Only a run restarted after that window is put right by hand.
- **Retries.** When the processor is unavailable, the run retries up to 3 times with the same key, then leaves the charge for the next night. A declined card is only recorded; today's handling of declines stays as it is (owner, t75).
- **Erasure.**
  - Events are removed only through a tombstone event (t53, design-for-replay#events-unedited-tombstone-removal).
  - In one write, erasure stores a tombstone naming the customer's events, plus an event that re-records each charge under a new anonymous id (t97).
  - Each kept charge keeps its amount, processor time, plan and processor charge id (t98).
  - The name, email, card reference, customer id and subscription id are dropped (owner, t80, t102).
  - Bookkeeping law requires the transaction records to be kept (owner, t80).
  - The erasure request is answered after the tombstone is stored (owner, t81).
  - Support sees only "erased" with its instant (owner, t80).
- **The migration.**
  - It stores one SubscriptionMigrated event per subscription, and the store refuses a second (t93, design-for-replay, Terms, "Unique values").
  - It runs once history recording covers every subscription, so no change after a baseline goes unrecorded (t124, the session's pick).
  - It works in batches of 1,000 rows, each batch locked while its events are stored (t94, the session's pick, owner deferred).
  - It gets no flag (t92, flag-your-changes#decide-what-needs-flag).
  - **Tenet exception 2, awaiting a reviewer.** The batches depart from design-for-replay's section "Many records at once" (no id), which stores one import in a single write.
    - What following the rule would cost: invoicing would be blocked for minutes.
    - What breaking it gains: a writer waits one batch at most. A re-run resumes where a stopped run ended.
  - **Tenet exception 3, owner-accepted** (t87, practicality-beats-purity#undocumented-deviation). The one-off script skips its own black-box and unit tests.
    - What following the rule would cost: tests for code run once.
    - What breaking it gains: the speed the owner asked for.
    - How the result is checked instead: the query in A3 (t95).

## Clock and zone

- Every instant is stored in UTC (t54, utc-computation#convert-to-utc-on-entry).
- The month a charge falls in is worked out in Europe/Stockholm, passed in as an input. The reason: "finance closes each month in Stockholm time" (t24, t55, utc-computation#utc-unless-one-zone-matters).
- The charge run decides "today" exactly as today's code does (owner, t76).
- A charge's month comes from the processor's time on the charge, not ours (owner, t77, utc-computation#convert-to-utc-on-entry).
- No offset is kept beside it (owner, t78, utc-computation#keep-offset-people-read).
- The as-of read takes an instant with its offset, not a date (t110, the session's pick: no zone to choose).

## Failures

- The processor client turns the processor's errors into Declined and Unavailable. Nothing above it sees the processor's own errors (t56, failure-identity#translate-at-entry).
- Retrying Unavailable happens in a unit that wraps the client (failure-identity#translate-at-entry).
- Every error is JSON with an `error` identity and a `message` (t114, the session's pick: one shape everywhere). The identities are:
  - `not_found`: an unknown subscription (t57).
  - `month_open`: a month not yet closed in Stockholm (owner, t85).
  - `no_history_before`: an instant before a subscription's history begins, with that history's first instant (owner, t79).
  - `invalid`: a value the table refuses today (t109).

## Rollback, flags and signals

- History recording, the charge run's change, the migration and each endpoint ship and roll back on their own (t58, many-more-much-smaller-steps#shared-rollback-fate).
- The new endpoints have no flag (t59, flag-your-changes#decide-what-needs-flag).
- The charge run's change sits behind the rollout flag `charge_run_keyed_charges` (t60).
- History recording sits behind the rollout flag `subscription_history_recording` (t61). The trigger reads that flag from a settings row.
- Each flag widens by share of subscriptions, from one percent to all (t62, flag-your-changes#activate-progressively). Each is removed once fully on (t63, flag-your-changes#remove-rollout-flags).
- **Turning a flag off.**
  - Turning off `subscription_history_recording` leaves billing reading the old row with no lost charges.
  - Each change to its share stores a marker, and history reads show where recording was paused or partial (owner, t86; t108).
  - Each change to `charge_run_keyed_charges` stores a marker with the new share. The month read lists the periods when fewer than all charges were recorded (owner, t101; t107).
- **Signals.**
  - Each charge run reports how many subscriptions were due and how many were charged, declined or unavailable, and alerts when they don't add up (t64, dont-fly-blind#vanity-metrics).
  - A nightly check compares every subscription row with the state in its latest event and alerts on any mismatch (t65, dont-fly-blind#no-failure-signals).

## Reuse, reasoning, slices

- The implementer searches the code for an existing event store. With fewer than three, they write this one specifically (t68, earned-abstraction#search-before-implementing, earned-abstraction#keep-duplication-under-three).
- The feature's reasoning is kept in this design section (t67, say-it-once#feature-reasoning-in-design-doc).
- There is no slice 0: the event tables live in the Postgres already wired (t69, thin-vertical-slice#needs-slice-zero).
- Epic A is cut into the parts the owner's list names, most wanted first (t70, thin-vertical-slice#one-slice-not-split). A1 is slice 1, the walking skeleton.
- Epic B's slice 1 is cut by layer into B1a, recording charges behind `charge_run_keyed_charges`, and B1b, the month read (t117, thin-vertical-slice#one-slice-not-split).

  Size reason: about 550 changed lines uncut, against about 250 for code that handles money.
- Slice marks:
  - Vertical: A1 (slice 1), A2, A3, A4, A5, A7, A8, B2, B3, B4, B5, B6, B7.
  - Horizontal: B1a (slice 1a) and B1b (slice 1b, which shows use).
  - Structural: A6.

## Shared contracts (decided here so parallel stories don't collide)

- Events live in one table, `subscription_events`, one stream per subscription. Recording markers are stored once and merged into every history (the session's pick: one store).
- The history entry shape and the error shape are given above. Every story uses them.
- Each story's schema change takes the next free migration number at merge, in its own file (the session's pick: no renumbering).
- The trigger, billing's write path and the charge run's writes are one write path. Stories that change them run one after another (see the dependency summary).

---

# Stories

## A1. Show support every change billing makes to a subscription

Slice 1, the walking skeleton.

As a support agent, I need each change made through billing's API kept with when and who, so that I can settle a customer's billing dispute.

Out of scope: changes written straight to the table (A2); subscriptions created before recording began (A3); today's plan names beside old ones (A4).

Acceptance:

```gherkin
Background:
  Given subscription_history_recording covers every subscription

Scenario: a plan change made through billing's API is listed with when and who made it
  Given subscription S created on plan basic at 99.00 through billing's API by agent "agent-17"
  And S moved to plan pro at 199.00 through billing's API by agent "agent-17"
  When a support agent asks for S's history
  Then the history lists 2 entries, oldest first
  And the first entry is created, plan basic, price 99.00, source billing-api, actor "agent-17"
  And the second entry is changed from plan basic at 99.00 to plan pro at 199.00, source billing-api, actor "agent-17"
  And each entry's time lies between its request being sent and answered

Scenario: an unknown subscription has no history
  When a support agent asks for the history of subscription "sub-unknown"
  Then the response is 404 with error not_found
```

- A nightly check compares every subscription row with the state in its latest event, and alerts on any mismatch.

Black-box: the first scenario, the history endpoint's happy path.

Constraints:
- The event is stored in the same transaction as the row change, so no change commits without its entry.
- `subscription_history_recording` defaults to off, and the trigger reads its share from a settings row.

Notes: Billing's API passes the caller and actor to the trigger through a transaction-local setting it sets before it writes.

## A2. Keep changes invoicing and the dashboard write straight to the table

As a support agent, I need changes other services write around billing kept with who wrote them, so that I can settle a customer's billing dispute.

Out of scope: refusing those writes (A7).

Acceptance:

```gherkin
Background:
  Given subscription_history_recording covers every subscription
  And subscription S on plan basic at 99.00, status active, next charge date 2031-05-01

Scenario Outline: a direct write is listed with the service that wrote it
  When <service> sets S's <field> to <new> directly in the subscriptions table
  Then S's history ends with a changed entry with source <service>
  And that entry shows <field> changed from <old> to <new>

  Examples:
    | service   | field            | old        | new        |
    | invoicing | plan             | basic      | pro        |
    | dashboard | price            | 99.00      | 89.00      |
    | dashboard | status           | active     | cancelled  |
    | invoicing | next charge date | 2031-05-01 | 2031-06-01 |

Scenario: a row invoicing deletes stays in the history whole
  When invoicing deletes S's row from the subscriptions table
  Then S's history ends with a deleted entry with source invoicing
  And that entry holds plan basic, price 99.00, status active and next charge date 2031-05-01
```

Black-box: the dashboard's status row and the deleted row, the direct-write pair.

Constraints:
- The trigger names the source from the database role that made the write.

Depends on: A1.

## A3. Start the history of every existing subscription where it stands

As a support agent, I need each of the 400,000 existing subscriptions brought over with the state it has, so that I can settle a dispute about a subscription created before recording began.

Out of scope: anything that happened before the migration (t79).

Acceptance:
- After the run, the check query finds no subscription without a brought-over entry, and no brought-over entry that differs from its row.
- After a second run, no subscription has more than one brought-over entry.
- A brought-over subscription's history starts with a brought-over entry, source migration, holding its row's plan, price, status and next charge date.

Black-box: none. The one-off script skips its tests (t87); the check query proves its result.

Constraints:
- The script runs only once `subscription_history_recording` covers every subscription.
- It stores each batch of 1,000 rows' events in one write, with those rows locked.

Notes: The script is a command in the service's own image.

Depends on: A1.

## A4. Show the plan a customer was on by its name then and now

As a support agent, I need each entry to show the plan's name at the time with today's name beside it, so that I can settle a dispute about what a customer was on.

Out of scope: what invoicing or the dashboard show as a plan's name.

Acceptance:

```gherkin
Scenario: a change made before the rename shows both names
  Given subscription S created on plan basic at 2020-01-10T10:00:00Z
  And plan basic renamed to "Starter" at 2027-01-15T09:00:00Z
  When a support agent asks for S's history
  Then S's created entry shows plan basic named "Basic" then and "Starter" now

Scenario: a change made after the rename shows the new name both ways
  Given plan pro renamed to "Team" at 2027-01-15T09:00:00Z
  And subscription S created on plan pro at 2027-02-01T10:00:00Z
  When a support agent asks for S's history
  Then S's created entry shows plan pro named "Team" then and "Team" now
```

- `plans` holds the rename of basic to "Starter" and pro to "Team", dated when it was recorded, with both plans' prices unchanged.

Black-box: none.

Constraints:
- The row keeps the plan code, and no stored event's plan code or name is rewritten.

Depends on: A1.

## A5. Let invoicing and the dashboard change subscriptions through billing

As the invoicing team, I need to make my subscription updates through billing's API, so that my updates keep working once the table is closed to me.

Out of scope: changing what invoicing or the dashboard do with subscriptions.

Acceptance:

```gherkin
Background:
  Given subscription S on plan basic at 99.00, status active, next charge date 2031-05-01

Scenario Outline: an update through the API is applied and listed with its caller
  When <service> sets S's <field> to <new> through billing's API
  Then S's <field> reads <new> through billing's API
  And S's history ends with a changed entry with source <service>

  Examples:
    | service   | field            | new        |
    | invoicing | plan             | pro        |
    | dashboard | price            | 89.00      |
    | dashboard | status           | cancelled  |
    | invoicing | next charge date | 2031-06-01 |

Scenario: a subscription invoicing deletes through the API stays in the history whole
  When invoicing deletes S through billing's API
  Then S's history ends with a deleted entry with source invoicing
  And that entry holds plan basic, price 99.00, status active and next charge date 2031-05-01
```

- Every value the `subscriptions` table's constraints refuse today is refused by the API with error invalid. Every value they accept is accepted.
- Invoicing's and the dashboard's provider-side contract tests run in billing's suite and pass.

Black-box: invoicing's plan row and the deleted subscription. This is the write API's pair; no other story reaches that boundary.

Notes: Read the table's current constraints from the schema; they are the source for the first checklist item.

Depends on: A2.

## A6. Store billing's own changes before its row changes

Structural. Reorganises billing's write path so that each change is stored as an event first and the projector writes the row. A7 needs this, because it closes the table to everyone but billing's projector.

Acceptance:
- Every existing test, including the scenarios of A1 to A5, passes unchanged.
- Rebuilding `subscriptions` from the events into a fresh table gives the same rows as the live table.
- No change made through billing's API appears twice in a history.

Constraints:
- This ships with no flag (t106).
- The trigger records no entry for the projector's own writes.

Depends on: A5.

## A7. Close the subscriptions table to writes around billing

As a support agent, I need every change to go through billing, so that no change reaches a subscription without its entry.

Out of scope: moving invoicing's or the dashboard's own code (their teams, t45, t71).

Acceptance:

```gherkin
Background:
  Given subscription S on plan basic

Scenario: a direct update by invoicing is refused
  When invoicing sets S's plan to pro directly in the subscriptions table
  Then the database refuses the update
  And S's plan reads basic through billing's API

Scenario: a direct read by the dashboard is refused
  When the dashboard reads S's row directly from the subscriptions table
  Then the database refuses the read
```

- The trigger on `subscriptions` no longer exists.

Black-box: the refused direct update. It replaces the direct-write pair, whose A2 tests are removed with the trigger.

Constraints:
- This lands only after invoicing and the dashboard have both shipped their move to billing's API.

Depends on: A6.

## A8. Show support where the history has gaps

As a support agent, I need the history to show when recording was paused or partial, so that I can tell a customer when the record for those days is incomplete.

Out of scope: filling a gap from invoicing's invoices; support does that by hand (t120).

Acceptance:

```gherkin
Background:
  Given subscription S on plan pro at 199.00, status active, next charge date 2020-02-15

Scenario Outline: changing the recording share leaves a marker in every history
  Given subscription_history_recording at <from> percent
  When the operator sets subscription_history_recording to <to> percent
  Then S's history ends with a <kind> entry with share <to>

  Examples:
    | from | to  | kind              |
    | 100  | 0   | recording-paused  |
    | 100  | 40  | recording-paused  |
    | 0    | 100 | recording-resumed |

Scenario: a change while paused changes the row and leaves no entry
  Given subscription_history_recording at 0 percent
  When S moves to plan basic through billing's API
  Then S's plan reads basic through billing's API
  And S's history has no changed entry for the move

Scenario: billing keeps charging while recording is paused
  Given subscription_history_recording at 0 percent
  When the charge run runs for 2020-02-15
  Then the processor receives one charge of 199.00 for S
  And S's next charge date is 2020-03-15
```

Black-box: none.

Constraints:
- A marker is stored whenever the share in the settings row changes, so a gap's start and end are exact.

Depends on: A2.

## B1a. Charge a due subscription once and keep the charge

Slice 1a, horizontal, behind `charge_run_keyed_charges`.

As a finance analyst, I need each charge kept with the processor's charge id and time, so that I can reconcile a past month's revenue against the card processor's settlements.

Out of scope: reading a month (B1b); retrying an unavailable processor (B2).

Acceptance:

```gherkin
Background:
  Given charge_run_keyed_charges covers every subscription
  And subscription S active on plan pro at 199.00 with next charge date 2020-02-15
  And the processor accepts S's charge as "ch_1" at 2020-02-15T01:12:00Z

Scenario: a due subscription is charged once and the charge is kept
  When the charge run runs for 2020-02-15
  Then the processor receives one charge of 199.00 for S
  And S's history has a charged entry of 199.00 with processor charge id "ch_1" and processor time 2020-02-15T01:12:00Z
  And S's next charge date is 2020-03-15

Scenario: a run stopped after the processor accepted a charge sends no second charge
  Given a charge run for 2020-02-15 stopped after the processor accepted S's charge
  When the charge run runs again for 2020-02-15
  Then every call the processor received for S carries the same idempotency key
  And S's history has one charged entry, with processor charge id "ch_1"
  And S's next charge date is 2020-03-15
```

- Each run reports how many subscriptions were due and how many were charged, declined or unavailable, and alerts when they don't add up.

Black-box: both scenarios, the charge run's pair.

Constraints:
- ChargeDue is stored before the processor is called. The key is its event id plus "charge-run", and the store refuses a second ChargeDue for the same subscription and charge date.
- The next charge date moves only after ChargeSucceeded is stored.

Depends on: A1.

## B1b. Give finance a past month's charges with their processor ids

Slice 1b, horizontal; the layer that shows use.

As a finance analyst, I need a closed month's charges listed with their processor charge ids and total, so that I can reconcile a past month's revenue against the card processor's settlements.

Out of scope: month boundaries (B3); a month not yet closed (B4); unrecorded periods (B5).

Acceptance:

```gherkin
Scenario: finance reads a past month's revenue
  Given subscription S on plan pro charged 199.00 by the charge run for 2020-02-15
  And the processor accepted that charge as "ch_1" at 2020-02-15T01:12:00Z
  When finance asks for the revenue for 2020-02
  Then the month lists charge "ch_1" of 199.00 for S on plan pro at 2020-02-15T01:12:00Z
  And the month's total is 199.00
```

Black-box: the scenario, the month read's happy path.

Depends on: B1a.

## B2. Retry a charge only when the processor could not answer

As a customer, I need a charge tried again only when the processor never answered, so that I am charged once and not missed.

Out of scope: what happens after a decline; that stays as it is today (t75).

Acceptance:

```gherkin
Background:
  Given charge_run_keyed_charges covers every subscription
  And subscription S active on plan pro at 199.00 with next charge date 2020-02-15

Scenario Outline: an unavailable processor is retried up to 3 times with the same key
  Given the processor is unavailable for the first <failures> calls for S's charge
  When the charge run runs for 2020-02-15
  Then the processor received <calls> calls for S, all with one idempotency key
  And S's history has <charged> charged entries
  And S's next charge date is <next>

  Examples:
    | failures | calls | charged | next       |
    | 1        | 2     | 1       | 2020-03-15 |
    | 3        | 4     | 1       | 2020-03-15 |
    | 4        | 4     | 0       | 2020-02-15 |

Scenario: a charge left after four unavailable answers is charged the next night with the same key
  Given S's charge for 2020-02-15 was left after four unavailable answers
  When the charge run runs for 2020-02-16
  Then the processor receives S's charge with the idempotency key used on 2020-02-15
  And S's next charge date is 2020-03-15

Scenario: a declined card is recorded and not retried
  Given the processor declines S's charge with reason "insufficient_funds"
  When the charge run runs for 2020-02-15
  Then the processor received one call for S
  And S's history has a declined entry with reason "insufficient_funds"
```

Black-box: none.

Constraints:
- Retrying happens in a unit that wraps the processor client. The run sees only Declined or Unavailable.

Depends on: B1a.

## B3. Count each successful charge in the Stockholm month the processor stamped

As a finance analyst, I need each successful charge counted in the Stockholm month of the processor's time, so that I can reconcile a past month's revenue against the card processor's settlements.

Out of scope: our own time of the charge (t77).

Acceptance:

```gherkin
Scenario Outline: a charge near a month's end falls in its Stockholm month
  Given the processor stamped charge "<id>" of 199.00 at <time>
  When finance asks for the revenue for <month>
  Then the month <listed> charge "<id>"

  Examples:
    | id   | time                      | month   | listed        |
    | ch_a | 2020-01-31T22:59:59Z      | 2020-01 | lists         |
    | ch_b | 2020-01-31T23:00:00Z      | 2020-02 | lists         |
    | ch_b | 2020-01-31T23:00:00Z      | 2020-01 | does not list |
    | ch_c | 2020-06-30T21:59:59Z      | 2020-06 | lists         |
    | ch_d | 2020-06-30T22:00:00Z      | 2020-07 | lists         |
    | ch_e | 2020-02-01T00:30:00+03:00 | 2020-01 | lists         |
    | ch_f | 2020-01-31T18:30:00-05:00 | 2020-02 | lists         |

Scenario: a declined charge is not revenue
  Given subscription S's charge for 2020-02-15 was declined
  When finance asks for the revenue for 2020-02
  Then the month lists no charge for S
  And the month's total is 0.00
```

Black-box: none.

Depends on: B1b, B2.

## B4. Refuse a month that has not closed in Stockholm

As a finance analyst, I need a month refused until it has ended in Stockholm, so that I never reconcile a month that is still taking charges.

Acceptance:

```gherkin
Scenario Outline: a month is readable only once it has ended in Stockholm
  Given it is <now>
  When finance asks for the revenue for 2031-01
  Then the response is <status> <error>

  Examples:
    | now                  | status | error      |
    | 2030-12-15T12:00:00Z | 409    | month_open |
    | 2031-01-31T22:59:59Z | 409    | month_open |
    | 2031-01-31T23:00:00Z | 200    | none       |
```

Black-box: none.

Depends on: B1b.

## B5. Tell finance which periods of a month have unrecorded charges

As a finance analyst, I need the month to name the periods when not all charges were recorded, so that I can reconcile those periods by hand against the settlements before the month closes.

Out of scope: recording charges the old path made (t101).

Acceptance:

```gherkin
Scenario Outline: a lowered recording share is an unaccounted period
  Given charge_run_keyed_charges set to <share> percent at 2020-02-10T09:00:00Z
  And charge_run_keyed_charges set to 100 percent at 2020-02-12T09:00:00Z
  When finance asks for the revenue for 2020-02
  Then the month lists one unaccounted period from 2020-02-10T09:00:00Z to 2020-02-12T09:00:00Z with share <share>

  Examples:
    | share |
    | 0     |
    | 40    |

Scenario: a month before charge recording began is unaccounted in full
  Given charge_run_keyed_charges first set at 2021-03-01T10:00:00Z
  When finance asks for the revenue for 2020-02
  Then the month lists one unaccounted period from 2020-01-31T23:00:00Z to 2020-02-29T23:00:00Z with share 0

Scenario: a fully recorded month names no period
  Given charge_run_keyed_charges at 100 percent since 2019-12-01T00:00:00Z
  When finance asks for the revenue for 2020-02
  Then the month lists no unaccounted period
```

Black-box: none.

Constraints:
- The charge run stores a marker whenever the share it reads differs from the last marker.

Depends on: B1b.

## B6. Show a subscription as it stood at a past instant

As a finance analyst, I need a subscription's plan and price as they stood at any past instant, so that I can check a charge line against them and raise a correction when they differ.

Out of scope: raising the correction.

Acceptance:

```gherkin
Background:
  Given subscription S created on plan basic at 99.00 at 2020-01-10T10:00:00Z
  And S changed to plan pro at 199.00 at 2020-03-05T10:00:00Z

Scenario Outline: an instant gives the state after the last change at or before it
  When finance asks for S as of <instant>
  Then S is on plan <plan> named <then> then and <now> now
  And S's price is <price>

  Examples:
    | instant              | plan  | then    | now       | price  |
    | 2020-02-15T12:00:00Z | basic | "Basic" | "Starter" | 99.00  |
    | 2020-03-05T09:59:59Z | basic | "Basic" | "Starter" | 99.00  |
    | 2020-03-05T10:00:00Z | pro   | "Pro"   | "Team"    | 199.00 |

Scenario: an instant before the history begins is refused
  When finance asks for S as of 2019-12-31T12:00:00Z
  Then the response is 404 with error no_history_before and first instant 2020-01-10T10:00:00Z

Scenario: an instant inside a recording pause says so
  Given recording paused at 2020-02-01T00:00:00Z and resumed at 2020-02-20T00:00:00Z
  When finance asks for S as of 2020-02-15T12:00:00Z
  Then S is on plan basic at 99.00
  And the response names the pause from 2020-02-01T00:00:00Z to 2020-02-20T00:00:00Z
```

- An unknown subscription answers 404 with error not_found.

Black-box: an instant between two API changes, and an instant in 2000, both for S. This is the as-of boundary's pair.

Depends on: A3, A4, A8.

## B7. Erase a customer while their charges stay in the books

As a customer who asks to be erased, I need billing to drop my name, email and card reference, so that billing no longer holds who I am.

Out of scope: who may ask, and how the request arrives (t5).

Acceptance:

```gherkin
Background:
  Given customer C named "Ada Lind" with email "ada@example.com" and card reference "card_77"
  And subscription S of C on plan pro
  And S charged 199.00 by the charge run for 2020-02-15 as "ch_1"

Scenario: support sees only that the subscription was erased
  When C's erasure request reaches billing
  Then S's history holds one entry, erased, with the instant the request was answered

Scenario: the erased customer's charge stays in the month under an anonymous id
  When C's erasure request reaches billing
  Then the revenue for 2020-02 lists charge "ch_1" of 199.00 under an anonymous id
  And no line of 2020-02 carries S's id or C's id
  And the month's total is 199.00

Scenario: nothing of the customer's identity remains in the history
  When C's erasure request reaches billing
  Then no stored event holds "Ada Lind", "ada@example.com" or "card_77"
```

Black-box: the first two scenarios. The second is the month read's unhappy path.

Constraints:
- In one write, billing stores the tombstone and the re-recorded charges, and it answers the request only after that write.
- The anonymous id is random and cannot be derived from C's or S's ids.
- The projector removes S's row, and the trigger records no entry for that delete.

Depends on: B1b.

---

# Dependency summary

| Story | Depends on |
|-------|------------|
| A1 | none |
| A2 | A1 |
| A3 | A1 |
| A4 | A1 |
| A5 | A2 |
| A6 | A5 |
| A7 | A6 (and invoicing and the dashboard having moved) |
| A8 | A2 |
| B1a | A1 |
| B1b | B1a |
| B2 | B1a |
| B3 | B1b, B2 |
| B4 | B1b |
| B5 | B1b |
| B6 | A3, A4, A8 |
| B7 | B1b |

**One after another (shared write path):** A1 → A2 → A5 → A6 → A7, with A8 after A2. The trigger, billing's write path and the charge run's writes are one path.

**Parallel once their dependencies land:**
- A3 and A4.
- B1a alongside A2.
- B2, B4 and B5 alongside one another.
- B7 alongside B2 to B6.
