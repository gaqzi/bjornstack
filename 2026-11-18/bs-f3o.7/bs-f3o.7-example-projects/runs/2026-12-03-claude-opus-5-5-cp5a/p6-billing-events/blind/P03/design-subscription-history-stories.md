# Keep every change to a subscription so support can explain it

As a support agent, I need every change to a subscription kept, so that I
can tell a customer what happened to their subscription.

After this ships, every change to a subscription is kept, with when it
happened and what it changed. Support can tell a customer exactly what
happened to their subscription, where today only the current row exists.
(Owner, t2)

The second feature, built on this same history: finance rebuilds the
revenue for any past month, with months closed in Stockholm time. (Owner,
t1)

## Out of scope

- No change to how prices are calculated or to what each plan costs.
  (Owner, t4)
- No new reporting screens for finance. The rebuilt revenue is data, not a
  UI. (Owner, t4)
- No change to which plans exist, what they include or what they cost. The
  rename itself is Basic to Starter and Pro to Team, with prices unchanged.
  This work must keep the name a customer was on at the time in the
  history. (Owner, t4)
- No change to the card processor's side of the integration. (Owner, t4)
- Finance's rebuild of past months' revenue. That is the second feature.
  (Owner, t1)
- No change to what billing does after a declined charge. (Owner, t92)

## To check in the code

There was no code to read in this session (owner, t3). Each item below is
what the design assumes, together with the stories that rest on it.

- Whether each service connects to Postgres under its own role or
  application name, so that the trigger can tell billing, invoicing and the
  support dashboard apart. Stories 1 and 8.
- Where the customer's name, email and card reference are stored today.
  Story 6.
- Which columns invoicing and the support dashboard read and write in the
  subscriptions table. Story 7.
- Whether a subscription holds its plan as a name in text or as an id into
  a plans table. If it is an id, a rename changes no subscription row, and
  story 5 needs revisiting. Story 5.
- How service-to-service calls are authorised. Stories 1 and 7.
- What schedules charges today, and whether the charge run takes an "as of"
  date. Story 4.
- How a subscription's billing period is known. Story 4.
- Whether the card processor sends webhooks. Story 4.
- Which billing endpoint makes a plan change today. Stories 1 and 3.

## Verification

| Decision | Who decided |
|---|---|
| Entry points: `GET /subscriptions/{id}/history` on billing, which the support dashboard calls | Owner, t14 |
| Changes enter through billing's API, or through direct SQL against the subscriptions table issued the way invoicing and the dashboard issue it | Owner, t16; prompt: "They sometimes update it directly too" |
| What is observed: the history response and the subscriptions row | Owner, t14, t19 |
| Postgres and billing's projector run for real | testing__black-box-integration#real-inside-stub-outside (t8) |
| The card processor is stubbed | testing__black-box-integration#real-inside-stub-outside (t9) |
| The tests play invoicing and the support dashboard, because both deploy separately | testing__black-box-integration#real-inside-stub-outside; owner, t15 |
| Consumer-side contract tests for the card processor, covering only the charge calls billing makes, a repeated idempotency key included | testing__contract#identify-what-you-use (t10); owner, t69 |
| Provider-side contract tests: the contracts invoicing and the support dashboard give for billing's API run in billing's build | testing__contract#collect-consumer-contracts; owner, t15 |
| No compliance suite: there is one implementation and no stateful fake | guidance index, compliance-test-suites (t11) |
| The black-box tests are written in Kotlin | prompt: "It is written in Kotlin with Spring and Postgres" (t5) |
| The unit tests are written in Kotlin and run under JUnit 5 | prompt (t6); the session's pick: the standard harness for Spring and Kotlin (t7) |
| The time on an entry is read once per change and passed in | time-in-tests#clock-in-coordination-only (t13) |
| Tests that depend on a charge being due use subscriptions dated far from today. The charge run's "as of" date is input, with no controlled clock | time-in-tests#how-tests-get-times, case 2 (t12); time-in-tests#controlled-clock-as-collaborator |
| One happy path and one unhappy path per boundary. The unhappy path is the top-ranked failure, data lost | testing#budget-each-layer; testing__black-box-integration#one-happy-one-unhappy; owner, t16 |
| What support does with each entry: reads it to the customer and launches nothing from it | Owner, t17 |

```gherkin
Scenario: support sees a plan change made through billing
  Given subscription S on plan "Basic" at 9.00, status active, next charge date 2031-01-15
  When S is changed to plan "Pro" at 19.00 through billing's API
  Then S's history has an entry of kind changed with plan from "Basic" to "Pro"
  And that entry has price from 9.00 to 19.00
  And that entry has by billing
  And that entry's time falls between when the change was sent and when it was answered

Scenario: a change invoicing writes straight to the table is not lost
  Given subscription S on plan "Basic" at 9.00, status active, next charge date 2031-01-15
  When invoicing sets S's status to past_due directly in the subscriptions table
  Then S's history has an entry of kind changed with status from active to past_due
  And that entry has by invoicing
```

The happy path was approved by the owner (t19). The unhappy path was
chosen by the owner (t16).

## Shared contract

Every story uses this contract, so no story invents its own.

- `GET /subscriptions/{id}/history` answers 200 with the entries newest
  first. An unknown id gets 404.
- Each entry carries these fields:
  - `at`: a UTC instant;
  - `by`: one of `billing`, `invoicing`, `support-dashboard`, `migration`;
  - `kind`: one of `created`, `changed`, `brought_over`, `plan_renamed`,
    `charged`, `charge_failed`, `erased`;
  - `changes`: a list of `{field, from, to}` over plan, price, status and
    next_charge_date.
- No stored change ever holds a name, an email, a card reference or a
  customer id.
- Story 1 creates the change table. Every later schema change is numbered
  after story 1's.
- A refused race answers 409. An invalid change request answers 422.

## Architecture

Each decision is followed by who decided it.

### Capabilities and names

- The capability that keeps each customer's subscription is named
  `subscription`. Decided by: the prompt, "each customer's subscription is
  one row" (t20).
- The capability that takes payment for a subscription is named `charge`.
  Decided by: the prompt, "Charges go to a card processor" (t21).
- Erasing a customer is a capability of its own. Decided by:
  domain-first-packaging#identify-domains (t22).
- The erasure capability is named `erasure`, because it names the act
  support is asked for. Decided by: the session's pick, owner deferred
  (t66, t78).
- The history lives inside `subscription`, because the changes are the
  subscription's own record. Decided by: the session's pick, owner deferred
  (t65, t77).
- Sibling capabilities never import each other. A coordinating layer calls
  `subscription` on behalf of `charge` and `erasure`. Decided by:
  domain-first-packaging#no-sibling-domain-imports (t23).
- The card processor's types stay inside one wrapping package. Decided by:
  domain-first-packaging#wrap-external-at-boundary (t24).
- That package is named `cardpayment`, because it names the job rather than
  the vendor. Decided by: the session's pick, owner deferred (t67, t79).
- The stored change is exported as `subscription.Change`, not
  `SubscriptionChanged`, which repeats the package name. Decided by:
  domain-first-packaging#exports-extend-package-name (t25).
- `subscription` exports only its requests, `subscription.Change` and the
  history read. Decided by: intentionally-public#default-unexported (t26).

### Logic kept apart from collaborators

- These are pure Kotlin functions:
  - deciding what changes a request makes;
  - applying a change to the row;
  - turning a change into a history entry.

  Decided by: compute-or-coordinate#logic-apart-from-collaborators (t27).
- The database trigger only stores the old row, the new row and the name of
  the service that wrote it. Kotlin works out what changed. Diffing in SQL
  was rejected because unit tests could not reach it. Decided by:
  compute-or-coordinate#logic-apart-from-collaborators (t28).
- Coordinators receive the store, the clock and the processor client
  already set up. Decided by:
  testing__unit#collaborators-received-set-up (t29).

### Who owns the subscription data

- Billing owns the plan, price, status and next charge date. Changes from
  invoicing and the support dashboard become requests that billing checks.
  Decided by: the owner (t64); boundary-communication#single-owner.
- Invoicing's and the support dashboard's reads and writes of the
  subscriptions table move to billing's API. Decided by:
  boundary-communication#remove-back-doors (t30).
- Both teams will change their code if given a few weeks. Decided by: the
  owner (t14, t15).
- The subscriptions table keeps working for both services until both have
  moved. Decided by: grow-dont-break#add-new-alongside-old (t31).
- Direct access to the table is marked deprecated, and billing's API is
  documented as the replacement. Decided by:
  grow-dont-break#deprecate-external-contracts (t32).

### Order of storing and acting, and replay

- Billing stores a change before anything acts on it. Decided by:
  design-for-replay#act-only-after-stored (t33).
- After a change is stored, the projector updates the subscriptions row.
  Decided by: design-for-replay#state-only-from-projectors (t34).
- Billing answers the API caller only after the projector has applied the
  caller's change. Decided by: design-for-replay#act-only-after-stored
  (t35).
- A charge is sent only after a stored "charge requested" change. Decided
  by: design-for-replay#act-only-after-stored (t36).
- The charge's outcome is stored as a change before the next charge date
  moves. Decided by: design-for-replay#act-only-after-stored (t37).
- The charge reaction checks its own stored record before calling the
  processor and skips any charge it has recorded as done. Decided by:
  design-for-replay#outside-effect-once-per-event (t38).
- Each charge carries the id of its stored "charge requested" change plus
  the reaction name `charge` as its idempotency key. The processor returns
  the first charge's result for a repeat. Decided by: the owner (t69);
  design-for-replay#outside-effect-once-per-event (t80).
- A processor timeout or 5xx is retried on the next charge run with the
  same key. Decided by: the owner (t69, t87).
- When two changes to one subscription race, the store refuses the second,
  and that request gets 409. Decided by: design-for-replay, Rationale,
  "Terms", Unique values (t39); 409 is the session's pick, HTTP's conflict
  status (t85).
  - The rule has no id there.
- A change request that billing finds invalid gets 422, and no change is
  stored. Decided by: the owner (t64, t86).
- An update that changes no value adds no history entry. Decided by: the
  owner's "what it changed" (t2, t88).
- Erasure is a tombstone change that names what it removes and why.
  Decided by: design-for-replay#events-unedited-tombstone-removal (t40).
- Each change stores the plan's name as it read at the time. Decided by:
  the owner (t4, t41).
- A captured change whose only difference is a plan name on billing's list
  of renames is shown as a rename, because that works however the rename is
  run. Decided by: the session's pick (t84); the owner asked for the rename
  to be shown (t70).
- There is no shared event library and no bus. This feature writes its own
  change table, projector and reactions. Decided by:
  earned-abstraction#keep-duplication-under-three (t42).

### Exception: recording direct writes (accepted by the owner, t68)

The trigger records a change in the same transaction that writes the row.
This breaks design-for-replay#state-only-from-projectors.

- What following the rule would cost: the direct writes from invoicing and
  the support dashboard would go unrecorded for weeks, and so would billing's
  own writes whenever the flag is off.
- What breaking it gains: a complete history from story 1 onward, and a
  way to stop that keeps the history.
- How long it holds, in the owner's words: "until
  `subscription_changes_event_first` is fully on and both invoicing and the
  dashboard write only through billing's API. Once that's true, the
  trigger's recording goes." (t68, t83)
- The second person who agreed: the owner, as practicality-beats-purity
  requires.

### Clock and zone

- Times are computed and stored in UTC. Decided by:
  utc-computation#utc-unless-one-zone-matters (t43).
- The next charge date stays a calendar date, not an instant. Decided by:
  utc-computation, MISAPPLICATIONS (t44).
  - The rule has no id there.
- Finance's monthly rebuild, the second feature, takes Europe/Stockholm as
  its zone, because finance closes each month in Stockholm time. Decided
  by: the owner's note on t43; utc-computation#utc-unless-one-zone-matters
  (t81).

### Rollout, flags and stopping

- Each slice ships and rolls back in its own deploy. Decided by:
  many-more-much-smaller-steps#shared-rollback-fate (t45).
- Structural moves are separate stories that land before the behaviour
  that needs them. Decided by:
  many-more-much-smaller-steps#mixed-structural-behavioral (t46).
- The history endpoint ships without a flag. Decided by:
  flag-your-changes#decide-what-needs-flag (t47).
- Billing storing its own changes first sits behind a code-level flag.
  Decided by: flag-your-changes#decide-what-needs-flag (t48).
- That flag is the rollout flag `subscription_changes_event_first`. Decided
  by: flag-your-changes#name-and-classify-flag (t49).
- Recording a charge before sending it sits behind its own flag. Decided
  by: flag-your-changes#decide-what-needs-flag (t50).
- That flag is the rollout flag `charges_recorded_before_sending`. Decided
  by: flag-your-changes#name-and-classify-flag (t51).
- Each flag goes from staging, to a share of production subscriptions, to
  all of them. Decided by: flag-your-changes#activate-progressively (t52).
- Each flag and its off path are removed in a change of their own once the
  flag is fully on. Decided by: flag-your-changes#remove-rollout-flags
  (t53).
- Stopping means turning `subscription_changes_event_first` off, which
  returns billing to updating the row in place. Decided by: the prompt, "I
  can stop the change if something goes wrong" (t54).
- Changes go on being recorded while the flag is off. Decided by: the owner
  (t2, t55).
- Before story 3 ships, the change is stopped by dropping the trigger,
  which leaves the table exactly as billing, invoicing and the dashboard use
  it today. Decided by: many-more-much-smaller-steps#shared-rollback-fate.

### Signals

- An alert fires on the age of the oldest change the projector has not
  applied. Decided by: dont-fly-blind#no-failure-signals (t56).
- A nightly count of rows that differ from a replay of their changes alerts
  above zero. Decided by: dont-fly-blind#no-failure-signals (t57).
- An alert fires on any subscription with two successful charges for one
  charge date. Decided by: dont-fly-blind#no-failure-signals (t58).
- A dashboard shows direct writes per service per day, so it is visible
  when both teams have moved. Decided by:
  dont-fly-blind#no-failure-signals (t59).
- No signal counts how many changes were stored. Decided by:
  dont-fly-blind#vanity-metrics (t60).

### Where the reasoning lives

- The feature's reasoning is kept once, in this file. Decided by:
  say-it-once#feature-reasoning-in-design-doc (t61).

### Migration of the 400,000 subscriptions

The prompt asked for a one-off script written quickly. The skips below
were agreed by the owner (t74), under
practicality-beats-purity#undocumented-deviation.

- It may skip its own unit tests, a black-box pair and packaging.
  - What following the rules would cost: tests and structure for code that
    runs once.
  - What skipping them gains: the script is written quickly.
- What it keeps: one "brought over" change per subscription, stored in
  batches, with each batch in one write.
- How its result is checked instead:
  - a dry run on a copy of production;
  - after the real run, a check that every subscription has exactly one
    starting entry matching its old row.
- One invalid row rejects the whole run. Decided by: design-for-replay,
  Rationale, "Many records at once" (t75).
  - The rule has no id there.
- The migration skips any subscription that already has a recorded change,
  and that subscription's history starts from the old row in its first
  change, because the trigger may record a change before the migration
  reaches that subscription. Decided by: the session's pick (t76).

### Erasure

- Changes are keyed by the subscription id and never hold a name, email,
  card reference or customer id. Erasure deletes the customer's personal
  record and the link from the subscription to the customer, and stores a
  tombstone. The amounts and dates remain under the subscription id, which
  then leads to nobody. Decided by: the owner (t71).
- An active subscription is cancelled first, then erased. Decided by: the
  owner (t72).
- The endpoint is `POST /customers/{id}/erasure` on billing, and the
  support dashboard calls it. Decided by: the owner (t73, t82).
- Erasing an already-erased customer answers 200 and stores nothing new.
  Decided by: the session's pick, because a repeated request is harmless
  (t89).
- Backups expire under the existing retention. Any restore re-applies
  every stored erasure tombstone before the database serves traffic.
  Decided by: the owner (t90).

### Slicing

- There is no slice 0, because the path runs on what the prompt names:
  "Kotlin with Spring and Postgres, and it runs on Kubernetes". A new table
  needs no slice 0. Decided by: thin-vertical-slice#needs-slice-zero (t62).
- The feature is cut into one vertical slice per source of change, the
  most wanted first. Decided by: thin-vertical-slice#one-slice-not-split,
  case 1 (t63).
  - Slice marks: stories 1 to 8 are all vertical. Story 1 is slice 1, the
    walking skeleton.
  - No cut was made for size, so there is no size reason.

---

# Stories

## 1. See every change made to a subscription

Slice 1, the walking skeleton.

As a support agent, I need each change listed with when it happened and
who made it, so that I can tell a customer what happened to their
subscription.

Acceptance:

```gherkin
Background:
  Given subscription S created through billing on plan "Basic" at 9.00, status active, next charge date 2031-01-15

Scenario: a change made through billing is listed
  When S is changed to plan "Pro" at 19.00 through billing's API
  Then S's history has an entry of kind changed with plan from "Basic" to "Pro"
  And that entry has price from 9.00 to 19.00
  And that entry has by billing
  And that entry's time falls between when the change was sent and when it was answered

Scenario Outline: a change written straight to the table is listed as its writer's
  When <writer> sets S's status to <to> directly in the subscriptions table
  Then S's history has an entry of kind changed with status from active to <to>
  And that entry has by <writer>

  Examples:
    | writer            | to        |
    | invoicing         | past_due  |
    | support-dashboard | cancelled |

Scenario: entries are listed newest first
  Given invoicing set S's status to past_due directly
  And billing then changed S to plan "Pro" at 19.00
  When the support dashboard reads S's history
  Then the first entry has plan from "Basic" to "Pro"
  And the second entry has status from active to past_due
  And the third entry is of kind created

Scenario: an update that changes no value adds no entry
  When invoicing sets S's status to active directly
  Then S's history holds only its created entry
```

- Reading the history of an unknown subscription id answers 404.

Black-box: the change made through billing, and invoicing's direct write.

Constraints:
- The trigger stores only the old row, the new row and the writer's name,
  and Kotlin decides what changed.
- The recorded change and the row update commit in one transaction.
- Only the support dashboard's service identity may read the history.

## 2. Start an existing subscription's history from what it held when brought over

As a support agent, I need each existing subscription's history to start
from what it held when it was brought over, so that I can tell a customer
what happened to it from that point on.

Acceptance:

```gherkin
Scenario: an untouched subscription is brought over
  Given existing subscription S on plan "Basic" at 9.00, status active, next charge date 2031-01-15, with no recorded change
  When the migration runs
  Then S's history has one entry of kind brought_over with plan "Basic", price 9.00, status active, next charge date 2031-01-15
  And that entry has by migration

Scenario: a subscription changed before the run keeps that change as its start
  Given existing subscription S on plan "Basic" at 9.00, status active
  And invoicing set S's status to past_due directly before the migration ran
  When the migration runs
  Then S's history has no entry of kind brought_over
  And S's oldest entry has status from active to past_due

Scenario: a second run brings nothing over again
  Given the migration has brought over subscription S
  When the migration runs again
  Then S's history has one entry of kind brought_over

Scenario Outline: an invalid row stops the run
  Given existing subscription S with <field> <value>
  When the migration runs
  Then the run stops reporting S with "<reason>"
  And no entry of kind brought_over is stored for any subscription

  Examples:
    | field  | value    | reason                     |
    | plan   | ""       | plan is empty              |
    | price  | missing  | price is missing           |
    | status | "frozen" | status "frozen" is unknown |
```

- After the real run, the check reports no subscription that lacks exactly
  one starting entry matching its old row.

Black-box: none.

Constraints:
- Every row is checked before the first batch is written, and each batch
  is stored in one write.
- The migration locks each row while it stores that row's entry, so a
  concurrent direct write is recorded either before or after it.
- A dry run on a copy of production passes the check before the real run.

Depends on: See every change made to a subscription.

Notes: By agreement (t74), the migration has no unit tests or black-box
pair of its own, and it runs as a one-off command of billing's image.

## 3. Billing's own changes take effect only from a stored change

As the owner of billing, I need billing's own changes to take effect only
from a stored change, so that any subscription can be rebuilt from its
changes.

Acceptance:

```gherkin
Scenario Outline: billing's change is kept with the rollout on or off
  Given subscription S on plan "Basic" at 9.00, status active
  And subscription_changes_event_first is <state> for S
  When S is changed to plan "Pro" at 19.00 through billing's API
  Then the answer shows plan "Pro" at 19.00
  And S's history has an entry with plan from "Basic" to "Pro" by billing
  And the nightly check reports no difference for S

  Examples:
    | state |
    | on    |
    | off   |
```

Black-box: the epic's happy path, run once with the flag on and once with
it off.

Constraints:
- With the flag on, only the projector writes the subscriptions row, and
  the trigger records nothing for the projector's own writes.
- Billing answers the caller only after the projector has applied the
  caller's change.
- The store refuses a second change with the same sequence number for one
  subscription, and that request answers 409.
- Each change holds only the fields it changed, and for each field the row
  holds the value from the highest-numbered change that set it.
- Turning the flag off waits until the projector has applied every stored
  change.

Depends on: See every change made to a subscription.

## 4. Charge a customer once for each charge date

As a customer, I need to be charged once for each charge date, so that I
pay what my plan costs and no more.

Acceptance:

```gherkin
Scenario: a due subscription is charged once
  Given subscription S on monthly plan "Pro" at 19.00, status active, next charge date 2030-03-01
  When billing's charge run runs as of 2030-03-01
  Then the card processor received one charge of 19.00 for S
  And S's history has an entry of kind charged with next charge date from 2030-03-01 to 2030-04-01

Scenario: a charge repeated after a stop is not charged again
  Given subscription S on monthly plan "Pro" at 19.00, status active, next charge date 2030-03-01
  And the processor charged S for 2030-03-01 but no outcome was stored
  When billing's charge run runs as of 2030-03-01
  Then the processor received the same idempotency key as the first charge
  And S's history has one entry of kind charged

Scenario: a declined charge leaves the charge date
  Given subscription S on monthly plan "Pro" at 19.00, status active, next charge date 2030-03-01
  And the processor declines S's card
  When billing's charge run runs as of 2030-03-01
  Then S's history has an entry of kind charge_failed
  And S's next charge date is 2030-03-01

Scenario: a processor timeout is retried with the same key
  Given subscription S on monthly plan "Pro" at 19.00, status active, next charge date 2030-03-01
  And the processor timed out on S's charge for 2030-03-01
  When billing's charge run runs again as of 2030-03-01
  Then the processor received the same idempotency key as the first attempt

Scenario: a cancelled subscription is not charged
  Given subscription S on monthly plan "Pro" at 19.00, status cancelled, next charge date 2030-03-01
  When billing's charge run runs as of 2030-03-01
  Then the card processor received no charge for S
```

Black-box: the due subscription charged once.

Constraints:
- The charge run decides on a subscription only after the projector has
  applied that subscription's newest change.
- With `charges_recorded_before_sending` off, charges run as they do today.

Depends on: Billing's own changes take effect only from a stored change.

## 5. Show a plan rename as a rename

As a support agent, I need a plan rename shown as a rename, so that I can
explain to a customer why their plan's name changed.

Acceptance:

```gherkin
Scenario Outline: a renamed plan keeps its old name in earlier entries
  Given subscription S created on plan "<old>" at <price>
  When the rename of "<old>" to "<new>" is applied to S's subscription row
  Then S's history has an entry of kind plan_renamed with plan from "<old>" to "<new>"
  And that entry has no price change
  And S's created entry still has plan "<old>"

  Examples:
    | old   | new     | price |
    | Basic | Starter | 9.00  |
    | Pro   | Team    | 19.00 |

Scenario: a real plan change is not a rename
  Given subscription S created on plan "Basic" at 9.00
  When S is changed to plan "Pro" at 19.00 through billing's API
  Then S's history has an entry of kind changed with plan from "Basic" to "Pro"
```

Black-box: none.

Constraints:
- Billing holds the list of renames, "Basic" to "Starter" and "Pro" to
  "Team", and only a change whose sole difference is a listed name is a
  rename.

Depends on: See every change made to a subscription.

## 6. Erase a customer and keep the books anonymous

As a customer who asks to be erased, I need my name, email and card
reference gone from billing, so that billing no longer holds anything that
identifies me.

Acceptance:

```gherkin
Background:
  Given customer C with name "Ada Lind", email "ada@example.com", card reference "card_123"
  And subscription S of C on plan "Pro" at 19.00, status active
  And a charged entry on S of 19.00 for 2030-03-01

Scenario: an active customer is cancelled, then erased
  When the support dashboard asks billing to erase C
  Then the answer is 200
  And S's history has an entry with status from active to cancelled by support-dashboard
  And S's history has an entry of kind erased
  And S's history still has the charged entry of 19.00 for 2030-03-01
  And no table in billing's database holds "Ada Lind"
  And no table holds "ada@example.com"
  And no table holds "card_123"
  And nothing in billing's database links S to C

Scenario: erasing an erased customer changes nothing
  Given the support dashboard has erased C
  When the support dashboard asks billing to erase C
  Then the answer is 200
  And S's history has one entry of kind erased
```

- Erasing an unknown customer answers 404.

Black-box: the erasure of C.

Constraints:
- The cancellation is stored before the tombstone.
- No stored change ever holds a name, email, card reference or customer
  id.
- Any restore from a backup re-applies every stored erasure tombstone
  before the database serves traffic.

Depends on: Show a plan rename as a rename, because both stories edit the
function that turns a change into an entry.

Notes: The endpoint is `POST /customers/{id}/erasure`.

## 7. Let invoicing and the dashboard change subscriptions through billing

As the invoicing or support dashboard team, I need to change a
subscription through billing's API, so that my changes are checked and kept
like billing's own.

Acceptance:

```gherkin
Background:
  Given subscription S on plan "Basic" at 9.00, status active

Scenario Outline: a change sent through billing is kept as the caller's
  When <caller> sends S's status <to> through billing's API
  Then the answer is 200
  And S's history has an entry with status from active to <to> by <caller>

  Examples:
    | caller            | to        |
    | invoicing         | past_due  |
    | support-dashboard | cancelled |

Scenario: an invalid change is refused
  When the support dashboard sends S's status "frozen" through billing's API
  Then the answer is 422 with "status "frozen" is unknown"
  And S's history has no new entry
```

- `GET /subscriptions/S` returns S's plan, price, status and next charge
  date.
- The contracts from invoicing and the support dashboard run in billing's
  build and pass.

Black-box: invoicing's change and the refusal.

Constraints:
- The caller is identified by its service credentials, never by a field it
  sends.

Depends on: Billing's own changes take effect only from a stored change.

## 8. Refuse direct access to the table once every writer uses billing

As the owner of billing, I need direct reads and writes of the
subscriptions table refused once both teams use billing's API, so that no
change can bypass billing's checks.

Acceptance:

```gherkin
Scenario: a direct update is refused
  Given subscription S on plan "Basic" at 9.00, status active
  When invoicing sets S's status to past_due directly in the subscriptions table
  Then the update fails with permission denied
  And S's status is active
  And S's history has no new entry
```

- The trigger that records direct writes is gone from the database.

Black-box: the refused direct update.

Constraints:
- This ships only once `subscription_changes_event_first` is fully on and
  both teams have confirmed that they have moved to billing's API.

Depends on: Billing's own changes take effect only from a stored change;
Let invoicing and the dashboard change subscriptions through billing.

---

# Dependencies

- "See every change made to a subscription" comes first.
- After it, these three can run in parallel:
  - "Start an existing subscription's history from what it held when
    brought over"
  - "Billing's own changes take effect only from a stored change"
  - "Show a plan rename as a rename"
- "Erase a customer and keep the books anonymous" follows "Show a plan
  rename as a rename", because both edit the function that turns a change
  into an entry.
- These two follow "Billing's own changes take effect only from a stored
  change" and can run in parallel with each other:
  - "Charge a customer once for each charge date"
  - "Let invoicing and the dashboard change subscriptions through billing"
- "Refuse direct access to the table once every writer uses billing" comes
  last.
