# Session P02

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

No code is checked out here: the working directory has no `manage.py` or Django project. So for now I'm working from your description. I've loaded the skill's strategy index and the phase guide. We're in phase 1, Goal. Please answer each thread as `t<n>: …`.

**t1.** Can I read the Django codebase? If it exists somewhere, give me the path. I'd use it to check the appointment, clinic and patient models, how phone numbers and regions are stored, how staff move appointments in bulk today, and how roles (receptionist, staff, manager) are told apart. If it can't be shared, I'll ask about those facts when we reach them.

**t2.** Who is this for, and why do they want it? Here is my draft, for you to correct:

> As a **clinic owner**, I need **each patient reminded by SMS before their appointment**, so that **fewer patients miss their appointment**.

What I most need is the single reason in "so that". Is it fewer no-shows? Or is it something else, such as fewer phone calls to reception, or slots freed up early enough to rebook? If two reasons are real, tell me which one comes first. The other becomes its own epic in the same file.

Here is how I'd sort your eight items under that sentence:
- Items 1 and 2 are two kinds of reminder, so they're parts of this one feature.
- Items 3 to 6 are checks on the reminders: sent once, kept in step with moves, sent by the right provider, failures visible to staff.
- Item 7 also looks like a check to me, since a manager wouldn't want "are reminders working" without reminders.
- Item 8 is a question of how it ships, so I'll settle it in the design.

Tell me if you see any of these as a separate feature in its own right.

**t3.** Here's my proposed "not this" list. Strike or keep each line, or add your own:
- Patients replying to the SMS to confirm, cancel or move their appointment.
- Reminders by any channel other than SMS, such as email or push.
- Clinics writing or editing their own reminder wording.
- Changing how receptionists book slots, including two receptionists racing for the same slot.

**t4.** In one sentence, what will be true after this ships that isn't true today?

Once t4 is answered I'll move on to how we'll verify it, then the design questions. I'll ask those design questions before drafting anything. They include the rollout, providers, time zones, and what counts as a failed send.

## Turn 1 (owner)

t1: No, the codebase can't be shared here; ask me about those facts when you reach them.

t2: Your draft is right: the reason is fewer no-shows. Items 1–8 all sit under that one feature as you sorted them; none is a separate epic.

t3: Keep all four lines.

t4: Patients at clinics where it's switched on get an SMS 24 hours before and at 08:00 clinic time on the day, exactly once each, matching their current appointment.

## Turn 2 (session)

Here is phase 2, verification. I read these strategies before settling the calls below:
- `testing`
- `testing__black-box-integration`
- `testing__contract`
- `compliance-test-suites`
- `time-in-tests`

**Calls.** Each stands on its source. Rework any of them with `t<n>: …`.

- t5 (call): The tests that drive the entry point are written in Python, because "It is written in Python with Django and Postgres".
- t6 (call): The black-box tests control the clock and move it forward, because time-in-tests#how-tests-get-times (behaviour that unfolds as time passes); not fixed old data: due times sit near now.
- t7 (call): The controlled clock is passed in where the reminder run is built, and no setting in the shipped app overrides "now", because time-in-tests#controlled-clock-as-collaborator.
- t8 (call): The reminder run reads the clock once per pass and hands that instant to every decision, because time-in-tests#clock-in-coordination-only.
- t9 (call): Which reminders are due, at what instant in clinic local time, and through which provider are unit-tested with "now" passed in as data, because testing#push-tests-down.
- t10 (call): The black-box tests run Django, Postgres and the reminder run for real and stub both SMS providers at the network, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): The feature has one happy and one unhappy black-box scenario, both through the staff web pages, because testing#budget-each-layer.
- t12 (call): Each provider gets consumer contract tests covering only send, its timeout and its rejected-number response, because testing__contract#identify-what-you-use.
- t13 (call): Both provider adapters pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.

**Questions.** Please answer each one.

**t14.** I need to know how staff drive the app today. How do receptionists book, and how do staff move many appointments at once? Are they server-rendered Django form pages, a JSON API behind a JS front end, or something else? Roughly which URLs or views? My pick for the test's entry point is whatever those pages POST to.

**t15.** How are tests run today: pytest with pytest-django, or `manage.py test`? Do any tests already drive the app over HTTP with Django's test client? My pick is to use whichever runner exists, for both the unit tests and the black-box tests.

**t16.** Which two SMS providers do you use? Does either publish an API spec, such as OpenAPI? If one does, I'd check the contract tests against it as well (testing__contract#validate-against-artifact).

**t17.** Which failure should the black-box unhappy scenario cover? I ranked the failures, and the top two tie as wrong results:
- **(a) Moved appointment, old time.** A patient whose appointment was moved, as part of a bulk move, gets a reminder for the old time. They come on the wrong day, which is exactly the no-show this feature exists to prevent.
- **(b) Cancelled appointment still reminded.** The patient comes in for nothing.

My pick is (a), because the bulk move is where it's most likely to happen. Case (b) still becomes a scenario in its story, proven in unit tests.

**t18.** Do you approve this draft of the happy path? Times are in clinic local time:

```gherkin
Scenario: a booked patient gets each reminder once
  Given clinic C with reminders switched on
  And patient P whose region is Europe
  And a receptionist booked P at C for 14:00 on 2031-03-12
  When time passes to 15:00 on 2031-03-12
  Then the Europe provider received a 24-hour reminder to P at 14:00 on 2031-03-11
  And the Europe provider received a day-of reminder to P at 08:00 on 2031-03-12
  And no other message to P was sent
```

If you pick (a) at t17, here is the unhappy path to match:

```gherkin
Scenario: a bulk-moved appointment is reminded at its new time only
  Given clinic C with reminders switched on
  And patient P whose region is Europe
  And a receptionist booked P at C for 14:00 on 2031-03-12
  And staff moved all of that day's appointments with P's doctor to 2031-03-14, P's to 10:00
  When time passes to 11:00 on 2031-03-14
  Then the Europe provider received a 24-hour reminder to P at 10:00 on 2031-03-13
  And the Europe provider received a day-of reminder to P at 08:00 on 2031-03-14
  And no other message to P was sent
```

**What the actor does with each output next.** The feature produces three kinds of output. Please answer each:

**t19.** A patient receives a reminder SMS. What does the patient do with it next? My guess is that they read it and come in. If they can't make it, they phone the clinic, since replying by SMS is out of scope (t3).

**t20.** Staff see that one patient's reminder failed, either through a timeout or a rejected number. What do staff do with it next? My guess is that they phone the patient and correct the number on the patient's record, and the reminder is then tried again if the appointment hasn't happened yet.

**t21.** A manager sees how reminders are doing at their clinic. What does the manager do with it next? My guess is that if many are failing, they report it to you. You then switch the provider for that region, or switch reminders off for that clinic.

Once t18 is approved and t14–t17 and t19–t21 are answered, I'll move on to the design questions.

## Turn 2 (owner)

t14: Server-rendered Django form pages. Receptionists book from the clinic's day calendar (a booking form under /clinic/<id>/appointments/new/), and staff do bulk moves from a "move doctor's day" form under /clinic/<id>/doctors/<id>/move/.

t15: pytest with pytest-django. A few existing tests already drive the booking pages with Django's test client.

t16: One European provider and one global provider. The global one publishes an OpenAPI spec. The European one only has HTML docs.

t17: (a), the bulk-moved appointment.

t18: Approved, with one fix. Both scenarios should say the booking was made more than 24 hours ahead, for example on 2031-03-01. A booking made less than 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead. The bulk move should likewise happen before 10:00 on 2031-03-13.

t19: Yes. They read it and come in. If they can't make it, they phone the clinic.

t20: Staff see failures in a list on the clinic's admin page. They phone the patient and correct the number. The reminder is retried only if it is still ahead and was never sent; a duplicate is worse than a miss. After a timeout, never resend unless we know the first one didn't go out.

t21: The manager sees, per clinic and per day, how many reminders were due, sent and failed. If many fail, they report it to me. I then switch that region's provider or switch reminders off for that clinic.

## Turn 3 (session)

Phase 3, architecture. I read every rule file the phase cites. Calls come first, one per line; you can rework any of them with `t<n>: …`. Questions follow. I won't draft any story until every question is answered.

### Calls

**Capabilities and structure**
- t22 (call): The system owns a reminders capability, a Django app named `reminders`, because domain-first-packaging#identify-domains, from "Owners want SMS reminders for patients".
- t23 (call): The system owns a second capability that sends one SMS through the provider set for a region, because domain-first-packaging#identify-domains, from "We use two SMS providers … We want to be able to switch providers". Its name is question t66.
- t24 (call): Booking stays the existing capability that owns appointments, because "Receptionists book patients into slots".
- t25 (call): Booking, reminders and the SMS capability never import one another; the booking views and the reminder run coordinate between them, because domain-first-packaging#no-sibling-domain-imports.
- t26 (call): Each capability is its own top-level Django app, because structure-is-intent#tree-shows-boundaries.
- t27 (call): The reminders app names each stored fact as a past-tense event that doesn't repeat "reminder", such as `reminders.Sent`, because domain-first-packaging#exports-extend-package-name.
- t28 (call): Each app exports only what the views, the reminder run and the staff pages call, because intentionally-public#default-unexported.

**Logic apart from wiring**
- t29 (call): A single pure function decides which reminders an appointment should have and when each is due. It takes the appointments, the clinic's settings and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t30 (call): Which provider serves a patient is a pure function of the patient's region and the region-to-provider setting, because compute-or-coordinate#logic-apart-from-collaborators.
- t31 (call): The reminder run only coordinates. Booking's reader, the event store, the provider choice and the clock are passed in already built, because testing__unit#collaborators-received-set-up.

**Who owns which data**
- t32 (call): Booking owns appointments and their times; reminders reads them only through a function booking exports, because boundary-communication#single-owner.
- t33 (call): No reminders code queries booking's tables directly, because boundary-communication#remove-back-doors.
- t34 (call): Reminders owns what was planned, sent or failed; the staff and manager pages read it only through what reminders exports, because boundary-communication#single-owner.
- t35 (call): The SMS capability owns the region-to-provider setting, because boundary-communication#single-owner.
- t36 (call): Reminders owns the per-clinic on/off switch, because boundary-communication#single-owner.
- t37 (call): Each pass of the run reads upcoming appointments from booking and plans or withdraws reminders from what it finds, because the session's pick: catches every way appointments change; not booking notifying reminders on change: misses changes made outside the views.

**What happens if a run stops part way**
- t38 (call): Reminders keeps its own table of events, and its current state is built only from them, because design-for-replay#state-only-from-projectors.
- t39 (call): A reminder is stored as Planned before anything sends it, because design-for-replay#act-only-after-stored.
- t40 (call): The run stores an Attempted event before it calls the provider, because design-for-replay#outside-effect-once-per-event.
- t41 (call): Once the provider answers, the run stores Sent or Failed with that answer, because design-for-replay#outside-effect-once-per-event.
- t42 (call): A reminder with an Attempted event and nothing after it is never sent again, and counts as failed with its outcome unknown, because t20 "never resend unless we know the first one didn't go out".
- t43 (call): A unique constraint refuses a second Attempted for the same reminder, because t4 "exactly once each".
- t44 (call): At the providers, the feature changes nothing except sending SMS, because "Reminders go out through the right provider".

**Clock and zone**
- t45 (call): Due times are computed in UTC, with the clinic's zone as an input to the 08:00 time and the appointment day, because utc-computation#utc-unless-one-zone-matters, from "08:00 … in the clinic's local time".
- t46 (call): An appointment's start is kept as clinic-local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
- t47 (call): The run converts "now" to UTC once per pass, because utc-computation#convert-to-utc-on-entry.
- t48 (call): The due-time function is tested with clinics east and west of UTC, at moments that fall on different dates in the two zones, because utc-computation#test-east-and-west.
- t49 (call): The test suite runs with the machine's zone set east of UTC and again west of it, because utc-computation#run-tests-in-other-zones.
- t50 (call): Staff and manager pages convert times to the clinic's zone as the last step before showing them, because utc-computation#local-time-only-for-people.

**Failures**
- t51 (call): Each provider adapter turns its provider's answers into the SMS capability's own outcomes, because failure-identity#translate-at-entry.
  The outcomes are: sent, number rejected, outcome unknown (timeout), and not sent (refused before accepting).
- t52 (call): The run branches on each outcome as a value it compares, never on the message text, because failure-identity#compare-identity-not-text.

**Rollout**
- t53 (call): Reminders are gated per clinic, because flag-your-changes#decide-what-needs-flag, from "We roll this out clinic by clinic".
- t54 (call): The gate is a long-lived targeting flag on the clinic named `sms_reminders`, where true means its patients get reminders, because flag-your-changes#name-and-classify-flag and t21.
- t55 (call): The flag starts off for every clinic, because flag-your-changes#wire-behind-flag-off.
- t56 (call): It is switched on one clinic at a time and widened while the manager counts stay healthy, because flag-your-changes#activate-progressively.
- t57 (call): The flag is kept after full rollout, because t21 keeps "switch reminders off for that clinic".

**Signals, rollback and reasoning**
- t58 (call): Each pass logs one structured event with the due, sent and failed counts per clinic, because dont-fly-blind#no-failure-signals.
- t59 (call): The manager counts set due against sent and failed, never sent alone, because dont-fly-blind#vanity-metrics.
- t60 (call): The background runner ships on its own before any reminder logic, because many-more-much-smaller-steps#shared-rollback-fate.
- t61 (call): Any restructuring of existing booking or SMS code is its own story, landing before the behaviour that needs it, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t62 (call): The feature's reasoning goes in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.
- t63 (call): The global provider's contract tests are also checked against its OpenAPI spec, because testing__contract#validate-against-artifact.

**Slicing**
- t64 (call): A slice 0 runs the first background job on the PaaS and shows that a pass runs, doing no reminder work, because thin-vertical-slice#needs-slice-zero, from "The app runs nothing in the background today".
- t65 (call): The feature is cut by part, with each part the prompt names as its own vertical slice, because thin-vertical-slice#one-slice-not-split.

### Questions (please answer each)

**t66. Name of the SMS capability.** These are the candidates, each with what it stresses and where it could mislead:
- **`sms`** stresses the channel. It could be read as the protocol rather than a responsibility.
- **`texting`** stresses the act of sending a text. It reads informally.
- **`messaging`** is broad. It suggests email or chat, which t3 excluded.
- **`sms_gateway`** stresses routing to providers. "Gateway" is a technical role, which domain-first-packaging#name-for-domain warns against.
- **`outbox`** stresses outgoing messages waiting to be sent. It suggests a general queue.

I recommend `sms`. It names what the capability is responsible for, a text to a phone, and nothing wider (domain-first-packaging#name-for-domain).

**t67. How the background work runs.** Which PaaS do you use, and which of these options does it allow?
- **(a) A second process type running a loop once a minute.** This is my pick. It costs one more instance.
- **(b) The PaaS scheduler running a command.** These schedulers are often limited to every 10 minutes, so 08:00 would slip.
- **(c) A thread inside the web process.** It dies on every restart, and doubles if you ever run two web processes.

**t68.** Does each clinic store its time zone today, and is it an IANA name such as a `Region/City` string?

**t69.** How is an appointment's start stored today? A UTC `DateTimeField`, a local date and time, or something else?

**t70.** How does a cancellation change the data: a status field, or a deleted row? Does the "move doctor's day" form commit all its moves in one database transaction?

**t71.** Where is a patient's mobile number kept? Is it stored in international format (E.164)? Can it be empty?

**t72. How is a patient's region decided?**
- **(a)** From the phone number's country calling code. This is my pick.
- **(b)** From the clinic's country.
- **(c)** From the patient's address.

**t73. How do you change which provider serves a region?**
- **(a)** A setting per region in the Django admin, which takes effect at the next send. This is my pick.
- **(b)** An environment variable plus a redeploy.

Is the Django admin enabled today?

**t74.** Is there existing code that calls these two providers, and for what? If there is, the reminders send through it.

**t75.** How does the app tell receptionists, staff and managers apart? Should a manager see counts only for their own clinic(s), and staff see the failure list only for their own clinic? My pick is yes to both.

**t76. What does "24 hours before" mean across a daylight-saving change?**
- **(a)** Exactly 24 elapsed hours before the start. This is my pick, as it's the prompt's words.
- **(b)** The same local clock time the day before.

The two differ by an hour on two nights a year.

**t77.** For an appointment before 08:00 local time, such as 07:30, is the day-of reminder skipped? My pick is that it's skipped.

**t78. Late sends and retries.** If a reminder's send time has passed (the runner was down, or the provider refused before accepting), how long may it still go out? My pick is up to 2 hours late, and only while the appointment hasn't started. Past that it counts as failed, and the manager counts show it as failed.

**t79. A reminder already went out, then the appointment is moved or cancelled.**
- **(a) Moved.** Is a reminder for the new time a new reminder, so the patient gets the 24-hour one again if it is still ahead? My pick is yes: "the same reminder" means same appointment, same kind, same start time.
- **(b) Correction message.** Should the patient also get a short "your appointment has moved to … / has been cancelled" SMS, so they aren't left with the old time? My pick is yes, but only when a reminder for the old time was already sent.

**t80. Finding out what happened after a timeout.** Does either provider accept an idempotency key, or let us look up a message by our own reference? My pick is that a timeout stays "outcome unknown" and is never resent (t42). If a provider does offer a lookup, I'll come back with what that adds.

**t81. Patients without a mobile number, or who don't want SMS.** My pick for a patient with no number: no reminder is planned, and the case shows in the staff failure list as "no number". Do you also need a per-patient opt-out for SMS reminders? My pick is yes, as a checkbox on the patient record, given the European clinics.

**t82. Wording and language.** Clinics may not edit their own wording (t3). What should the two texts say, and in which language? My pick:
- One fixed text per language, chosen by a language setting on the clinic.
- Each text gives the clinic's name and the appointment's date and time in local time.

**t83.** Is there an error tracker or alerting today (Sentry or similar)? If the runner stops at night, who should find out, and how? My pick:
- Run errors go to your existing tracker.
- The manager page shows "last run at" and a count of overdue unsent reminders.

**t84. Slice order** (t65 cuts by part, most wanted first). This is my proposed order:
1. The 24-hour reminder via the European provider, for a switched-on clinic.
2. The 08:00 day-of reminder.
3. Moves and cancellations, including the bulk move.
4. The rest-of-world provider and routing by region.
5. Switching a region's provider.
6. The staff failure list, with a retry after a number is fixed.
7. The manager counts.

No clinic is switched on until slices 1–3 have landed, so a moved appointment is never reminded at its old time in production. Is that the order you want?

## Turn 3 (owner)

t66: Your call, tell me what you pick and why.
t67: We're on Heroku. Which option to use is your call, tell me what you pick and why.
t68: Yes. Each clinic has one time zone set on the clinic, stored as an IANA name like "Europe/Lisbon".
t69: It's a timezone-aware Django `DateTimeField`, stored in UTC. Appointments are booked in the clinic's local time.
t70: Cancelling sets a status field; rows aren't deleted. The "move doctor's day" form commits all its moves in one transaction.
t71: There is a mobile field on the patient record. It's free text, often not in E.164 format, and it can be empty.
t72: (a), from the phone number's country calling code.
t73: (a), a per-region setting in the Django admin. The admin is enabled today.
t74: Yes. A small module calls both providers to send a booking confirmation SMS when an appointment is created.
t75: Roles are Django groups: receptionist, staff and manager, each tied to their clinic(s). Yes to both.
t76: (a), exactly 24 elapsed hours before the start.
t77: Yes, skip it. Also, an appointment booked less than 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead.
t78: Agreed: up to 2 hours late, and only while the appointment hasn't started. Past that it counts as failed. A missed reminder now and then is acceptable; a duplicate is worse.
t79: (a) Yes. (b) Yes, but only when a reminder for the old time was already sent.
t80: Neither provider offers an idempotency key or a lookup by our reference. A timeout stays "outcome unknown" and is never resent.
t81: Agreed on "no number" in the staff list. Yes to a per-patient opt-out checkbox. Staff learn about rejected numbers from a list on the clinic's admin page, so put both there.
t82: Fixed text per language, giving the clinic name and the local date and time. Which languages, and the default, aren't decided yet. Leave that to the session's rules or a later decision.
t83: We use Sentry, so run errors go there and the on-call developer finds out. The manager page should also show "last run at" and the overdue unsent count. Managers want per-clinic daily due/sent/failed counts.
t84: Yes, that order. The first clinics switched on will be the two in Lisbon.

## Turn 4 (session)

Thanks. You handed back t66 and t67 and part of t82. Here are my picks for those, then the new calls your answers raise, then the questions they open up.

### Calls

- t85 (call): The SMS capability is named `sms`, because the session's pick, owner deferred.
  Why: it names what the capability is responsible for, a text to a phone. Unlike `messaging` or `outbox`, it doesn't hint at email or other channels, which t3 ruled out. It also avoids "gateway", which names a technical role.
- t86 (call): Background work runs as a Heroku worker dyno, a second process type in the Procfile that runs one pass a minute, because the session's pick, owner deferred.
  Why: Heroku Scheduler runs at most every 10 minutes, so 08:00 would slip by up to 10. A thread in the web dyno dies on each daily restart, and doubles if you add web dynos. The worker costs one extra dyno.
- t87 (call): A structural story before slice 1 changes booking to keep each appointment's start as local date and time plus the clinic's zone name, converting existing rows, because t46 and t69 "stored in UTC. Appointments are booked in the clinic's local time".
- t88 (call): The UTC start field stays until every reader has moved to the local fields, because grow-dont-break#grow-then-prune-internal.
- t89 (call): A structural story before slice 1 moves the confirmation-SMS module into `sms`, behind one send function that returns the t51 outcomes, because many-more-much-smaller-steps#mixed-structural-behavioral and t74.
- t90 (call): Reminders send through that same `sms` send function, with no second provider client, because earned-abstraction#search-before-implementing found t74's module.
- t91 (call): Each provider is its own adapter behind that function, with no shared base class, because earned-abstraction#keep-duplication-under-three.
- t92 (call): The run converts each mobile number to E.164 before planning; a number it can't convert is not sent and appears in the staff list, because scrub-on-entry#validate-at-boundary and t81 "put both there".
- t93 (call): Booking owns the patient record, including the new opt-out checkbox, and reminders reads it only through booking's exported reader, because boundary-communication#single-owner.
- t94 (call): A patient with the opt-out ticked gets no reminder and no correction, because t81.
- t95 (call): Each clinic gets a reminder-language setting with no default, because the session's pick, owner deferred.
- t96 (call): `sms_reminders` can't be switched on for a clinic whose language is empty, because the session's pick, owner deferred.
- t97 (call): The 24-hour, day-of and correction texts are kept per language as data that you supply, because the session's pick, owner deferred.
- t98 (call): Each pass checks in with Sentry Crons, so a stopped worker alerts the on-call developer, because dont-fly-blind#no-failure-signals and t83 "We use Sentry".
- t99 (call): Run errors go to Sentry, because t83.
- t100 (call): The manager page shows "last run at" and the number of overdue unsent reminders, beside the daily due/sent/failed counts, because t83.
- t101 (call): The staff list on the clinic's admin page shows each failed reminder with its reason, because t20 and t81.
  The reasons are: number rejected, outcome unknown, no number, number not usable.
- t102 (call): t43's unique constraint, not the dyno count, is what keeps two running passes from sending the same reminder twice, because the session's pick: deploys briefly run two dynos.
- t103 (call): Each pass reads the appointments in one transaction, because t70 "commits all its moves in one transaction".
  So a pass sees a bulk move entirely or not at all. If a reminder went out just before a move, t79(b)'s correction follows on the next pass.

### Questions (please answer each)

**t104. Mobile numbers with no country code.** What should happen to a number like `912 345 678`?
- **(a)** Read it as a number in the clinic's country. This needs a country field on the clinic. Does one exist?
- **(b)** Treat it as unusable, so it appears in the staff list for staff to fix.

My pick is (a) if the clinic has a country field, since staff often type local numbers.

**t105. Booking confirmations.** Should the existing confirmation SMS also follow the per-region provider setting (t73)?
- **(a)** Yes. One switch moves both kinds of message. This is my pick.
- **(b)** No. Confirmations keep their current provider choice.

**t106. Corrections near the appointment time.** Is a correction (t79b) sent only while the old appointment start is still ahead? My pick is yes, so that cancelling a past or no-show appointment sends nothing.

**t107. Retry after staff fix a rejected number.** How long may the retry still happen?
- **(a)** Only within t78's window: up to 2 hours after the reminder was due, and before the appointment starts. This is my pick, for one rule everywhere.
- **(b)** At any point before the appointment starts.

**t108. When entries leave the staff list.** My pick: an entry stays until its appointment's start has passed. Staff can't dismiss it. Is that what you want?

**t109. Which day a reminder counts on.** In the manager's daily counts, does a reminder count on the clinic-local day it was due, or on the day of its appointment? My pick is the day it was due, so "due today" is today's work.

## Turn 4 (owner)

t104: Yes, each clinic has a country set on it, so go with (a): read a number without a country code as a number in the clinic's country.

t105: (a). One switch moves both confirmations and reminders.

t106: Yes. Send a correction only while the old appointment start is still ahead.

t107: (a). Retry only within the 2-hour window and before the appointment starts.

t108: Yes. An entry stays until its appointment's start has passed, and staff can't dismiss it.

t109: Count each reminder on the clinic-local day it was due.

## Turn 5 (session)

All the earlier questions are answered. Three of your answers change earlier calls, and two small edges came up while drafting. The stories are below for your review.

I couldn't run `workflow:feedback` over this session, because no skill-loading tool is available here. So there's no counts line for story-definition.

### New calls

- t110 (call): The unique constraint covers the reminder plus its attempt number. A second attempt starts only after a Failed event that says the message didn't go out, because t20 "retried only if it is still ahead and was never sent"; this revises t43.
- t111 (call): A reminder is planned only if its due time is still ahead at the first pass that sees the appointment's current start, because t18 "less than 24 hours ahead gets only the 08:00 reminder" and t77.
- t112 (call): The 24-hour part is cut by how much it covers, into numbers already in international format (S1), numbers as staff typed them (S2), and sends that fail or run late (S3), because thin-vertical-slice#one-slice-not-split.
  Size reason: about 650 changed lines uncut, against about 250 for code that handles concurrency.
- t113 (call): Moves and cancellations are cut into parts: moved (S5), cancelled (S6) and the correction message (S7), because thin-vertical-slice#one-slice-not-split and t79.
- t114 (call): The opt-out (t81) is the last slice, after t84's parts, because t84 fixed the order of the prompt's parts.
- t115 (call): The stories run as one serial chain on the run's code; only the manager counts (S11) can run in parallel once S3 lands, because the session's pick: they share one write path.

### Questions

**t116.** For an appointment at exactly 08:00, is the day-of reminder skipped? My pick is yes, since a reminder at the start time helps nobody. S4 gets that row once you answer.

**t117.** Which countries count as "Europe" for picking the provider? My pick is the same countries the existing confirmation module sends through the European provider today. S8's rows only use numbers that are clear either way.

**t118.** What file should I write this to? My pick is `docs/stories/sms-reminders.md`.

**t119.** Do you approve the drafts below? Tell me any story to change, by its number.

---

### Drafts

All times are clinic local unless marked otherwise. The epic also defines the vocabulary used below:
- **"time passes to X"** means the reminder run's clock moves forward, with one pass per minute.
- **"the Europe provider received"** refers to the messages captured at that provider's stub.
- **"refuses"** means the provider answered "not sent".
- **"does not answer"** means the send timed out.

**Slice 0: Run a reminder pass every minute in the background** (technical, for the on-call developer)
- The Procfile declares a `worker` process, and the Heroku app runs one worker dyno beside the web dyno.
- Each pass writes one structured log line with its start time in UTC.
- Each pass checks in with a Sentry Crons monitor, and Sentry alerts when a check-in is missed.
- An error in a pass goes to Sentry, and the next pass still runs.
- Black-box: none. Depends on: nothing.

**A (structural): Keep each appointment's start in clinic local time.** Booking keeps the start as local date and time plus the clinic's zone name, beside the UTC field. S1 needs this.
- Every existing test passes unchanged.
- After the migration, each appointment's local start, read in its clinic's zone, is the same instant as its UTC start.
- Constraint: the UTC field stays until every reader has moved over (t88).

**B (structural): Send every SMS through the `sms` app.** The confirmation module moves into `sms`, behind one send function. S1 needs this.
- Every existing test passes unchanged, and confirmations go to the same provider as before.
- Both adapters pass one compliance suite.
- Each adapter has contract tests for send, its timeout and its rejected number. The global adapter's tests are also checked against its OpenAPI spec.

**S1, the walking skeleton: Text a patient 24 hours before their appointment.** Scenarios:
- An outline over the booking time (10:00 on 03-01: 1 reminder; 13:59 on 03-11: 1; 14:01 on 03-11: 0), for an appointment at 14:00 on 2031-03-12. When time passes to 23:00 on 03-11, the Europe provider received that many 24-hour reminders to "+351912345678".
- The reminder holds "Alfa" and "14:00".
- Across the change to summer time, an appointment at 14:00 on 2031-03-30 is reminded at 13:00 on 03-29 (t76).
- A clinic with reminders switched off sends nothing.
- In the Django admin, switching reminders on for a clinic with no language is refused, and its reminders stay off (t96).
- Checklist: a new clinic starts with `sms_reminders` off.
- Black-box: the epic's happy path, up to its 24-hour reminder.
- Constraints: t110's constraint; reads go only through booking's exported reader; Planned is stored before Attempted, and Attempted before the provider is called.
- Depends on: Slice 0, A, B.

**S2: Remind patients whose number was typed without a country code.** An outline, read with the clinic's country PT:

| Mobile as typed | Result |
|---|---|
| "912 345 678" | sent to "+351912345678" |
| "+351 912 345 678" | sent to "+351912345678" |
| "00351 912345678" | sent to "+351912345678" |
| "" | nothing sent |
| "call her daughter" | nothing sent |

- Black-box: none. Depends on: S1.

**S3: Send a reminder at most once when sending goes wrong.** Scenarios:
- A timeout means one request and a record of "failed, outcome unknown".
- A rejected number means one request and a record of "failed, number rejected".
- A send refused until 14:30 is sent at 14:30.
- An outline for passes that resume late: resuming at 15:59 sends it; resuming at 16:01 records "failed, too late".
- An attempt left with no answer is never sent again.
- Black-box: none. Depends on: S1.

**S4: Text a patient at 08:00 on the day of their appointment.** Scenarios:
- An outline over the start time and booking time. A 14:00 appointment booked well ahead, or at 07:59 that day, gets the reminder at 08:00. One booked at 08:01 that day gets none, and so does one starting at 07:30.
- An outline for a pass outage with a 09:00 start: resuming at 08:59 sends it; resuming at 09:01 records "failed, too late" because the appointment has started.
- Black-box: the epic's happy path, now complete. Depends on: S3.

**S5: Remind a moved appointment at its new time only.** Scenarios:
- The epic's bulk-move unhappy path, with the move made on 2031-03-05.
- A move made after the 24-hour reminder went out gets both of the new time's reminders.
- A move to less than 24 hours ahead gets only the day-of reminder.
- Black-box: the epic's unhappy path.
- Constraint: each pass reads appointments in one transaction (t103).
- Depends on: S4.

**S6: Send no reminders for a cancelled appointment.** An outline over the cancellation time: cancelling at 13:59 on 03-11 means no reminder; cancelling at 07:59 on 03-12 means only the 24-hour one.
- Black-box: none. Depends on: S5.

**S7: Tell a patient who was already reminded that the appointment changed.** Scenarios:
- A move sends a correction holding "Alfa" and "16:00".
- A cancellation sends a cancellation correction.
- If no reminder had gone out, no correction is sent.
- An outline for cancelling on the appointment day: at 13:59 a correction goes out; at 14:01 none does (t106).
- Black-box: none. Depends on: S6.

**S8: Remind patients outside Europe through the global provider.** An outline: "+351 912 345 678" goes through the Europe provider, and "+1 202 555 0143" goes through the global one.
- Black-box: none. Depends on: S7.

**S9: Switch a region's provider in the Django admin.** Scenarios:
- After the owner sets Europe to the global provider, the next reminders go through the global provider and none through the Europe one.
- A booking confirmation follows the switch too (t105).
- Constraint: an attempt already started keeps its provider.
- Black-box: none. Depends on: S8.

**S10: Show staff the reminders that failed, and retry once the number is fixed.** Scenarios:
- An outline of what the list shows, by reason: "no number", "number not usable", "number rejected", "outcome unknown".
- Staff from another clinic are refused.
- An outline for an entry on the appointment day: seen at 13:59 it is listed; at 14:01 it is not (t108).
- An outline for a rejected number fixed at 15:59, which is sent, or at 16:01, which is not.
- An "outcome unknown" reminder is not sent again after the number changes.
- Checklist: no entry can be dismissed.
- Black-box: none. Depends on: S9.

**S11: Show managers whether reminders are working.** Scenarios:
- Due, sent and failed counts per clinic-local day due. An outline sets a reminder due at 00:30 local in July, which is still the previous day in UTC, and it counts on the local day.
- "Last run at" and the overdue unsent count after a pass outage.
- Managers from another clinic are refused.
- Black-box: none. Depends on: S3, and it can run in parallel with S4 to S10.

**S12: Let a patient opt out of SMS reminders.** Scenarios:
- An opted-out patient gets no reminder and no correction.
- Ticking the box after the 24-hour reminder stops the day-of reminder.
- Black-box: none. Depends on: S10.

**Switch-on gate:** no clinic is switched on until S1 to S6 have landed (t84). The Lisbon clinics go first.

Once t116 to t119 are answered, I'll write the epic to the file, with:
- the goal sentence and out-of-scope lines;
- the verification section;
- every design call from t5 to t115, each with its source;
- the full stories and the dependency summary.

## Turn 5 (owner)

t116: Yes, skip the day-of reminder for an appointment at exactly 08:00.

t117: Which countries count as "Europe" isn't decided yet. Leave it to your rule of matching the existing confirmation module for now, and we'll settle the list later.

t118: One markdown file, `docs/stories/sms-reminders.md` is fine.

t119: Approved as drafted, with the t116 row added to S4.

## Turn 6 (session)

I've written the design and all the stories to `docs/stories/sms-reminders.md`. One question is still open, and it blocks the last story, S12.

**t121.** Should a patient who ticks the SMS-reminder opt-out also stop getting the booking confirmation SMS? My pick is no: the box only stops reminders and corrections. S12 is marked as waiting on your answer, and nothing else depends on it.

What the file contains:
- **The epic:** your goal sentence, the "done when" sentence, and your four out-of-scope lines.
- **Shared vocabulary:** the message kinds, provider outcomes, failure reasons and event names every story uses.
- **Verification:** the entry points, what's observed, what's stubbed, and the happy and unhappy test scenarios you approved.
- **Architecture:** every design choice in tables. Each row says what was decided and who decided it: a strategy step by its id, your answer by its thread number, or my pick where you handed it back (t66, t67, t82, t117).
- **15 stories:** structural stories A and B, slice 0 (the background worker), then S1–S12. S4 now has the t116 row: no day-of reminder for an appointment at exactly 08:00.
- **A dependency summary:** what runs in parallel, the serial chain, and the switch-on gate (S1–S6 land before any clinic is switched on).

Things to check before handing out the stories:
- **Two stories rest on things still to come from you.**
  - **Europe country list:** S8 follows the existing confirmation module's list, as you said, until you settle it.
  - **Language texts:** the Lisbon clinics can't be switched on until you've supplied their texts.
- **Story order changed slightly from the drafts.** The drafts had S2, S3 and S8 depending only on S1; the file runs S1–S10 and S12 as one serial chain, because they all edit the reminder run's code (t115).
- **No feedback counts.** I couldn't run `workflow:feedback`, because no skill-loading tool was available here.

## Turn 6 (owner)

t121: No. The opt-out stops reminders and corrections only; patients still get the booking confirmation SMS. S12 can go ahead on that basis.

DONE

## Turn 7 (session)

I've added your answer to S12, so no question in the file is open now. The opt-out stops reminders and corrections only, and opted-out patients still get the booking confirmation SMS. That's now in three places: S12's out-of-scope list, a note on S12, and a new t121 row in the design table.

`docs/stories/sms-reminders.md` is ready to hand out.

Two things depend on you before reminders go live:
- **Europe country list:** S8 follows the existing confirmation module's list until you settle which countries count as Europe.
- **Lisbon texts:** the two Lisbon clinics can't be switched on until you've supplied the reminder texts in their language.

## Turn 7 (owner)

DONE

