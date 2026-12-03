# Subscription history: design and stories

Every design choice below says what was decided and who decided it:

- `tN` is a numbered thread from the definition session.
- "Owner" marks your own answer on that thread.
- `<strategy>#<id>` cites the strategy step that settles a choice.
- "Session's pick" marks a builder's choice. Where you handed a choice back, it reads "session's pick, owner deferred".

The billing code was not available to the session (t4), so every fact about today's system comes from the prompt or from your answers.

---

## Feature 1 (epic): Rebuild any past month's revenue from kept history

As a finance analyst, I need every change to a subscription kept, so that I can rebuild the revenue for any past month. *(Owner, t1)*

**What is true after it ships** (owner, t3): Finance can rebuild any past month's revenue from the kept history, even for erased customers, while charges stay correct and never go out twice.

**Out of scope** (owner, t2, unless marked):
- When the plan rename happens. The names are already set: Basic becomes Starter, Pro becomes Team, and prices do not change.
- Changing prices, plans or billing rules.
- New screens in the support dashboard or new finance reports, beyond what is needed to read the history.
- Changing which card processor is used.
- Months before the import month. They are answered "no history" (owner, t17).
- Chargebacks. They are handled by hand, outside billing (owner, t90).

### Verification

- **Entry point:** `GET /revenue/{yyyy-mm}` on billing. Only callers with the finance role may call it. *(Owner, t15, t88)*
- **What is observed:** the response's lines and its total.
- **What runs for real:** billing and its Postgres, started with Testcontainers. *(t6, testing__black-box-integration#real-inside-stub-outside; t12, session's pick)*
- **What is stubbed:** the card processor, by WireMock at its HTTP boundary. *(t6; t13, session's pick)*
- **Contract tests:**
  - The card processor gets consumer-side tests covering only the calls billing makes. *(t7, testing__contract#identify-what-you-use)*
  - Invoicing and the support dashboard each get a provider-side contract, which runs in billing's suite. *(t8, t112, testing__contract#collect-consumer-contracts)*
- **Compliance suite:** none. *(t9, guidance/index.md, compliance-test-suites)*
  - This rule has no id there.
- **Languages and harnesses:**
  - The black-box tests are written in Kotlin. *(t5, "It is written in Kotlin with Spring and Postgres")*
  - Unit tests are written in Kotlin and run on JUnit 5. *(t10; t11, session's pick)*
- **Unit-tested logic** (testing#push-tests-down, testing#layer-by-what-you-verify). These are proven in unit tests on literal data, not through the entry point:
  - building a month's revenue lines from stored changes (t14);
  - which Stockholm month an instant falls in (t25);
  - which subscriptions are due on a charge run (t49);
  - deciding the changes a request produces, and applying a change to state (t46, t47);
  - the old and new values of a change (t125).
- **Time:**
  - A charge counts in the month the processor accepted it, using the acceptance time in the processor's reply. *(t23, from owner t16)*
  - A month is a calendar month in Europe/Stockholm. *(t24, owner t15)*
  - Month decisions are unit-tested with the times passed in. *(t25, time-in-tests#how-tests-get-times)*
  - In black-box tests, the stubbed processor's reply carries the acceptance time, dated mid-month in 2041. *(t26, time-in-tests#fixed-times-far-from-boundaries)*
  - The charge run takes the date it runs as of as an input, and black-box tests start it through the same entry the nightly job uses. *(t27, time-in-tests#controlled-clock-as-collaborator; t28)*
- **Mechanisms:**
  - The processor stub returns the acceptance times and the processor ids each scenario names.
  - The stub records every charge and refund request it receives, with its idempotency key.
  - A scenario that needs a flag on or off writes the flag's row in billing's flag table before it acts. *(t135, session's pick)*
  - A scenario that says "billing stopped before storing its outcome" is set up by the stub accepting the charge and then billing's process being stopped before it stores the outcome.
- **Run count:** each black-box scenario passes in one run. All of their data is fixed.
- **What the finance analyst does with each output next:**
  - The month's total is compared with the books for that month at month-end close. *(Owner, t18)*
  - Each line is matched to the processor's records by the processor's charge id, so every line carries that id. *(Owner, t19)*
- **The pair at the revenue boundary** (testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy). The owner approved the happy path in t29. The owner chose the unhappy path in t22: the worst failures are an erased customer's identity being exposed and their revenue being lost, and one scenario covers both.

```gherkin
Scenario: finance rebuilds a month from its charges and refunds
  Given subscription S
  And charge "ch_1" of 120.00 on S, accepted by the card processor at 2041-03-14 10:00 Stockholm time
  And refund "re_1" of 20.00 against "ch_1", accepted at 2041-03-20 10:00 Stockholm time
  When the finance analyst asks billing for the revenue of 2041-03
  Then the response has a line for "ch_1" of 120.00 at 2041-03-14 10:00 Stockholm time
  And the response has a line for "re_1" of -20.00 at 2041-03-20 10:00 Stockholm time
  And the response's total is 100.00

Scenario: an erased customer's charge stays in its month without who they were
  Given customer C "Ada Berg" with email "ada@example.com" and card reference "card_4242"
  And subscription S of C
  And charge "ch_1" of 120.00 on S, accepted at 2041-03-14 10:00 Stockholm time
  And support erased C, and the erasure answered with customer key K
  When the finance analyst asks billing for the revenue of 2041-03
  Then the response has a line for "ch_1" of 120.00 at 2041-03-14 10:00 Stockholm time
  And that line's customer is K
  And "Ada Berg" appears nowhere in the response
  And "ada@example.com" appears nowhere in the response
  And "card_4242" appears nowhere in the response
```

### Architecture

**Capabilities and names**

| Decision | Who decided |
|---|---|
| `subscription` keeps every change to a subscription and its current state | t32, domain-first-packaging#identify-domains; name t37, the prompt's "subscription" |
| `plan` holds each plan's stable id and its names over time | t33, domain-first-packaging#identify-domains; name t38, "Plans are being renamed" |
| `payment` takes charges and refunds through the card processor | t34, domain-first-packaging#identify-domains; name t96, session's pick, owner deferred (domain-first-packaging#name-for-domain): it covers both directions of money |
| `revenue` builds a month's revenue from the kept changes | t35, domain-first-packaging#identify-domains; name t39, the prompt's "revenue" |
| `erasure` erases a customer | t36, domain-first-packaging#identify-domains; name t97, session's pick, owner deferred (domain-first-packaging#name-for-domain): the legal term for the job |
| Main exports are `subscription.Change`, `revenue.Line` and `plan.Id` | t40–t42, domain-first-packaging#exports-extend-package-name |
| Each capability is a top-level package under billing's source root | t43, structure-is-intent#tree-shows-boundaries |
| `revenue` reads stored changes through a small event-contract package and never imports another capability | t44, domain-first-packaging#no-sibling-domain-imports |
| New declarations are `internal` unless something outside their package uses them | t45, intentionally-public#default-unexported |

**Logic kept apart from outside calls**

| Decision | Who decided |
|---|---|
| These are pure functions: deciding the changes a request produces; applying a change to state; building a month's revenue lines; picking the subscriptions due on a run; working out a change's old and new values | t46–t49, t125, compute-or-coordinate#logic-apart-from-collaborators |
| Handlers, projectors, the charge run and the processor client are coordinators that receive their collaborators already built | t50, testing__unit#collaborators-received-set-up |

**Data ownership and compatibility**

| Decision | Who decided |
|---|---|
| Every change to a subscription is a stored event and is never edited | t51, design-for-replay#state-as-only-record |
| Only billing's projector writes the subscriptions table | t52, design-for-replay#state-only-from-projectors |
| Billing is the single owner of subscription data | t53, from t52 |
| Invoicing's and the dashboard's direct reads and writes of the table are removed and replaced by billing's HTTP API | t54, boundary-communication#remove-back-doors |
| Invoicing and the dashboard first move their writes to new billing endpoints. `subscription_changes_as_events` turns on only after both have moved | t82, session's pick, owner deferred: both teams can move within weeks, so no trigger machinery is needed |
| The table keeps its columns, kept up to date by the projector, until both readers have moved | t55, grow-dont-break#add-new-alongside-old |
| The existing `plan` column keeps the old name ("Basic"). `plan_id` and `plan_name` (the current name) are new columns beside it | t56, t101, grow-dont-break#add-new-alongside-old; the column holds the name, owner t84 |
| Plan ids are seeded from the distinct plan names in the table | t145, from t31 |
| Subscription events carry a random customer key. Only the customers table links that key to a name, email and card reference | t102, from owner t85 |
| Two changes to one subscription at the same time: the store refuses the second change stored at the same version | t140, session's pick: one writer wins per subscription |

**Order of work when a run stops part way**

| Decision | Who decided |
|---|---|
| Billing stores no events until the import has run | t100, from owner t17 |
| A change request is answered only after its event is stored | t57, design-for-replay#act-only-after-stored |
| The charge run stores "charge due", then calls the processor, then stores "charge accepted", "charge declined" or "charge failed" before the next charge date moves | t58, t59, design-for-replay#act-only-after-stored |
| A charge is due at most once per subscription and charge date. The store refuses a second one | t60, owner t20 ("A charge must never go out twice") |
| The processor's idempotency key is the "charge due" or "refund requested" event's id plus the reaction's name | t111, design-for-replay#outside-effect-once-per-event; the processor accepts keys, owner t89 |
| A timeout or a 5xx from the processor is transient. It is retried up to 3 times in the same run, with the same key | t109, owner t91 |
| A decline is permanent: "charge declined" is stored, the subscription goes `past_due`, and the charge is not retried | t110, owner t91 |
| After the last retry, "charge failed" is stored and alerted on, and the next night's run tries again with the same key | owner t117 |
| Any other processor error, such as a 400, stores "charge failed", raises the alert, and is never retried | owner t147 ("a charge must never go out twice") |
| "Charge failed" records its reason, either `processor unavailable` or `processor refused the request`. Only `processor unavailable` is tried again the next night | t148, from t117 and t147 |
| A refund follows the same order: "refund requested", then the processor call, then "refund accepted" or "refund declined" | t61, design-for-replay#act-only-after-stored |
| Erasure stores the cancellation first. It then deletes the customer's row from the customers table and stores a tombstone naming the fields it removed | t62, design-for-replay#events-unedited-tombstone-removal; t103, owner t86 |
| After erasure, a revenue line shows the customer key as its anonymous id and keeps its amount, date and charge id | t104, owner t22, t87 |
| After erasure, the table's customer column shows the anonymous key and the subscription stays visible as cancelled | owner t119 |

**Clock and zone**

| Decision | Who decided |
|---|---|
| Revenue months are Stockholm calendar months, with the zone passed into the computation, because finance closes each month in Stockholm time | t63, owner t15, utc-computation#utc-unless-one-zone-matters |
| Every instant is converted to UTC where it enters billing. Output that programs read is UTC with the offset written out | t64, utc-computation#convert-to-utc-on-entry |
| The processor's acceptance time is kept as a UTC instant only, with no offset | t92, session's pick, owner deferred: finance reads months in Stockholm time, never on the processor's clock |
| A next charge date is "in the past" when it falls before the date the next nightly run runs as of | t141, from owner t116 |

**Shipping, flags and stopping**

| Decision | Who decided |
|---|---|
| Each story ships and rolls back on its own. No story mixes structural and behavioural change | t65, t66, many-more-much-smaller-steps#shared-rollback-fate, #mixed-structural-behavioral |
| The revenue, history, rename and erasure endpoints ship without flags | t67, t68, t127, flag-your-changes#decide-what-needs-flag |
| `subscription_changes_as_events`: when true, changes are stored as events and the projector writes the table | t69, flag-your-changes#decide-what-needs-flag |
| `charges_as_events`: when true, the charge run goes through stored events | t70, flag-your-changes#decide-what-needs-flag |
| Flags widen from test subscriptions, to a share of subscriptions, to all of them | t71, flag-your-changes#activate-progressively |
| Each flag is removed in its own change once fully on, with its removal date beside it in code | t72, flag-your-changes#remove-rollout-flags |
| Flags live in a billing Postgres table and are read once per request or per charge run | t94, session's pick, owner deferred: no new infrastructure, and a run never switches part way |
| With `subscription_changes_as_events` off, billing writes the table in place and stores the change event in the same transaction | t105, owner t93 |
| With `charges_as_events` off, the charge run works as it does today and stores each outcome event in the same transaction as its row update | t106, owner t93 |

**Exception, recorded under practicality-beats-purity#undocumented-deviation (t107).** While a flag is off, the table is written by the code that stores the event, which design-for-replay#state-only-from-projectors forbids.
- What following the rule would cost: stopping would lose history and charges.
- What breaking it gains: stopping keeps both.
- Owner's reason, in their words (t93): "Stopping must not cost us history or charges."
- The exception ends when each flag is removed (t72).

**Signals before going live** (dont-fly-blind#no-failure-signals):
- The projector's lag, meaning the newest stored event compared with its checkpoint, is measured and alerted on (t73).
- Any due charge without a stored outcome raises an alert (t74).
- A daily check compares the table with the state rebuilt from events and alerts on any difference (t75).
- A daily check alerts on any subscription with two accepted charges for one charge date (t76).

**The import** (t80, t81, t95, t108):
- The import is a Kotlin command in billing's repository. *(Session's pick: it reuses billing's event types.)*
- It stores no events at all if any row fails its checks. *(tenets/design-for-replay.md, Many records at once)*
  - This rule has no id there.
- It runs on the 1st of a month, before that night's charge run. *(Owner, t98)*
- Deviation, recorded under practicality-beats-purity#undocumented-deviation, agreed by the owner (t95):
  - What following the rules would cost: tests written for a command that runs once.
  - What skipping them gains: the import is written quickly.
  - How it is checked instead: a comparison of every old row with its imported state.

**Other**

| Decision | Who decided |
|---|---|
| The event store, projector and checkpoint are written for billing alone, with no general-purpose bus | t78, earned-abstraction#keep-duplication-under-three |
| The design's reasoning is kept once, here | t77, say-it-once#feature-reasoning-in-design-doc |
| No slice 0: the event table lives in billing's existing Postgres, and the nightly job already runs | t79, thin-vertical-slice#needs-slice-zero |
| The feature is cut into parts, with charges first. Slice 1 is cut by layer behind its flags into 1a, 1b and 1c | t113, t114, thin-vertical-slice#one-slice-not-split |
| The dashboard sends the agent's user id in an `X-Dashboard-User` header on every write. Billing refuses a dashboard write without it | t133, session's pick, owner deferred: it lands in the new write endpoints the dashboard moves to anyway (t82), so it costs the dashboard team no extra change |
| This file is named `subscription-history-stories.md` | t134, session's pick, owner deferred: it names the feature, and stories and design sit together |

Size reason for t114: slice 1 uncut would be about 1,200 changed lines, against about 250 for code that handles money.

Slices:

| Slice | Story | Mark |
|---|---|---|
| 1a | Keep each change made through billing's API | horizontal |
| 1b | Charge each due subscription once, from stored charges | horizontal |
| 1c | Rebuild a month's revenue from its accepted charges | vertical; shows use |
| — | Bring the existing subscriptions into the kept history | vertical |
| — | Count a refund in the month the processor accepted it | vertical |
| — | Let invoicing and the dashboard change subscriptions through billing | vertical |
| — | Refuse direct writes to the subscriptions table | vertical |
| — | Keep the plan name a customer was charged on through a rename | vertical |
| — | Erase a customer while keeping their revenue for finance | vertical |

### Shared contracts (decided once; stories refer here)

- **Stored change kinds:** `subscription created`, `subscription imported`, `plan changed`, `status changed`, `next charge date changed`, `subscription cancelled`, `charge due`, `charge accepted`, `charge declined`, `charge failed`, `refund requested`, `refund accepted`, `refund declined`, `plan renamed`, `customer erased` (the tombstone).
- **Who made a change** (t124): `api`, `invoicing`, `dashboard` together with the user, `charge-run`, or `import`.
- **Status values** (owner, t115): `active`, `past_due`, `cancelled`.
- **Revenue response** (t136, session's pick: carries what t18 and t19 need):
  - `lines`: each line has
    - `kind`: `charge` or `refund`
    - `processorId`
    - `amount`: a decimal string; negative for a refund
    - `acceptedAt`: UTC, with a `Z`
    - `planId` and `planName`: the name at `acceptedAt`
    - `customer`: `{key, name, email, cardReference}`; after erasure only `key` remains
  - `total`
- **Change response** (t137, session's pick: carries what t122 needs): each change has
  - `at`: UTC, with a `Z`
  - `kind`
  - `by`
  - `user`: for `dashboard` only
  - `fields`: a list of `{field, from, to}`; plan values are the names in use at `at`, alongside their plan ids
- **Refusals** (t138, session's pick: one shape for all refusals):
  - A refused request returns 422 with `{"reason": "<text>"}`.
  - A caller without the needed role gets 403.
  - An unknown id gets 404.
  - A malformed request gets 400.
  - When several apply, the order is 400, then 403, then 404, then 422.
- **A month with no history** (t139, session's pick: tells finance why nothing is there): 404 with reason `"no history before <first month>"`.
- **New endpoints** (t142, session's pick):
  - `PUT /subscriptions/{id}/status`
  - `PUT /subscriptions/{id}/next-charge-date`
  - `POST /plans/{id}/renames` (admin role)
  - `POST /customers/{id}/erasure` (support role)
  - `GET /revenue/{yyyy-mm}` (finance role)
  - `GET /subscriptions/{id}/changes` (support role, t144)
- **Schema changes** (t143, session's pick: avoids clashes between parallel stories): one migration per story, using billing's existing migration tool, numbered in landing order.
- **Shared code path:** every story that changes a subscription goes through one write path: decide, store, then project. Those stories are serial (see Dependencies).

---

## Feature 2 (epic): Support sees what happened to a subscription

As a support agent, I need every change to a subscription shown in order, so that I can tell a customer what happened to it. *(Owner, t120)*

**What is true after it ships** (owner, t121): Today a support agent cannot see what happened to a subscription. After it ships, they can see every change to it, in order, with who made it and when.

**Out of scope:**
- The dashboard screen that shows the history. The dashboard team builds it. *(Owner, t123)*
- Everything in Feature 1's out-of-scope list.

### Verification

- **Entry point:** `GET /subscriptions/{id}/changes` on billing, support role. *(Owner, t123; t144)*
- **What is observed:** the list of changes in the response.
- **What runs and what is stubbed:** the same as Feature 1. Nothing is stubbed that this feature calls.
- **What the support agent does with each change next:** explains it to the customer. So each change shows what changed, the old and new values, when, and who made it. *(Owner, t122)*
- **Time:** black-box tests check the order of the changes and who made them. When each change happened is unit-tested with the times passed in. *(t129, time-in-tests#fixed-times-far-from-boundaries)*
- **Plan names:** the history shows the plan names that were in use when each change happened. *(Owner, t131)*
- **The pair:** the owner approved the happy path in t131 and chose the unhappy path in t132. A missing change is the worst failure, and the most likely way to lose one is a change made while the flag is off.

```gherkin
Scenario: support reads what happened to a subscription, in order
  Given subscription S created through billing's API on plan Basic
  And dashboard user "agent-7" changed S's plan from Basic to Pro
  When the support agent asks billing for S's changes
  Then the first change is "subscription created" by api
  And the second change is plan from Basic to Pro by dashboard user "agent-7"

Scenario: a change made while the flag is off still appears
  Given subscription_changes_as_events is off
  And subscription S created through billing's API on plan Basic
  And dashboard user "agent-7" changed S's plan from Basic to Pro
  When the support agent asks billing for S's changes
  Then the last change is plan from Basic to Pro by dashboard user "agent-7"
```

### Architecture

| Decision | Who decided |
|---|---|
| The history endpoint reads a history table kept by its own projector | t126, tenets/design-for-replay.md, Terms |
| Each change's old and new values are worked out by a pure function | t125, compute-or-coordinate#logic-apart-from-collaborators |
| No flag | t127, flag-your-changes#decide-what-needs-flag |
| One slice | t128, thin-vertical-slice#one-slice-not-split |

The citation of tenets/design-for-replay.md, Terms has no id there.

---

## Stories

### Keep each change made through billing's API

Slice 1a, horizontal, behind `subscription_changes_as_events`.

As a finance analyst, I need each change made through billing's API kept, so that later months can be rebuilt from it.

Out of scope: the charge run (next story), and writes by invoicing and the dashboard.

Acceptance:

```gherkin
Scenario Outline: a plan change is kept whether the flag is on or off
  Given history has started
  And subscription_changes_as_events is <flag>
  And subscription S on plan Basic
  When a client changes S's plan to Pro through billing's API
  Then S's last stored change is "plan changed" from Basic to Pro by api
  And the subscriptions table shows S on plan Pro

  Examples:
    | flag |
    | on   |
    | off  |

Scenario: a refused change is not kept
  Given history has started
  And subscription S on plan Basic
  When a client changes S's plan to Gold through billing's API
  Then the response is 422 with reason "unknown plan Gold"
  And S's last stored change is "subscription created"

Scenario: nothing is kept before the import has run
  Given history has not started
  And subscription S on plan Basic
  When a client changes S's plan to Pro through billing's API
  Then the subscriptions table shows S on plan Pro
  And no change is stored for S
```

- Billing exposes the projector's lag, and an alert fires when it passes its threshold.
- A daily check compares the table with the state rebuilt from events, and alerts on any difference.

Black-box: the outline's `on` row.

Constraints:
- Only the projector writes the table while the flag is on. While it is off, the change event and the in-place write share one transaction.
- The store refuses a second change stored at the same subscription version.
- Subscription events carry the customer's random key and never their name, email or card reference.
- The new `plan_id` and `plan_name` columns sit beside the old `plan` column.
- Plan ids are seeded from the distinct plan names in the table.

### Charge each due subscription once, from stored charges

Slice 1b, horizontal, behind `charges_as_events`.

As a finance analyst, I need every charge and its outcome kept, so that a month's revenue counts each accepted charge exactly once.

Out of scope: refunds; webhooks and chargebacks (there are none, t90).

Acceptance:

```gherkin
Background:
  Given active subscription S on plan Pro at 120.00 with next charge date 2041-03-14

Scenario: an accepted charge is kept
  Given charges_as_events is on
  And the card processor accepts S's charge as "ch_1" at 2041-03-14 10:00 Stockholm time
  When the charge run runs as of 2041-03-14
  Then S's last stored change is "charge accepted" "ch_1" of 120.00 at 2041-03-14 10:00 Stockholm time
  And S's next charge date has moved on one billing period, as the charge run moves it today

Scenario: a second run on the same date charges once
  Given charges_as_events is on
  And the charge run has run as of 2041-03-14
  When the charge run runs as of 2041-03-14
  Then the card processor has received one charge for S

Scenario: a stop between charging and recording does not charge twice
  Given charges_as_events is on
  And the card processor accepted S's charge as "ch_1"
  And billing stopped before storing its outcome
  When the charge run runs as of 2041-03-14
  Then the card processor receives S's charge again with the first charge's key
  And S has one stored "charge accepted" "ch_1"

Scenario Outline: a processor that does not answer is retried up to 3 times
  Given charges_as_events is on
  And the card processor times out on S's first <failures> attempts
  When the charge run runs as of 2041-03-14
  Then S's last stored change is "<outcome>"
  And the card processor has received <attempts> charges for S, all with one key

  Examples:
    | failures | outcome         | attempts |
    | 1        | charge accepted | 2        |
    | 3        | charge accepted | 4        |
    | 4        | charge failed   | 4        |

Scenario: a charge the processor could not answer is tried again the next night with the same key
  Given charges_as_events is on
  And S's charge for 2041-03-14 is stored as "charge failed" with reason "processor unavailable"
  When the charge run runs as of 2041-03-15
  Then the card processor receives S's charge with the failed charge's key

Scenario: a charge the processor refused as a request is not retried
  Given charges_as_events is on
  And the card processor answers S's charge with a 400
  When the charge run runs as of 2041-03-14
  Then S's last stored change is "charge failed" with reason "processor refused the request"
  And the card processor has received one charge for S

Scenario: a refused request is not tried again the next night
  Given charges_as_events is on
  And S's charge for 2041-03-14 is stored as "charge failed" with reason "processor refused the request"
  When the charge run runs as of 2041-03-15
  Then the card processor receives no charge for S

Scenario: a declined charge puts the subscription past due
  Given charges_as_events is on
  And the card processor declines S's charge
  When the charge run runs as of 2041-03-14
  Then S's last stored change is "charge declined"
  And S's status is past_due

Scenario: a declined charge is not retried
  Given charges_as_events is on
  And S's charge for 2041-03-14 is stored as "charge declined"
  When the charge run runs as of 2041-03-15
  Then the card processor receives no charge for S

Scenario: with the flag off the outcome is still kept
  Given charges_as_events is off
  And the card processor accepts S's charge as "ch_1" at 2041-03-14 10:00 Stockholm time
  When the charge run runs as of 2041-03-14
  Then S's last stored change is "charge accepted" "ch_1"
  And the subscriptions table shows S's next charge date moved on
```

- A due charge with no stored outcome at the end of a run raises an alert.
- A daily check raises an alert on any subscription with two accepted charges for one charge date.

Black-box: "a second run on the same date charges once".

Constraints:
- "Charge due" is unique per subscription and charge date, enforced by the store.
- "Charge due" is stored before the processor is called, and the outcome is stored before the next charge date moves.
- The processor key is the "charge due" event's id plus the reaction's name.
- A timeout or 5xx is transient. A decline, or any other processor error, is permanent and is never retried (t147).
- With the flag off, the outcome event and the row update share one transaction.

Depends on: Keep each change made through billing's API.

### Rebuild a month's revenue from its accepted charges

Slice 1c, vertical. This completes slice 1 and shows use.

As a finance analyst, I need a month's accepted charges listed with their total, so that I can compare it with the books at month-end close.

Out of scope: refunds (their own story).

Acceptance:

```gherkin
Scenario: a month lists its accepted charges and their total
  Given customer C "Ada Berg" with email "ada@example.com" and card reference "card_4242"
  And subscription S of C on plan Pro
  And charge "ch_1" of 120.00 on S, accepted at 2041-03-14 10:00 Stockholm time
  When the finance analyst asks billing for the revenue of 2041-03
  Then the response has a line for "ch_1" of 120.00 at 2041-03-14 10:00 Stockholm time
  And that line's plan is Pro with Pro's plan id
  And that line's customer is "Ada Berg", "ada@example.com", "card_4242"
  And the response's total is 120.00

Scenario Outline: a charge counts in the Stockholm month it was accepted in
  Given charge "ch_1" accepted at <instant>
  When the finance analyst asks billing for the revenue of <month>
  Then the response has a line for "ch_1"

  Examples:
    | instant              | month   |
    | 2041-01-31T22:59:00Z | 2041-01 |
    | 2041-01-31T23:00:00Z | 2041-02 |
    | 2041-03-31T21:59:00Z | 2041-03 |
    | 2041-03-31T22:00:00Z | 2041-04 |

Scenario: a declined charge is not revenue
  Given subscription S
  And S's charge on 2041-03-14 is stored as "charge declined"
  When the finance analyst asks billing for the revenue of 2041-03
  Then the response's total is 0.00
  And the response has no lines

Scenario: a month before history started has no history
  Given history started in 2041-02
  When the finance analyst asks billing for the revenue of 2041-01
  Then the response is 404 with reason "no history before 2041-02"
```

- A caller without the finance role gets 403.
- A month that is not `yyyy-mm` gets 400.

Black-box: none. The epic's pair covers this endpoint.

Depends on: Charge each due subscription once, from stored charges.

### Bring the existing subscriptions into the kept history

Vertical.

As a finance analyst, I need the 400,000 existing subscriptions in the kept history, so that months from the import onward can be rebuilt for every customer.

Out of scope: months before the import (t17); past charges from the processor (t17).

Acceptance:
- Every subscription row has one "subscription imported" change by import. It holds the row's plan (as `plan_id` and the name), price, status, next charge date and customer key.
- Every existing customer has a random customer key in the customers table.
- The comparison of every old row with its imported state reports zero differences.
- When any row fails its checks, the import stores no changes and lists each failing row with its reason.
- A second run of the import stores nothing and reports that history has already started.

Black-box: none.

Constraints:
- It runs on the 1st of a month, before that night's charge run (t98).
- It skips its own tests, as a deviation recorded in the epic (t108). The comparison is its check.
- All its events are stored in one write.

Depends on: Rebuild a month's revenue from its accepted charges.

### Count a refund in the month the processor accepted it

Vertical.

As a finance analyst, I need each refund kept as its own negative line, so that a month's total matches what was really kept.

Acceptance:

```gherkin
Background:
  Given subscription S
  And charge "ch_1" of 120.00 on S, accepted at 2041-03-14 10:00 Stockholm time

Scenario: a refund in a later month counts in that month
  Given refund "re_1" of 20.00 against "ch_1", accepted at 2041-04-02 10:00 Stockholm time
  When the finance analyst asks billing for the revenue of 2041-04
  Then the response has a line for "re_1" of -20.00 at 2041-04-02 10:00 Stockholm time
  And the response's total is -20.00

Scenario: a refund in a later month leaves the charge's month whole
  Given refund "re_1" of 20.00 against "ch_1", accepted at 2041-04-02 10:00 Stockholm time
  When the finance analyst asks billing for the revenue of 2041-03
  Then the response's total is 120.00

Scenario: a declined refund is not revenue
  Given support asked billing to refund 20.00 of "ch_1"
  And the card processor declined that refund
  When the finance analyst asks billing for the revenue of 2041-03
  Then the response's total is 120.00
```

Black-box: none. The epic's happy path covers it.

Constraints:
- "Refund requested" is stored before the processor is called.
- The refund key is that event's id plus the reaction's name.
- A timeout or 5xx is retried up to 3 times with the same key. Any other processor error is stored as "refund declined" and is not retried (t147).

Depends on: Rebuild a month's revenue from its accepted charges.

### Let invoicing and the dashboard change subscriptions through billing

Vertical.

As a finance analyst, I need invoicing's and the dashboard's changes kept like any other, so that no change escapes the history.

Out of scope: the other teams' code changes (owner, t4, t82).

Acceptance:

```gherkin
Background:
  Given history has started
  And active subscription S on plan Basic

Scenario: invoicing's status change is kept as invoicing's
  When invoicing sets S's status to past_due
  Then S's last stored change is "status changed" from active to past_due by invoicing

Scenario: a dashboard plan change is kept with its user
  When dashboard user "agent-7" changes S's plan to Pro
  Then S's last stored change is "plan changed" from Basic to Pro by dashboard user "agent-7"

Scenario: a next charge date on the next run's date is accepted
  Given the next charge run runs as of 2041-03-14
  When dashboard user "agent-7" sets S's next charge date to 2041-03-14
  Then S's last stored change is "next charge date changed" by dashboard user "agent-7"

Scenario Outline: a change the caller may not make is refused
  Given the next charge run runs as of 2041-03-14
  When <caller> sets S's <field> to <value>
  Then the response is 422 with reason "<reason>"
  And S's last stored change is "subscription created"

  Examples:
    | caller                   | field            | value      | reason                          |
    | invoicing                | status           | cancelled  | invoicing may not cancel        |
    | the dashboard, no user   | plan             | Pro        | dashboard user required         |
    | dashboard user "agent-7" | next charge date | 2041-03-13 | next charge date is in the past |
```

- Invoicing's provider contract and the dashboard's provider contract run in billing's suite and pass.

Black-box: "invoicing's status change is kept as invoicing's".

Constraints:
- These changes go through the same write path and flags as "Keep each change made through billing's API".
- The dashboard user comes from the `X-Dashboard-User` header (t133).

Notes:
- Give the dashboard team a few weeks' notice of the header (owner, t133).

Depends on: Keep each change made through billing's API.

### Refuse direct writes to the subscriptions table

Vertical. Lands after both teams have moved their writes.

As a finance analyst, I need no change to reach the table without being kept, so that the history is complete.

Out of scope: their reads. Readers keep reading the table until they move (t55).

Acceptance:
- An `UPDATE` on the subscriptions table as invoicing's database role is refused by Postgres.
- An `UPDATE` on the subscriptions table as the dashboard's database role is refused by Postgres.
- A `SELECT` on the subscriptions table as either role still returns rows.

Black-box: the refused `UPDATE` as invoicing's role.

Notes:
- `subscription_changes_as_events` may be widened beyond test subscriptions once this story is live (t82).

Depends on: Let invoicing and the dashboard change subscriptions through billing.

### Keep the plan name a customer was charged on through a rename

Vertical.

As a finance analyst, I need each line to show the plan's name at the time of the charge, so that a past month reads as it did then.

Out of scope: when the rename happens (t2).

Acceptance:

```gherkin
Background:
  Given subscription S on plan Pro
  And charge "ch_1" on S, accepted at 2041-03-14 10:00 Stockholm time
  And an admin renamed Pro to Team, effective 2041-04-01 00:00 Stockholm time

Scenario: a charge before the rename keeps the old name
  When the finance analyst asks billing for the revenue of 2041-03
  Then the line for "ch_1" has plan Pro with Pro's plan id

Scenario: a charge after the rename shows the new name
  Given charge "ch_2" on S, accepted at 2041-04-14 10:00 Stockholm time
  When the finance analyst asks billing for the revenue of 2041-04
  Then the line for "ch_2" has plan Team with Pro's plan id

Scenario: the old plan column keeps the name its readers know
  When invoicing reads S from the subscriptions table
  Then S's plan column is Pro
  And S's plan_name column is Team
```

- A caller without the admin role who renames a plan gets 403.

Black-box: "a charge before the rename keeps the old name".

Depends on: Let invoicing and the dashboard change subscriptions through billing. It shares the write path.

### Erase a customer while keeping their revenue for finance

Vertical.

As a finance analyst, I need an erased customer's charges kept without who they were, so that their months still add up.

Out of scope: personal data held outside billing.

Acceptance: the epic's unhappy scenario, and:

```gherkin
Scenario: an active subscription is cancelled before its customer is erased
  Given customer C
  And active subscription S of C
  When support erases C
  Then S's last stored change before the tombstone is "subscription cancelled"
  And the subscriptions table shows S as cancelled with the customer key in its customer column

Scenario: erasure leaves a tombstone of what was removed
  Given customer C "Ada Berg"
  When support erases C
  Then a "customer erased" change names the fields name, email and card reference
  And "Ada Berg" appears in no stored change
```

- A caller without the support role gets 403.
- An unknown customer gets 404.

Black-box: none. The epic's unhappy scenario covers it.

Constraints:
- Erasure deletes the customer's row from the customers table, and edits no stored event.

Depends on: Keep the plan name a customer was charged on through a rename. It shares the write path.

### Show support every change to a subscription, in order

Feature 2, slice 1, the walking skeleton.

As a support agent, I need every change to a subscription shown in order, so that I can tell a customer what happened to it.

Acceptance: the Feature 2 pair, and:

```gherkin
Scenario: older changes keep the plan names in use at the time
  Given subscription S created through billing's API on plan Basic
  And dashboard user "agent-7" changed S's plan from Basic to Pro
  And an admin renamed Basic to Starter
  And an admin renamed Pro to Team
  When the support agent asks billing for S's changes
  Then the second change is plan from Basic to Pro by dashboard user "agent-7"
```

- A change stored by the charge run shows as by `charge-run`.
- A change stored by the import shows as by `import`, and is S's first change.
- Each change carries the time it was stored, in UTC.
- An unknown subscription id gets 404.
- A caller without the support role gets 403.

Black-box: none beyond the Feature 2 pair.

Depends on: Keep the plan name a customer was charged on through a rename.

---

## Dependencies

1. Keep each change made through billing's API.
2. Charge each due subscription once, from stored charges.
3. Rebuild a month's revenue from its accepted charges.
4. After that, two lanes can run in parallel:
   - Lane A, the write path, serial:
     1. Let invoicing and the dashboard change subscriptions through billing.
     2. Keep the plan name a customer was charged on through a rename.
     3. Erase a customer while keeping their revenue for finance.
   - Refuse direct writes to the subscriptions table: after lane A's first story, once both teams have moved. It changes only database grants, so it does not wait on the rest of lane A.
   - Lane B, after "Rebuild a month's revenue": Bring the existing subscriptions into the kept history, then Count a refund in the month the processor accepted it.
5. Show support every change to a subscription, in order: after the rename story. It can run alongside the erasure story.

The import runs in production on the 1st, before that night's charge run, and before either flag widens beyond test subscriptions. The two lanes share only the migration numbering decided above.
