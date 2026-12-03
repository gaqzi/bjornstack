# Session P03

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the codebase first: the working directory has no `manage.py`, so the Django project isn't here. Before I write the design or any stories, I need the goal pinned down. Your list gives several reasons for wanting this, and the design depends on which one is the main one.

**t1.** Who is the actor, and why do they want reminders? Please give one reason. Options I can see:
- (a) A clinic owner who wants fewer patients to miss appointments.
- (b) A receptionist who wants fewer patients phoning to check their appointment time.
- (c) A patient who wants to remember the appointment without writing it down.

My pick is (a): "As a clinic owner, I need my patients sent SMS reminders before their appointment, so that fewer of them miss it." If two reasons really matter, the one we don't keep becomes a separate feature.

**t2.** In one sentence, what will be true once this ships that isn't true today?

**t3.** Where is the Django project? If you give me its path or add it to this session, I'll read the booking model, how a slot is booked and moved, the bulk-move action and the clinic time-zone field before I ask you anything else. If the code isn't available, say so, and I'll record what I can't check as assumptions in the file.

**t4.** Here are some proposed out-of-scope lines. Strike any you don't want and add any that are missing:
- No email or app-push reminders, only SMS.
- No patient replies, such as replying "C" to cancel. Reminders are one-way.
- No reminders to doctors or staff.
- Clinics can't write their own reminder wording in this feature.

## Turn 1 (owner)

t1: (a). As a clinic owner, I need my patients sent SMS reminders before their appointment, so that fewer of them miss it.

t2: Patients at clinics we've switched on get an SMS 24 hours before and at 08:00 clinic-local time on the day, never twice, matching their current booking.

t3: The code isn't available in this session; record what you can't check as assumptions in the file.

t4: Keep all four as written; also add: no reminders for appointments booked less than 24 hours ahead other than the 08:00 one, if that is still ahead.

## Turn 2 (session)

I've read the testing and time strategies. The code isn't in this session, so the booking URLs and the patient and clinic fields will be recorded as assumptions. Before I can write the definition of done, one question decides the entry point, and I need you to approve the test pair below.

**t5.** How should the reminder run start? Today the app has no background process.
- (a) The PaaS's scheduler runs a Django management command every 5 minutes. A reminder then goes out up to 5 minutes after its time, and you pay for no always-on process.
- (b) A second process runs all the time (for example Celery beat with Redis). Reminders go out closer to their time, but there's a new process and a new store to pay for and operate.

My pick is (a).

**Calls** (decisions a source already settles; reply "t<n>: …" to change one):
- t6 (call): Postgres, the booking pages and the reminder run all run for real in the black-box tests, and the two SMS providers are stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t7 (call): The tests book, move and cancel appointments through the receptionists' existing booking endpoints, because testing__black-box-integration#enter-through-public-interface.
- t8 (call): Each SMS provider gets consumer contract tests that cover only the requests and answers our sender uses, because testing__contract#identify-what-you-use.
- t9 (call): Both provider adapters pass one shared test suite for the sending interface, because compliance-test-suites#two-implementations-one-contract.
- t10 (call): The black-box tests are written in Python, because the prompt says "written in Python with Django".
- t11 (call): Unit tests run in Python with pytest and pytest-django, because the session's pick: usual Django harness, code not seen.
- t12 (call): The decision about which reminder is due is unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times, case 1.
- t13 (call): The black-box tests control the clock, because time-in-tests#how-tests-get-times, case 3: the subject is reminders going out as time passes.
- t14 (call): That clock is passed in where the test builds the run, and the shipped app has no setting that overrides "now", because time-in-tests#controlled-clock-as-collaborator.
- t15 (call): Each rule's cases are proven in unit tests of the function that holds the rule, and the run itself is tested only through the pair below, because testing#push-tests-down.
- t16 (call): The reminder run gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.

**Choosing the unhappy path.** I ranked the failures a patient or clinic could hit by how hard they are to undo:
1. **A reminder goes out with the old time after a move or cancellation.** This is a wrong result the patient acts on, and a sent SMS can't be taken back.
2. **The same reminder is sent twice**, for example after a timeout and a retry. This annoys the patient and costs money.
3. **A rejected number goes unnoticed.** The patient simply isn't reminded.
4. **A clinic that isn't switched on gets reminders.** This is wrong, but does less harm.

I'm taking (1) as the unhappy path.

**t17.** Do you approve this test pair? It assumes t5 (a). The time zone is a fixed offset that points at no place.

```gherkin
Background:
  Given clinic C switched on for reminders, in time zone "Etc/GMT-2"
  And patient P with a phone number in the Europe region
  And a receptionist booked P at C for 2030-03-14 10:00 local time

Scenario: a booked patient gets the 24-hour reminder
  When the reminder run runs at 2030-03-13 08:05 UTC
  Then the Europe provider has received one SMS to P's number
  And the SMS holds "10:00"
  And P's 24-hour reminder for that appointment is recorded as sent

Scenario: a moved appointment is not reminded at its old time
  Given a receptionist moved P's appointment to 2030-03-16 10:00 local time
  When the reminder run runs at 2030-03-13 08:05 UTC
  Then no provider has received an SMS to P's number
```
Black-box: both scenarios above.

**What each output's recipient does with it next.** These shape the stories, so please confirm or correct each pick:

**t18.** What does the patient do with the reminder SMS next? My pick: they come to the appointment, or phone the clinic to change it. The SMS shows the clinic's name, the appointment date and time, and the clinic's phone number. It has no link and accepts no reply.

**t19.** When a reminder fails (the provider rejects the number, or a timeout is never resolved), what does the receptionist do next? My pick: they see the failure in a list of failed reminders for their clinic, phone the patient, and correct the number in the patient's record. Reminders not yet sent go to the corrected number. The failed reminder is not sent again automatically.

**t20.** What does the manager do with the reminder overview next? My pick: they look at it per clinic per day, with counts of reminders sent, failed and overdue (not sent by their time), plus the time of the last reminder run. If failures or overdue reminders climb, they ask staff to fix numbers or contact you. It's one page that managers see, separate from the receptionists' list of failed reminders.

## Turn 2 (owner)

t5: Reminders arriving up to 5 minutes late is fine for patients, and we'd rather not pay for an always-on process. How the run is started is your call; tell me what you pick and why.

t17: Approved.

t18: Confirmed.

t19: Confirmed. The failed list belongs on the clinic's admin page. Not resending automatically is right, because a duplicate is worse than a missed reminder.

t20: Confirmed, with one change: also show how many reminders were due each day, next to sent, failed and overdue.

## Turn 3 (session)

I'll pick the scheduler myself (t21 below). The test pair is approved, so verification is settled. Next is the architecture phase. The calls below are settled by your answers, the prompt or the strategy rules. Code facts I can't check go into the file as assumptions, as you asked in t3.

**Calls**
- t21 (call): The PaaS's scheduler runs a Django management command every 5 minutes, because t5: "we'd rather not pay for an always-on process"; not a worker process: always-on cost.
- t22 (call): The feature adds a capability that decides and records each patient's reminders, because domain-first-packaging#identify-domains.
- t23 (call): The feature adds a capability that sends a text to a phone number through the right provider, because domain-first-packaging#identify-domains.
- t24 (call): Appointments stay owned by the existing booking code, the only code that books, moves and cancels them, because boundary-communication#single-owner.
- t25 (call): The reminder code reads appointments, patient numbers and clinic zones only through functions the booking code offers, never through its tables, because boundary-communication#remove-back-doors.
- t26 (call): The reminder run coordinates the two new capabilities, and neither imports the other, because domain-first-packaging#no-sibling-domain-imports.
- t27 (call): Provider types never appear outside the SMS capability, which turns each provider's answer into outcomes of its own, because domain-first-packaging#wrap-external-at-boundary.
- t28 (call): Every decision is a pure function that takes "now" and its data as arguments, and the run only fetches, calls and stores, because compute-or-coordinate#logic-apart-from-collaborators.
- t29 (call): The run receives every collaborator it uses ready-made, the clock included, because testing__unit#collaborators-received-set-up.
- t30 (call): The reminder capability owns the reminder records, and the overview and the failed list read them only through its functions, because boundary-communication#single-owner.
- t31 (call): The two provider adapters stay separate, with no shared base, because earned-abstraction#keep-duplication-under-three.
- t32 (call): Each step in a reminder's life is stored as an event that is never edited, because design-for-replay#state-as-only-record.
- t33 (call): The run stores a "reminder due" event before it calls any provider, because design-for-replay#act-only-after-stored.
- t34 (call): After the "due" event is stored, the run's next step is the provider call, because design-for-replay#act-only-after-stored.
- t35 (call): The run then stores the provider's answer as an outcome event, because design-for-replay#outside-effect-once-per-event.
- t36 (call): If the run stops after a "due" event but before its outcome, that reminder is never sent again and is recorded as outcome unknown, because t19: "a duplicate is worse than a missed reminder".
- t37 (call): The store refuses a second "due" event for the same appointment, reminder kind and start time, so two overlapping runs can't both send, because design-for-replay.md, Terms (Unique values).
- t38 (call): A provider timeout is not retried and is recorded as outcome unknown, because t19: "a duplicate is worse than a missed reminder".
- t39 (call): A rejected number is not retried and is recorded as rejected, because t19: "Not resending automatically is right".
- t40 (call): The clinic's time zone decides when 08:00 is and which day an appointment falls on, because the prompt says "in the clinic's local time".
- t41 (call): Appointment times are kept as local date and time plus the clinic's zone name, and turned into UTC only when a reminder's time is worked out, because utc-computation#utc-unless-one-zone-matters.
- t42 (call): Every other instant, such as when an SMS was sent, is kept in UTC, because utc-computation#convert-to-utc-on-entry.
- t43 (call): The overview's days are each clinic's local days, because t20: "per clinic per day".
- t44 (call): Each slice ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t45 (call): Any restructuring of the booking code ships apart from the behaviour that needs it, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t46 (call): Reminders are switched on per clinic by a setting on the clinic, off by default, because the prompt says "clinic by clinic, not to everyone at once".
- t47 (call): The setting is named `sms_reminders`, and true means reminders are sent for that clinic, because flag-your-changes#name-and-classify-flag.
- t48 (call): Clinics are switched on a few at a time, and more are added only while the overview looks healthy, because flag-your-changes#activate-progressively.
- t49 (call): Before the first clinic is switched on, a failed run and a run that is late each raise an alert someone reads, because dont-fly-blind#no-failure-signals.
- t50 (call): The overview shows reminders due beside sent, failed and overdue, so a day with nothing sent can't look healthy, because dont-fly-blind#vanity-metrics.
- t51 (call): Each package exports only what the run or a page calls, because intentionally-public#default-unexported.
- t52 (call): The feature's reasoning is kept once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t53 (call): There is a slice 0: the scheduled command, run by the PaaS scheduler, which only records that it ran, because thin-vertical-slice#needs-slice-zero.
- t54 (call): The feature is cut into the parts the prompt names, each a vertical slice, because thin-vertical-slice#one-slice-not-split, case 1.
- t55 (call): Each run reads the current bookings, so a bulk move needs no separate path, because the session's pick: one path for every move.

**Questions** (each needs your answer; my pick is marked)

**Names**
- **t56. What should the reminder capability be called?**
  - `reminders`: stresses what the patient gets. It could be mistaken for staff to-dos.
  - `appointment_reminders`: precise, but long, and it repeats the booking code's noun.
  - `patient_reminders`: stresses who receives them. It could suggest recall letters.
  - `reminder_schedule`: stresses timing. It hides that it also records outcomes.

  My pick is `reminders` (domain-first-packaging#name-for-domain).
- **t57. What should the SMS capability be called?**
  - `sms`: names the channel. It could suggest inbound SMS too.
  - `outbound_sms`: precise about direction, but long.
  - `sms_delivery`: stresses getting the message there. It misleads, because we don't track delivery receipts.
  - `messaging`: broad, and it invites email.

  My pick is `sms`.
- **t58.** Do the overview and the failed list live in the reminder capability (my pick), or in a package of their own?

**Reminder timing**
- **t59.** What does "24 hours before" mean across a daylight-saving change?
  - (a) The same local clock time on the day before. My pick.
  - (b) Exactly 24 elapsed hours, which is 23 or 25 clock hours across the change.
- **t60.** Does an appointment at or before 08:00 local time get a day-of reminder? My pick: no.
- **t61.** How late can a reminder still go out, for example after the scheduler was down? My pick: any time before the appointment starts. The exception is a 24-hour reminder still unsent when the day-of reminder becomes due. That one is recorded as missed and not sent.
- **t62.** Does a move count as a new booking for your t4 rule, so that an appointment moved to less than 24 hours ahead gets only the 08:00 reminder? My pick: yes.
- **t63.** If the 24-hour reminder for the old time has already gone out, does a moved appointment get reminders for its new time? My pick: yes, because a reminder for a new time is a different reminder.
- **t64.** When a clinic is switched on, are reminders whose time has already passed skipped, so there's no burst of reminders at switch-on? My pick: yes.

**Failures and what the patient believes**
- **t65.** What does "patients are not left with a wrong impression of what was sent" mean?
  - (a) Staff see exactly which text went to which number. An outcome-unknown reminder is shown as "may not have been sent", so nobody tells a patient they were reminded when that isn't known. My pick.
  - (b) Something else; please say what.
- **t66.** When an appointment is moved or cancelled after one of its reminders has gone out, does the patient get one short correction SMS ("moved to …" or "cancelled")? My pick: yes, as its own slice.
- **t67.** Which failures are retried? My pick: only failures where the request never reached the provider, such as a refused connection, are retried at the next run. A timeout or a server error after the request was sent is outcome unknown, and a rejected number is final.

**Providers**
- **t68.** What decides a patient's region?
  - (a) The phone number's country calling code. My pick.
  - (b) The patient's address.
  - (c) The clinic's country.
- **t69.** How do you change which provider a region uses?
  - (a) Your team edits a table in Django admin that maps country calling codes to providers. It takes effect at the next run. My pick.
  - (b) A setting changed by a deploy.
- **t70.** What language is the SMS in?
  - (a) One language per clinic, with the texts written by your team. My pick.
  - (b) The patient's language.
  - (c) One language for all clinics.

**Rollout and access**
- **t71.** Who switches a clinic on?
  - (a) Your team, in Django admin. My pick.
  - (b) The clinic owner, on the clinic's admin page.
- **t72.** Once every clinic is on, what happens to the switch?
  - (a) It stays as a per-clinic setting, so a clinic can keep reminders off. My pick.
  - (b) It's removed by an agreed date.
- **t73.** Can a patient opt out?
  - (a) A receptionist can mark a patient "no SMS reminders" at the patient's request. My pick.
  - (b) No opt-out in this feature.
- **t74.** When does a reminder count as overdue? My pick: when it has no outcome 15 minutes after its time, which is three missed runs.
- **t75.** Where do alerts reach your team today? My pick: an error-tracker event for a failed run, plus an outside heartbeat monitor that the run pings and that alerts after 15 minutes without a ping. A stopped scheduler can't report itself.
- **t76.** Is fixing two receptionists booking the same slot in scope? My pick: no. Reminders treat two appointments in one slot as two appointments.
- **t77.** Who sees what? My pick: managers see the overview for the clinics they manage, and all staff of a clinic see its failed list on the clinic's admin page.

**Order and output**
- **t78.** Slice 1 is the 24-hour reminder through one provider. Which region are the first clinics to be switched on in? My pick: Europe.
- **t79.** What should the output file be called? My pick: `docs/sms-reminders.md`.

## Turn 3 (owner)

t56: Your call, tell me what you pick and why.
t57: Your call, tell me what you pick and why.
t58: Your call, tell me what you pick and why.
t59: (a), the same local clock time on the day before.
t60: No.
t61: Yes. It can go out any time before the appointment starts. A 24-hour reminder still unsent when the 08:00 one is due is recorded as missed and not sent.
t62: Yes. A move counts as a new booking, so under 24 hours ahead it gets only the 08:00 reminder, if that is still ahead.
t63: Yes. The new time gets its own reminders.
t64: Yes. Skip reminders whose time has already passed, so there is no burst at switch-on.
t65: (a).
t66: Yes. One short correction SMS, as its own slice.
t67: Yes. Retry only when the request never reached the provider. A timeout or a server error after sending is outcome unknown, and a rejected number is final.
t68: (a), the phone number's country calling code.
t69: (a), our team edits the mapping in Django admin, and it takes effect at the next run.
t70: Not decided yet. Leave the SMS language to your rules or to a later decision.
t71: (a), our team, in Django admin.
t72: (a), it stays as a per-clinic setting.
t73: (a), a receptionist marks the patient "no SMS reminders" when the patient asks.
t74: Yes. It is overdue with no outcome 15 minutes after its time.
t75: Yes. An error-tracker event for a failed run, plus an outside heartbeat monitor that alerts after 15 minutes without a ping.
t76: No, it's out of scope. Two appointments in one slot are two appointments.
t77: Yes. Managers see the overview for the clinics they manage, and all staff of a clinic see its failed list on the clinic's admin page.
t78: Europe. The first clinics are the two in Lisbon.
t79: Please put everything in one markdown file. The file name is your call, tell me what you pick and why.

## Turn 4 (session)

The design and stories are in `docs/sms-reminders.md`. The epic comes first (goal, out of scope, assumptions, verification, design), then the nine stories, then the dependency summary. Every design choice in the file names who made it: a strategy step, your answer to a thread, or a pick you handed back to me. No decisions are left open for you.

I couldn't run the `workflow:feedback` step the process asks for before showing stories, because this session has no tool that loads it. So there is no feedback counts line.

**What you handed back, and my picks:**
- t80 (call): The reminder capability is named `reminders`, because t56, the session's pick, owner deferred: it's your own word for it.
- t81 (call): The SMS capability is named `sms`, because t57, the session's pick, owner deferred: it names the channel, not a vendor; not `outbound_sms`: no inbound SMS planned.
- t82 (call): The overview and the failed list live in `reminders`, because t58, the session's pick, owner deferred: they read only reminder records.
- t83 (call): Each clinic has one SMS language, filled in by your team with no default, because t70, the session's pick, owner deferred: simplest fit for several countries.
- t84 (call): Each SMS text is a template your team edits in Django admin, one per language and kind, because t70, the session's pick, owner deferred: wording changes need no deploy.
- t87 (call): The file is `docs/sms-reminders.md`, because t79, the session's pick, owner deferred: it names the feature and sits with other docs.

**Calls I made while drafting** (reply "t<n>: …" to change one):
- t85 (call): A clinic can't be switched on until its language has every text that will be sent, because t83.
- t86 (call): Dates in the SMS read YYYY-MM-DD and times read HH:MM on a 24-hour clock, because the session's pick: unambiguous in every country.
- t88 (call): The scheduled command lives in a small app, `reminder_run`, that imports both capabilities, because t26; not inside `reminders`: it would import `sms`.
- t89 (call): `reminders` exports `reminders.Due` and `reminders.Kind`, and `sms` exports `sms.Sender` and `sms.Result`, because domain-first-packaging#exports-extend-package-name.
- t93 (call): Booking records when each appointment's current start time was set, because t62.
- t94 (call): A separate restructuring story (ST) stores appointment times as local time plus the clinic's zone, landing before the first reminder story, because t41.
- t95 (call): A number with no country code, or one no provider is mapped for, is recorded as rejected and not sent, because t67.
- t96 (call): "Sent" means the provider accepted the message, because t65.
- t97 (call): A correction is also sent when the earlier reminder's outcome was unknown, because t65: it may have reached the patient.
- t98 (call): A correction goes only while the old time is still ahead, because t61.
- t99 (call): Slice 1 is split into 1a, the Europe provider connection, and 1b, the day-before reminder end to end, because thin-vertical-slice#one-slice-not-split, case 3. Uncut it would be about 800 changed lines, against a limit of about 500.
- t100 (call): The overview counts reminders due from the current bookings, not from what the run recorded, so a stopped run can't make the day look quiet, because dont-fly-blind#vanity-metrics.
- t102 (call): The reminders of a patient marked "no SMS reminders" aren't counted as due, because t73.
- t103 (call): The "no SMS reminders" mark is kept on the patient record, which the booking code owns, because boundary-communication#single-owner.

**The stories:**
- **S0:** the command runs every 5 minutes, with the error tracker and the heartbeat monitor wired up.
- **ST:** appointment times become clinic-local time plus zone (no behaviour change).
- **1a:** the Europe provider connection.
- **1b:** the day-before reminder, end to end.
- **S2:** the 08:00 reminder.
- **S3:** the second provider and the routing table.
- **S4:** the failed list on the clinic's admin page.
- **S5:** the managers' overview.
- **S6:** the correction SMS.
- **S7:** the "no SMS reminders" mark.

S0, ST and 1a can be built in parallel. 1b through S4 must land one after another, because each edits the run's send path. S5 and S6 can then run in parallel.

**Check these before anyone builds:**
- **Assumptions A1 to A9** are code facts I couldn't verify. A2 matters most: if appointments already store local time plus zone, drop story ST.
- **An out-of-scope line for you to keep or strike:** "Erasing a patient's stored reminder history on request." Reminder records keep the number and the text that was sent, so a deletion request would need its own story.

## Turn 4 (owner)

Keep the out-of-scope line on erasing a patient's reminder history; it gets its own story later.

DONE

## Turn 5 (session)

I've added the erasure line to the epic's out-of-scope list in `docs/sms-reminders.md`, marked as your decision and noting it gets its own story later. Nothing else in the file changed, so the design and stories are final as you approved them.

## Turn 5 (owner)

DONE

