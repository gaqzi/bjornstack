# Session P01

The first prompt is the p6-billing-events spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the skill and the strategy index. The working directory is empty, so I have no code to check yet. Below is the Goal phase. Design and stories come after these questions are answered.

**t1:** Where is the billing service's code, and if you can, the invoicing and support dashboard code? Several later choices depend on it: the subscriptions table's columns, how charges are triggered, and which writes the other two services make. I'd rather read those than ask you about them. My pick is that you point me at the repo path(s).

**Goal.** Your list gives two separate reasons for wanting history: support seeing what happened, and finance rebuilding revenue. One sentence can hold only one reason, so I've drafted two features. Both stay in this file, each with its own design and stories.

**t2:** Is this the sentence for the first feature, or how would you reword it?
> As a support agent, I need every change to a customer's subscription kept, so that I can tell the customer what happened to it.

**t3:** For the second feature, why does finance rebuild a past month's revenue? I need the one reason that drives it. Options I can see:
- (a) to close or audit a month against what was actually charged
- (b) to restate revenue when something earlier turns out wrong
- (c) something else

My pick is (a), which would give:
> As a finance analyst, I need the priced state of every subscription on any past date, so that I can rebuild a month's revenue and check it against what was charged.

**t4:** I've sorted items 3–8 (migrating the 400k, invoicing and dashboard working throughout, the plan rename, erasure, correct charges, stopping safely) as checks on these two features, not as features of their own. Each one is a condition the history must meet, not something you'd want without it. Do you want any of them as a separate feature? My pick is none.

**t5:** Do these out-of-scope lines stand? Strike or reword any of them.
- Not changing what plans cost or how prices are set.
- Not carrying out the plan rename itself. This work only keeps history readable across it.
- Not changing the card processor integration's retry or failed-payment handling, beyond keeping charges correct.
- Not a new revenue report or finance UI. This work provides the data a month can be rebuilt from.

**t6 (exit test, support feature):** In one sentence, what is true after this ships that isn't true today?

**t7 (exit test, finance feature):** In one sentence, what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: There's no repo you can read in this session, for billing, invoicing or the dashboard. Ask me what you need about the table, the nightly charge run, and the other teams' writes, and I'll answer.

t2: Yes, that sentence stands.

t3: (a). Finance closes each month in Stockholm time and checks it against what was charged, so your sentence stands.

t4: None. Keep them as checks on the two features.

t5: All four stand. On the rename: Basic becomes Starter and Pro becomes Team, with prices unchanged.

t6: Support can open any subscription and see every change made to it, with when it happened and what it was before and after. Today they only see the current row.

t7: Finance can rebuild any past month's revenue, closed in Stockholm time, from the stored history and match it against what was charged. Today the past is overwritten.

## Turn 2 (session)

The Goal phase is done: t2–t7 settle both sentences and their exit tests. This work changes code, so the architecture phase will run after this one.

Below is phase 2, Verification. I have no code to read, so the facts I need come first as questions (t20–t24). Two later questions, t30 and t32, ask you to approve draft scenarios that build on picks I make in earlier questions. Each one says which pick it assumes.

**Calls** (from the prompt and the strategies; reply "t<n>: …" to change any):

- t8 (call): The black-box tests are written in Kotlin, because "It is written in Kotlin with Spring and Postgres".
- t9 (call): The black-box tests run billing with a real Postgres, because testing__black-box-integration#real-inside-stub-outside.
- t10 (call): The card processor is stubbed in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): Consumer contract tests cover only the processor calls and responses billing uses, because testing__contract#identify-what-you-use.
- t12 (call): Invoicing's and the support dashboard's expectations of billing's data run as provider contract tests in billing's suite, because testing__contract#collect-consumer-contracts.
- t13 (call): A failing invoicing or dashboard contract blocks the change, because testing__contract#failing-contract-blocks-change.
- t14 (call): No compliance suite, because guidance/index.md, compliance-test-suites: one processor implementation and no stateful fake.
- t15 (call): Unit tests are Kotlin on JUnit 5, because the session's pick: Spring Boot's default test runner.
- t16 (call): Which month a charge or price falls in is computed from times passed in and proven in unit tests, because time-in-tests#how-tests-get-times.
- t17 (call): Black-box test data is dated years before the run date and mid-month, because time-in-tests#fixed-times-far-from-boundaries.
- t18 (call): A month starts and ends at midnight Europe/Stockholm, because t3.

**Facts about the three systems**

**t20:** What changes a subscription inside billing today? My guess is an internal HTTP API for create, change plan and cancel, plus the nightly charge run moving the next charge date forward. Please list the endpoints, and any other writers, such as an admin tool.

**t21:** What columns does the subscriptions table have? I especially need:
- whether plan is a name string or an id pointing to a plans table
- how price is stored: amount, currency, and whether it's per month or per period
- the status values
- whether the next charge date is a date or a timestamp

**t22:** How does the nightly charge run work?
- When does it run, and how does it pick the subscriptions that are due?
- Does it send the processor an idempotency key?
- What does it write after a charge succeeds or fails?
- Is each charge recorded anywhere in billing, such as a charges table with the processor's reference? Finance matches against "what was charged", so I need to know where that lives.

**t23:** Which columns do invoicing and the support dashboard write, and for what? For example, the dashboard sets status to cancelled, or invoicing moves the next charge date.

**t24:** What does erasure do to a subscription row today: delete it, blank some fields, or something else? And which personal data is on the row or tied to it?

**Revenue**

**t25:** What is "a month's revenue" for finance?
- (a) The sum of the charges made in that month.
- (b) Recognised revenue: each paid period's price spread over the days it covers, the month's share counted.
- (c) What should have been charged in the month according to the history (price and charge date as they were then). This is what gets matched against the charges actually made.

My pick is (c), because "match it against what was charged" only checks something if the rebuild doesn't come from the charges themselves.

**t26:** How does finance get a rebuilt month?
- (a) A billing HTTP endpoint that returns one line per subscription plus the month's total.
- (b) The same as a CSV download.
- (c) A SQL view finance queries directly.

My pick is (a).

**What the actor does with each output next**

**t27:** A support agent sees one change entry in a subscription's history. What does the support agent do with it next? My guess is that they read it to the customer and do nothing further in billing.

**t28:** A finance analyst gets one revenue line for a subscription in the rebuilt month. What does the finance analyst do with it next? My guess is that they match it by hand to the processor's charge, and look into any line with no charge. Or should the rebuild mark each line as matched or unmatched itself?

**Happy and unhappy paths**

**t30:** Do you approve this happy path for the support feature? It assumes the HTTP API in my t20 guess, and that history is read from billing at `GET /subscriptions/{id}/history`.
```gherkin
Given subscription S on plan "Basic" at 99.00, status active
When S is changed to plan "Pro" at 199.00 through billing's API
Then S's history has an entry from "Basic" at 99.00 to "Pro" at 199.00
And that entry carries the time the change was made
```

**t31:** Which unhappy path should the support feature test? I've ranked the failures by harm, and the top two are both in the "lost or exposed" class:
- (1) **Lost.** Invoicing writes S's status straight to the table, and the change is missing from S's history. Support then tells the customer something false.
- (2) **Exposed.** An erased customer's personal data still shows in S's history.

My pick is (1): it is the feature's core promise. (2) would still be a scenario in the erasure story.

**t32:** Do you approve this happy path for the finance feature? It assumes (c) in t25 and (a) in t26.
```gherkin
Given subscription S on plan "Basic" at 99.00 with next charge date 2020-03-05
And a charge of 99.00 to S on 2020-03-05
When finance rebuilds March 2020
Then the month has a line for S: "Basic", 99.00, due 2020-03-05
```

**t33:** Which unhappy path should the finance feature test? Both candidates are wrong results:
- (1) S's price changes to 199.00 in April 2020, and the rebuilt March shows 199.00.
- (2) S's customer is erased, and S's March line disappears, so the month no longer matches its charges.

My pick is (1): it's exactly the "past is overwritten" failure from your t7.

## Turn 2 (owner)

t8–t18: All accepted.

t20: Billing's internal HTTP API has three writers: `POST /subscriptions` (create), `PUT /subscriptions/{id}/plan` (change plan and price), and `POST /subscriptions/{id}/cancel`. The nightly charge run also writes, moving the next charge date and setting status. There is no admin tool; support goes through the dashboard, which writes to the table directly.

t21: The columns are id, customer_id, plan (a name string, no plans table), price_amount (decimal, per month), status (active, past_due, cancelled), next_charge_date (a date), created_at and updated_at. The currency of the amounts is not decided here; leave it to your rules or a later decision.

t22:
- **When and which rows:** It runs nightly and picks active or past_due rows with next_charge_date on or before today.
- **Idempotency key:** None is sent today. A charge must never go out twice, so that has to change.
- **On success:** It moves next_charge_date one month forward and sets status active.
- **On failure:** It sets status past_due.
- **Where charges live:** Each attempt is logged in a charges table with subscription_id, amount, time, outcome and the processor's reference. Finance matches against that table.

t23:
- **Support dashboard:** Sets status to cancelled or back to active, and occasionally edits the plan and price for goodwill changes.
- **Invoicing:** Moves next_charge_date when an invoice is re-issued or a payment is deferred.

t24: Erasure blanks the customer's name, email and card reference, which sit on the customer row that the subscription points to via customer_id. The subscription row itself is left as is.

t25: (c), agreed.

t26: (a), agreed.

t27: Agreed. They read it to the customer and do nothing further in billing.

t28: The rebuild should mark each line matched or unmatched against the charges table itself. The analyst then looks into the unmatched lines.

t30: Approved.

t31: (1), agreed.

t32: Approved.

t33: (1), agreed. (2) goes in the erasure story.

## Turn 3 (session)

Phase 2 is done: both happy paths are approved and the unit harness is named (t15). Next is phase 3, Architecture. I've read the rules that apply. Below are the calls they settle, then the questions only you can answer. I won't draft any stories until every question here is answered.

## Calls

Reply "t<n>: …" to rework any of these.

**Verification follow-up**
- t34 (call): The finance happy path gets a last step, `And S's line is marked matched`, because t28.

**Capabilities and names**
- t35 (call): Subscriptions are one capability, holding each subscription's current state and its history, because domain-first-packaging#identify-domains.
- t36 (call): Charging the card processor is one capability, because domain-first-packaging#identify-domains.
- t37 (call): Rebuilding a month's revenue is one capability, because domain-first-packaging#identify-domains.
- t38 (call): The subscriptions capability is named `subscription`, because "each customer's subscription is one row".
- t39 (call): The revenue capability is named `revenue`, because "rebuild the revenue for any past month".
- t40 (call): `subscription`, `revenue` and the charging capability never import each other; the endpoint or run that needs two of them fetches from each and passes the data in, because domain-first-packaging#no-sibling-domain-imports.
- t41 (call): The processor's own types stay inside the charging capability's client, because domain-first-packaging#wrap-external-at-boundary.
- t42 (call): One history entry is exported as `subscription.Change`, because domain-first-packaging#exports-extend-package-name.
- t43 (call): One line of a rebuilt month is exported as `revenue.Line`, because domain-first-packaging#exports-extend-package-name.
- t44 (call): Each package exports only what another package or the HTTP layer calls, because intentionally-public#default-unexported.

**Logic kept apart from wiring**
- t45 (call): Deciding which events a change produces is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t46 (call): Applying an event to a subscription's state is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t47 (call): Building a month's lines and marking each one matched is a pure function of the history and the charges, because compute-or-coordinate#logic-apart-from-collaborators.
- t48 (call): Picking the subscriptions due on a date takes that date as an argument, because time-in-tests#clock-in-coordination-only.
- t49 (call): The HTTP handlers, the projector loop and the charge run are coordinators that receive their collaborators already set up, because testing__unit#collaborators-received-set-up.

**History as stored events**
- t50 (call): Every change to a subscription is stored as an event in billing's Postgres before anything acts on it, because design-for-replay#act-only-after-stored.
- t51 (call): An event records the decided fact with the values before and after, because design-for-replay#fact-not-request-recorded.
- t52 (call): Stored events are never edited, because design-for-replay#events-unedited-tombstone-removal.
- t53 (call): The subscriptions table becomes current state, written only by a projector that applies events in order, because design-for-replay#state-only-from-projectors.
- t54 (call): A change through billing's API answers only after the projector has applied its event, because tenets/design-for-replay.md, Terms.
- t55 (call): The subscriptions table keeps its name, columns and their meanings while any outside reader remains, because grow-dont-break#add-new-alongside-old.
- t56 (call): Amounts are kept as the table holds them, with no currency added, because t21.

**Charging**
- t57 (call): Each charge attempt is stored as an event before the processor is called, because design-for-replay#act-only-after-stored.
- t58 (call): The processor's answer is stored as its own event before the subscription's date or status moves, because design-for-replay#act-only-after-stored.
- t59 (call): A charge run that finds an attempt with no stored answer settles that attempt before it makes a new one, because design-for-replay#outside-effect-once-per-event.
- t60 (call): Charging a customer twice is prevented even at a high cost, because tenets/practicality-beats-purity.md, Robust in proportion to what a failure costs.
- t61 (call): The processor client turns the processor's errors into billing's own failures, because failure-identity#translate-at-entry.
- t62 (call): A history read for an unknown subscription answers 404, because failure-identity#give-failure-identity.

**Time**
- t63 (call): Every event's time is stored as a UTC instant, because utc-computation#convert-to-utc-on-entry.
- t64 (call): A next charge date stays a calendar date with no time, because guidance/whole/utc-computation.md, MISAPPLICATIONS.

**Flags and rollout**
- t65 (call): The history read, the revenue rebuild and any new endpoints for invoicing and the dashboard get no flag, because flag-your-changes#decide-what-needs-flag.
- t66 (call): Recording charge attempts before calling the processor ships without a flag, because flag-your-changes#decide-what-needs-flag; not flagged: the old path was never correct.
- t67 (call): Billing's own subscription writes move onto events behind a code-level rollout flag, because flag-your-changes#decide-what-needs-flag.
- t68 (call): The flag is named `subscription_writes_via_events`, because flag-your-changes#name-and-classify-flag.
- t69 (call): The flag defaults to off, because flag-your-changes#wire-behind-flag-off.
- t70 (call): The flag is widened from staging, to a share of subscriptions, to all of them, because flag-your-changes#activate-progressively.
- t71 (call): The flag and the in-place write path are removed in their own change once the flag is on for all subscriptions, because flag-your-changes#remove-rollout-flags.

**Failure signals**
- t72 (call): An alert fires when the projector's checkpoint trails the newest event, because dont-fly-blind#no-failure-signals.
- t73 (call): A nightly check alerts when the state rebuilt from events differs from the subscriptions table for any subscription, because dont-fly-blind#no-failure-signals.
- t74 (call): An alert fires when a charge attempt still has no stored answer after its run ends, because dont-fly-blind#no-failure-signals.
- t75 (call): The rebuild reports each month's count of unmatched lines, not a count of rows processed, because dont-fly-blind#vanity-metrics.

**Shipping and structure**
- t76 (call): No shared event-store abstraction; the subscription events, their projector and the charge reaction are written for this case only, because earned-abstraction#keep-duplication-under-three.
- t77 (call): Each story ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t78 (call): No story mixes restructuring with new behaviour, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t79 (call): The feature's reasoning is kept once, in the markdown file this session writes, because say-it-once#feature-reasoning-in-design-doc.
- t80 (call): No slice 0, because thin-vertical-slice#needs-slice-zero; Postgres, Spring, Kubernetes and a nightly job already run.

## Questions

**t81, name.** What should the charging capability be called? The candidates, each with what it stresses and where it misleads:
- `charging`: stresses the act of taking money each night. It misleads by hiding that it also owns the attempt records.
- `charges`: stresses the records finance matches against. It misleads by reading like a plural bag of rows, not a responsibility.
- `payment`: stresses money coming in. It misleads by suggesting refunds and other payment methods, which are out of scope.
- `collection`: stresses collecting what is due. It misleads because "collection" is overloaded in code.

My pick is `charging`. It names the responsibility, per domain-first-packaging#name-for-domain.

**t82, invoicing and the dashboard.** Does this work change anything in those two services?
- (a) Billing adds endpoints for exactly the writes in t23, plus a current-state and history read. Their teams move onto those endpoints, and then their direct table access is removed (boundary-communication#remove-back-doors).
- (b) They keep direct access permanently, and their writes are captured as in t84.

My pick is (a).

**t83, ownership.** Does the dashboard or invoicing check anything of its own before it writes, such as allowed status moves or price limits? This decides whether billing is the single owner (boundary-communication#single-owner). My guess is no, and billing becomes the owner.

**t84, direct writes before they move.** Your t31 requires those writes to land in history. How should they be captured? This assumes (a) in t82, or (b) for good.
- (a) A trigger on `subscriptions` records each direct write as an event in the same transaction. **This breaks design-for-replay#act-only-after-stored and design-for-replay#state-only-from-projectors**, because the row changes before its event and something other than the projector writes it. If you choose it, I'll record your reason in your words.
- (b) `subscriptions` becomes a view with the same name and columns. Its INSTEAD OF trigger stores the event first, and a projector written in SQL applies it. This keeps the order but needs a second projector beside the Kotlin one.

My pick is (a). It is small and temporary, and it also keeps recording history while the flag is off (t85).

**t85, the stop switch.** What must turning `subscription_writes_via_events` off do? My pick:
- Billing's own writes go back to updating the row in place, and those writes are still captured in history (via t84).
- Events already stored keep being applied by the projector.
- Charge-attempt recording and the processor key stay on.

Is that what "stop the change" means to you?

**t86, the processor.**
- Does the processor accept an idempotency key?
- Can billing look up an earlier attempt by that key?
- What errors does it return?

**t87, transient or permanent processor failures.** My pick:
- A decline (refused, expired card, insufficient funds) is permanent. The attempt is stored as failed and the subscription becomes past_due.
- A timeout, a 5xx or a network error means the outcome is unknown. Nothing moves, and the next run settles that attempt with its same key before trying again (t59).

**t88, how the rename arrives.** How will Basic → Starter and Pro → Team reach existing subscriptions? Options:
- (a) Someone runs an UPDATE on the table.
- (b) A billing endpoint or job renames them.
- (c) Only new subscriptions get the new names.

**t89, how a renamed plan shows in history and revenue.** How should a past period on Basic show?
- (a) As "Basic", the name it had then. The rename itself is one history entry, from "Basic" to "Starter" at an unchanged price.
- (b) Under today's name.

My pick is (a).

**t90, erasure.** History events never copy the name, email or card reference (t24). They hold customer_id, plan, price, status and dates. After erasure blanks the customer row, may the subscription history keep those fields for finance? My pick is yes, and erasure then touches nothing in history.

**t91, months before history exists.** History starts when the 400,000 subscriptions are brought over. What happens to earlier months?
- (a) Only months that start after the migration can be rebuilt. An earlier month is refused, with a reason saying when history starts.
- (b) Earlier months are rebuilt from the charges table alone, so every line is matched by construction.

My pick is (a).

**t92, what counts as matched.** My pick: a line is matched when the charges table holds a successful charge for that subscription, that due date and that amount.
- The charges table gets a new due_date column, filled in by every new attempt.
- A different amount is unmatched.
- Two successful charges for one line show as "charged twice", a third mark.

**t93, price changed on the due date.** If the price changes on the due date itself, which price does that date's line use? My pick is the price in effect at 00:00 Europe/Stockholm on the due date.

**t94, the charge run's "today".** At what time does the nightly run start, and in which zone does it decide what "today" is?

**t95, the quick one-off migration.** Which of the usual rules may the migration script skip? My pick:
- **May skip:** its own unit tests, a place in the domain packages, and a flag.
- **Keeps:**
  - Each subscription gets one "brought over" event, which starts its history.
  - Re-running the script skips subscriptions it has already brought over.
  - A subscription changed by a direct write before the script reaches it gets its "brought over" event from the trigger first.
- **Checked instead by:** the event count matching the row count, and the state rebuilt from events matching the table for every subscription.

I'll record each skip you agree to, with its cost and what it saves (practicality-beats-purity#undocumented-deviation).

**t96, who may call what.** How do callers authenticate to billing's internal API today? Who should be allowed to read history, and who may rebuild a month? My pick: the same internal auth as today, with history open to the dashboard and rebuild open to finance.

## Turn 3 (owner)

t81: Your call, tell me what you pick and why.

t82: (a). The invoicing and dashboard teams will change their code if they get a few weeks' notice.

t83: No. They check nothing of their own, so billing becomes the single owner.

t84: Your call, tell me what you pick and why.

t85: Yes. Stopping means billing goes back to reading and writing the old row, and no charges are lost.

t86: Yes, it accepts an idempotency key, and billing can look up an earlier attempt by that key. It returns declines with a reason code (refused, expired, insufficient funds), plus 5xx errors and timeouts.

t87: Agreed.

t88: (b). A billing job renames them, so each rename lands in history. Prices stay unchanged.

t89: (a).

t90: The name, email and card reference must go. Amounts and dates stay for the books, but under an anonymous id, so the history must not link back to the erased person. If customer_id can identify them, swap it for an anonymous id.

t91: (a).

t92: Agreed.

t93: Agreed. Finance closes each month in Stockholm time.

t94: The run starts at 02:00. The zone that decides "today" is not decided yet, so leave it to your rules or a later decision.

t95: Agreed. I accept the script without the usual tests, as long as its result is checked against the old rows.

t96: Agreed: same internal auth as today, history open to the dashboard, rebuild open to finance.

## Turn 4 (session)

Two of your answers raise new questions, so I'm not drafting yet:
- **t90 (erasure).** Whether the history can keep the subscription id depends on where else that id appears.
- **t84 (direct writes).** The pick has a consequence for stopping the change that you need to accept.

Both are below, along with my picks for the two items you handed back and the calls your answers settle. I've also reworked six of my earlier calls; each rework says why.

## Items you handed back

- t81 (call): The charging capability is named `charging`, because the session's pick, owner deferred: it names the responsibility, not the records.
- t84 (call): Direct writes are captured as in option (b): `subscriptions` becomes a view with the same name and columns, and writing to it stores the event before the row changes, because design-for-replay#act-only-after-stored; not (a): it breaks that step.
- t97 (call): The write trigger behind that view only stores the event and copies its after-values to the row, because the session's pick: logic stays in Kotlin, testable.
- t98 (call): The trigger applies the event in the same transaction, using the same apply step a rebuild runs, because design-for-replay#state-only-from-projectors; not an async Kotlin projector: dashboard reads would lag.

## Reworked earlier calls

- t99 (call): t45 and t46 are withdrawn, because t97 puts building and applying an event in the trigger as glue.
- t100 (call): t53's projector is the trigger's apply step, because t98.
- t101 (call): t67 is reworked: the write trigger reads `subscription_writes_via_events` from a settings row, so every writer switches at once, because t85.
- t102 (call): With the flag off, a write through the view updates the row in place and stores no event, because t85.

## Settled by your answers

- t103 (call): Billing is the single owner of subscription data, because t83.
- t104 (call): Billing adds an endpoint for each write in t23, and each team's direct table access is removed once that team has moved, because t82.
- t105 (call): The processor is passed an idempotency key from the attempt event's id, because t86.
- t106 (call): An attempt with no stored answer is settled by looking it up by its key, because t86.
- t107 (call): The charge run's "today" is the UTC date, because utc-computation#utc-unless-one-zone-matters.
- t108 (call): The charges table gets a new due_date column, because grow-dont-break#apply-additive-directly.
- t109 (call): The rename is a billing job writing through the view, so each renamed subscription gets one history entry, because t88.
- t110 (call): The migration script skips its own unit tests, a place in the domain packages and a flag, because t95.
- t111 (call): The migration's result is checked by comparing the state rebuilt from events with the old rows for every subscription, because t95.

## How the work is cut into slices

- t112 (call): The support feature is cut by part into separate slices, because thin-vertical-slice#one-slice-not-split. The parts are:
  - changes from any writer
  - existing subscriptions brought over
  - the rename
  - erasure
  - the dashboard's endpoints
  - invoicing's endpoint
  - removal of direct access
- t113 (call): The "changes from any writer" slice is cut by layer behind the flag into 1a (changes recorded) and 1b (history read), because thin-vertical-slice#one-slice-not-split.
  - Size reason: about 400 changed lines uncut, against about 250 for money and concurrency code.
- t114 (call): The finance feature is cut by part into two slices, charging and the month's rebuild, because thin-vertical-slice#one-slice-not-split.

## Questions

**t115, what still links to the person.** Does subscription_id or customer_id appear next to the person's name or email outside billing's customer row? For example, on invoicing's invoices, in the dashboard, or at the processor.
- If only customer_id identifies them, history is keyed by subscription_id and never stores customer_id.
- If subscription_id identifies them too, history is keyed by a random history id. Only a separate link connects that id to subscription_id, and erasure removes that link with a tombstone (design-for-replay#events-unedited-tombstone-removal).

My pick is the history id, because it holds either way.

**t116, what erasure does to the charges and the row.** What must erasure do to the erased person's rows in the charges table (subscription_id, processor reference) and to their subscription row's customer_id? My pick:
- Charges rows keep the amount, time, outcome and due date under the history id.
- The processor reference is blanked.
- The subscription row's customer_id is blanked.

**t117, where erasure is triggered.** Which system performs erasure today, and how does billing learn of it? For example, a billing endpoint, a job, or another service writing the customer row.

**t118, history gap while stopped.** With the flag off (t102), changes made while stopped are not in history. Rebuilding a month that overlaps a stop then uses incomplete history. Do you accept that loss? My pick is to accept it, and have the rebuild mark any month that overlaps a stop as incomplete.

**t119, file name.** What should the markdown file holding the design and stories be called? My pick is `subscription-history-stories.md` in the working directory.

## Turn 4 (owner)

t115: Yes. Invoicing's invoices show the subscription id next to the customer's name and email, and support staff see both together in the dashboard. Treat subscription_id as identifying. Keying the history is your call; tell me what you pick and why.

t116: Agreed. Name, email and card reference must go, so blank the processor reference and the row's customer_id. Amounts, times, outcomes and due dates stay for the books under the anonymous id.

t117: Today support staff take privacy requests and erase by hand, editing the customer row from the dashboard. Going forward, billing should offer the erasure action and the dashboard should call it.

t118: I accept the gap, as long as the rebuild marks any month that overlaps a stop as incomplete. Charges must still come out right from the old row while we're stopped. Note that finance closes each month in Stockholm time, so month boundaries for the rebuild are Stockholm months.

t119: Put everything in one markdown file. `subscription-history-stories.md` in the working directory is fine.

## Turn 5 (session)

I've written the design and 11 stories to `subscription-history-stories.md` in the working directory. Every design choice in it names who decided it: your answer by thread number, a strategy step, or my pick where you handed an item back.

**How it works.** The `subscriptions` table becomes a view with the same name and columns. Every write to it stores an event first and then updates the row, whether the write comes from billing's API, the charge run, the rename job, or invoicing and the dashboard writing directly. So history is complete from the first story, before the other teams move.

**Your two handed-back items (owner deferred):**
- **t84 (direct writes):** I picked the view described above. The trigger-after-write option would have stored the event after the row had already changed, which breaks design-for-replay#act-only-after-stored.
- **t120 (history key):** History is keyed by a random history id. Only a link table maps a subscription_id to it, and erasure removes that link. I picked this because you said subscription_id identifies a person (t115).

**Calls made while writing the file.** Reply "t<n>: …" to rework any of these:
- t121 (call): The processor reference is kept only in the charges table, never in an event, because t116.
- t122 (call): Billing offers erasure as `POST /customers/{id}/erasure` and the dashboard calls it, because t117.
- t123 (call): Erasure stores a tombstone naming the removed link and its reason, because design-for-replay#events-unedited-tombstone-removal.
- t124 (call): Turning the flag off or on stores a stop or resume event, because t118.
- t125 (call): A month that has not ended is refused, because "rebuild the revenue for any past month".
- t126 (call): The charge run records attempts whatever the flag says, because t118.
- t127 (call): History entries are listed oldest first, because the session's pick: the order changes happened.

**The stories:**
- **Support (Epic A):**
  - A1: changes recorded, behind the flag
  - A2: the history read, the first thing support can use
  - A3: the one-off migration script
  - A4: the rename job
  - A5: erasure
  - A6–A8: the read, reactivate and date-move endpoints invoicing and the dashboard move to
  - A9: removing their direct table access
- **Finance (Epic B):**
  - B1: charge once, with recorded attempts and idempotency keys
  - B2: rebuild a month, with matched / unmatched / charged-twice marks

**Things to look at:**
- **B2 is large.** It has seven scenarios, two of them outlines. I kept it as one slice; it's near the size limit for money code.
- **A9** waits on the two teams confirming they've moved.
- **The stop.** Turning the flag off puts billing back on the old row and charges stay correct, but history records nothing until it's back on. Any month that overlaps a stop is marked incomplete, as you accepted in t118.

I couldn't load the `workflow:feedback` skill in this session, so there is no feedback counts line.

Please read the stories and tell me what's missing or wrong.

## Turn 5 (owner)

t125: A month has ended when it has ended in Stockholm time, because that is when finance closes it.

DONE

## Turn 6 (session)

I've updated `subscription-history-stories.md` for t125. The design now says a month has ended once it has ended in Europe/Stockholm time, because that is when finance closes it, and records the decision as yours.

B2 also has a new scenario outline that checks the edge of March 2020, which ends at 2020-03-31T22:00Z because Stockholm is already on summer time:
- **22:30Z** is past Stockholm midnight, so the rebuild is allowed.
- **21:30Z** is 23:30 on 31 March in Stockholm, so it is refused.
- **18:30 at UTC−5** is the same instant as 23:30Z, so it is allowed. This row checks a time given in another offset.

The file is ready to hand to implementers.

## Turn 6 (owner)

DONE

