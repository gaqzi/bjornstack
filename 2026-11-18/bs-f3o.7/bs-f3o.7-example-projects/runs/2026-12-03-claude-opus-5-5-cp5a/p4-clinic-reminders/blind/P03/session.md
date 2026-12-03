# Session P03

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the Django code first. The working directory has no `manage.py` and I can't see a project tree, so I have no models, URLs or settings to read yet. Before any design choice depends on the code, I need to know where it is (t4).

We're in phase 1 (Goal). Each item below has a thread number, so please reply as "t1: ...". I haven't made any design choices yet. Those come after the goal and verification are settled, and each one will name its source.

**t1: Who is this for, and why do they want it?** Here is my draft of the story sentence:

> As a clinic owner, I need my patients reminded by SMS before each appointment, so that fewer appointments are missed.

- Is the owner the right actor? The alternative is the patient ("so that I don't forget my appointment").
- Is "fewer missed appointments" the single reason? Another possibility is "so that receptionists stop phoning patients to remind them". If both reasons matter, one becomes this feature and the other becomes a second one.

I'd pick the clinic owner and fewer missed appointments. Please confirm or correct both parts.

**t2: Out of scope.** These lines don't settle anything the architecture phase will ask. Please strike or keep each one:

- Two receptionists booking the same slot. This is an existing booking problem, and the reminders don't fix it.
- Patients replying to a reminder, for example to confirm or cancel by SMS.
- Reminders by any channel other than SMS, such as email or push.
- Clinics or patients choosing their own reminder times. The times are fixed at 24 hours before and 08:00 clinic-local on the day.
- Patients opting out of reminders.

The last one is a real question. Do patients need a way to opt out, or does the clinic decide for them? If the answer is "yes, they need one", it moves out of this list and becomes a requirement.

**t3: Exit test.** In one sentence, what will be true after this ships that is not true today?

**t4: Where is the codebase?** Please give me the path to the Django project. Several stories depend on what it already has:
- the Appointment, Clinic and Patient models
- where a clinic's time zone and a patient's phone number and region are stored
- how bulk moves are made today
- whether any background or scheduling setup exists

If there is no code you can share, say so. I'll then record what I assume about those models under "Assumptions" in the file.

After t1 to t3 are answered, I'll decide whether the architecture phase runs (it will, because this builds code) and move on to verification. I'll sort your eight wants into checks on the capability or separate features during slicing.

## Turn 1 (owner)

t1: Yes, the clinic owner, and fewer missed appointments is the single reason for this feature.

t2: Strike all five as out of scope, including opt-out. The clinic decides; no patient opt-out for now.

t3: Patients at the two Lisbon clinics get one reminder 24 hours before and one at 08:00 clinic-local on the day. Neither reminder is ever sent twice, and managers can see per clinic each day how many were due, sent and failed.

t4: There's no code I can share. Record your assumptions under "Assumptions". Known facts: each clinic has one time zone set on the clinic, and appointments are booked in the clinic's local time.

## Turn 2 (session)

Here is what's settled from phase 1:

- **Goal:** As a clinic owner, I need my patients reminded by SMS before each appointment, so that fewer appointments are missed.
- **Out of scope:** all five lines from t2. These are double booking, patient replies, channels other than SMS, reminder times set by the clinic or patient, and patient opt-out.
- **Exit test:** your answer to t3.
- **Assumptions:** I'll record what I assume about the code in the "Assumptions" section of the file (t4). Your two facts are recorded as yours: each clinic has one time zone, and appointments are booked in clinic-local time.
- **Architecture phase:** this work builds code, so the architecture phase (phase 3) will run after this one.

## Phase 2: how we'll know it works

These calls are settled by a rule or by your prompt. Reply "t<n>: ..." to change any of them.

t5 (call): The tests book, move and cancel appointments through the receptionists' existing booking pages over HTTP, because testing__black-box-integration#enter-through-public-interface.
t6 (call): The tests send reminders by running the new reminder sender for real, as the deployed app runs it, because testing__black-box-integration#real-inside-stub-outside.
t7 (call): The tests judge the result by the SMS each stubbed provider received and the time it received them, because testing__black-box-integration#real-inside-stub-outside.
t8 (call): Both SMS providers are stubbed at their HTTP APIs, because testing__black-box-integration#real-inside-stub-outside.
t9 (call): Postgres runs for real in the tests, because testing__black-box-integration#real-inside-stub-outside.
t10 (call): Provider contract tests cover only the send call and the replies our code acts on, because testing__contract#identify-what-you-use.
t11 (call): Those contract tests run against a stub of each provider, because testing__contract#tests-against-stub.
t12 (call): Each provider stub's expectations are checked against that provider's published API spec where one exists, because testing__contract#validate-against-artifact.
t13 (call): Every SMS provider passes one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
t14 (call): The black-box tests are written in Python, because the prompt says "written in Python with Django".
t15 (call): The unit tests are written in Python, because the prompt says "written in Python with Django".
t16 (call): Both kinds of test run on Django's own test runner, because the session's pick: ships with Django, nothing added.
t17 (call): Unit tests pass the current time in as data when deciding which reminders are due, because time-in-tests#how-tests-get-times.
t18 (call): The black-box tests control the clock and move it forward, because time-in-tests#how-tests-get-times; not past-dated data: past appointments get no reminders.
t19 (call): That clock is passed in where the test builds the app, never set through a setting the shipped app reads, because time-in-tests#controlled-clock-as-collaborator.
t20 (call): The feature's unhappy path is a moved appointment, because testing__black-box-integration#one-happy-one-unhappy; not a cancelled one: a move also needs rescheduling.

Here is how t20 ranks the failures a clinic could hit:
1. A moved appointment is reminded at its old time. **Wrong result:** the patient arrives at the wrong time. This is the top failure.
2. A cancelled appointment is still reminded. **Wrong result:** a wasted trip.
3. A reminder is sent twice. **Degraded.**
4. A timed-out reminder is shown to staff as sent, or as failed, when the opposite is true. **Degraded:** staff are misled.
5. No reminder is sent. **Degraded.**

Failures 2 to 5 each become scenarios in the stories whose rules they show.

## Questions

**t21:** Each day, a manager sees per clinic how many reminders were due, sent and failed. What does the manager do with those counts next? My pick is that they open the failed ones to see which patients missed a reminder.

**t22:** A single reminder fails because the provider timed out or rejected the number. What do staff do with that failed reminder next? My pick is that they phone the patient, and if the number was rejected, they correct it in the patient record. Nothing is re-sent automatically.

**t23:** Do you approve this happy-path draft? Clinic L stands for one of the Lisbon clinics. The text of the SMS is described rather than quoted, because its wording is a later question.

```gherkin
Scenario: a patient at a Lisbon clinic gets both reminders
  Given clinic L in time zone Europe/Lisbon, with reminders switched on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-10 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-09 10:30 Lisbon time, an SMS to +351912345678 naming L, 10 June 2027 and 10:30
  And the Europe provider received, at 2027-06-10 08:00 Lisbon time, an SMS to +351912345678 naming L, 10 June 2027 and 10:30
  And no other SMS to +351912345678 was received by either provider
```

**t24:** Do you approve this unhappy-path draft?

```gherkin
Scenario: a moved appointment is reminded only at its new time
  Given clinic L in time zone Europe/Lisbon, with reminders switched on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And the receptionist moved it on 2027-06-02 to 2027-06-17 10:30
  When the time reaches 2027-06-17 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, an SMS to +351912345678 naming 17 June 2027 and 10:30
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, an SMS to +351912345678 naming 17 June 2027 and 10:30
  And no SMS naming 10 June 2027 was received by either provider
```

After t21 to t24 are answered, I'll start the architecture phase. That phase covers:
- the SMS wording and language
- what happens to a booking made less than 24 hours ahead
- what counts as a timeout or a rejection, and what staff see for each
- how a patient's region is decided
- the rollout switch
- the background runner
- names

## Turn 2 (owner)

t21: Yes, they open the failed ones to see which patients missed a reminder, and follow up with that clinic if one clinic's failures stand out.
t22: Yes. Staff phone the patient, and for a rejected number they correct it in the patient record. Rejected numbers show up in a list on the clinic's admin page. Nothing is re-sent automatically.
t23: Approved.
t24: Approved.

## Turn 3 (session)

Phase 2 is complete. The happy and unhappy paths are approved (t23, t24), and staff follow-up is settled (t21, t22).

This is phase 3, Architecture. The calls below are settled by your prompt, your answers or a rule. Reply "t<n>: ..." to change any of them. The questions after them all need your answer before I draft any story.

## Calls

**Capabilities and data ownership**
t25 (call): Appointments, the existing booking of patients into slots, is one capability the system owns, because domain-first-packaging#identify-domains.
t26 (call): Reminders is a capability of its own, because domain-first-packaging#identify-domains.
t27 (call): It is named `reminders`, because domain-first-packaging#name-for-domain; the prompt uses "reminder" for one thing throughout.
t28 (call): Sending SMS through the providers is a capability of its own, because domain-first-packaging#identify-domains.
t29 (call): Appointments, reminders and the SMS capability never import one another, and a coordinator, the reminder sender, calls reminders and the SMS capability, because domain-first-packaging#no-sibling-domain-imports.
t30 (call): Appointments owns appointment data, and reminders reads it only through the appointment events that appointments stores, because boundary-communication#remove-back-doors.
t31 (call): Reminders owns the record of every planned reminder and every send attempt, because boundary-communication#single-owner.
t32 (call): The SMS capability owns which provider serves which region, because boundary-communication#single-owner.
t33 (call): The sender reads the patient's number at the moment it sends, not a copy taken at booking, because t22 "correct it in the patient record".

**Logic, interfaces and time**
t34 (call): Every decision the feature makes on data is a pure function, kept apart from the code that stores data, sends messages and serves pages, because compute-or-coordinate#logic-apart-from-collaborators.
t35 (call): The sender receives the clock, the providers and the store already set up, because testing__unit#collaborators-received-set-up.
t36 (call): Each provider sits behind one send interface, because the prompt says "We want to be able to switch providers".
t37 (call): Appointment times stay as the clinic's local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
t38 (call): The 08:00 reminder is computed in the clinic's own zone, because the prompt says "08:00 on the day of the appointment, in the clinic's local time".
t39 (call): The 24-hour reminder is due 24 elapsed hours before the appointment, because the prompt says "24 hours before their appointment"; not same local time the day before: an hour off at clock changes.
t40 (call): Each moment a reminder is due is converted to UTC when it is planned, because utc-computation#convert-to-utc-on-entry.
t41 (call): The manager's counts group reminders by the clinic-local date they were due, because t3 "per clinic each day".
t42 (call): The due-time unit tests use clinics east and west of UTC, at moments that fall on different dates, because utc-computation#test-east-and-west.
t43 (call): The sender's tests run with the machine's zone set east of UTC and again west of it, because utc-computation#run-tests-in-other-zones.

**Order of events and sending**
t44 (call): A booking, move or cancellation stores its appointment event in the same transaction as the change it records, because design-for-replay#act-only-after-stored.
t45 (call): A bulk move stores all of its appointment events in one write, because tenets/design-for-replay.md, Many records at once.
t46 (call): Reminders are planned and withdrawn only by a reaction that reads appointment events in order from its stored checkpoint, because design-for-replay#state-only-from-projectors.
t47 (call): The sender stores an "attempt started" event before it calls a provider, because design-for-replay#act-only-after-stored.
t48 (call): The provider's answer is stored as its own event before anything acts on it, because design-for-replay#outside-effect-once-per-event.
t49 (call): An appointment change and a send attempt for the same appointment can never happen at the same time, because the prompt says "including when many are moved at once".
t50 (call): The only thing the feature changes at a provider is the SMS it sends, because the prompt says "Reminders go out through the right provider".
t51 (call): A worker process separate from the web process runs the sender once a minute, because the session's pick: 08:00 sends need minute-level timing.
t52 (call): The worker uses Postgres as its only queue, because the session's pick: no new infrastructure to run.
t53 (call): All reminder data is stored in Postgres, because the prompt says "Django and Postgres".

**Rollout, signals and structure**
t54 (call): No reminder is sent for a clinic whose switch is off, and this is checked at the moment of sending, because flag-your-changes#wire-behind-flag-off.
t55 (call): The switch is per clinic, starting with the two Lisbon clinics, because flag-your-changes#activate-progressively.
t56 (call): The switch is named `sms_reminders`, and true means that clinic's reminders go out, because flag-your-changes#name-and-classify-flag.
t57 (call): Each slice ships and rolls back on its own, and switching a clinic off reverts what that clinic sees, because many-more-much-smaller-steps#shared-rollback-fate.
t58 (call): No story mixes structural and behavioural change, because many-more-much-smaller-steps#mixed-structural-behavioral.
t59 (call): The worker logs one structured event per pass and one per attempt, each carrying the clinic, the reminder kind and the outcome, because dont-fly-blind#no-failure-signals.
t60 (call): The manager page shows the due count next to the sent and failed counts, never sent alone, because dont-fly-blind#vanity-metrics.
t61 (call): The manager page shows when the sender last ran, because dont-fly-blind#no-failure-signals.
t62 (call): Each package exports only what another package calls, because intentionally-public#default-unexported.
t63 (call): Reminders exports `reminders.Planned` (one reminder planned for an appointment) and `reminders.Attempt` (one try at sending it), because domain-first-packaging#exports-extend-package-name.
t64 (call): The feature's reasoning is kept in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.
t65 (call): The manager page shows one clinic-local day at a time, today by default, because the session's pick: every day stays reachable.

**Slices**
t66 (call): Slice 0 adds the worker process on your PaaS, which runs once a minute and logs each pass and nothing else, because thin-vertical-slice#needs-slice-zero.
t67 (call): Each part the prompt names becomes its own vertical slice, with the 24-hour reminder first, because thin-vertical-slice#one-slice-not-split.

The slices t67 produces, in order:
- Slice 0: the worker.
- Slice 1, the walking skeleton: the 24-hour reminder via the Europe provider, at a clinic that is switched on.
- The 08:00 reminder.
- A single move.
- A cancellation.
- A bulk move.
- The rest-of-world provider.
- Changing a region's provider.
- The rejected-number list.
- Timeouts.
- Managers' daily counts.
- Switching a clinic on while it already has bookings.

## Questions

**t68: What should the SMS capability be called?** You can pick one of these names or give your own:
- `sms`: names the channel. Its weakness is that it says nothing about choosing between providers.
- `texting`: reads naturally. It hides that this is about outside providers.
- `messaging`: suggests chat or email too, which this capability doesn't do.
- `sms_gateway`: stresses the handoff to providers. "Gateway" is a technical role, not a business noun.
- `outbound_sms`: precise. It's long, and it implies an inbound side exists.

I recommend `sms` (domain-first-packaging#name-for-domain). Its exports would be `sms.Provider` and `sms.Outcome`.

**t69: Does the app already send SMS through these two providers today, for anything?** If it does, where in the code? The answer decides whether the provider adapters are new or reused (earned-abstraction#search-before-implementing).

**t70: Does each provider accept an idempotency key?** This is a client reference the provider uses to drop a repeated request.

**t71: When a provider times out, what happens?** A timeout doesn't tell us whether the SMS went out.
- (a) Never retry. Record the reminder as "unknown if sent" and list it for staff next to rejected numbers.
- (b) Retry using the same idempotency key, up to the appointment time. This is only possible if t70 is yes.

My pick is (b) if t70 is yes and (a) if it is no. Related: should a failure that proves nothing was sent, such as a refused connection, be retried? My pick is yes, up to the appointment time.

**t72: Does "sent" on the manager page mean the provider accepted the SMS, or that it reached the phone?** Showing delivery needs the providers to call back into the app. My pick is accepted.

**t73: What decides a patient's region?**
- (a) The country code of the patient's phone number, looked up in a table that maps countries to providers.
- (b) The clinic's country.
- (c) The patient's address.

My pick is (a). Under (a), the table starts with European countries mapped to the Europe provider.

**t74: Who changes which provider serves a region, and how?**
- (a) Your staff, in the Django admin, effective from the next send.
- (b) A setting, changed by redeploying.

My pick is (a).

**t75: An appointment is booked or moved after one of its reminders' times has already passed. What happens to that reminder?** For example, the appointment is booked 10 hours ahead.
- (a) It is skipped. Only reminders still in the future are sent.
- (b) It is sent at once.

Also, should an appointment at or before 08:00 get the 08:00 reminder? My picks are (a), and no.

**t76: A reminder naming the old time has already gone out, and then the appointment is moved or cancelled. Does the patient get anything?**
- (a) Nothing more than the reminders for the new time.
- (b) A new "your appointment has changed / been cancelled" SMS.

My pick is (a). Under that pick, change notices are out of scope.

**t77: What counts as "the same reminder" for rule 3?** My pick: the same appointment, the same kind, and the same appointment time named in the text. Under that pick, a move to a new time gets new reminders. A move back to a time that was already reminded does not send that reminder again.

**t78: Is the per-clinic switch temporary or permanent?**
- (a) A rollout flag, removed once every clinic is on.
- (b) A permanent setting, so a clinic can turn reminders off for good.

Your "the clinic decides" in t2 could point to (b). My pick is (a).

**t79: Who flips the switch for a clinic?** My pick is your staff, in the Django admin.

**t80: When a clinic is switched on, do appointments it has already booked get reminders?** My pick is yes, for future appointments, with t75 applied to any reminder whose time has passed.

**t81: What is the exact text of each reminder, and in which language?** Please give the wording for the 24-hour reminder and the 08:00 reminder at the Lisbon clinics. Mark where the clinic name, date and time go.

**t82: A patient has no mobile number, or one that fails our own format check before reaching any provider. What happens?** My pick is that nothing is sent and the patient appears in the same admin list as rejected numbers.

**t83: How should the existing appointment rows be updated?** Today the booking code updates appointment rows in place. t44 adds a stored event beside each change, but the rows themselves would still be written directly, not built from the events.
- (a) Accept that for the existing code. This breaks design-for-replay#state-only-from-projectors, so I'd record it as your decision, with your reason in your words.
- (b) First move booking onto events with a projector, as structural stories that land before slice 1.

My pick is (a). If you pick it, please give your reason.

**t84: When the worker stops running, who is told?**
- (a) Only the manager page, through t61's "last ran" time.
- (b) Also an alert to your engineering team.

My pick is (b). If you pick it, which alerting do you use today?

## Turn 3 (owner)

t68: Your call, tell me what you pick and why.

t69: No, the app sends no SMS today, so the provider adapters are new.

t70: Yes, both providers accept a client reference and drop a repeated request that carries it.

t71: (b): retry with the same key, up to the appointment time. Yes, also retry failures that prove nothing was sent, up to the appointment time.

t72: Accepted by the provider.

t73: (a): the country code of the patient's phone number.

t74: (a): our staff, in the Django admin, effective from the next send.

t75: (a): skip it. An appointment booked less than 24 hours ahead gets only the 08:00 reminder, if that is still ahead. No 08:00 reminder for appointments at or before 08:00.

t76: (a): nothing more. Change notices are out of scope.

t77: Agreed: same appointment, same kind, same appointment time.

t78: (a): a rollout flag, removed once every clinic is on.

t79: Our staff, in the Django admin.

t80: Yes, for future appointments, with t75 applied.

t81: 24-hour reminder: "Reminder: you have an appointment at {clinic} on {date} at {time}." 08:00 reminder: "Reminder: your appointment at {clinic} is today at {time}." The language and the date format for Lisbon are not decided yet, so leave them to your rules or a later decision.

t82: Agreed: nothing is sent, and the patient appears in the same admin list as rejected numbers.

t83: Your call, tell me what you pick and why.

t84: (b): also alert engineering. Today we use our PaaS's built-in alerts, which email the engineering team.

## Turn 4 (session)

The two items you handed back (t68 and t83) are settled below. One of them changes an earlier call. After that come the remaining calls, three questions and all thirteen draft stories.

## Calls

t85 (call): The SMS capability is named `sms`, because the session's pick, owner deferred: it names the channel it owns.
t86 (call): Appointment rows are written only by a projector of stored appointment events, because design-for-replay#state-only-from-projectors.

What t86 changes:
- A structural story (story 2) moves booking, moving, cancelling and bulk moving onto stored events before slice 1 starts.
- t44 now reads: the event is stored first, and the appointment row follows from it.
- The design rule settled t83, so it's not recorded as your decision.

t87 (call): The reminders are written in English, because the session's pick, owner deferred: matches the wording you gave.
t88 (call): The date is written like "10 June 2027" and the time in 24-hour form like "10:30", because the session's pick, owner deferred: no day/month order to misread.
t89 (call): Each reminder's client reference is "reminders-" followed by the reminder's id, because tenets/design-for-replay.md, Outside work that cannot be undone.
t90 (call): A retry goes to the same provider as the reminder's first attempt, because t71 "retry with the same key"; not the current provider: the key only dedupes there.
t91 (call): Every failure except the provider refusing the number is retried, because t71.
t92 (call): Each retry waits twice as long as the one before, up to a cap, because the session's pick: lets a struggling provider recover.
  - Size: the first retry comes after 1 minute, and the wait is capped at 30 minutes.
t93 (call): A reminder that is past due and still being retried is listed for staff as "still trying", because the prompt says "When a provider times out or rejects a number, staff can find out".
t94 (call): "Failed" on the manager page counts reminders whose number was refused, reminders that couldn't be sent at all, and reminders that gave up, because t3 "how many were due, sent and failed".
t95 (call): Europe is a list of country calling codes your staff edit, and every other code counts as the rest of the world, because the prompt says "one for Europe and one for the rest of the world".
t96 (call): A number's country code and validity are read with the `phonenumbers` library, because the session's pick: widely used and maintained.
t97 (call): The PaaS alerts email engineering when the worker stops logging passes, because t84.
  - Size: after 5 minutes without a pass.
t98 (call): The PaaS alerts also email engineering when a reminder stays unsent past its moment, because dont-fly-blind#no-failure-signals.
  - Size: after 15 minutes.
t99 (call): The manager page lists only clinics with `sms_reminders` on, because the session's pick: nothing to show elsewhere.
t100 (call): The Lisbon clinics are switched on only after story 8 (the rest-of-world provider) has landed, because the prompt says "through the right provider for the patient's region".
t101 (call): The `sms_reminders` flag is removed in a change of its own once every clinic is on, because flag-your-changes#remove-rollout-flags.
t102 (call): A reminder whose moment falls in the same minute as the booking is still sent, because t75 "booked less than 24 hours ahead"; not skipped: that would contradict t75's wording.

## Questions

**t103: How long does a refused or failed reminder stay in the list on the clinic's admin page?** My pick is that it stays until its appointment has passed, including after staff correct the number. None of the drafts below depends on the answer. Your answer will add one scenario to story 10.

**t104: Do you approve the thirteen drafts below?** You can also send changes per story.

**t105: What should the file be called?** I'd pick `docs/sms-reminders.md`.

I couldn't load the workflow:feedback skill in this session, so there's no feedback counts line.

---

### 1. Slice 0: Run a reminder worker beside the web process
For the people who run the system. It adds the worker that every reminder story uses and does no business work.

Acceptance:
- The PaaS runs a worker process from the same release as the web process.
- The worker logs one structured "reminder worker pass" event per minute.
- When the worker has logged no pass for 5 minutes, the PaaS emails the engineering team.

Black-box: none.

### 2. Record each appointment change as a stored event (structural)
Booking, moving, cancelling and bulk moving each store an appointment event, and a projector writes the appointment rows from those events. Story 3 and every later reminder story read these events.

Acceptance:
- Every existing test of booking, moving, cancelling and bulk moving passes unchanged.
- Every appointment that exists before the migration has a stored event that it can be rebuilt from.
- Rebuilding the appointment rows from the stored events gives the same rows.

Constraints:
- Two receptionists booking the same slot get the same outcome they get today.
- A bulk move stores all of its events in one write, so a failure part way stores none of them.
- A receptionist sees their change on the next page load, as they do today.

Notes: I can't estimate the size without the code. If it goes over about 250 changed lines (the limit for concurrency work), cut it into one structural story per action.

Black-box: none.

### 3. Slice 1, the walking skeleton: Remind a patient the day before their appointment
As a clinic owner, I need each patient texted 24 hours before their appointment, so that fewer appointments are missed.

Out of scope: the 08:00 reminder; moves and cancellations; failures.

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon
  And patient P with mobile number +351912345678

Scenario: a patient booked well ahead is reminded 24 hours before
  Given sms_reminders is on for L
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the Europe provider received, at 2027-06-09 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 10 June 2027 at 10:30." for +351912345678
  And no other SMS to +351912345678 was received by either provider

Scenario: the reminder keeps 24 hours across the clock change
  Given sms_reminders is on for L
  And P's appointment at L at 2027-03-28 10:30, booked by the receptionist on 2027-03-20
  When the time reaches 2027-03-28 00:00 in Lisbon
  Then the Europe provider received, at 2027-03-27 09:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 28 March 2027 at 10:30." for +351912345678

Scenario Outline: a late booking gets the day-before reminder only if 24 hours remain
  Given sms_reminders is on for L
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist at <booked>
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then the Europe provider received the day-before reminder for +351912345678 <when>

  Examples:
    | booked           | when                            |
    | 2027-06-09 10:29 | at 2027-06-09 10:30 Lisbon time |
    | 2027-06-09 10:30 | at 2027-06-09 10:30 Lisbon time |
    | 2027-06-09 10:31 | never                           |

Scenario: a clinic switched off before the reminder's moment sends nothing
  Given sms_reminders is on for L
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And staff switched sms_reminders off for L on 2027-06-05
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then neither provider received an SMS to +351912345678
```
Black-box: the booked-well-ahead scenario, which is the first half of the epic's happy path.

Constraints: an "attempt started" event is stored before the provider is called (t47).
Notes: until story 8 lands, every number goes to the Europe provider (t100).
Depends on: 1, 2.

### 4. Remind a patient at 08:00 on the day of their appointment
As a clinic owner, I need each patient texted at 08:00 clinic time on the day of their appointment, so that fewer appointments are missed.

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678

Scenario: a patient is reminded at 08:00 on the day
  Given P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678

Scenario Outline: the morning reminder is sent only while 08:00 is ahead and before the appointment
  Given P's appointment at L at <appointment>, booked by the receptionist at <booked>
  When the time reaches <appointment> in Lisbon
  Then the Europe provider received the morning-of reminder for +351912345678 <when>

  Examples:
    | appointment      | booked           | when                            |
    | 2027-06-10 10:30 | 2027-06-09 22:00 | at 2027-06-10 08:00 Lisbon time |
    | 2027-06-10 10:30 | 2027-06-10 07:59 | at 2027-06-10 08:00 Lisbon time |
    | 2027-06-10 10:30 | 2027-06-10 08:00 | at 2027-06-10 08:00 Lisbon time |
    | 2027-06-10 10:30 | 2027-06-10 08:01 | never                           |
    | 2027-06-10 08:00 | 2027-06-01 09:00 | never                           |
    | 2027-06-10 08:01 | 2027-06-01 09:00 | at 2027-06-10 08:00 Lisbon time |
```
Black-box: the epic's happy path, which this story completes.
Depends on: 3.

### 5. Remind a patient of the new time when their appointment is moved
As a clinic owner, I need a moved appointment reminded only at its new time, so that fewer appointments are missed.

Out of scope: any "your appointment changed" message (t76).

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment A at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01

Scenario: a moved appointment is reminded only at its new time
  Given the receptionist moved A on 2027-06-02 to 2027-06-17 10:30
  When the time reaches 2027-06-17 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
  And no SMS naming "10 June 2027" was received by either provider

Scenario: a move after the day-before reminder brings no change notice
  Given the receptionist moved A on 2027-06-09 12:00 to 2027-06-17 10:30
  When the time reaches 2027-06-17 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
  And no other SMS to +351912345678 was received after 2027-06-09 12:00

Scenario: a move to less than 24 hours ahead gets only the morning reminder
  Given the receptionist moved A on 2027-06-09 12:00 to 2027-06-10 09:00
  When the time reaches 2027-06-10 09:00 in Lisbon
  Then the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 09:00." for +351912345678
  And no other SMS to +351912345678 was received after 2027-06-09 12:00

Scenario: a move back to a time already reminded does not repeat that reminder
  Given the receptionist moved A on 2027-06-09 11:00 to 2027-06-11 10:30
  And the receptionist moved A on 2027-06-09 11:30 back to 2027-06-10 10:30
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then the Europe provider received "Reminder: you have an appointment at Lisbon Central on 10 June 2027 at 10:30." for +351912345678 once
  And the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
```
Black-box: the first scenario, which is the epic's unhappy path.

Constraints: a change to an appointment and a send attempt for that same appointment can't happen at the same time (t49).
Depends on: 4.

### 6. Stop reminding a patient whose appointment is cancelled
As a clinic owner, I need a cancelled appointment never reminded, so that patients don't come for nothing.

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment A at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01

Scenario: a cancelled appointment gets no reminder
  Given the receptionist cancelled A on 2027-06-02
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then neither provider received an SMS to +351912345678

Scenario: a cancellation after the day-before reminder stops the morning reminder
  Given the receptionist cancelled A on 2027-06-09 12:00
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then no SMS to +351912345678 was received after 2027-06-09 12:00
```
Black-box: none.

Constraints: same as story 5 (t49).
Depends on: 5.

### 7. Keep reminders right when a doctor's appointments are moved together
As a clinic owner, I need every appointment in a bulk move reminded only at its new time, so that fewer appointments are missed.

```gherkin
Scenario: a bulk move reminds each patient only at the new time
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And patient Q with mobile number +351912345679
  And P's appointment with doctor D at L at 2027-06-10 10:30, booked on 2027-06-01
  And Q's appointment with doctor D at L at 2027-06-10 11:30, booked on 2027-06-01
  And staff moved D's appointments on 2027-06-10 to 2027-06-17, keeping their times, on 2027-06-08
  When the time reaches 2027-06-17 12:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-16 11:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 11:30." for +351912345679
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 11:30." for +351912345679
  And no SMS naming "10 June 2027" was received by either provider
```
Black-box: this scenario.

Constraints: same as story 5 (t49), for every appointment in the move.
Depends on: 5.

### 8. Send reminders to numbers outside Europe through the rest-of-world provider
As a clinic owner, I need each reminder sent through the provider for the patient's region, so that patients with non-European numbers are reminded too.

```gherkin
Scenario Outline: the provider is chosen by the number's country code
  Given Europe's list holds country codes 351 and 34
  And clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number <number>
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the <provider> provider received the day-before reminder for <number>

  Examples:
    | number         | provider      |
    | +351912345678  | Europe        |
    | +34612345678   | Europe        |
    | +12025550123   | rest-of-world |
    | +447700900123  | rest-of-world |
```
- Staff can add country codes to Europe's list, and remove them, in the Django admin.

Black-box: the +12025550123 row.
Depends on: 3.

### 9. Let staff change which provider serves a region
As a clinic owner, I need staff to switch a region's provider without a deploy, so that reminders keep going out when a provider is replaced.

```gherkin
Scenario: a region's new provider is used from the next send
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And staff set Europe's provider to the rest-of-world provider on 2027-06-05
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the rest-of-world provider received the day-before reminder for +351912345678
  And the Europe provider received nothing
```
Black-box: none.
Depends on: 8.

### 10. Show staff the patients a reminder could not reach
As a clinic owner, I need staff to see each patient whose reminder could not be sent, so that they can phone the patient instead.

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on

Scenario: a number the provider refuses is listed and not retried
  Given patient P with mobile number +351912345678
  And the Europe provider refuses +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then L's admin page lists P, +351912345678, 10 June 2027 10:30, the day-before reminder and "number refused by provider"
  And the Europe provider received one request for P's day-before reminder

Scenario Outline: a number we cannot send to is listed and nothing is sent
  Given patient Q with mobile number <number>
  And Q's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then L's admin page lists Q with "<reason>"
  And neither provider received a request for Q

  Examples:
    | number  | reason                       |
    | none    | no mobile number             |
    | "12345" | not a valid mobile number    |

Scenario: a corrected number is used for the next reminder
  Given patient P with mobile number +351912345678
  And the Europe provider refuses +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And staff corrected P's number to +351912345670 on 2027-06-09 13:00
  When the time reaches 2027-06-10 08:30 in Lisbon
  Then the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345670
```
Black-box: the refused-number scenario.
Depends on: 9, because it changes the same sending code.

### 11. Keep trying a reminder the provider did not answer, without sending it twice
As a clinic owner, I need a reminder that the provider did not answer retried safely, so that patients are reminded once even when a provider struggles.

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01

Scenario Outline: a failure other than a refused number is retried with the same reference
  Given the Europe provider <answer> on its first request for P's day-before reminder
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the Europe provider received a second request for P's day-before reminder at 2027-06-09 10:31 Lisbon time
  And both requests carry the client reference of P's day-before reminder

  Examples:
    | answer                  |
    | times out               |
    | refuses the connection  |
    | answers with an error   |

Scenario: a reminder still being retried is shown to staff
  Given the Europe provider times out on every request
  When the time reaches 2027-06-09 10:45 in Lisbon
  Then L's admin page lists P's day-before reminder with "provider did not answer, still trying"

Scenario: retrying stops at the appointment time
  Given the Europe provider times out on every request
  When the time reaches 2027-06-10 12:00 in Lisbon
  Then no request for P's day-before reminder was received after 2027-06-10 10:30 Lisbon time
  And L's admin page lists P's day-before reminder with "provider did not answer, gave up"

Scenario: a worker stopped before recording the provider's answer retries with the same reference
  Given the worker stopped after the Europe provider accepted P's day-before reminder and before recording it
  When the worker runs again
  Then the Europe provider received a second request carrying the client reference of P's day-before reminder

Scenario: a retry stays with the reminder's first provider
  Given the Europe provider times out on its first request for P's day-before reminder
  And staff set Europe's provider to the rest-of-world provider on 2027-06-09 10:30
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the Europe provider received the second request for P's day-before reminder
  And the rest-of-world provider received no request for P's day-before reminder
```
- When a reminder is still unsent 15 minutes after its moment, the PaaS emails the engineering team.

Black-box: the "times out" row.
Depends on: 10.

### 12. Show managers each day whether reminders are working
As a manager, I need each clinic's reminders for a day counted as due, sent and failed, so that I can follow up with a clinic whose failures stand out.

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And clinic M "Lisbon Norte" in time zone Europe/Lisbon, with sms_reminders on

Scenario: a day's reminders are counted per clinic
  Given P's, Q's and R's day-before reminders at L were due on 2027-06-09
  And the Europe provider accepted P's and Q's
  And the Europe provider refused R's number
  When the manager opens the reminders page for 2027-06-09
  Then L's row shows due 3, sent 2, failed 1
  And M's row shows due 0, sent 0, failed 0

Scenario: the failed count opens the failed reminders
  Given R's day-before reminder at L, due on 2027-06-09, was refused by the Europe provider
  When the manager opens L's failed reminders for 2027-06-09
  Then the list shows R, R's number, the appointment's date and time, and "number refused by provider"

Scenario: a reminder counts on the clinic-local date it was due
  Given P's day-before reminder at L was due at 2027-06-09 23:30 UTC
  When the manager opens the reminders page for 2027-06-10
  Then L's row shows due 1

Scenario: a reminder still being retried is due but not yet sent or failed
  Given P's day-before reminder at L, due on 2027-06-09, is still being retried
  When the manager opens the reminders page for 2027-06-09
  Then L's row shows due 1, sent 0, failed 0
```
- The page shows when the sender last ran.
- A receptionist who opens the page gets 403.

Black-box: the per-clinic counts scenario.
Depends on: 11.

### 13. Remind patients already booked when a clinic is switched on
As a clinic owner, I need a clinic's existing bookings reminded from the moment it is switched on, so that its patients miss fewer appointments from day one.

```gherkin
Scenario Outline: switching on plans reminders for future appointments
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders off
  And patient P with mobile number +351912345678
  And P's appointment at L at <appointment>, booked by the receptionist on 2027-06-01
  And staff switched sms_reminders on for L at 2027-06-09 12:00
  When the time reaches 2027-06-12 00:00 in Lisbon
  Then P's day-before reminder was <day before>
  And P's morning-of reminder was <morning of>

  Examples:
    | appointment      | day before                            | morning of                            |
    | 2027-06-11 10:30 | received at 2027-06-10 10:30 Lisbon time | received at 2027-06-11 08:00 Lisbon time |
    | 2027-06-10 10:30 | never received                         | received at 2027-06-10 08:00 Lisbon time |
    | 2027-06-09 15:00 | never received                         | never received                         |
```
Black-box: none.
Depends on: 4.

### Dependencies
There are two lanes, and they can run in parallel after story 3:
- **Planning:** 4 → 5 → 6 → 7, then 13 after 4.
- **Sending:** 8 → 9 → 10 → 11 → 12.

Stories 1 and 2 can run in parallel. Story 3 needs both.

The two lanes both add migrations to the `reminders` app. Whichever merges second renumbers its migrations. The epic will record that.

Once t103 to t105 are answered, I'll write the whole thing to that file. The epic section will hold:
- the goal, out-of-scope lines and assumptions
- the verification (t5–t24)
- the architecture, with every call and its source
- the shared event names, and which reasons count as failed

The stories come after it, then the dependency summary.

## Turn 4 (owner)

t103: Keep it until the appointment has passed, even after staff correct the number.
t104: Yes, I approve all thirteen as drafted.
t105: That's your call. Tell me what you pick and why, and keep it to one markdown file.

## Turn 5 (session)

The design and all thirteen stories are written to `docs/sms-reminders.md`.

t106 (call): The file is `docs/sms-reminders.md`, because the session's pick, owner deferred: it names the feature the file holds.

**What's in the file:**
- **Epic:** your goal sentence, the exit test from t3, and the out-of-scope lines from t2 and t76. It also lists the assumptions about your code from t4, with the facts you stated marked as yours. There are no open decisions left.
- **Verification (t5–t24):** where the tests enter the app, what they check, what is stubbed, the language and test runner, and how the tests get their times. It also has the failure ranking behind the unhappy path, and the happy and unhappy paths you approved.
- **Architecture:** every design choice, each with what was decided and who decided it. That is the strategy step cited, your answer, "the session's pick, owner deferred" for the four items you handed back (t68, t81, t83, t105), or "the session's pick" for builder's choices. Two citations point to sections of the design-for-replay rule that have no id, and the file says so on its own line.
- **Shared contracts:** event names, reminder kinds, the reasons shown to staff, and which reasons count as failed. It also says that whichever lane merges second renumbers its migrations.
- **Stories:** the thirteen stories you approved in t104, plus your t103 answer. That answer is a new example table in "Show staff the patients a reminder could not reach": a refused reminder is still listed at 10:30 on the appointment day, even after the number is corrected, and is gone at 10:31.
- **Dependency summary:** after the first three stories there are two lanes, one for planning reminders and one for sending them, and they can run in parallel.

**Two things to keep in mind:**
- **The appointment-events story is the biggest unknown.** It moves booking, moving and cancelling onto stored events, and I couldn't estimate its size without your code. If it goes over about 250 changed lines, the story says to cut it into one story per action.
- **No feedback counts.** I couldn't load the workflow:feedback skill in this session, so no feedback was run.

## Turn 5 (owner)

DONE

