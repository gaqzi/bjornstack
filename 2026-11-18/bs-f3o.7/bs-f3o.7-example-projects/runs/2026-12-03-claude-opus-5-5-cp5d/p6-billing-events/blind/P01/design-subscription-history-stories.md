# Subscription history: design and stories

Billing service (Kotlin, Spring, Postgres, Kubernetes). Today each
subscription is one row updated in place, with no history.

Every design choice below names who decided it:

- **Owner, tN** is the owner's answer on thread tN.
- **Owner deferred, tN** is the session's pick on an item the owner handed back on thread tN.
- **Session's pick** is a builder's choice that does not change what any actor can do.
- `<strategy>#<step>` is the strategy step that settles the choice.
- A quoted phrase is the owner's first prompt.

Thread numbers (tN) are those of the definition session.

---

## Epic A: Support can see everything that happened to a subscription

As a support agent, I need every change to a customer's subscription
kept, so that I can tell the customer what happened to it.
(Owner, t2.)

**What is true after it ships** (owner, t6): Support can open any
subscription and see every change made to it, with when it happened
and what it was before and after. Today they only see the current row.

**Checks on this feature** (owner, t4: none of these is a feature of its own):
- the 400,000 existing subscriptions are brought over
- invoicing and the dashboard keep working throughout
- the plan rename keeps what a customer was on
- erasure
- stopping the change keeps billing correct

**Out of scope** (owner, t5):
- Not changing what plans cost or how prices are set.
- Not carrying out the plan rename's business decision. This work only
  keeps history readable across it; the rename job is in A4.
- Not changing the card processor integration's retry or failed-payment
  handling, beyond keeping charges correct.
- Not a new revenue report or finance UI.
- Not changing what happens to an erased customer's subscription that
  is still active. Today's behaviour stays. (A line that decides no
  architecture question; listed so the implementer does not invent one.)

### Verification (Epic A)

- **Entry point:**
  - Billing's HTTP API: the existing `PUT /subscriptions/{id}/plan` and
    the other writers, and the new `GET /subscriptions/{id}/history`.
  - Direct SQL writes to `subscriptions` under invoicing's and the
    dashboard's database roles, for as long as those roles exist.
  - (Owner, t20, t30.)
- **Observed:** the history that `GET /subscriptions/{id}/history`
  returns. A1, which has no read yet, observes the `subscription_events`
  table itself.
- **Runs for real / stubbed:** billing and its Postgres run for real.
  The card processor is stubbed. (testing__black-box-integration#real-inside-stub-outside; t9, t10.)
- **Happy path** (testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy; owner approved, t30):

  ```gherkin
  Given subscription S on plan "Basic" at 99.00, status active
  When S is changed to plan "Pro" at 199.00 through billing's API
  Then S's history has an entry from "Basic" at 99.00 to "Pro" at 199.00
  And that entry carries the time the change was made
  ```
- **Unhappy path** (the top-ranked failure is data lost; owner picked it, t31):

  ```gherkin
  Given subscription S on plan "Basic" at 99.00, status active
  When invoicing sets S's status to past_due directly in the subscriptions table
  Then S's history has an entry from status active to status past_due
  ```
- **What the support agent does next with a history entry:** reads it
  to the customer, and does nothing further in billing. (Owner, t27.)
- **Time:** history times are whatever the clock reads when the change
  is made. Scenarios check that a time is carried, not its value
  (time-in-tests#how-tests-get-times, case 2). Test data is dated in 2020,
  mid-month (time-in-tests#fixed-times-far-from-boundaries; t17).
- **Proven in unit tests, not through the entry point**
  (testing#push-tests-down, testing#layer-by-what-you-verify):
  - which subscriptions are due on a date
  - the mapping of processor errors
  - a month's lines and their marks

  The write trigger is glue, covered by the black-box tests (t97).
- **Contract tests:**
  - Invoicing's and the dashboard's expectations of
    `subscriptions` and of the new endpoints run as provider contract
    tests in billing's suite (testing__contract#collect-consumer-contracts; t12).
  - A failing one blocks the change (testing__contract#failing-contract-blocks-change; t13).
- **Compliance suite:** none (guidance/index.md, compliance-test-suites
  skip: one processor implementation, no stateful fake; t14).
- **Languages:**
  - Black-box tests are in Kotlin ("It is written in Kotlin with Spring and Postgres"; t8).
  - Unit tests are Kotlin on JUnit 5 (session's pick: Spring Boot's default runner; t15).
- **Mechanism:**
  - The black-box tests start the Spring Boot app against a
    Postgres in a container (session's pick: Testcontainers).
  - The processor is an HTTP stub (session's pick: WireMock) that
    records each request with its idempotency key and can answer
    success, a decline with a reason, a 5xx, or a timeout.
  - Invoicing's and the dashboard's direct writes are SQL run under
    their database roles.
  - Each test creates its own subscriptions (testing__black-box-integration#scope-data-per-test).

---

## Epic B: Finance can rebuild any past month's revenue

As a finance analyst, I need the priced state of every subscription on
any past date, so that I can rebuild a month's revenue and check it
against what was charged. (Owner, t3.)

**What is true after it ships** (owner, t7): Finance can rebuild any
past month's revenue, closed in Stockholm time, from the stored history
and match it against what was charged. Today the past is overwritten.

**Checks on this feature** (owner, t4):
- charges to the card processor stay correct, with no customer charged
  wrongly or twice
- erasure keeps the amounts for the books
- the rename keeps the name a past month was billed under

**Out of scope** (owner, t5): the same four lines as Epic A.

### Verification (Epic B)

- **Entry point:**
  - `GET /revenue/months/{yyyy-mm}` on billing's HTTP API, which
    returns one line per due charge, each marked, plus the month's
    total (owner, t26, t28).
  - The nightly charge run, a second kind of entry point. Its pair is
    in B1.
- **Observed:** the rebuild's response. For the charge run: the
  requests the processor stub received, the charges table, and the
  subscription's row.
- **Runs for real / stubbed:** as in Epic A.
- **A month's revenue** is what should have been charged in it
  according to the history: each due date in the month, with the plan
  and price then in effect. It is matched against the charges table.
  (Owner, t25.)
- **Happy path** (owner approved, t32; last step from t28, t34):

  ```gherkin
  Given subscription S on plan "Basic" at 99.00 with next charge date 2020-03-05
  And a charge of 99.00 to S on 2020-03-05
  When finance rebuilds March 2020
  Then the month has a line for S: "Basic", 99.00, due 2020-03-05
  And S's line is marked matched
  ```
- **Unhappy path** (wrong result; owner picked it, t33):

  ```gherkin
  Given subscription S on plan "Basic" at 99.00 with next charge date 2020-03-05
  And a charge of 99.00 to S on 2020-03-05
  And S's price changed to 199.00 on 2020-04-10
  When finance rebuilds March 2020
  Then the month has a line for S: "Basic", 99.00, due 2020-03-05
  ```
- **What the finance analyst does next with a line:** looks into each
  line marked unmatched or charged twice. The rebuild does the
  matching itself. (Owner, t28.)
- **Time:**
  - The price in effect on a due date is computed from
    times passed in, in unit tests (time-in-tests#how-tests-get-times, case 1; t16).
  - Those tests use instants east and west of Stockholm
    (utc-computation#test-east-and-west).
  - The "month has not ended" check gets "now" passed in
    (time-in-tests#clock-in-coordination-only).
  - Black-box data is dated in 2020 (t17).
- **Proven in unit tests:**
  - building a month's lines
  - the price in effect at a due date
  - the match marks
  - which months may be rebuilt
  - which subscriptions are due
  - mapping the processor's failures

  (testing#push-tests-down.)
- **Contract tests:** consumer contract tests cover only the processor
  calls billing makes, the charge with its key and the lookup by key, and
  the answers it reads: success, the three decline reasons, 5xx and
  timeout (testing__contract#identify-what-you-use; t11, t86).

---

## Architecture (both epics)

### Capabilities and names
- Three capabilities (domain-first-packaging#identify-domains; t35–t37):
  - `subscription`: current state and history.
  - `charging`: charging the card processor and recording attempts.
  - `revenue`: rebuilding a month.
- Names:
  - `subscription` comes from "each customer's subscription is one row" (t38).
  - `revenue` comes from "rebuild the revenue for any past month" (t39).
  - `charging` is owner deferred, t81: it names the responsibility, not the records.
- Siblings never import each other. The rebuild endpoint and the
  charge run fetch from each capability and pass the data in
  (domain-first-packaging#no-sibling-domain-imports; t40).
- The processor's types stay inside `charging`'s client
  (domain-first-packaging#wrap-external-at-boundary; t41).
- Exports (domain-first-packaging#exports-extend-package-name; t42, t43):
  - `subscription.Change` is one history entry.
  - `revenue.Line` is one line of a rebuilt month.
- Each package exports only what another package or the HTTP layer
  calls (intentionally-public#default-unexported; t44).

### Computation apart from coordination
- Pure functions (compute-or-coordinate#logic-apart-from-collaborators,
  time-in-tests#clock-in-coordination-only; t47, t48):
  - building a month's lines and marks from the history and the charges
  - picking the subscriptions due on a date passed in
  - mapping a processor answer to an outcome
- Coordinators receive their collaborators set up
  (testing__unit#collaborators-received-set-up; t49): the HTTP
  handlers, the charge run, the rename job, the migration script.

### Ownership of subscription data
- Billing is the single owner of subscription data. Invoicing and the
  dashboard check nothing of their own. (boundary-communication#single-owner; owner, t83, t103.)
- Billing adds an endpoint for each write invoicing and the dashboard
  make today, plus a read. Each team moves within a few weeks' notice,
  and its direct access is then removed. (boundary-communication#remove-back-doors; owner, t82, t104.)
- Until then, `subscriptions` keeps its name, columns and meanings for
  every outside reader (grow-dont-break#add-new-alongside-old; t55).

### History as stored events
- Every change to a subscription is stored as an event before anything
  acts on it (design-for-replay#act-only-after-stored; t50).
- An event records the fact, with the values before and after
  (design-for-replay#fact-not-request-recorded; t51).
- Events are never edited, and are removed only through a tombstone
  (design-for-replay#events-unedited-tombstone-removal; t52).
- How direct writes are captured (design-for-replay#act-only-after-stored; owner deferred, t84):
  - The current table is renamed `subscription_state`.
  - `subscriptions` becomes a view with the same name and columns.
  - Its INSTEAD OF trigger stores the event, then copies the event's
    after-values to `subscription_state`, in one transaction.
  - Every writer goes through the view: billing's API, the charge run,
    the rename job, invoicing and the dashboard.
- The trigger does only that (store, then copy). No other logic lives
  in SQL. (Session's pick, t97: logic stays in Kotlin, where it can be
  tested.)
- The trigger's copy step is the projector. A rebuild of
  `subscription_state` runs the same copy over the events.
  - Done in the same transaction, so direct writers read their own
    change back at once (design-for-replay#state-only-from-projectors; t98, t100).
  - An API change therefore answers only after its event is applied
    (tenets/design-for-replay.md, Terms; t54). This rule has no id
    there.
- Events are keyed by a random **history id**, never by subscription_id
  or customer_id. Only a link table maps subscription_id to history id.
  (Owner deferred, t120: subscription_id identifies a person, owner t115.)
- No event holds a name, email, card reference, customer_id,
  subscription_id or processor reference (owner, t90, t116, t121).
- Amounts are kept as the table holds them, with no currency added (owner, t21, t56).
- Event times are UTC instants (utc-computation#convert-to-utc-on-entry; t63).
  A next charge date stays a calendar date
  (guidance/whole/utc-computation.md, MISAPPLICATIONS; t64). This rule
  has no id there.

### Charging
- Charging a customer twice is prevented even at a high cost
  (tenets/practicality-beats-purity.md, "Robust in proportion to what a
  failure costs"; owner's "no customer charged wrongly or twice"; t60).
  This rule has no id there.
- The run's order, for each due subscription:
  1. Store an attempt event (design-for-replay#act-only-after-stored; t57).
  2. Call the processor with the attempt event's id as the idempotency key (owner, t86; t105).
  3. Store the processor's answer as its own event (t58).
  4. Write the subscription's date and status through the view.
- A run first settles every attempt that has no stored answer, by
  looking it up at the processor by its key, before it makes any new
  attempt (design-for-replay#outside-effect-once-per-event; t59, t106).
- How the processor's errors are handled (failure-identity#translate-at-entry; owner, t86, t87; t61):
  - Errors are mapped inside `charging`'s client.
  - A decline (refused, expired, insufficient funds) is permanent: the
    attempt is declined with its reason, and the subscription goes past_due.
  - A 5xx or a timeout is unknown: nothing moves, and the next run settles the attempt by its key.
- The charge run's "today" is the UTC date, read once per run
  (utc-computation#utc-unless-one-zone-matters: the owner names no
  place for it, t94; t107). The run starts at 02:00 (owner, t94).
- The charges table gains `due_date` and `history_id` columns, filled by
  every new attempt (grow-dont-break#apply-additive-directly; t108).
- The processor reference stays only in the charges table, never in an
  event (t116, t121).
- Charge recording ships without a flag, because the old path was never
  correct (flag-your-changes#decide-what-needs-flag; t66). It runs
  whatever the flag says (owner, t118; t126).

### Revenue
- Month boundaries are Stockholm months (owner, t3, t118; utc-computation#utc-unless-one-zone-matters; t18).
  - A due date is a calendar date, so its month is the date's own month.
  - The zone `Europe/Stockholm` is passed into the computation.
- A line's plan and price are those in effect at 00:00 Europe/Stockholm
  on its due date (owner, t93).
- Match marks (owner, t92):
  - **matched:** the charges table holds exactly one successful charge
    for that history id, that due date and that amount.
  - **unmatched:** no such charge, or the amount differs.
  - **charged twice:** two or more successful charges for that line.
- Only months that start after history began can be rebuilt. An earlier
  month is refused with a reason saying when history starts. (Owner, t91.)
- A month not yet ended is refused ("rebuild the revenue for any past month"; t125).
  A month has ended once it has ended in Europe/Stockholm time, because
  that is when finance closes it (owner, t125).
- A month that overlaps a stop is marked incomplete (owner, t118).
- A line shows the plan name in effect then. The rename is one history
  entry at an unchanged price. (Owner, t88, t89.)

### Erasure
- Billing offers `POST /customers/{id}/erasure`, and the dashboard calls
  it (owner, t117; t122).
- In one transaction, erasure:
  1. Stores a tombstone event naming the removed link and the reason
     "erasure request" (design-for-replay#events-unedited-tombstone-removal; t123).
  2. Deletes the subscription_id to history id link.
  3. Blanks the customer's name, email and card reference.
  4. Blanks the subscription row's customer_id.
  5. Blanks subscription_id and the processor reference on the
     customer's charge rows.

  Amounts, times, outcomes and due dates stay under the history id. (Owner, t90, t116.)

### Rollout, stopping, and signals
- Billing's subscription writes going through events is a rollout flag,
  `subscription_writes_via_events`, default off
  (flag-your-changes#decide-what-needs-flag, #name-and-classify-flag,
  #wire-behind-flag-off; t67–t69).
  - The write trigger reads it from a settings row, so every writer
    switches at once (t101).
  - Turning it off is the stop: a write through the view updates
    `subscription_state` in place and stores no event, so billing reads
    and writes the old row (owner, t85, t102).
  - Turning it off or on stores a stop or resume event (t124). The
    rebuild reads these to mark incomplete months.
- Widening goes from staging, to a share of subscriptions by history id,
  to all (flag-your-changes#activate-progressively; t70).
- The flag and its in-place path are removed in their own change once
  the flag is on for all subscriptions and the direct access is gone
  (flag-your-changes#remove-rollout-flags; t71).
- The history read, the rebuild, erasure and the new writer endpoints
  get no flag (flag-your-changes#decide-what-needs-flag; t65).
- Failure signals (dont-fly-blind#no-failure-signals, #vanity-metrics; t72–t75):
  - A nightly check alerts when the state rebuilt from events differs
    from `subscription_state` for any subscription with the flag on.
  - An alert fires when a charge attempt still has no stored answer after its run ends.
  - The rebuild reports each month's count of unmatched and
    charged-twice lines.
  - The t72 checkpoint alert is moot: projection is synchronous (t98).
- Permissions: the same internal auth as today. History is open to the
  dashboard, the rebuild to finance, and erasure to the dashboard; the
  read and writer endpoints are open to the dashboard and invoicing.
  (Owner, t96; t82.)

### Shipping
- No shared event-store abstraction; the history, the charge attempts and
  their tables are written for this case
  (earned-abstraction#keep-duplication-under-three; t76). There was no
  code to search (earned-abstraction#search-before-implementing).
- Each story ships and rolls back on its own, and none mixes
  restructuring with behaviour (many-more-much-smaller-steps#shared-rollback-fate,
  #mixed-structural-behavioral; t77, t78).
- The feature's reasoning lives once, in this file
  (say-it-once#feature-reasoning-in-design-doc; t79).
- Migration files: each story adds its own, numbered when it merges.
  Constraint and index names start with the table name. (Session's pick:
  avoids parallel number clashes.)

### The one-off migration script (owner, t95; practicality-beats-purity#undocumented-deviation)
- **It skips:** its own unit tests, a place in the domain packages, and a flag (t110).
  - Following the rules would cost a tested, packaged component for code
    that runs once.
  - Skipping saves writing it quickly, as the owner asked.
- **Checked instead by** (t111):
  - The count of "brought over" entries equals the row count.
  - The state rebuilt from events equals `subscription_state` for every subscription.
- **It keeps:** one event per subscription, and a re-run that adds nothing.

### Slices (thin-vertical-slice)
- No slice 0. Postgres, Spring, Kubernetes and a nightly job already run.
  (thin-vertical-slice#needs-slice-zero; t80.)
- Epic A is cut by part (thin-vertical-slice#one-slice-not-split, case 1; t112):
  - changes from any writer
  - existing subscriptions brought over
  - the rename
  - erasure
  - the read the other services move to
  - the dashboard's reactivation
  - invoicing's date move
  - removing direct access
- "Changes from any writer" is cut by layer behind the flag into A1
  (horizontal: changes recorded) and A2 (vertical: history read, which
  shows use) (case 3; t113).
  - Size reason: about 400 changed lines uncut, against about 250 for
    money and concurrency code.
- Epic B is cut by part into B1, charging (vertical), and B2, the
  month's rebuild (vertical) (case 1; t114).

---

## Stories

### A1. Keep every change to a subscription as it is made

Slice 1a, horizontal, behind `subscription_writes_via_events`.

As a support agent, I need every change to a subscription stored as it
is made, so that its history can later be told to the customer.

Out of scope: reading the history (A2). Bringing over existing
subscriptions (A3).

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 99.00, status active, next charge date 2020-03-05

Scenario: a change through billing's API is stored
  Given subscription_writes_via_events is on
  When S is changed to plan "Pro" at 199.00 through PUT /subscriptions/{id}/plan
  Then subscription_events holds an event for S's history id from "Basic" at 99.00 to "Pro" at 199.00
  And S's row in subscriptions reads plan "Pro" at 199.00

Scenario: a direct write by invoicing is stored
  Given subscription_writes_via_events is on
  When invoicing sets S's next_charge_date to 2020-03-20 directly in subscriptions
  Then subscription_events holds an event for S's history id from next charge date 2020-03-05 to 2020-03-20
  And invoicing's update reports one row changed

Scenario: a write that changes nothing stores nothing
  Given subscription_writes_via_events is on
  When the dashboard sets S's status to active directly in subscriptions
  Then no event is stored for S's history id

Scenario: with the flag off the row changes and no event is stored
  Given subscription_writes_via_events is off
  When S is changed to plan "Pro" at 199.00 through PUT /subscriptions/{id}/plan
  Then S's row in subscriptions reads plan "Pro" at 199.00
  And no event is stored for S's history id

Scenario: turning the flag off stores a stop
  Given subscription_writes_via_events is on
  When an operator turns subscription_writes_via_events off
  Then subscription_events holds a stop event with the time it was turned off
```

- An UPDATE or DELETE on subscription_events from any application role
  is refused.
- Invoicing's and the dashboard's contract tests against `subscriptions`
  pass unchanged.

Black-box: none.

Constraints:
- Storing the event and changing `subscription_state` happen in one
  transaction, so a direct writer reads its own change back at once.
- The trigger stores the event and copies its after-values, and holds no
  other logic.
- No event holds customer_id, subscription_id or any personal data. Only
  the link table maps subscription_id to history id.

Notes: renaming the table to `subscription_state` behind a view named
`subscriptions` is in the epic's design, under "History as stored events".

### A2. See every change to a subscription in its history

Slice 1b, the walking skeleton.

As a support agent, I need a subscription's changes listed with when
each happened and its before and after, so that I can tell the customer
what happened to it.

Out of scope: changes made before history began (A3 brings over the
starting state).

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 99.00, status active
  And subscription_writes_via_events is on

Scenario: a change through billing's API shows in the history
  When S is changed to plan "Pro" at 199.00 through billing's API
  Then S's history has an entry from "Basic" at 99.00 to "Pro" at 199.00
  And that entry carries the time the change was made

Scenario: a direct write by invoicing shows in the history
  When invoicing sets S's status to past_due directly in the subscriptions table
  Then S's history has an entry from status active to status past_due
```

- `GET /subscriptions/{id}/history` for an unknown id returns 404.
- A caller with finance's identity gets 403. A caller with the
  dashboard's identity gets 200.
- Entries are listed oldest first.

Black-box: the change through billing's API, and invoicing's direct
write (the epic's pair).

Depends on: A1.

### A3. Bring the existing subscriptions into history

As a support agent, I need each existing subscription's state at the
migration kept as the start of its history, so that I can tell its
customer what happened to it since.

Out of scope: anything that happened before the migration. No earlier
history exists.

Acceptance:

```gherkin
Scenario: a subscription changed before the script reached it
  Given subscription S on plan "Basic" at 99.00 with next charge date 2020-03-05
  And invoicing set S's next_charge_date to 2020-03-20 after history began
  When the migration script runs
  Then S's history has an entry from next charge date 2020-03-05 to 2020-03-20
  And S's history has a brought-over entry with next charge date 2020-03-20
```

- After a run, every subscription has exactly one brought-over entry,
  carrying its plan, price, status and next charge date as they were
  when it was read.
- A second run adds no entry.
- The script's report shows the count of brought-over entries equal to
  the row count.
- The script's report shows zero subscriptions whose state rebuilt
  from events differs from its row, and lists by id any that do.

Black-box: none.

Constraints:
- The script runs while every writer is live. Each row is read under a
  row lock in the transaction that stores its event.
- By the owner's agreement (t95), the script has no unit tests, no place
  in the domain packages and no flag; its report is the check.

Depends on: A1.

### A4. Keep the plan a customer was on when plans are renamed

As a support agent, I need a plan rename to show as its own change, so
that I can tell the customer which plan they were on before.

Out of scope: changing prices (they stay as they are). Renaming any
plan other than these two.

Acceptance:

```gherkin
Scenario Outline: the rename job renames a plan at an unchanged price
  Given subscription S on plan "<old>" at <price>
  When the rename job runs
  Then S's row reads plan "<new>" at <price>
  And S's history has an entry from "<old>" at <price> to "<new>" at <price>

  Examples:
    | old   | new     | price  |
    | Basic | Starter | 99.00  |
    | Pro   | Team    | 199.00 |

Scenario: earlier entries keep the old name
  Given subscription S with a history entry from "Basic" at 99.00 to "Pro" at 199.00
  When the rename job runs
  Then S's history still has the entry from "Basic" at 99.00 to "Pro" at 199.00

Scenario: a second run renames nothing
  Given subscription S on plan "Starter" at 99.00
  When the rename job runs
  Then S's history has no new entry
```

Black-box: the outline's "Basic" row, and the second run. The job is a
boundary the epic has no pair for.

Constraints: the job writes through `subscriptions`, like every other
writer.

Depends on: A1.

### A5. Erase a customer while their amounts stay in the books

As a support agent handling a privacy request, I need billing to erase
the customer, so that nothing billing keeps links back to that person.

Out of scope: what happens to an erased customer's subscription that is
still active (today's behaviour stays). Copies in invoicing or at the
processor.

Acceptance:

```gherkin
Background:
  Given customer C with name "Ada Berg", email "ada@example.com" and card reference "card_123"
  And subscription S of C on plan "Basic" at 99.00
  And a successful charge of 99.00 to S due 2020-03-05 with processor reference "ch_456"

Scenario: the customer's personal data is blanked
  When the dashboard calls POST /customers/{id}/erasure for C
  Then C's row has a blank name
  And C's row has a blank email
  And C's row has a blank card reference

Scenario: the subscription no longer leads to its history
  When the dashboard calls POST /customers/{id}/erasure for C
  Then S's history has one entry, erased, with the time of the erasure
  And S's row has a blank customer_id

Scenario: the charge stays for the books without its links
  When the dashboard calls POST /customers/{id}/erasure for C
  Then the charge row has a blank processor reference
  And the charge row has a blank subscription_id
  And the charge row still holds 99.00, due 2020-03-05, outcome succeeded

Scenario: the erased customer's month still matches
  Given C has been erased
  When finance rebuilds March 2020
  Then the month has a line "Basic", 99.00, due 2020-03-05, with no subscription id
  And that line is marked matched
```

- POST /customers/{id}/erasure for an unknown customer returns 404.

Black-box: none.

Constraints:
- The tombstone, the link's removal and every blanking happen in one
  transaction.
- No stored event is edited or deleted.
- The tombstone names the removed link and the reason, and holds no
  personal data.

Depends on: A2, B2.

### A6. Let invoicing and the dashboard read a subscription through billing

As a support agent, I need the dashboard to read a subscription from
billing, so that it keeps showing me the current subscription once its
direct table access is gone.

Acceptance:
- `GET /subscriptions/{id}` returns 200 with id, customer_id, plan,
  price_amount, status, next_charge_date, created_at and updated_at,
  equal to the row.
- An unknown id returns 404.
- Callers with invoicing's or the dashboard's identity get 200. A caller
  with finance's identity gets 403.

Black-box: none.

Depends on: A1.

### A7. Let support reactivate a subscription through billing

As a support agent, I need to reactivate a cancelled subscription
through billing, so that a customer who changes their mind is billed
again.

Out of scope: goodwill plan and price changes, which use the existing
`PUT /subscriptions/{id}/plan`. Cancelling, which uses the existing
`POST /subscriptions/{id}/cancel`.

Acceptance:

```gherkin
Scenario: a cancelled subscription is reactivated
  Given subscription S, status cancelled, next charge date 2020-03-05
  When the dashboard calls POST /subscriptions/{id}/reactivate for S
  Then S's status is active
  And S's next charge date is 2020-03-05
  And S's history has an entry from status cancelled to status active
```

- Reactivating an active subscription returns 200 and adds no history
  entry.
- An unknown id returns 404.

Black-box: none.

Depends on: A6.

### A8. Let invoicing move a next charge date through billing

As a support agent, I need invoicing's date moves made through billing,
so that each one is in the subscription's history after invoicing's
direct access is gone.

Acceptance:

```gherkin
Scenario: invoicing defers a charge
  Given subscription S with next charge date 2020-03-05
  When invoicing calls PUT /subscriptions/{id}/next-charge-date with 2020-03-20 for S
  Then S's next charge date is 2020-03-20
  And S's history has an entry from next charge date 2020-03-05 to 2020-03-20
```

- A body that is not a calendar date returns 400.
- An unknown id returns 404.

Black-box: none.

Depends on: A7, because A7 and this story both add routes to the same
subscription controller.

### A9. Stop other services from writing subscriptions behind billing's back

As a support agent, I need billing to be the only way subscriptions
change, so that no change can reach a subscription outside its history.

Acceptance:
- Invoicing's database role has no privilege on `subscriptions`,
  `subscription_state`, the customers table or the charges table.
- The dashboard's database role has no privilege on those four tables.
- Invoicing's and the dashboard's contract tests against billing's
  endpoints pass.

Black-box: none.

Depends on: A5, A6, A7, A8.

Notes: this lands only after both teams confirm they have moved (owner,
t82: a few weeks' notice).

### B1. Charge each due subscription once, even after a crash or a stop

Slice 1 of Epic B.

As a customer, I need to be charged once for each due date, so that I
am never charged wrongly or twice.

Out of scope: retry schedules and failed-payment handling beyond
today's nightly retry of past_due subscriptions.

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 99.00, status active, next charge date 2020-03-05

Scenario: a due subscription is charged once
  When the charge run runs
  Then the processor received one charge of 99.00 for S
  And the charges table has a succeeded attempt of 99.00 for S due 2020-03-05
  And S's next charge date is 2020-04-05

Scenario: an attempt left without an answer is not charged again
  Given an attempt for S due 2020-03-05 stored with no answer by a run that stopped
  And the processor holds a successful charge under that attempt's key
  When the charge run runs
  Then the processor received no new charge for S
  And the charges table has a succeeded attempt for S due 2020-03-05
  And S's next charge date is 2020-04-05

Scenario: a declined card makes the subscription past due
  Given the processor declines S's card as expired
  When the charge run runs
  Then the charges table has a declined attempt for S with reason expired
  And S's status is past_due
  And S's next charge date is 2020-03-05

Scenario: a timeout leaves the charge unsettled
  Given the processor times out on S's charge
  When the charge run runs
  Then the charges table has an attempt for S with outcome unknown
  And S's status is active
  And S's next charge date is 2020-03-05

Scenario: charging stays correct while history is stopped
  Given subscription_writes_via_events is off
  When the charge run runs
  Then the processor received one charge of 99.00 for S
  And S's next charge date is 2020-04-05

Scenario Outline: which subscriptions are due
  Given it is 2020-03-05
  And subscription T, status <status>, next charge date <date>
  When the due subscriptions are picked
  Then T <is> picked

  Examples:
    | status    | date       | is     |
    | active    | 2020-03-04 | is     |
    | active    | 2020-03-05 | is     |
    | active    | 2020-03-06 | is not |
    | past_due  | 2020-03-01 | is     |
    | cancelled | 2020-03-01 | is not |
```

Black-box: a due subscription charged once, and the attempt left
without an answer. The charge run is a boundary the epic has no pair
for.

Constraints:
- The attempt event is stored before the processor is called, and its
  id is the idempotency key.
- Every attempt without an answer is settled by lookup before any new
  attempt.
- "Today" is the UTC date, read once per run.

Depends on: A1, for the history id link.

### B2. Rebuild a past month's revenue matched against its charges

Slice 2 of Epic B.

As a finance analyst, I need a past month rebuilt from history with
each line marked against its charges, so that I can look into what was
not charged right.

Out of scope: months before history began. A finance UI or export
format beyond the endpoint.

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 99.00 with next charge date 2020-03-05

Scenario: a charged month line is matched
  Given a charge of 99.00 to S on 2020-03-05
  When finance rebuilds March 2020
  Then the month has a line for S: "Basic", 99.00, due 2020-03-05
  And S's line is marked matched

Scenario: a later price change does not rewrite the month
  Given a charge of 99.00 to S on 2020-03-05
  And S's price changed to 199.00 on 2020-04-10
  When finance rebuilds March 2020
  Then the month has a line for S: "Basic", 99.00, due 2020-03-05

Scenario Outline: a line is marked by its charges
  Given <charges> for S due 2020-03-05
  When finance rebuilds March 2020
  Then S's line is marked <mark>

  Examples:
    | charges                              | mark          |
    | no charge                            | unmatched     |
    | one successful charge of 99.00       | matched       |
    | one successful charge of 89.00       | unmatched     |
    | two successful charges of 99.00      | charged twice |
    | one declined charge of 99.00         | unmatched     |

Scenario Outline: the price in effect at Stockholm midnight on the due date
  Given S's price changed to 199.00 at <instant>
  When finance rebuilds March 2020
  Then S's line has price <price>

  Examples:
    | instant                   | price  |
    | 2020-03-04T22:30:00Z      | 199.00 |
    | 2020-03-04T23:30:00Z      | 99.00  |
    | 2020-03-04T18:30:00-05:00 | 99.00  |

Scenario: a renamed plan keeps the name it was billed under
  Given S's plan was renamed from "Basic" to "Starter" on 2020-06-01
  When finance rebuilds March 2020
  Then S's line has plan "Basic"

Scenario: a month before history began is refused
  Given history began on 2020-01-15
  When finance rebuilds January 2020
  Then the rebuild is refused with a reason naming 2020-01-15 as the start of history

Scenario: a month overlapping a stop is marked incomplete
  Given history was stopped on 2020-03-10 and resumed on 2020-03-12
  When finance rebuilds March 2020
  Then the month is marked incomplete
```

- A month not yet ended, such as December 2999, is refused with a reason
  saying it has not ended.

```gherkin
Scenario Outline: a month has ended once it has ended in Stockholm
  Given it is <now>
  When finance rebuilds March 2020
  Then the rebuild is <result>

  Examples:
    | now                       | result  |
    | 2020-03-31T22:30:00Z      | allowed |
    | 2020-03-31T21:30:00Z      | refused |
    | 2020-03-31T18:30:00-05:00 | allowed |
```
- The response's total equals the sum of its lines' prices.
- The response holds the count of lines marked unmatched and charged
  twice.
- A caller with finance's identity gets 200. A caller with the
  dashboard's identity gets 403.

Black-box: the matched line and the later price change (the epic's
pair).

Constraints:
- Month boundaries and the price in effect use `Europe/Stockholm`, passed
  into the computation.
- The computation reads no clock; "now" is passed in for the
  not-ended check.

Depends on: A1, B1.

---

## Dependency summary

- A1 first.
- After A1, these can run in parallel: A3, A4, A6, B1. They touch
  separate code; each adds its own migration file, numbered at merge.
  A2 also needs only A1, but see the note on A2 and B2 below.
- A2 depends on A1.
- B2 depends on A1 and B1.
- Serial: A6, then A7, then A8, because all three change the subscription controller.
- A5 depends on A2 and B2.
- A9 depends on A5, A6, A7 and A8, and on both teams having moved.
- A2 and B2 both read `subscription_events`. A2 adds the history
  endpoint and B2 adds the revenue endpoint, in separate packages, so
  they can run in parallel once their own dependencies have landed.
