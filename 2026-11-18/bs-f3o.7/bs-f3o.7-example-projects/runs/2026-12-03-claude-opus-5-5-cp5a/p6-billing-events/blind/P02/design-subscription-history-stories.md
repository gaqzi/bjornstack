# Keep every change to a subscription

## Epic

As a finance analyst, I need every change to a subscription kept with its price and the time it took effect, so that I can rebuild the revenue for any past month.

What is true after this ships (owner, t2): every change to a subscription is kept with its price and the time it took effect, so finance can rebuild any past month's revenue (closed in Stockholm time) while billing still charges correctly and never twice.

### Out of scope

- Plan prices and pricing rules do not change.
- The charge schedule and the processor's retry rules do not change.
- No new reporting screen for finance; the rebuild is a report billing answers.
- No change of card processor.
- Plan renames are names only: Basic becomes Starter and Pro becomes Team, with prices unchanged.
- The one-off import script is written without the usual tests, but its result is checked against the old rows.
- Support's view of what happened to a subscription is a second feature, built on the same kept history (owner, t1).

### Open decisions for the user

None. Every question was answered by the owner or settled by a rule.

### Assumptions made in the user's absence

None. The owner was present throughout. The code was not available (owner, t3), so code facts come from the owner's answers.

---

## Verification

Each line gives the decision, then who decided it in brackets.

- Revenue means revenue earned. Each subscription's price is prorated by day over each plan and price it held in the Stockholm month. [owner, t18]
- One day is worth the price divided by the number of days in that calendar month. [owner, t26]
- Every plan's price is per month. [owner, t27]
- A day split by a change is earned whole by the plan in force at the end of that day. [owner, t28]
- Each line is rounded half-up to two decimals. The total is the sum of the rounded lines. [owner, t29]
- A month before the rename shows the name the plan had then, such as "Pro". [owner, t31]
- In a month that spans a rename, each day shows the name in force at the end of that day, so the line has two periods. [owner, t128]
- Entry point for finance: an HTTP endpoint that returns CSV. [owner, t19] The path is `GET /revenue/{yyyy-MM}`. [session's pick, t32]
- The CSV has one line per subscription with these columns: subscription id, the month's revenue, and its periods, written as `<plan> <price> <days>` joined by `; `. [call from owner's answers t19 and t20, t30]
- The CSV starts with the header `subscription_id,revenue,periods` and ends with `total,<sum>,`. [session's pick, t137]
- What the actor does next with each line: the finance analyst chases any subscription whose line does not match what was invoiced. [owner, t20]
- What the actor does next with the total: the finance analyst reconciles it against the books for that month and stops there when it matches. [owner, t21]
- Entry points that change data:
  - Billing's own changes come through billing's HTTP API and take effect immediately or at the next charge date. [owner, t22]
  - Invoicing and the dashboard write the table directly, and those writes take effect when made. [owner, t22]
  - Where the guarantee lives in the data, the observed state is the subscriptions table and the kept changes in Postgres.
- Black-box tests are written in Kotlin. [testing call from the prompt, "It is written in Kotlin with Spring and Postgres", t5]
- Unit tests are written in Kotlin [prompt, t6] and run on JUnit 5. [session's pick: Spring Boot's default test runner, t7]
- Billing and its own Postgres run for real in black-box tests. [testing__black-box-integration#real-inside-stub-outside, t8]
- The card processor is stubbed at the network boundary. [testing__black-box-integration#real-inside-stub-outside, t9]
- Invoicing and the dashboard are not run in black-box tests. The test makes their reads and writes itself. [testing__black-box-integration#real-inside-stub-outside, t10]
- Consumer-side contract tests cover only the processor calls billing makes, including the idempotency key. [testing__contract#identify-what-you-use, t11]
- The expectations invoicing and the dashboard have of billing's data run in billing's suite. [testing__contract#collect-consumer-contracts, t12]
- A failing contract from invoicing or the dashboard blocks billing's change. [testing__contract#failing-contract-blocks-change, t13]
- There is no compliance suite. There is one processor, and its stub only returns fixed responses. [compliance-test-suites#two-implementations-one-contract, t14]
- Which Stockholm month a time falls in, and whether a month has ended, are proven in unit tests that pass the current time and the other times in. [time-in-tests#how-tests-get-times, t15]
  - Those tests use times east and west of Stockholm that fall on different dates. [utc-computation#test-east-and-west]
- Each rule beyond the black-box pair is proven in unit tests. [testing#push-tests-down, t16]
- There is one happy and one unhappy black-box scenario per boundary. [testing__black-box-integration#one-happy-one-unhappy, t17]
  - A story adds a black-box scenario only where the pair cannot show its rule. [testing#budget-each-layer]
- Black-box tests store the kept history, dated in 2019, in Postgres before billing starts, and billing reads the real clock. [time-in-tests#how-tests-get-times, t24]
- Those dates fall mid-month, far from any month's edge. [time-in-tests#fixed-times-far-from-boundaries, t25]
- The unhappy path is "data lost": a change made directly by invoicing or the dashboard is missing from the history. [owner, t23]
  - Charging a customer twice is a scenario of "Charge each due subscription exactly once", with its own black-box line.

### Happy path (approved by the owner, t33)

```gherkin
Scenario: finance rebuilds a past month from the kept changes
  Given subscription S on plan "Pro" at 300.00 a month since 2019-03-05
  And a change of S to plan "Basic" at 90.00, taking effect 2019-04-11 14:00 Stockholm time
  When finance asks for the revenue of 2019-04
  Then the CSV has the line "S,160.00,Pro 300.00 10; Basic 90.00 20"
```

### Unhappy path

```gherkin
Scenario: a price the dashboard sets directly is kept
  Given subscription S on plan "Team" at 300.00 a month
  When the dashboard sets S's price to 250.00 directly in the subscriptions table
  Then S's newest kept change sets the price to 250.00
  And that change takes effect at the time of the write
```

---

## Architecture

Each line gives the decision, then who decided it in brackets.

### Capabilities and names

- `subscriptions` keeps each subscription's changes. [prompt, "Every change to a subscription is kept"; domain-first-packaging#identify-domains, t34]
- `revenue` rebuilds a month. [prompt, "Finance can rebuild the revenue for any past month", t35]
- `plans` holds plans and their names over time. [prompt, "Plans are being renamed", t36]
- `charges` sends charges to the card processor. [prompt, "Charges go to a card processor", t37]
- `erasure` erases a customer on request. [session's pick, owner deferred (t77): it names what the law requires, t91]
  - Rejected candidates: `privacy` is too broad; `forgetting` is informal; `anonymisation` hides that something is removed; `dataSubjects` is jargon. [domain-first-packaging#name-for-domain]
- No capability imports another. A coordinating layer of Spring services calls them. [domain-first-packaging#no-sibling-domain-imports, t38]
- The processor client's types stay inside `charges`. [domain-first-packaging#wrap-external-at-boundary, t39]
- A kept change is exported as `subscriptions.Change`. [domain-first-packaging#exports-extend-package-name, t40]
- A month's line is exported as `revenue.Line`. [domain-first-packaging#exports-extend-package-name, t41]
- Everything else in each package is Kotlin `internal`. [intentionally-public#default-unexported, t42]

### Logic kept apart from outside calls

- These are pure functions:
  - deciding the change a request makes;
  - applying a change to the row;
  - prorating a month.

  They are kept apart from storing, projecting and calling the processor. [compute-or-coordinate#logic-apart-from-collaborators, t43]
- Coordinators receive the change store, the projector and the processor client already set up. [testing__unit#collaborators-received-set-up, t44]
- There is no general event framework. The change store, the projector and the charge reaction are written for subscriptions alone. [earned-abstraction#keep-duplication-under-three, t72]

### Ownership of subscription data

- Billing is the single owner of subscription data. Neither invoicing nor the dashboard checks any rule billing does not. [owner, t78; boundary-communication#single-owner, t93]
- What the other services write today [owner, t78]:
  - the dashboard cancels subscriptions and sets prices;
  - invoicing sets the status to unpaid after a failed invoice.
- Invoicing and the dashboard move from the table to billing's API. [boundary-communication#remove-back-doors, t54] Their teams will change their code given a few weeks. [owner, t3]
- Their direct table access keeps working until both teams have moved. [grow-dont-break#add-new-alongside-old, t55]
- Billing's API gains one endpoint for each kind of change in t78, and a read. [owner's t78, t94; paths are the session's pick, t138] The paths are:
  - `POST /subscriptions/{id}/cancel`
  - `PUT /subscriptions/{id}/price`
  - `POST /subscriptions/{id}/unpaid`
  - `GET /subscriptions/{id}`
- The subscriptions table keeps its current columns, now as the projector's current state. [grow-dont-break#add-new-alongside-old, t49]
- Revenue uses the price on the subscription, not a plan's list price. [prompt, "The row holds plan, price, status and next charge date", t74]
- The plan's name is text on the row. There is no plan table. [owner, t127]

### Order of storing and acting

- A change through billing's API is stored as an event before anything acts on it. [design-for-replay#act-only-after-stored, t45]
- Only the projector writes the change into the subscriptions row. [design-for-replay#state-only-from-projectors, t46]
- The API answers its caller once the projector has applied the change. [tenets/design-for-replay.md, Terms, t47]
  - That rule has no id there.
- A stored change is never edited, and is removed only through a tombstone. [design-for-replay#events-unedited-tombstone-removal, t48]
- The projector runs inside billing's pods, applying changes on one pod at a time under a Postgres advisory lock. [session's pick: no new process to deploy, t110]
- A write that leaves every column as it was keeps no change. [prompt, "Every change to a subscription is kept", t125]
- Direct writes are kept by a trigger that stores each write as a change in the same transaction. [session's pick, owner deferred (t79): a view with a trigger could break invoicing reading right after its own write, without anyone seeing it, t92]
- The trigger keeps every write to the table, including billing's own in-place writes, until billing stores its changes first. [t92, t111]
- When billing's switch is off, its in-place writes are kept by the same trigger.

### Deviation: the trigger (practicality-beats-purity#undocumented-deviation)

- **Rule broken:** design-for-replay#state-only-from-projectors. For direct writes, the row is written by someone other than the projector, in the same transaction that stores the change.
- **What following the rule costs:** invoicing and the dashboard would have to stop writing directly now, which breaks the owner's want 4. Alternatively, the table becomes a view whose writes are applied later, so a service that reads right after its own write may see the old value.
- **What breaking it gains:** both teams keep working unchanged while they move to billing's API, and every write is kept from the first day.
- **How long:** until "Close the subscriptions table to the other services" lands and billing's switch is removed.
- **Approved:** proposed by the session; approved by the owner as the second approver (t79).

### Import

- It skips the unit and black-box tests. [owner, t87]
- Its result is checked by rebuilding each row from its kept changes and listing every difference from the old row. The list must be empty. [owner, t87]
- It has no flag. [session's pick, owner deferred (t87): it runs once, by hand, t104]
- It stores one "brought over" change per subscription, all in one write. [tenets/design-for-replay.md, Many records at once, t105]
  - That rule has no id there.
- No direct write can commit between the import reading the rows and storing its changes. [prompt, "Every change to a subscription is kept", t106]
- Running it a second time stores nothing for a subscription that already has a "brought over" change. [design-for-replay#outside-effect-once-per-event, t126]
- It must run after every write is kept, so that nothing is missed between the two. [t106, t112]

### Deviation: the import (practicality-beats-purity#undocumented-deviation)

- **Rule broken:** the usual unit and black-box tests are not written.
- **What following it costs:** a test harness for a script that runs once.
- **What skipping gains:** the script is written quickly, as the owner asked.
- **What checks it instead:** the empty difference report against the old rows.
- **Approved:** the owner (t87).

### History start

- A request for a month that started before the earliest kept change of all is refused, with the date history starts as the reason. [owner, t86; t103, t124]
- A month that has not yet ended in Stockholm is refused. [prompt, "rebuild the revenue for any past month", t123]
- `GET /revenue/{yyyy-MM}` accepts only callers with the finance role, through billing's existing internal authentication. [owner, t88; t109]

### Statuses

- The statuses are active, paused, cancelled and unpaid. Only active days earn revenue. [owner, t90; t108]
- A day earns revenue only if the subscription is active at the end of that Stockholm day. [t28, t122]

### Plan renames

- A rename is made with `POST /plans/{name}/rename`, carrying the new name. [session's pick, owner deferred (t127): one call per plan, t130]
- A rename takes effect when it is made. [session's pick, owner deferred (t127): no rename needs scheduling ahead, t131]
- A rename is stored as one "plan renamed" change. [session's pick, owner deferred (t127): one fact, not 400,000 row changes, t132]
- The projector rewrites the plan column on every row on that plan, and the trigger keeps no change for those rewrites. [t46, t133]
- Renaming requires an admin role, through billing's existing internal authentication. [session's pick, owner deferred (t127): the same gate as finance, t134]
- A rename to a name that a subscription already holds is refused. [prompt, "Plan renames are names only", t135]

### Charges

- The processor accepts an idempotency key, and resending the same key returns the first charge's result. [owner, t80]
- Billing learns a charge's outcome from the response to the charge call only, and only creates charges. Refunds are done by hand at the processor. [owner, t81]
- The charge run stores a "charge due" event before calling the processor. [design-for-replay#act-only-after-stored, t50]
- The store refuses a second "charge due" for the same subscription and charge date. [tenets/design-for-replay.md, Terms, t51]
  - That rule has no id there.
- The charge reaction sends the "charge due" event's id plus "charge" as the idempotency key. [owner, t80; t95]
- The reaction retries a "charge due" with that same key until an outcome is stored. [design-for-replay#outside-effect-once-per-event, t96]
- The processor's outcome is stored as its own event before the next charge date moves. [design-for-replay#act-only-after-stored, t52]
- The stored outcome keeps the processor's charge id, the amount and the outcome, as the processor returned them. [owner, t82 and t83; t97]
- The old charge job skips any subscription that has a "charge due" with no stored outcome. [prompt, "no customer charged wrongly or twice", t53]

### Losses at the processor (owner, t83)

- **(a) A charge deleted at the processor:** not accepted. The owner says nobody deletes charges there. Billing keeps the charge id, amount and outcome itself (t97), so nothing billing reads is lost if one is deleted.
- **(b) Retention:** the processor keeps every charge, unchanged and findable by id, for seven years. The owner accepts losing records after that.
- **(c) A charge gone when it is fetched by id:** accepted as rare, but it must be reported. A charge the processor can no longer find is reported and never charged again. [t98] Nothing in this design fetches a charge again, because the stored outcome holds what billing needs.

### Erasure

- The row holds the customer id, name, email and card reference, and all four must go. Amounts and dates stay for the books under an anonymous id. [owner, t84]
- A "subscription belongs to customer" record holds those four fields, and no other change holds any of them. [owner, t84; t99]
- Erasure stores a tombstone that names that record. [design-for-replay#events-unedited-tombstone-removal, t100]
- The projector clears the four fields from the row. [owner, t84; t101]
- After erasure, the subscription id is the anonymous id that finance sees. [owner, t84; t102]
- An active, paused or unpaid subscription is cancelled as of the request, then erased. Nothing is charged after that, and any unpaid amount stays in the books under the anonymous id. [owner, t113]
- The cancellation and the tombstone are stored together in one write. [owner, t113; t117]
- Then the projector clears the row, and only then does billing answer the privacy service. [design-for-replay#act-only-after-stored, t118]
- What tells the privacy service the request is handled: billing's success response, sent only once the tombstone is stored and the row is cleared. [owner, t114]
- The privacy service calls `POST /subscriptions/{id}/erasure` with its request id. [owner, t85, an internal HTTP call; path is the session's pick: billing's existing resource path, t121]
- The privacy service keeps every request, findable by its id. The tombstone holds only the request id and the subscription id. [owner, t115; t119]
- Losses (owner, t116), recorded as the condition the no-copy tombstone rests on [t120]:
  - **(a)** The privacy team must not delete a request that a tombstone names. Not accepted.
  - **(b)** The privacy service removes requests after a retention period, which must be at least as long as finance keeps the books. Losing a request only after that is accepted.
  - **(c)** A request gone within that period is not accepted. After it, the tombstone alone shows that an erasure happened.

### Clock and zone

- Months are cut in Europe/Stockholm, and the zone is passed into the revenue computation. [owner, t2; utc-computation#utc-unless-one-zone-matters, t56]
  - Why this zone: finance closes its months in Stockholm time.
- Every other instant is kept and computed in UTC. [utc-computation#utc-unless-one-zone-matters, t57]
- The next charge date stays a calendar date with no time. [strategies/utc-computation.md, MISAPPLICATIONS, t58]
  - That rule has no id there.
- No input arrives with an offset of its own that a reader cares about, so no offset is kept beside an instant.

### Stopping the change and shipping in small steps

- Billing's write path moves behind the rollout flag `subscription_changes_from_events`. [flag-your-changes#decide-what-needs-flag, t59]
- The charge path moves behind its own rollout flag `charges_from_events`. [flag-your-changes#decide-what-needs-flag, t60]
- Both flags start off. [flag-your-changes#wire-behind-flag-off, t61]
- Each flag widens from internal test subscriptions to a growing share of all subscriptions. [flag-your-changes#activate-progressively, t62]
- Each flag and its old path are removed in their own change once the flag is fully on. [flag-your-changes#remove-rollout-flags, t63]
- Turning `subscription_changes_from_events` off first waits until the projector has applied every stored change. [prompt, "customers' billing stays correct when I do", t64]
- The revenue endpoint, the rename endpoint, the erasure endpoint and the API endpoints for the other teams are new and opt-in, so they ship with no flag. [flag-your-changes#decide-what-needs-flag]
- Each slice deploys and rolls back on its own. [many-more-much-smaller-steps#shared-rollback-fate, t65]
- Structural changes land as their own stories, before the behaviour that needs them. [many-more-much-smaller-steps#mixed-structural-behavioral, t66]
- Billing's writes are spread across several services today, so a structural story brings them into one place first. [owner, t89; t107]

### Signals before anything goes live

- An alert fires when the oldest stored change not yet in its row passes a set age. [dont-fly-blind#no-failure-signals, t67]
- An alert fires when a "charge due" has no outcome after a set time. [dont-fly-blind#no-failure-signals, t68]
- An alert fires on two successful charges for one subscription and charge date. [dont-fly-blind#no-failure-signals, t69]
- A nightly check compares each row with the row rebuilt from its kept changes, and alerts on any difference. [dont-fly-blind#no-failure-signals, t70]
- No signal counts events stored or charges sent. [dont-fly-blind#vanity-metrics, t71]

### Where reasoning lives

- The feature's reasoning is kept in this design section. [say-it-once#feature-reasoning-in-design-doc, t73]

### First-slice decisions

- There is no slice 0. Postgres, Kubernetes and a scheduled charge job already run, and a new table is not a slice 0. [thin-vertical-slice#needs-slice-zero, t75]
- The feature is cut into one vertical slice per part the request names, most wanted first. [thin-vertical-slice#one-slice-not-split, t76]
  - It was then reordered so that every write is kept before the import runs. [t112]
  - No cut was made because something was too large to review, so no size reasons are recorded.
- Slices:
  - Slice 1 (vertical, walking skeleton): Rebuild a past month's revenue from the kept changes.
  - Slice 2 (vertical): Keep every write to a subscription, whoever makes it.
  - Slice 3 (vertical): Bring the existing subscriptions into the kept history.
  - Structural, before slice 5: Send every billing write to the subscriptions table through one place.
  - Slice 5 (vertical): Apply billing's own changes from the kept history, behind a switch.
  - Slice 6 (vertical): Keep a plan's old name for the days before its rename.
  - Slice 7 (vertical): Erase a customer while their amounts stay in the books.
  - Slice 8 (vertical): Charge each due subscription exactly once.
  - Slice 9 (vertical): Let invoicing and the dashboard change subscriptions through billing's API.
  - Slice 10 (vertical): Close the subscriptions table to the other services.

### Shared contracts for parallel work

- The change store table and its kinds of change are created by "Rebuild a past month's revenue from the kept changes". Later stories add kinds of change to it.
- The trigger is created by "Keep every write to a subscription, whoever makes it".
- The projector and its checkpoint are created by "Apply billing's own changes from the kept history, behind a switch".
- Migrations are numbered in story order. A story never edits another story's migration.
- Errors use the shape billing's API uses today.
- Unit tests are written in Kotlin on JUnit 5. The logic is more than glue.

---

## Stories

### Rebuild a past month's revenue from the kept changes

Slice 1, the walking skeleton.

As a finance analyst, I need a past month's revenue rebuilt from the kept changes, so that I can reconcile it against the books.

Out of scope: how changes get kept, which the later stories cover.

Acceptance:

```gherkin
Scenario: finance rebuilds a past month from the kept changes
  Given subscription S on plan "Pro" at 300.00 a month since 2019-03-05
  And a change of S to plan "Basic" at 90.00, taking effect 2019-04-11 14:00 Stockholm time
  When finance asks for the revenue of 2019-04
  Then the CSV has the line "S,160.00,Pro 300.00 10; Basic 90.00 20"

Scenario: only days active at their end earn revenue
  Given subscription S on plan "Pro" at 300.00 a month since 2019-03-05
  And a change of S to status paused, taking effect 2019-06-21 10:00 Stockholm time
  When finance asks for the revenue of 2019-06
  Then the CSV has the line "S,200.00,Pro 300.00 20"

Scenario Outline: a line is prorated by the days in its month and rounded half-up
  Given subscription S on plan "Pro" at <price> a month, active for <days> days of <month>
  When finance asks for the revenue of <month>
  Then the CSV line for S has revenue <revenue>

  Examples:
    | price  | month   | days | revenue |
    | 300.00 | 2019-02 | 28   | 300.00  |
    | 100.00 | 2019-03 | 10   | 32.26   |
    | 100.00 | 2019-04 | 1    | 3.33    |
    | 100.05 | 2019-04 | 15   | 50.03   |

Scenario: the total is the sum of the rounded lines
  Given three subscriptions on plan "Pro" at 100.00 a month, each active for 10 days of 2019-04, and none other in 2019-04
  When finance asks for the revenue of 2019-04
  Then the CSV's last line is "total,99.99,"

Scenario: a month that has not ended is refused
  Given it is 2026-12-31 23:30 Stockholm time
  When finance asks for the revenue of 2026-12
  Then the request is refused with "2026-12 has not ended"

Scenario: the month that has just ended is answered
  Given it is 2027-01-01 00:30 Stockholm time
  When finance asks for the revenue of 2026-12
  Then the response is a CSV

Scenario: a month that started before the history is refused
  Given the earliest kept change takes effect 2019-03-05
  When finance asks for the revenue of 2019-03
  Then the request is refused with "no history before 2019-03-05"

Scenario: a caller without the finance role is refused
  Given a caller without the finance role
  When the caller asks for the revenue of 2019-04
  Then the response is 403
```

- A malformed month such as "2019-13" is answered with 400.

Black-box: the first scenario, which is the epic's happy path.

Constraints:
- Amounts are computed in exact decimals, never in floating point.
- The Stockholm zone is passed into the computation and never read from the machine.

### Keep every write to a subscription, whoever makes it

Slice 2, vertical.

As a finance analyst, I need every write to a subscription kept, whoever makes it, so that the rebuilt month includes changes made outside billing.

Out of scope:
- Moving invoicing and the dashboard to billing's API ("Let invoicing and the dashboard change subscriptions through billing's API").
- Billing storing its changes first ("Apply billing's own changes from the kept history, behind a switch").

Acceptance:

```gherkin
Scenario: a price the dashboard sets directly is kept
  Given subscription S on plan "Team" at 300.00 a month
  When the dashboard sets S's price to 250.00 directly in the subscriptions table
  Then S's newest kept change sets the price to 250.00
  And that change takes effect at the time of the write

Scenario: a status invoicing sets directly is kept
  Given subscription S on plan "Team" at 300.00 a month, active
  When invoicing sets S's status to unpaid directly in the subscriptions table
  Then S's newest kept change sets the status to unpaid

Scenario: a change billing makes in place is kept
  Given subscription S on plan "Team" at 300.00 a month
  When billing changes S to plan "Starter" at 100.00 through its API
  Then S's newest kept change sets the plan to "Starter" at 100.00

Scenario: personal details written directly are kept apart from the subscription's changes
  Given subscription S with email "old@example.com"
  When the dashboard sets S's email to "new@example.com" directly in the subscriptions table
  Then S's customer record holds email "new@example.com"
  And no subscription change is kept for that write

Scenario: a write that changes nothing keeps nothing
  Given subscription S on plan "Team" at 300.00 a month
  When invoicing writes S's row with the values it already holds
  Then no change is kept for that write
```

- A direct write to the customer id, name or card reference is kept the same way: only in the customer record.
- The nightly check alerts on every row that differs from the row rebuilt from its kept changes.

Black-box: the first scenario, which is the epic's unhappy path.

Constraints:
- A write and its kept change commit in one transaction. This is the trigger deviation recorded in the epic.
- The kept changes for one subscription are ordered as their writes were committed.

Depends on: Rebuild a past month's revenue from the kept changes.

### Bring the existing subscriptions into the kept history

Slice 3, vertical.

As a finance analyst, I need each existing subscription's state kept as of the import, so that every month after the import can be rebuilt.

Out of scope: history from before the import.

Acceptance:
- Every row in the subscriptions table has exactly one "brought over" change. It holds the row's plan, price, status and next charge date, and takes effect at the import.
- Every row's customer id, name, email and card reference are in its customer record, and in no change.
- The script's difference report, which compares each row rebuilt from its kept changes with the row itself, lists no difference.
- A second run of the script stores no change.

Black-box: none.

Constraints:
- No direct write commits between the script reading the rows and storing their changes.
- All of the import's changes are stored in one write.
- The script has no unit or black-box tests. Its check is the difference report, per the import deviation recorded in the epic.

Depends on: Keep every write to a subscription, whoever makes it.

Notes: Run once, by hand, after "Keep every write to a subscription, whoever makes it" is deployed.

### Send every billing write to the subscriptions table through one place

Structural: brings billing's writes to the subscriptions table, which are spread across several services today, into one place. "Apply billing's own changes from the kept history, behind a switch" needs this.

Acceptance:
- Every existing test passes unchanged.
- No code outside that one place writes to the subscriptions table.

Constraints:
- No behaviour changes.

### Apply billing's own changes from the kept history, behind a switch

Slice 5, vertical.

As the owner of billing, I need billing's changes applied from the kept history behind a switch I can turn off, so that I can stop the change with billing still correct.

Out of scope: charges ("Charge each due subscription exactly once").

Acceptance:

```gherkin
Scenario Outline: a plan change through billing's API is kept and applied
  Given subscription S on plan "Team" at 300.00 a month
  And subscription_changes_from_events is <switch>
  When billing changes S to plan "Starter" at 100.00 through its API
  Then S's newest kept change sets the plan to "Starter" at 100.00
  And S has one kept change for that request
  And S's row, read straight after the response, shows plan "Starter" at 100.00

  Examples:
    | switch |
    | on     |
    | off    |
```

- An alert fires when the oldest stored change not yet applied to its row passes its set age.

Black-box: both rows of the outline.

Constraints:
- With the switch on, only the projector writes the row, and the trigger keeps no second change for the projector's write.
- Turning the switch off waits until every stored change has been applied.
- Only one pod applies changes at a time, under a Postgres advisory lock.
- `subscription_changes_from_events` is a rollout flag that starts off and is removed in its own change once fully on.

Depends on:
- Keep every write to a subscription, whoever makes it.
- Send every billing write to the subscriptions table through one place.

### Keep a plan's old name for the days before its rename

Slice 6, vertical.

As a finance analyst, I need a renamed plan to keep its old name for the days before the rename, so that each line matches what was invoiced.

Out of scope: any change to prices.

Acceptance:

```gherkin
Scenario: a month that spans a rename shows both names
  Given subscription S on plan "Pro" at 300.00 a month since 2026-01-05
  And a rename of plan "Pro" to "Team", taking effect 2026-06-15 09:00 Stockholm time
  When finance asks for the revenue of 2026-06
  Then the CSV has the line "S,300.00,Pro 300.00 14; Team 300.00 16"

Scenario: a rename is applied to every subscription on the plan
  Given subscription S on plan "Basic" at 100.00 a month
  When an admin renames plan "Basic" to "Starter"
  Then S's row shows plan "Starter" at 100.00
  And one "plan renamed" change from "Basic" to "Starter" is kept

Scenario: a rename onto a name in use is refused
  Given subscription S on plan "Team" at 300.00 a month
  And subscription T on plan "Pro" at 300.00 a month
  When an admin renames plan "Pro" to "Team"
  Then the request is refused with "plan "Team" already exists"
  And T's row shows plan "Pro"
```

- Renaming a plan that no subscription holds is answered with 404.
- A caller without the admin role is answered with 403.

Black-box: the second scenario.

Depends on: Apply billing's own changes from the kept history, behind a switch.

### Erase a customer while their amounts stay in the books

Slice 7, vertical.

As the privacy team, I need a customer's personal details erased from billing, so that their erasure request is met.

Out of scope: refunds and unpaid amounts, which are handled by hand.

Acceptance:

```gherkin
Scenario: an erased customer's details are gone
  Given subscription S active on plan "Team" at 300.00 a month, with email "ada@example.com"
  When the privacy service asks billing to erase S with request "R-1"
  Then the response is 200
  And S's row has an empty customer id, name, email and card reference
  And no kept change or record holds "ada@example.com"
  And a tombstone naming "R-1" and S is kept

Scenario: erasure cancels the subscription as of the request
  Given subscription S on plan "Team" at 300.00 a month since 2019-03-05
  And an erasure of S taking effect 2019-06-21 10:00 Stockholm time
  When finance asks for the revenue of 2019-06
  Then the CSV has the line "S,200.00,Team 300.00 20"

Scenario: the same request sent twice is erased once
  Given S erased with request "R-1"
  When the privacy service asks billing to erase S with request "R-1"
  Then the response is 200
  And one tombstone naming "R-1" is kept
```

- An unknown subscription is answered with 404.

Black-box: the first scenario.

Constraints:
- The cancellation and the tombstone are stored in one write.
- Billing answers only after the projector has cleared the row.
- The tombstone holds only the request id and the subscription id.

Depends on:
- Bring the existing subscriptions into the kept history.
- Keep a plan's old name for the days before its rename.

### Charge each due subscription exactly once

Slice 8, vertical.

As a subscriber, I need each due charge made exactly once, so that I am never charged twice.

Out of scope:
- Decline handling and retries, which stay as they are today.
- Refunds, which are done by hand at the processor.

Acceptance:

```gherkin
Background:
  Given subscription S active on plan "Team" at 300.00 a month, next charge date 2019-05-05
  And charges_from_events is on

Scenario: a due subscription is charged once
  When the charge run starts
  Then the processor holds one charge of 300.00 for S
  And S's kept changes hold the outcome succeeded
  And S's next charge date is 2019-06-05

Scenario: a second charge run charges nothing more
  Given the charge run has charged S
  When the charge run starts again
  Then the processor holds one charge for S

Scenario: a run that stopped before keeping the outcome does not charge twice
  Given the charge run stopped after the processor charged S and before the outcome was kept
  When the charge run starts again
  Then the processor holds one charge for S
  And S's kept changes hold the outcome succeeded

Scenario: a declined charge leaves the next charge date
  Given the processor declines S's card
  When the charge run starts
  Then S's kept changes hold the outcome declined
  And S's next charge date is 2019-05-05

Scenario: switching off with a charge in flight
  Given a charge due for S with no kept outcome
  And charges_from_events is off
  When the old charge job runs
  Then the processor holds no new charge for S
```

- An alert fires on a "charge due" with no outcome after a set time.
- An alert fires on two successful charges for one subscription and charge date.

Black-box: the second scenario.

Constraints:
- A "charge due" is stored before the processor is called, and only one is stored per subscription and charge date.
- The idempotency key is the "charge due" id plus "charge", and retries reuse it until an outcome is kept.
- The outcome is stored before the next charge date moves.
- `charges_from_events` is a rollout flag that starts off and is removed in its own change once fully on.

Depends on: Erase a customer while their amounts stay in the books.

Notes: Which subscriptions are due, and for what amount, follows today's charge job.

### Let invoicing and the dashboard change subscriptions through billing's API

Slice 9, vertical.

As a developer on invoicing or the dashboard, I need billing's API to make each change we make today, so that we can stop writing to billing's table.

Acceptance:

```gherkin
Scenario Outline: each change made directly today has an endpoint
  Given subscription S on plan "Team" at 300.00 a month, active
  When <caller> <request> through billing's API
  Then S's newest kept change sets the <field> to <value>

  Examples:
    | caller        | request                  | field  | value     |
    | the dashboard | cancels S                | status | cancelled |
    | the dashboard | sets S's price to 250.00 | price  | 250.00    |
    | invoicing     | marks S unpaid           | status | unpaid    |
```

- `GET /subscriptions/{id}` returns S's plan, price, status and next charge date.
- The expectations invoicing and the dashboard have of billing run in billing's suite, and a failing one blocks billing's change.

Black-box: the dashboard's price row.

Depends on: Apply billing's own changes from the kept history, behind a switch.

### Close the subscriptions table to the other services

Slice 10, vertical.

As the owner of billing, I need the table closed to invoicing and the dashboard, so that only billing changes subscription data.

Acceptance:
- Invoicing's database role can neither read nor write the subscriptions table.
- The dashboard's database role can neither read nor write the subscriptions table.

Constraints:
- This lands only after both teams have confirmed they use billing's API.

Depends on: Let invoicing and the dashboard change subscriptions through billing's API.

---

## Dependencies

- Rebuild a past month's revenue from the kept changes → Keep every write to a subscription, whoever makes it → Bring the existing subscriptions into the kept history.
- Send every billing write to the subscriptions table through one place can run in parallel with the three above.
- Apply billing's own changes from the kept history, behind a switch needs:
  - Keep every write to a subscription, whoever makes it;
  - Send every billing write to the subscriptions table through one place.
- After it, these run in sequence, because all three change the projector:
  - Keep a plan's old name for the days before its rename;
  - Erase a customer while their amounts stay in the books (also needs Bring the existing subscriptions into the kept history);
  - Charge each due subscription exactly once.
- Let invoicing and the dashboard change subscriptions through billing's API needs Apply billing's own changes from the kept history, behind a switch. It can run in parallel with the rename, erasure and charge stories.
- Close the subscriptions table to the other services needs Let invoicing and the dashboard change subscriptions through billing's API, and both teams having moved.
- Follow-ups, not filed as stories: remove `subscription_changes_from_events` and `charges_from_events`, each with its old path and each in its own change, once fully on. The trigger goes when the first flag goes and the table is closed.
