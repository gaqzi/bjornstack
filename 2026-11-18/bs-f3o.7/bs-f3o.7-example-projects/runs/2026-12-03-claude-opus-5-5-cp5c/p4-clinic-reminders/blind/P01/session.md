# Session P01

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find any code in the working directory (`/private/var/folders/.../story-eval.yqPNps`; there's no `manage.py`). I haven't made any design choices yet, so I haven't read any strategies beyond the index.

## Phase 1: Goal

From your list, everything looks like one feature. Items 1 and 2 are the two kinds of reminder, and items 3 to 8 are checks on how they get sent, how failures are handled and how it's rolled out. None of them is something anyone would want without reminders existing, so it all stays in one epic. Before I can write the story sentence, I need to know who it's for and why.

**t1:** Who is the actor, and why do they want reminders? I see two options:
- (a) *As a clinic owner, I need my patients reminded by SMS before each appointment, so that fewer appointment slots are lost to no-shows.*
- (b) *As a patient, I need an SMS reminder before my appointment, so that I don't miss it.*

I'd pick (a), since you said the owners are the ones asking for this. Which one is right, and is "fewer no-shows" really the reason? If the reason is something else, like less time spent phoning patients, please tell me.

**t2:** Where is the codebase? To write the stories against your real code, I need to read the Django models for appointment, slot, clinic, patient and phone number, and see how bulk moves and bookings are done. Please give me a path. If the code isn't available, tell me that too. Then I'll ask you about those facts instead of reading them.

**t3:** In one sentence: what will be true once this ships that isn't true today?

**t4:** These are the out-of-scope lines I'd suggest. Please strike, edit or add to them:
- Patients replying to the SMS (to confirm, cancel or reschedule) isn't handled.
- No reminders by email, push notification or any channel other than SMS.
- Two receptionists booking the same slot is a separate problem and isn't fixed here.
- No reminders for anything other than appointments, such as recalls, follow-ups or billing.

Once t1 and t3 are answered, I'll move on to verification, then architecture. This builds code, so the architecture phase will run. That's where providers, background jobs, retries and per-clinic rollout get decided.

## Turn 1 (owner)

t1: (a) is right: clinic owners asking for it, to cut slots lost to no-shows. Less phoning is a nice side effect, but no-shows are the reason.

t2: The code isn't available for this session. Ask me about models, bookings and bulk moves and I'll answer.

t3: Patients at the clinics we switch on get an SMS 24 hours before their appointment and another at 08:00 clinic-local time on the day, matching any moves or cancellations, and managers can see per clinic how many reminders were due, sent and failed each day.

t4: Keep all four lines as written. Add one more: no change to how appointments are booked or moved, beyond keeping reminders in step with them.

## Turn 2 (session)

The goal is settled:

> **As a clinic owner, I need my patients reminded by SMS before each appointment, so that fewer appointment slots are lost to no-shows.** (t1)

This builds code, so the architecture phase will run. Below is **phase 2: Verification**. I read the testing, black-box, contract, compliance-suite and time-in-tests strategies.

### Calls (correct any of them by number)

- t5 (call): The end-to-end tests are written in Python, because "It is written in Python with Django".
- t6 (call): Unit tests run in Python with pytest and pytest-django, because the session's pick: standard tooling for Django projects.
- t7 (call): Postgres and the app's own reminder run are real in the black-box tests, and the two SMS providers are stubbed at their HTTP boundary, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): Each provider gets consumer contract tests covering only the send call and the responses we act on (sent, timeout, number rejected), because testing__contract#identify-what-you-use.
- t9 (call): Those contract tests run against a stub of each provider, because testing__contract#tests-against-stub.
- t10 (call): Both provider adapters pass one shared compliance suite, each through its own factory, because compliance-test-suites#two-implementations-one-contract.
- t11 (call): Which reminder is due at a given moment is unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
- t12 (call): The black-box tests run the reminders with a clock that the test sets and moves forward, because time-in-tests#how-tests-get-times; not fixed data: the subject is time passing.
- t13 (call): That clock is passed in as a collaborator, and no shipped code reads a setting that overrides "now", because time-in-tests#controlled-clock-as-collaborator.
- t14 (call): When each reminder is due, the message text, picking the provider and the daily counts are proven in unit tests, not through the entry point, because testing#push-tests-down.
- t15 (call): The feature has two boundaries, so it gets one happy/unhappy pair for each: reminders going out, and the reminders report, because testing#budget-each-layer.

### Questions

These are code facts (from t2: you'll answer them).

**t16:** How does a receptionist book, move and cancel one appointment today: which pages or URLs? And is a move an edit of the same appointment row, or a cancellation plus a new booking?

**t17:** How does the bulk move work when a doctor is ill? Is it a page, a Django admin action or a script? Does it move all the appointments in one request and one transaction?

**t18:** What do the clinic and patient records hold? Specifically: does a clinic have a time zone field (an IANA name?) and a country? What format is a patient's phone number stored in, and does a patient have a country or address?

**t19:** Users and roles: do managers and other staff exist as roles in the app? Is each one tied to one clinic, to several, or to none?

Happy path for reminders going out (the message text and the provider choice come later, in architecture):

```gherkin
Scenario: a booked patient gets both reminders, once each
  Given clinic C switched on for reminders, in time zone "Etc/GMT-2"
  And patient P with phone number "+447700900123"
  And a receptionist booked P at C for 2031-03-11 14:00 clinic time
  When time passes from 2031-03-09 12:00 to 2031-03-11 14:00 clinic time
  Then the SMS provider received a reminder to "+447700900123" at 2031-03-10 14:00 clinic time
  And it received a reminder to "+447700900123" at 2031-03-11 08:00 clinic time
  And it received no other message to "+447700900123"
```

**t20:** Do you approve this happy path?

**t21:** Which failure should be the unhappy path for reminders going out? Both of these give the patient a wrong result:
- (a) **Moved:** a receptionist moves P's appointment (or a bulk move takes it along). The reminders go out for the new time, and nothing is sent for the old time. If this fails, the patient turns up at the old time, and a bulk move multiplies that across many patients.
- (b) **Cancelled:** a receptionist cancels P's appointment, and no reminder is sent. If this fails, the patient travels to an appointment that no longer exists.

I'd pick (a), because the bulk move puts the most patients at risk at once.

Happy path for the reminders report:

```gherkin
Scenario: a manager sees a day's reminders for their clinic
  Given clinic C switched on for reminders
  And three appointments at C on 2031-03-11 whose reminders fall due on 2031-03-10
  And the SMS provider rejects the phone number of one of those patients
  When time passes to the end of 2031-03-10 clinic time
  And a manager of C opens the reminders report for C
  Then the row for 2031-03-10 shows due 3, sent 2, failed 1
```

**t22:** Do you approve this happy path? I'll draft its unhappy path once t19 tells me how managers relate to clinics.

What the actor does with each output next:

**t23:** What does a member of staff do next with a **failed reminder**? My guess is that they see it in a list for their clinic with the reason (timed out or number rejected), phone the patient, and correct the number. Nothing gets resent automatically, and there's no resend button.

**t24:** What does a manager do next with **a day's counts for a clinic**? My guess is that they compare due against sent and failed, and ask staff about the failures. There's no export and no alert.

**t25:** What does a patient do next with **a reminder SMS**? My guess is that they come to the appointment, or phone the clinic if they can't make it. Replies stay out of scope (t4).

## Turn 2 (owner)

t5–t15: No corrections; all calls stand.

t16: Booking, moving and cancelling go through the receptionist's appointment page for the clinic (`/clinic/<id>/appointments/`), with a new form, an edit form and a cancel button. A move edits the same appointment row (new start time and possibly a new doctor). A cancel sets the row's status to cancelled; it is not deleted.

t17: It's a staff page: pick the ill doctor and a date range, then pick a new doctor or new times. It moves all the selected appointments in one request and one transaction, editing each row in place like a single move.

t18: A clinic has a time zone field holding an IANA name, and a country. A patient's phone number is stored as entered, mostly but not reliably in international format. A patient has no country or address field.

t19: Yes, there are receptionist and manager roles. Each staff user, managers included, belongs to exactly one clinic.

t20: Approved.

t21: Agreed, (a) the move, including the bulk move.

t22: Approved.

t23: Yes. They see it in a list on the clinic's admin page with the reason, phone the patient and fix the number. There is no automatic resend and no resend button.

t24: Yes. They compare the counts and ask staff about the failures. There is no export and no alert.

t25: Yes. Replies are out of scope.

## Turn 3 (session)

You've approved both happy paths and picked the move as the unhappy path. That passes phase 2's exit test. This is **phase 3, architecture**. I read the rule files the phase cites (packaging, boundaries, compute/coordinate, replay, UTC, flags, slices, signals, exports). First the drafts of the two unhappy paths, then the calls, then every question the design still needs answered. I'll draft no stories until all the questions are answered.

### Unhappy paths

```gherkin
Scenario: a bulk move is reminded at the new time only
  Given clinic C switched on for reminders, in time zone "Etc/GMT-2"
  And patient P with phone number "+447700900123"
  And a receptionist booked P at C with doctor D for 2031-03-11 14:00 clinic time
  And staff bulk-moved doctor D's appointments on 2031-03-11 to 2031-03-13, same times
  When time passes from 2031-03-09 12:00 to 2031-03-13 14:00 clinic time
  Then the SMS provider received a reminder to "+447700900123" at 2031-03-12 14:00 clinic time
  And it received a reminder to "+447700900123" at 2031-03-13 08:00 clinic time
  And it received no other message to "+447700900123"
```

**t26:** Do you approve this unhappy path for reminders going out?

```gherkin
Scenario: a manager cannot see another clinic's reminders
  Given clinic C switched on for reminders
  And clinic B
  And a manager of B
  When the manager of B opens the reminders report for C
  Then the response is 403 Forbidden
```

**t27:** Do you approve this unhappy path for the reminders report? It ranks top because showing a clinic's numbers to another clinic exposes data.

### Calls (correct any of them by number)

- t28 (call): The feature adds two capabilities beside the existing appointments: reminders, and sending an SMS through a provider, because domain-first-packaging#identify-domains.
- t29 (call): The reminders capability is a Django app named `reminders`, because "Owners want SMS reminders for patients".
- t30 (call): Neither `reminders` nor the SMS capability imports the other; the reminder run coordinates the two, because domain-first-packaging#no-sibling-domain-imports.
- t31 (call): The appointments app owns appointment rows, and reminders only read them, because boundary-communication#single-owner.
- t32 (call): Reminders read appointments only through functions the appointments app exports, never its tables directly, because boundary-communication#remove-back-doors.
- t33 (call): Reminders own the reminder records, and the report and the failures list read them only through what `reminders` exports, because boundary-communication#single-owner.
- t34 (call): Which reminders are due, the message text, the provider choice and the daily counts are pure functions of their data and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t35 (call): The reminder run is handed the clock, the providers and the appointment reader ready-made, and never builds them itself, because testing__unit#collaborators-received-set-up.
- t36 (call): Before each send, the run stores a "reminder attempted" event naming the appointment, kind, start time and text; then it calls the provider; then it stores the outcome, because design-for-replay#act-only-after-stored.
- t37 (call): A run skips any reminder that already has an attempted event for the same appointment, kind and start time, because design-for-replay#outside-effect-once-per-event.
- t38 (call): A unique database constraint on appointment, kind and start time refuses a second attempted event, because "A patient never gets the same reminder twice".
- t39 (call): The run locks the appointment row while it checks the start time and stores the attempted event, so a single or bulk move lands wholly before or after, because "including when many are moved at once".
- t40 (call): The first reminder is due 24 hours of elapsed time before the start, because "a reminder 24 hours before their appointment"; not same clock time the day before: DST shifts it.
- t41 (call): The 08:00 reminder and the report's days are computed in the clinic's own time zone, read from the clinic's time zone field, because utc-computation#utc-unless-one-zone-matters.
- t42 (call): Every other instant is converted to UTC where it enters, the clock included, because utc-computation#convert-to-utc-on-entry.
- t43 (call): The report counts each reminder on the clinic-local day it fell due, because t3.
- t44 (call): The report always shows the due count beside the sent and failed counts, never sent alone, because dont-fly-blind#vanity-metrics.
- t45 (call): Each run and each send logs one structured event with the clinic, appointment, kind, provider and outcome, because dont-fly-blind#no-failure-signals.
- t46 (call): Each clinic gets an on/off switch for reminders, off by default and turned on one clinic at a time, because flag-your-changes#activate-progressively.
- t47 (call): The report page and the failures list get no code flag: access is controlled by role and clinic, because flag-your-changes#decide-what-needs-flag.
- t48 (call): A slice 0 deploys the new background process and does nothing else, because thin-vertical-slice#needs-slice-zero.
- t49 (call): The feature is cut by part, with each part the prompt names as its own vertical slice, because thin-vertical-slice#one-slice-not-split.
  The parts are the 24-hour reminder, the 08:00 reminder, following a single move or cancel, following a bulk move, the provider per region, failures for staff, and the report for managers.
- t50 (call): Each slice ships as its own deploy and does nothing until a clinic is switched on, because many-more-much-smaller-steps#shared-rollback-fate.
- t51 (call): No story mixes restructuring existing code with new behaviour, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t52 (call): `reminders` exports only the run, the daily counts and the failures list; everything else stays private, because intentionally-public#default-unexported.
- t53 (call): Those exports are named `reminders.send_due`, `reminders.daily_counts` and `reminders.failures`, because domain-first-packaging#exports-extend-package-name.
- t54 (call): The feature's reasoning is kept once, in the design section of this file, because say-it-once#feature-reasoning-in-design-doc.
- t55 (call): The reminders report is at `/clinic/<id>/reminders/`, because the session's pick: matches the appointments page's path.
- t56 (call): A user from another clinic gets 403 for a clinic's report, because the session's pick: Django's default permission refusal.

### Questions

**Code facts**

**t57:** Does the app send any SMS through the two providers today, for example booking confirmations? If so, which module does it, and how does it choose a provider?

**t58:** What is the Django app that holds appointments called? What field holds a patient's phone number? Does a clinic have a name and a phone number field?

**t59:** How are appointment start times stored: a `DateTimeField` with `USE_TZ=True` (a UTC instant), or something else? If they're stored as UTC, there's a conflict. utc-computation#utc-unless-one-zone-matters says a time set by a local clock is kept as the local time plus the zone's name, but t4 says booking doesn't change. The options are:
- (a) Keep the UTC storage and convert using the clinic's zone. This goes against the rule: if a country changes its zone rules, the instant no longer matches the time that was booked.
- (b) Add the local time and zone to appointments, plus a data migration.

I'd pick (a), because t4 keeps booking unchanged. If you choose (a), I'll record it as your decision against the rule, with your reason.

**t60:** Where is "the clinic's admin page" from t23 (which URL), and who can open it: receptionists and managers of that clinic only?

**t61:** Do either of the providers accept an idempotency key or client reference that de-duplicates a repeated send? Or do they let you look up a message's status by its id?

**Names**

**t62:** What should the capability that sends one SMS through the provider for a number be called? The candidates:
- `sms`: emphasises the channel, which is how clinics talk about it. It may suggest it also handles incoming texts.
- `texting`: emphasises the act of sending. It reads informally, and could suggest two-way chat.
- `text_messages`: emphasises the messages themselves. It could suggest a stored inbox or history.
- `messaging`: broad. It suggests email and chat too, both of which t4 put out of scope.
- `outbound_sms`: precise about direction, but it's two words where one does the job.

I recommend `sms`. Per domain-first-packaging#name-for-domain, it's the business noun for what the capability is responsible for, and incoming SMS is out of scope anyway. Which one do you pick?

**Running in the background**

**t63:** What kind of background runner should this be?
- (a) A second, long-running worker process on the PaaS that runs every minute. Reminders go out within a minute of being due, but it costs an extra process.
- (b) The PaaS scheduler running a management command every N minutes. It costs nothing extra, but reminders can be up to N minutes late, and some PaaS schedulers only offer 10-minute steps.

I'd pick (a).

**Timing edges**

**t64:** An appointment is booked less than 24 hours ahead, so its 24-hour reminder time has already passed. Is that reminder skipped, or sent straight away? The same question applies to a same-day booking made after 08:00. I'd pick: skip both. The receptionist is talking to the patient anyway.

**t65:** A reminder came due while the runner was down, or just before the clinic was switched on. How late may it still go out? I'd pick: up to 2 hours after it was due, and never once the appointment has started. After that, it's counted as failed with the reason "not sent in time".

**t66:** An appointment starts at or before 08:00. Is its 08:00 reminder skipped? I'd pick yes.

**Failures**

**t67:** Assuming t61's answer is "no" (no de-duplication): when a send times out, the provider may have delivered the message anyway. The options are:
- (a) Don't retry. Staff see "timed out, may have been sent", and it counts as failed.
- (b) Retry, which risks sending it twice.

I'd pick (a), because of "never gets the same reminder twice".

**t68:** When the provider definitely didn't take the message (connection refused, or a provider error before it was accepted), should it be retried? I'd pick: retry on each run within the t65 window, then mark it failed with "provider unavailable".

**t69:** What does "sent" mean? Either (a) the provider accepted it, or (b) it was delivered to the phone, which needs delivery receipts coming in from the provider. I'd pick (a).

**t70:** A patient at a switched-on clinic has no phone number, or a number that can't be read. I'd pick: no send, and it's counted as failed with the reason "no valid phone number", so staff see it in the failures list.

**t71:** An appointment is moved or cancelled after a reminder has already gone out. The options are:
- (a) The new time's reminders follow the usual rules, and no extra message is sent.
- (b) An extra "your appointment has moved to … / has been cancelled" SMS is sent. That would be a new kind of message and its own slice.

I'd pick (a).

**Providers**

**t72:** How is the provider chosen for a patient?
- (a) By the country of the phone number, with national-format numbers read as being in the clinic's country.
- (b) By the clinic's country.

I'd pick (a), because you said "the patient's region".

**t73:** How do you change which provider handles a region?
- (a) A country-to-provider table in Django admin, with a default provider for countries not listed. Your team edits it, and no deploy is needed.
- (b) A setting changed with a deploy.

I'd pick (a). With (a), "Europe" is just the set of countries mapped to the Europe provider.

**t74:** Besides sending the reminders, does the feature change anything else at the providers, such as sender names, opt-out lists or templates? I'd pick nothing.

**Rollout**

**t75:** Who turns a clinic's switch on: your team in Django admin, or the clinic's owner? I'd pick your team.

**t76:** Once every clinic is on, is the switch removed (a temporary rollout flag), or kept as a per-clinic setting (a long-lived targeting flag)? I'd pick kept, so a clinic can stop SMS.

**Content and consent**

**t77:** What does the reminder say, and in which language? I'd pick one English text with the clinic's name, the day and the clinic-local time, and no doctor's name (so a move that only changes the doctor sends nothing new). For example: "Reminder: your appointment at {clinic} is on {Wed 11 Mar} at {14:00}. Call {clinic phone} to change it."

**t78:** Can a patient opt out of SMS reminders? I'd pick no, not in this feature: every patient with a number at a switched-on clinic gets them.

**Signals and order**

**t79:** What alerting does your team have (an error tracker, PaaS log alerts, nothing)? Should an alert fire when the runner hasn't completed a run for 10 minutes? I'd pick yes, through whatever you already use.

**t80:** Which part should be slice 1, the first one live? I'd pick the 24-hour reminder.

## Turn 3 (owner)

t26: Approved.
t27: Approved.
t28–t56: No corrections.
t57: Nothing in the app sends SMS today. We have accounts with both providers, but no code uses them yet.
t58: The app is `appointments`. The patient's number is `Patient.phone_number`. `Clinic` has `name`, `phone_number` and `time_zone` (one zone per clinic).
t59: Start times are a `DateTimeField` with `USE_TZ=True`, stored as UTC. Receptionists book in the clinic's local time. Choosing (a) or (b) is your call, tell me what you pick and why.
t60: It's at `/clinic/<id>/admin/`, and only that clinic's receptionists and managers can open it. The rejected-number list for staff goes there.
t61: Neither provider takes an idempotency key. Both let you look up a message's status by its id.
t62: Your call, tell me what you pick and why.
t63: Your call, tell me what you pick and why.
t64: Skip the 24-hour reminder for anything booked less than 24 hours ahead; those get only the 08:00 reminder, if 08:00 is still ahead. A same-day booking made after 08:00 gets nothing.
t65: Agreed: up to 2 hours late, never once the appointment has started, otherwise failed with "not sent in time".
t66: Yes, skip it.
t67: (a). A duplicate is worse than a missed reminder.
t68: Agreed.
t69: (a).
t70: Agreed.
t71: (a).
t72: (a).
t73: (a).
t74: Nothing.
t75: Our team.
t76: A clinic must be able to stop SMS later. Whether that's a kept flag or something else is your call, tell me what you pick and why.
t77: The text is fine as you wrote it, with no doctor's name. The language isn't decided yet; leave it to your rules or a later decision.
t78: No opt-out in this feature.
t79: We have an error tracker (Sentry) and PaaS log alerts. Yes, alert through those when no run has completed for 10 minutes.
t80: Slice order is your call, tell me what you pick and why. The first clinics to switch on are the two in Lisbon.

## Turn 4 (session)

All the questions are answered except the ones you handed back. Per the skill, each handed-back item is settled by the rule that decides it where one exists; otherwise it's my pick, marked "owner deferred". After those calls come the story drafts, then four short questions that came up while drafting.

### Calls

**The items you handed back:**

- t81 (call): Appointments keep their booked clinic-local date and time plus the clinic's zone name, alongside the UTC field, because utc-computation#utc-unless-one-zone-matters.
  The rule decides t59, so this isn't a pick of mine. Why the rule asks for it: a time booked on the clinic's clock has to stay at that clock time even if the zone's rules change. Receptionists still book and move exactly as today; only what gets stored grows. The UTC field keeps being written so existing pages don't change.
- t82 (call): The SMS capability is the Django app `sms`, because the session's pick, owner deferred: it's the clinics' own word.
- t83 (call): The runner is a second, long-running worker process that runs every minute, because the session's pick, owner deferred: 08:00 and the 2-hour window need minute steps.
- t84 (call): The clinic switch is a long-lived targeting flag that's kept after rollout, because flag-your-changes#name-and-classify-flag.
  The rule's test: does the flag still mean something once every clinic is on? Yes, because a clinic must be able to stop SMS (t76).
- t85 (call): The flag is the field `Clinic.sms_reminders`, where true means reminders are sent, because flag-your-changes#name-and-classify-flag.
- t86 (call): Every reminder is sent in English with the text from t77, because the session's pick, owner deferred: the only approved text.
  Heads-up: this means patients of the Lisbon clinics will get English texts until a language is decided.
- t87 (call): Slice 1 is the 24-hour reminder, sent only through the Europe provider, because the session's pick, owner deferred: Lisbon is first, and it's Europe.
- t88 (call): Choosing the provider by region is the last slice, because the session's pick, owner deferred: Lisbon needs only the Europe provider.
  Order: slice 0, the storage change, the 24-hour reminder, numbers entered without a country code, 08:00, moves and cancellations, failures for staff, retries, the report, then providers by region.

**Raised by your answers:**

- t89 (call): Each provider gets its own adapter behind one send interface, with no shared base class, because earned-abstraction#keep-duplication-under-three.
- t90 (call): `sms` owns the country-to-provider table and the reading of phone numbers, because boundary-communication#single-owner.
- t91 (call): `sms` exports only `sms.send` and the outcomes it returns, because intentionally-public#default-unexported.
- t92 (call): The outcomes are `sms.Sent`, `sms.Rejected`, `sms.TimedOut`, `sms.Unavailable` and `sms.InvalidNumber`, because domain-first-packaging#exports-extend-package-name.
- t93 (call): The providers' status lookup isn't used, because t69.
  A timeout returns no message id to look up anyway.
- t94 (call): An attempt that still has no outcome after 10 minutes is recorded as failed with "outcome unknown, may have been sent" and is never resent, because t67.
- t95 (call): The worker is the management command `run_reminders`, in a coordinating module that wires together `appointments`, `reminders` and `sms`, because domain-first-packaging#no-sibling-domain-imports.
- t96 (call): A PaaS log alert fires when no run has completed for 10 minutes, and send errors go to Sentry, because t79.
- t97 (call): The bulk move gets no story of its own; its scenarios go in the move-or-cancel story, because t17 says it edits each row "like a single move".
- t98 (call): Reading numbers entered without a country code, using the clinic's country, is its own slice straight after slice 1, because t72.
  The Lisbon numbers will mostly be in that form, so this has to land before Lisbon is switched on.

### Questions raised while drafting

**t99:** When an appointment is moved to a time less than 24 hours ahead, is its new 24-hour reminder skipped, as for a new booking (t64)? Or is it sent late within the 2-hour window? I'd pick skipped, treating the moment of the move like the moment of booking. Likewise, a move made after 08:00 to later the same day gets no 08:00 reminder.

**t100:** Who can open the reminders report: managers only, or receptionists too? I'd pick managers only.

**t101:** Which days does the report show? I'd pick the last 14 clinic-local days with today first. Today's row is partial: due can be higher than sent plus failed.

Until those three are answered, I'm leaving one row out of the move-or-cancel story and not drafting the report story. Nothing below depends on them.

---

### Story drafts

I couldn't run the workflow:feedback skill: there's no skill-loading tool in this session, so there's no counts line.

**Slice 0: Run reminder work in the background beside the web app**

For the people who run the app: a worker process runs every minute beside the web process and reports each run. It sends no reminders.

```gherkin
Scenario: the worker reports each run
  Given the app deployed with the worker process
  When a minute passes
  Then the log has a "reminder run completed" event

Scenario: a stopped worker raises an alert
  Given the worker process stopped at 10:00
  When it is 10:10 with no "reminder run completed" event since 10:00
  Then the PaaS log alert for the reminder run fires
```
- The PaaS process file declares the worker `run_reminders` beside the web process.

Black-box: none; both are observed on the deployed app.

Notes: `run_reminders` lives in the coordinating module (t95).

**Structural: Keep each appointment's booked clinic time and when it was set**

This changes how an appointment's start is stored: the clinic-local date and time plus the clinic's zone name, and the instant that start was last set, all next to the existing UTC field. "Text each patient 24 hours before their appointment" needs it.

- Every existing test passes unchanged.
- After the migration, every existing appointment holds its clinic-local start and its clinic's zone name, converted from its UTC start.
- Booking, moving one appointment and the bulk move each write the local start, the zone name and the instant the start was set, alongside the UTC start.

Constraints:
- Existing appointments take the migration's instant as "start set at". No clinic is switched on yet, so this changes no reminder.

Depends on: Slice 0.

**Text each patient 24 hours before their appointment** (Slice 1, the walking skeleton)

As a clinic owner, I need each patient texted 24 hours before their appointment, so that fewer slots are lost to no-shows.

Out of scope: the 08:00 reminder, numbers without a country code, listing failures for staff, and choosing a provider by region. Every reminder goes through the Europe provider until "Send each reminder through the provider for its number's country" lands.

```gherkin
Background:
  Given clinic C "Harbour Clinic" with phone number "+441632960000", in time zone "Etc/GMT-2"
  And patient P with phone number "+447700900123"

Scenario Outline: the 24-hour reminder goes out from its time until two hours after
  Given C is switched on for reminders
  And a receptionist booked P at C at <booked> for 2031-03-11 14:00, clinic time
  When the reminder run passes at <run>, clinic time
  Then the Europe provider received <count> messages to "+447700900123"

  Examples:
    | booked           | run              | count |
    | 2031-03-01 10:00 | 2031-03-10 13:59 | 0     |
    | 2031-03-01 10:00 | 2031-03-10 14:00 | 1     |
    | 2031-03-01 10:00 | 2031-03-10 16:00 | 1     |
    | 2031-03-01 10:00 | 2031-03-10 16:01 | 0     |
    | 2031-03-10 14:00 | 2031-03-10 14:00 | 1     |
    | 2031-03-10 14:01 | 2031-03-10 14:05 | 0     |

Scenario: the reminder names the clinic, the day and the time
  Given C is switched on for reminders
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the Europe provider received "Reminder: your appointment at Harbour Clinic is on Tue 11 Mar at 14:00. Call +441632960000 to change it." to "+447700900123"

Scenario: a later run does not send it again
  Given C is switched on for reminders
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  And the reminder run sent P's 24-hour reminder at 2031-03-10 14:00, clinic time
  When the reminder run passes at 2031-03-10 14:01, clinic time
  Then the Europe provider received 1 message to "+447700900123"

Scenario: a clinic that is switched off sends nothing
  Given C is switched off for reminders
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the Europe provider received no message to "+447700900123"
```
- Django admin shows an "SMS reminders" switch on each clinic, off for every existing clinic.

Black-box: the epic's reminders happy path, up to its first reminder.

Constraints:
- The "reminder attempted" event is committed before the provider is called, and the outcome is stored after the call (t36).
- A unique constraint on appointment, kind and start refuses a second attempted event (t38).
- The run reads the clock once per run and passes that instant to the due computation (time-in-tests#clock-in-coordination-only).

Notes:
- The Europe adapter starts the shared compliance suite with its own factory, and its contract tests run against its stub (t8 to t10).

Depends on: Slice 0; Keep each appointment's booked clinic time and when it was set.

**Reach a patient whose number was entered without a country code**

As a clinic owner, I need a number entered in national form read as being in the clinic's country, so that patients whose numbers were typed locally get their reminders too.

Out of scope: listing unreadable numbers for staff.

```gherkin
Scenario Outline: a number is read in its clinic's country
  Given clinic C in country PT and time zone "Europe/Lisbon", switched on for reminders
  And patient P with phone number <entered>
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the Europe provider received a message to <sent to>

  Examples:
    | entered            | sent to          |
    | "912345678"        | "+351912345678"  |
    | "+351 912 345 678" | "+351912345678"  |
    | "00351912345678"   | "+351912345678"  |
    | "+447700900123"    | "+447700900123"  |

Scenario: an unreadable number gets no text
  Given clinic C in country PT and time zone "Europe/Lisbon", switched on for reminders
  And patient P with phone number "12"
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the Europe provider received no send request
```
Black-box: none.

Depends on: Text each patient 24 hours before their appointment. Can run in parallel with the 08:00 story.

**Text each patient at 08:00 clinic time on the day of their appointment**

As a clinic owner, I need each patient texted at 08:00 clinic time on the day of their appointment, so that the patient is reminded on the morning of their appointment.

```gherkin
Background:
  Given clinic C in time zone "Etc/GMT-2", switched on for reminders
  And patient P with phone number "+447700900123"

Scenario Outline: the 08:00 reminder goes out on the day, before the appointment starts
  Given a receptionist booked P at C at <booked> for 2031-03-11 <start>, clinic time
  When the reminder run passes at 2031-03-11 <run>, clinic time
  Then the SMS provider received <count> messages to "+447700900123"

  Examples:
    | booked           | start | run   | count |
    | 2031-03-01 10:00 | 14:00 | 07:59 | 0     |
    | 2031-03-01 10:00 | 14:00 | 08:00 | 1     |
    | 2031-03-01 10:00 | 14:00 | 10:00 | 1     |
    | 2031-03-01 10:00 | 14:00 | 10:01 | 0     |
    | 2031-03-01 10:00 | 09:00 | 08:59 | 1     |
    | 2031-03-01 10:00 | 09:00 | 09:00 | 0     |
    | 2031-03-01 10:00 | 08:00 | 08:00 | 0     |
    | 2031-03-10 15:00 | 14:00 | 08:00 | 1     |
    | 2031-03-11 07:00 | 14:00 | 08:00 | 1     |
    | 2031-03-11 08:30 | 14:00 | 08:31 | 0     |

Scenario: 08:00 is the clinic's 08:00
  Given clinic W in time zone "Etc/GMT+5", switched on for reminders
  And patient Q with phone number "+12025550123"
  And a receptionist booked Q at W at 2031-03-01 10:00 for 2031-03-11 09:00, clinic time
  When the reminder run passes at 2031-03-11 13:00 UTC
  Then the SMS provider received 1 message to "+12025550123"
```
Black-box: the epic's reminders happy path, its second reminder.

Depends on: Text each patient 24 hours before their appointment.

**Keep reminders in step with a moved or cancelled appointment**

As a clinic owner, I need reminders to follow each appointment's current time and status, so that patients come at the time their appointment has now.

Out of scope: any extra "moved" or "cancelled" text (t71).

```gherkin
Background:
  Given clinic C "Harbour Clinic" with phone number "+441632960000", in time zone "Etc/GMT-2", switched on for reminders
  And patient P with phone number "+447700900123"
  And a receptionist booked P at C with doctor D at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time

Scenario: a moved appointment is reminded at its new time
  Given a receptionist moved P's appointment at 2031-03-02 10:00 to 2031-03-13 10:00, clinic time
  When time passes from 2031-03-09 12:00 to 2031-03-13 10:00, clinic time
  Then the SMS provider received "Reminder: your appointment at Harbour Clinic is on Thu 13 Mar at 10:00. Call +441632960000 to change it." to "+447700900123" at 2031-03-12 10:00, clinic time
  And it received a reminder to "+447700900123" at 2031-03-13 08:00, clinic time
  And it received no other message to "+447700900123"

Scenario: a cancelled appointment gets no reminder
  Given a receptionist cancelled P's appointment at 2031-03-02 10:00, clinic time
  When time passes from 2031-03-09 12:00 to 2031-03-11 14:00, clinic time
  Then the SMS provider received no message to "+447700900123"

Scenario: an appointment moved after its first reminder gets the new time's reminders
  Given the reminder run sent P's 24-hour reminder at 2031-03-10 14:00, clinic time
  And a receptionist moved P's appointment at 2031-03-10 15:00 to 2031-03-14 10:00, clinic time
  When time passes from 2031-03-10 15:00 to 2031-03-14 10:00, clinic time
  Then the SMS provider received a reminder holding "Fri 14 Mar at 10:00" to "+447700900123" at 2031-03-13 10:00, clinic time
  And it received a reminder to "+447700900123" at 2031-03-14 08:00, clinic time
  And it received no message to "+447700900123" on 2031-03-11

Scenario: a change of doctor alone sends nothing new
  Given the reminder run sent P's 24-hour reminder at 2031-03-10 14:00, clinic time
  And a receptionist moved P's appointment to doctor E at the same time
  When time passes from 2031-03-10 15:00 to 2031-03-11 14:00, clinic time
  Then the SMS provider received 2 messages to "+447700900123" in total

Scenario: a bulk move is reminded at the new time only
  Given staff bulk-moved doctor D's appointments on 2031-03-11 to 2031-03-13, same times
  When time passes from 2031-03-09 12:00 to 2031-03-13 14:00, clinic time
  Then the SMS provider received a reminder to "+447700900123" at 2031-03-12 14:00, clinic time
  And it received a reminder to "+447700900123" at 2031-03-13 08:00, clinic time
  And it received no other message to "+447700900123"
```
A row for a move to less than 24 hours ahead gets added once t99 is answered.

Black-box: the epic's reminders unhappy path, the bulk move.

Constraints:
- The run locks the appointment row while it checks the start and stores the attempted event, so a single or bulk move commits wholly before or after (t39).

Depends on: Text each patient at 08:00 clinic time on the day of their appointment.

**Show staff each reminder that did not go out, and why**

As a receptionist, I need each reminder that did not go out listed with its reason, so that I can phone the patient and fix their number.

```gherkin
Background:
  Given clinic C in time zone "Etc/GMT-2", switched on for reminders
  And patient P "Ana Costa" with phone number "+447700900123"
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time

Scenario Outline: a failed send is listed with its reason and not sent again
  Given the SMS provider <answer> for "+447700900123"
  When time passes from 2031-03-10 13:59 to 2031-03-10 16:01, clinic time
  Then C's admin page lists "Ana Costa", 24-hour reminder, 2031-03-11 14:00, with "<reason>"
  And the SMS provider received 1 send request for "+447700900123"

  Examples:
    | answer             | reason                        |
    | rejects the number | number rejected by provider   |
    | times out          | timed out, may have been sent |

Scenario: an unreadable number is listed
  Given a receptionist changed P's phone number to "12"
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then C's admin page lists "Ana Costa", 24-hour reminder, 2031-03-11 14:00, with "no valid phone number"

Scenario: a reminder the run missed is listed
  Given the worker was stopped from 2031-03-10 13:00 to 16:01, clinic time
  When the reminder run passes at 2031-03-10 16:01, clinic time
  Then C's admin page lists "Ana Costa", 24-hour reminder, 2031-03-11 14:00, with "not sent in time"

Scenario: a send whose outcome was lost is listed and not resent
  Given the run stopped after asking the SMS provider to send P's 24-hour reminder at 2031-03-10 14:00, before it heard back
  When the reminder run passes at 2031-03-10 14:11, clinic time
  Then C's admin page lists "Ana Costa", 24-hour reminder, 2031-03-11 14:00, with "outcome unknown, may have been sent"
  And the SMS provider received 1 send request for "+447700900123"

Scenario: a fixed number gets the next reminder
  Given the SMS provider rejected P's 24-hour reminder at 2031-03-10 14:00, clinic time
  And a receptionist changed P's phone number to "+447700900456"
  When time passes from 2031-03-10 14:30 to 2031-03-11 08:00, clinic time
  Then the SMS provider received a reminder to "+447700900456" at 2031-03-11 08:00, clinic time
  And it received no second 24-hour reminder for P
```
- A receptionist of another clinic gets 403 at C's `/clinic/<id>/admin/`.

Black-box: none.

Depends on: Keep reminders in step with a moved or cancelled appointment.

**Keep trying a provider that is briefly unavailable**

As a clinic owner, I need a reminder retried while its provider can't take it, so that a short outage doesn't cost a reminder.

```gherkin
Background:
  Given clinic C in time zone "Etc/GMT-2", switched on for reminders
  And patient P "Ana Costa" with phone number "+447700900123"
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time

Scenario Outline: a reminder the provider could not take is sent on a later run
  Given the SMS provider <fails> at 2031-03-10 14:00 and accepts from 14:01, clinic time
  When time passes from 2031-03-10 13:59 to 14:02, clinic time
  Then the SMS provider accepted 1 message to "+447700900123"
  And C's admin page lists no failed reminder for "Ana Costa"

  Examples:
    | fails                       |
    | refuses the connection      |
    | answers with a server error |

Scenario: a provider unavailable for the whole window is listed
  Given the SMS provider refuses the connection from 2031-03-10 14:00 to 16:01, clinic time
  When time passes from 2031-03-10 13:59 to 16:01, clinic time
  Then C's admin page lists "Ana Costa", 24-hour reminder, 2031-03-11 14:00, with "provider unavailable"
```
Black-box: none.

Depends on: Show staff each reminder that did not go out, and why.

**Send each reminder through the provider for its number's country**

As a clinic owner, I need each reminder sent through the provider set for its number's country, so that we can change providers per region without a deploy.

```gherkin
Scenario Outline: the provider follows the number's country
  Given the provider table maps PT and GB to the Europe provider and every other country to the rest-of-world provider
  And clinic C in country PT and time zone "Europe/Lisbon", switched on for reminders
  And patient P with phone number <entered>
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the <provider> received a message to <sent to>

  Examples:
    | entered         | sent to         | provider                |
    | "912345678"     | "+351912345678" | Europe provider         |
    | "+447700900123" | "+447700900123" | Europe provider         |
    | "+12025550123"  | "+12025550123"  | rest-of-world provider  |

Scenario: changing a country's provider takes effect without a deploy
  Given the provider table maps GB to the Europe provider
  And clinic C in country PT and time zone "Europe/Lisbon", switched on for reminders
  And patient P with phone number "+447700900123", booked at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  And an admin user changed GB to the rest-of-world provider on 2031-03-05
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the rest-of-world provider received a message to "+447700900123"
  And the Europe provider received no message to "+447700900123"
```
- Django admin lists the country-to-provider table and its default provider. Only admin users can edit it.

Black-box: none.

Notes:
- The rest-of-world adapter joins the compliance suite with its own factory and gets its own contract tests against its stub.

Depends on: the report story (serial: both are last in the order of t88).

**Dependencies:** Slice 0, then the storage change, then the 24-hour reminder. After that, "numbers without a country code" and "08:00" can run in parallel. Then moves and cancellations, failures for staff, retries, the report, and providers by region.

---

**t102:** Do you approve these drafts? Correct any story or scenario by its title.

**t103:** What file should I write the epic, design and stories to? I'd suggest `docs/sms-reminders.md` in the repo.

## Turn 4 (owner)

t99: Skipped. Treat the moment of the move like the moment of booking: a move to less than 24 hours ahead gets only the 08:00 reminder, if 08:00 is still ahead.

t100: Managers only.

t101: The last 14 clinic-local days with today first is fine, and today's row can be partial.

t102: Approved as drafted. Add the t99 row to the move-or-cancel story and draft the report story with the answers above.

t103: Put everything in one markdown file. `docs/sms-reminders.md` is fine.

## Turn 5 (session)

I've written the design and all nine stories to `docs/sms-reminders.md`. The epic comes first: the story sentence, out-of-scope lines, code facts, verification and architecture. The stories follow in slice order, then the dependency summary. Every design line says who decided it: a numbered thread with your answer, the strategy step cited, or "the session's pick, owner deferred" for the items you handed back.

Changes since you approved the drafts:
- **Move-or-cancel story:** I added the t99 cases as one table covering four situations: a move to exactly 24 hours ahead, a move to just under 24 hours ahead, a move made before 08:00 on the day, and one made after 08:00 on the day.
- **Report story:** drafted from t100 and t101 (managers only, last 14 days, today first, today partial). It holds the epic's two report scenarios, plus scenarios for:
  - which day a reminder counts on, in the clinic's zone;
  - today's partial row;
  - the 14 rows;
  - refusing another clinic's manager and the clinic's own receptionists.
- **Dependencies:** I changed one line you approved. "Send each reminder through the provider for its number's country" now depends on the retry story rather than the report story, because both change the same SMS send code and the report doesn't. That lets the report run in parallel with the retry story.

Two things you'll want to keep in mind:
- **Language:** every reminder is in English for now (t86), so patients at the Lisbon clinics will get English texts until a language is decided.
- **Before switching on Lisbon:** the summary recommends waiting until step 6 (failures for staff) has landed. That covers reading numbers typed without a country code, which most Lisbon numbers will need, and the failures list for staff.

The session's own feedback step (`workflow:feedback`) didn't run: this session can't load skills.

## Turn 5 (owner)

DONE

