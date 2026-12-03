# Session P01

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm in the Goal phase, so I'm not asking about design yet. One thing first: I can't find the service's code. The working directory has nothing I can open, and I can't list its contents. Later phases need the code to settle what it can, such as the entry points and who writes the subscriptions table.

**t1.** Where is the code for the billing service? If invoicing and the support dashboard are in other repos, where are those? If I can't read any of them, I'll ask you the facts the code would have answered.

**t2.** Your list has two different reasons. Support wants to see what happened to a subscription (item 1). Finance wants to rebuild a past month's revenue (item 2). One goal sentence keeps one reason; the other becomes a second feature built on the same history. My pick is to keep support's reason:

> As a support agent, I need every change to a subscription kept, so that I can tell a customer what happened to their subscription.

Under this sentence, items 3–8 are mostly checks on that history:
- the migration, rename, erasure and rollback make sure it stays complete and correct;
- the charge and direct-writer items keep it from breaking billing.

Finance's revenue rebuild would get its own sentence after this one. Do you keep support's reason or finance's? Or do you have a different reason why the history must exist?

**t3.** Is the support agent the right actor? Or is it someone else, such as a support lead handling a dispute, or the customer through support?

**t4.** Some subscriptions changed before the history exists. What should support see for those 400,000? My pick is that their history starts at the migration, with one entry showing their state on that day, and nothing before it is rebuilt. Another option is rebuilding past changes from other sources, such as invoices or processor records.

**t5 (exit test).** In one sentence, what will be true after this ships that isn't true today?

## Turn 1 (owner)

t1: You won't get access to the code for billing, invoicing or the support dashboard in this session; ask me the facts the code would have answered and I'll give them to you.

t2: Keep support's reason as the goal sentence; finance's revenue rebuild comes next as its own sentence on the same history.

t3: Yes, the support agent answering a customer's question is the actor.

t4: History starts at the migration with one entry showing each subscription's state that day; nothing before it is rebuilt.

t5: After this ships, support can see every change made to any subscription from the migration onward, where today they only see its current state.

## Turn 2 (session)

The goal is settled:

> As a support agent answering a customer's question, I need every change to a subscription kept, so that I can tell the customer what happened to it.

**Exit test (t5):** "support can see every change made to any subscription from the migration onward, where today they only see its current state."

Finance's revenue rebuild is the next feature, built on the same history.

This work changes code, so the architecture phase will run after verification. Verification comes first, and it needs facts I would normally read from the code.

**Calls** (correct any of them by its number):

- t6 (call): The tests that drive the entry point are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t7 (call): Billing's own Postgres runs for real in the black-box tests and the card processor is stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): Contract tests on the card processor cover only the calls billing makes to it, because testing__contract#identify-what-you-use.
- t9 (call): No shared compliance suite, because guidance/index.md, compliance-test-suites "Skip when"; the processor stub only records calls.
- t10 (call): Unit tests are Kotlin on JUnit 5, because the session's pick: the standard JVM test runner.

**Questions:**

**t11.** Here are the lines I'd put out of scope for this feature. Which of them stand?
- History before the migration (t4).
- Any change to how plans are priced or what a customer is charged.
- Finance's revenue rebuild, which is the next feature in the same file.

**t12.** Through which entry points does a subscription change in the billing service today? My guess:
- an HTTP API (who calls it?);
- a scheduled job that charges the card and moves the next charge date forward;
- possibly callbacks from the card processor;
- direct SQL writes from invoicing and the support dashboard.

Please correct it and name the endpoints.

**t13.** Who owns and deploys invoicing and the support dashboard? Your team on billing's deploy pipeline, or other teams? This decides whether billing can require them to change and whether they need provider-side contract tests.

**t14.** What does each history entry show the support agent? My pick:
- when the change happened;
- each changed field, with its old and new value (plan, price, status, next charge date);
- which system made the change: billing API, charge job, invoicing or support dashboard.

Should it also name the person who made the change, such as the agent in the dashboard? Do the dashboard's direct writes carry that today?

**t15.** What does the support agent do with a history entry next? My guess: they read it to the customer to explain a charge or a status change. When an entry shows a wrong change, they ask someone to correct it or refund it, and that would be a separate feature. Is that right? Is there anything else they do with it?

**t16.** The black-box tests get one main failure case for this feature. Two failures tie for the top:
- **Lost history:** a change reaches a subscription but never appears in its history. The likeliest cause is invoicing or the dashboard writing the table directly. Support then tells the customer something false.
- **Exposed data:** a customer who was erased still has personal data showing in the history.

My pick is lost history, because it is the failure this feature exists to prevent. Erasure gets its own story and its own test. Which do you pick?

## Turn 2 (owner)

t6–t10: all calls stand.

t11: All three stand. The plan rename (Basic becomes Starter, Pro becomes Team, prices unchanged) is in scope, but it is a rename, not a pricing change.

t12: Your guess is right on all four:
- **HTTP API:** called by our customer web app and the signup flow. Endpoints: create subscription, change plan, cancel, pause/resume.
- **Nightly charge job:** charges the card and moves the next charge date forward. A charge must never go out twice.
- **Card processor callbacks:** declines, refunds and chargebacks, which change the status.
- **Direct SQL:** writes from invoicing and the support dashboard.

t13: Two other teams in the company own and deploy them on their own pipelines. They will change their code if given a few weeks, so billing can require it.

t14: Your pick stands. Also name the person when known, such as the dashboard agent. The dashboard's direct writes don't carry that today, so it starts when they move off direct writes.

t15: Right. Beyond reading it to the customer, they escalate wrong changes to finance for a refund or correction. That is a separate feature.

t16: Lost history.

## Turn 3 (session)

The answers are recorded. Support's next steps are reading the entry to the customer and escalating wrong changes to finance (t15). The escalation is a separate feature, so it goes in the out-of-scope list.

**Calls:**

- t17 (call): Support reads a subscription's history through a billing HTTP endpoint that the support dashboard calls, because boundary-communication#explicit-contract; not a history table the dashboard reads: that is another back door.
- t18 (call): The black-box pair checks the order and the fields of the entries, not their times, because time-in-tests#fixed-times-far-from-boundaries.

**Happy path draft:**

```gherkin
Scenario: a plan change shows in the subscription's history
  Given subscription S created through the API on plan Starter
  When the customer changes S to plan Team through the API
  Then S's history has 2 entries, oldest first
  And the second entry shows plan changed from Starter to Team, made by billing-api
```

This test drives the API's create and change-plan endpoints and the new history endpoint. It runs against the real Postgres, with the card processor stubbed.

**Questions:**

**t19.** Do you approve this happy path as the feature's definition of done?

**t20.** Invoicing and the dashboard write the table directly. Which Postgres users do they connect as: each its own user, or one user shared with billing? The failure test you picked in t16 checks that a direct write appears in the history marked as made by invoicing. The history can only tell who made a direct write if each service connects as its own user, so I'll draft that test once you've answered.

## Turn 3 (owner)

t19: Yes, approved as the definition of done.

t20: Today both connect as the same Postgres user as billing. The invoicing and dashboard teams can switch to their own users if given a few weeks, so plan for that.

## Turn 4 (session)

The happy path is approved. Verification is settled except the failure test below (t60). The architecture phase comes next, and I draft no stories until every question in it is answered.

**Calls**, each with its source. Correct any by its number.

*Ownership and the other teams*
- t21 (call): Once invoicing and the dashboard use billing's API for what they read and write, their own database users lose access to the subscriptions table, because boundary-communication#remove-back-doors.
- t22 (call): Billing's subscriptions capability owns subscription data and is the only part that accepts changes to it, because boundary-communication#single-owner.
- t23 (call): The new endpoints for invoicing and the dashboard are added alongside the table, which keeps working until each has moved, because grow-dont-break#grow-then-prune-internal.

*Capabilities*
- t24 (call): Billing owns a capability named subscriptions, because the prompt says "Every change to a subscription".
- t25 (call): Billing owns a capability named plans, because the prompt says "Plans are being renamed".
- t26 (call): Billing owns a capability named charges, because the prompt says "Charges go to a card processor".
- t27 (call): Billing owns a capability named revenue, because the prompt says "rebuild the revenue for any past month".
- t28 (call): A subscription's history is its stored events read in order, kept inside subscriptions, because design-for-replay.md, Terms ("Truth").
- t35 (call): Charges reacts to stored subscription events through a coordinating layer and never imports subscriptions, because domain-first-packaging#no-sibling-domain-imports.
- t37 (call): Each capability exports only what the HTTP layer or the coordinator calls, because intentionally-public#default-unexported.

*How a change is stored*
- t29 (call): Every change to a subscription is stored first as an event in an append-only Postgres table, because design-for-replay#state-as-only-record.
- t30 (call): The subscriptions table becomes current state, written only by a projector and keeping its columns, because design-for-replay#state-only-from-projectors.
- t31 (call): Billing stores the event before anything acts on it, because design-for-replay#act-only-after-stored.
- t32 (call): After the event is stored, the projector writes the subscriptions row, because design-for-replay#state-only-from-projectors.
- t33 (call): The API responds once the projector has applied the event, because design-for-replay.md, Terms ("Lag").
- t34 (call): Deciding events from a request and applying an event to a row are pure functions, and storing, projecting and calling the processor are coordinators, because compute-or-coordinate#logic-apart-from-collaborators.
- t36 (call): The feature writes its own event table and projector loop rather than a general event bus, because design-for-replay.md, Cross-references ("Earned Abstraction").
- t38 (call): The projector runs inside billing's existing Spring service, because the session's pick: no new deploy path.

*Migration, people, times and erasure*
- t40 (call): Each subscription's first event is "migrated", holding its row as it was that day, because t4.
- t41 (call): The store refuses a second "migrated" event for the same subscription, because design-for-replay.md, Terms ("Unique values").
- t42 (call): A write to a subscription that has no "migrated" event first stores one from its current row, because the session's pick: script and live writes agree.
- t43 (call): Instants are stored in UTC and shown to support in the viewer's zone, because utc-computation#local-time-only-for-people.
- t44 (call): A history entry names the person when the caller passes one, because t14.
- t59 (call): Erasure removes stored events only through a tombstone event, because design-for-replay#events-unedited-tombstone-removal.

*Delivery, flags and signals*
- t45 (call): Each slice ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t46 (call): No story mixes structural and behavioural change, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t47 (call): The history endpoint and the new endpoints for invoicing and the dashboard ship without a flag, because flag-your-changes#decide-what-needs-flag.
- t48 (call): Moving billing's writes to events and the projector sits behind one rollout flag, because flag-your-changes#decide-what-needs-flag.
- t49 (call): The flag is named `subscriptions_event_sourced`, because flag-your-changes#name-and-classify-flag.
- t50 (call): The flag widens by share of subscriptions, because flag-your-changes#activate-progressively.
- t51 (call): The flag and the old in-place write path are removed in their own change once the flag is fully on, because flag-your-changes#remove-rollout-flags.
- t52 (call): An alert fires when the projector's checkpoint falls behind the newest event, because dont-fly-blind#no-failure-signals.
- t53 (call): An alert fires when a subscription's row differs from its events replayed, because dont-fly-blind#no-failure-signals.
- t54 (call): An alert fires on more than one successful charge for one subscription and charge date, because dont-fly-blind#no-failure-signals.
- t55 (call): An alert fires on any write to the subscriptions table that is refused, because dont-fly-blind#no-failure-signals.
- t56 (call): No signal only counts events stored or requests served, because dont-fly-blind#vanity-metrics.
- t57 (call): The feature's reasoning is kept once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t39 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t58 (call): The feature is cut by part, support's history first, and every slice is vertical, because thin-vertical-slice#one-slice-not-split.

---

**Questions** (each needs an answer):

**t60.** Do you approve this failure test? It describes the end state, after t21 has removed the other services' access.
```gherkin
Scenario: a direct write that would bypass the history is refused
  Given subscription S created through the API on plan Starter
  When invoicing sets S's status to paused by writing the subscriptions table directly
  Then the write is refused
  And S's history has 1 entry
```

**t61.** What does invoicing write to the subscriptions table, and why? Same question for the support dashboard. Does either enforce a rule billing doesn't, such as allowing a status billing would refuse? The answer shapes the endpoints in t23.

**t62.** Does the card processor accept an idempotency key on a charge, so that a retried call returns the first call's result? This decides how the "never charged twice" rule is built.

**t63.** For processor callbacks (declines, refunds, chargebacks), what marks one as handled? My pick is billing's 2xx response, sent only after the callback's event is stored.

**t64.** Can billing fetch each callback, or the charge or refund it reports, from the processor's API by its id, for as long as billing might need it? My pick is that the event keeps the fields billing uses (amount, reason, the processor's ids) rather than relying on fetching it again, because a callback is gone once billing has answered it.

**t65.** These losses come with relying on the processor for callback data. Please accept or reject each in your own words:
- (a) a record you or the processor's staff delete there;
- (b) a record the processor removes or changes on its own. Does it have a retention limit?
- (c) a record that is gone before billing rebuilds something that needs it.

**t66.** Callback times may arrive with the processor's own UTC offset (utc-computation#keep-offset-people-read). Does the history keep that offset beside the UTC time? My pick is no, since no one reads these times by the processor's clock.

**t67.** Which zone decides "today" for the nightly charge job, meaning which subscriptions are due?

**t68.** Which zone decides which month a charge or refund falls in for finance? UTC, or the zone your books are kept in? If the latter, please name it.

**t69.** What personal data about a customer does billing hold: name, email, a card token, or only a customer id whose link to the person lives in another service? What must erasure remove, and what must finance keep (amounts, dates, plan)? My pick:
- billing's events hold only an opaque customer id;
- erasure stores a tombstone that removes any events carrying personal data and replaces the customer id with a new one that no longer links to the person;
- amounts, dates and plans stay.

Your legal view decides this.

**t70.** What do we call the capability that carries out an erasure request?
- **erasure:** matches the legal term. Misleading because it suggests everything is wiped, when finance keeps amounts.
- **anonymisation:** stresses what finance keeps. Misleading because it is legally weaker and could read as reversible.
- **forgetting:** echoes "right to be forgotten". Informal.
- **privacy-requests:** broad. Misleading because it suggests data access and export requests, which are out of scope.
- **redaction:** stresses removing fields. Misleading because it suggests blacking text out rather than deleting it.

I recommend **erasure** (domain-first-packaging#name-for-domain).

**t71.** What do we call the package that wraps the card processor (domain-first-packaging#wrap-external-at-boundary)?
- **cardpayments:** says what it does. Misleading because it could suggest a customer-facing payment page.
- **payments:** a business noun. Misleading because it overlaps charges and suggests payouts.
- **processor:** short. Misleading because it is easily confused with event processors in code.
- **acquiring:** an industry term. Wrong if your processor isn't also the acquirer.

I recommend **cardpayments** (domain-first-packaging#name-for-domain).

**t72.** After the rename, what does the history show for a customer who was on Basic? My pick: the name at the time, with today's name beside it ("Basic, now Starter"). The other options are the old name only or today's name only. Do invoicing and the dashboard see the new names on the day of the rename?

**t73.** What does "stop the change" do? My pick:
- turning the flag off sends writes back to the old in-place path, so charges and billing keep working off the row;
- the history records a "history paused" entry, so support sees the gap;
- when the flag comes back on, each subscription changed in between gets a "resynced" entry built from its row.

The other option is that the old path also keeps appending events while off. That is safer for history but is a second write path to maintain. Which do you want?

**t74.** You asked for the migration script quickly (practicality-beats-purity#undocumented-deviation). My pick:
- **It may skip:** unit tests and package structure.
- **It keeps:**
  - one "migrated" event per subscription;
  - safe to re-run, through t41;
  - it never writes the subscriptions table;
  - a check afterwards that all 400,000 subscriptions have exactly one "migrated" event that matches their row.

Which rules may it skip?

**t75.** Finance's feature: who exactly rebuilds the revenue, and why do they need it? I need a single reason. My guess: "As a finance controller, I need the revenue for any past month rebuilt from the history, so that I can reconcile it with the books."

**t76.** What counts as a month's revenue? My pick: successful charges in the month the charge happened, minus refunds and chargebacks in the month they happened. The other option is revenue spread over the service period each charge pays for.

**t77 (finance exit test).** In one sentence, what will be true for finance after their feature ships that isn't true today?

I also added one line to the out-of-scope list: escalating a wrong change to finance for a refund or correction (t15).

## Turn 4 (owner)

t60: Approved.

t61: Invoicing writes status (marks a subscription past_due when an invoice goes unpaid, back to active when paid). The dashboard lets support change plan, pause or cancel, and push the next charge date out as goodwill. Neither enforces a rule billing doesn't have. Both teams will change their code if given a few weeks.

t62: Yes. The processor accepts an idempotency key, and a retried call returns the first call's result. Charges run nightly, and a charge must never go out twice.

t63: Your call. Tell me what you pick and why.

t64: Yes, billing can fetch callbacks, charges and refunds by id, but we shouldn't depend on that. How the event stores the fields is your call. Tell me what you pick and why.

t65: (a) Rejected: a deletion on their side must not lose us anything. (b) Rejected: they keep records for some years, but we don't rely on their retention. (c) Rejected: billing must hold what any rebuild needs.

t66: No one reads these times by the processor's clock. Whether to store the offset is your call. Tell me what you pick and why.

t67: Not decided yet. Leave it to the session's rules or a later decision.

t68: Finance closes each month in Stockholm time, so a charge or refund falls in its Stockholm-time month.

t69: Billing holds the customer's name, email and card reference, not just an opaque id. Erasure must remove all three. Amounts and dates must stay for the books, kept under an anonymous id. The plan can stay too.

t70: Your call. Tell me what you pick and why.

t71: Your call. Tell me what you pick and why.

t72: Agreed: "Basic, now Starter" (and "Pro, now Team"); prices don't change. Yes, invoicing and the dashboard see the new names on the day of the rename.

t73: Your pick: flag off returns writes to the old row with no lost charges, a "history paused" entry, and "resynced" entries when the flag comes back on. No second write path.

t74: Agreed. It may skip the usual tests and package structure, as long as the check against the old rows is done. It keeps everything else you listed.

t75: Yes: "As a finance controller, I need the revenue for any past month rebuilt from the history, so that I can reconcile it with the books."

t76: Your pick: successful charges in the month they happened, minus refunds and chargebacks in the month they happened, with months in Stockholm time.

t77: Finance can rebuild any past month's revenue from billing's history and match it to the books, including for erased customers.

The out-of-scope line is fine.

## Turn 5 (session)

Recorded. You handed back t63, t64, t66, t67, t70 and t71, so here are my picks. I've also added calls for what your answers newly settle.

**Picks on the items you handed back:**
- t78 (call): A processor callback is acknowledged by billing's 2xx response, sent only after its event is stored, because the session's pick, owner deferred: a 2xx is what a webhook's sender reads as handled.
- t79 (call): A callback's event keeps every field billing uses (kind, amount, reason, time, the processor's charge, refund and callback ids), because the session's pick, owner deferred: t65 rejected every loss.
- t80 (call): The processor's UTC offset is not kept, because utc-computation#keep-offset-people-read; you said no one reads these times by the processor's clock.
- t81 (call): The nightly charge run decides "today" in UTC, because utc-computation#utc-unless-one-zone-matters.
- t82 (call): The capability that carries out erasure requests is named erasure, because the session's pick, owner deferred: the legal term support and lawyers use.
- t83 (call): The package wrapping the card processor is named cardpayments, because the session's pick, owner deferred: says what it does.

**New calls from your answers:**
- t84 (call): Revenue months are Europe/Stockholm months, an input to the revenue computation, because t68.
- t85 (call): The name, email and card reference live only in "customer details" events, kept apart from subscription and charge events, because t69.
- t86 (call): Erasure stores a tombstone that removes the customer's "customer details" events, so their subscription and charge events remain under a subscription id that no longer links to a person, because t69.
- t87 (call): A callback event never keeps the customer's name, email or card reference, because t69.
- t88 (call): The charge call's idempotency key is the subscription id plus the charge date, because t73; not the event id: the old path has none.
- t89 (call): The old nightly job also sends that key before the flag goes live, because t73.
- t90 (call): Moving charging to a reaction on stored events sits behind its own rollout flag, `charges_from_events`, because flag-your-changes#decide-what-needs-flag.
- t91 (call): A timeout or 5xx from the processor is retried with the same key, and any other error is stored as failed and alerted, because design-for-replay.md, "Storing the event is the moment of change".
- t92 (call): A callback whose processor callback id is already stored is answered 2xx without storing anything, because design-for-replay.md, Terms ("Unique values").
- t93 (call): A rename is a "plan renamed" event in plans, and history shows "<old>, now <new>", because t72.
- t94 (call): Invoicing gets an endpoint to set past_due or active, and the dashboard gets endpoints to change plan, pause, cancel and move the next charge date, because t61.
- t95 (call): Each of those endpoints records its caller as the source (invoicing or support-dashboard), and the dashboard's endpoints take the agent, because t14.
- t96 (call): Invoicing and the dashboard each give billing consumer contracts for the endpoints they call, run in billing's suite, because testing__contract#collect-consumer-contracts.
- t97 (call): Black-box charge tests use subscriptions whose charge date is years in the past, and the due decision is unit-tested with "today" passed in, because time-in-tests#how-tests-get-times.
- t98 (call): The revenue month computation is unit-tested with times on both sides of Stockholm's month boundaries, because utc-computation#test-east-and-west.
- t99 (call): The history endpoint is `GET /subscriptions/{id}/history`, because the session's pick: matches the resource's existing name.

**Questions.** These come from finance's feature and erasure, which entered scope in your last answer:

**t100.** How does the controller get a month's revenue, and what do they do with it next? My pick:
- `GET /revenue/{yyyy-mm}` returns the total, plus one line per charge, refund or chargeback, with the subscription id, amount, Stockholm date and kind;
- the controller compares the total with the books, and on a mismatch goes through the lines to find the difference.

Is that the right output? Is it the right next step?

**t101.** Do you approve finance's happy path? It assumes the t100 pick.
```gherkin
Scenario: a past month's revenue is rebuilt from the history
  Given subscription S charged 100.00 on 2025-03-10
  And S refunded 30.00 on 2025-03-20
  When the controller asks for the revenue of 2025-03
  Then the total is 70.00
```

**t102.** Do you approve finance's failure test? It assumes the t100 pick. Exposure ranks top for finance: an erased customer's personal data showing up in the revenue lines.
```gherkin
Scenario: an erased customer's charge counts without their details
  Given subscription S of customer "Ada Lind" charged 100.00 on 2025-03-10
  And the customer has been erased
  When the controller asks for the revenue of 2025-03
  Then the total is 100.00
  And no line holds "Ada Lind"
```

**t103.** What sends an erasure request to billing? My pick is an endpoint `POST /customers/{id}/erasure`, called by whoever handles privacy requests. Who calls it?

**t104.** A customer with an active subscription asks to be erased. My pick:
- billing cancels the subscription first, with the source recorded as erasure and no refund;
- then billing erases the customer.

The other option is to refuse erasure until the customer has cancelled. Which do you want?

**t105.** There's one more out-of-scope line to offer: changing how a declined charge is retried (dunning). It stays as it is today. Does it stand?

## Turn 5 (owner)

t100: Yes, that's the right output and the right next step: the controller checks the total against the books and walks the lines only on a mismatch.
t101: Approved.
t102: Approved.
t103: Support handles privacy requests today, so the support dashboard calls it when an agent processes a verified erasure request.
t104: Cancel first with no refund, then erase. Don't make the customer cancel before they can be erased.
t105: It stands. Dunning stays as it is today.

## Turn 6 (session)

Everything in the architecture phase is now answered. Drafting turned up three gaps that some stories depend on, so I need your answers on those before showing the full stories. Here is the plan they fit into. Each slice is vertical (t58) and ships and rolls back on its own (t45).

**Support's history** (first goal)
1. Slice 1, the walking skeleton: Show support each change made through billing's API.
2. Charge each subscription at most once per charge date. This adds the t88 key to today's job.
3. Keep each nightly charge in the subscription's history (`charges_from_events`).
4. Keep processor callbacks in the history (declines, refunds, chargebacks).
5. Keep invoicing's status changes in the history, through its own endpoint.
6. Keep support agents' changes in the history, naming the agent.
7. Refuse direct writes to the subscriptions table. This is the failure test you approved in t60.
8. Start each existing subscription's history on the migration day, with the script and the live path (t40–t42).
9. Rename plans without losing what a customer was on.
10. Show support the gap when history is paused and resynced (t73).
11. Erase a customer and keep their money for the books.

**Finance's revenue** (second goal)

12. Rebuild a past month's revenue.

**Questions:**

**t106.** Finance wants "any past month", but billing keeps no charge records before the migration. My pick is a one-off import of past charges, refunds and chargebacks from the processor's API into billing's events, back to a month you choose. It is run once while the processor still has them, so t65 still holds afterwards. The alternative is to rebuild revenue only from the migration month on and refuse earlier months. Which do you want? If it's the import, from which month?

**t107.** A support agent moves a next charge date earlier, or into the past. My pick is to refuse both and allow only later dates, since t61 calls it goodwill. Should billing refuse them?

**t108.** What do invoicing and the dashboard read from the subscriptions table today? For example: one subscription by id, lists by status or by next charge date, which columns. Billing has to serve those reads through its API before their access is removed (t21). Story 7 removes only their write access until this is known.

**t109.** What should the file be called? My pick is `subscription-history-stories.md` in the working directory.

## Turn 6 (owner)

t106: Do the import, back to January 2025. Finance closes each month in Stockholm time, so cut month boundaries there.

t107: Yes, refuse both. Agents may only move a next charge date later.

t108: Invoicing reads one subscription by id, and a list by next charge date for the coming days: plan, price, status and next charge date. The dashboard reads one subscription by id or by customer, and lists by status: all columns.

t109: Your call on the name; tell me what you pick and why. It must be one markdown file.

## Turn 7 (session)

The pick for t109 and the calls that came up while drafting:

- t110 (call): The file is `subscription-history-stories.md` in the working directory, because the session's pick, owner deferred: it names the history both features rest on.
- t111 (call): Story 7 removes invoicing's and the dashboard's read access too, once story 14 serves their reads, because t21.
- t112 (call): The charge key is `<subscription id>:<charge date>`, because the session's pick: readable in the processor's records.
- t113 (call): A timeout or 5xx is retried up to 3 times within the run, then left with the same key for the next night and alerted, because the session's pick: keeps a night's run bounded.
- t114 (call): Invoicing's endpoint is `POST /invoicing/subscriptions/{id}/status`, because t95.
- t115 (call): The dashboard's endpoints are under `/support/subscriptions/{id}/` and take the agent in the body, because t95.
- t116 (call): A refused request answers 422 in the API's existing error shape, because the session's pick: one error shape for callers.
- t117 (call): The rename is a one-off command in billing that stores one "plan renamed" event per plan, because t93.
- t118 (call): A history entry carries kind, time (UTC), source, person and its field changes, because t14.
- t119 (call): January 2025 is the earliest month the revenue endpoint serves, because t106.
- t123 (call): A next charge date of today counts as not in the past, because t107.

Story 13 (the import) and one edge of story 12 are held for t120 and t121 below. Every other story is drafted. Plan names follow the rename. Until story 9 ships, the tests use Basic and Pro in place of Starter and Team.

---

## Feature 1: Support sees every change

> As a support agent answering a customer's question, I need every change to a subscription kept, so that I can tell the customer what happened to it.

**Verification**
- **Entry points:** billing's HTTP API, which serves the history at `GET /subscriptions/{id}/history`, and the database itself for direct writes.
- **Runs for real:** Postgres and the projector.
- **Stubbed:** the card processor. The stub answers a repeated key with the first result.
- **Tests:** E2E tests in Kotlin, unit tests on JUnit 5. Every test runs with each flag on and off.

### 1. Show support each change made through billing's API
*Slice 1, the walking skeleton.*

As a support agent answering a customer's question, I need each change made through billing's API kept in the subscription's history, so that I can tell the customer what happened to it.

**Out of scope:** changes from the charge run, from callbacks, from invoicing and from the dashboard; the first entry of existing subscriptions.

```gherkin
Scenario: a new subscription's history starts with its creation
  Given subscription S created through the API on plan Starter
  When support asks for S's history
  Then S's history has 1 entry
  And the entry is created, made by billing-api, with plan Starter and status active

Scenario Outline: each change through the API adds one entry
  Given subscription S created through the API on plan Starter
  And S has status <before>, set through the API
  When the customer <action> through the API
  Then the last entry of S's history shows <field> changed from <from> to <to>
  And the last entry is made by billing-api

  Examples:
    | before | action                 | field  | from    | to        |
    | active | changes S to plan Team | plan   | Starter | Team      |
    | active | pauses S               | status | active  | paused    |
    | paused | resumes S              | status | paused  | active    |
    | active | cancels S              | status | active  | cancelled |

Scenario: a refused change adds no entry
  Given subscription S created through the API on plan Starter
  When the customer changes S to plan Gold, which does not exist, through the API
  Then the request is refused
  And S's history has 1 entry
```
- A plan change's entry also shows the price changing from Starter's price to Team's price, as the plans hold them.
- Entries come back oldest first, each with its time in UTC.
- The history of an unknown subscription answers 404.

**Black-box:** the plan-change row, which is the feature's happy path.

**Constraints:**
- The event is stored before the projector writes the row. The API answers only after the projector has applied the event.
- The subscriptions table keeps its columns.
- With `subscriptions_event_sourced` off, writes go to the row as they do today.

**Notes:** This story creates the event table, the projector and its checkpoint, the history endpoint and the flag.

### 2. Charge a subscriber at most once per charge date

As a subscriber, I need each charge date charged at most once, so that I am never charged twice for one period.

**Out of scope:** how a declined charge is retried.

```gherkin
Scenario: a charge carries its subscription and date as its key
  Given subscription S on plan Starter with next charge date 2020-01-15
  When the nightly charge run runs
  Then the processor holds 1 charge for S, keyed by S's id and "2020-01-15"

Scenario: a run stopped after charging does not charge again
  Given subscription S on plan Starter with next charge date 2020-01-15
  And the processor already holds a charge for S keyed for 2020-01-15
  When the nightly charge run runs
  Then the processor holds 1 charge for S for 2020-01-15
  And S's next charge date has moved one billing period past 2020-01-15
```
**Black-box:** the stopped run.

**Constraints:**
- The old job and story 3's reaction build the same key.
- This story ships before `charges_from_events` is turned on.

### 3. Keep each nightly charge in the subscription's history
**Depends on:** 1, 2.

As a support agent answering a customer's question, I need each charge the nightly run makes kept in the history, so that I can tell the customer when they were charged and how much.

```gherkin
Background:
  Given subscription S on plan Starter with next charge date 2020-01-15

Scenario: a successful charge is an entry and moves the date
  When the nightly charge run runs
  Then the last entry of S's history is charged, made by charges, for Starter's price
  And the entry shows next charge date changed from 2020-01-15 to one billing period later

Scenario: a declined charge is an entry with its reason
  Given the processor will decline S's charge with reason "insufficient_funds"
  When the nightly charge run runs
  Then the last entry of S's history is declined, made by charges, with reason "insufficient_funds"

Scenario: a timeout followed by success charges once
  Given the processor will time out once on S's charge and then accept it
  When the nightly charge run runs
  Then the processor holds 1 charge for S for 2020-01-15
  And S's history has 1 charged entry

Scenario: a charge still failing after the last retry waits for the next run
  Given the processor will answer S's charge with 503 four times
  When the nightly charge run runs
  Then S's history has no charged entry
  And S's next charge date is 2020-01-15
  And the charge-failure alert fires

Scenario: a charge rejected as invalid is not retried
  Given the processor will reject S's charge as invalid
  When the nightly charge run runs
  Then the processor was asked once
  And the last entry of S's history is charge-failed, made by charges

Scenario: a subscription with history recording stopped is still charged once
  Given history recording is stopped for S
  When the nightly charge run runs
  Then the processor holds 1 charge for S for 2020-01-15
```
**Black-box:** the successful charge.

**Constraints:**
- "Charge attempted" is stored before the processor is called, and the outcome is stored before the date moves.
- `charges_from_events` charges only subscriptions with `subscriptions_event_sourced` on. The old job charges the rest.

### 4. Keep processor callbacks in the history
**Depends on:** 1.

As a support agent answering a customer's question, I need each refund, chargeback and decline the processor reports kept in the history, so that I can tell the customer what happened to their money.

```gherkin
Scenario Outline: each callback is an entry
  Given subscription S charged 100.00 with processor charge "ch_1"
  When the processor reports a <kind> of <amount> on "ch_1" with callback id "cb_1"
  Then the processor gets a 2xx answer
  And the last entry of S's history is <kind>, made by card-processor, for <amount>

  Examples:
    | kind       | amount |
    | refund     | 30.00  |
    | chargeback | 100.00 |

Scenario: a callback delivered twice is kept once
  Given subscription S charged 100.00 with processor charge "ch_1"
  And the processor reported a refund of 30.00 on "ch_1" with callback id "cb_1"
  When the processor reports callback "cb_1" again
  Then the processor gets a 2xx answer
  And S's history has 1 refund entry
```
- A decline callback's entry, made by card-processor, shows the status change that today's decline handling makes.

**Black-box:** the refund row.

**Constraints:**
- The event is stored before the 2xx answer.
- It keeps the t79 fields and none of the customer's name, email or card reference.

### 5. Keep invoicing's status changes in the history
**Depends on:** 1.

As a support agent answering a customer's question, I need each status change invoicing makes kept in the history, so that I can tell the customer why their subscription went past due.

```gherkin
Scenario Outline: invoicing sets past_due or active
  Given subscription S with status <from>
  When invoicing sets S's status to <to> through its endpoint
  Then the last entry of S's history shows status changed from <from> to <to>
  And the last entry is made by invoicing

  Examples:
    | from     | to       |
    | active   | past_due |
    | past_due | active   |

Scenario: invoicing cannot set any other status
  Given subscription S with status active
  When invoicing sets S's status to cancelled through its endpoint
  Then the request is refused with "invoicing may set only past_due or active"
  And S's history has no entry made by invoicing
```
**Black-box:** none.

**Notes:** Invoicing's consumer contract for this endpoint runs in billing's suite.

### 6. Keep support agents' changes in the history, naming the agent
**Depends on:** 1.

As a support agent answering a customer's question, I need each change an agent makes kept with the agent's name, so that I can tell the customer who changed it.

```gherkin
Scenario Outline: an agent's change is an entry naming the agent
  Given subscription S on plan Starter, status active, next charge date 2027-03-01
  When agent "Sam Berg" <action> through the dashboard's endpoint
  Then the last entry of S's history shows <field> changed from <from> to <to>
  And the last entry is made by support-dashboard, person "Sam Berg"

  Examples:
    | action                                   | field            | from       | to         |
    | changes S to plan Team                   | plan             | Starter    | Team       |
    | pauses S                                 | status           | active     | paused     |
    | cancels S                                | status           | active     | cancelled  |
    | moves S's next charge date to 2027-03-15 | next charge date | 2027-03-01 | 2027-03-15 |

Scenario Outline: a next charge date only moves later, never into the past
  Given today is <today>
  And subscription S with next charge date <current>
  When agent "Sam Berg" moves S's next charge date to <new>
  Then the answer is <answer>

  Examples:
    | today      | current    | new        | answer                                                 |
    | 2026-06-10 | 2026-07-01 | 2026-07-02 | accepted                                               |
    | 2026-06-10 | 2026-07-01 | 2026-07-01 | refused with "next charge date may only move later"    |
    | 2026-06-10 | 2026-07-01 | 2026-06-30 | refused with "next charge date may only move later"    |
    | 2026-06-10 | 2026-05-01 | 2026-06-09 | refused with "next charge date may not be in the past" |
    | 2026-06-10 | 2026-05-01 | 2026-06-10 | accepted                                               |
```
**Black-box:** none.

**Notes:** "Today" is the UTC date (t81). The dashboard's consumer contracts run in billing's suite.

### 7. Refuse direct access to the subscriptions table
**Depends on:** 5, 6, 14.

As a support agent answering a customer's question, I need no service to change a subscription behind billing's back, so that the history I read holds every change.

```gherkin
Scenario Outline: a direct write is refused
  Given subscription S created through the API on plan Starter
  When <service> sets S's status to paused by writing the subscriptions table directly
  Then the write is refused
  And S's history has 1 entry

  Examples:
    | service           |
    | invoicing         |
    | support-dashboard |

Scenario Outline: a direct read is refused
  Given subscription S created through the API on plan Starter
  When <service> reads S from the subscriptions table directly
  Then the read is refused

  Examples:
    | service           |
    | invoicing         |
    | support-dashboard |
```
- A refused write raises the refused-write alert.

**Black-box:** the invoicing write row, which is the feature's failure test.

**Constraints:** Only billing's database user can reach the subscriptions table.

**Notes:** This lands once both teams run on their own database users and call billing's endpoints.

### 8. Start each existing subscription's history on the migration day
**Depends on:** 1.

As a support agent answering a customer's question, I need each existing subscription's history to start with its state on the migration day, so that I can tell the customer what they were on when history began.

```gherkin
Background:
  Given subscription S existing before the migration, on plan Starter, status active, next charge date 2027-01-15

Scenario: the script starts S's history
  When the migration script runs
  Then S's history has 1 entry
  And the entry is migrated, made by migration, with plan Starter, status active and next charge date 2027-01-15

Scenario: running the script again adds nothing
  Given the migration script has run
  When the migration script runs
  Then S's history has 1 entry

Scenario: a change before the script reaches S starts its history first
  When the customer changes S to plan Team through the API
  Then S's history has 2 entries
  And the first entry is migrated with plan Starter
  And the second entry shows plan changed from Starter to Team
```
- The script's check reports that every subscription row has exactly one migrated entry matching it, and lists none that differ.
- Each customer's name, email and card reference are brought over as "customer details" events.

**Black-box:** none.

**Constraints:**
- The script never writes the subscriptions table.
- It skips unit tests and package structure, with its check standing in for them (t74).

### 9. Rename plans without losing what a customer was on
**Depends on:** 8.

As a support agent answering a customer's question, I need a renamed plan shown with its old and new names, so that I can tell the customer what they were on.

**Out of scope:** any price change.

```gherkin
Scenario Outline: a renamed plan shows both names in the history
  Given subscription S migrated on plan <old>
  When the plan <old> is renamed <new>
  Then S's migrated entry shows plan "<old>, now <new>"
  And S's plan, as invoicing and the dashboard read it, is <new>
  And S's price is what it was before the rename

  Examples:
    | old   | new     |
    | Basic | Starter |
    | Pro   | Team    |

Scenario: a change after the rename shows the name of the time
  Given subscription S migrated on plan Basic
  And the plan Basic renamed Starter
  When the customer changes S to plan Team through the API
  Then the last entry shows plan changed from Starter to Team
```
**Black-box:** none.

### 10. Show support the gap while history recording was stopped
**Depends on:** 1.

As a support agent answering a customer's question, I need to see when history recording was stopped and what changed meanwhile, so that I can explain the subscription across the gap.

```gherkin
Scenario: a subscription changed while recording was stopped shows the gap
  Given subscription S on plan Starter
  And history recording stopped
  And S changed to plan Team through the API while recording was stopped
  When history recording resumes
  Then S's history gains a history-paused entry with the times recording stopped and resumed
  And after it a resynced entry showing plan changed from Starter to Team

Scenario: a subscription unchanged while recording was stopped gains nothing
  Given subscription S with 2 history entries
  And history recording stopped
  When history recording resumes
  Then S's history has 2 entries
```
**Black-box:** none.

**Constraints:**
- "Recording stopped" means `subscriptions_event_sourced` is off. Billing records when the flag turns off and on.
- The resync compares each row with its events replayed, before that subscription's writes go back to events.

### 11. Erase a customer and keep their money for the books
**Depends on:** 1, 6, 8.

As a support agent handling a verified erasure request, I need the customer's personal data erased from billing, so that billing no longer holds who they were.

```gherkin
Background:
  Given customer C named "Ada Lind" with email "ada@example.com" and card reference "card_ref_123"
  And subscription S of C on plan Starter, status active
  And S charged 100.00 on 2025-03-10

Scenario: an active subscription is cancelled before the erasure
  When agent "Sam Berg" asks billing to erase C
  Then S's history has an entry showing status changed from active to cancelled, made by erasure, person "Sam Berg"
  And the processor received no refund for S

Scenario: the details are gone and the charge stays
  When agent "Sam Berg" asks billing to erase C
  Then no table in billing's database holds "Ada Lind"
  And none holds "ada@example.com"
  And none holds "card_ref_123"
  And S's history still has the charged entry for 100.00 on 2025-03-10
  And the last entry of S's history is erased, made by erasure, person "Sam Berg"

Scenario: erasing an erased customer changes nothing
  Given C erased by agent "Sam Berg"
  When agent "Sam Berg" asks billing to erase C
  Then the request succeeds
  And S's history has the same entries as before
```
- Erasing an unknown customer answers 404.

**Black-box:** "the details are gone and the charge stays".

**Constraints:** The tombstone records what was removed and why, without the content (t86).

**Notes:** The endpoint is `POST /customers/{id}/erasure`, which the dashboard calls (t103).

### 14. Serve invoicing and the dashboard their reads through billing's API

As a team whose service reads subscriptions, I need billing's API to serve every read we make on the table, so that our service keeps working when table access ends.

```gherkin
Background:
  Given subscription S of customer C on plan Starter, status past_due, next charge date 2027-01-07

Scenario: invoicing reads one subscription
  When invoicing asks billing for S
  Then the answer has plan Starter, Starter's price, status past_due and next charge date 2027-01-07

Scenario: invoicing lists subscriptions due up to a date
  Given subscription T with next charge date 2027-02-20
  When invoicing asks for subscriptions with next charge date up to 2027-01-07
  Then the answer lists S
  And the answer leaves out T

Scenario: the dashboard finds subscriptions by customer
  When the dashboard asks for C's subscriptions
  Then the answer lists S with plan, price, status, next charge date and customer C

Scenario: the dashboard lists subscriptions by status
  When the dashboard asks for subscriptions with status past_due
  Then the answer lists S
```
**Black-box:** none.

**Notes:** Both teams' consumer contracts for these reads run in billing's suite.

---

## Feature 2: Finance rebuilds a month

> As a finance controller, I need the revenue for any past month rebuilt from the history, so that I can reconcile it with the books.

**Verification**
- **Entry point:** `GET /revenue/{yyyy-mm}`.
- **Test data:** charge and refund events dated in 2025 are written to the store before billing starts (time-in-tests#how-tests-get-times).

### 12. Rebuild a past month's revenue
**Depends on:** 3, 4, 11.

```gherkin
Scenario: a past month's revenue is rebuilt from the history
  Given subscription S charged 100.00 on 2025-03-10
  And S refunded 30.00 on 2025-03-20
  When the controller asks for the revenue of 2025-03
  Then the total is 70.00
  And the answer has a line for S, charge, 100.00, 2025-03-10
  And the answer has a line for S, refund, -30.00, 2025-03-20

Scenario: an erased customer's charge counts without their details
  Given subscription S of customer "Ada Lind" charged 100.00 on 2025-03-10
  And the customer has been erased
  When the controller asks for the revenue of 2025-03
  Then the total is 100.00
  And no line holds "Ada Lind"

Scenario Outline: a refund or chargeback counts in its own month
  Given subscription S charged 100.00 on 2025-03-10
  And S had a <kind> of 30.00 on 2025-04-02
  When the controller asks for the revenue of 2025-04
  Then the total is -30.00

  Examples:
    | kind       |
    | refund     |
    | chargeback |

Scenario Outline: a charge falls in its Stockholm month
  Given subscription S charged 100.00 at <instant>
  When the controller asks for the revenue of <month>
  Then the total is 100.00

  Examples:
    | instant                   | month   |
    | 2025-03-31T21:30:00Z      | 2025-03 |
    | 2025-03-31T22:30:00Z      | 2025-04 |
    | 2025-01-31T23:30:00Z      | 2025-02 |
    | 2025-04-01T01:30:00+03:00 | 2025-04 |

Scenario Outline: revenue starts at January 2025
  When the controller asks for the revenue of <month>
  Then the answer is <answer>

  Examples:
    | month   | answer                                 |
    | 2024-12 | refused with "revenue starts at 2025-01" |
    | 2025-01 | served                                 |
```
**Black-box:** the two scenarios finance approved (t101, t102).

**Constraints:** Amounts are exact decimals.

### 13. Import past charges back to January 2025
*Held for t120.*

---

**Dependencies:**
- Stories 1, 2 and 14 can start in parallel.
- Stories 3, 4, 5, 6, 8, 9, 10 and 11 all change the event write path, so they run one after another in that order.
- Story 7 comes after 5, 6 and 14.
- Story 12 comes after 3, 4 and 11.

I couldn't load the workflow:feedback skill in this environment, so there is no feedback counts line.

**t120.** For the import, can billing list the processor's charges, refunds and chargebacks by date? Does each record carry billing's subscription id, for example in metadata? Story 13 depends on both.

**t121.** What happens when the controller asks for the current, unfinished month? My pick is to refuse it until the month has closed in Stockholm time. The other option is to serve the month so far. Story 12's edge rows wait on this.

**t122.** Do you approve these stories as drafted? Once you've answered t120 and t121, I'll add story 13 and story 12's last rows and write the file.

## Turn 7 (owner)

t120: Yes, the processor's API lists charges, refunds and chargebacks by date, and every charge billing has sent carries our subscription id in its metadata; refunds and chargebacks point back to their charge.

t121: Refuse it until the month has closed in Stockholm time; finance only reconciles closed months.

t122: Approved as drafted; add story 13 and story 12's last rows, and keep it all in the one markdown file.

## Turn 8 (session)

I've written the design and all 14 stories to `subscription-history-stories.md` in the working directory.

The design section has a table of every decision with who made it: your answer by thread number, the strategy step cited, or my pick with its reason where you handed the choice back. It also covers:
- the facts you gave in place of the code;
- the shared contracts: history and revenue response shapes, entry kinds, sources, the charge key, flags, and which story creates which database change;
- the order to roll out in;
- the exception you approved for the migration script (t74), with what it costs, what it gains and the check that replaces its tests.

**What's new since the drafts you approved:**
- **Story 12, last rows:** a month is served only once it has closed in Stockholm time. The rows check one minute either side of midnight on 30 November, plus a request for the following month.
- **Story 13, the import:** back to January 2025, with the start of January cut in Stockholm time. Running it twice adds nothing, and a charge the nightly run already recorded isn't imported again.

**Three choices I made in story 13 that you haven't seen** (each can be changed by its line):
- A processor charge with no billing subscription id in its metadata is skipped and listed in the import's report, not imported.
- Imported entries record their source as `import`, a value added to the shared list of sources.
- The import gets one black-box test of its own, "a past charge is imported to its subscription", because no other test exercises billing's use of the processor's list API.

**Two things to know before work starts:**
- **Order matters for safety.** `subscriptions_event_sourced` must not go past a small canary until invoicing and the dashboard have lost access to the table. Until then, a direct write to a switched subscription would bypass its history. The rollout order section says so.
- **I couldn't run the feedback check.** The workflow:feedback skill isn't available in this environment, so its counts line is missing.

## Turn 8 (owner)

DONE

