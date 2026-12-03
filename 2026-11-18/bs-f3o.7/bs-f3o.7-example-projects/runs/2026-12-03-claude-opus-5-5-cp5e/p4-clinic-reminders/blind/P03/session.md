# Session P03

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory has no code in it: no `manage.py` and nothing else I can read. So I can't check the models, the booking views or the settings myself yet.

We're in phase 1, the goal. Please answer each thread as "t<n>: ...".

**t1: Where is the code?** Give me the path to the Django project, or tell me there's no code to read. I'll use it to look up the appointment, clinic and patient models, how a booking is saved, and where the clinic's time zone is stored. That way I won't have to ask you those things.

**t2: The goal sentence.** My draft:

> As a clinic owner, I need each patient reminded by SMS before their appointment, so that fewer appointments are missed.

Who wants this, and why? The options I see:
- (a) The clinic owner wants fewer no-shows. This is my pick.
- (b) The patient wants not to forget.
- (c) Reception wants fewer phone calls.

If you say more than one, I'll ask "why" again until one reason is left. Each of items 1 to 8 then becomes a check on that capability. For example, item 7 becomes "managers see whether reminders are working".

**t3: The double-booking race.** Two receptionists booking the same slot is something that happens today. Should this work fix it?
- (a) Leave it out of scope, and the reminders simply follow whatever was booked. This is my pick.
- (b) Fix it here, as a second epic filed beside this one.

**t4: Patients who don't want SMS.** Can a patient opt out, or be marked as having no mobile number?
- (a) Yes, there's a per-patient "no SMS" flag that staff set. This is my pick.
- (b) Every patient with a phone number gets reminders.
- (c) Opt-out arrives by SMS reply (STOP).

**t5: Out of scope.** These are the lines I'd write. Strike or change any of them:
- No two-way SMS: patients can't confirm, cancel or reply through the reminder.
- No channel other than SMS, such as email or push.
- No editing of the reminder wording by clinic staff in the app.
- No reminders for staff or doctors.

**t6: The exit test.** In one sentence, in your own words: what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: There's no code to read here; work from the prompt and my answers. Each clinic has one time zone, set on the clinic, and appointments are booked in the clinic's local time.

t2: (a) The clinic owner wants fewer no-shows. Your sentence is fine.

t3: (a) Leave it out of scope. Reminders follow whatever was booked.

t4: (a) Yes, a per-patient "no SMS" flag that staff set. A patient with no mobile number gets no reminder.

t5: Keep all four lines as written.

t6: Patients at the clinics we've switched on, starting with the two in Lisbon, get a reminder 24 hours before and at 08:00 local on the day, never twice. Managers can see per clinic how many were due, sent and failed each day.

## Turn 2 (session)

Phase 2 is verification: how we'll know the feature works. Below are the calls I've settled from the strategies, then the questions. Answer any thread as "t<n>: ...". That includes overriding a call.

**Calls**

- t7 (call): The black-box tests drive the app through its staff pages over HTTP, because testing__black-box-integration#enter-through-public-interface.
- t8 (call): Postgres and the reminder run work for real in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): Both SMS providers are stubbed in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t10 (call): The feature has one happy and one unhappy black-box scenario, because testing#budget-each-layer.
- t11 (call): Each provider gets consumer-side contract tests that cover only what the app sends to it and reads back, because testing__contract#identify-what-you-use.
- t12 (call): Those contract tests run against a stub of each provider, because testing__contract#tests-against-stub.
- t13 (call): Both provider adapters pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
- t14 (call): The black-box tests are written in Python, because the prompt says "written in Python with Django".
- t15 (call): Unit tests run in Python under pytest with pytest-django, because the session's pick: the most widely used Django test tooling.
- t16 (call): Every decision about when a reminder is due is unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
- t17 (call): The black-box tests control the clock, because time-in-tests#how-tests-get-times (case 3: a reminder unfolds as time passes after booking).
- t18 (call): That clock is passed in where the reminder run is built, and no setting in the shipped app overrides "now", because time-in-tests#controlled-clock-as-collaborator.
- t19 (call): Every rule's cases are proven in unit tests of the function that holds the rule, not through the pages, because testing#push-tests-down.

**Questions**

**t20: Do you approve this happy path?**

```gherkin
Scenario: a booked patient is reminded 24 hours before
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678" holding "10:00"
  And the manager's page for Lisbon Baixa on 2031-05-13 shows due 1, sent 1, failed 0
```

**t21: The unhappy path.** The two failures that would cost the most:
- (a) A moved appointment is still reminded at its old time. This is a wrong result, and it's hard to undo: the patient comes at the wrong time, and the clinic loses the slot anyway. This is my pick.
- (b) A send that timed out is retried and arrives twice. This is also a wrong result and breaks your rule 3, but it's cheaper: the patient gets an annoying duplicate, nothing more.

Option (a) as a scenario: P is booked for 2031-05-14 10:00, and a receptionist moves it to 2031-05-15 10:00. When it is 2031-05-13 10:01 in Lisbon, the Europe provider has received no message to "+351912345678", and the manager's page for 2031-05-13 shows due 0. Which do you pick?

**t22: A patient gets the reminder SMS. What does the patient do with it next?**
- (a) They come, or they call the clinic to change it. So the SMS carries the clinic's name, the date and time, and the clinic's phone number. This is my pick.
- (b) They come. The SMS carries only the date and time.

**t23: A receptionist learns that a reminder failed. What does the receptionist do with it next?**
- (a) They see it in a list of their clinic's failed reminders, with the reason ("number rejected" or "provider unreachable"). They phone the patient and fix the number on the patient's record. Any later reminder then goes to the fixed number. This is my pick.
- (b) The same as (a), and they also press "resend" on that reminder.
- (c) They only phone the patient. Nothing is changed in the app.

**t24: A manager sees a clinic's daily counts of due, sent and failed. What does the manager do with them next?**
- (a) When the failed count is above zero, they open that day's failed reminders for the clinic, the same list as in t23. This is my pick.
- (b) They only watch the numbers.
- (c) They export the counts to a spreadsheet.

## Turn 2 (owner)

t20: Approved.

t21: (a). Keep in mind that for us a duplicate is worse than a missed reminder, so (b) still needs solid coverage below the black-box layer.

t22: (a). Clinic name, date and time, and the clinic's phone number.

t23: (a). The list in the clinic's admin page is where staff find rejected numbers. There's no resend button for now.

t24: (a).

## Turn 3 (session)

The verification phase is settled. For t21 (b), I'll put the never-twice rule under timeouts and crashes into the failures story, with the edge cases proven in unit tests.

This is the architecture phase. First come the calls I've settled from the prompt, your answers and the strategies; override any of them by number. Then come the questions I need answered before I draft any story.

**Calls**

Capabilities and structure
- t25 (call): Booking, the app's existing code for booking patients into slots, is a capability the feature reads from, because the prompt says "Receptionists book patients into slots".
- t26 (call): Reminders is a capability of its own, because domain-first-packaging#identify-domains.
- t27 (call): That capability is named `reminders`, because the prompt uses "reminder" for one thing throughout.
- t28 (call): Sending a text through a provider is a capability of its own, apart from reminders, because domain-first-packaging#identify-domains.
- t29 (call): Each capability is its own top-level Django app, because structure-is-intent#tree-shows-boundaries.
- t30 (call): The reminder run is a coordinating module above the capabilities, and no capability imports another, because domain-first-packaging#no-sibling-domain-imports.
- t31 (call): The coordinating module is named `reminder_run`, because the session's pick: it names what it does.
- t32 (call): Every decision in the feature is a pure function of its inputs, kept apart from the code that touches the database, the clock or a provider, because compute-or-coordinate#logic-apart-from-collaborators.
- t33 (call): The run is handed its clock, appointment reader, reminder store and sender already set up, because testing__unit#collaborators-received-set-up.
- t34 (call): The run reads the clock once per pass and hands that instant to every decision, because time-in-tests#clock-in-coordination-only.

Who owns which data
- t35 (call): Booking is the single owner of appointments, because boundary-communication#single-owner.
- t36 (call): The run reads appointments only through a function that booking exposes, never through its tables, because boundary-communication#remove-back-doors.
- t37 (call): The patient code owns the mobile number and the no-SMS flag, because boundary-communication#single-owner.
- t38 (call): The clinic code owns the zone, the phone number and the reminders switch, because boundary-communication#single-owner.
- t39 (call): Reminders owns the reminder records, and the counts and the failed list read them only through reminders, because boundary-communication#single-owner.
- t40 (call): The SMS capability owns which provider serves which region, because boundary-communication#single-owner.
- t41 (call): The two provider adapters share the send interface and nothing more, because earned-abstraction#keep-duplication-under-three.
- t42 (call): The provider is chosen by which adapter is handed to the send, never by a setting inside one shared sender, because earned-abstraction#extract-shared-part.

When a run stops partway
- t43 (call): The run stores a "reminder sending" event before it calls a provider, because design-for-replay#act-only-after-stored.
- t44 (call): The run stores the provider's answer as a "reminder sent" or "reminder failed" event, because design-for-replay#outside-effect-once-per-event.
- t45 (call): Postgres refuses a second "reminder sending" event for the same appointment, kind and appointment start, because design-for-replay#outside-effect-once-per-event.
- t46 (call): Reminder events are rows in a table in the app's Postgres database, because the prompt says "Django and Postgres".
- t47 (call): The run reads the current appointments on every pass instead of keeping its own schedule, because the session's pick: moves need no extra wiring.

Time and zones
- t48 (call): Each clinic's zone decides the date and the 08:00, because t1 says "Each clinic has one time zone, set on the clinic".
- t49 (call): Appointment times are kept as local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
- t50 (call): Every other instant, the clock included, is UTC from the moment it enters the code, because utc-computation#convert-to-utc-on-entry.
- t51 (call): Each time decision is tested with a zone east of it and one west of it, because utc-computation#test-east-and-west.
- t52 (call): The tests run with the machine's zone east of UTC and again west of it, because utc-computation#run-tests-in-other-zones.

Failures
- t53 (call): "Number rejected" and "provider unreachable" each have an identity the run compares, because failure-identity#give-failure-identity.
- t54 (call): Each adapter turns its provider's errors into those identities and lets no provider error past it, because failure-identity#translate-at-entry.
- t55 (call): Each reminder's failure is reported on its own, never merged across a pass, because failure-identity#split-by-what-caller-acts-on.

Rollout and signals
- t56 (call): A per-clinic switch decides whether that clinic's patients are reminded, because the prompt says "We roll this out clinic by clinic".
- t57 (call): The switch is a rollout flag, removed once every clinic is on, because the prompt says "not to everyone at once".
- t58 (call): The switch is named `sms_reminders`, and true means reminders go out for that clinic, because flag-your-changes#name-and-classify-flag.
- t59 (call): The switch is off by default, because flag-your-changes#wire-behind-flag-off.
- t60 (call): Your team sets the switch for each clinic in Django admin, because the session's pick: no new page needed.
- t61 (call): The two Lisbon clinics are switched on first, because t6 says "starting with the two in Lisbon".
- t62 (call): The flag's removal condition is written beside it in the code, because flag-your-changes#name-and-classify-flag.
- t63 (call): Each slice ships and rolls back on its own, adding only new tables and columns, because many-more-much-smaller-steps#shared-rollback-fate.
- t64 (call): Any reshaping of existing booking, patient or clinic code lands first, as a structural story of its own, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t65 (call): The "due" count is worked out from the appointments, not from the run's own records, because dont-fly-blind#vanity-metrics.
- t66 (call): The manager's page shows when the run last finished a pass, because dont-fly-blind#no-failure-signals.
- t67 (call): The run logs one structured event per send attempt, carrying its decision and outcome, because dont-fly-blind#no-failure-signals.

Exports, documentation and slices
- t68 (call): Each package exposes only the names its `__init__.py` lists, because intentionally-public#default-unexported.
- t69 (call): `reminders.due` returns the reminders due at a given instant, because domain-first-packaging#exports-extend-package-name.
- t70 (call): `reminders.Log` holds the stored reminder events, because domain-first-packaging#exports-extend-package-name.
- t71 (call): `reminders.daily_counts` gives a clinic's due, sent and failed counts for a day, because domain-first-packaging#exports-extend-package-name.
- t72 (call): `reminders.failures` lists a clinic's failed reminders for a day, because domain-first-packaging#exports-extend-package-name.
- t73 (call): The design's reasoning is kept once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t74 (call): Slice 0 runs the new background process on the PaaS and only logs each pass, because thin-vertical-slice#needs-slice-zero.
- t75 (call): The feature is cut by part, one vertical slice per part, because thin-vertical-slice#one-slice-not-split.
- t76 (call): Slice 1 is the 24-hour reminder, because the prompt lists it first.
- t77 (call): Slice 1 sends through the Europe provider, because t6 says "starting with the two in Lisbon".

The parts behind t75 are:
- the 24-hour reminder
- moved and cancelled appointments
- the 08:00 reminder
- patients who can't or won't get SMS
- the rest-of-world provider
- switching which provider a region uses
- failures shown to staff
- daily counts for managers

**Questions**

**t78: What should the capability that sends texts through providers be called?**
- `sms`: names the channel the team already says. It could mislead a reader into thinking it also holds SMS content, such as the reminder wording.
- `texting`: names the act of sending a text to a phone. It's informal.
- `messaging`: broad. It suggests chat, email or two-way messages, which aren't here.
- `outbound_sms`: says that only sending is handled. It's long.
- `sms_gateway`: names a technical role, not what the capability is responsible for.

My pick is `sms`, per domain-first-packaging#name-for-domain. Exports would then read `sms.send`, `sms.NumberRejected` and `sms.ProviderUnreachable`.

**t79: Does the app already call either SMS provider today, for anything?**
- (a) No. Both adapters are new. This is my pick.
- (b) Yes. Tell me for what. I'd then reuse that client rather than build a second one.

**t80: How should reminders run in the background?**
- (a) A second process type on the PaaS (a worker) from the same codebase, doing one pass a minute. This is my pick.
- (b) The PaaS's scheduler, running a management command every few minutes.
- (c) Celery with a broker. This adds infrastructure you don't run today.

**t81: Across a daylight-saving change, what does "24 hours before" mean?**
- (a) The same clock time on the previous day. A Monday 10:00 appointment is reminded at Sunday 10:00. This is my pick.
- (b) Exactly 24 hours of elapsed time. Across a change, that's 09:00 or 11:00 on the clock.

**t82: What happens to a reminder whose time has already passed when it could first be sent?** This covers a late booking, a run that was down, or a retry.
- (a) It's sent if it's no more than 2 hours late, and never after the appointment's start. Otherwise it's skipped and recorded as "missed". This is my pick.
- (b) It's sent at any time before the appointment's start.
- (c) It's never sent late.

**t83: Do your providers accept an idempotency key, so that a repeated send with the same key isn't delivered twice?**
- (a) Both do.
- (b) Neither does.
- (c) You don't know. I'd plan as for (b).

**t84: Which failed sends are retried?** This assumes (b) or (c) in t83.
- (a) Only failures where the provider surely got nothing, such as a refused connection. These are retried within t82's window. A timeout, or a stop between the call and the record, is recorded as "outcome unknown" and never retried. This is my pick.
- (b) Timeouts are retried as well, accepting a rare duplicate.

**t85: An appointment is moved or cancelled after a reminder for it already went out. What does the patient get?**
- (a) A short SMS saying the appointment was moved (with the new date and time) or cancelled. Reminders for the new time then follow the usual rules. This is my pick.
- (b) Nothing beyond the usual reminders for the new time. Staff tell the patient.

**t86: In your item 6, what is the "wrong impression" to avoid?**
- (a) A reminder going out late or out of order, and staff seeing "sent" when it's unknown whether the patient got it. This is my pick, and t82 and t84 cover it.
- (b) Something else. Please describe it.

**t87: What decides a patient's region?**
- (a) The country code of the patient's mobile number. "Europe" is a list of country codes that your team keeps in the SMS settings. This is my pick.
- (b) The clinic's country.

**t88: How is a region's provider changed?**
- (a) Your team changes a setting in Django admin. It takes effect on the next send, with no deploy. This is my pick.
- (b) An environment variable, changed at deploy time.

**t89: What language is the reminder written in?**
- (a) One wording per language that you supply, with the language set on each clinic. This is my pick.
- (b) Each clinic country's main language, with the wording in the code.
- (c) English only.

**t90: On the manager's page, what counts as "due", and on which day is a reminder counted?**
- (a) "Due" excludes patients with no mobile number or with "no SMS" set. Each reminder is counted on the day it was due, in the clinic's zone. This is my pick.
- (b) Those patients count as due and are shown as "skipped".

**t91: Who is told when the reminder run stops or keeps failing?**
- (a) The manager's page shows when the last pass finished (t66), and your error tracker gets an error when a pass fails. This is my pick. Tell me which tracker, if you have one.
- (b) Only the manager's page.

**t92: Besides sending each message, does the feature change anything at the providers?** This covers things like registering numbers, sender IDs or templates.
- (a) No. This is my pick.
- (b) Yes. Tell me what.

**t93: When does a reminder count as "sent"?**
- (a) When the provider accepts it. Delivery receipts from the handset are out of scope. This is my pick.
- (b) When the provider reports delivery to the handset. This needs a webhook from each provider.

**t94: Does the clinic record already hold the clinic's phone number?**
- (a) Yes.
- (b) No. I'd add it to the clinic record.

**t95: Does the patient record have a mobile number field, and in what format?**
- (a) Yes, in international format.
- (b) Yes, in free text. I'd normalise it when the reminder is sent.
- (c) No.

**t96: Are staff accounts tied to clinics, and is "manager" an existing role?**
- (a) Both are true. Receptionists see their clinic's failed list, and managers see counts for their clinics. This is my pick.
- (b) Something else. Please describe it.

**t97: Is "the clinic's admin page" from t23 Django admin, or a page of the app itself?**
- (a) A page of the app that staff use. This is my pick.
- (b) Django admin.

## Turn 3 (owner)

t78: Your call, tell me what you pick and why.
t79: (a) No, neither provider is called today; both adapters are new.
t80: Your call, tell me what you pick and why.
t81: (a) Same clock time on the previous day.
t82: (a), but an appointment booked less than 24 hours ahead gets no 24-hour reminder at all, only the 08:00 one if that is still ahead.
t83: (c) I don't know; plan as for neither.
t84: (a) A duplicate annoys patients more than an occasional missed reminder, so don't retry timeouts.
t85: (a) A short moved or cancelled SMS, then the usual reminders.
t86: (a).
t87: (a) The country code of the patient's mobile number.
t88: (a) A Django admin setting, effective on the next send.
t89: (a) We supply one wording per language, set on each clinic.
t90: (a) Count each reminder on the day it was due, in the clinic's zone. Managers want due, sent and failed per clinic per day.
t91: (a) Yes, we use Sentry.
t92: (a) No.
t93: (a) Sent when the provider accepts it.
t94: (a) Yes.
t95: (b) Yes, as free text.
t96: (a) Both are true.
t97: (a) A page of the app that staff use; that's where they find the list of rejected numbers.

## Turn 4 (session)

You handed t78 and t80 back to me, so those are now my picks, recorded as "the session's pick, owner deferred". Your other answers raise a few new choices and one new output. Calls first, then questions.

**Calls**

Your hand-backs
- t98 (call): The SMS capability is named `sms`, because the session's pick, owner deferred: it's the word your team already uses, and its exports read cleanly.
- t99 (call): Reminders run in a worker process from the same codebase, one pass a minute, because the session's pick, owner deferred: a test can build the worker with a clock it controls.

Timing and retries
- t100 (call): An appointment booked less than 24 hours ahead gets no 24-hour reminder, only the 08:00 one if that is still ahead, because t82.
- t101 (call): A send that failed before it reached the provider has its own identity, `sms.Unreachable`, and is retried on later passes within t82's window, because t84.
- t102 (call): A send that timed out has its own identity, `sms.OutcomeUnknown`, and is never retried, because t84.
- t103 (call): A run that stops between a provider call and its record leaves that attempt as "outcome unknown", never retried, because t84.

How attempts are recorded (this refines t43 and replaces t45)
- t104 (call): Each attempt stores an "attempt started" event before the provider is called, because design-for-replay#act-only-after-stored.
- t105 (call): Postgres refuses a second "attempt started" event with the same attempt number for the same reminder, because design-for-replay#outside-effect-once-per-event.

Moved and cancelled notices
- t106 (call): A moved or cancelled notice goes only to a patient who already got a reminder for the old time, because t85.
- t107 (call): A notice is sent and recorded the same way a reminder is, because design-for-replay#outside-effect-once-per-event.

Settings, wording and numbers
- t108 (call): The list of "Europe" country codes is a Django admin setting owned by `sms`, because t88 says "A Django admin setting".
- t109 (call): The wording lives in the repository, one template per language, because t5 rules out clinic staff editing the wording in the app.
- t110 (call): Each clinic gets a language field, owned by the clinic code, because t89 says "set on each clinic".
- t111 (call): Free-text mobile numbers are parsed with the `phonenumbers` library when a message is sent, because the session's pick: the standard Python number parser.

Signals and access
- t112 (call): A failed pass is reported to Sentry, because t91.
- t113 (call): The worker checks in with a Sentry cron monitor on every pass, so a stopped run raises an alert, because dont-fly-blind#no-failure-signals.
- t114 (call): The failed list is on the clinic's staff page in the app, and only that clinic's staff see it, because t97.
- t115 (call): Managers see the daily counts for their own clinics only, because t96.

Exports
- t116 (call): `sms.send` sends one text to one number through that number's region's provider, because domain-first-packaging#exports-extend-package-name.
- t117 (call): `sms.NumberRejected` is the identity for a number the provider refused, because domain-first-packaging#exports-extend-package-name.

**Questions**

**t118: A patient gets a "moved" or "cancelled" SMS. What does the patient do with it next?**
- (a) They come at the new time, or they call the clinic. So the notice carries the clinic's name, the new date and time (or the word "cancelled"), and the clinic's phone number. This is my pick.
- (b) They just note the change. The notice carries only the new date and time, or "cancelled".

**t119: A move or cancellation happens late in the evening, for example during a bulk move the night a doctor calls in sick. When is the notice sent?**
- (a) Notices are held between 21:00 and 08:00 in the clinic's time and sent at 08:00. This is my pick.
- (b) At once, at any hour.

**t120: On the manager's page, where do "outcome unknown" and "missed" go?**
- (a) Both count as failed. The staff list shows each one's reason. This is my pick.
- (b) Each gets its own column next to due, sent and failed.

**t121: Does the clinic record hold the clinic's country?**
- (a) Yes.
- (b) No. I'd add it to the clinic record.

**t122: A mobile number can't be parsed. What happens?**
- (a) Numbers without a "+" are read as numbers of the clinic's country. A number that still can't be parsed is never sent to a provider. It's recorded as failed with the reason "number not valid" and shown in the staff list. This is my pick.
- (b) It's sent to the provider as written, and any rejection is treated as in t117.

**t123: Someone tries to switch on a clinic whose language has no wording yet. What happens?**
- (a) The admin refuses to switch it on and names the missing language. This is my pick.
- (b) It's switched on, and its reminders go out in English.

**t124: What should the markdown file be called?** My pick is `sms-reminders.md` in the working directory.

## Turn 4 (owner)

t118: (a). Clinic name, new date and time (or "cancelled"), and the clinic's phone number.
t119: (a). Hold notices between 21:00 and 08:00 clinic time and send them at 08:00.
t120: (a). Managers asked for due, sent and failed per day, so both count as failed, and the staff list shows the reason.
t121: (b). It doesn't hold it today, so add it to the clinic record.
t122: (a). Read numbers without "+" as the clinic's country. If it still can't be parsed, never send it; record it as failed with "number not valid" and show it in the staff list.
t123: (a). Refuse to switch it on and name the missing language.
t124: Yes, one markdown file, `sms-reminders.md` in the working directory.

## Turn 5 (session)

Before I write the file, your answers leave three small gaps and one fact to check. Calls first, then the questions.

**Calls**

- t125 (call): Dates in messages follow Django's locale format for the clinic's language, because t89 sets the language on each clinic.
- t126 (call): Your team sets the clinic's country in Django admin, next to the switch, because the session's pick: same place as the switch.
- t127 (call): A clinic with no country can't be switched on, because t122 reads numbers using the clinic's country.
- t128 (call): Staff set "no SMS" on the patient's edit page in the app, because t4 says it's a flag "that staff set".

**Questions**

**t129: An appointment is moved to less than 24 hours ahead. What happens to its 24-hour reminder?**
- (a) None is sent, the same as for a late booking. This is my pick.
- (b) It's sent at once.

**t130: Does the appointment record keep when it was booked or last moved?** The late-booking rule in t82 needs this.
- (a) Yes.
- (b) No. Booking would add it.

**t131: A reminder for the old time ended as "outcome unknown", and then the appointment is moved or cancelled. Does the patient get the notice?**
- (a) Yes. The patient may have seen the reminder, so the notice is sent. This is my pick.
- (b) No. Only a confirmed "sent" reminder leads to a notice.

**t132: Do moved and cancelled notices count on the manager's page?**
- (a) No. The counts cover reminders only, and a failed notice shows in the staff list with its reason. This is my pick.
- (b) Yes, in the same due, sent and failed counts.

## Turn 5 (owner)

t129: (a). No 24-hour reminder is sent, the same as a late booking. They get only the 08:00 reminder, if that is still ahead.

t130: (b). It doesn't keep that today. How you add it is your call; tell me what you pick and why.

t131: (a). Send the notice, because the patient may have seen the old reminder.

t132: (a). The counts cover reminders only, and failed notices show in the staff list with their reason.

## Turn 6 (session)

I've written the design and all 13 stories to `sms-reminders.md`. Please review it before we call it final.

**Your hand-back on t130, and the calls I made while drafting.** Override any of these by number.
- t133 (call): Booking records the moment each appointment got its current start time, both when it's booked and on every move, because the session's pick, owner deferred: one field serves both the late-booking rule and the late-move rule.
- t134 (call): Appointments that exist before that field count as booked long ago, so their reminders go out as usual, because the session's pick, owner deferred: existing bookings keep getting reminders.
- t135 (call): Slice 1 is split into two stories, the provider adapter (1a) and the 24-hour reminder itself (1b), behind the clinic switch, because thin-vertical-slice#one-slice-not-split (case 3). Together they'd be about 750 changed lines, against a limit of about 500.
- t136 (call): A server error from a provider after it received the text counts as "outcome unknown" and is never retried, because t84 retries only sends that surely went nowhere.
- t137 (call): A provider refusing the request for any reason other than the number counts as "unreachable" and is retried within the window, because t84.
- t138 (call): A provider call gives up after 10 seconds, because the session's pick: short enough to keep a pass moving.
- t139 (call): The Lisbon clinics are switched on only after the failure-handling story and the managers' counts have landed, because dont-fly-blind#no-failure-signals.

**What's in the file**
- **Epic section:**
  - the goal sentence and out-of-scope lines
  - how the feature is verified, including the approved happy path and the unhappy path you picked
  - the architecture, where every decision names its source: your answer, the prompt, the strategy step cited, or the session's pick
- **Slice 0:** run the background worker. Sentry alerts the team when it stops.
- **Slice 1a:** send a text through the Europe provider.
- **Slice 1b, the walking skeleton:** remind a patient the day before their appointment.
- **Then:**
  - moves and cancellations, including bulk moves
  - never sending a message twice when a provider fails
  - moved and cancelled notices
  - the 08:00 reminder
  - patients with "no SMS" or no mobile number
  - choosing the provider by region
  - changing a region's provider
  - the staff failed list
  - the managers' counts
  - refusing to switch on an incomplete clinic
- **A dependency summary** at the end: one serial lane through the sending code, plus three stories that can run in parallel with it.

**Things to know**
- The never-twice story has more scenarios than usual (eight). That's on purpose: it covers every edge of your rule that a duplicate is worse than a missed reminder.
- Three stories wait on text from you: the Portuguese reminder wording, and the moved and cancelled wordings.
- The workflow:feedback skill can't be loaded in this session, so its counts line isn't included.

**t140: Do you approve the stories as written?** Correct any story or call by its thread number, or name the story and the change. I'll edit the file in place.

## Turn 6 (owner)

t140: Approved as written. The calls t133–t139 stand. DONE

## Turn 7 (session)

`sms-reminders.md` is final as written, and the calls t133 to t139 stand. Nothing has been filed in a story tracker; the stories live only in that file.

Before work starts:
- **Wording:** you need to supply the Portuguese reminder text before the day-before reminder story lands. The moved and cancelled notices need their own wording before that story.
- **Order:** the worker story and the Europe provider story can begin in parallel. The dependency summary at the end of the file gives the order for the rest.
- **Rollout:** the two Lisbon clinics get switched on only after the never-send-twice story and the managers' counts have landed. No clinic outside Europe is switched on before the region-routing story lands.

## Turn 7 (owner)

DONE

