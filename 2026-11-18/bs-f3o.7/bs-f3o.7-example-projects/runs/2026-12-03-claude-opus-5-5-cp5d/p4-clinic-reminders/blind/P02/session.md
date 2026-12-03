# Session P02

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the code first. The working directory has no `manage.py`, `README.md` or `CLAUDE.md`, and I have no tool here to list or search it, so I can't see the Django project. Phase 1 is the Goal. Each item below has a thread number; answer with "t2: ...".

**t1 (question): Where is the code?**
The booking models, the views receptionists use to book and move appointments, and how clinic time zones are stored all shape the stories. I can't find them in this directory.
- (a) You give me the repo path and I read it before asking anything it can answer.
- (b) You describe the relevant models and views here.

I'd pick (a).

**t2 (question): Who is the actor, and why do they want this?**
Your list says "Owners want SMS reminders for patients", but it doesn't give the reason. The outcome needs to be one reason. My draft:

> As a clinic owner, I need my patients reminded by SMS before their appointments, so that fewer booked slots go unused.

Other readings I see:
- (b) The outcome is "so that receptionists spend less time phoning patients".
- (c) The actor is the patient: "so that I don't forget my appointment".

I'd pick the draft. If two reasons are true, say which one this feature is for. The other becomes a second feature in the same file.

**t3 (question): Do you strike or keep each of these out-of-scope lines?**
- Patients replying to a reminder, for example to confirm or cancel.
- Reminders by any channel other than SMS, such as email or push.
- Clinics choosing their own reminder times beyond the two you named (24 h before, and 08:00 local on the day).
- Clinics editing the reminder wording.
- Stopping two receptionists from booking the same slot. Your list mentions this as today's situation, but none of your eight wants ask for a fix.

I'd keep all five. Add any line you want.

**t4 (question): The Goal exit test.**
In one sentence, what is true after this ships that is not true today?

## Turn 1 (owner)

t1: (b). There's no repo for this session, so work from what I tell you. Each clinic has one time zone, set on the clinic, and appointments are booked in the clinic's local time. Receptionists book and move appointments one at a time or in bulk when a doctor is ill. We have about 120 clinics in 9 countries and about 6,000 appointments a day.

t2: Your draft. The actor is the clinic owner, and the outcome is fewer booked slots going unused.

t3: Keep all five.

t4: Patients in clinics that have reminders turned on get exactly one SMS 24 hours before and one at 08:00 local on the day, matching their current appointment. Managers can see per clinic per day how many were due, sent and failed.

## Turn 2 (session)

**Goal, recorded from t2 and t4.**
> As a clinic owner, I need my patients reminded by SMS before their appointments, so that fewer booked slots go unused.

Out of scope (t3): patient replies; channels other than SMS; reminder times beyond the two you named; clinics editing the wording; stopping two receptionists booking the same slot.

The other things you asked for are checks on this feature, not separate features: staff seeing failures, managers' counts, and the clinic-by-clinic rollout. This work changes code, so the architecture phase will run after this one.

**Phase 2: how we'll know it works.** These calls are settled by your prompt or by a rule. Reply "t<n>: ..." to overturn any of them.

- t5 (call): The black-box tests are written in Python, because "It is written in Python with Django and Postgres".
- t6 (call): The black-box tests run Django, Postgres and the reminder process for real, and stub the two SMS providers at their HTTP APIs, because testing__black-box-integration#real-inside-stub-outside.
- t7 (call): Each provider gets consumer-side contract tests covering only the calls we make (a send, a rejected number, a timeout), because testing__contract#identify-what-you-use.
- t8 (call): Both provider adapters pass one shared compliance suite for the sending interface, because compliance-test-suites#two-implementations-one-contract.
- t9 (call): Which reminders are due, and when, is tested in unit tests with "now" passed in as data, because time-in-tests#how-tests-get-times.
- t10 (call): The black-box tests set and move a clock of their own, because time-in-tests#how-tests-get-times (reminders going out as time passes); not fixed far-off dates: nothing is due.
- t11 (call): That clock is passed to the reminder process where it is built, and nothing shipped reads a test setting for "now", because time-in-tests#controlled-clock-as-collaborator.
- t12 (call): Every time-of-day computation is tested with a clinic zone east of UTC and one west of it, at moments that fall on different dates, because utc-computation#test-east-and-west.
- t13 (call): The unit tests are written in Python, because "It is written in Python with Django and Postgres".
- t14 (call): The unit tests run under pytest with pytest-django, because the session's pick: the usual Django test harness.
- t15 (call): There are two boundaries, the reminder run and the managers' page, each with one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.
- t16 (call): Due times, provider choice, failure sorting and the daily counts are proven in unit tests, not through the pages, because testing#push-tests-down.

**Questions.** I'll show the happy-path scenario for your approval once t26 and t31 are answered, because it depends on them.

- **t17: Which failure is the reminder run's one black-box unhappy path?** Both of these give a wrong result:
  - (a) An appointment is moved, and the patient is reminded of the old time.
  - (b) An appointment is cancelled, and the patient is still reminded.

  I'd pick (a), because you named bulk moves specifically.
- **t18: What does "sent" mean to staff and managers?**
  - (a) The provider accepted the message.
  - (b) The phone received it, which means reading delivery reports from both providers.

  I'd pick (a).
- **t19: What does a receptionist do next with a reminder that failed?** My guess: they see it on that appointment in their day list and phone the patient.
- **t20: What does a manager do next with a clinic's counts for a day?** My guess: they open that day's list of failed reminders to see which patients were affected and why.
- **t21: What does a patient do next with a reminder?** My guess: they come to the appointment, or phone the clinic to cancel, so the SMS includes the clinic's phone number.
- **t22: An appointment is booked or moved to less than 24 hours ahead. What happens to the 24-hour reminder?**
  - (a) Skip it.
  - (b) Send it at once.

  I'd pick (a).
- **t23: An appointment starts before 08:00 local. What happens to the same-day reminder?**
  - (a) Skip it.
  - (b) Send it at 07:00.

  I'd pick (a).
- **t24: How late may a reminder go out if the process was down or the provider kept failing?**
  - (a) Up to 60 minutes after it was due. After that it is recorded as missed and counted as failed.
  - (b) Any time before the appointment starts.

  I'd pick (a).
- **t25: Across a daylight-saving change, what does "24 hours before" mean?**
  - (a) The same clock time on the day before.
  - (b) Exactly 24 hours earlier.

  I'd pick (a).
- **t26: A reminder was already sent, then the appointment is moved or cancelled. What does the patient get?**
  - (a) Nothing extra. A moved appointment gets new reminders under the usual rules.
  - (b) Also an SMS saying it was moved or cancelled.

  I'd pick (a).
- **t27 (fact): Does either provider accept an idempotency key, or let us look up a message by our own reference?** I'd guess neither does.
- **t28: A send timed out and we can't check whether it went out. What happens?** This assumes "neither" in t27.
  - (a) Don't resend. Record it as "unknown" and show staff "may not have been sent".
  - (b) Resend once, accepting a possible duplicate.

  I'd pick (a), because you said "never twice".
- **t29: How is a patient's region decided?**
  - (a) By the country code of their phone number.
  - (b) By the clinic's country.

  I'd pick (a).
- **t30: Who changes which provider serves a region, and how?** My pick: your own staff, in Django admin, with one setting per region. It takes effect from the next send, with no deploy.
- **t31: What does the SMS say, and in which language?** My pick: you supply one text per reminder type and language. The language follows the clinic's country. The text contains the clinic's name, the date, the local time and the clinic's phone number.
- **t32: What happens for a patient with no mobile number, and is there an SMS opt-out today?** My pick: no SMS, recorded as failed with the reason "no number". Opt-out only if it already exists.
- **t33: Which roles exist, and who may see which clinic's counts?** My pick: a manager sees only their own clinics, and an owner sees all clinics.
- **t34: Where do "unknown" and "missed" reminders count on the managers' page?** My pick: failed counts rejected, missed and no-number reminders. Unknown gets its own column next to due, sent and failed.
- **t35: Is the per-clinic switch permanent, or removed once every clinic is on?** My pick: a permanent per-clinic setting that your staff change in admin.
- **t36: When a clinic is turned on, do its existing future appointments get reminders?** My pick: yes, from the next reminder that falls due.
- **t37 (fact): How is an appointment's start stored today?**
  - (a) A Django `DateTimeField` with `USE_TZ` on, so a UTC instant.
  - (b) A local date and time.

  If it's (a), a migration story comes first: the rules need the local time and the clinic's zone.

## Turn 2 (owner)

t17: (a), the moved appointment reminding the old time.
t18: (a), the provider accepted it.
t19: They don't see it in the day list. Staff find rejected numbers in a list on the clinic's admin page, then phone the patient and fix the number.
t20: Yes, they open that day's failed list to see which patients were affected and why.
t21: Yes, they come or phone to cancel, so include the clinic's phone number.
t22: (a). A booking less than 24 hours ahead gets only the 08:00 reminder, if that is still ahead.
t23: (a), skip it.
t24: (a), up to 60 minutes late, then missed and counted as failed.
t25: (a), the same clock time on the day before.
t26: (a), nothing extra.
t27: Neither does.
t28: (a). A missed reminder now and then is acceptable, but a duplicate is worse.
t29: (a), by the phone number's country code.
t30: Agreed, our staff in Django admin, one setting per region, effective from the next send.
t31: Agreed on one text per type and language, containing the clinic's name, date, local time and phone number. The language for each clinic is not decided yet, so leave it to a later decision.
t32: Agreed. There is no opt-out today.
t33: Agreed, managers see their own clinics and owners see all.
t34: Agreed.
t35: Your call, tell me what you pick and why.
t36: Yes, from the next reminder that falls due. The first clinics to turn on are the two in Lisbon.
t37: (a), a `DateTimeField` with `USE_TZ` on. Each clinic has one time zone, set on the clinic.

## Turn 3 (session)

**Recorded from your answers.** You handed t35 back to me. No rule settles it, so it is my pick (t38).

- t38 (call): Reminders are turned on and off per clinic by a lasting setting your staff change in admin, kept even after every clinic is on, because the session's pick, owner deferred (t35): clinics that join later need it too.
- t39 (call): A send the provider definitely did not take (no connection made, or a "try later" answer) is retried on each pass until 60 minutes after it was due, because t24.
- t40 (call): A send whose outcome can't be known (a timeout, or a server error after the request went out) is recorded as unknown and never resent, because t28.
- t41 (call): A number the provider rejects is recorded as failed, with the provider's reason, because t19.
- t42 (call): A clinic's failed list for a day shows every reminder that was rejected, missed, had no number, or has an unknown outcome, each with its reason, because t19, t20 and t28.
- t43 (call): Staff reach that list from the clinic's admin page, and managers reach it from a day's counts, because t19 and t20.
- t44 (call): A "day" on the managers' page is the clinic's local date on which the reminder was due, because utc-computation#utc-unless-one-zone-matters.
- t45 (call): The managers' page's unhappy path is a manager opening another clinic's counts, because testing__black-box-integration#one-happy-one-unhappy (data exposed ranks first); not wrong counts: exposes nothing.
- t46 (call): Opening another clinic's page answers 403, because the session's pick: Django's usual permission answer.
- t47 (call): The reminder texts live in the code, one per type and language, because the session's pick: wording changes rarely.

**Questions**

**t48: Where does a clinic's language come from?** You said which language each clinic uses isn't decided yet. The first story still has to send some text, so it needs to know where the language comes from, without deciding what it is.
- (a) A language setting on each clinic that your staff fill in. A clinic can't have reminders turned on until it is set.
- (b) Hold every story that sends until you decide.

I'd pick (a).

**t49: Which countries make up the Europe region, and where is that list kept?**
- (a) A fixed list of calling codes in the code.
- (b) A list your staff keep in admin, next to the provider setting.

I'd pick (a). Please also name one non-European country you serve, for the examples.

**t50 (fact): What is "the clinic's admin page" from t19?** Is it a page in your app or the Django admin? Which roles can open it today?

**t51: Do you approve the reminder run's pair?**

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000" and reminders turned on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"

Scenario: a booked patient is reminded the day before
  Given a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received one SMS to "+351910000001" holding "Clinic One", "10:00" and "+351210000000"

Scenario: a moved appointment is not reminded at its old time
  Given a receptionist booked P at C for 2031-03-12 10:00
  And a receptionist moved that appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"
```

**t52: Do you approve the managers' page pair?**

```gherkin
Scenario: a manager sees a day's reminder counts for their clinic
  Given clinic C with reminders turned on
  And manager M of C
  And a reminder due at C on 2031-03-11 that E accepted
  And a reminder due at C on 2031-03-11 whose number E rejected
  When M opens C's reminder counts for 2031-03-11
  Then the page shows due 2, sent 1, failed 1, unknown 0

Scenario: a manager cannot see another clinic's counts
  Given clinic A
  And clinic B
  And manager M of A
  When M opens B's reminder counts for 2031-03-11
  Then M is answered 403
```

Once t51 and t52 are approved, phase 2 is done. Next comes the architecture phase: the parts of the system and their names, who owns which data, storing a reminder's outcome before acting on it, the clock, the flag, and how to slice.

## Turn 3 (owner)

t48: (a): a language setting on each clinic that our staff fill in, and reminders can't be turned on until it's set. Which language each clinic uses is still not decided.

t49: Which countries count as Europe isn't decided yet, and neither is which non-European countries to use in examples; leave both to your rules or a later decision. Where the list is kept is your call; tell me what you pick and why.

t50: It's a page in our own app, the clinic's settings page, not the Django admin. Today the clinic's receptionists and its manager can open it.

t51: Approved.

t52: Approved.

## Turn 4 (session)

Phase 2 is done: t51 and t52 approved the scenario pairs.

You handed t49's storage question back to me; the pick is t68. Two things stay your decisions, and the file will list them as open: which language each clinic uses, and which countries count as Europe. Both become settings your staff fill in, so no story depends on them being decided.

**Phase 3, architecture: calls.** Reply "t<n>: ..." to overturn any of them.

Capabilities and names
- t53 (call): Booking (the appointments, clinics and patients that exist today) is one capability, because domain-first-packaging#identify-domains.
- t54 (call): Reminders is a new capability: deciding which reminder is due, recording what happened to it, and counting outcomes, because domain-first-packaging#identify-domains.
- t55 (call): Sending an SMS through the provider for a number's region is a separate new capability, because domain-first-packaging#identify-domains.
- t56 (call): The reminders capability is named `reminders`, because the prompt uses "reminder" for one thing throughout.
- t57 (call): Each name `reminders` exports adds a word instead of repeating "reminder", as in `reminders.Outcome`, because domain-first-packaging#exports-extend-package-name.
- t58 (call): Each capability is its own Django app, because structure-is-intent#tree-shows-boundaries.
- t59 (call): `reminders` never imports booking or the SMS app; it defines the appointment source and the sender it needs, and the worker's wiring supplies them, because domain-first-packaging#no-sibling-domain-imports.
- t60 (call): The clinic settings page shows the failed list through a template fragment that `reminders` provides, because domain-first-packaging#no-sibling-domain-imports.
- t61 (call): Everything in `reminders` and the SMS app other than its exports stays private, because intentionally-public#default-unexported.

Logic kept apart from the parts that call out
- t62 (call): Every decision is a pure function given its data and "now"; only the pass fetches, records and sends, because compute-or-coordinate#logic-apart-from-collaborators.
- t63 (call): The pass receives its clock, appointment source, event store and sender already built, because testing__unit#collaborators-received-set-up.

Who owns which data
- t64 (call): Booking owns appointments, clinics and patients' mobile numbers, because boundary-communication#single-owner.
- t65 (call): The pass reads those only through functions booking exposes, never through its tables, because boundary-communication#remove-back-doors.
- t66 (call): `reminders` owns each clinic's reminder settings (on/off and language), because boundary-communication#single-owner.
- t67 (call): `reminders` owns reminder events and outcomes, and the managers' page reads them only through `reminders`, because boundary-communication#single-owner.
- t68 (call): The Europe list of calling codes and the provider for each region belong to the SMS app, and your staff keep both in Django admin, because the session's pick, owner deferred (t49): the countries aren't decided yet.
- t69 (call): A number whose calling code is not on the Europe list goes to the rest-of-world provider, because "one for Europe and one for the rest of the world".

Reuse
- t70 (call): The two provider adapters share the send interface but no base code, because earned-abstraction#keep-duplication-under-three.
- t71 (call): The implementer first searches the code for any existing outbound notification to reuse, because earned-abstraction#search-before-implementing.

If the process stops between sending and recording
- t72 (call): A reminder is identified by its appointment, its type and the start time it names, because "A patient never gets the same reminder twice".
- t73 (call): Reminder events go in one append-only Postgres table and are never edited, because design-for-replay#events-unedited-tombstone-removal.
- t74 (call): Each send stores "attempted" before the provider is called, because design-for-replay#act-only-after-stored.
- t75 (call): The provider's answer is stored as its own event, because design-for-replay#outside-effect-once-per-event.
- t76 (call): An attempt with no stored answer is recorded as unknown and not resent, because t28.
- t77 (call): A projector over the events keeps each reminder's current status, and that status is what pages read, because design-for-replay#state-only-from-projectors.
- t78 (call): Booking's tables stay as they are, and each pass reads the appointments' current state, because the session's pick: follows moves of any size.
- t79 (call): Recording an attempt locks the appointment's row and re-checks its start and status in that same transaction, because the session's pick: a move waits milliseconds at most.
- t80 (call): The providers only receive messages; nothing is read back from them, because t18.

Clock and zone
- t81 (call): The zone set on each clinic decides its local dates and its 08:00, because "Each clinic has one time zone, set on the clinic".
- t82 (call): An appointment's start is kept as a local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
- t83 (call): Changing from today's UTC `DateTimeField` (t37) is a structural story of its own, landing before slice 1, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t84 (call): Each pass reads the clock once and hands that instant to every decision, because time-in-tests#clock-in-coordination-only.
- t85 (call): The clock reading is converted to UTC as it is read, because utc-computation#convert-to-utc-on-entry.
- t86 (call): Tests that read the clock run with the machine's zone set east of UTC and again west of it, because utc-computation#run-tests-in-other-zones.

Failures
- t87 (call): A send returns one of four outcomes the pass compares (listed in the design), because failure-identity#give-failure-identity.
- t88 (call): Each provider adapter turns its own HTTP errors and timeouts into those outcomes, because failure-identity#translate-at-entry.
- t89 (call): One reminder's failure never stops the pass for the others, because failure-identity#split-by-what-caller-acts-on.

Rollback, flag, signals, reasoning
- t90 (call): The worker, the storage change and each slice ship and roll back as separate deploys, because many-more-much-smaller-steps#shared-rollback-fate.
- t91 (call): The per-clinic setting is a targeting flag that is never removed, because flag-your-changes#name-and-classify-flag.
- t92 (call): The flag is named `sends_reminders`, because flag-your-changes#name-and-classify-flag.
- t93 (call): It defaults to off for every clinic, because flag-your-changes#wire-behind-flag-off.
- t94 (call): It is turned on for the two Lisbon clinics first, then for more clinics, because t36.
- t95 (call): The managers' day counts compare due against sent, failed and unknown, not a running total, because dont-fly-blind#vanity-metrics.
- t96 (call): The feature's reasoning is kept once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.

Slicing
- t97 (call): There is a slice 0, a worker process that runs a pass every minute and only logs it, because thin-vertical-slice#needs-slice-zero.
- t98 (call): The feature is cut into the parts you named, with the 24-hour reminder first, because thin-vertical-slice#one-slice-not-split.
- t99 (call): The 24-hour reminder is cut again by what the user does: staff turn a clinic on, then patients receive the reminder, because thin-vertical-slice#one-slice-not-split.

Size reason for t99: the 24-hour reminder uncut is about 580 changed lines, against about 500.

The resulting slices:
- Slice 0: the worker runs a pass every minute.
- Structural: the appointment start is stored as local time plus the clinic's zone.
- Slice 1: staff turn a clinic's reminders on.
- Slice 2: the 24-hour reminder.
- Slice 3: reminders follow moves and cancellations.
- Slice 4: a send that may have gone out is never repeated.
- Slice 5: staff see failed reminders on the clinic settings page.
- Slice 6: the 08:00 reminder.
- Slice 7: the rest-of-world provider and the per-region setting.
- Slice 8: managers' day counts.

Slices 1 to 8 are all vertical.

**Questions**

**t100: What should the SMS-sending capability be called?** It owns the region list, the provider for each region, and the provider adapters.
- `sms`: stresses the channel. It could be read as including reminder logic.
- `texting`: plain English. It is vaguer about the provider routing it owns.
- `sms_routing`: stresses that it picks the provider. It undersells the sending.
- `messaging`: broad. It suggests email or chat too.
- `outbound_sms`: precise. It names a direction that never varies.

I recommend `sms`, by domain-first-packaging#name-for-domain: it is the business noun for what the capability does, and the providers stay behind it.

**t101: When are the two Lisbon clinics turned on?**
- (a) Once slices 0 to 7 have landed. That way no later slice changes what a clinic that is already on gets.
- (b) After slice 2, so later slices reach Lisbon as they land.

I'd pick (a).

**t102 (fact): What do you use for alerts today, if anything?** Examples: PaaS log alerts, Sentry, uptime checks. I'd add an alert when the worker hasn't finished a pass for 5 minutes, sent through whatever you already use.

## Turn 4 (owner)

t100: Your call; tell me what you pick and why.
t101: (a). A duplicate reminder is worse than a missed one, so Lisbon goes on only once moves, cancellations and the no-repeat slice have landed.
t102: We use Sentry for errors and the PaaS's log alerts. Send the 5-minute worker alert through Sentry.

## Turn 5 (session)

All phase 3 items are now settled. Three new calls follow from your answers, and t108–t110 cover what came up while drafting.

- t103 (call): The SMS capability is named `sms`, because the session's pick, owner deferred (t100): it names the channel and keeps the providers behind it.
- t104 (call): Slice 0 includes the Sentry alert for 5 minutes without a finished pass, because t102.
- t105 (call): Slice 8 (managers' counts) lands after the Lisbon clinics are on, because t101.
- t106 (call): The clinic settings page shows the failed list for today at the clinic, with a date the reader can change, because t20.
- t107 (call): Each reminder's status is one of seven (due, sent, rejected, unknown, missed, no number, skipped), because t18, t22, t23, t24, t28, t32 and t41.
- t108 (call): When an appointment was booked or last moved comes from booking's public functions, because t22.
- t109 (call): Until slice 7 lands, every number goes through the Europe provider, because t101.
- t110 (call): The settings page's failed list gets its own black-box pair in slice 5, because testing#budget-each-layer.

The slices can run in this order. Slice 0, the structural story and slice 1 can run in parallel. Slice 2 needs all three. Slices 3 and 4 follow in a line, because they share the send path. After slice 4, slice 5 and slice 6 can run in parallel. Slice 7 follows slice 6. Slice 8 follows slice 5.

**Drafted stories.** I couldn't load workflow:feedback, because this session has no tool to load skills, so there is no feedback counts line. The epic (verification and architecture, each item citing its source) goes in the file as shown in earlier messages.

---

**Slice 0: Keep a reminder worker running every minute**
For the people who run the app: a worker process that the reminder stories run in.
Acceptance:
- The PaaS runs a second process type, the reminder worker, next to the web process.
- Each minute the worker finishes one pass, logs its start instant in UTC, and does nothing else.
- Sentry gets a check-in after each pass and alerts when 5 minutes go by without one.

Black-box: none.
Constraints: The worker reads the clock once per pass, from a clock passed to it where it is built.

**Structural: Keep each appointment's start in the clinic's local time**
This changes how an appointment's start is stored: from a UTC instant to a local date and time plus the clinic's zone name. Slices 2 and 6 need it.
Acceptance:
- For every existing appointment, the local start read in its clinic's zone equals what it showed before the migration.
- Every existing test passes unchanged.

Constraints: The migration converts each stored instant using the clinic's zone rules at that instant, and it can be reversed.

**Slice 1, the walking skeleton: Turn reminders on for one clinic at a time**
As a member of our staff, I need to turn reminders on per clinic, so that each clinic starts only when we choose.
```gherkin
Background:
  Given clinic C "Clinic One" with reminders off

Scenario: a clinic with a language is turned on
  Given C's language is set to L
  When a staff member turns reminders on for C in Django admin
  Then C's reminders are on

Scenario: a clinic without a language is refused
  Given C has no language set
  When a staff member turns reminders on for C in Django admin
  Then admin shows "Set the clinic's language before turning reminders on" against the reminders setting
  And C's reminders are off
```
- A clinic created after this lands has reminders off and no language.
- The language is chosen from the languages the reminder texts are written in.

Black-box: both scenarios.
Constraints: The setting is kept in `reminders`, keyed by clinic, never on booking's clinic table.

**Slice 2: Remind a patient the day before their appointment**
As a clinic owner, I need each patient texted at the same clock time the day before their appointment, so that fewer booked slots go unused.
Out of scope: the same-day reminder (slice 6); choosing a provider by region (slice 7).
```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"

Scenario: a booked patient is reminded the day before
  Given a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received one SMS to "+351910000001" holding "Clinic One", "10:00" and "+351210000000"

Scenario: the reminder is not sent again on the next pass
  Given a receptionist booked P at C for 2031-03-12 10:00
  And P's reminder was sent at 2031-03-11 10:00
  When the time at C reaches 2031-03-11 10:01
  Then E has received 1 SMS to "+351910000001" in all

Scenario: a clinic turned off sends nothing
  Given a receptionist booked P at C for 2031-03-12 10:00
  And staff turned reminders off for C
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"

Scenario: appointments booked before the clinic was turned on are reminded
  Given staff turned reminders off for C
  And a receptionist booked P at C for 2031-03-12 10:00
  And staff turned reminders on for C
  When the time at C reaches 2031-03-11 10:00
  Then E has received one SMS to "+351910000001"

Scenario Outline: the reminder goes at the same clock time the day before
  Given a receptionist booked P at C for <appointment>
  When the time at C reaches <time>
  Then E has received <count> SMS to "+351910000001"

  Examples:
    | appointment      | time             | count |
    | 2031-03-12 10:00 | 2031-03-11 09:59 | 0     |
    | 2031-03-12 10:00 | 2031-03-11 10:00 | 1     |
    | 2031-03-30 10:00 | 2031-03-29 10:00 | 1     |
    | 2031-10-26 10:00 | 2031-10-25 10:00 | 1     |

Scenario Outline: a booking less than 24 hours ahead gets no day-before reminder
  Given it is <booked at> at C
  And a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:30
  Then E has received <count> SMS to "+351910000001"

  Examples:
    | booked at        | count |
    | 2031-03-11 09:59 | 1     |
    | 2031-03-11 10:00 | 1     |
    | 2031-03-11 10:01 | 0     |
```
Black-box: the booked patient reminded the day before.
Constraints: Each send stores "attempted" before E is called, and stores E's answer after the call.
Depends on: Slice 0, Structural, Slice 1.

**Slice 3: Remind patients of the time their appointment has now**
As a clinic owner, I need reminders to name the appointment's current time, so that a moved patient comes when the doctor is there.
```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"
  And a receptionist booked P at C for 2031-03-12 10:00

Scenario: a moved appointment is not reminded at its old time
  Given a receptionist moved P's appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"

Scenario: a moved appointment is reminded at its new time
  Given a receptionist moved P's appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-12 15:00
  Then E has received one SMS to "+351910000001" holding "15:00"

Scenario: a cancelled appointment is not reminded
  Given a receptionist cancelled P's appointment
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"

Scenario: appointments moved together are each reminded at their new time
  Given patient Q with mobile number "+351910000002"
  And a receptionist booked Q at C for 2031-03-12 11:00
  And a receptionist moved P's and Q's appointments in one bulk move to 2031-03-14 10:00 and 2031-03-14 11:00
  When the time at C reaches 2031-03-13 11:00
  Then E has received one SMS to "+351910000001" holding "10:00"
  And E has received one SMS to "+351910000002" holding "11:00"

Scenario: a move after the reminder went out gets only the new reminder
  Given P's reminder was sent at 2031-03-11 10:00
  And a receptionist moved P's appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-12 15:00
  Then E has received 2 SMS to "+351910000001" in all
  And the last holds "15:00"

Scenario: an appointment moved back to a time already reminded is not reminded again
  Given P's reminder was sent at 2031-03-11 10:00
  And a receptionist moved P's appointment to 2031-03-13 10:00
  And a receptionist moved P's appointment back to 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:05
  Then E has received 1 SMS to "+351910000001" in all
```
Black-box: the moved appointment not reminded at its old time.
Constraints: Recording an attempt locks the appointment's row and re-checks its start and status in the same transaction.
Depends on: Slice 2.

**Slice 4: Never send a reminder that may already have gone out**
As a clinic owner, I need a reminder tried again only when the provider surely did not take it, so that patients can trust what they were sent.
```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"
  And a receptionist booked P at C for 2031-03-12 10:00

Scenario Outline: E's answer decides whether the reminder is tried again
  Given E <answers> on P's first try at 2031-03-11 10:00
  When the time at C reaches 2031-03-11 10:01
  Then P's reminder has been tried <tries> times
  And P's reminder is <status>

  Examples:
    | answers                   | tries | status   |
    | accepts                   | 1     | sent     |
    | rejects the number        | 1     | rejected |
    | times out                 | 1     | unknown  |
    | fails with a server error | 1     | unknown  |
    | refuses the connection    | 2     | sent     |
    | says to try later         | 2     | sent     |

Scenario Outline: tries stop 60 minutes after the due time
  Given E says to try later on every send
  When the time at C reaches <time>
  Then P's reminder's last try was at <last>
  And P's reminder is <status>

  Examples:
    | time             | last             | status |
    | 2031-03-11 11:00 | 2031-03-11 11:00 | due    |
    | 2031-03-11 11:01 | 2031-03-11 11:00 | missed |

Scenario Outline: a late pass sends only within 60 minutes of the due time
  Given the worker made no pass after 2031-03-11 09:58
  When the worker's next pass runs at <time> at C
  Then P's reminder is <status>

  Examples:
    | time             | status |
    | 2031-03-11 11:00 | sent   |
    | 2031-03-11 11:01 | missed |

Scenario: a send cut off before E's answer was stored is not repeated
  Given the worker stopped after asking E to send P's reminder and before storing E's answer
  When the worker's next pass runs at 2031-03-11 10:01 at C
  Then E has been asked to send to "+351910000001" once
  And P's reminder is unknown

Scenario: a patient with no mobile number is not texted
  Given patient R with no mobile number
  And a receptionist booked R at C for 2031-03-12 11:00
  When the time at C reaches 2031-03-11 11:00
  Then R's reminder is no number
```
Black-box: none.
Constraints: Each provider adapter turns its own HTTP errors and timeouts into the four send outcomes, and no provider error type reaches `reminders`.
Depends on: Slice 3.

**Slice 5: Show clinic staff which reminders did not go out**
As a receptionist, I need the clinic's failed reminders listed with their reason, so that I can phone the patient and fix the number.
```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with reminders on
  And receptionist S of C
  And patient P "Patient One" with mobile number "+351910000001"

Scenario Outline: a reminder that did not go out is listed with its reason
  Given P's reminder due at C on 2031-03-11 10:00 is <status>
  When S opens C's settings page for 2031-03-11
  Then the failed list shows "Patient One", "+351910000001" and "<reason>"

  Examples:
    | status    | reason                               |
    | rejected  | Number rejected by the provider      |
    | unknown   | May not have been sent               |
    | missed    | Not sent within 60 minutes of its time |
    | no number | No mobile number                     |

Scenario: a sent reminder is not listed
  Given P's reminder due at C on 2031-03-11 10:00 is sent
  When S opens C's settings page for 2031-03-11
  Then the failed list for 2031-03-11 is empty

Scenario: a receptionist of another clinic cannot see C's list
  Given receptionist T of clinic D
  When T opens C's settings page for 2031-03-11
  Then T is answered 403
```
- For a rejected reminder, the provider's own reason is shown under the row.

Black-box: the rejected row listed; the other clinic's receptionist answered 403.
Depends on: Slice 4.

**Slice 6: Remind a patient at 08:00 on the day of their appointment**
As a clinic owner, I need each patient texted at 08:00 clinic time on the day, so that fewer booked slots go unused.
```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"

Scenario: the same-day reminder names the clinic, time and phone
  Given a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-12 08:00
  Then E has received an SMS to "+351910000001" at 2031-03-12 08:00 holding "Clinic One", "10:00" and "+351210000000"

Scenario Outline: the same-day reminder goes at 08:00 unless the appointment starts earlier
  Given a receptionist booked P at C for <appointment>
  When the time at C reaches <time>
  Then P's same-day reminder is <status>

  Examples:
    | appointment      | time             | status  |
    | 2031-03-12 10:00 | 2031-03-12 07:59 | due     |
    | 2031-03-12 10:00 | 2031-03-12 08:00 | sent    |
    | 2031-03-12 08:00 | 2031-03-12 08:00 | sent    |
    | 2031-03-12 07:59 | 2031-03-12 08:00 | skipped |

Scenario: a booking made less than 24 hours ahead gets only the same-day reminder
  Given it is 2031-03-11 12:00 at C
  And a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-12 08:00
  Then E has received 1 SMS to "+351910000001" in all

Scenario: a booking made on the day after 08:00 gets no reminder
  Given it is 2031-03-12 08:30 at C
  And a receptionist booked P at C for 2031-03-12 15:00
  When the time at C reaches 2031-03-12 08:31
  Then P's same-day reminder is skipped

Scenario: a number fixed after a rejection is used for the same-day reminder
  Given a receptionist booked P at C for 2031-03-12 10:00
  And E rejected "+351910000001" for P's day-before reminder
  And a receptionist changed P's mobile number to "+351910000003"
  When the time at C reaches 2031-03-12 08:00
  Then E has received one SMS to "+351910000003"
```
- The language list offers only languages that have both reminder texts.

Black-box: none.
Depends on: Slice 4.

**Slice 7: Send each reminder through the provider set for its region**
As a member of our staff, I need to set which provider serves each region, so that we can switch providers without a deploy.
```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with language L and reminders on
  And the Europe list holds "+351"
  And the Europe region is sent through provider E
  And the rest-of-world region is sent through provider W

Scenario Outline: a number goes to its region's provider
  Given patient P with mobile number <number>
  And a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:00
  Then <provider> has received one SMS to <number>

  Examples:
    | number          | provider |
    | "+351910000001" | E        |
    | N2              | W        |

Scenario: a provider switch applies from the next send
  Given patient P with mobile number "+351910000001"
  And a receptionist booked P at C for 2031-03-12 10:00
  And staff set the Europe region to be sent through W
  When the time at C reaches 2031-03-11 10:00
  Then W has received one SMS to "+351910000001"
  And E has received no SMS to "+351910000001"
```
- Only users with the Django admin permission for region settings can change the Europe list or a region's provider.

Black-box: none.
Notes: N2 is any number whose calling code is not on the Europe list; the implementer picks it. W's adapter joins the shared compliance suite and gets its own contract tests.
Depends on: Slice 6.

**Slice 8: Show managers each day's reminder counts for their clinics**
As a clinic manager, I need each clinic's due, sent, failed and unknown counts per day, so that I can tell whether reminders are working.
```gherkin
Background:
  Given clinic C in zone "Europe/Lisbon" with reminders on
  And manager M of C

Scenario: a manager sees a day's reminder counts for their clinic
  Given a reminder due at C on 2031-03-11 that E accepted
  And a reminder due at C on 2031-03-11 whose number E rejected
  When M opens C's reminder counts for 2031-03-11
  Then the page shows due 2, sent 1, failed 1, unknown 0

Scenario: a manager cannot see another clinic's counts
  Given clinic B
  When M opens B's reminder counts for 2031-03-11
  Then M is answered 403

Scenario Outline: each status counts in one column
  Given one reminder due at C on 2031-03-11 that is <status>
  When M opens C's reminder counts for 2031-03-11
  Then the page shows due <due>, sent <sent>, failed <failed>, unknown <unknown>

  Examples:
    | status    | due | sent | failed | unknown |
    | sent      | 1   | 1    | 0      | 0       |
    | rejected  | 1   | 0    | 1      | 0       |
    | missed    | 1   | 0    | 1      | 0       |
    | no number | 1   | 0    | 1      | 0       |
    | unknown   | 1   | 0    | 0      | 1       |
    | due       | 1   | 0    | 0      | 0       |

Scenario: a reminder counts on the clinic's local date
  Given one reminder due at C at 2031-06-11 00:30 local time that is sent
  When M opens C's reminder counts for 2031-06-11
  Then the page shows due 1, sent 1, failed 0, unknown 0

Scenario: an owner sees any clinic's counts
  Given owner O
  When O opens C's reminder counts for 2031-03-11
  Then O is shown C's counts
```
- Each day's failed count links to that day's failed list for the clinic.

Black-box: the manager sees the counts; the other clinic's counts answer 403.
Depends on: Slice 5.

---

Open decisions for you (they will be listed in the file): which language each clinic uses, which calling codes are on the Europe list, and the wording of each reminder text in each language. Fill in the Europe list and the clinic's language before the Lisbon clinics are turned on, or Lisbon's numbers would go to the rest-of-world provider.

**t111: Do you approve these stories, or what should change?** Answer by slice.

**t112: What should the markdown file be called, and where does it go?** I'd pick `sms-reminders.md` in the working directory.

## Turn 5 (owner)

t111: Slice 0: approved. Structural: approved. Slice 1: approved. Slice 2: approved. Slice 3: approved. Slice 4: approved. Slice 5: approved. Slice 6: approved. Slice 7: approved. Slice 8: approved.

t112: The name and place are your call; tell me what you pick and why. Please put the design and all the stories in one markdown file.

## Turn 6 (session)

I've written the epic, the design and all ten stories to `sms-reminders.md`.

- t113 (call): The file is named `sms-reminders.md` and sits in the working directory, because the session's pick, owner deferred (t112): it names the feature and sits next to where we've been working.

The file has four parts:

- **Epic:** the story sentence, the out-of-scope lines, the open decisions, the facts you gave, and a table of domain rules.
- **Verification:** the entry points, what is stubbed, the time approach, the test harness and the approved black-box pairs.
- **Architecture:** each decision says who made it, either your answer on a thread, a cited strategy step, or my pick where you handed it back.
- **The ten stories:** as you approved them in t111, in landing order, with the dependencies and the rollout order at the end.

There is no code in this session, so nothing was run. The stories describe the code; none of it exists yet.

Before the two Lisbon clinics are turned on, three things are still yours to decide. The file lists them under "Open decisions for the user":
- **Language:** which language each clinic uses.
- **Europe list:** which calling codes count as Europe. Fill this in first, or Lisbon numbers will go to the rest-of-world provider.
- **Texts:** the wording of each reminder text in each language.

## Turn 6 (owner)

DONE

