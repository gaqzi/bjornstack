# Session P02

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before drafting anything I checked the working directory for the service's code. There's no build file or README there, so I have nothing to read yet (t3 below).

## Phase 1: Goal

Your eight wants name two different reasons for one capability (keeping every change):

- **Support** wants to see what happened to a subscription (want 1).
- **Finance** wants to rebuild the revenue for any past month (want 2).

Two reasons make two features. You asked for both, so both stay in this session as separate epics, filed together. Wants 3–8 aren't features of their own. Each one checks the capability: existing data is migrated (3), the services reading the table still work (4), the rename keeps history intact (5), erasure works (6), charges stay correct (7) and the change can be rolled back (8). They'll go into the acceptance and the architecture phase, and that's where I'll ask about them.

Draft sentences:

- **A:** As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.
- **B:** As a finance analyst, I need the billing state of every subscription kept for each past day, so that I can rebuild the revenue for any past month.

**t1:** Which one is this epic, with the other filed beside it? Options: A first or B first. I'd pick A. It's the plainer capability, and B's history can be built on it.

**t2:** Why does finance rebuild a past month: month-end close, audit, restatement or something else? Also, does "revenue" mean the amounts charged to cards, or revenue recognised over the subscription period? The answer sets B's outcome and capability.

**t3:** Where is the code for the subscription billing service? If I can also read the invoicing and support dashboard services, where are they?

**t4:** In one sentence, what will be true after this ships that isn't true today?

**t5:** Here are the out-of-scope lines I'd write for both epics. Should I keep them, strike some or reword them?
- Not changing plan prices or what a plan includes, beyond the rename already under way.
- Not switching card processor.
- Not adding new kinds of subscription, such as usage-based or multi-item.

I've left out any line about changing invoicing or the support dashboard, the migration approach and rollback. Those are architecture questions, so I'll ask about them in that phase.

## Turn 1 (owner)

t1: A first, with B filed beside it.

t2: Month-end close. Finance closes each month in Stockholm time. Revenue means the amounts charged to cards in that month.

t3: The code isn't available in this session. Draft from the prompt and these answers. The invoicing and support dashboard services aren't available either.

t4: Every change to every subscription is kept, so support can see what happened to a subscription and finance can rebuild any past month's charges.

t5: Keep all three as written.

## Turn 2 (session)

The Goal has passed its exit test. This work changes code, so the architecture phase will run. Next is **Phase 2, Verification**: how we'll know each epic works, settled before anything about how to build it. I've read the testing, black-box, contract and time-in-tests strategies, and the calls below are based on them.

**Goal, as it stands**
- **Epic A (this one):** As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.
- **Epic B (filed beside it):** As a finance analyst, I need every charge to a card kept with when it happened, so that I can close any past month on what was charged in it.
- Out of scope for both: the three lines from t5.

**Calls** (each stands on its source; answer with its number to change it)

t6 (call): The black-box tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
t7 (call): The unit tests are Kotlin on JUnit 5, because the session's pick: Spring's default test runner.
t8 (call): The black-box tests run the billing service and a real Postgres, and stub the card processor, because testing__black-box-integration#real-inside-stub-outside.
t9 (call): The consumer contract tests cover only the card processor calls the billing service makes, because testing__contract#identify-what-you-use.
t10 (call): There is no compliance suite, because guidance/index.md, compliance-test-suites.
t11 (call): Every rule that decides on data is proven in unit tests, not through the entry point, because testing#push-tests-down.
t12 (call): The month a charge falls in is unit-tested with the charge time passed in as data, because time-in-tests#how-tests-get-times.
t13 (call): Epic B's unhappy path is an erased customer's charge that must still count in its month, because testing__black-box-integration#one-happy-one-unhappy; not a declined charge counted: wrong result ranks below loss.

**Questions**

**t14:** The code isn't available, so I need two facts from you:
- How does a subscription get changed in the billing service today? For example an HTTP API, and if so which operations: plan change, cancel, pause.
- What triggers a charge? For example a scheduled job inside the service or a Kubernetes CronJob, and does it take a "charge as of" date?

The black-box tests drive whatever you name.

**t15:** Are invoicing and the support dashboard owned by your team and deployed through the same pipeline as billing? If not, the billing service provides them a contract, and contract tests run on its side.

**t16:** Nothing kept today records past charges, so "any past month" has a lower limit. Options:
- (a) Months from the cutover onward.
- (b) Also backfill earlier charges from the card processor's records.

I'd pick (a). If you want (b), it would be its own epic.

**t17:** Do you approve Epic A's happy path?
```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S, active, on plan "Basic" at 99.00 a month
  When S's plan is changed to "Pro" at 199.00 a month
  Then S's history ends with a change from "Basic" at 99.00 to "Pro" at 199.00
  And S is on plan "Pro" at 199.00
```
Entry point: the billing service's HTTP API. Observed: S's history, read through that API.

**t18:** Which failure should be Epic A's one unhappy path? Both of the top two are in the worst class:
- (U1) Invoicing writes S's status straight to the table, and the change is missing from S's history. That's lost data.
- (U2) A support agent reads the history of an erased customer's subscription and sees the customer's personal data. That's exposed data, and it can't be undone once it's seen.

I'd pick U2. U1's shape also depends on the architecture phase's answer about direct writes.

**t19:** Do you approve Epic B's happy path?
```gherkin
Scenario: a past month's charges are rebuilt
  Given subscription S charged 99.00 on 2019-03-15 at 12:00 Stockholm time
  When finance asks for the charges of 2019-03
  Then the month's total is 99.00
  And the month lists S's charge of 99.00
```

**t20:** What does a support agent do next with each history entry? My pick: they read it out to the customer to explain a charge or a status. If they act on it, for example by refunding, the entry has to carry what that action needs.

**t21:** What does a finance analyst do next with each charge listed for a month? My pick: they match it to the card processor's settlement report by the processor's charge reference, so each charge line carries that reference.

**t22:** What does a finance analyst do next with the month's total? My pick: they post it to the ledger as that month's card revenue.

## Turn 2 (owner)

t14: Subscriptions change through the billing service's HTTP API: plan change, cancel, and pause/resume. Charges run nightly from a scheduled job inside the service. It charges every subscription whose next charge date has arrived and takes no "charge as of" date. A charge must never go out twice.

t15: No. Two other teams in the company own invoicing and the support dashboard, and they deploy separately. They will change their code if given a few weeks, so billing provides them a contract.

t16: (a), months from the cutover onward.

t17: Approved. Note that Basic is being renamed Starter and Pro renamed Team, with prices unchanged. The history must still show what the customer was on at the time.

t18: U2.

t19: Approved. Finance closes each month in Stockholm time, so that's the right clock.

t20: Agreed, they read it out to the customer. Refunds aren't driven from the history.

t21: Agreed, they match by the processor's charge reference.

t22: Agreed, they post it to the ledger as that month's card revenue.

## Turn 3 (session)

Verification is settled. I've read the strategies the architecture phase needs. Below are the calls (decisions a rule, the prompt or your answers already settle), then the questions only you can answer. I won't draft any stories until every question is answered.

## Phase 2: remaining calls

t23 (call): Epic B's black-box tests store charge events dated 2019-03-15 before the service starts, because time-in-tests#how-tests-get-times; not driving the nightly job: it has no as-of date.
t24 (call): Billing collects the invoicing and dashboard teams' consumer contracts and runs them in its build, because testing__contract#collect-consumer-contracts.
t25 (call): A failing consumer contract blocks billing's change, because testing__contract#failing-contract-blocks-change.

## Phase 3: Architecture calls

**Capabilities and ownership**
t26 (call): Billing has a capability that keeps every subscription change, because domain-first-packaging#identify-domains.
t27 (call): It is named `subscriptions`, because the prompt calls it "subscription" throughout.
t28 (call): Billing has a capability that charges cards, because domain-first-packaging#identify-domains.
t29 (call): It is named `charges`, because "Charges go to a card processor".
t30 (call): Rebuilding a month's charges is its own capability, because domain-first-packaging#identify-domains.
t31 (call): Erasing a customer is its own capability, because domain-first-packaging#identify-domains.
t32 (call): The capabilities don't import one another, and a coordinating layer mediates between them, because domain-first-packaging#no-sibling-domain-imports.
t33 (call): The card processor's client lives inside `charges` and exposes no processor types, because domain-first-packaging#wrap-external-at-boundary.
t34 (call): The billing service is the single owner of subscription data, because boundary-communication#single-owner.
t35 (call): Invoicing's and the dashboard's direct table access goes, replaced by calls to billing's HTTP API, because boundary-communication#remove-back-doors.
t36 (call): The old `subscriptions` table shape keeps working for both teams until they have moved, because grow-dont-break#deprecate-external-contracts.

**Events and charges**
t37 (call): Every accepted change is stored as an event before state or anything outside changes, because design-for-replay#act-only-after-stored.
t38 (call): Current subscription state is written only by a projector that applies stored events in order, because design-for-replay#state-only-from-projectors.
t39 (call): A stored event is never edited, and erasure removes data only through a tombstone event, because design-for-replay#events-unedited-tombstone-removal.
t40 (call): The nightly run first stores a "charge due" event for each subscription it picks, because design-for-replay#act-only-after-stored.
t41 (call): A charge reaction then calls the processor with that event's id plus the reaction's name as the idempotency key, because design-for-replay#outside-effect-once-per-event.
t42 (call): The reaction stores the outcome event, including the processor's charge reference, before anything else acts on it, because design-for-replay#act-only-after-stored.
t43 (call): The next charge date advances only when the projector applies a "charged" event, because design-for-replay#state-only-from-projectors.
t44 (call): Each plan-change event keeps the plan's name and price as they were at that time, because t17.

**Time**
t45 (call): A charge's month is worked out in Europe/Stockholm, passed in as an input, because t2.
t46 (call): Every instant is stored in UTC, converted where it enters, because utc-computation#convert-to-utc-on-entry.
t47 (call): The next charge date stays a calendar date with no time attached, because utc-computation.md, MISAPPLICATIONS.

**Code shape**
t48 (call): Every decision on data is a pure function, kept apart from the code that calls Postgres or the processor, because compute-or-coordinate#logic-apart-from-collaborators.
t49 (call): Coordinators receive their collaborators already set up, because testing__unit#collaborators-received-set-up.
t50 (call): The event table, projector loop and charge reaction are written for this feature alone, with no general event bus, because earned-abstraction#keep-duplication-under-three.
t51 (call): The processor client turns the processor's errors into billing's own failures, because failure-identity#translate-at-entry.
t52 (call): Kotlin declarations default to `internal` and become public only when an outside caller needs them, because intentionally-public#default-unexported.
t53 (call): The feature's reasoning is kept in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.

**Rollout and signals**
t54 (call): The new history and month-charges endpoints ship without a flag, because flag-your-changes#decide-what-needs-flag.
t55 (call): Moving the charge run onto events sits behind its own code-level flag, off by default, because flag-your-changes#wire-behind-flag-off.
t56 (call): That flag is a rollout flag named `charge_run_from_events`, with its removal condition in code, because flag-your-changes#name-and-classify-flag.
t57 (call): It is turned on for a few subscriptions first and widened while the signals hold, because flag-your-changes#activate-progressively.
t58 (call): It is removed in its own change once fully on, because flag-your-changes#remove-rollout-flags.
t59 (call): Each slice ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
t60 (call): No slice mixes structural and behavioural change, because many-more-much-smaller-steps#mixed-structural-behavioral.
t61 (call): An alert fires when the projector's checkpoint falls behind the newest event, because dont-fly-blind#no-failure-signals; not events processed: that's a vanity metric.
t62 (call): An alert fires when a "charge due" event has no stored outcome by the end of the nightly run, because dont-fly-blind#no-failure-signals.

**Slicing**
t63 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
t64 (call): Epic A is cut into one vertical slice per kind of change, plan change first, because thin-vertical-slice#one-slice-not-split.
t65 (call): Epic B stays one slice, because thin-vertical-slice#one-slice-not-split.

## Questions

**t66: Name for the month-charges capability** (domain-first-packaging#name-for-domain). Which do you pick?
- `revenue`: stresses finance's own word. It misleads if read as recognised revenue, but t2 defines it as amounts charged.
- `cardrevenue`: stresses the "card revenue" you post (t22). It's a compound and reads clumsily.
- `monthclose`: stresses the job. It misleads because billing doesn't close months; finance does.
- `chargeledger`: stresses a record of charges. It misleads because "ledger" suggests accounting entries.

I recommend `revenue`.

**t67: Name for the erasure capability.** Which do you pick?
- `erasure`: stresses the legal act. It may suggest everything is deleted, when charges stay.
- `redaction`: stresses removing personal fields while keeping records. It can read as masking on screen only.
- `privacy`: stresses the law. It's too broad and invites consent and other privacy work.
- `forgetting`: stresses the customer's right. It's vague about what is kept.

I recommend `erasure`.

**t68:** Where does the plan catalogue live, and does a subscription row hold a plan id or the plan's name? How will the rename be applied, and do invoicing or the dashboard compare plan names?

**t69:** Should a subscription's history show the rename as an entry? Options:
- (a) No entry: each entry keeps the name it had at the time, and current state shows the current name.
- (b) A "plan renamed Basic → Starter" entry on every subscription on that plan.

I'd pick (a), because a rename isn't a change to the subscription.

**t70:** How should the other teams' direct writes be kept until they move? Options:
- (a) Move the table aside and put a view with the old name and columns in its place. A trigger on the view stores each write as an event, and the projector applies it. A row read straight after a write may lag behind it briefly.
- (b) Keep the table and add a trigger that records each write as an event in the same transaction. There's no lag, but this breaks design-for-replay#state-only-from-projectors, and that exception would need your agreement.

I'd pick (a). Also: does invoicing or the dashboard read a row back straight after writing it?

**t71:** Do invoicing and the dashboard connect to Postgres with their own database users, so the history can say which service made a change?

**t72:** What should each history entry name as who made the change? I'd pick the source only: billing API, invoicing, support dashboard, nightly charge run or migration, without a named person.

**t73:** Two changes to the same subscription at the same moment. Options:
- (a) The second is refused with a conflict and can be retried.
- (b) The last write wins.

I'd pick (a).

**t74:** Does the card processor accept an idempotency key? Does it report an outcome only in the charge call's response, or also later, for example by webhook? If it sends webhooks, I'd store the outcome event first and acknowledge the webhook only after that.

**t75:** You said a charge must never go out twice. Which rare cases, if any, may be put right by hand? I'd pick: if the processor honours the key, none. If it doesn't, a charge whose call timed out without a confirmed result is held rather than retried, and someone resolves it by hand.

**t76:** Which processor failures are retried? What does the nightly job do today after a decline? I'd pick:
- A decline is recorded and not retried that night, and your existing next-day behaviour stays as it is.
- A timeout or processor error is retried in the same run with the same key. If it still fails, it's left without an outcome, and the alert in t62 fires.

**t77:** Which time decides a charge's month: the processor's charge time, or the time billing records the outcome? I'd pick the processor's time, which is what its settlement report uses.

**t78:** If the processor's charge time arrives with its own UTC offset, should charge entries keep that offset beside the UTC instant (utc-computation#keep-offset-people-read)? I'd pick no, because finance reads every time in Stockholm.

**t79:** How does an erasure request reach billing? Options:
- (a) An HTTP call to billing's API from whoever handles privacy requests.
- (b) A message on another system's topic.

I'd pick (a). If (b), I'll ask next what marks the message as handled.

**t80:** What personal data does billing hold for a subscription? After an erasure, what may stay for finance? I'd pick: keep amount, time, plan and processor charge reference; remove the customer link and any name, email or card details. History entries stay for support with personal fields removed (U2). This is a privacy-law call for you or your legal team.

**t81:** What does "stop the change" turn back? Options:
- (a) The flag in t55 plus a second flag for writes. Off returns billing's API writes and the charge run to updating the state table in place, and history isn't recorded while off. Turning it back on re-runs the migration for the rows changed while it was off.
- (b) Only the charge-run flag in t55. Writes stay events throughout.

I'd pick (a), because it stops everything new while billing stays correct.

**t82:** You want the one-off migration written quickly. Which of the usual rules may it skip?

I'd pick: skip unit tests and the pure-function split, and check it instead by comparing every migrated row with its original field by field before committing. Keep three things:
- One "brought over" event per subscription.
- Safe to run again.
- Run in one transaction with the table swap from t70, outside the nightly charge window.

How long may invoicing's and the dashboard's writes wait during that swap?

## Turn 3 (owner)

t66: Your call, tell me what you pick and why.
t67: Your call, tell me what you pick and why.
t68: Basic becomes Starter and Pro becomes Team, with prices unchanged. Invoicing prints the plan name on invoices and the dashboard shows it, but neither makes decisions based on it. Where the catalogue lives and whether the row holds an id or a name is your call; tell me what you pick and why.
t69: (a), no rename entry.
t70: Your call on how; tell me what you pick and why. The dashboard reloads the row right after a support edit. Invoicing doesn't read back. Both teams will change their code if given a few weeks.
t71: Yes, each has its own database user.
t72: The source only, as you propose.
t73: (a), refuse with a conflict that can be retried.
t74: Yes, it accepts an idempotency key. It reports the outcome in the response and also later by webhook.
t75: None. A charge must never go out twice. A timed-out charge with no confirmed result is held and resolved by hand.
t76: As you propose. Today a decline is retried the next night, up to three times, and then the subscription goes past due. Keep that.
t77: The processor's charge time.
t78: No; finance closes each month in Stockholm time.
t79: (a), an HTTP call.
t80: The customer's name, email and card reference must go. Amounts, dates, plan and processor charge reference stay for the books, under an anonymous id.
t81: Stopping must put billing back on reading the old row, with no lost charges. The flag mechanics are your call; tell me what you pick and why.
t82: It may skip the usual tests as long as its result is checked against every old row. Any other rules it skips are your call. Writes may wait up to five minutes, outside the nightly charge window.

## Turn 4 (session)

Here are my picks for the items you handed back, with reasons. The webhooks you told me about in t74 raise four new questions, at the end. I still haven't drafted any stories.

## Picks for the items you handed back, plus the calls they lead to

**Names (t66, t67)**
t83 (call): The month-charges capability is `revenue`, because the session's pick, owner deferred: finance's own word, as defined in t2.
t84 (call): The erasure capability is `erasure`, because the session's pick, owner deferred: it names the act the customer asks for.

**Plans (t68)**
t85 (call): Billing has a plan catalogue capability, because domain-first-packaging#identify-domains.
t86 (call): It is named `plans`, because "Plans are being renamed".
t87 (call): The catalogue lives in billing, because the session's pick, owner deferred: billing already prices every charge.
t88 (call): Each subscription holds a stable plan id, not the plan's name, because the session's pick, owner deferred: a rename then touches one row.
t89 (call): A rename is one "plan renamed" event in the catalogue, with no entry on any subscription, because t69.
t90 (call): The old table's `plan` column shows the plan's current name, because t68 says invoicing and the dashboard only print it.

**Direct writes (t70)**
t91 (call): The old `subscriptions` table becomes an updatable view over the state rows, and a trigger on the view stores each write as an event, because design-for-replay#state-only-from-projectors.
t92 (call): The projector is woken by Postgres NOTIFY whenever an event is stored, because the session's pick, owner deferred: it keeps the dashboard's reload lag short.
t93 (call): Billing's API answers a change only after the projector's checkpoint has passed that change's event, because design-for-replay.md, Terms.
t94 (call): Each event written through the view names its source by the database user that wrote it, because t71.

One consequence to know about: until the dashboard moves to the API, a reload made within milliseconds of an edit can show the row from before the edit. Once it's on the API, t93 removes that.

**Stopping (t81)**
t95 (call): Stopping the event path is a tested reverse migration that puts the plain `subscriptions` table back from the state rows, because the session's pick, owner deferred: one switch covers every writer.
t96 (call): Restarting re-runs the bring-over, which stores one event for each row that changed while stopped and is safe to run again, because the session's pick, owner deferred: history resumes from the real rows.
t97 (call): `charge_run_from_events` is read once at the start of each nightly run, because the session's pick, owner deferred: no run mixes the two paths.
t98 (call): With the flag off, the old job skips any subscription that has an unresolved charge from the new path, because t75.

**Charges and erasure (t74–t80)**
t99 (call): A held charge is settled by its webhook outcome when one arrives, because t75 holds only charges with no confirmed result.
t100 (call): A webhook whose outcome is already stored stores nothing new, because design-for-replay#outside-effect-once-per-event.
t101 (call): The processor client reports two failures, declined and unavailable, because failure-identity#give-failure-identity.
t102 (call): A decline is retried on the next three nightly runs and then the subscription goes past due, because t76.
t103 (call): A charge's month is its processor charge time, read in Stockholm time, because t77.
t104 (call): No UTC offset is kept beside charge times, because t78.
t105 (call): An erasure stores a tombstone that removes the name, email and card reference and puts an anonymous id in place of the customer, because t80.
t106 (call): Amounts, dates, plan and processor charge reference stay after an erasure, because t80.

**Migration (t82)**
t107 (call): The bring-over skips the usual tests and is checked field by field against every old row, because t82.
t108 (call): It also skips the pure-function split, because the session's pick, owner deferred: it's one-off code, checked by its result.
t109 (call): It still stores one "brought over" event per subscription, in the same transaction as the view swap, because design-for-replay#act-only-after-stored.
t110 (call): It runs outside the nightly charge window and holds writers for at most five minutes, because t82.
t111 (call): Slice 1 brings the existing subscriptions over so each one has a history, and plan change is slice 2, because t109 means no change can be kept until its subscription has events. This reworks t64.

**What each package exports**
Each of these names adds a word to its package name rather than repeating it:
t112 (call): `subscriptions.Event` and `subscriptions.History`, because domain-first-packaging#exports-extend-package-name.
t113 (call): `charges.Outcome`, because domain-first-packaging#exports-extend-package-name.
t114 (call): `revenue.Month`, because domain-first-packaging#exports-extend-package-name.
t115 (call): `erasure.Tombstone`, because domain-first-packaging#exports-extend-package-name.
t116 (call): `plans.Catalogue`, because domain-first-packaging#exports-extend-package-name.
t117 (call): The history and month endpoints use billing's existing API authentication, because the session's pick: no new mechanism needed.

## New questions

**t118:** What should mark a processor webhook as handled? I'd pick: billing answers it with success only after its outcome event is stored, or after finding that event already stored.

**t119:** Each webhook's outcome event keeps the processor's whole result. That means:
- Nothing deleted at the processor removes it.
- The processor's retention doesn't matter.
- A rebuild never fetches anything from the processor again.

The one loss left: if the processor gives up delivering a webhook for a charge whose response was also lost, that charge stays held until someone resolves it by hand. Do you accept that? Please say so in your own words.

**t120:** Does the processor sign its webhooks? If it does, billing refuses any webhook whose signature fails.

**t121:** While `charge_run_from_events` is off, how are the old job's charges kept for finance? Options:
- (a) The old job stores each outcome as an event right after the processor call, in the same transaction that advances the next charge date. This breaks design-for-replay#act-only-after-stored on the rollback path only. Practicality-beats-purity needs your agreement and your reason for that.
- (b) The old job stays unchanged. Months with the flag off are then missing those charges, and finance fills them in from the processor's report.

I'd pick (a).

**t122:** How is a new subscription created today, and by which service or caller? Creating one is a change, so its history has to start there.

## Turn 4 (owner)

t118: Your call, tell me what you pick and why.

t119: Yes, I accept it. If a charge's response was lost and the processor also stops retrying the webhook, that charge stays held until support resolves it by hand. That is rare enough, and holding is better than risking a double charge.

t120: Yes, the processor signs its webhooks with a shared secret. Refuse any webhook whose signature fails.

t121: (a). Finance has to be able to rebuild every month, including months when we've rolled back. The old path only runs during a rollback, so the one exception is limited and worth it. Patching months by hand from the processor's report is exactly what I'm trying to get rid of.

t122: Only billing creates subscriptions today, through its signup API. The web checkout calls that API. Invoicing and the dashboard never create them.

## Turn 5 (session)

The architecture phase is complete apart from the two erasure questions below. Your answer to t122 also changes how slice 1 is cut.

## Calls

t123 (call): A processor webhook is answered with success only after its outcome event is stored, or found already stored, because design-for-replay#act-only-after-stored. I settled your t118 handback from that rule, because it decides the order.
t124 (call): A webhook whose signature fails against the shared secret is refused and stores nothing, because t120.
t125 (call): With `charge_run_from_events` off, the old job stores each outcome as an event right after the processor call, in the same transaction that advances the next charge date, because t121.

The design will record t125 as your decision. It breaks design-for-replay#act-only-after-stored on the rollback path only. Your reason, in your words: "Finance has to be able to rebuild every month, including months when we've rolled back … Patching months by hand from the processor's report is exactly what I'm trying to get rid of."

t126 (call): A signup through billing's API stores a "subscription created" event, and that event starts the subscription's history, because t122.
t127 (call): A change refused for conflict (t73) is answered with HTTP 409 naming the subscription, because failure-identity#give-failure-identity.
t128 (call): An alert fires for each charge held without a confirmed result, because dont-fly-blind#no-failure-signals.
t129 (call): The top-level packages are `subscriptions`, `charges`, `revenue`, `erasure` and `plans`, because structure-is-intent#tree-shows-boundaries.
t130 (call): In black-box tests, the nightly run is started through its existing schedule setting, because the session's pick: the job has no other trigger.
t131 (call): Charge black-box tests use subscriptions whose next charge date is 2019-03-15, with the real clock, because time-in-tests#fixed-times-far-from-boundaries.
t132 (call): Epic A's slice 1 is cut by layer into 1a and 1b, because thin-vertical-slice#one-slice-not-split; this reworks t111.

The size reason for t132 goes on its own line in the design. Slice 1 uncut would be about 600 changed lines (event table, projector, history endpoint, view swap with its trigger, bring-over), against about 250 for code that touches money. 1a is horizontal: the event store, the projector and the history read, with nothing writing events yet. 1b is vertical: the bring-over and the view swap, after which every existing subscription has a history and every write through the old table is kept.

t133 (call): The rest of Epic A is one vertical slice per part, because thin-vertical-slice#one-slice-not-split.

The order, on its own line in the design:
1. Plan change.
2. Cancel.
3. Pause/resume.
4. Signup.
5. Nightly charge run on events.
6. Webhook outcomes.
7. The old charge path recording outcomes while the flag is off.
8. Plan rename.
9. Erasure.
10. Stopping and restarting the event path.

Epic B stays one slice (t65). It depends on the charge-run and erasure slices.

## Questions

**t134:** A customer asks to be erased while their subscription is active, or while one of their charges is held. What happens? Options:
- (a) The erasure cancels the subscription first and then stores the tombstone. A held charge stays held under the anonymous id until support resolves it.
- (b) Billing refuses the erasure until the subscription is cancelled and nothing is held.

I'd pick (a). (b) puts the customer's legal request behind billing's own state.

**t135:** What does whoever sends the erasure request do next with billing's answer? I'd pick: they mark the customer's privacy case as done, so the answer says the customer was erased and when.

**t136:** What should the file be called? I'd pick `docs/subscription-history.md`. Once you answer, I'll write the epics, design and stories there and ask you to review them before I call them final.

## Turn 5 (owner)

t134: (a). The erasure cancels the subscription first, then stores the tombstone. A held charge stays held under the anonymous id until support resolves it. A legal request can't wait on billing's state, and the amounts and dates have to stay for the books anyway.

t135: Yes. They mark the customer's privacy case as done, so the answer should say the customer was erased and when.

t136: Put everything in one markdown file. The name is your call; tell me what you pick and why.

## Turn 6 (session)

I've written the draft to **`subscription-history.md`** in the working directory (t137). It holds both epics with their verification, one design table that gives each decision and who decided it, 13 stories and the dependency summary. I couldn't load the workflow:feedback skill in this session, so there's no feedback counts line.

## Calls made while drafting

t137 (call): The file is `subscription-history.md`, because the session's pick, owner deferred: it names the feature both epics serve.
t138 (call): Events hold the customer's anonymous id, never the customer id, name, email or card reference, because design-for-replay#events-unedited-tombstone-removal; this way an erasure never has to edit an event.
t139 (call): The history response shows the customer's name and email until they're erased, because the session's pick: support needs to know whose subscription it is.
t140 (call): History is read at `GET /subscriptions/{id}/history`, because the session's pick: it sits beside the existing resource.
t141 (call): A month's charges are read at `GET /revenue/{yyyy-MM}`, because the session's pick: it matches the capability name.
t142 (call): Erasure is requested at `POST /customers/{id}/erasure`, because the session's pick: the request is about the customer.
t143 (call): An `Unavailable` charge is retried twice more in the same run with the same key, because the session's pick: covers brief processor outages.
t144 (call): Timeouts, connection errors, HTTP 5xx and 429 count as `Unavailable`, and every decline code counts as `Declined`, because t76.
t145 (call): Outcome events from the old job change no state, because t121: the old job advances the next charge date itself.
t146 (call): A rename is applied by a migration step that stores "plan renamed" events, because the session's pick: two renames, no screen needed.
t147 (call): The Basic→Starter and Pro→Team renames wait until the rename story has landed, because t69.
t148 (call): Black-box tests run Postgres in Testcontainers and stub the processor with WireMock, because the session's pick: standard Spring test tooling.
t149 (call): Schema changes go through the service's existing migration tool, in dependency order, because the session's pick: no second tool.

## Things to know before you review

- **Plan rename timing (t147):** if the rename is applied with today's code after slice 1b lands, every subscription gets a "changed through table" entry. That contradicts t69. Hold the rename until the rename story ships.
- **Slice 1b** carries the most risk: the view swap, the capturing trigger and the bring-over, all in one transaction. It goes first because of t109.
- **Dependencies:** after slice 1b there are two lanes, the API write path and the charge path. Within a lane the stories are serial, because they share the projector.

## Questions

**t150:** What should `GET /revenue/{month}` answer for a month before the cutover? And what about the cutover month itself, which only holds charges from the cutover onward? Options:
- (a) Refuse a month that ends before the cutover with a reason naming the cutover date. For the cutover month, say that it starts at the cutover instant.
- (b) Return whatever is stored, with no mark.

I'd pick (a). Under (b) finance could post a zero or partial total without knowing it. The month story has a placeholder note waiting on this.

**t151:** Please review `subscription-history.md`. Do you approve the stories as written, or which should change? Answer with a thread number or a story title.

## Turn 6 (owner)

t150: (a). Refuse months that end before the cutover, naming the cutover date, and mark the cutover month as starting at the cutover instant. Month boundaries are in Stockholm time, because that's how finance closes.

t151: Approved as written. Hold the Basic→Starter and Pro→Team renames until the rename story ships, as you noted.

DONE

## Turn 7 (session)

The design and stories are final in `subscription-history.md`, with your t150 answer added. The month story now opens with a Background saying where the history starts (2019-01-10T09:00:00Z in the tests). It has a new table of examples:
- A month that ends before the cutover gets a 422 that names the cutover instant.
- The cutover month starts at the cutover instant.
- A full month starts at its Stockholm start.

The shared contract for `GET /revenue/{yyyy-MM}` now includes `startsAt` and that 422.

Three new decisions are in the design table:

t150: A month that ends before the cutover is refused and names the cutover. The cutover month is marked as starting at the cutover instant, and month boundaries are in Stockholm time. Decided by you.
t152 (call): The cutover instant is when the one-off bring-over first commits, because the session's pick: that's the moment history starts.
t153 (call): A refused month returns 422 with `{"error": "before-cutover", "cutover": <UTC instant>}`, because the session's pick: the request is valid, the data isn't there.

Two things to keep in mind:
- **Rename hold:** the Basic→Starter and Pro→Team renames stay held until "Keep what a customer was on through a plan rename" ships. That's in the design (t147), and the rename story ships those rename steps without running them.
- **Not checked against code:** the code wasn't available, so no story has been compared with the real service yet. The first implementer to open the code should check the existing signup, plan change, cancel and pause/resume operations, the nightly job's schedule setting, and where the customer's name, email and card reference are stored.

## Turn 7 (owner)

DONE

