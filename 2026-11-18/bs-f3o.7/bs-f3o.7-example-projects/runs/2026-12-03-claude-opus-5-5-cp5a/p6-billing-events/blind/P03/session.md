# Session P03

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before anything else I tried to read the codebase. The working directory has no Kotlin service in it that I can see, so I need to ask where the code is. I also need your answers on the goal before I go further.

Your eight wants give two separate reasons for keeping history: support can see what happened, and finance can rebuild past revenue. The method keeps one of these as the feature's goal. The other becomes a second feature built on the same history. Wants 3 to 8 (migration, other services still working, plan rename, erasure, correct charges, being able to stop) are checks and constraints on whichever goal we keep. They don't get lost, but they aren't the goal.

**t1.** Which sentence is the goal?
- (a) *As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.*
- (b) *As a finance analyst, I need every change to a subscription kept, so that I can rebuild the revenue for any past month.*

I'd pick (a), because your want 1 states it directly. Finance's rebuild would then be the second feature, built on the same history. Which do you choose, or would you reword either one?

**t2.** In one sentence, what is true after this ships that is not true today?

**t3.** Where is the code? The working directory I was started in doesn't contain the billing service, invoicing or the support dashboard. Please give me the path or paths to read, so I can check the subscriptions table, the charge job and how the other two services write to the table before I ask you anything the code can answer.

**t4.** These are the out-of-scope lines I'd propose. Which do you keep, strike or reword?
- No change to how prices are calculated or to what each plan costs.
- No new reporting screens for finance. The rebuilt revenue is data, not a UI.
- No change to which plans exist or what they include. Only their names change, and that renaming happens outside this work.
- No change to the card processor's side of the integration.

## Turn 1 (owner)

t1: (a), as worded. Finance's monthly rebuild is the second feature on the same history, with months closed in Stockholm time.

t2: Every change to a subscription is kept, with when it happened and what it changed. Support can tell a customer exactly what happened to their subscription, where today only the current row exists.

t3: There's no code for you to read in this session. Work from the description in the first prompt and from my answers, and write down what you'd check in the code as open items in the file.

t4: Keep the first, second and fourth as written. Reword the third: "No change to which plans exist, what they include or what they cost. The rename itself is Basic to Starter and Pro to Team, prices unchanged. This work must keep the name a customer was on at the time in the history."

## Turn 2 (session)

The goal is settled, and this work builds code, so the architecture phase will run after this one. This message covers verification: how we'll know it works. As you asked under t3, anything I'd normally check in the code goes into the file as an open item.

**The goal as recorded (t1, t2):** *As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.* Finance's monthly rebuild, with months closed in Stockholm time, is the second feature built on the same history.

**Calls** (each stands on its source; reply "t<n>: …" to rework one):

t5 (call): The tests that drive the entry point are written in Kotlin, because the prompt says "It is written in Kotlin with Spring and Postgres".
t6 (call): Unit tests are written in Kotlin, because the prompt says "It is written in Kotlin with Spring and Postgres"; not shell or SQL: the rename and erasure logic needs unit tests.
t7 (call): The unit tests run under JUnit 5, because the session's pick: the standard harness for Spring and Kotlin.
t8 (call): In black-box tests, Postgres and the billing service's own workers run for real, because testing__black-box-integration#real-inside-stub-outside.
t9 (call): The card processor is stubbed in black-box tests, because testing__black-box-integration#real-inside-stub-outside.
t10 (call): The card processor gets consumer-side contract tests covering only the charge calls billing makes, because testing__contract#identify-what-you-use.
t11 (call): The compliance suite is skipped, because guidance/index.md, compliance-test-suites (only one implementation, with no stateful fake planned).
t12 (call): Tests that check whether a subscription is due for a charge use next charge dates set years in the past or years in the future, with no controlled clock, because time-in-tests#how-tests-get-times (case 2).
t13 (call): The time on a history entry is read once per change and passed in, because time-in-tests#clock-in-coordination-only.

**Questions:**

**t14.** Where does support read the history? This is the entry point the happy path drives.
- (a) A new endpoint on the billing service, `GET /subscriptions/{id}/history`, which the support dashboard calls.
- (b) A history table that the dashboard queries directly, the way it queries the subscriptions table today.

I'd pick (a). boundary-communication#remove-back-doors argues against adding another table that other services read directly. Which do you choose?

**t15.** Are invoicing and the support dashboard owned and deployed by your team, through the same pipeline as billing? Or do they belong to other teams and deploy separately? Your answer decides whether they get provider-side contract tests (testing__contract#collect-consumer-contracts). It also feeds the architecture questions about changing them.

**t16.** Which failure is the one unhappy path for the feature? Both of these are in the top tier of the ranking:
- (i) **Data lost:** invoicing or the dashboard updates the table directly, and the change never reaches the history. Support then tells the customer a wrong story, and the change can't be recovered later.
- (ii) **Data exposed:** after a customer is erased, their personal data can still be read in the history.

I'd pick (i), because it breaks the goal itself. Erasure would then get its own story with its own scenarios. Which do you choose?

**t17.** What does the support agent do next with each history entry? I'd guess they read it to the customer, and nothing they do starts from the entry itself (for example, no refund or reversal is launched from an entry). Is that right, or do they act on it?

**t18.** Does each entry say who made the change?
- (a) Which service made it: billing, invoicing or the support dashboard.
- (b) That, plus the person, such as the support agent's id.
- (c) Neither.

I'd pick (a). It also works for direct updates to the table. Which do you choose?

**t19.** Do you approve this happy path? It assumes (a) under t14 and (a) under t18.

```gherkin
Scenario: support sees a plan change in a subscription's history
  Given subscription S on plan "Basic" at 9.00, active, next charge date 2031-01-15
  When S is changed to plan "Pro" at 19.00 through the billing service
  Then GET /subscriptions/S/history has an entry changing plan from "Basic" to "Pro"
  And that entry changes price from 9.00 to 19.00
  And that entry names billing as who made the change
  And that entry's time falls between when the change was sent and when it was answered
```

If you pick (i) under t16, the unhappy path will be the same setup with invoicing updating S's status directly in the table. The history must then show that status change, with invoicing as who made it.

## Turn 2 (owner)

t14: (a), the dashboard calls `GET /subscriptions/{id}/history` on the billing service. That team can change its code if given a few weeks.
t15: No. Invoicing and the support dashboard belong to two other teams in the company and deploy separately. They will change their code if given a few weeks.
t16: (i), data lost. Erasure gets its own story. It must remove the customer's name, email and card reference, and keep amounts and dates under an anonymous id for the books.
t17: Right. The agent reads the entry to the customer and doesn't launch anything from it.
t18: (a), which service made the change.
t19: Approved. The plan names are fine as historical values. Basic becomes Starter and Pro becomes Team, with prices unchanged, so the history must still show "Basic" and "Pro" for changes made before the rename.

## Turn 3 (session)

Verification is settled. Before drafting any stories, this message gives the architecture decisions that the prompt, your answers or a rule already settle (as calls you can rework by number), then the questions only you can answer.

**Verification as recorded:**
- **Happy path (approved, t19):** a plan change made through billing shows in `GET /subscriptions/{id}/history`.
- **Unhappy path (t16):** invoicing updates a subscription directly in the table, and that change must still show in the history with invoicing as the service that made it.
- **Contract tests:**
  - Invoicing and the dashboard deploy separately (t15), so they get provider-side contract tests (testing__contract#collect-consumer-contracts).
  - The card processor gets consumer-side tests (t10).
- **What support does with each history entry:** reads it to the customer and launches nothing from it (t17).

**Calls**

Capabilities and names:
- t20 (call): The capability that keeps each customer's subscription is named `subscription`, because the prompt says "each customer's subscription is one row".
- t21 (call): The capability that takes payment for a subscription is named `charge`, because the prompt says "Charges go to a card processor".
- t22 (call): Erasing a customer is a capability of its own, because domain-first-packaging#identify-domains.
- t23 (call): Sibling capabilities never import each other; a coordinating layer calls `subscription` for `charge` and for erasure, because domain-first-packaging#no-sibling-domain-imports.
- t24 (call): The card processor's types stay inside one wrapping package, because domain-first-packaging#wrap-external-at-boundary.
- t25 (call): The stored change is exported as `subscription.Change`, because domain-first-packaging#exports-extend-package-name; not `SubscriptionChanged`: repeats the package.
- t26 (call): Only the requests, `subscription.Change` and the history read are exported, because intentionally-public#default-unexported.

Where the logic sits:
- t27 (call): Deciding what changes a request makes, applying a change to the row, and turning a change into a history entry are pure Kotlin functions, because compute-or-coordinate#logic-apart-from-collaborators.
- t28 (call): The database trigger only stores the old row, the new row and the name of the service that wrote it, and Kotlin works out what changed, because compute-or-coordinate#logic-apart-from-collaborators; not diffing in SQL: unreachable by unit tests.
- t29 (call): Coordinators receive the store, the clock and the processor client already set up, because testing__unit#collaborators-received-set-up.

Who owns the data:
- t30 (call): Invoicing's and the dashboard's reads and writes of the table move to billing's API, because boundary-communication#remove-back-doors.
- t31 (call): The table keeps working for both services until they have moved, because grow-dont-break#add-new-alongside-old.
- t32 (call): Direct access to the table is marked deprecated, with billing's API documented as the replacement, because grow-dont-break#deprecate-external-contracts.

Ordering and replay:
- t33 (call): Billing stores a change before anything acts on it, because design-for-replay#act-only-after-stored.
- t34 (call): After a change is stored, the projector updates the subscriptions row, because design-for-replay#state-only-from-projectors.
- t35 (call): Billing answers the API caller only after the projector has applied the caller's change, because design-for-replay#act-only-after-stored.
- t36 (call): A charge is sent only after a stored "charge requested" change, because design-for-replay#act-only-after-stored.
- t37 (call): The charge's outcome is stored as a change before the next charge date moves, because design-for-replay#act-only-after-stored.
- t38 (call): The charge reaction checks its own stored record before calling the processor and skips any charge it has recorded as done, because design-for-replay#outside-effect-once-per-event.
- t39 (call): When two changes to one subscription race, the store refuses the second and that request fails, because design-for-replay.md, Rationale, "Terms" (Unique values).
- t40 (call): Erasure is a tombstone change naming what it removes and why, because design-for-replay#events-unedited-tombstone-removal.
- t41 (call): Each change stores the plan's name as it read at the time, because t4.
- t42 (call): No shared event library or bus; this feature writes its own change table, projector and reactions, because earned-abstraction#keep-duplication-under-three.

Time:
- t43 (call): Times are computed and stored in UTC, because utc-computation#utc-unless-one-zone-matters.
- t44 (call): The next charge date stays a calendar date, not an instant, because utc-computation.md, MISAPPLICATIONS (no id).

Rollout, flags and stopping:
- t45 (call): Each slice ships and rolls back in its own deploy, because many-more-much-smaller-steps#shared-rollback-fate.
- t46 (call): Structural moves are separate stories that land before the behaviour needing them, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t47 (call): The history endpoint ships with no flag, because flag-your-changes#decide-what-needs-flag.
- t48 (call): Billing storing its own changes first sits behind a code-level flag, because flag-your-changes#decide-what-needs-flag.
- t49 (call): That flag is the rollout flag `subscription_changes_event_first`, because flag-your-changes#name-and-classify-flag.
- t50 (call): Recording a charge before sending it sits behind its own flag, because flag-your-changes#decide-what-needs-flag.
- t51 (call): That flag is the rollout flag `charges_recorded_before_sending`, because flag-your-changes#name-and-classify-flag.
- t52 (call): Each flag goes from staging, to a share of production subscriptions, to all of them, because flag-your-changes#activate-progressively.
- t53 (call): Each flag and its off path are removed in a change of their own once the flag is fully on, because flag-your-changes#remove-rollout-flags.
- t54 (call): Turning `subscription_changes_event_first` off returns billing to updating the row in place, because the prompt says "I can stop the change if something goes wrong".
- t55 (call): Changes go on being recorded while the flag is off, because t2.

Signals and records:
- t56 (call): An alert fires on the age of the oldest change the projector has not applied, because dont-fly-blind#no-failure-signals.
- t57 (call): A nightly count of rows that differ from a replay of their changes alerts above zero, because dont-fly-blind#no-failure-signals.
- t58 (call): An alert fires on any subscription with two successful charges for one charge date, because dont-fly-blind#no-failure-signals.
- t59 (call): A dashboard shows direct writes per service per day, because dont-fly-blind#no-failure-signals.
- t60 (call): No signal counts changes stored, because dont-fly-blind#vanity-metrics.
- t61 (call): The reasoning behind this feature is kept once, in this design file, because say-it-once#feature-reasoning-in-design-doc.

First-slice decisions:
- t62 (call): There is no slice 0, because the prompt says "Kotlin with Spring and Postgres, and it runs on Kubernetes" (a new table needs no slice 0).
- t63 (call): The feature is cut into one vertical slice per source of change, the most wanted first, because thin-vertical-slice#one-slice-not-split (case 1).

The planned slices, all vertical, assuming my picks below:
1. Support sees every change to a subscription. This is the walking skeleton: a trigger plus the history endpoint, so it covers changes from billing, invoicing, the dashboard and the charge job alike.
2. Existing subscriptions start their history from what they held when brought over.
3. Billing's own changes are stored before they take effect.
4. A customer is charged once per charge date.
5. A plan rename shows in the history as a rename.
6. An erased customer leaves only anonymous amounts and dates.
7. Invoicing and the dashboard make their changes through billing's API.

**Questions**

**t64.** Billing as the single owner (boundary-communication#single-owner). Is billing the one service that decides which plan, price, status and next charge date values are valid? Or do invoicing or the dashboard write values under rules of their own, for example a status that billing doesn't know? I'd pick billing as the owner, with the other two services' changes becoming requests that billing checks. What's the answer?

**t65.** Where does the history belong?
- (a) Inside `subscription`.
- (b) In a capability of its own named `history`.

I'd pick (a): the changes are the subscription's own record, and a separate package would hold little more than one read. Which do you choose?

**t66.** What is the erasure capability called (domain-first-packaging#name-for-domain)?
- `erasure`: stresses the legal act. It may mislead a reader into thinking rows are simply deleted.
- `privacy`: stresses the law behind it. It's broad, and could attract consent and export work.
- `personaldata`: stresses what is held. It reads like a store rather than a capability.
- `forgetting`: stresses the customer's right. It's an unusual word in code.

I recommend `erasure`. Which name do you choose?

**t67.** What is the card processor's wrapping package called? It should name what it does, not who supplies it.
- `cardpayment`: stresses taking money from a card. Clear, and not tied to the vendor.
- `acquiring`: the industry term. It's opaque to most developers.
- `cardprocessor`: matches how you speak of it. It names the supplier rather than the job.
- `paymentgateway`: familiar. It suggests more than card charges.

I recommend `cardpayment`. Which name do you choose?

**t68.** Recording direct writes is an exception to design-for-replay#state-only-from-projectors. Until `subscription_changes_event_first` is fully on and both teams have moved to the API, the trigger records a change in the same transaction that writes the row. The rule says the row should only ever be written from a stored change.
- **What following the rule would cost:** invoicing's and the dashboard's direct writes would go unrecorded for weeks, and so would billing's own writes whenever the flag is off.
- **What breaking it gains:** a complete history from slice 1 onward, and a way to stop that keeps the history.

practicality-beats-purity asks for a second person to agree. Do you accept this exception? In your own words, until when does it hold?

**t69.** Does the card processor accept an idempotency key on a charge, so that a repeated request returns the first charge's result? If it does, the key will be the stored change's id plus the charge reaction's name. If it doesn't, the only guard is billing's own record, and the rare case of a crash between charging and recording it is put right by hand.

**t70.** How does the plan rename appear in a customer's history?
- (a) One entry per affected subscription, of its own kind "plan renamed from "Basic" to "Starter"", with the price unchanged and the source as whoever runs the rename.
- (b) No entry. Earlier entries say "Basic", later ones say "Starter", and nothing marks the switch.

I'd pick (a), because otherwise support can't explain why the name changed. Which do you choose?

**t71.** How does erasure keep amounts and dates for the books?
- (a) Changes never hold the name, email, card reference or customer id. They are keyed by the subscription id. Erasure deletes the customer's personal record and the link from the subscription to the customer, and stores a tombstone. The remaining changes then stand under an id that leads to nobody.
- (b) Changes hold personal data. Erasure tombstones them and stores replacement changes under a new anonymous id.

I'd pick (a), because nothing is ever rewritten. Which do you choose?

**t72.** What happens when a customer asks to be erased while their subscription is active?
- (a) Erasure first cancels the subscription, so no further charge is made, and then erases.
- (b) Erasure is refused until the subscription is cancelled.

I'd pick (a). Which do you choose?

**t73.** Which system asks billing to erase a customer? I'd pick a new billing endpoint, `POST /customers/{id}/erasure`, called by whatever handles privacy requests today. Who calls it?

**t74.** The migration is a one-off you want written quickly. Which of the usual rules may it skip? My pick:
- **It may skip:** its own unit tests, a black-box pair and packaging.
- **It keeps:** one "brought over" change per subscription, stored in batches, with each batch in one write.
- **How it's checked instead:**
  - a dry run on a copy of production, then
  - a check after the real run that every subscription has exactly one "brought over" change matching its row.

Which skips do you agree to?

Two more calls on the migration:
- t75 (call): One invalid row rejects the whole migration run, because design-for-replay.md, Rationale, "Many records at once" (no id).
- t76 (call): The migration skips any subscription that already has a recorded change and starts its history from the old row in that first change, because the session's pick: the trigger may record first.

Code facts I'll list in the file as open items to check, as you asked under t3:
- whether each service connects to Postgres under its own role or application name;
- where the name, email and card reference live;
- what invoicing and the dashboard read and write;
- whether plans are stored as text or as an id;
- how service-to-service calls are authorised;
- what schedules charges today;
- whether the processor sends webhooks.

## Turn 3 (owner)

t64: Yes, billing owns these values. Invoicing's and the dashboard's changes become requests that billing checks.

t65: Your call. Tell me what you pick and why.

t66: Your call. Tell me what you pick and why.

t67: Your call. Tell me what you pick and why.

t68: I accept the exception. It holds until `subscription_changes_event_first` is fully on and both invoicing and the dashboard write only through billing's API. Once that's true, the trigger's recording goes.

t69: Yes, our processor accepts an idempotency key and returns the first charge's result for a repeat.

t70: (a). Basic becomes Starter and Pro becomes Team, prices unchanged, and support must be able to explain the switch.

t71: (a) is fine. The name, email and card reference must go, and the amounts and dates must stay for the books under an anonymous id.

t72: (a). Cancel, then erase.

t73: Support handles privacy requests today, so the support dashboard calls it.

t74: I agree to those skips, as long as the result is checked against the old rows as you describe.

One note on t43: finance closes each month in Stockholm time, so a "past month" for revenue means a Stockholm calendar month.

## Turn 4 (session)

You handed t65 to t67 back to me. Here are my picks for those, plus the calls your answers settle. After them come three questions and the full draft.

**Calls**

- t77 (call): The history lives inside `subscription`, because the session's pick, owner deferred (t65): the changes are the subscription's own record.
- t78 (call): The erasure capability is named `erasure`, because the session's pick, owner deferred (t66): it names the act support is asked for.
- t79 (call): The card processor's wrapping package is named `cardpayment`, because the session's pick, owner deferred (t67): it names the job, not the vendor.
- t80 (call): Each charge carries the id of its stored "charge requested" change plus the reaction name `charge` as its idempotency key, because t69.
- t81 (call): Finance's monthly rebuild, the second feature, takes Europe/Stockholm as its zone, because of your note on t43. The history itself stays in UTC.
- t82 (call): Erasure is `POST /customers/{id}/erasure` on billing, and the support dashboard calls it, because t73.
- t83 (call): The trigger's recording is removed once `subscription_changes_event_first` is fully on and both teams write only through billing's API, because t68.
- t84 (call): A captured change whose only difference is a plan name on billing's list of renames is shown as a rename, because the session's pick: works however the rename is run.
- t85 (call): When two changes to one subscription race, the losing request gets 409, because the session's pick: HTTP's conflict status.
- t86 (call): A change request billing finds invalid gets 422, and no change is stored, because t64.
- t87 (call): A processor timeout or 5xx is retried on the next charge run with the same key, because t69.
- t88 (call): An update that changes no value adds no history entry, because t2 ("what it changed").
- t89 (call): Erasing an already-erased customer answers 200 and stores nothing new, because the session's pick: a repeated request is harmless.

**Questions**

**t90.** Database backups still hold personal data after an erasure. What should happen to them?
- (a) Backups expire under your existing retention, and the erased data leaves with them.
- (b) As (a), and in addition, any restore from a backup re-applies every stored erasure tombstone before the database serves traffic.

I'd pick (b), so that a restore can't bring an erased customer back. Which do you choose?

**t91.** What should the file be called? I'd use `subscription-history-stories.md` in the working directory. Is that name right?

**t92.** Do you approve this draft? It doesn't depend on t90; once you answer t90, its answer becomes a constraint on the erasure story. I couldn't find the workflow:feedback skill this process asks for, so the draft comes without its counts line.

---

### Epic: Keep every change to a subscription so support can explain it

*As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.*

**Out of scope**
- No change to how prices are calculated or to what each plan costs.
- No new reporting screens for finance. The rebuilt revenue is data, not a UI.
- No change to which plans exist, what they include or what they cost. The rename itself is Basic to Starter and Pro to Team, with prices unchanged. This work must keep the name a customer was on at the time in the history.
- No change to the card processor's side of the integration.
- Finance's rebuild of past months' revenue. That is the second feature, built on this history (t1).
- No change to what billing does after a declined charge. This line is new; please strike it or keep it.

**Verification**
- **Entry points:**
  - `GET /subscriptions/{id}/history` (t14);
  - billing's API;
  - direct SQL against the subscriptions table, issued the way invoicing and the dashboard issue it.
- **What is observed:** the history response and the subscriptions row.
- **What runs for real and what is stubbed:**
  - Postgres and billing's projector run for real (t8).
  - The card processor is stubbed (t9).
  - The test plays invoicing and the dashboard, which deploy separately (t15).
- **Contract tests:**
  - consumer-side for the card processor, covering only the charge calls billing makes, including a repeated key (t10);
  - provider-side for the contracts invoicing and the dashboard give for billing's API (testing__contract#collect-consumer-contracts).
- **Languages and harness:** Kotlin for both the black-box tests and the unit tests, under JUnit 5 (t5 to t7).
- **Time:**
  - The time on an entry is read once per change (t13).
  - Tests that depend on a charge being due use a charge run "as of" date given as input, with dates far from today (time-in-tests#controlled-clock-as-collaborator, case 2).
- **What support does with each entry:** reads it to the customer and launches nothing from it (t17).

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

**Shared contract** (decided once here, so the stories don't each invent it)
- `GET /subscriptions/{id}/history` answers 200 with entries newest first. An unknown id gets 404.
- Each entry carries:
  - `at`: a UTC instant;
  - `by`: one of `billing`, `invoicing`, `support-dashboard`, `migration`;
  - `kind`: one of `created`, `changed`, `brought_over`, `plan_renamed`, `charged`, `charge_failed`, `erased`;
  - `changes`: a list of `{field, from, to}` over plan, price, status and next_charge_date.
- A change never holds a name, an email, a card reference or a customer id (t71).
- Story 1 creates the change table. Every later schema change is numbered after it.

**Architecture** (every decision with its source)
- **Capabilities and names:**
  - Capabilities: `subscription` (t20, with the history inside it, t77), `charge` (t21) and `erasure` (t22, t78).
  - The card processor sits behind `cardpayment` (t24, t79).
  - Sibling capabilities never import each other (t23).
  - Exports: `subscription.Change` (t25), plus only the requests and the history read (t26).
- **Logic apart from collaborators:**
  - Pure functions (t27): deciding a request's changes, applying a change to the row, and turning a change into an entry.
  - The trigger only stores the old row, the new row and the writer (t28).
  - Coordinators receive their collaborators already set up (t29).
- **Ownership:**
  - Billing owns the plan, price, status and next charge date (t64, boundary-communication#single-owner).
  - Invoicing and the dashboard move to billing's API (t30).
  - The table keeps working for them until then (t31) and is marked deprecated (t32).
- **Replay order:**
  - Store the change, then the projector writes the row, then billing answers the caller (t33 to t35).
  - Charges: store "charge requested", then call the processor with the key (t80), then store the outcome, and only then does the next charge date move (t36 to t38).
  - A race is refused (t39, t85). Erasure is a tombstone (t40).
- **Exception (t68, accepted by the owner):**
  - The trigger records a change in the same transaction that writes the row. This breaks design-for-replay#state-only-from-projectors.
  - What following the rule would cost: direct writes, and billing's writes whenever the flag is off, would go unrecorded.
  - What breaking it gains: a complete history from story 1 on, and a way to stop that keeps the history.
  - It holds until `subscription_changes_event_first` is fully on and both teams write only through billing's API (t83).
- **Time:** UTC (t43). The next charge date stays a calendar date (t44). Finance's rebuild uses Europe/Stockholm (t81).
- **No abstraction:** no shared event library (t42).
- **Rollout:**
  - One deploy per slice (t45). Structural changes land separately from behaviour (t46).
  - The history endpoint has no flag (t47).
  - Rollout flags: `subscription_changes_event_first` (t48, t49) and `charges_recorded_before_sending` (t50, t51).
  - Each flag goes staging, then a share of production subscriptions, then all of them (t52), and is removed in its own change (t53).
  - Stopping means turning the flag off. Billing then updates the row in place, and changes are still recorded (t54, t55).
- **Signals:**
  - an alert on projector lag (t56);
  - a nightly replay check (t57);
  - an alert on a double charge (t58);
  - direct writes per service per day (t59);
  - no vanity counts (t60).
- **Reasoning:** kept once, in this file (t61).
- **Slices:** no slice 0 (t62). One vertical slice per source of change (t63).
- **Migration (t74, agreed):**
  - It skips its own unit tests, a black-box pair and packaging.
  - It is checked by a dry run on a copy of production and a check afterwards against the old rows.
  - One invalid row rejects the whole run (t75).
  - It skips any subscription that already has a recorded change (t76).

**To check in the code (t3)**
- Whether each service connects under its own role or application name. Affects stories 1 and 8.
- Where the name, email and card reference live. Affects story 6.
- What invoicing and the dashboard read and write. Affects story 7.
- Whether plans are stored as text or as an id. Affects story 5: if they're an id, a rename changes no subscription row, so it needs rethinking.
- How service-to-service calls are authorised. Affects stories 1 and 7.
- What schedules charges, and whether the charge run takes an "as of" date. Affects story 4.
- How the billing period is known. Affects story 4.
- Whether the processor sends webhooks. Affects story 4.
- Which endpoint billing's API uses for a plan change today. Affects stories 1 and 3.

---

**1. See every change made to a subscription** (Slice 1, the walking skeleton)

*As a support agent, I need each change listed with when it happened and who made it, so that I can tell a customer what happened to their subscription.*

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

- An unknown subscription id gets 404.

Black-box: the change made through billing, and invoicing's direct write.

Constraints:
- The trigger stores only the old row, the new row and the writer's name. Kotlin decides what changed (t28).
- The recorded change and the row update commit in one transaction (t68).
- Only the support dashboard's service identity may read the history.

---

**2. Start an existing subscription's history from what it held when brought over** (vertical)

*As a support agent, I need each existing subscription's history to start from what it held when it was brought over, so that I can tell a customer what happened to it from that point on.*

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

- After the real run, the check reports no subscription lacking exactly one starting entry that matches its old row.

Black-box: none. The migration's tests are skipped by agreement (t74).

Constraints:
- Every row is checked before the first batch is written, and each batch is stored in one write.
- The migration locks each row while it stores that row's entry, so a concurrent direct write is either recorded first or after.
- A dry run on a copy of production passes the check before the real run.

Depends on: 1.

Notes: it runs as a one-off command of billing's image.

---

**3. Billing's own changes take effect only from a stored change** (vertical)

*As the owner of billing, I need billing's own changes to take effect only from a stored change, so that any subscription can be rebuilt from its changes.*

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

Black-box: the epic's happy path, run once with the flag on and once with it off.

Constraints:
- With the flag on, only the projector writes the subscriptions row, and the trigger records nothing for the projector's own writes.
- Billing answers only after the projector has applied the caller's change (t35).
- The store refuses a second change with the same sequence number for one subscription, and that request gets 409 (t39, t85).
- Each change holds only the fields it changed, and for each field the row holds the value from the highest-numbered change that set it. This keeps a direct write and a pending billing change consistent.
- Turning the flag off waits until the projector has applied every stored change.

Depends on: 1.

---

**4. Charge a customer once for each charge date** (vertical)

*As a customer, I need to be charged once for each charge date, so that I pay what my plan costs and no more.*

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
- The charge run decides on a subscription only after the projector has applied that subscription's newest change.
- With `charges_recorded_before_sending` off, charges run as they do today.

Depends on: 3.

---

**5. Show a plan rename as a rename** (vertical)

*As a support agent, I need a plan rename shown as a rename, so that I can explain to a customer why their plan's name changed.*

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

Constraints: billing holds the list of renames, "Basic" to "Starter" and "Pro" to "Team" (t84).

Depends on: 1.

---

**6. Erase a customer and keep the books anonymous** (vertical)

*As a customer who asks to be erased, I need my name, email and card reference gone from billing, so that billing no longer holds anything that identifies me.*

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

- Erasing an unknown customer gets 404.

Black-box: the erasure of C.

Constraints:
- The cancellation is stored before the tombstone (t72).
- No change ever holds a name, email, card reference or customer id (t71).

Depends on: 5, because both edit the function that turns a change into an entry.

---

**7. Let invoicing and the dashboard change subscriptions through billing** (vertical)

*As the invoicing or support dashboard team, I need to change a subscription through billing's API, so that my changes are checked and kept like billing's own.*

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

- `GET /subscriptions/S` returns S's plan, price, status and next charge date.
- The contracts from invoicing and the dashboard run in billing's build and pass.

Black-box: invoicing's change and the refusal.

Constraints: the caller is identified by its service credentials, never by a field it sends.

Depends on: 3.

---

**8. Refuse direct access to the table once every writer uses billing** (vertical)

*As the owner of billing, I need direct reads and writes of the subscriptions table refused once both teams use billing's API, so that no change can bypass billing's checks.*

```gherkin
Scenario: a direct update is refused
  Given subscription S on plan "Basic" at 9.00, status active
  When invoicing sets S's status to past_due directly in the subscriptions table
  Then the update fails with permission denied
  And S's status is active
  And S's history has no new entry
```

- The trigger's recording is gone (t83).

Black-box: the refused direct update.

Constraints: this ships only once `subscription_changes_event_first` is fully on and both teams have confirmed they've moved (t68).

Depends on: 3, 7.

---

**Dependencies:**
- 1 comes first.
- After 1, stories 2, 3 and 5 can run in parallel.
- 6 follows 5.
- 4 and 7 follow 3, and can run in parallel with each other.
- 8 comes last.

## Turn 4 (owner)

t90: (b). Backups expire under our existing retention, and any restore re-applies every stored erasure tombstone before the database serves traffic.

t91: Yes, one markdown file, `subscription-history-stories.md` in the working directory.

t92: Approved. Keep the out-of-scope line "No change to what billing does after a declined charge."

DONE

## Turn 5 (session)

The design and the eight approved stories are in `subscription-history-stories.md` in the working directory. Every design choice in it says what was decided and who decided it: the strategy step cited, your thread answer, or "the session's pick". For t65, t66 and t67, which you handed back, it says "the session's pick, owner deferred".

Changes since the draft you approved:
- **t90:** the erasure story now has the constraint that any restore from a backup re-applies every stored erasure tombstone before the database serves traffic. The design's erasure section records that backups expire under your existing retention.
- **t92:** the out-of-scope line "No change to what billing does after a declined charge" is kept.
- **The exception you accepted under t68** is in the design with what following the rule would cost, what breaking it gains, and your own words for how long it holds.

Things to know before anyone starts:
- **Unchecked code facts:** there was no code to read, so the file has a "To check in the code" section. It lists nine facts the design assumes, each with the stories that rest on it.
- **The plan rename story depends on one of them:** whether a subscription stores its plan as text or as an id. If it's an id, renaming a plan changes no subscription row, and that story needs revisiting.
- **Missing feedback counts:** I couldn't find the workflow:feedback skill, so the session's feedback counts weren't produced.
- **No ticket commands:** nothing was filed as beads. The file uses story titles for references rather than ticket ids.

## Turn 5 (owner)

DONE

