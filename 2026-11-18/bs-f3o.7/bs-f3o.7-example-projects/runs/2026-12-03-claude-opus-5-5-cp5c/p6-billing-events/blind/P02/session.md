# Session P02

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've checked two things. The working directory is empty, so there is no code for me to read yet. The project guidance is loaded. Before anything about design, I need the goal pinned down. Your list has two separate reasons: support seeing what happened, and finance rebuilding a month. So I see two features, each with its own epic in the same file. Items 3 to 8 read as checks and constraints on those two.

**t1.** What does support need, and why? My draft:
> As a support agent, I need every change to a customer's subscription kept, with when it happened and who or what made it, so that I can tell the customer what happened to their subscription.

Options: (a) this sentence; (b) a different reason. For example, support might mainly need it to settle a billing dispute rather than to explain it. I'd pick (a). Which is it?

**t2.** Why does finance rebuild a past month? I need the single reason, because that shapes what "revenue" means here. Options:
- (a) "so that a closed month can be checked or restated when it is questioned (audit)".
- (b) "so that revenue can be reconciled against what the card processor actually settled".
- (c) "so that revenue recognised per month can be reported after the fact".

I'd pick (a). Which is it? And is "revenue" the amounts charged in that month, or the subscription value active in that month (MRR-style)?

**t3.** Erasure (item 6). Do customers get erased by something that exists today, and if so what removes or changes their data? Or is erasure new with this work? I'd treat it as a check on both features: the history has no personal data once a customer is erased, and their amounts still count for finance. It would not be a third epic. Is that right, and what does it do today?

**t4.** Where is the billing service's code? I'd like to read the subscriptions table, the charge job and any existing erasure path before asking you anything they could answer. Options: (a) give me a path; (b) there is no code available and I work from your descriptions. I'd prefer (a).

**t5.** The plan rename (item 5). Is the rename done by this work, or by someone else while it is under way, so that this work only has to survive it? I'd pick the second. Which is it?

**t6.** Out of scope. Do you accept these two lines, or do you want to change them?
- Not this: changing how a subscription's price or next charge date is calculated.
- Not this: new plans, or price changes to existing plans.

**t7 (exit test).** In one sentence, what is true after this ships that is not true today?

## Turn 1 (owner)

t1: (a), that sentence is right.
t2: (a), so a closed month can be checked or restated when questioned. Revenue is the amounts actually charged in that month, and months close in Stockholm time.
t3: Erasure is new with this work; nothing does it today. Yes, treat it as a check on both features, not a third epic. Name, email and card reference must go. Amounts and dates stay under an anonymous id for the books.
t4: (b), there is no code available; work from my descriptions.
t5: The rename is part of this work: Basic becomes Starter, Pro becomes Team, prices unchanged. History must still show what the customer was on.
t6: I accept both lines.
t7: Every change to every subscription, including the 400,000 brought over, is kept and can be read by support and finance, and no customer is charged wrongly or twice along the way.

## Turn 2 (session)

The goal passes the exit test (t7). This work builds code, so the architecture phase will run after this one. Below are the verification decisions: first the ones the rules settle, then questions.

**Epics**, following t1 to t3:
- **E1, history.** As a support agent, I need every change to a customer's subscription kept, with when it happened and who or what made it, so that I can tell the customer what happened to their subscription.
- **E2, revenue.** As a finance analyst, I need the amounts actually charged in any past month rebuilt, so that a closed month can be checked or restated when it is questioned.

Erasure, moving the 400,000 subscriptions over, the rename, keeping invoicing and the dashboard working, and being able to stop are checks on these two. They become stories once slicing starts.

I see three boundaries: the history endpoint (E1), the revenue endpoint (E2), and the charge run (E2). Revenue needs the charges recorded, so the charge run is part of E2.

**Calls**
- t8 (call): The end-to-end tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t9 (call): Unit tests are written in Kotlin with JUnit 5, because the session's pick: Spring's usual test runner.
- t10 (call): Black-box tests run the billing service against a real Postgres, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): The card processor is stubbed over HTTP in black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t12 (call): Postgres runs in Testcontainers and the processor stub is WireMock, because the session's pick: common Spring test tooling.
- t13 (call): Invoicing and the support dashboard are not run in black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t14 (call): Contract tests cover only the processor calls billing makes, because testing__contract#identify-what-you-use.
- t15 (call): No compliance suite, because compliance-test-suites' index skip: one implementation, no stateful double.
- t16 (call): Which charges fall in a month is tested as a computation with the times passed in, because time-in-tests#how-tests-get-times.
- t17 (call): The charge run reads the clock once per run and passes "now" to the due decision, because time-in-tests#clock-in-coordination-only.
- t18 (call): Black-box data is dated far from every month end, because time-in-tests#fixed-times-far-from-boundaries.
- t19 (call): A month is cut in Europe/Stockholm, because t2.
- t20 (call): The month computation is tested at moments that fall in different months in UTC and in Stockholm, because utc-computation#test-east-and-west.
- t21 (call): Deciding events, applying them, the month cut and the due decision are proven in unit tests, because testing#push-tests-down.
- t22 (call): One happy and one unhappy black-box test per boundary, because testing#budget-each-layer.
- t23 (call): Revenue's unhappy test is an erased customer's charge, counted under its anonymous id with no name, email or card reference, because testing__black-box-integration#one-happy-one-unhappy; not a failed charge counted: wrong result ranks lower.
- t24 (call): The charge run's unhappy test is a run retried after the processor accepted a charge but before billing stored the result, and the processor sees one charge, because testing__black-box-integration#one-happy-one-unhappy.
- t25 (call): History is read at `GET /subscriptions/{id}/history`, because the session's pick: one resource per subscription.
- t26 (call): A month's revenue is read at `GET /revenue/{yyyy-MM}`, because the session's pick: the month is the only input.

**Questions**

**t27.** E1's unhappy test. Two failures tie at the top ("data lost or exposed"):
- (a) A change invoicing writes straight into the table is missing from the history.
- (b) An erased customer's history still shows their name, email or card reference.

I'd pick (a): a lost change cannot be recovered later, and t23 already covers erasure. Which one?

**t28.** How do changes reach billing today, and what runs the charges? There's no code to read. My guess: HTTP endpoints for changing plan and cancelling, called by your customer-facing app, and a scheduled job inside billing that charges subscriptions whose next charge date has come. What is it actually?

**t29.** Do you own invoicing and the support dashboard, deployed by the same pipeline, and may this work change them? For each one, what does it write directly to the table, and why? Do they connect to Postgres as their own database roles? I'd like the answer to be yes, yes, and their own roles.

**t30.** What does the support agent do next with each history entry? My pick: they read it to the customer, and nothing more happens in billing.

**t31.** What does finance do next with each charge line in a month, and with the month's total? My pick: they match each line to the processor's payout report by the processor's charge id, and compare the total with the booked figure. Any restatement happens in their own ledger, not in billing.

**t32.** Which time puts a charge in a month? Options: (a) when the processor says it captured the charge; (b) when billing sent it. I'd pick (a). Which one?

**t33.** If the processor's capture time arrives with an offset, should charges keep that offset beside the UTC time? See utc-computation#keep-offset-people-read. I'd pick no: finance reads by the Stockholm month, not by the processor's clock. Do they keep it?

**t34.** Do refunds and chargebacks reduce a month's revenue, or does revenue count only successful charges? I'd pick successful charges only, with refunds as a separate feature. Which one?

**t35.** Is there one currency or several? If several, I'd give a total per currency. Which is it?

**t36.** Do you approve these happy paths? Currency is left out until t35 is answered.

```gherkin
Scenario: a plan change is kept in the subscription's history
  Given subscription S1 on plan Starter at 100.00 a month
  When the customer changes S1 to plan Team
  Then S1's history has an entry "plan changed from Starter to Team"
  And that entry names the customer as who made it

Scenario: a past month's revenue is the charges that succeeded in it
  Given a charge of 100.00 to S1 that succeeded at 2026-03-10T12:00:00Z
  And a charge of 40.00 to S2 that succeeded at 2026-04-10T12:00:00Z
  When finance asks for the revenue of 2026-03
  Then the total is 100.00
  And the month lists one charge: 100.00 to S1

Scenario: a due subscription is charged once
  Given subscription S1 active at 100.00 a month with next charge date 2020-01-15
  When the charge run runs
  Then the card processor received one charge of 100.00 for S1
  And S1's history has an entry "charged 100.00"
```

## Turn 2 (owner)

t27: (a). A change invoicing writes straight into the table must not go missing from the history.

t28: Yes, that's right. Our customer-facing app calls billing's HTTP endpoints to change plan and to cancel. A nightly scheduled job inside billing charges every subscription whose next charge date has come. A charge must never go out twice.

t29: No, two other teams in the company own invoicing and the support dashboard, and they deploy them through their own pipelines. They will change their code if given a few weeks' notice. Invoicing writes status (marking a subscription past due or active again after payment). The dashboard writes plan changes, cancellations and next charge date adjustments that support agents make for customers. Each connects with its own database role.

t30: Yes. They read it to the customer, and nothing more happens in billing.

t31: Yes. They match each line to the processor's payout report by the processor's charge id and compare the total with the booked figure. Any restatement happens in their own ledger. Finance closes each month in Stockholm time.

t32: (a), when the processor says it captured the charge.

t33: No, don't keep the offset.

t34: Successful charges only. Refunds and chargebacks are a separate feature.

t35: That isn't decided yet. Leave it to the session's rules or a later decision.

t36: Approved.

## Turn 3 (session)

Verification is settled (t36), with one exception: E1's unhappy test (t27) depends on t93 below. Before any story is drafted, here are the architecture decisions the rules or your answers settle, followed by the questions that are still open.

**Calls**
- t37 (call): Revenue gives one total per currency, and each charge keeps the currency the processor reported, because the session's pick, owner deferred (t35).
- t38 (call): Invoicing's and the dashboard's expectations of billing's new endpoints run as contract tests in billing, because testing__contract#collect-consumer-contracts.
- t39 (call): A failing contract from either team blocks the billing change, because testing__contract#failing-contract-blocks-change.
- t40 (call): `subscriptions` is a capability that keeps every change and serves the history, because "Every change to a subscription is kept".
- t41 (call): `plans` is a capability that holds each plan's name and price, because "Plans are being renamed".
- t42 (call): `charges` is a capability that charges due subscriptions at the card processor, because "Charges go to a card processor".
- t43 (call): `revenue` is a capability that rebuilds a past month, because "Finance can rebuild the revenue for any past month".
- t44 (call): The card processor's types stay inside the package that talks to it (named in t91), because domain-first-packaging#wrap-external-at-boundary.
- t45 (call): No capability imports another, and a coordinating layer hands captured charges to revenue, because domain-first-packaging#no-sibling-domain-imports.
- t46 (call): The top of the source tree is one directory per capability, because structure-is-intent#tree-shows-boundaries.
- t47 (call): A history entry is exported as `subscriptions.Change`, because domain-first-packaging#exports-extend-package-name; not `subscriptions.SubscriptionEvent`: repeats the package name.
- t48 (call): A month's revenue is exported as `revenue.Month`, because domain-first-packaging#exports-extend-package-name.
- t49 (call): Everything else stays unexported until a caller outside its capability needs it, because intentionally-public#default-unexported.
- t50 (call): Deciding which events a request produces is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t51 (call): Applying an event to current state is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t52 (call): Endpoints, the nightly run, projectors and reactions only coordinate, and they receive their collaborators already set up, because testing__unit#collaborators-received-set-up.
- t53 (call): The shared data are the subscriptions table and the new event table, because boundary-communication#find-shared-data.
- t54 (call): Invoicing and the dashboard move their reads and writes to billing endpoints, because t29.
- t55 (call): Their direct access to the table ends once each has moved, because boundary-communication#remove-back-doors.
- t56 (call): The subscriptions table keeps its columns and their meanings until both teams have moved, because grow-dont-break#add-new-alongside-old.
- t57 (call): Billing tells both teams, ahead of time, the date their direct access ends, because grow-dont-break#announce-major-break.
- t58 (call): Every change is stored as an event in an append-only table in billing's Postgres before anything acts on it, because design-for-replay#act-only-after-stored.
- t59 (call): Billing's own changes reach the subscriptions row only through a projector, because design-for-replay#state-only-from-projectors.
- t60 (call): Each event holds the plan's name as it was at that time, because design-for-replay#fact-not-request-recorded.
- t61 (call): The nightly run stores one "charge due" event per subscription and due date, and the store refuses a second one, because tenets/design-for-replay.md, Terms.
- t62 (call): The charge reaction calls the processor only after "charge due" is stored, because design-for-replay#act-only-after-stored.
- t63 (call): The processor's answer is stored as "charge captured" or "charge declined", with the processor's charge id, amount, currency and capture time, before the next charge date moves, because tenets/design-for-replay.md, Outside work that cannot be undone.
- t64 (call): A reaction that keeps failing raises an alert instead of retrying silently, because tenets/design-for-replay.md, Storing the event is the moment of change.
- t65 (call): Erasure removes stored events only through a "customer erased" tombstone, because design-for-replay#events-unedited-tombstone-removal.
- t66 (call): No general event bus is built; billing writes its own event table and loop, because earned-abstraction#keep-duplication-under-three.
- t67 (call): Every instant is UTC from the point it enters billing, because utc-computation#convert-to-utc-on-entry.
- t68 (call): The capture time is kept without its offset, because t33.
- t69 (call): The next charge date stays a date with no time, because whole/utc-computation.md, MISAPPLICATIONS.
- t70 (call): History, the charge path, the migration, the rename and erasure each ship and roll back on their own, because many-more-much-smaller-steps#shared-rollback-fate.
- t71 (call): Structural moves ship as commits of their own, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t72 (call): Storing subscription changes as events is behind a code-level flag, because flag-your-changes#decide-what-needs-flag.
- t73 (call): The nightly run through stored charge events is behind its own flag, because flag-your-changes#decide-what-needs-flag.
- t74 (call): The history, revenue and erasure endpoints get no flag, because flag-your-changes#decide-what-needs-flag.
- t75 (call): The first flag is named `subscription_changes_as_events`, because flag-your-changes#name-and-classify-flag.
- t76 (call): The second flag is named `charges_from_stored_events`, because flag-your-changes#name-and-classify-flag.
- t77 (call): Both are rollout flags, each with its removal date in the code, because flag-your-changes#name-and-classify-flag.
- t78 (call): Both default to off and are tested both on and off, because flag-your-changes#wire-behind-flag-off.
- t79 (call): Each flag is turned on first for named test subscriptions, then for a growing percentage of subscriptions, because flag-your-changes#activate-progressively.
- t80 (call): Each flag and its off path are removed in a change of their own once the flag is fully on, because flag-your-changes#remove-rollout-flags.
- t81 (call): An alert fires when the projector's checkpoint lags behind the newest event, because dont-fly-blind#no-failure-signals.
- t82 (call): A nightly check alerts on any subscriptions row that differs from what its events give, because dont-fly-blind#no-failure-signals.
- t83 (call): An alert fires when a subscription has two captured charges for one due date, because dont-fly-blind#no-failure-signals.
- t84 (call): An alert fires on "charge due" events still without an answer an hour after the run, because dont-fly-blind#vanity-metrics.
- t85 (call): The feature's reasoning is kept in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.
- t86 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t87 (call): The migration runs as a command of the billing app inside a pod that already runs, because the session's pick: no new deploy path.
- t88 (call): Each epic is cut into the parts the prompt names, the most wanted first, because thin-vertical-slice#one-slice-not-split.
- t89 (call): The rename runs after the 400,000 subscriptions are brought over, because t5.

**Questions**

**t90.** What should the erasure capability be called? See domain-first-packaging#name-for-domain.
- `erasure`: the legal act itself. It may suggest everything is erased, when amounts stay.
- `anonymisation`: stresses what is left. It may suggest data is anonymised in general, not only on request.
- `forgetting`: the right to be forgotten. It reads as informal.
- `privacy`: broad. It may suggest consent and cookie handling too.
- `datasubjectrequests`: the GDPR term. It may suggest access requests too, which are not being built.

I recommend `erasure`. Which name?

**t91.** What should the package that talks to the card processor be called?
- `cardprocessor`: precise about who it talks to. It is long.
- `processor`: short. It could mean any kind of processing.
- `acquirer`: the industry term. It is wrong if your vendor is a gateway.
- `cardpayments`: says what it does. It may suggest it owns the charging rules.

I recommend `cardprocessor`. Which name?

**t92.** When invoicing writes a status, or the dashboard writes a plan, cancellation or date, does either apply rules of its own that billing doesn't apply? My pick: no, they write values billing would accept, so billing is the one owner (boundary-communication#single-owner). Is that right?

**t93.** How should direct writes be kept in the history until the two teams have moved?
- (a) A database trigger on the subscriptions table records every write not made by billing's projector as an event, in the same transaction, naming the database role that wrote it. This keeps t27's promise from day one. It breaks design-for-replay#state-only-from-projectors for the transition period. Because that is an exception, I need your reason in your own words.
- (b) Billing switches to events only after both teams have moved, and their write grants are revoked at the switch. Nothing is broken, but history starts weeks later, and t27's unhappy test becomes "a direct write is refused".

I'd pick (a). Which one, and if (a), what is your reason?

**t94.** What happens when you stop (item 8)? This assumes (a) in t93: with the flag off, billing writes the row in place as it does today, and the trigger records those writes, so the history has no gap and billing reads the same row it always did. Under (b), stopping leaves a gap. It would be filled on restart by bringing the changed rows over again as "state observed" events. I'd pick the no-gap version. Which one?

**t95.** About the card processor:
- Does it accept an idempotency key, and for how long does it remember one?
- Does it answer a charge in the same call, or later by webhook?
- Does it publish an API spec?

My guess: it takes a key and remembers it for at least 24 hours, it answers in the same call, and it publishes a spec. If it takes a key, the key is the "charge due" event's id plus the reaction's name (design-for-replay#outside-effect-once-per-event). What is actually true?

**t96.** If t95 says the answer comes by webhook: what marks a webhook as handled? My pick: billing replies 2xx only after "charge captured" or "charge declined" is stored, and changes nothing at the processor. Which one?

**t97.** Possible losses, for you to accept in your own words:
- (a) A charge record that you or processor support delete at the processor.
- (b) Records the processor itself expires or changes. Does it do that?
- (c) A record that is gone before a rebuild.

Billing stores the charge id, amount, currency and capture time from the processor's answer, and a rebuild never fetches from the processor again. So finance always gets what was stored, even if the processor later changes or drops its record. Do you accept that?

**t98.** Which zone's date does the nightly run use as "today" when checking next charge dates? Options: Europe/Stockholm, UTC, or something else. I'd keep whatever it uses now if you know it, and pick Europe/Stockholm if not. Which zone?

**t99.** Rename in the history. Entries from before the rename keep "Basic". Should each affected subscription also get one entry, "plan renamed from Basic to Starter", at the time of the rename? I'd pick yes. Yes or no?

**t100.** Where do a customer's name, email and card reference live today? Options: in a customers table in billing's database, or somewhere else.

**t101.** Who asks for erasure, and through what? My pick: a support agent in the dashboard, which calls `POST /customers/{id}/erasure` on billing. Who does it?

**t102.** If the customer still has an active subscription when erasure is asked for, should billing (a) refuse until it is cancelled, or (b) cancel it and then erase? I'd pick (a). Which one?

**t103.** Should erasure also delete the stored card at the processor? I'd pick yes. Should it?

**t104.** Can the subscription id serve as the anonymous id once the link to the customer is deleted, or must erasure create a new id? I'd pick the subscription id. Which one?

**t105.** The migration is one-off and quick (item 3). Which usual rules may it skip? My pick:
- It skips the black-box test, unit tests and a flag.
- It still writes a dry-run file of what it will do before doing it, as tenets/design-for-replay.md, Relying on another system, asks.
- It stores one "subscription brought over" event per subscription, each batch in one write.
- A rerun skips subscriptions already brought over.
- It is checked by comparing all 400,000 projected rows with the source rows, with a report of every difference.

Do you agree?

## Turn 3 (owner)

t90: Your call, tell me what you pick and why.

t91: Your call, tell me what you pick and why.

t92: Yes, that's right. Neither team applies rules of its own; they write values billing would accept.

t93: Your call, tell me what you pick and why. What matters to me is that support can see every change to a subscription, including the ones the other teams make. Both teams will change their code if given a few weeks.

t94: When I stop, billing goes back to reading the old row, and no charges are lost. How the history handles that period is your call, tell me what you pick and why.

t95: It takes an idempotency key and remembers it for 24 hours. It answers in the same call, and it publishes an API spec.

t96: Doesn't apply. The processor answers in the same call, not by webhook.

t97: Yes, I accept it. Finance works from what billing stored. As far as I know the processor doesn't expire or change its records, and if it did, billing's stored record still stands.

t98: Europe/Stockholm. That's the zone finance closes the month in.

t99: Yes.

t100: In a customers table in billing's database.

t101: A support agent, through the support dashboard.

t102: (a) Refuse until it is cancelled.

t103: Yes.

t104: Your call, tell me what you pick and why. The requirement is that the name, email and card reference are gone, and that amounts and dates stay for the books under an id nobody can link back to the customer.

t105: Agreed. I accept the script being written without the usual tests, as long as its result is checked against the old rows, and your comparison report does that.

## Turn 4 (session)

I've taken your hand-backs. Where a rule decides the item, the call cites the rule. Otherwise it is my pick, marked as deferred to me.

**Calls**
- t106 (call): The erasure capability is named `erasure`, because the session's pick, owner deferred: it names the legal act requested.
- t107 (call): The processor-facing package is named `cardprocessor`, because the session's pick, owner deferred: it names exactly who it talks to.
- t108 (call): Billing is the one owner of subscription data, because t92.
- t109 (call): Billing switches to events only once both teams write through its endpoints, and their write grants are revoked at the switch, because design-for-replay#state-only-from-projectors; not a trigger on direct writes: breaks that rule.
- t110 (call): Until the switch, billing's new endpoints for invoicing and the dashboard write the row in place as today, because t109.
- t111 (call): E1's unhappy test is invoicing writing straight into the table after the switch: the write is refused and the row and history are unchanged, because t109.
- t112 (call): The idempotency key is the "charge due" event's id plus the reaction's name, because design-for-replay#outside-effect-once-per-event.
- t113 (call): A "charge due" still unanswered 23 hours after its first call is not retried; it goes to a person to check at the processor, because tenets/practicality-beats-purity.md, Robust in proportion to what a failure costs.
- t114 (call): A flag is switched only while the nightly run is not running, because t28.
- t115 (call): The processor contract tests are checked against its published spec, because testing__contract#validate-against-artifact.
- t116 (call): Nothing is acknowledged at the processor, because t96.
- t117 (call): The nightly run takes today's date in Europe/Stockholm, because t98.
- t118 (call): Name, email and card reference stay in the customers table and never go into an event, because the session's pick: then erasure has fewer events to remove.
- t119 (call): Erasure is asked for by a support agent through the dashboard, calling `POST /customers/{id}/erasure`, because t101.
- t120 (call): Erasure is refused while the customer has an active subscription, because t102.
- t121 (call): Erasure deletes the stored card at the processor, because t103.
- t122 (call): Erasure moves the customer's charges to a new random id and keeps no link between the two ids, because the session's pick, owner deferred: subscription ids sit beside names elsewhere.
- t123 (call): The tombstone and the charges stored again under the new id go in one write, because the session's pick: there is never a moment with neither.
- t124 (call): Each renamed subscription gets one entry, "plan renamed from Basic to Starter" or "plan renamed from Pro to Team", because t99.
- t125 (call): The migration skips black-box tests, unit tests and a flag, and is checked by the comparison report, because t105.
- t126 (call): While stopped, billing writes the row in place and runs today's nightly job, because t94.

Why t109: you want support to see every change, including other teams' (t93), and both teams can move within weeks (t29). Waiting for them gives a history with no hole in it. A trigger would give an earlier start, but it breaks a rule. History doesn't exist today, so starting it a few weeks later loses nothing anyone has now.

**Questions**

**t127.** Can billing ask the processor for all charges captured in a period, each with billing's subscription id on it? If so, before a flag goes back on, the charges the old job captured during a stop are fetched and stored as "charge captured". That way a stop costs revenue nothing. I'd expect yes. Can it?

**t128.** History during a stop (t94). My pick: before the flag goes back on, each subscription whose row changed during the stop gets one entry, "changed while history was stopped", with the row's new values and the restart time. What this loses: who made each change during the stop, and when. Do you accept that loss? Please say so in your own words. The alternative avoids the loss: billing's old path also stores each change as an event while stopped. That breaks design-for-replay#state-only-from-projectors, so I would need your reason for it. Which do you choose?

**t129.** What should the output file be called? I'd pick `subscription-history-stories.md` in the working directory.

Once these are answered, I'll draft. The planned slices are:
- **E1:** a plan change through billing kept (walking skeleton), then a cancellation, invoicing's status writes through billing, the dashboard's changes through billing, direct writes refused at the switch, the 400,000 brought over, the rename, and history across a stop.
- **E2:** a due subscription charged once with the processor's answer kept (walking skeleton), then a past month's revenue, and erasure.

## Turn 4 (owner)

t127: Yes. The processor's charge listing can be filtered by capture date, and each charge carries the subscription id we send as metadata. Fetch them before turning the flag back on.

t128: I choose the single "changed while history was stopped" entry. I accept that support won't see who made each change during a stop or exactly when. Stops should be rare and short, so a gap like that is a fair price for keeping the rule.

t129: Yes, put everything in one markdown file, `subscription-history-stories.md`, in the working directory.

## Turn 5 (session)

I've written the design and 15 stories to `subscription-history-stories.md` in the working directory. Every design line says what was decided and who decided it: your answer by its thread number, a cited strategy step, or my pick. Nothing has been filed anywhere else.

The file has two epics:
- **E1, history (10 stories).** It starts with keeping a plan change (the walking skeleton). It then covers cancellations, invoicing's status changes, the dashboard's changes with the agent named, refusing direct writes and then direct reads, bringing the 400,000 over, the rename, and the history across a stop.
- **E2, revenue (5 stories).** It starts with charging once and keeping the processor's answer (the walking skeleton). It then covers the 23-hour cut-off on retries, rebuilding a past month, fetching charges captured during a stop, and erasure.

The list of dependencies and of stories that can run in parallel is at the end of the file.

I couldn't run the `workflow:feedback` check before showing you the stories, because that skill isn't available here. So this message has no counts line from it.

**Calls made while drafting** (rework any of them by number):
- t130 (call): History entries are listed oldest first, because the session's pick: reads as a story.
- t131 (call): Each entry's `at` is UTC with the offset written out, because utc-computation#local-time-only-for-people.
- t132 (call): `by` is `customer`, `invoicing`, `support:<agent id>` or `billing`, because t1.
- t133 (call): A change made through the dashboard names the agent id the dashboard sends, because t1.
- t134 (call): Errors are a status code with `{"error": "<reason>"}`, because the session's pick: one shape for all endpoints.
- t135 (call): The rename, the reconcile and the charge fetch run as billing app commands, because the session's pick: same path as the migration.
- t136 (call): Invoicing sets status at `POST /subscriptions/{id}/status`, because the session's pick: one resource per subscription.
- t137 (call): The dashboard moves a date at `POST /subscriptions/{id}/next-charge-date`, because the session's pick: one resource per subscription.
- t138 (call): Both teams read at `GET /subscriptions/{id}`, because the session's pick: one resource per subscription.
- t139 (call): An erased customer's subscription history answers 404, because t65.
- t140 (call): Test amounts use the currency code XTS, because the session's pick: ISO's code reserved for tests.
- t141 (call): Schema migrations take the next number when they merge, and stories that touch the write path land one at a time, because the session's pick: avoids collisions.
- t142 (call): Fetched charges are matched by the processor's charge id, because the session's pick: processor charge ids are unique.
- t143 (call): Card deletion at the processor is a reaction after the tombstone, recorded as "card deleted", because design-for-replay#act-only-after-stored.
- t144 (call): An erased customer's charges all move to one new id, because t104 ("an id").
- t148 (call): A fetch period is given as Stockholm dates, because t31.

**Questions.** These came up while drafting, and the stories named here leave them out until you answer. They are also listed at the end of the file.

**t145.** What should revenue do for the current month or a future one? (a) Refuse it with 400 "month has not ended", or (b) answer with the charges captured so far? I'd pick (a). This affects E2.3. Which one?

**t146.** Should charges captured before go-live be fetched from the processor, so finance can rebuild months from before the switch? If so, how far back? I'd pick yes, back to the processor's earliest record. This affects E2.4 and E2.3. What do you want?

**t147.** E2.2 hands a charge with no answer after 23 hours to a person. What does that person do next with it? My pick: they look it up at the processor by its idempotency key, then record what they find (captured with its charge id, or never sent) through billing. That would be a new E2 story. What should happen?

**t149.** Please read the stories. Do you approve them as written, or what would you change? You're the one most likely to spot what this session missed.

## Turn 5 (owner)

t145: (a). Refuse with 400 "month has not ended" until the month has closed in Stockholm time.

t146: Yes, fetch them back to the processor's earliest record, so finance can rebuild months from before the switch.

t147: Your pick is right. The person looks the charge up at the processor by its idempotency key, then records through billing either "captured" with its charge id or "never sent". Add it as a new E2 story.

t149: Approved as written, with the t147 story added.

DONE

## Turn 6 (session)

I've updated `subscription-history-stories.md` with your last answers. There is now one story more, 16 in total, and you approved them in t149.

- **E2.3 (t145):** revenue for a month that hasn't closed in Stockholm time is refused with 400 "month has not ended". The scenario checks just before and just after midnight at the end of March, Stockholm time.
- **E2.4 (t146):** running the fetch once from the processor's earliest record up to the switch brings in the charges captured before go-live. That lets finance rebuild months from before the switch.
- **New story E2.6 (t147): "Record what the processor shows for a charge handed to a person."** The person looks the charge up by its idempotency key and records either "captured" with its charge id or "never sent". Billing fetches the amount and capture time from the processor itself rather than taking them from the person. It depends on E2.2, and the outcome endpoint is my pick, `POST /charges/{charge due id}/outcome` (t150).
- **"Late decisions" section:** replaces the list of open threads and records these answers with their thread numbers.

One question came up while I was drafting E2.6, after you had closed the session. It is under "Open decisions for the user" in the file. **Once a charge is recorded as "never sent", is the subscription charged again?** My pick is that the next nightly run sends a new charge, with a new idempotency key, for the same due date. That would need an exception to the rule that stops a second charge for the same subscription and due date. It affects E2.6 and one of E2.1's constraints, so it needs your decision before either is built.

Nothing was filed as beads; everything is in that one file.

## Turn 6 (owner)

Yes, charge it again: the next nightly run sends a new charge for the same due date, because "never sent" means no money moved. The exception applies only when the earlier attempt is recorded as "never sent". A charge that was captured, or whose outcome is still unknown, must still block a second one, so no customer is ever charged twice. How the new key is made is your call.

## Turn 7 (session)

I've recorded your answer as t152 in `subscription-history-stories.md`, and the file has no open decisions left.

- **New story E2.7, "Charge again a charge that was never sent".** It follows E2.6. I made it a separate story because charging again is a second rule, not part of recording the outcome. Its scenarios check three cases:
  - A charge recorded as "never sent" is charged again by the next nightly run, for the same due date, with a new idempotency key.
  - A charge already captured still blocks a second charge for that due date.
  - A charge handed to a person with no outcome stored also still blocks.
- **The rule, stated in E2.1 and E2.7:** billing refuses a second charge for the same subscription and due date unless every earlier attempt for that pair is recorded as "never sent".
- **The new key (t151, my pick):** the new attempt is a new "charge due" event, so its key is that event's id plus the reaction's name, as for every other charge. The processor therefore treats it as a new charge, and nothing extra is needed to build the key.
- **E2.6** now points to E2.7 for charging again, and the dependency list ends with E2.6 then E2.7.
- **Design:** the E2 architecture table has the exception and the key. The "Late decisions" section has t151 and t152, and replaces the open decision.

There are now 17 stories: 10 in E1 and 7 in E2. Nothing was filed outside this file.

## Turn 7 (owner)

DONE

