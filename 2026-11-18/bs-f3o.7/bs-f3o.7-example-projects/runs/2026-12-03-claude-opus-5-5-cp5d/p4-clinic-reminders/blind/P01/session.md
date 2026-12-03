# Session P01

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find any code in the working directory (there's no `manage.py` there), so I have nothing to check facts against yet. We start with phase 1, the Goal. Please answer each thread as "t<n>: …".

**t1.** Where is the codebase? I need it to look up the booking entry points, the `Appointment`/`Clinic`/`Patient` models, how a clinic's time zone and a patient's region are stored, and how the bulk move works. Your options:
- give me a path; or
- tell me there's no code to read, and I'll write the stories from your description. Every fact the code would have settled then becomes a question to you.

My pick is a path, if one exists.

**t2.** Who is the main actor, and why do they want reminders? The options I see:
- (a) a **clinic owner**, so that fewer patients miss their appointments;
- (b) a **patient**, so that they turn up on the right day at the right time;
- (c) something else.

I'd pick (a), which gives this sentence:
> As a clinic owner, I need each patient reminded of their appointment by SMS, so that fewer patients miss their appointments.

Is that the actor and the reason? If the real reason is different, for example less receptionist time spent phoning patients, tell me, because the reason decides what counts as part of the feature.

**t3.** Exit test: in one sentence, what is true once this ships that isn't true today?

**t4.** Proposed out-of-scope lines. Please keep or strike each one:
- Patients replying to an SMS to confirm or cancel (no two-way messaging).
- Channels other than SMS (email, push, voice).
- Clinics writing or editing the wording of reminders.
- Reminders for anything other than a booked appointment, such as recalls, test results or marketing.

**t5.** Can a patient opt out of SMS reminders (or must they opt in), and is that part of this feature? The options I see:
- (a) out of scope: every patient with a phone number gets reminders;
- (b) in scope: a per-patient opt-out that receptionists can set;
- (c) in scope: opt-in only, recorded as consent.

I'd pick (b). Consent rules for SMS vary by country, though, and you know your legal position better than I do.

Some questions are held back until the Goal is settled: whether staff-facing failures (your item 6) and the manager view (your item 7) are checks on this capability or separate features, and anything about verification, architecture or slicing. I'll ask those once t2 and t3 are answered.

## Turn 1 (owner)

t1: There's no code to read; write the stories from my description and ask me what the code would have settled.
t2: (a) is right: a clinic owner, so that fewer patients miss their appointments.
t3: Once this ships, patients at the clinics it's switched on for get an SMS 24 hours before and at 08:00 clinic-local on the day, never twice, and staff and managers can see what was sent and what failed.
t4: Keep all four.
t5: (a) for now: every patient with a phone number gets reminders; opt-out/consent rules are not decided per country yet, so leave that to a later decision.

## Turn 2 (session)

The Goal is settled. As you put it in t3: once this ships, patients at the clinics it's switched on for get an SMS 24 hours before their appointment and another at 08:00 clinic-local on the day, never the same one twice, and staff and managers can see what was sent and what failed. This work builds code, so the architecture phase will run after this one.

**Phase 2, Verification: how we'll know it works.** These are calls, settled by your words or a rule. Reply "t<n>: …" if you want to change one.

- t6 (call): Staff and managers seeing what was sent and what failed is part of this feature, not a second feature, because t3.
- t7 (call): The black-box tests drive the booking pages over HTTP, because "Receptionists book patients into slots".
- t8 (call): The reminder sender and Postgres run for real in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): Both SMS providers are stubbed at their HTTP APIs in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t10 (call): The tests judge the result by the messages each provider stub received and by the staff reminder page, because testing__black-box-integration#enter-through-public-interface.
- t11 (call): Each provider gets consumer-side contract tests covering only the send call and the responses the code reads, because testing__contract#identify-what-you-use.
- t12 (call): Every provider adapter passes one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
- t13 (call): The black-box tests are written in Python, because "written in Python with Django".
- t14 (call): Unit tests pass "now" in as data to every decision about when a reminder is due, because time-in-tests#how-tests-get-times.
- t15 (call): The black-box tests use a clock they control and move forward, because time-in-tests#how-tests-get-times; not fixed old data, because bookings must be in the future.
- t16 (call): That clock is passed in where the app and sender are built, and the shipped program has no setting that overrides "now", because time-in-tests#controlled-clock-as-collaborator.
- t17 (call): Every decision rule in this feature is proven in unit tests rather than through the pages, because testing#push-tests-down.
- t18 (call): Unit tests run under pytest with pytest-django, because the session's pick: the common Django test harness.

**Questions.** Please answer each one.

**t19.** Which failure should be the one black-box unhappy path? The two worst failures I see are both a wrong result, so the ranking is close:
- (A) **A moved appointment is reminded at its old time.** A receptionist moves the appointment. No reminder goes out 24 hours before the old time, and the reminder 24 hours before the new time shows the new time. If this fails, the patient comes at the wrong time and misses the real appointment.
- (B) **A rejected number shows as sent.** The provider rejects the patient's number. The staff page shows that reminder as failed, with the reason "number rejected". If this fails, staff believe the patient was reminded when they weren't.

I'd pick (A), because it causes a missed appointment for certain, while (B) only removes the nudge.

**t20.** What decides a patient's "region", and so which provider sends their reminder?
- (a) the country code of the patient's phone number;
- (b) the clinic's country;
- (c) a region field on the patient.

I'd pick (a): it's what the provider actually delivers to, and a patient at a clinic in one region may have a phone number from another.

**t21.** What does the patient do with the reminder SMS next, and what does it need to say for that?
- (a) just turn up: the message names the clinic, the date and the local time;
- (b) turn up, or call to change it: (a) plus the clinic's phone number.

I'd pick (b).

**t22.** What language is the SMS written in?
- (a) one language for every clinic;
- (b) a language set per clinic;
- (c) a language set per patient.

I'd pick (b).

**t23.** What does a receptionist do next with a reminder the staff page shows as failed?
- (a) phone the patient; the app only shows the failure;
- (b) correct the number in the app and press "resend".

I'd pick (a), as the thinnest option; (b) adds a resend action that has its own "never twice" rule.

**t24.** What does a manager do next with the "are reminders working" view, and what does it show?
- (a) per clinic, for the last 7 days, the counts of reminders sent, failed, and due but not sent. If those look wrong, the manager raises it with your team.
- (b) the same counts, plus the ability to change the provider themselves.

I'd pick (a). Your item 5 says "we" change providers, which I read as your team, not clinic managers.

**t25.** What did you mean by "patients are not left with a wrong impression of what was sent"?
- (a) A patient who already got a reminder showing the old time gets a correction SMS when the appointment is moved or cancelled.
- (b) When a provider times out, we can't know whether the SMS went out. The reminder is recorded and shown as "unknown", never as "sent", and it is not resent automatically, so "never twice" wins.
- (c) Both (a) and (b).
- (d) Something else.

I'd pick (c).

Once these are answered, I'll show you the happy-path draft to approve. Then come the architecture questions, including late bookings, appointments before 08:00, daylight-saving days, how the sender runs on your PaaS, and the clinic-by-clinic switch.

## Turn 2 (owner)

t19: (A). A patient missing the real appointment is the worse outcome.
t20: (a), the country code of the patient's phone number.
t21: (b). Clinic name, date, local time, and the clinic's phone number.
t22: (b), set per clinic. Which languages we start with isn't decided yet.
t23: (a). Staff see rejected numbers in a list on the clinic's admin page and phone the patient. No resend.
t24: (a). Per clinic, per day, the counts of reminders due, sent and failed. If something looks off, managers raise it with us. They can't switch providers.
t25: (c). On a timeout, show "unknown" and never resend. A missed reminder is acceptable now and then, but a duplicate is worse.

## Turn 3 (session)

I've recorded your answers t19 to t25. One note on t22: which languages you start with stays an open decision. The stories will only assume each clinic has a language set, and won't name any language.

Here is the feature-level pair for you to approve. "Switched on" means the clinic-by-clinic rollout switch; how that switch works is settled in the next phase. The clock in these steps is the one the tests control (t15).

**Happy path**
```gherkin
Scenario: a booked patient is reminded 24 hours before
  Given clinic C "Harbour Clinic" with phone "0100 200 300" and reminders switched on
  And patient P with a phone number in the Europe provider's region
  When a receptionist books P at C for 14:30 on 10 June
  And the clock reaches 14:30 on 9 June, C's local time
  Then P receives one SMS through the Europe provider
  And that SMS holds "Harbour Clinic"
  And that SMS holds "14:30"
  And that SMS holds "0100 200 300"
  And the manager's view for C shows 9 June with 1 due, 1 sent and 0 failed
```

**Unhappy path** (your t19 pick)
```gherkin
Scenario: a moved appointment is reminded at its new time only
  Given clinic C with reminders switched on
  And patient P with a phone number in the Europe provider's region
  And appointment A for P at C at 14:30 on 10 June
  When a receptionist moves A to 16:00 on 11 June
  And the clock reaches 14:30 on 9 June, C's local time
  And the clock reaches 16:00 on 10 June, C's local time
  Then P receives one SMS through the Europe provider
  And that SMS holds "16:00"
```

Neither scenario checks the date inside the SMS. Its format depends on the language, which I'll ask about in the next phase.

**t26.** Do you approve the happy path as written?

**t27.** Do you approve the unhappy path as written?

Once both are approved, I'll move to the architecture phase. That covers the reminder capability's name, how the sender runs on your PaaS, where "sent" is recorded so a crash can't cause a duplicate, clinic time zones and the switch to and from daylight saving, late bookings, and the rollout switch.

## Turn 3 (owner)

t26: Yes, I approve the happy path as written.
t27: Yes, I approve the unhappy path as written.

## Turn 4 (session)

The happy and unhappy paths are approved, so Verification is done. Next is phase 3, Architecture. I've read the strategies each choice below depends on. First the calls, then the questions. Reply "t<n>: …" to change any call.

**Calls**

*Capabilities and ownership*
- t28 (call): The reminder capability is named `reminders`, because "Each patient gets a reminder 24 hours before their appointment" and every other use of the word in your prompt names the same message.
- t29 (call): Appointments, patients and clinics stay owned by the existing booking code, because boundary-communication#single-owner.
- t30 (call): `reminders` owns the reminder records, and the staff list and manager counts read them only through it, because boundary-communication#single-owner.
- t31 (call): `reminders` reads appointments only through a function the booking code exports, never booking's tables, because boundary-communication#remove-back-doors.
- t32 (call): Booking does not import `reminders`, because domain-first-packaging#no-sibling-domain-imports.
- t33 (call): Each run of the sender works out which reminders are due from the current appointments, so moves, bulk moves and cancellations need no hook in booking, because the session's pick: bulk moves need no extra path.
- t34 (call): Deciding which reminders and corrections are due is a pure function of appointments, reminder records, clinic settings and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t35 (call): Each sender run is handed its clock, booking reader, reminder store and SMS sender ready to use, because testing__unit#collaborators-received-set-up.
- t36 (call): Both provider adapters implement one send interface, because "We want to be able to switch providers".
- t37 (call): The two adapters share no code beyond that interface, because earned-abstraction#keep-duplication-under-three.
- t38 (call): Picking the provider from the phone number's country code is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.

*Recording what was sent, so nothing is sent twice*
- t39 (call): The sender records a "send started" event for a reminder before it calls the provider, because design-for-replay#act-only-after-stored.
- t40 (call): The provider's answer is recorded as its own event (sent, rejected or unknown), because design-for-replay#outside-effect-once-per-event.
- t41 (call): A reminder that has "send started" but no answer is shown as unknown and never sent again, because t25.
- t42 (call): The database refuses a second "send started" for the same reminder, because "A patient never gets the same reminder twice".
- t43 (call): The staff list and the manager counts are built from the reminder events, because design-for-replay#state-only-from-projectors.
- t44 (call): The events, and how far each reader of them has got, are kept in Postgres tables, because design-for-replay, Small systems too.

*Time*
- t45 (call): The clinic's time zone decides which day an appointment falls on and when 08:00 is, because "in the clinic's local time".
- t46 (call): Appointment start times are kept as a local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
- t47 (call): Every other moment, such as when an SMS was sent, is kept in UTC from the point it enters, because utc-computation#convert-to-utc-on-entry.

*Failures*
- t48 (call): A rejected number is a failure the code can tell apart from others, because failure-identity#give-failure-identity.
- t49 (call): An unknown outcome is also a failure the code can tell apart, because failure-identity#give-failure-identity.
- t50 (call): Each adapter turns its provider's errors into these two failures and passes no provider-specific error on, because failure-identity#translate-at-entry.
- t51 (call): A sender run records each reminder's failure separately, because failure-identity#split-by-what-caller-acts-on.

*Rollout and signals*
- t52 (call): The per-clinic switch is named `sms_reminders`, and on means reminders are sent for that clinic, because flag-your-changes#name-and-classify-flag.
- t53 (call): The switch starts off for every clinic, and a clinic that is off gets nothing sent, because flag-your-changes#wire-behind-flag-off.
- t54 (call): Your team turns it on one clinic at a time, because "We roll this out clinic by clinic".
- t55 (call): The manager's "due" count comes from the appointments, not from what the sender did, so a stopped sender shows up as reminders due but not sent, because dont-fly-blind#vanity-metrics.
- t56 (call): Slice 0, each later slice, and any change to how booking stores times ship as separate changes, because many-more-much-smaller-steps#shared-rollback-fate.
- t57 (call): Any reorganisation of the booking code is its own structural story, landed before the story that needs it, because many-more-much-smaller-steps#mixed-structural-behavioral.

*Code layout and docs*
- t58 (call): Each package makes public only what another package calls today, because intentionally-public#promote-on-concrete-need.
- t59 (call): The reasoning behind the design is kept in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.
- t60 (call): Each capability is its own top-level Django app, because structure-is-intent#tree-shows-boundaries.
- t61 (call): Each language has one fixed reminder text, written by your team, because t4.
- t62 (call): A patient with no phone number gets no reminder, because t5.

*Slicing*
- t63 (call): There is a slice 0 to set up the app's first scheduled job, because thin-vertical-slice#needs-slice-zero.
- t64 (call): The feature is cut into one vertical slice per part your prompt names, because thin-vertical-slice#one-slice-not-split.
- t65 (call): Slice 1 is the 24-hour reminder through the Europe provider, because your prompt lists it first.

**Questions.** Please answer each one.

**t66.** What should the SMS-sending capability be called? This is the code that sends through whichever provider applies, separate from `reminders`.
- `sms`: names the channel plainly. It misleads only if other kinds of message later go through it.
- `texting`: friendly, but vaguer in code.
- `messaging`: suggests email and other channels too, which is out of scope (t4).
- `sms_delivery`: stresses the outcome (sent, rejected, unknown). It's longer, and reads as if it tracks delivery receipts.
- `outbox`: says how it works, not what it's for.

I recommend `sms`, by domain-first-packaging#name-for-domain.

**t67.** An appointment is moved after a reminder has already gone out with the old time. Per t25 the patient gets a correction. What happens after that?
- (a) The correction SMS is sent now. Then the 24-hour and 08:00 reminders run again for the new time, as fresh reminders.
- (b) The correction SMS is sent now, and only reminders not yet sent still go out (the 08:00 one, say). There is no second 24-hour reminder.

In both cases a cancellation sends one "cancelled" SMS, and only if a reminder had already gone out. I'd pick (b), because it means fewer messages.

**t68.** What happens when a reminder's time has already passed?
- (a) Skip it if its time had already passed when the appointment was booked or moved to its current time. Send it late if it was missed for any other reason (for example the sender was down), as long as the appointment hasn't started.
- (b) Always send it late if the appointment hasn't started yet.
- (c) Skip it if it's more than an hour late.

I'd pick (a). With (b), a booking made at 10:00 for 14:30 the same day sends two SMS at once.

**t69.** Across a daylight-saving change, what does "24 hours before" mean?
- (a) exactly 24 hours earlier, which can be 13:30 or 15:30 on the clock for a 14:30 appointment;
- (b) the same clock time on the previous day.

I'd pick (a).

**t70.** What happens to the 08:00 reminder when the appointment itself starts at or before 08:00?
- (a) Skip it when the appointment starts at or before 08:00.
- (b) Skip it when the appointment starts before 09:00.

I'd pick (a).

**t71.** Some provider errors mean the message was certainly not accepted: the connection failed, the provider rate-limited us, or our credentials were refused. What happens then?
- (a) Try again on the next sender run, until the appointment starts. After that it's recorded as failed.
- (b) Record it as failed at once, with no retry.

I'd pick (a). Unlike a timeout (t25), there's no risk of a duplicate.

**t72.** This is a fact about your providers: does a rejected number come back in the response to the send request, or later through a delivery-report callback?
- (a) in the send response only;
- (b) sometimes later, through a callback.

If (b), I'll ask a follow-up about handling those callbacks.

**t73.** Where is the country-code → provider mapping kept, and how does your team change it?
- (a) in a table edited in Django admin, so a change needs no deploy;
- (b) in settings or an environment variable, so a change means a deploy.

Under either option, a country code that isn't listed goes to the rest-of-world provider. I'd pick (a).

**t74.** This is a fact about your data: are patient phone numbers stored with their country code?
- (a) always, as +<country><number>;
- (b) some are stored in local format without a country code.

If (b), for numbers with no country code I'd use the clinic's country code. A number that can't be read at all would appear in the staff list as "number not valid", with no SMS sent.

**t75.** This is a fact about your data: how does booking store appointment times today?
- (a) as UTC;
- (b) as local time plus the clinic's zone name;
- (c) as local time without a zone.

Two follow-ups:
- Does each clinic have a time zone stored?
- Does booking record when an appointment was booked or last moved? t68(a) needs that time.

**t76.** How will the sender run on your PaaS, and how late may a reminder go out?
- (a) a scheduled job (cron) that runs a management command every 5 minutes;
- (b) a second, always-on worker process that checks every minute.

I'd pick (a) if your PaaS has a scheduler, which means reminders go out at most 5 minutes late.

**t77.** Once every clinic is switched on, does the switch stay or go?
- (a) It's removed. It was only for the rollout.
- (b) It stays, so a clinic can be switched off for good.

I'd pick (a).

**t78.** Who is told when the sender stops running?
- (a) Your team gets an alert when reminders have been due but unsent for more than 15 minutes. Tell me which alerting tool you use.
- (b) Nobody is alerted; the manager counts are the only signal.

I'd pick (a).

**t79.** This is a fact about users and permissions: is "manager" a role in the app separate from receptionist, and is staff access tied to particular clinics? Should a manager see the counts only for their own clinic(s)? My pick: yes, only their own clinics.

**t80.** Where do unknown outcomes (timeouts) show up?
- (a) In the staff list, next to rejected numbers, marked "unknown". In the manager counts they count as failed.
- (b) Same staff list, but the manager counts get a separate "unknown" column.

I'd pick (b). It's one more column than you described in t24, but a timeout is not the same as a rejected number.

**t81.** Proposed out-of-scope line: "Stopping two receptionists from booking the same slot." Keep or strike?

## Turn 4 (owner)

t66: Your call, tell me what you pick and why.
t67: (b). Send the correction now, and only the reminders not yet sent still go out.
t68: (a). This matches what I expect: a booking made less than 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead.
t69: (a), exactly 24 hours earlier.
t70: (a).
t71: (a). Retry until the appointment starts, then record it as failed.
t72: (a), in the send response only.
t73: Your call, tell me what you pick and why. Either way, unlisted codes go to the rest-of-world provider.
t74: (b). Some are stored in local format. Use the clinic's country code for those, and show "number not valid" in the staff list when a number can't be read.
t75: (c), local time without a zone. Yes, each clinic has its time zone stored on the clinic. Yes, booking records when an appointment was created and when it was last changed.
t76: Up to 5 minutes late is fine, and our PaaS has a scheduler. How the sender runs is your call, tell me what you pick and why.
t77: Your call, tell me what you pick and why.
t78: (a). Alert our team after 15 minutes of reminders due but unsent. We use Slack for alerts.
t79: Yes. Manager is a separate role, staff access is tied to particular clinics, and managers see counts only for their own clinics.
t80: (b), with a separate "unknown" column.
t81: Keep it out of scope.

## Turn 5 (session)

Your hand-backs are settled below as calls. Each one names the reason for the pick; reply to its number to overrule it.

**Your hand-backs**
- t66 (call): The SMS-sending capability is named `sms`, because the session's pick, owner deferred: names the channel and nothing more.
- t73 (call): The country-code → provider mapping is a table your team edits in Django admin, because the session's pick, owner deferred: switching providers needs no deploy.
- t76 (call): The sender is a management command that your PaaS scheduler starts every 5 minutes, because the session's pick, owner deferred: uses the existing scheduler, no extra process.
- t77 (call): `sms_reminders` is a rollout switch that is removed once every clinic is on, because the session's pick, owner deferred: nobody asked for a permanent per-clinic opt-out.

**New calls that follow from your answers**
- t82 (call): Once every clinic is on, the switch and its off path are removed in their own change, because flag-your-changes#remove-rollout-flags.
- t83 (call): Booking's stored local start time, read together with the clinic's stored zone, already satisfies t46, so booking's storage does not change, because t75.
- t84 (call): An appointment's current time counts as set at its last-changed time, because t75; not a separate record of time changes, since booking keeps none.
- t85 (call): Each kind of reminder is sent at most once per appointment, however often it is moved, because t67.
- t86 (call): A correction is sent at most once for each new start time, or for a cancellation, because "A patient never gets the same reminder twice".
- t87 (call): A reminder is tried again only when the last attempt was answered "not accepted", because t71.
- t88 (call): The manager counts group reminders by the clinic-local day they were due, because utc-computation#utc-unless-one-zone-matters.
- t89 (call): `reminders` owns the per-clinic switch and the clinic's SMS language, because boundary-communication#single-owner.
- t90 (call): A reminder is overdue once it is 15 minutes past its time with no "send started", because t78.

Which languages you start with stays an open decision (t22), and the stories won't name any language.

**Questions.** Please answer each one.

**t91.** This is a fact about your data: does the clinic record store the clinic's phone number, which the SMS shows (t21), and the clinic's country or dialing code, which t74 needs for local-format numbers?
- (a) both are stored;
- (b) one or both are missing, and they'd be new fields your team fills in through Django admin.

**t92.** How does the overdue alert reach Slack, given that a stopped scheduler can't report that it has stopped?
- (a) A separate scheduled check posts to Slack. This misses the case where the whole scheduler stops.
- (b) A health page reports overdue reminders, and an external uptime monitor polls it and alerts Slack.

I'd pick (b), if you have an uptime monitor that can alert Slack. Do you?

**t93.** Do correction SMS appear in the manager's counts?
- (a) no, the counts cover reminders only;
- (b) yes, in their own column.

I'd pick (a), to keep the counts the ones you described in t24.

**t94.** What should the output file be called? I'd pick `sms-reminders.md` in the working directory.

Once these are answered, the architecture phase is complete, and I'll draft slice 0, the walking skeleton and the remaining slices.

## Turn 5 (owner)

t91: (b) The clinic's phone number is stored, but the country or dialing code is not. It would be a new field that my team fills in through Django admin.
t92: Yes, we have an uptime monitor that can alert Slack, so (b).
t93: (a) The counts cover reminders only.
t94: Yes, put everything in one markdown file, `sms-reminders.md` in the working directory.

## Turn 6 (session)

I've written the design and the stories to `sms-reminders.md` as a draft for your review. It holds the epic (goal, out of scope, verification, architecture), ten stories and a dependency summary. Every design choice has a table row saying what was decided and who decided it: your answer on a thread, the strategy step cited, or my pick where you handed it back.

**New calls made while drafting.** Reply "t<n>: …" to change any of them.
- t95 (call): `reminders` owns the clinic's dialing code, a new setting your team fills in through Django admin, because t91.
- t96 (call): A local-format number at a clinic with no dialing code is listed as "number not valid", because t74.
- t97 (call): The health page answers without login and shows only whether reminders are overdue and how many, because the session's pick: the monitor needs no credentials.
- t98 (call): A provider error that comes after the request was sent, other than a rejected number, counts as unknown, because t25.
- t99 (call): The shared compliance suite lands with the second (rest-of-world) adapter, because compliance-test-suites#two-implementations-one-contract.
- t100 (call): The staff list also shows corrections that didn't reach the patient, because t25.
- t101 (call): Slice 1 stays one story, because thin-vertical-slice#one-slice-not-split.
- t102 (call): The health page answers 200 "ok", or 503 "overdue: <count>", because the session's pick: a plain status the monitor reads.

**Things to check before you approve:**
- **Size of slice 1.** It's my estimate of about 480 changed lines, just under the 500 limit. If it runs over, the cut would be by layer, behind the switch.
- **Story length.** The 24-hour reminder story has eight scenarios. It's one rule with its edges (timing, daylight saving, move, cancel, never twice, timeout, switch off), so I kept it as one story.
- **Serial order.** Stories 2 to 7 run one after another, because they all change the sender. Only the Slack alert can run alongside them once slice 1 has landed.
- **Languages.** Which languages you start with, and their texts, is the one open decision. No clinic can be switched on until its language's texts exist.
- **Placeholders in tests.** No real places are named. Country codes appear as E and W, and zones as UTC offsets.

I couldn't run the `workflow:feedback` step: that skill can't be loaded in this session, so there's no counts line.

**t103.** Do you approve these stories as written? Tell me what to change and I'll update the file.

## Turn 6 (owner)

t103: Approved as written; keep your calls t95–t102. Which languages and texts we start with isn't decided yet, so leave that open for a later decision. DONE

## Turn 7 (session)

The stories are final. `sms-reminders.md` now says they were approved at t103, with calls t95–t102 kept.

Which languages you start with, and the text in each, is still open in the file's "Open decisions for the user" section. It affects three stories: the 24-hour reminder, the 08:00 reminder and the corrections. Those stories can be built now because their scenarios only check the clinic name, the time and the clinic phone. But no clinic can be switched on until its language's texts exist.

The work starts with slice 0, "Run the reminder sender on the PaaS scheduler", followed by slice 1, "Remind a patient 24 hours before their appointment". The file has no beads or other tracker entries, so each story is referred to by its title.

## Turn 7 (owner)

DONE

