# Session P03

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find the codebase. There's no `manage.py` in the working directory, and I can only read files there, so I have no Django code to check. I've read the strategy index, and I'll read the strategies themselves when we get to design choices. We start with the Goal: what the feature is for and who it's for. Everything after builds on that.

**t1:** Where is the Django codebase? With it I can look up the facts myself: how appointments, clinics and time zones are modelled, how bulk moves happen, and what calls the SMS providers today. Without it, each of those becomes a question for you.

**t2:** Who wants this, and for what one reason? My draft:

> As a clinic owner, I need my patients reminded of their appointments by SMS, so that fewer appointments are missed.

Other outcomes are possible: fewer phone calls from reception, or less time lost when a patient doesn't show. Which single reason is it? If two reasons really matter, they become two separate features.

**t3:** Do you already send any SMS today, through the two providers? Or are the providers chosen but not yet connected? This affects whether "switch providers" (your item 5) changes something that exists or is new work.

**t4:** Would anyone want provider switching (item 5) even without reminders? For example, if other messages already go through these providers. If yes, it's a second feature, and it gets its own epic in this same file. If no, it's a check on the reminder feature. I'd make it part of the reminder feature, unless your answer to t3 shows SMS is already used for something else.

**t5:** Who are the "managers" in item 7, and who are the "staff" in item 6? Are they the same people: the clinic manager seeing reminders for their own clinic? Or is item 7 someone across all clinics, like you or an operations person, checking that the whole system works? I'd treat item 6 as receptionists at the clinic and item 7 as clinic managers for their own clinic. Each answer changes who can see what.

**t6:** When this ships, what will be true that isn't true today? Please answer in one sentence, in your own words. Planning moves on to how we'll check the feature works only after I have your answer.

## Turn 1 (owner)

t1: You won't get the codebase this session; ask me what you need and I'll answer from what I know.
t2: Yes, your draft: clinic owners want fewer missed appointments.
t3: The two providers are chosen but not connected yet; we send no SMS today.
t4: No, nothing else goes through them; keep provider switching as part of the reminder feature.
t5: Not the same people. Staff are the receptionists at the clinic, and they see rejected numbers in a list on the clinic's admin page. Managers are clinic managers who want, for their own clinic, the count of reminders due, sent and failed each day.
t6: Patients at the clinics we've switched on, starting with the two in Lisbon, get an SMS 24 hours before and at 08:00 local time on the day, never twice, matching their current booking.

## Turn 2 (session)

The Goal is set. This is the sentence, using your t2 answer:

> As a clinic owner, I need my patients reminded of their appointments by SMS, so that fewer appointments are missed.

Your t6 answer is the exit test: patients at the clinics you've switched on, starting with the two in Lisbon, get an SMS 24 hours before and at 08:00 local time on the day, never twice, and matching their current booking. The feature builds code, so the architecture phase will run after this one.

**t7:** Here is what I'd put out of scope. Please strike or keep each line:
- Reminders by email, voice call or push notification.
- Any other SMS: booking confirmations, marketing, or messages to staff.
- Patients choosing their own reminder times, or turning reminders off.
- Changing what happens today when two receptionists book the same slot.

## How we'll check it works

These follow from your prompt or from the project's strategies. Correct any by its number:

- t8 (call): The tests that drive the app are written in Python, because "written in Python with Django and Postgres".
- t9 (call): Those tests use the real Postgres database, because testing__black-box-integration#real-inside-stub-outside.
- t10 (call): Those tests also run the real reminder run, because testing__black-box-integration#real-inside-stub-outside.
- t11 (call): Both SMS providers' APIs are replaced by local test stand-ins that record each request and answer as the test tells them, because testing__black-box-integration#real-inside-stub-outside.
- t12 (call): Each provider gets contract tests covering only the calls we make to it, because testing__contract#identify-what-you-use.
- t13 (call): Both providers pass one shared test suite written next to the SMS interface, because compliance-test-suites#two-implementations-one-contract.
- t14 (call): Unit tests pass "now" and the appointment's times in as data for every decision about when a reminder is due, because time-in-tests#how-tests-get-times.
- t15 (call): The main tests move a clock they control forward through an appointment's reminder window, because time-in-tests#how-tests-get-times.
- t16 (call): That clock is handed to the reminder run when it is built, and is never read from a setting, because time-in-tests#controlled-clock-as-collaborator.
- t17 (call): Unit tests are Python, run with pytest and pytest-django, because the session's pick: common Django test harness.
- t18 (call): The failure case the main tests check is a moved appointment getting reminders for its old time, because testing__black-box-integration#one-happy-one-unhappy; not a rejected number: degraded, not a wrong result.

## Questions before I draft the main test

**t19:** How should the reminder run start, given the app runs nothing in the background today?
- (a) Your PaaS's scheduler runs a Django command every 5 minutes.
- (b) An always-running worker process checks every minute.
- (c) A task queue, such as Celery with Redis.

I'd pick (a), if your PaaS has a scheduler. Does it? Also, how late is acceptable: is an 08:00 reminder going out at 08:04 fine?

**t20:** What does the SMS say, and in which language?
- (a) A fixed text that we write, one per language, chosen by the clinic's language.
- (b) Each clinic writes its own text, with spaces for the date and time.
- (c) English only, for now.

I'd pick (a), naming the clinic, the date and time in clinic time, and the clinic's phone number. Do clinics have a language setting today?

**t21:** In item 6, what does "patients are not left with a wrong impression of what was sent" mean?
- (a) When a send times out, we can't tell whether it went out. It is retried with the same message ID, so the provider drops any duplicate. If the provider can't drop duplicates, it isn't retried and staff see it as "unknown", not "failed".
- (b) A patient who was already reminded of a time that later moves or is cancelled gets one SMS saying so.
- (c) Both.

I'd pick (c).

**t22:** An appointment booked less than 24 hours ahead: does its 24-hour reminder go out right away, or is it skipped? And an appointment before 08:00, or booked after 08:00 on the day: is its 08:00 reminder skipped? I'd pick: skip any reminder whose time has already passed when the booking is made, and any 08:00 reminder that would fall after the appointment starts.

**t23:** What decides a patient's region, and what counts as "Europe"? Options: the country code of the patient's phone number, or the clinic's country. I'd pick the phone's country code, with a country-to-provider table. Who changes that table: your developers in configuration, or someone on an admin page?

**t24:** How do appointments and clinics look in the code today? Specifically: is an appointment's start stored as a time-zone-aware datetime, does a clinic have a time zone field, and how is a patient's phone number stored?

**t25:** Where do receptionists book, move and cancel appointments: the Django admin or your own pages? And how does a bulk move work when a doctor is ill: for example, selecting appointments and shifting them to another doctor or day?

## What each person does with what they get

**t26:** Patient: what does the patient do with the reminder next? I'd pick: reads it and comes in, or phones the clinic to change it. Replies by SMS are not read.

**t27:** Receptionist: what does the receptionist do with an entry in the rejected-number list next? I'd pick: corrects the patient's phone number, after which reminders still to come go to the new number and the entry leaves the list.

**t28:** Clinic manager: what does the manager do with the day's due, sent and failed counts next? I'd pick: reads them, and if failures are high, asks reception to check the rejected-number list. Nothing more happens in the app.

## Turn 2 (owner)

t7: Keep all four lines as out of scope.

t8–t18: Those are your calls. Keep them as written.

t19: Yes, our PaaS has a scheduler. How the run starts is your call; tell me what you pick and why. An 08:00 reminder going out by 08:05 is fine.

t20: Use (a): a fixed text per language that names the clinic, the date and time in clinic time, and the clinic's phone number. Clinics have no language setting today, and which languages and locales we support is not decided yet. Leave that to your rules or a later decision.

t21: (c), both. A duplicate reminder is worse than a missed one.

t22: An appointment booked less than 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead. Skip any 08:00 reminder that would fall at or after the appointment's start.

t23: Use the country code of the patient's phone number, with a country-to-provider table. Europe means the European countries in that table. Our developers change the table in configuration.

t24: Appointment starts are time-zone-aware datetimes, since Django has USE_TZ on. Each clinic has a time zone field. Phone numbers are free-text strings typed by reception and are not normalised.

t25: Receptionists use our own pages, not the Django admin. For a bulk move, staff select a doctor's appointments for a day and shift them to another doctor, another day, or both. They can also cancel the whole selection.

t26: Yes, as you put it. Replies by SMS are not read.

t27: Yes. Staff find rejected numbers in the list on the clinic's admin page, correct the number, and the entry leaves the list.

t28: Yes. Managers see due, sent and failed counts per clinic per day, and act outside the app.

## Turn 3 (session)

Your answers settle what was open. Below is the draft of the two main tests for you to approve, with the calls they depend on.

## Calls

- t29 (call): The PaaS scheduler runs a reminder command every minute, because the session's pick, owner deferred (t19): this meets your 08:05 limit without adding a process that runs all the time.
- t30 (call): Each clinic gets a reminder language setting, because the session's pick, owner deferred (t20): a text per language needs to know each clinic's language.
- t31 (call): The first language is Portuguese as written in Portugal, because the session's pick, owner deferred (t20): the first clinics are in Lisbon.
- t32 (call): Dates are written as 12/06/2031 and times as 10:30, in clinic time, because the session's pick, owner deferred (t20): Portuguese convention.
- t33 (call): Both reminders use the same text, because the session's pick, owner deferred (t20): one text to review.
- t34 (call): Providers are sent phone numbers in international form, such as +351912345678, because the session's pick: the form SMS APIs expect.
- t35 (call): The test stand-ins for the providers record each request with the time on the test's clock, because t15.

## The draft, for approval

How the tests run: each test books and moves appointments through the receptionists' own pages. It then moves its own clock forward one minute at a time and runs the reminder command at each minute, as the scheduler would. Postgres runs for real, and the two providers are replaced by stand-ins that record what they receive.

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And reminders are switched on for that clinic in Portuguese
  And patient P with phone "+351 912 345 678"
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30

Scenario: a booked patient is reminded the day before and at 08:00 on the day
  When time passes from 2031-06-11 09:00 to 2031-06-12 10:30 Lisbon time
  Then the Europe provider received exactly two messages for +351912345678
  And the first, at 2031-06-11 10:30 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 12/06/2031 às 10:30. Para alterar ou cancelar, ligue +351 213 000 000."
  And the second, at 2031-06-12 08:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 12/06/2031 às 10:30. Para alterar ou cancelar, ligue +351 213 000 000."
  And the rest-of-world provider received no messages

Scenario: a moved appointment is reminded at its new time only
  Given the receptionist has moved P's appointment to 2031-06-19 at 14:00
  When time passes from 2031-06-11 09:00 to 2031-06-19 14:00 Lisbon time
  Then the Europe provider received exactly two messages for +351912345678
  And the first, at 2031-06-18 14:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 19/06/2031 às 14:00. Para alterar ou cancelar, ligue +351 213 000 000."
  And the second, at 2031-06-19 08:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 19/06/2031 às 14:00. Para alterar ou cancelar, ligue +351 213 000 000."
```

The dates are in June, so Lisbon is one hour ahead of UTC. A mistake that treats clinic time as UTC would therefore show up in these tests.

**t36:** Do you approve this pair, including the Portuguese wording, as the definition of done for the feature?

## Questions the later stories need

**t37:** Which two providers are they? Does each accept an ID of our choosing and drop a second message with the same ID? My pick: a send that timed out is retried only through a provider that drops duplicates. Through a provider that doesn't, it is never retried and is marked "unknown". That follows your t21 rule that a duplicate is worse than a missed reminder.

**t38:** If the run or a provider is down, how late may a reminder still go out? My pick: up to one hour after its due time, and never at or after the appointment starts. After that it is counted as failed.

**t39:** Phone numbers are free text. Should a number typed without a country code, such as "912 345 678", be read as being in the clinic's country? And should a number that can't be read as a phone number at all go straight to the rejected-number list, without being sent, with the reason "not a phone number"? I'd pick yes to both.

**t40:** For the "your appointment changed" SMS (t21 b), this is my proposed wording:
- Moved: "Clínica Lisboa Centro: a sua consulta passou para 19/06/2031 às 14:00. Dúvidas: ligue +351 213 000 000."
- Cancelled: "Clínica Lisboa Centro: a sua consulta de 12/06/2031 às 10:30 foi cancelada. Dúvidas: ligue +351 213 000 000."

My pick is that it goes out only when a reminder for the old time was already sent, at the next run, at any hour. Is that right, or should it wait until morning when the change is made at night?

**t41:** A bulk move that changes only the doctor, with the same day and time, changes nothing the patient was told, since the text doesn't name the doctor. My pick: the reminders stay as they are and no change SMS is sent. Is that right?

## Turn 3 (owner)

t36: Approved, both scenarios and the Portuguese wording, as the definition of done.

t37: I don't know offhand which of the two drops a repeated ID; check each provider's API docs. Your rule is right either way: retry only through a provider that drops duplicates, otherwise mark it "unknown" and never retry.

t38: Agreed. A reminder may go up to one hour late, never at or after the appointment start, and otherwise counts as failed.

t39: Yes to both. Read a number without a country code as being in the clinic's country. Put a number that can't be read straight on the rejected list with "not a phone number", and don't send it.

t40: The wording is approved. Send it only if a reminder for the old time already went out. Don't send at night: a change made between 21:00 and 08:00 clinic time waits until 08:00, unless the old appointment time is before then, in which case send at once.

t41: Yes. Leave the reminders as they are and send no change SMS.

## Turn 4 (session)

The architecture phase comes next. Below are the decisions that your answers, the prompt or a strategy step already settle, each as a numbered call you can correct by number. After them are the questions only you can answer. I won't draft any story until all of these are answered.

On t37: I can't check the providers' API docs from here, because I don't know which providers they are. That is t89 below.

## Calls

**Capabilities and who owns what**
- t42 (call): Booking, which exists, stays the owner of appointments, clinics and patients' phone numbers, because boundary-communication#single-owner.
- t43 (call): Reminding patients of appointments is a capability of its own, because domain-first-packaging#identify-domains.
- t44 (call): Sending an SMS through the provider for a number's country is a capability of its own, because domain-first-packaging#identify-domains.
- t45 (call): The reminder capability reads appointments, clinics and phone numbers only through functions that booking exposes for it, because boundary-communication#remove-back-doors.
- t46 (call): The scheduled command hands the reminder run its collaborators: a booking reader, an SMS sender and the clock. As a result, none of the three capabilities imports another, because domain-first-packaging#no-sibling-domain-imports.
- t47 (call): Every rule in this feature is a plain function given its data, kept apart from the run that calls the collaborators, because compute-or-coordinate#logic-apart-from-collaborators.
- t48 (call): The run reads the clock once per pass and passes that moment to every decision, because time-in-tests#clock-in-coordination-only.
- t49 (call): The reminder capability owns every record of a reminder or notice: that it was decided, that sending was attempted, and the outcome, because boundary-communication#single-owner.
- t50 (call): The rejected-number list and the daily counts read those records only through the reminder capability's own functions, because boundary-communication#remove-back-doors.
- t51 (call): The two provider clients share no base code, and each fits one common send interface, because earned-abstraction#keep-duplication-under-three.

**Never twice, even after a crash**
- t52 (call): Reminder records are events in a Postgres table that is only ever added to, because design-for-replay#state-as-only-record.
- t53 (call): Before a provider is called, a "send started" event is stored, because design-for-replay#act-only-after-stored.
- t54 (call): The provider's answer is stored as its own event after the call, because design-for-replay#outside-effect-once-per-event.
- t55 (call): A provider that drops repeats is given the "send started" event's ID as its repeat-detection key, because design-for-replay#outside-effect-once-per-event.
- t56 (call): A later pass may find a "send started" with no outcome. It is sent again only through a provider that drops repeats; otherwise it is recorded as "unknown", because t37.
- t57 (call): A database rule allows only one "send started" per appointment, reminder kind and appointment time, because t21 ("A duplicate reminder is worse than a missed one").
- t58 (call): Only one pass runs at a time, using a Postgres advisory lock, because the session's pick: scheduler passes may overlap.
- t59 (call): Each pass works out which reminders are due from the current appointments and the stored events, with nothing scheduled ahead, because the session's pick: moves need no hook in booking.
- t60 (call): The rejected-number list and the counts are queries over the events, with no separate summary tables, because the session's pick: small volumes, nothing to rebuild.

**Time and time zones**
- t61 (call): Every reminder decision works in the clinic's time zone field, because utc-computation#utc-unless-one-zone-matters.
- t62 (call): Appointment start times are kept as the clinic's local date and time plus the clinic's zone, instead of a UTC moment, because utc-computation#utc-unless-one-zone-matters.
- t63 (call): Every other moment, including event times and the clock reading, is converted to UTC as soon as it enters the code, because utc-computation#convert-to-utc-on-entry.

**Provider failures**
- t64 (call): Each provider client reports one of three failures: number rejected, not accepted, or outcome unknown, because failure-identity#give-failure-identity.
- t65 (call): Each client turns its provider's HTTP errors and timeouts into those three and never passes the provider's own errors on, because failure-identity#translate-at-entry.
- t66 (call): A refused connection, or an error before the provider accepted the request, is "not accepted" and is retried on each pass until the reminder is an hour late, because t38.
- t67 (call): A timeout, or a server error once the request was sent, is "outcome unknown", because t21 ("A duplicate reminder is worse than a missed one").

**Shipping, rollout and monitoring**
- t68 (call): Moving appointment start times to local time is its own structural change that alters no behaviour, and it lands before the first reminder, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t69 (call): Each slice ships and can be rolled back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t70 (call): A per-clinic setting, off by default, decides whether a clinic's patients get any SMS, because "We roll this out clinic by clinic".
- t71 (call): The setting is named `sms_reminders`, and true means the clinic's patients get reminders, because flag-your-changes#name-and-classify-flag.
- t72 (call): The setting is turned on for the two Lisbon clinics first, then for more clinics one at a time, because flag-your-changes#activate-progressively.
- t73 (call): Each pass logs one structured entry with its counts of due, sent, rejected, not accepted and unknown, because dont-fly-blind#no-failure-signals.
- t74 (call): Whether reminders are healthy is judged by failed and late sends, not by how many were sent, because dont-fly-blind#vanity-metrics.
- t75 (call): Each new package exposes only what the scheduled command and the two pages call, because intentionally-public#default-unexported.
- t76 (call): The feature's reasoning is kept in one place, the design section of the file this session writes, because say-it-once#feature-reasoning-in-design-doc.

**Slices and small rules**
- t77 (call): Slice 0 is the app's first scheduled job: the PaaS runs the reminder command every minute, and the command only logs that it ran, because thin-vertical-slice#needs-slice-zero.
- t78 (call): The feature is cut into one vertical slice per kind, case or trigger, starting with the 24-hour reminder, because thin-vertical-slice#one-slice-not-split.
- t79 (call): Moves, cancels and bulk moves are scenarios inside the 24-hour and 08:00 stories rather than a story of their own, because t59.
- t80 (call): A country not listed in the country-to-provider table goes to the rest-of-world provider, because "one for Europe and one for the rest of the world".
- t81 (call): Phone numbers are read with the `phonenumbers` library, because the session's pick: the standard Python phone parser.

The planned slices, in order (vertical slices each work end to end):
1. Slice 0: the scheduled run.
2. Structural: appointment start times kept as local time plus zone.
3. Slice 1, vertical: the 24-hour reminder through the Europe provider, for clinics that are switched on. This is the walking skeleton.
4. Vertical: the 08:00 reminder.
5. Vertical: choosing the provider by the phone's country code.
6. Vertical: the rejected-number list.
7. Vertical: reading typed phone numbers.
8. Vertical: timeouts and late sends.
9. Vertical: the "your appointment changed" SMS.
10. Vertical: the managers' daily counts.

## Questions

**t82:** What should the reminder capability be called?
- `reminders`: names exactly what it sends. It misleads slightly, because the change SMS isn't a reminder.
- `appointment_notices`: covers both kinds of SMS. It sounds like booking confirmations, which are out of scope.
- `patient_messages`: broad. It invites unrelated messages.
- `reminding`: names the activity. It reads awkwardly as a package name.

I recommend `reminders`, citing domain-first-packaging#name-for-domain: the change SMS exists only because a reminder was already sent. Which do you pick?

**t83:** What should the SMS capability be called?
- `sms`: short and plain. It doesn't say that it chooses the provider.
- `texting`: plain English. It sounds informal.
- `sms_gateway`: suggests routing to providers. "Gateway" names a technical role, not a business one.
- `text_delivery`: about getting text to a phone. It suggests we track delivery receipts, which we don't.

I recommend `sms`. Which do you pick?

**t84:** Which capability holds the receptionists' rejected-number list and the managers' counts? Both are views of reminder records, so I'd pick the reminder capability.

**t85:** Does "24 hours before" mean the same clock time the day before, in clinic time, or exactly 24 hours earlier? On the two days a year the clocks change, these are an hour apart. I'd pick the same clock time the day before.

**t86:** Is `sms_reminders` a permanent per-clinic setting, because some clinics may never want SMS? Or is it a temporary rollout switch, removed once every clinic is on? And who changes it, along with each clinic's language: your developers in configuration, or someone on an admin page? I'd pick a permanent setting, changed by developers in configuration, like the provider table.

**t87:** What does the managers' "failed" count include? I'd pick: rejected numbers, reminders not sent within the hour, and "unknown" outcomes, all counted as failed.

**t88:** Which day does a reminder count towards: the clinic-local date it was due, or the date it was sent? I'd pick the date it was due.

**t89:** What are the two providers called? The stories, the configuration and the check of whether each drops repeated IDs all need their names.

**t90:** When a receptionist cancels an appointment, is the row deleted or marked as cancelled?

**t91:** Is the "clinic's admin page" one of your own pages? Does the app already tell managers and receptionists apart, so that only managers see the counts?

**t92:** Who should be alerted when the scheduled run stops, and how? I'd pick your developers, through a log-based alert on your PaaS, when no pass has been logged for 10 minutes.

**t93:** How long should reminder records be kept? They hold the phone number and the text sent. I'd pick: for as long as the appointment itself is kept.

## Turn 4 (owner)

t82: Your call, tell me what you pick and why.

t83: Your call, tell me what you pick and why.

t84: Your call, tell me what you pick and why.

t85: The same clock time the day before, in clinic time.

t86: Whether it's permanent or temporary is your call, tell me what you pick and why. Our developers change it in configuration. Each clinic's language isn't decided yet, so leave it to your rules or a later decision.

t87: Rejected numbers, reminders not sent within the hour, and "unknown" outcomes all count as failed.

t88: The clinic-local date it was due.

t89: MessageBird for Europe and Twilio for the rest of the world.

t90: The row is marked as cancelled, not deleted.

t91: Yes, it's our own page in the app. The app already has a manager role separate from receptionists, and only managers should see the counts.

t92: Our developers, through a log-based alert on the PaaS when no pass has been logged for 10 minutes.

t93: Keep them for as long as the appointment itself is kept.

## Turn 5 (session)

The handed-back items are settled below, each as a numbered call. Drafting the stories turned up a few more decisions only you can make, which come after the calls. Once they're answered I'll write the file and show you the stories.

On t89: as far as I know, neither MessageBird nor Twilio accepts a repeat-detection key when sending an SMS. I can't check their docs from here, so t100 handles that.

## Calls on what you handed back

- t94 (call): The reminder capability is named `reminders`, because the session's pick, owner deferred (t82): the change SMS exists only because a reminder was sent.
- t95 (call): The SMS capability is named `sms`, because the session's pick, owner deferred (t83): it owns the channel, and choosing the provider happens inside it.
- t96 (call): The rejected-number list and the daily counts live in `reminders`, because the session's pick, owner deferred (t84): both are views of reminder records, which t49 gives to `reminders`.
- t97 (call): `sms_reminders` is a permanent per-clinic setting, not a temporary rollout switch, because the session's pick, owner deferred (t86): a clinic whose language has no written text stays off indefinitely.
- t98 (call): Each clinic's reminder language sits next to `sms_reminders` in configuration, because t86.
- t99 (call): The app refuses to start if a clinic is switched on with a language that has no written text, and Portuguese is the only language with text so far, because t31.
- t100 (call): Neither MessageBird nor Twilio is treated as dropping repeats until its API docs show that it does, because the session's pick, owner deferred (t37): if the key isn't confirmed, a retry could duplicate.

## Calls on names and small mechanics

- t101 (call): `reminders` exposes `run_pass`, `rejected_numbers` and `daily_counts`, because domain-first-packaging#exports-extend-package-name.
- t102 (call): `sms` exposes `Sender`, because domain-first-packaging#exports-extend-package-name.
- t103 (call): The scheduled command is `manage.py send_reminders`, because the session's pick: it names what it does.
- t104 (call): A reminder time that falls in the hour skipped when clocks go forward is sent at the first minute after that hour, because the session's pick: clinics don't open then.

## Questions

**t105:** The rule that a reminder booked too late is skipped (t22) needs to know when each appointment got its current time. Does an appointment record when it was booked and when it was last moved?

**t106:** After a provider rejects a number, should later reminders to that same number still be attempted? I'd pick: no. They are skipped and counted as failed until the number is corrected.

**t107:** Does the receptionists' list show one entry per patient, holding the latest rejection? Or one entry per rejected reminder? I'd pick one entry per patient, showing the patient, the number as typed, the reason, and the appointment it was for.

**t108:** Where do receptionists see "unknown" outcomes (t21)? I'd pick: in the same list, with the reason "may not have been sent", so they can phone the patient. Once handled, the entry leaves the list when the appointment's time has passed.

**t109:** Do the change SMS messages count in the managers' due, sent and failed numbers, or are the counts for reminders only? I'd pick reminders only.

**t110:** When a change SMS is rejected or its outcome is unknown, does it go on the receptionists' list like a reminder? I'd pick yes.

**t111:** What should the output file be called? I'd pick `sms-reminders.md`, in the working directory.

## Turn 5 (owner)

t105: It records when it was booked; it does not record when it was last moved today.

t106: Agreed: skip later reminders to that number and count them as failed until staff correct the number.

t107: One entry per patient with the latest rejection, showing the patient, the number as typed, the reason and the appointment.

t108: Yes, same list, reason "may not have been sent". The entry leaves once handled and the appointment time has passed.

t109: Reminders only.

t110: Yes, put it on the same list.

t111: Write it all to one markdown file. The name and location are your call; tell me what you pick and why.

## Turn 6 (session)

I've written the design and stories to `sms-reminders.md` in the working directory, but they aren't final. Two decisions are still open (t112 and t114 below), and I couldn't run the session-feedback step (`workflow:feedback`), so the usual feedback counts are missing.

- t113 (call): The file is `sms-reminders.md` in the working directory, because the session's pick, owner deferred (t111): the name says what the feature is.

Every design choice in the file says what was decided and who decided it: your answer by thread number, the strategy step, or my pick where you handed the choice back. Nothing has been run or tested; the file is only the design and the stories.

**The epic** has the goal sentence, the out-of-scope lines, and how we'll check it works. It includes the two test scenarios you approved as the definition of done.

**The stories,** in the order they land:
1. Run the reminder pass every minute (slice 0: scheduler, log line and the 10-minute alert)
2. Keep appointment start times in clinic time (structural: a migration, no behaviour change)
3. Remind a patient the day before their appointment (slice 1, the walking skeleton; covers moves, cancels and bulk moves)
4. Remind a patient at 08:00 on the day of their appointment (the two approved scenarios pass here)
5. Send each reminder through the provider for the patient's phone country
6. Show receptionists the patients whose numbers a provider rejected
7. Read a typed phone number as the clinic would dial it
8. Never repeat a reminder that may already have gone out
9. Give up on a reminder that is an hour late
10. Tell a reminded patient when their appointment moves or is cancelled
11. Hold a change message made at night until 08:00
12. Show managers each day's due, sent and failed reminders

Stories 1 and 2 can be built at the same time. After story 3, every story changes the same reminder run, so they go one at a time.

Things to check when you read it:
- **Story 2 changes how appointments are stored.** Start times are kept as clinic-local time plus the zone (t62). This follows the project's time-zone rule (`utc-computation#utc-unless-one-zone-matters`). It is the most expensive call in the file, so overrule it by number if you want to keep storing UTC.
- **The repeat check rests on my pick, not on the docs.** As far as I know, neither MessageBird nor Twilio drops a repeated message ID, and I couldn't check their docs from here. So nothing is resent after a timeout (t100). If either provider's docs show it does drop repeats, that becomes one more story.
- **I read t108 one way.** An "unknown" entry leaves the receptionists' list when the appointment time has passed. There's no "mark handled" button.

**t112:** When an appointment is moved to a time whose day-before reminder time has already passed, should that reminder be skipped, as for a late booking (t22), or sent up to an hour late (t38)? I'd pick skip. That means booking has to record when an appointment's time was last set, because it records only when it was booked (t105). Stories 3 and 4 have no scenario for this case until you answer.

**t114:** Which stories must land before `sms_reminders` is switched on for the two Lisbon clinics? I'd pick stories 3, 4, 6, 8 and 9.

## Turn 6 (owner)

t112: Skip it, same as a late booking. The patient still gets the 08:00 reminder if that time is still ahead.

t114: Stories 1 to 4, 6, 8 and 9 must land before we switch on Lisbon. The rest can follow.

## Turn 7 (session)

I've added both answers to `sms-reminders.md`, so nothing in the file is open any more.

- **t112 (moves count like a late booking):**
  - The design table now has this rule. It also records that booking must now store when an appointment's time was last set, by a booking or a move, since today it only stores when it was booked.
  - The day-before story now has this case at its edge: a move one minute before the reminder time still gets the reminder, and a move one minute after does not. Its notes say the story adds the new "last set" time to booking.
  - The 08:00 story now covers a patient moved too late for the day-before reminder. They get the 08:00 reminder if the move happened before 08:00 on the day, and nothing if it happened at 08:01.
- **t114 (what must land before Lisbon):** The rollout part of the design and the dependency summary both list the seven stories that must land before Lisbon is switched on. Those are stories 1 to 4, 6, 8 and 9. The other five can follow.

One step is still missing: I couldn't run the session-feedback step (`workflow:feedback`). If you want it, run it before handing the stories to whoever builds them.

The file is ready for you to read and correct. Any decision in it can be changed by quoting its thread number.

## Turn 7 (owner)

DONE

