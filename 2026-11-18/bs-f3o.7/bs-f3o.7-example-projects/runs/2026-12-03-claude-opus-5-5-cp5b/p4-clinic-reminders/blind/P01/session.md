# Session P01

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've started with phase 1 (Goal). First I looked for the codebase so I wouldn't ask you things it could answer, but there isn't one in the working directory: no `manage.py` and no `README.md`. Before I write the goal sentence, I need these answers from you:

**t1:** Who is the actor in the feature's story sentence?
- (a) The clinic owner, who asked for reminders.
- (b) The patient, who receives them.
- (c) The receptionist, who would otherwise phone patients.

I'd pick (a), because your prompt says "Owners want SMS reminders for patients."

**t2:** Why does that actor want reminders? Please give one reason. Some options:
- (a) Fewer patients miss their appointment.
- (b) Receptionists spend less time phoning patients.
- (c) Slots that patients won't use get freed and rebooked sooner.

I'd pick (a). Whichever reason you choose becomes the goal. The other items on your list of eight are then either checks on that goal or separate features. For example, "managers can see whether reminders are working" might be a feature of its own.

**t3:** In one sentence, what will be true once this ships that isn't true today?

**t4:** Where is the Django codebase? I'll read it before the verification and architecture phases. It should show me the appointment, slot, clinic and patient models, how the clinic's time zone and the patient's region are stored, how bulk moves happen, and how the PaaS starts its processes.

## Turn 1 (owner)

t1: (a) the clinic owner.
t2: (a) fewer patients miss their appointment.
t3: Patients at clinics that have reminders switched on get an SMS 24 hours before and at 08:00 clinic-local time on the day, never twice, matching their current appointment.
t4: There's no codebase for you to read in this session; work from what the first prompt and my answers tell you.

## Turn 2 (session)

The goal sentence follows from your answers to t1 and t2. Everything you've asked for builds code, so the architecture phase will run after this one. This message covers phase 2, which decides how we'll know the feature works.

**Goal**

t5 (call): The feature's sentence is "As a clinic owner, I need my patients reminded of their appointments by SMS, so that fewer patients miss their appointment", because of t1 and t2.

**Verification calls**

t6 (call): The end-to-end tests are written in Python, because "It is written in Python with Django and Postgres".
t7 (call): The tests drive the receptionists' existing book, move and cancel views over HTTP, because testing__black-box-integration#enter-through-public-interface.
t8 (call): Postgres and the reminder process run for real in those tests, because testing__black-box-integration#real-inside-stub-outside.
t9 (call): Both SMS providers are stubbed at their HTTP APIs, and the tests check what each stub received, because testing__black-box-integration#real-inside-stub-outside.
t10 (call): The black-box tests use a clock that the test sets and moves forward, because time-in-tests#how-tests-get-times; not fixed old data: reminders unfold as time passes.
t11 (call): The clock is passed into the reminder process where it is built, and nothing in the shipped app overrides "now", because time-in-tests#controlled-clock-as-collaborator.
t12 (call): Decisions that depend on time are unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
t13 (call): Decisions on data are proven in unit tests, not through the entry point, because testing#push-tests-down.
t14 (call): Each provider gets consumer-side contract tests for what we use: sending, a timeout and a rejected number, because testing__contract#identify-what-you-use.
t15 (call): Both provider adapters pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
t16 (call): Unit tests run under Django's own test runner, because the session's pick: ships with Django, nothing added.
t17 (call): The feature-level tests are one happy and one unhappy scenario per boundary, because testing#budget-each-layer.

**Questions**

**t18:** Are these the right out-of-scope lines? Strike, add or reword as you see fit.
- Patients replying to a reminder SMS (to confirm, cancel or ask something).
- Reminders through any channel other than SMS.
- Stopping two receptionists from booking the same slot.
- Reminder times other than 24 hours before and 08:00 on the day.

**t19:** Please approve or change this draft of the happy path for the main boundary, which is patients being sent reminders. Your pages for staff and managers get their own pair once t22 and t23 are answered.

```gherkin
Scenario: a booked patient is reminded 24 hours before
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-11 10:30 at C
  Then one SMS to N has been sent
```

**t20:** Which failure should the main boundary's unhappy path test? I ranked the failures by harm:
- (a) After a move, the patient is reminded of the old time. This is a wrong result, and the patient misses the appointment, which defeats the goal.
- (b) After a cancellation, the patient is still reminded. This is also a wrong result: the patient turns up for nothing.
- (c) A provider times out and the patient gets the reminder twice. This makes things worse for the patient but gives no wrong result.

(a) and (b) are tied at the top. I'd pick (a), because you said staff move many appointments at once.

**t21:** What does the patient do next after reading the reminder SMS? My guess: they come to the appointment, or they phone the clinic to move it. That would mean the SMS has to show the clinic's phone number.

**t22:** What does a receptionist or other staff member do next when they learn that a reminder failed, either because the provider timed out or because it rejected the number? My guess: they phone the patient and correct the number in the patient's record.

**t23:** What does a manager do next with the view showing whether reminders are working? My guess: when one region's sends are failing, they get that region switched to the other provider.

## Turn 2 (owner)

t18: Those lines are right; keep all four.
t19: Approved.
t20: (a), agreed. For the ranking, a duplicate reminder is worse for us than an occasional missed one.
t21: Yes. They come, or they phone the clinic to move it, so the SMS shows the clinic's phone number.
t22: Yes. They see the failed reminders in a list on the clinic's admin page, phone the patient, and correct the number in the patient's record.
t23: They look per clinic at how many reminders were due, sent and failed each day. When one region's sends are failing, they get that region switched to the other provider. When one clinic stands out, they chase that clinic about its patients' numbers.

## Turn 3 (session)

Phase 2 is done for the main boundary: the happy path is approved, and its unhappy path is (a), a patient being reminded of the old time after a move. I'll draft the pairs for the staff list and the manager page once t66, t73–t75 and t78 below are answered. Next is phase 3, the architecture. I've read the strategies it needs. These calls follow from the prompt, your answers or a strategy step; correct any of them by number:

**Capabilities and ownership**
t24 (call): Reminders is a capability of its own, because domain-first-packaging#identify-domains.
t25 (call): Its package is named `reminders`, because "Each patient gets a reminder 24 hours before their appointment".
t26 (call): Sending a text through a provider is a capability of its own, because domain-first-packaging#identify-domains.
t27 (call): Booking owns appointments, because boundary-communication#single-owner.
t28 (call): Reminders owns the record of each reminder and its outcome, because boundary-communication#single-owner.
t29 (call): The SMS capability owns which provider each region uses, because boundary-communication#single-owner.
t30 (call): The reminder run reads other parts' data only through functions their owners expose, never through their tables, because boundary-communication#remove-back-doors.
t31 (call): Neither reminders nor the SMS package imports booking or each other; one reminder run coordinates them, because domain-first-packaging#no-sibling-domain-imports.
t32 (call): The reminder run lives in the project package that holds the settings, because the session's pick: it already imports every app.
t33 (call): Every decision the run makes is a pure function given "now" and the data, because compute-or-coordinate#logic-apart-from-collaborators.
t34 (call): The run receives its collaborators already built, because testing__unit#collaborators-received-set-up.
t35 (call): The two provider adapters share one send interface and no other code, because earned-abstraction#keep-duplication-under-three.
t36 (call): `reminders` exports only what the reminder run calls, because intentionally-public#promote-on-concrete-need.

**Replay and failures**
t37 (call): The run stores a "reminder claimed" event before it calls the provider, because design-for-replay#act-only-after-stored.
t38 (call): The run stores the provider's answer as an event of its own after the call, because design-for-replay#outside-effect-once-per-event.
t39 (call): Postgres refuses a second claim for the same reminder, because the session's pick: holds when two runs overlap.
t40 (call): Events are rows in an append-only Postgres table, because design-for-replay.md, "Small systems too".
t41 (call): A projector keeps the status table that the pages read, because design-for-replay#state-only-from-projectors.
t42 (call): The run reads each appointment as it stands when the reminder falls due, so moves and cancels need no step of their own, because the session's pick: bulk moves need nothing extra.
t43 (call): A connection that fails before the request is sent is retried on the next run while the reminder is still due, because t20.

**Providers, time, rollout and signals**
t44 (call): Your own staff change which provider a region uses, because "we can change which provider that is".
t45 (call): A provider change applies to every reminder sent after it, because "we can change which provider that is".
t46 (call): The clinic's time zone decides 08:00 on the day, because "at 08:00 on the day of the appointment, in the clinic's local time".
t47 (call): Appointment times are kept as local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
t48 (call): The 24-hour reminder is due 24 elapsed hours before the appointment's instant, because "a reminder 24 hours before their appointment".
t49 (call): The manager page counts days by each clinic's local date, because t23: "per clinic … each day".
t50 (call): Each clinic gets a reminders switch that is off by default, because "We roll this out clinic by clinic".
t51 (call): The switch is named `sms_reminders`, and true means the clinic's patients are being reminded, because flag-your-changes#name-and-classify-flag.
t52 (call): Your own staff flip the switch, not the clinics, because "We roll this out clinic by clinic".
t53 (call): The switch goes on for one clinic first and is widened while the manager page stays healthy, because flag-your-changes#activate-progressively.
t54 (call): Each run writes one structured log line with its counts, because dont-fly-blind#no-failure-signals.
t55 (call): The manager page shows due reminders against sent ones, not the sent count alone, because dont-fly-blind#vanity-metrics.
t56 (call): The manager page shows when the last reminder run finished, because dont-fly-blind#no-failure-signals.

**Delivery**
t57 (call): Each slice ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
t58 (call): Any structural change booking needs before it can expose appointments is its own story ahead of slice 1, because many-more-much-smaller-steps#mixed-structural-behavioral.
t59 (call): The markdown file from this session is the feature's design document, because say-it-once#feature-reasoning-in-design-doc.
t60 (call): There is a slice 0, a worker that runs once a minute and only logs that it ran, because "The app runs nothing in the background today".
t61 (call): The worker is a long-running PaaS process running a Django management command, because the session's pick: no broker or scheduler needed; not a scheduler add-on: coarser timing.
t62 (call): The feature is cut by part, one vertical slice per part the prompt names, the most wanted first, because thin-vertical-slice#one-slice-not-split.
t63 (call): Slice 1 is cut by layer behind the switch, into 1a (the first provider's adapter) and 1b (the 24-hour reminder sent through it), because thin-vertical-slice#one-slice-not-split.

I estimate slice 1 uncut at about 650 changed lines. The limit for code that handles concurrency is about 250, which is why t63 cuts it.

**Questions**

**t64:** What should the package for sending SMS be called? It's named for what it's responsible for (domain-first-packaging#name-for-domain):
- `sms`: stresses the channel your owners already name. It can mislead if you ever add other channels.
- `texting`: stresses the act. It sounds informal.
- `messaging`: broad. It suggests chat or email.
- `outbox`: stresses messages waiting to go out. It suggests a queue we keep ourselves.
- `text_messages`: names the thing. It's long, and it hides the providers.

I'd pick `sms`, because it's the word your owners use.

**t65:** Do both providers accept an idempotency key, a key that makes them ignore a repeat of the same send?
- (a) Yes. A send that timed out is retried with the key, and the patient still gets it once.
- (b) No, or not both. A send that timed out is never retried and is recorded as "not known whether sent".

**t66:** What does "patients are not left with a wrong impression of what was sent" mean to you?
- (a) Staff never see "sent" for a reminder that isn't known to have been sent, so what they tell a patient who phones is true.
- (b) A patient whose 24-hour reminder failed still gets the 08:00 one.
- (c) Something else.

I'd pick (a).

**t67:** What decides a patient's region?
- (a) The country code of their mobile number.
- (b) The clinic's country.

I'd pick (a), because that's where the SMS actually goes.

**t68:** Which countries count as "Europe"? My pick: a list of country codes that your staff edit, where every code not in the list goes to the rest-of-world provider.

**t69:** A reminder's time can pass before it could go out, because the booking was made late or the worker was down. When should it still be sent? My pick:
- The 24-hour reminder is sent late, up until the 08:00 reminder's time or the appointment, whichever comes first.
- The 08:00 reminder is sent late, up until the appointment starts.
- Otherwise it is skipped.

**t70:** An appointment can start at or before 08:00. Does it get an 08:00 reminder? My pick: no, it gets no day-of reminder.

**t71:** An appointment is moved after one of its reminders went out. What happens?
- (a) The reminder for the new time counts as a new reminder and goes out by the usual rules.
- (b) A reminder that went out is never sent again for that appointment.

I'd pick (a).

**t72:** An appointment is cancelled or moved after a reminder went out. Is the patient sent an SMS saying so? My pick: no. Staff tell the patient, as they do today.

**t73:** A patient has no mobile number. What happens? My pick: they get no reminder, and staff see "no mobile number" in the failed list.

**t74:** Staff correct a number that the provider rejected. Does the reminder go out again to the new number while it is still due? My pick: yes. A rejected number means nothing was sent, so there's no duplicate.

**t75:** How long does a failed reminder stay on the staff list? My pick: until the appointment's time has passed.

**t76:** Can patients opt out of reminders?
- (a) Staff tick "no SMS reminders" on the patient's record. This would be its own slice.
- (b) Not in this feature.

I'd pick (a).

**t77:** What does the SMS say, in what language, and who writes the translations? My pick: "Reminder: your appointment at {clinic} is on {date} at {time}. To move it, call {clinic phone}." It goes out in the clinic's language, and your team writes one text per language. The patient's and the doctor's names are left out, so a lock screen shows nothing more than that.

**t78:** Who are the managers, and which clinics can they see? My pick: your own company's staff, who see all clinics.

**t79:** Is the per-clinic switch removed once every clinic has it, or is it kept as a lasting clinic setting? My pick: it's removed, because the request says "roll this out".

**t80:** Do we read the providers' delivery reports? My pick: no, only the answer the send call returns.

**t81:** Does this feature change anything in the providers' systems other than sending messages, for example sender IDs or block lists? My pick: no.

**t82:** Who is alerted when runs stop or failures jump, and through what alerting you already have?

**t83:** This assumes t67 (a). Which provider does slice 1a adapt? Until the routing slice lands, are patients outside that provider's region reminded through it, or not reminded at all? My pick: the Europe provider; patients outside Europe are not reminded until routing lands, and the pilot clinic is one in Europe.

**t84:** Does the app send any SMS today? If so, what for, and through which code?

**t85:** Does each clinic record store its time zone, its phone number and its language?

**t86:** Are appointment times stored today as UTC instants, or as local time plus a zone?

**t87:** Does the patient record have a mobile number field of its own?

## Turn 3 (owner)

t53: Correction: the pilot is the two Lisbon clinics together, then widen from there.
t64: Your call, tell me what you pick and why.
t65: (b). Not both do, and a duplicate is worse than a miss.
t66: (a).
t67: (a).
t68: Agreed.
t69: Agreed, except an appointment booked less than 24 hours ahead never gets the 24-hour reminder, only the 08:00 one if that's still ahead.
t70: Agreed, no day-of reminder.
t71: (a).
t72: Agreed, no SMS. Staff tell the patient.
t73: Agreed.
t74: Agreed.
t75: Agreed.
t76: (a).
t77: Agreed on the text and on leaving names out. Which language each clinic uses isn't decided yet, so leave that to a later decision.
t78: Agreed, our own staff, who see all clinics.
t79: Removed.
t80: No.
t81: No.
t82: Our on-call developer, through the error-tracking email alerts we already use.
t83: Agreed: the Europe provider, piloted at the two Lisbon clinics.
t84: No, the app sends no SMS today.
t85: Each clinic stores its time zone and phone number. Language isn't stored yet.
t86: As UTC instants (Django's USE_TZ).
t87: Yes, a mobile number field of its own, optional.

## Turn 4 (session)

I've taken your answers in. t64 came back to me, so I've made that pick myself and it is t88 below. Here are the calls that follow from your answers; correct any of them by number:

t88 (call): The SMS package is named `sms`, because the session's pick, owner deferred: it is the word your owners use.
t89 (call): `sms` exports only what the reminder run calls, because intentionally-public#promote-on-concrete-need.
t90 (call): A provider timeout, or a stop between the claim and the answer, is recorded as "not known whether sent" and never retried, because of t65.
t91 (call): A rejected number is not retried until staff correct it, because of t74.
t92 (call): Two reminders are the same reminder when their appointment, kind, start time and mobile number all match, because of t71 and t74.
t93 (call): A corrected number gets the reminder only when the earlier send was rejected, because of t74.
t94 (call): An appointment booked less than 24 hours ahead gets no 24-hour reminder, because of t69.
t95 (call): The pilot is the two Lisbon clinics together, widened from there, because of t53.
t96 (call): The reminders switch is a rollout flag, removed in its own change once every clinic has it, because of t79 and flag-your-changes#remove-rollout-flags.
t97 (call): The switches live in a table of their own in `reminders`, not on the clinic record, because the session's pick: removed with the flag.
t98 (call): "No SMS reminders" is a field on the patient record, owned by the patient code, because of t76.
t99 (call): A structural story, landing before slice 1, moves appointment times from UTC instants to local date and time plus the clinic's zone, because of t47 and t86.
t100 (call): Every reminder uses the wording agreed in t77, because of t77.
t101 (call): The design file lists the language each clinic uses as an open decision, because of t77.
t102 (call): Alerts go to the on-call developer through your error tracker's email alerts, because of t82.
t103 (call): No clinic is switched on until the staff list, the manager page and the alerts have landed, because dont-fly-blind#no-failure-signals.
t104 (call): Opting out is a vertical slice of its own, because of t76.

**Questions**

**t105:** An appointment is moved so that it is now less than 24 hours away. Does that count as "booked less than 24 hours ahead", so that it gets no 24-hour reminder? I'd pick yes, measured from the moment of the move.

**t106:** Does an appointment record when it was booked, and when it was last moved? t94 needs this, and t105 too if your answer there is yes.

**t107:** Can your error tracker alert when a scheduled check-in is missed (often called cron or heartbeat monitoring)? That would catch a reminder worker that has stopped.

**t108:** When should a jump in failures alert the on-call developer? I'd pick: when, in one run, more than half of at least 5 sends to one provider are rejected or "not known whether sent".

**t109:** What does the on-call developer do next with an alert? My guess: they check the manager page and the worker's logs, and then either restart the worker or ask staff to switch that region's provider.

**t110:** Should the manager page show "not known whether sent" as a fourth count, next to due, sent and failed? I'd pick yes, so that an unknown send never counts as sent or as failed.

**t111:** Please approve or change this pair for the staff list of failed reminders. The unhappy side is the worst failure there: staff seeing another clinic's patient.

```gherkin
Scenario: staff see a reminder whose number was rejected
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And the provider rejects N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of C opens C's failed reminders list
  Then the list shows A's 24-hour reminder with reason "number rejected"

Scenario: staff of another clinic do not see it
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And clinic D with reminders switched on
  And patient P with mobile number N
  And the provider rejects N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of D opens D's failed reminders list
  Then the list is empty
```

The pair for the manager page follows your answer to t110.

## Turn 4 (owner)

t105: Yes. A move that leaves the appointment less than 24 hours away counts as booked less than 24 hours ahead, measured from the moment of the move. It gets only the 08:00 reminder, if that is still ahead.

t106: It records when it was booked, but not when it was last moved. How to record the move is your call, tell me what you pick and why.

t107: Yes, our error tracker supports cron check-in monitoring. Use it for the reminder worker.

t108: Agreed. Alert when, in one run, more than half of at least 5 sends to one provider are rejected or "not known whether sent".

t109: That's right. They check the manager page and the worker's logs. Then they either restart the worker or ask staff to switch that region's provider.

t110: Yes. Show "not known whether sent" as a fourth count, so it never counts as sent or as failed.

t111: Approved as written.

## Turn 5 (session)

Your answer to t106 handed the choice back to me, and a rule decides it, so it's t112 below. Here are the calls from this round:

t112 (call): Booking stores an "appointment moved" event, with the moment of the move, for every move, because design-for-replay#state-as-only-record.
t113 (call): A bulk move stores all its move events in one write, because design-for-replay.md, "Many records at once".
t114 (call): Booking's contract gives, for each appointment, the moment it got its current start time, because boundary-communication#explicit-contract.
t115 (call): The reminder worker checks in with the error tracker on every run, and a missed check-in emails the on-call developer, because of t107.
t116 (call): The check-in belongs to slice 0, because thin-vertical-slice#slice-zero-wires-only.
t117 (call): The failure-jump alert from t108 is a vertical slice of its own, because thin-vertical-slice#one-slice-not-split.
t118 (call): The manager page counts "due" from the appointments, not from what the run has claimed, because dont-fly-blind#vanity-metrics.

**t119:** Please approve or change this pair for the manager page. The unhappy side is the worst failure there: a stopped worker making the page look quiet instead of behind.

```gherkin
Scenario: a manager sees each clinic's reminders for the day
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P1 with mobile number N1
  And patient P2 with mobile number N2
  And the provider does not answer for N2
  And appointment A1 for P1 at C at 2031-03-12 10:30
  And appointment A2 for P2 at C at 2031-03-12 11:30
  And A1's 24-hour reminder has fallen due
  And A2's 24-hour reminder has fallen due
  When a manager opens the reminders page
  Then C's row for 2031-03-11 shows due 2, sent 1, failed 0, not known 1

Scenario: reminders that fell due while the worker was stopped show as not sent
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder fell due while the reminder worker was stopped
  When a manager opens the reminders page
  Then C's row for 2031-03-11 shows due 1, sent 0, failed 0, not known 0
```

**t120:** What should the markdown file be called, and where should it go? I'd pick `sms-reminders.md` in the working directory.

## Turn 5 (owner)

t119: Approved, with one change. In the stopped-worker scenario, make the gap explicit so the page reads as "behind": show "not sent 1" on C's row, alongside due 1, sent 0, failed 0, not known 0. The happy one is fine as written.

t120: Yes, put everything in one markdown file, `sms-reminders.md`, in the working directory.

## Turn 6 (session)

I've written the design and all 13 stories to `sms-reminders.md`. Each design line says what was decided and who decided it: your answer by thread number, the prompt's words, a strategy step, or my pick where you handed a choice back.

I couldn't run the `workflow:feedback` step because it isn't available in this session, so there's no counts line from it.

**Calls I made while drafting** (correct any by number):
t121 (call): "Not sent" on the manager page is due minus sent, failed and not known, because of t119.
t122 (call): The SMS writes the date as 2031-03-12 and the time as 10:30, because the session's pick: unambiguous in every country.
t123 (call): The provider call times out after 10 seconds, because the session's pick: well above normal answers.
t124 (call): Only a connection refused before the request is sent counts as "not sent" and is retried, because of t43.
t125 (call): Any other provider answer than accepted or the number refused counts as "not known whether sent", because of t65.
t126 (call): A reminder that reaches a corrected number leaves the failed list, because of t22: the list holds failed reminders.
t127 (call): An opted-out patient's reminders are not due, because of t76.
t128 (call): Moves and cancels are their own vertical slice after the 08:00 reminder, because thin-vertical-slice#one-slice-not-split.
t129 (call): Resending to a corrected number is its own vertical slice, because thin-vertical-slice#one-slice-not-split.
t130 (call): Routing by region and staff changing the routing are two vertical slices, because thin-vertical-slice#one-slice-not-split.

**The stories, in order:**
- **0, Run the reminder worker beside the web app:** the worker runs every minute, logs each run and checks in with the error tracker.
- **Structural, Keep appointment times on the clinic's clock:** appointment times move from UTC to local time plus the clinic's zone.
- **1a, Hand a text to the Europe provider:** the adapter, which turns every provider answer into sent, rejected, not sent, or not known whether sent.
- **1b, the 24-hour reminder:** this is the walking skeleton.
- **2, the 08:00 reminder.**
- **3, Moves and cancels:** this includes bulk moves.
- **4, Staff list of failed reminders.**
- **5, Manager page.**
- **6, Alert on a failing provider.**
- **7, Resend to a corrected number.**
- **8, Routing by region.**
- **9, Staff change the routing.**
- **10, Opt-out.**

**Things to know:**
- **No clinic can be switched on yet.** The Lisbon pilot waits until stories 4, 5 and 6 have landed, because the staff list, the manager page and the alerts are the only way to see failures (t103).
- **Several stories run one after another.** Six stories edit the same "is this reminder due" logic, so they can't run in parallel. Stories 4, 5 and 6 can run alongside them.
- **One decision is still yours.** The file lists the language each clinic's reminders use as an open decision. Until you decide it, every reminder uses the wording you agreed in t77.
- **No code was checked.** There was no codebase to read, so every reference to the existing booking, patient and clinic code rests only on your answers.

**t131:** Please read the stories in `sms-reminders.md` and tell me what this session missed or got wrong.

## Turn 6 (owner)

t131: I don't see anything missing, and your calls t121 to t130 stand. Reminder language per clinic stays an open decision for later. DONE

## Turn 7 (session)

Thanks. `sms-reminders.md` is final as written, with no changes after your review. Your calls t121 to t130 are recorded in it.

The one thing still open is which language each clinic's reminders use. The file lists it as an open decision for later. Until you decide, every reminder goes out with the wording you agreed in t77. That affects the 24-hour reminder and the 08:00 reminder.

When the work starts, the stories run in this order:
1. The reminder worker, the change to appointment times, and the Europe provider adapter. These three can run in parallel.
2. The 24-hour reminder, which needs all three.
3. The 08:00 reminder, the moves and cancels, and the later stories, in the order listed in the file.

The Lisbon pilot can't be switched on until the staff list, the manager page and the alerts have landed (t103).

## Turn 7 (owner)

DONE

