# Session P02

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the codebase first. The working directory has no build files I can find (no `build.gradle.kts` or `settings.gradle.kts`). For now I'm working only from your description. That matters later: questions about how invoicing writes to the table, or how the charge job runs, are ones I'd rather answer from the code than ask you.

This is phase 1, Goal. Your eight points give at least two reasons for the feature, for two different people:

- **Support** wants to see what happened to a subscription (point 1).
- **Finance** wants to rebuild the revenue for any past month (point 2).

A goal sentence holds one reason. The other becomes a second feature, built on the same kept history. Most of points 3 to 8 are checks on whichever capability we keep: the migration, the two services keeping working, the plan rename, erasure, correct charges, and being able to stop. They are not goals of their own.

**t1.** Which reason is this feature's goal? My pick, because support's need is the most direct use of the kept history:

> As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.

Finance rebuilding monthly revenue would then be the second feature, cut as its own slices in this same file. The other option puts finance first:

> As a finance analyst, I need every change to a subscription kept, so that I can rebuild the revenue for any past month.

Which one do you want, or is it worded differently?

**t2.** Today no history is kept. That means months before this ships cannot be rebuilt from this service's data. Does "any past month" mean:
- (a) any month after the history starts, with the 400,000 migrated subscriptions starting from their current state, or
- (b) also earlier months, rebuilt from some other source such as invoicing's records?

I'd pick (a). Which do you want?

**t3.** Here are the out-of-scope lines I'd write. Should any be struck, changed, or added to?
- Changing how prices are calculated, including proration and discounts.
- Deciding the new plan names or the mapping from old names to new ones.
- A view of the history for customers themselves.
- Finance reports beyond rebuilding one month's revenue.

**t4.** Is the service's code available to me somewhere? If so, what is the path? The working directory looks empty, and with the code I can settle facts myself instead of asking you.

**t5 (exit test).** In one sentence, what is true after this ships that is not true today?

## Turn 1 (owner)

t1: The support one, as you worded it. Finance rebuilding monthly revenue becomes the second feature in the same file.

t2: (a). History starts at the migration, and each migrated subscription starts from its current state.

t3: Keep all four.

t4: No, the code isn't available to you here. Work from my description.

t5: Every change to a subscription is kept, so support can say exactly what happened to it and when, where today only its current state exists.

## Turn 2 (session)

Your answers settle the Goal: the support sentence is the goal, finance revenue is the second feature, and history starts at the migration.

This work builds code, so the architecture phase will run after this one. This message is phase 2, Verification: how we'll know it works.

**Calls** (these follow from your description or from a rule; correct any by its number):

- t6 (call): The end-to-end tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t7 (call): Black-box tests run the service with its own Postgres for real, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): The card processor is stubbed in black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): Consumer contract tests for the card processor cover only the calls and responses our charging uses, because testing__contract#identify-what-you-use.
- t10 (call): There is no compliance suite, because guidance/index.md, compliance-test-suites (skip: one implementation and no stateful double).
- t11 (call): Unit tests are written in Kotlin with JUnit 5, because the session's pick: the project's language and usual runner.
- t12 (call): Black-box tests use Spring Boot's test support with Postgres in Testcontainers, because the session's pick: a real Postgres for each test run.
- t13 (call): Every decision that depends on a date is unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
- t14 (call): Black-box tests use dates years away from any boundary and read the real clock, because time-in-tests#fixed-times-far-from-boundaries.
- t15 (call): The history boundary gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.
- t16 (call): Every rule that decides on data is proven in unit tests, not through the entry point, because testing#push-tests-down.

**Questions:**

**t17.** How does support read a subscription's history?
- (a) A new HTTP endpoint on the billing service, `GET /subscriptions/{id}/history`, which the support dashboard calls.
- (b) A history table or view in Postgres that the dashboard queries directly.

I'd pick (a): it is the thing the test drives, and it doesn't add another table that other services read directly. Whether the dashboard itself changes comes up in the next phase. Which do you want?

**t18.** How does the billing service itself change a subscription today? For example: HTTP endpoints (which ones), a scheduled charge run that moves the next charge date forward, or a message consumer. The happy path needs a real "When".

**t19.** What does one history entry show? My pick:
- the kind of change, such as "plan changed" or "cancelled"
- each changed field, from its old value to its new one
- when the change happened
- which service made it: billing, invoicing or the support dashboard

It would not name a person, because direct table writes don't carry one. Do you want this, more, or less?

**t20.** The unhappy path is the most serious failure a consumer could hit. Two are close for the top spot:
- (A) Invoicing updates a subscription's price directly in the table, and the change is missing from the history. That is data lost: support tells the customer something false, and nothing can rebuild it later.
- (B) An erased customer's personal data can still be read in the history. That is data exposed.

I'd pick (A). The row you describe holds plan, price, status and next charge date, with no personal data, so (B) may not apply at this boundary. Which one is the unhappy path?

**t21.** What does the support agent do with each history entry next? My pick: they read it to explain to the customer what happened. Nothing in this feature acts on the entry beyond that. For example, undoing a change from the history would be its own story. What do they do with it?

**t22.** What does the finance analyst do with a rebuilt month's revenue next? My pick: they compare it with what was booked for that month. What do they do with it?

**t23.** Do you approve this happy path draft? It assumes my picks for t17 and t19. The "When" waits on t18.

```gherkin
Scenario: support sees a plan change in a subscription's history
  Given subscription S on plan "Basic" at 10.00 a month, active, next charge on 2040-01-15
  When S is changed to plan "Pro" at 20.00 a month through the billing service
  Then GET /subscriptions/S/history returns 2 entries, oldest first
  And the first entry is S's starting state: plan "Basic", price 10.00, active, next charge 2040-01-15
  And the second entry is "plan changed" from "Basic" at 10.00 to "Pro" at 20.00, made by billing, at the time of the change
```

## Turn 2 (owner)

t17: (a). The dashboard team will switch to the endpoint if given a few weeks.

t18: Customers change plan or cancel through HTTP endpoints on the billing service (change plan, cancel, reactivate). The nightly charge run charges the card and moves the next charge date forward.

t19: Yes, that's what I want. One addition: the plan should show under the name it had at that time. After the rename, an old entry still says "Basic", not "Starter".

t20: (A). Personal data (name, email, card reference) sits outside this row, so erasure belongs in its own story.

t21: They read it to explain to the customer what happened. Nothing more.

t22: They compare it with what was booked for that month. Months close in Stockholm time.

t23: Approved. The "When" is the customer changing plan through the billing service's change-plan HTTP endpoint.

## Turn 3 (session)

Phase 2 passes. The happy path is approved, the entry point is the change-plan endpoint, the unhappy path is (A), and unit tests are Kotlin with JUnit 5.

This message is phase 3, Architecture. I read the project's rules for capabilities, data ownership, replay, time zones, flags, failure signals and slicing. Below are the calls those rules and your answers settle, then the questions they leave open. I won't draft any story until every question here is answered.

## Calls

**Capabilities**
- t24 (call): Subscriptions and their history form one capability named `subscriptions`, because "Every change to a subscription is kept".
- t25 (call): Charging cards through the processor is a capability named `charges`, because "Charges go to a card processor".
- t26 (call): Rebuilding monthly revenue is a capability named `revenue`, because "Finance can rebuild the revenue for any past month".
- t27 (call): `revenue` gets events through a coordinator and imports neither `subscriptions` nor `charges`, because domain-first-packaging#no-sibling-domain-imports.
- t28 (call): The migration script lives in `subscriptions`, because the session's pick: it writes only subscription events.

**Logic kept apart from wiring**
- t29 (call): Deciding which events a request produces, and applying an event to state, are pure functions, because compute-or-coordinate#logic-apart-from-collaborators.
- t30 (call): Whether a subscription is due is decided by a pure function given "now", because time-in-tests#clock-in-coordination-only.
- t31 (call): Each coordinator receives its clock, event store and processor client already set up, because testing__unit#collaborators-received-set-up.

**Data ownership and replay**
- t32 (call): The billing service is the single owner of subscription data, because boundary-communication#single-owner.
- t33 (call): Every change to a subscription is stored as an event, and the events are the source of truth, because design-for-replay#state-as-only-record.
- t34 (call): The event store is one append-only table that `subscriptions` owns, and `charges` appends its events through the store's contract, because boundary-communication#explicit-contract.
- t35 (call): The `subscriptions` table keeps its columns and their meaning, because grow-dont-break#add-new-alongside-old.
- t36 (call): The billing service's own changes reach the `subscriptions` table only through a projector that applies stored events in order and records a checkpoint, because design-for-replay#state-only-from-projectors.
- t37 (call): A change request first stores its event, because design-for-replay#act-only-after-stored.
- t38 (call): After the store, the projector writes the event to the `subscriptions` table, because design-for-replay#state-only-from-projectors.
- t39 (call): The HTTP response is sent once the projector's checkpoint has passed the request's event, because tenets/design-for-replay.md, Terms.
- t40 (call): The event store is built for subscriptions alone, with no general event framework, because earned-abstraction#keep-duplication-under-three.

**Clock and zone**
- t41 (call): Every instant is UTC from the moment it enters, and history times are those instants, because utc-computation#convert-to-utc-on-entry.
- t42 (call): The history endpoint returns times as UTC with the offset written out, because utc-computation#local-time-only-for-people.
- t43 (call): Revenue months are computed in Europe/Stockholm, passed in as an input, because t22 "Months close in Stockholm time".
- t44 (call): Next charge dates stay calendar dates with no time of day, because utc-computation.md, MISAPPLICATIONS.

**Flags, shipping and rollback**
- t45 (call): The history endpoint ships with no flag, because flag-your-changes#decide-what-needs-flag.
- t46 (call): Moving the billing service's own changes onto events sits behind its own flag, because flag-your-changes#decide-what-needs-flag.
- t47 (call): t46's flag is the rollout flag `subscription_changes_from_events`, because flag-your-changes#name-and-classify-flag.
- t48 (call): Moving the charge run onto events sits behind its own flag, because flag-your-changes#decide-what-needs-flag.
- t49 (call): t48's flag is the rollout flag `charges_from_events`, because flag-your-changes#name-and-classify-flag.
- t50 (call): Each flag is turned on first for a list of internal test subscriptions, then for a share of subscriptions, then for all, because flag-your-changes#activate-progressively.
- t51 (call): Each flag and its old path are removed in their own change once the flag is fully on, because flag-your-changes#remove-rollout-flags.
- t52 (call): Flag values are read from a Postgres table once per request and once per charge, because the session's pick: flips need no redeploy.
- t53 (call): Each story ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t54 (call): No story mixes structural and behavioural change, because many-more-much-smaller-steps#mixed-structural-behavioral.

**Failure signals**
- t55 (call): An alert fires when the projector's checkpoint stays behind the newest event, because dont-fly-blind#no-failure-signals.
- t56 (call): A nightly check compares each `subscriptions` row with its state rebuilt from events and alerts on any difference, because dont-fly-blind#no-failure-signals.
- t57 (call): An alert fires on any subscription with more than one successful charge for one charge date, because dont-fly-blind#no-failure-signals.
- t58 (call): An alert fires on any subscription still due and uncharged after the nightly run, because dont-fly-blind#no-failure-signals.

**Exports, records and slices**
- t59 (call): Each package exports only what another package or the HTTP layer calls, because intentionally-public#default-unexported.
- t60 (call): The subscription event type is exported as `subscriptions.Change`, because domain-first-packaging#exports-extend-package-name.
- t61 (call): The feature's reasoning is kept in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.
- t62 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t63 (call): The history endpoint runs the dashboard team's consumer contract tests, because testing__contract#run-contracts-against-implementation.

How the work is cut into slices is settled once the questions below are answered.

## Questions

**t64.** How are new subscriptions created today? For example, an HTTP endpoint on billing, or invoicing inserting rows. A subscription's history needs a first event from its creation, and the skeleton's "Given" needs a real way to make S.

**t65.** What do invoicing and the support dashboard write directly? Please give which columns and in what situations. Does each one connect to Postgres as its own database user?

**t66.** How do invoicing's and the dashboard's direct writes get kept while they keep working?
- (a) A database trigger on `subscriptions` records each direct write as an event, naming the service by its database user, in the same transaction. The billing service adds write endpoints for exactly what they write. Once a service has switched to the endpoints, its write access to the table is revoked. Their reads of the table keep working throughout.
- (b) `subscriptions` becomes a view whose trigger only appends an event, and the projector updates the real table. This keeps the rule, but a service can briefly read stale data straight after its own write, and its row counts may change.
- (c) Both services must switch to write endpoints before this ships, with no trigger.

I'd pick (a). (b) risks breaking them silently, and (c) breaks "keep working throughout". But (a) breaks design-for-replay#state-only-from-projectors for direct writes until each service switches: those rows are written by the writer, not by the projector. If you choose (a), please give your reason in your own words so it can be recorded as an agreed exception. Which do you want?

**t67.** Beyond t19's fields, what else shows in a subscription's history?
- Charges: my pick is that each charge attempt and its outcome (amount, succeeded or failed) shows as an entry, because "why was I charged" is what support gets asked.
- The plan rename: my pick is no entry. Each entry keeps the plan name it had at its time, and the current state shows the new name.

Do you want these?

**t68.** What does the `plan` column hold today: the plan's name or an id? Where are plan names and prices kept? How will the rename be applied, and who runs it?

**t69.** Where does the personal data (name, email, card reference) live: in tables in billing's database, or in another service? What does erasure have to do to the history? My pick, assuming billing holds that data:
- Erasure deletes the personal data where billing holds it.
- Subscription and charge events never hold personal data, only the customer id, plan, price, dates and amounts.
- A "customer erased" event records that erasure happened and when, with no content.
- The customer id stays in the events as an identifier that no longer leads to a person.

Has your legal side accepted that the id may stay? Or must the events be re-keyed, which means tombstoning them and storing copies under a new key?

**t70.** Only if billing holds personal data: what is the capability that erases it called? I recommend `erasure`, citing domain-first-packaging#name-for-domain. Which name do you want?
- `erasure`: stresses the legal act asked for. It could mislead into thinking it erases everything, including the history finance keeps.
- `privacy`: broad. It invites consent, exports and so on into the package.
- `customers`: owns the personal data itself, and erasure is one of its operations. It could become a grab-bag for customer things.
- `personaldata`: says exactly what it holds. It's an awkward name, and it hides that erasure is the job.

**t71.** Some facts about the nightly charge run:
- How does it start: a scheduler inside the service, or a Kubernetes CronJob?
- Does it send the processor an idempotency key today, and built from what?
- Does the processor accept idempotency keys, and for how long does it honour one?
- Does the processor call back later, for example through webhooks for late failures or chargebacks?
- What does the run do today on a decline, and on a timeout or 5xx?

**t72.** "No customer charged twice" is a promise the system cannot break. That means preventing it even when it's costly, and naming which rare cases are put right by hand (practicality-beats-purity, "Robust in proportion to what a failure costs"). My design pick:
- The charge for one subscription and one charge date is stored once. The store refuses a second.
- The processor is called with a key built from that subscription and charge date. The old path is changed to send the same key, so turning `charges_from_events` off or on mid-run cannot charge twice.
- The case left to hand: a retry after the processor's key window has passed. The t57 alert raises it.

Do you accept this, including the case left to hand?

**t73.** Does the processor's response carry the time of the charge with its own offset? If it does, that offset is one a reader may care about (utc-computation#keep-offset-people-read). Should charge entries keep it beside the UTC instant?

**t74.** What is a month's revenue, and at what level of detail?
- (a) The amounts charged successfully, minus refunds, falling in that Stockholm month.
- (b) Revenue earned over each billed period, spread across months.

For detail, my pick is the month's total plus one line per charge, so a difference from what was booked can be traced. I'd pick (a). Which do you want?

**t75.** You want the one-off migration written quickly. My pick for which usual rules it may skip:
- **Skips:** black-box and unit tests, a flag, and the review sizes. Gain: written in hours. Cost: a bug in it is caught only by its checks.
- **Keeps:**
  - each subscription gets exactly one starting event, holding the row's current state
  - rerunning it skips subscriptions that already have one
  - it runs after the t66 trigger is in place
- **Checked instead by:**
  - a count of 400,000 starting events
  - t56's comparison reporting zero differences

Do you agree?

**t76.** "I can stop the change" means turning the t47 and t49 flags off. My pick for what stays true when you do:
- The billing service goes back to updating rows in place, and the t66 trigger records those writes, so the history has no gap.
- Charges keep the t72 key, so nothing is charged twice.
- The events already stored stay.

Is that the stop you want?

## Turn 3 (owner)

t64: New subscriptions are created through an HTTP endpoint on billing (`POST /subscriptions`), called by our signup flow. Neither invoicing nor the dashboard inserts rows.

t65: Invoicing writes `status`: it sets `past_due` when an invoice goes unpaid and `active` when it is settled. The support dashboard writes `plan` and `price` on manual plan changes, `status` on cancellations, and `next_charge_date` when support pauses or extends a subscription. Each service connects to Postgres as its own database user.

t66: (a). Both teams have told me they will move to endpoints if given a few weeks, so the trigger only has to bridge those weeks. Until then, their direct writes are allowed to bypass the projector, so the history stays complete and nothing breaks for them.

t67: Yes to both. Charge attempts and their outcomes show as entries. The rename gets no entry, and each entry keeps the plan name it had at the time.

t68: `plan` holds the plan's name as text. Names and prices live in a `plans` table in billing's database. Basic becomes Starter and Pro becomes Team, with prices unchanged. The billing team runs the rename. How it is applied is your call, tell me what you pick and why.

t69: Name, email and card reference live in a `customers` table in billing's database. Erasure must remove all three. Amounts and dates stay for the books under an anonymous id. Legal accepts that the customer id stays, provided nothing left after erasure leads from it to a person. No re-keying is needed. Your four points are accepted.

t70: your call, tell me what you pick and why.

t71: It starts from a Kubernetes CronJob. Today it sends no idempotency key. The processor accepts keys and honours each one for 24 hours. It also sends webhooks for late failures and chargebacks. On a decline, the run sets `past_due` and retries the next night. On a timeout or 5xx, it retries the next night with no key, which is part of why we are here.

t72: Accepted, including the case left to hand.

t73: The processor returns UTC timestamps ending in "Z", so there is no offset to keep.

t74: (a), with refunds and chargebacks counted in the Stockholm month they happen. Show the month's total plus one line per charge.

t75: Agreed. The script runs once, and its result must be checked against the old rows. Your two checks do that.

t76: Yes. Billing goes back to reading the old row, the stored events stay, and no charge is lost or sent twice.

## Turn 4 (session)

Your answers settle most of the design. Two of them hand a choice back to me (t68 and t70), and two raise new questions: the processor's webhooks (t71), and refunds counted in revenue (t74).

## Calls

**Your two handed-back choices**
- t77 (call): The rename is stored as one "plan renamed" event per plan, because the session's pick, owner deferred: one fact per plan, and entries keep their old names.
- t78 (call): The projector applies a "plan renamed" event to the `plans` table and to the `plan` column of every subscription on that plan, because design-for-replay#state-only-from-projectors.
- t79 (call): The billing team runs the rename as a one-off command in a Kubernetes Job, because the session's pick: reuses the existing Kubernetes setup.
- t80 (call): The capability that holds and erases personal data is named `customers`, because the session's pick, owner deferred: it names what the table holds.

I picked `customers` over `erasure` because the package is responsible for the personal data, and erasure is one thing done to it.

**Other calls**
- t81 (call): Plans are a capability named `plans`, because "Plans are being renamed".
- t82 (call): The projector writes as its own database user, and the trigger records every write to `subscriptions` by any other user, because t76.
- t83 (call): Each charge attempt's processor key is built from the subscription, the charge date and the attempt number, because t71 says a decline "retries the next night".
- t84 (call): A new attempt for a charge date starts only after the previous attempt's failure is stored, because t72.
- t85 (call): A timeout or 5xx is retried with the same key within the same run, because t72.
- t86 (call): An attempt whose outcome is still unknown when the run ends is reported and left to be put right by hand, because t72.
- t87 (call): No event holds a name, email or card reference, including events built from processor responses and webhooks, because t69.
- t88 (call): Billing adds a write endpoint for each kind of direct write listed in t65, because t66.
- t89 (call): The new write endpoints run invoicing's and the dashboard's consumer contract tests, because testing__contract#run-contracts-against-implementation.
- t90 (call): The webhook fields billing uses are covered by consumer contract tests against a stub, because testing__contract#tests-against-stub.
- t91 (call): Late failures and chargebacks show as history entries, because t67.
- t92 (call): The work is cut by part, each part its own vertical slice with the most wanted first, because thin-vertical-slice#one-slice-not-split.

The slices t92 gives, in order. All are vertical, and none was cut for size:
1. A new subscription's history starts with its creation. This is slice 1, the walking skeleton.
2. A customer's plan change is kept. This makes the approved happy path pass.
3. A cancellation is kept.
4. A reactivation is kept.
5. Changes invoicing and the dashboard write directly are kept. This is the unhappy path.
6. The 400,000 existing subscriptions are brought over.
7. Today's charge run sends a key, so a retry cannot charge twice.
8. A successful charge is kept.
9. A declined charge is kept and retried the next night.
10. A charge whose outcome is unknown is retried with the same key and reported.
11. Late failures and chargebacks from webhooks are kept.
12. A plan rename leaves past entries under their old names.
13. Invoicing sets status through billing.
14. The dashboard writes through billing.
15. A service that has moved to the endpoints can no longer write directly.
16. An erased customer's personal data is gone, and the books are kept.
17. Finance rebuilds a month's revenue. This is the second feature.

## Questions

**t93.** Processor webhooks: what marks one as handled? My pick: billing replies 2xx only after the event is stored, and a stop before that leaves the processor to send it again. Does the processor resend on a non-2xx reply, and for how long?

**t94.** Can each webhook event be fetched again from the processor by its id, unchanged, for as long as billing might need it? Revenue for any past month means years.
- If yes, my recommended option is that billing keeps only the processor's event id and what was decided, with no copy.
- If no, billing's event keeps what revenue and history need: the processor's event id, type, amount, charge reference and UTC time. It keeps nothing personal (t87).

Which is the case?

**t95.** These losses apply to webhook inputs. Do you accept each one, in your own words?
- (a) A webhook the processor never delivers, or that someone deletes at the processor before billing has stored it, is missing from the history and from revenue.
- (b) Does the processor expire or change webhook events on its own? If it does, a rebuild that re-fetches them loses those it has removed.
- (c) Only if t94 is "yes": an event the processor no longer has when revenue is rebuilt cannot be counted.

**t96.** Where do refunds come from: a webhook, a call from the dashboard, or something else? Each source is its own slice, so the revenue slice can count them.

**t97.** Charges made by the old path (with `charges_from_events` off, or before slice 8) record no charge event. Revenue for those months would miss them.
- (a) Slice 7 also has the old path store a charge-outcome event after each processor call.
- (b) Revenue can only be rebuilt from the first month in which `charges_from_events` was on for every subscription.

I'd pick (a), because it keeps t2's "history starts at the migration" true for revenue. Which do you want?

**t98.** After the rename, the dashboard may still write `plan = 'Basic'` directly.
- (a) The trigger refuses a plan name that isn't in `plans`, so the dashboard's write fails with an error.
- (b) It is recorded as written.

I'd pick (a), because a subscription on a plan that no longer exists would be charged from a price nobody owns. Which do you want?

**t99.** When the dashboard writes `price` on a manual plan change, does it ever differ from that plan's price in `plans`? This decides whether the dashboard's endpoint takes a price.

**t100.** How do internal services authenticate to billing's HTTP endpoints today? For example, mTLS, a service token, or nothing inside the cluster. History shows which service made a change, so the endpoint has to know the caller.

**t101.** How does an erasure request reach billing, and what happens to a live subscription?
- Entry point: my pick is an internal `POST /customers/{id}/erasure`. Who calls it?
- Live subscription: my pick is that erasure first cancels any active or past-due subscription, which records a "cancelled" entry, then erases.
- Processor: billing asks the processor to delete the customer's stored card, because the card reference is how the card is reached.

Do you want each of these?

## Turn 4 (owner)

t93: Yes. The processor resends on any non-2xx reply, with backoff, for up to 3 days.

t94: No. The processor keeps events for about 30 days only, so billing keeps its own copy with the event id, type, amount, charge reference and UTC time, and nothing personal.

t95: (a) Accepted. Finance checks monthly totals against the processor's settlement report, so any gap is caught there. (b) Yes, the processor drops events after about 30 days, and our own copy covers that. (c) Does not apply, since t94 is no.

t96: Support issues refunds in the processor's console, and they reach billing only as a refund webhook. That is one source, so one slice.

t97: (a). Finance must be able to rebuild every month after the migration.

t98: (a). We will tell the dashboard team weeks before the rename so they can switch to the new names.

t99: No. The dashboard always writes the plan's price, so its endpoint does not need to take one.

t100: Each internal service sends its own service token, held in a Kubernetes secret, in a header. Billing can tell callers apart by that token.

t101: Yes to all three. The support dashboard calls the erasure endpoint when the privacy team handles a request. A live subscription is cancelled first, then the customer is erased. Billing asks the processor to delete the stored card.

## Turn 5 (session)

Every architecture question is now answered. Your answers give these last calls:

- t102 (call): A webhook is answered 2xx only after its event is stored, because design-for-replay#act-only-after-stored.
- t103 (call): A webhook whose processor event id is already stored is answered 2xx and nothing new is stored, because design-for-replay#outside-effect-once-per-event.
- t104 (call): Refunds are a slice of their own, "A refund made in the processor's console is kept", placed after the late-failures slice, because t96.
- t105 (call): The direct-writes slice refuses a plan name that isn't in `plans`, because t98.
- t106 (call): The erasure slice drives `POST /customers/{id}/erasure` with the dashboard's token, because t101.
- t107 (call): Each write endpoint names its caller in the history from that caller's service token, because t100.

**t108.** What should the output file be called, and where should it go? My pick is `subscription-history-stories.md` in the working directory. What name and place do you want?

## Turn 5 (owner)

t108: `subscription-history-stories.md` in the working directory is fine: one markdown file with the design and all the stories in it.

## Turn 6 (session)

I've written `subscription-history-stories.md` in the working directory. The design comes first, with every decision marked as either a strategy step or your answer by thread number. Then the epic, 17 stories, and the dependency order.

Three of the 17 stories are only placeholders. Each lists what is already decided, but I didn't draft them because they depend on questions you haven't answered yet (below).

**Changes since the slice list I showed in t92:**
- **Charging is now three stories:**
  - 7: each attempt has its own key, so a retry can't charge twice.
  - 8: every charge outcome shows in the history.
  - 9: a charge run that stopped part way resumes without charging anyone twice.

  These are three separate rules, and each can ship on its own.
- **Capturing direct writes moved up to story 2.** Turning a flag off (t76) depends on that trigger, so it has to land early.
- **Revenue (story 10) now comes before the late-failure, chargeback and refund stories.** Those three are checked through revenue.
- **The epic's unhappy path uses a status change by invoicing, not a price change.** You said in t65 that invoicing only writes `status`, so I changed the wording you picked in t20.

**Choices I made myself; correct any by its line in the design:**
- Within one run, a timeout or 5xx is tried at most 3 times in all, so it stays inside the processor's 24-hour key window.
- The key format: subscription id, charge date and attempt number, separated by colons.
- The names of the new tables, the trigger and the projector's database user.
- During a flag rollout, a new subscription is matched to the test list by its customer id.

I couldn't run the `workflow:feedback` step: it isn't available as a tool in this session, so there's no counts line.

**Open questions**

**t109.** What does a late failure from the processor do?
- Does it set the subscription to past due?
- Does it come off revenue in the Stockholm month it arrives?

I'd pick yes to both, the same as how you count chargebacks. This holds story 11.

**t110.** What does a chargeback do to the subscription's status? My pick: it sets it to past due. This holds story 11.

**t111.** Does a refund show as an entry in the subscription's history? My pick: yes, with the amount and the charge it refunds, because support made it. This holds story 12.

**t112.** How does a finance analyst ask for a month's revenue, and in what form does it come back? My pick: `GET /revenue/{yyyy-mm}`, called with finance's service token, returning CSV with one line per charge and a total line. This holds stories 10, 11 and 12.

Once you answer these four I'll draft stories 10 to 12 in the same file. Please read the rest too; you're the one who will spot what this session missed.

## Turn 6 (owner)

t109: Yes to both: a late failure sets the subscription to past due, and it comes off revenue in the Stockholm month it arrives, the same as chargebacks.

t110: Yes, a chargeback sets the subscription to past due.

t111: Yes, a refund shows in the history with the amount and the charge it refunds.

t112: Finance wants a CSV for a Stockholm month, with one line per charge and a total line. The endpoint and the auth are your call; tell me what you pick and why.

## Turn 7 (session)

All 17 stories are now drafted in `subscription-history-stories.md`. Your t109 to t111 answers are in the design table, and the revenue CSV format is under the shared contracts. Stories 10, 11 and 12 are written in full.

**Endpoint and auth for revenue (t112), which you handed back to me:**
- t114: Revenue is served at `GET /revenue/{yyyy-mm}`. One month is one URL, so finance can fetch any month the same way.
- t115: Callers authenticate with finance's own service token, using the same scheme as the other internal services in t100. That means no new auth mechanism.
- I also picked the CSV's columns: Stockholm date, subscription, kind, signed amount, the plan name at the time of the charge, and the processor's charge reference. Each line can then be traced against the processor's settlement report, which finance already checks.

**What the three new stories cover:**
- **Story 10 (revenue):**
  - A month's lines and its total.
  - An example table with charges at a Stockholm midnight, on both sides of each daylight-saving change. This is the second feature's unhappy path.
  - Declined attempts are not counted.
  - A charge keeps the plan name it was charged under, even after the rename.
- **Story 11:**
  - A late failure or a chargeback is kept in the history and sets the subscription to past due.
  - It comes off revenue in the month it arrives.
  - A webhook the processor sends twice is stored once.
- **Story 12:** a refund shows in the history with its amount and the charge it refunds, and counts in the month it happens.
- **Story 17 (erasure)** now also checks that an erased customer's charge still appears in that month's revenue. That is your point 6, so story 17 now has to wait for story 10.

**t113.** When a charge fails late or is charged back, is the customer charged again? No story in the file does that today. If they should be, it's a new story after 11, and I'd need to know whether it retries the next night the way a decline does.

## Turn 7 (owner)

t113: No. A late failure or chargeback is never charged again automatically. The subscription stays past due until support resolves it with the customer, so no new story is needed. DONE

## Turn 8 (session)

I've recorded t113 in the file, and the file is now complete: `subscription-history-stories.md`, with no questions left open.

- **t113:** a late failure or chargeback is never charged again automatically; the subscription stays past due until support resolves it. This is now in the epic's out-of-scope list and in story 11's out of scope, so no new story was needed.
- **The design:** every decision says who made it, either a strategy step or your answer by thread number. The two agreed exceptions are written out:
  - Direct writes may bypass the projector while the trigger bridges the weeks before invoicing and the dashboard switch (t66, with your reason).
  - The migration script may skip tests and flags, and is checked against the old rows instead (t75).
- **The stories:** 17 of them, in the order to build them. Story 1 is the walking skeleton. The file ends with what can run in parallel and which stories must land one after another.

Nothing in the stories has been built or run yet. The `workflow:feedback` step couldn't be run in this session.

Three things need doing outside the code before parts of this can go live:
- **Alerts:** the alerts from t55 to t58 must be in place before story 2 and story 7 ship.
- **Migration timing:** the migration (story 6) must run only after story 2's trigger is in production.
- **Other teams:** the dashboard team needs notice weeks before the rename (t98). Write access for invoicing and the dashboard is revoked (story 16) only once each has switched to the endpoints.

## Turn 8 (owner)

DONE

