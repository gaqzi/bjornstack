# Session P02

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I looked for the app's code in the working directory (`manage.py`, `README.md`) and found nothing, so I can't yet check which models, views and settings exist. Before the design, I need to pin down the goal.

**t1:** Who is this feature for, and why do they want it? Here is my draft sentence. It assumes the reason, because your message says owners want reminders but not why:

> As a clinic owner, I need each patient reminded by SMS before their appointment, so that fewer patients miss their appointments.

Other actors I can see: the patient ("so that I don't forget"), or the receptionist ("so that I spend less time phoning patients"). I'd pick the owner and no-shows. Which actor, and what is the single reason? If two reasons remain, the second one becomes its own feature.

**t2:** In one sentence, what will be true after this ships that isn't true today?

**t3:** I propose these out-of-scope lines. For each one, tell me to keep it or strike it:
- Patients can't reply to an SMS to confirm, cancel or reschedule.
- No reminders by email, push notification or voice.
- Clinics can't write or edit the reminder text themselves.
- Patients can't opt out of reminders.

**t4:** Where is the codebase? It isn't in this directory. Please give me its path, or tell me there's no code to read. Without it, I'd have to record the model and field names as assumptions, such as `Appointment`, `Clinic.timezone`, the patient's phone number and how the region is stored.

Once t1 and t2 are answered, I'll move on to verification and architecture. That's where the questions about background work, duplicate sends, bulk moves and provider failures will come up.

## Turn 1 (owner)

t1: Yes, the clinic owner, and the reason is fewer no-shows. That's the single reason.

t2: Patients at clinics where it's switched on get an SMS 24 hours before and at 08:00 clinic time on the day, and nobody has to phone them.

t3: Keep all four.

t4: There's no code for you to read here, so record the model and field names as assumptions. What I can tell you is that each clinic has one time zone, set on the clinic, and appointments are booked in the clinic's local time.

## Turn 2 (session)

The goal and its exit test are settled. This work builds code, so the architecture phase will run after this one. This message covers phase 2, how we'll know it works. There's no code to read, so every page, model and command below is an assumption I'll record in the file.

**Calls** (correct any by its number):

- t5 (call): The black-box tests drive the reminder run the way the scheduler starts it, and set up and read state through the staff pages over HTTP, because testing__black-box-integration#enter-through-public-interface.
- t6 (call): Postgres and the reminder run run for real, and both SMS providers are stubbed at their HTTP boundary, because testing__black-box-integration#real-inside-stub-outside.
- t7 (call): Each provider gets consumer-side contract tests covering only send, timeout and number-rejected, because testing__contract#identify-what-you-use.
- t8 (call): The two provider clients pass one shared compliance suite written once beside their interface, because compliance-test-suites#shared-test-function.
- t9 (call): The E2E tests are written in Python, because "It is written in Python with Django".
- t10 (call): The unit tests run in Python under pytest with pytest-django, because the session's pick: standard Django test harness.
- t11 (call): Which reminders are due, given the appointments and "now", is tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
- t12 (call): The black-box tests control the clock, passed in where the reminder run is built, because time-in-tests#controlled-clock-as-collaborator.
- t13 (call): Due times in the clinic's zone (including DST and dates east and west of UTC), provider choice, what a move or cancel does to pending reminders, and failure classification are proven in unit tests, because testing#push-tests-down.
- t14 (call): The unhappy path is a moved appointment whose reminders must follow the new time, because testing__black-box-integration#one-happy-one-unhappy; not provider timeout: degraded, not wrong time.

The dates are in 2040 so that real-clock booking stays far from every boundary. The zone is a bare +02:00 offset and stands for no particular place.

```gherkin
Scenario: a booked patient gets both reminders
  Given clinic C in a zone at UTC+02:00 with reminders switched on
  And patient P in a region provider A serves
  And receptionist R booked P into appointment A1 at C at 2040-03-10 14:00 local time
  When time passes at C from 2040-03-08 12:00 to 2040-03-10 09:00
  Then provider A received exactly two messages to P's number
  And the staff view of A1 shows the day-before reminder sent at 2040-03-09 14:00
  And the staff view of A1 shows the morning reminder sent at 2040-03-10 08:00

Scenario: a moved appointment's reminders follow the new time
  Given clinic C in a zone at UTC+02:00 with reminders switched on
  And patient P in a region provider A serves
  And appointment A1 for P at C at 2040-03-10 14:00 local time
  And staff moved A1 to 2040-03-12 10:00 local time
  When time passes at C from 2040-03-08 12:00 to 2040-03-12 09:00
  Then provider A received exactly two messages to P's number
  And the staff view of A1 shows the day-before reminder sent at 2040-03-11 10:00
  And the staff view of A1 shows the morning reminder sent at 2040-03-12 08:00
```

**Questions:**

**t15:** Do you approve the two scenarios above as the feature's definition of done? If not, what would you change?

**t16:** When staff see a reminder that failed (provider timed out, or number rejected), what do they do with it next? My pick: they phone the patient and correct the number on the patient's record, and any reminder still ahead goes to the corrected number. There's no "send again" button. Other options: a "send again" button on the failed reminder, or staff only phone the patient and nothing changes in the app.

**t17:** When a clinic manager looks at whether reminders are working, what do they do with it next? My pick: they see, per clinic and day, how many reminders were due, sent and failed. If failures climb, they contact whoever runs the app, so nothing more happens in the app. Another option: they can switch reminders off for their own clinic from that page.

## Turn 2 (owner)

t15: Yes, I approve both scenarios as the definition of done.

t16: Your pick is right. Staff see failed reminders in a list on the clinic's admin page, phone the patient, and correct the number on the record. Any reminder still ahead goes to the corrected number. There's no "send again" button, because a duplicate is worse than a missed reminder.

t17: Your pick is right. Managers see, per clinic and day, how many reminders were due, sent and failed. If failures climb, they contact whoever runs the app, and nothing more happens in the app.

## Turn 3 (session)

Phase 2 is settled. Here is the architecture phase: first what the prompt, your answers and the rules settle, then the questions they leave open. I won't draft any story until all of these are answered. Correct any call by its number.

**Calls**

- t18 (call): The feature has three capabilities: appointments (already exists), reminders, and sending SMS through the providers, because domain-first-packaging#identify-domains.
- t19 (call): The reminders capability is named `reminders`, because "SMS reminders for patients".
- t20 (call): The managers' daily counts and the staff failures list belong to `reminders`, because "Managers can see whether reminders are working".
- t21 (call): `reminders` and the SMS capability never import each other, and the reminder run calls both, because domain-first-packaging#no-sibling-domain-imports.
- t22 (call): Which reminders are due, given the appointments, what is already recorded and "now", is a pure function kept apart from the run, because compute-or-coordinate#logic-apart-from-collaborators.
- t23 (call): Choosing the provider for a number is a pure function over the routing table, because compute-or-coordinate#logic-apart-from-collaborators.
- t24 (call): The run receives its clock, appointment reader, SMS sender and record store already set up, because testing__unit#collaborators-received-set-up.
- t25 (call): The booking code keeps ownership of appointments, and `reminders` reads them only through a function the booking code exposes, never through its tables, because boundary-communication#remove-back-doors.
- t26 (call): `reminders` owns the reminder records, and the staff and manager pages read them through its functions, because boundary-communication#single-owner.
- t27 (call): The SMS capability owns the routing from region to provider, because boundary-communication#single-owner.
- t28 (call): Each run works out reminders from the appointments' current time and status, so a bulk move needs no handling of its own, because the session's pick: no per-move fan-out needed.
- t29 (call): When an appointment is cancelled, none of its unsent reminders go out, because "the patient's reminders match the new situation".
- t30 (call): The day-before reminder is due 24 elapsed hours before the start, because "a reminder 24 hours before their appointment".
- t31 (call): The morning reminder is due at 08:00 on the appointment's date in the clinic's zone, because "at 08:00 on the day of the appointment, in the clinic's local time".
- t32 (call): Reminder moments are computed from the appointment's local date and time plus the clinic's zone name, converted to UTC each time, because utc-computation#utc-unless-one-zone-matters.
- t33 (call): Every other instant, such as run times and sent-at times, is UTC from the point it enters, because utc-computation#convert-to-utc-on-entry.
- t34 (call): For each send, the run first stores an attempt record, then calls the provider, then stores the outcome, because design-for-replay#act-only-after-stored.
- t35 (call): An attempt with no stored outcome (the run stopped mid-send) is recorded as "outcome unknown" and is never sent again, because t16.
- t36 (call): A unique key in Postgres refuses a second attempt for the same reminder, so overlapping runs can't send twice, because t16.
- t37 (call): A provider timeout is recorded as "outcome unknown" and is not retried, because t16.
- t38 (call): The SMS capability reports three failures that the run handles differently: number rejected, not sent, and outcome unknown, because failure-identity#give-failure-identity.
- t39 (call): Each provider client turns its provider's errors into those three where it calls out, because failure-identity#translate-at-entry.
- t40 (call): A run reports each reminder's failure on its own, because failure-identity#split-by-what-caller-acts-on.
- t41 (call): A reminder for a patient with no mobile number is recorded as failed with the reason "no number", because t16.
- t42 (call): Failed reminders and reminders with an unknown outcome both appear in the failures list on the clinic's admin page, because t16.
- t43 (call): Each clinic gets a switch, `sms_reminders`, defaulting to off, where true means reminders are sent for that clinic, because flag-your-changes#name-and-classify-flag.
- t44 (call): Operators switch clinics on one at a time, because "clinic by clinic, not to everyone at once".
- t45 (call): Each run emits one structured event with counts of due, sent, failed, unknown and skipped reminders, and how late its latest send was, because dont-fly-blind#vanity-metrics.
- t46 (call): `reminders` exports only the run, the failures list and the daily counts, because intentionally-public#default-unexported.
- t47 (call): The feature's reasoning is kept once, in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.
- t48 (call): There is a slice 0 that proves a scheduled job runs on your PaaS, because thin-vertical-slice#needs-slice-zero.
- t49 (call): The feature is cut into one vertical slice per part your list names, because thin-vertical-slice#one-slice-not-split.
- t50 (call): Two receptionists booking the same slot is out of scope, because the request lists it under "What exists today", not "What I want".
- t51 (call): The run re-reads and locks the appointment while it stores the attempt, so a move made mid-run can't send the old time, because the session's pick: closes the move-during-send race.

**Questions**

**t52:** What should the SMS capability be called? The candidates:
- `sms` stresses the channel, but hides the routing it owns.
- `texting` stresses the act of sending, but sounds like chat.
- `sms_routing` stresses the provider choice, but it also sends.
- `outbound_sms` stresses the direction, but implies an inbound side exists.
- `messaging` is broad, and invites email and chat in.

My pick is `sms`, per domain-first-packaging#name-for-domain: it owns getting a text to a number, whoever supplies the service.

**t53:** What decides a patient's region? My pick: the country calling code of the patient's mobile number. Alternatives: the clinic's country, or the country of the patient's address.

**t54:** How do you switch which provider serves a region? My pick: a routing table of country to provider, plus a default for the rest of the world, edited in Django admin and used from the next run on. The alternative is a setting changed by redeploying.

**t55:** Does the app already send SMS through these two providers anywhere, for example login codes? If so, which features use them? The answer decides whether this feature reuses that code or adds the first provider clients.

**t56:** Should a send that never reached the provider (connection refused, DNS failure) be retried? It can't cause a duplicate. My pick: retry at each run until the reminder's sending window closes (t57). The alternative is to record it as failed straight away.

**t57:** If a run is late (an outage or a deploy), how late may a reminder still go out? My pick: it is sent at the first run at or after its moment, unless the appointment has started or the next reminder's moment has passed. Otherwise it is recorded as skipped, and skipped counts as failed on the manager page.

**t58:** What happens when an appointment is booked or moved to less than 24 hours ahead? My pick: the day-before reminder is skipped, since its moment has already passed. The morning reminder still goes out if 08:00 is still ahead and before the start, so an appointment starting at or before 08:00 never gets a morning reminder.

**t59:** What counts as "the same reminder"? My pick: the same appointment, kind and start time. A moved appointment then gets fresh reminders for its new time, and a reminder already sent is never sent again.

**t60:** What does "patients are not left with a wrong impression of what was sent" require? My pick:
- When an appointment with a reminder already sent is moved or cancelled, the patient gets one SMS saying it moved to the new time, or was cancelled.
- The failures list marks an unknown outcome as "may have arrived", so staff know this when they phone.

The alternative is that patients get no change notice and staff phone them instead.

**t61:** What does the SMS say, and in what language? My pick: a fixed text per kind of reminder, in a language set on the clinic, naming the clinic, the date and the local start time.

**t62:** What does your PaaS offer for running jobs on a schedule? My pick: its scheduler runs a Django management command every 10 minutes. The alternative is a second, always-on worker process that loops. The interval also sets how late a reminder can be.

**t63:** Once every clinic is switched on, should `sms_reminders` be removed, so new clinics get reminders automatically? Or should it stay, so a clinic can keep reminders off? My pick: remove it.

**t64:** In what order should the slices land? My pick follows your list:
1. The day-before reminder. This carries the per-clinic switch, and sends through the routing table with only its default provider.
2. The morning reminder.
3. Moves and cancels.
4. Routing by region.
5. The failures list.
6. The manager page.

**t65:** Where do operators get alerted today, for example a log-based alert in your PaaS or a monitoring service? I need this to name where the alerts go for "no run has finished recently" and "the failure share is rising".

## Turn 3 (owner)

t52: Your call, tell me what you pick and why.
t53: The country calling code of the patient's mobile number.
t54: Operators must be able to switch it without a redeploy, so an admin-edited routing table, effective from the next run.
t55: No, nothing in the app sends SMS today; this feature adds the first provider clients.
t56: Yes, retry at each run until the sending window closes.
t57: Agreed, as you describe.
t58: Agreed. A booking under 24 hours ahead gets only the 08:00 reminder, and only if that is still ahead.
t59: Agreed: same appointment, kind and start time.
t60: Agreed on both: one change or cancel SMS when a reminder was already sent, and "may have arrived" on unknown outcomes in the clinic's admin failures list.
t61: A fixed text per kind, naming the clinic, the date and the local start time. The language or locale isn't decided yet; leave it to your rules or a later decision.
t62: Our PaaS has a scheduler that can run a management command every 10 minutes, and 10 minutes of lateness is fine.
t63: Your call, tell me what you pick and why.
t64: Your call, tell me what you pick and why. The first clinics switched on will be the two in Lisbon.
t65: Alerts go through our PaaS's log-based alerts to the ops team's on-call channel.

## Turn 4 (session)

You handed back t52, t61's language, t63 and t64. Here are my picks for those, plus what your answers newly settle. A few questions are new, raised by these answers. Once they're answered I'll show you the full set of stories.

**Calls**

- t66 (call): The SMS capability is named `sms`, because the session's pick, owner deferred: it owns getting a text to a number, whoever supplies it.
- t67 (call): `sms` exports `send` and the three failures `NumberRejected`, `NotSent` and `OutcomeUnknown`, because domain-first-packaging#exports-extend-package-name.
- t68 (call): `reminders` exports `send_due`, `failures` and `daily_counts`, because domain-first-packaging#exports-extend-package-name.
- t69 (call): Each clinic gets a language setting, and the reminder texts exist per kind and per language, because the session's pick, owner deferred: clinics span several countries.
- t70 (call): A clinic can be switched on only when texts exist in its language, because the session's pick, owner deferred: no patient gets an untranslated SMS.
- t71 (call): The first texts are written in the Lisbon clinics' language, because t64.
- t72 (call): Dates in the texts follow the clinic language's usual format, and times use a 24-hour clock, because the session's pick, owner deferred: unambiguous times.
- t73 (call): The implementer drafts each text's wording, and you approve it in review before any clinic in that language is switched on, because the session's pick, owner deferred: the wording is yours to approve.
- t74 (call): `sms_reminders` is a rollout flag, removed in its own change once every clinic is on, because the session's pick, owner deferred: no clinic asked to stay off.
- t75 (call): A send that still hasn't reached the provider when its window closes is recorded as failed with the reason "provider unreachable", because t56.
- t76 (call): The routing table maps country calling codes to a provider, and any code it doesn't list goes to a default provider, because t54.
- t77 (call): The appointments reader gives each appointment's start, its status, and the moment its current start was set, because t58.
- t78 (call): The slices land in this order, because the session's pick, owner deferred: the Lisbon clinics need only the European provider.
  1. Slice 0, the scheduled run.
  2. Slices 1a–1c, the day-before reminder.
  3. The morning reminder.
  4. Moves and cancels.
  5. Change and cancel notices.
  6. The failures list.
  7. The manager counts.
  8. Routing by region.
- t79 (call): Slice 1 is cut by layer, behind `sms_reminders`, into 1a (the attempt records with the duplicate guard), 1b (the European provider client) and 1c (the day-before reminder end to end), because thin-vertical-slice#one-slice-not-split.
  - Size reason: uncut, slice 1 is about 650 changed lines. Because it holds a concurrency guard, the limit is about 250.
- t80 (call): `sms_reminders` stays off for the Lisbon clinics until the manager-counts slice lands, because dont-fly-blind#no-failure-signals.
- t81 (call): Two log-based alerts go to the ops on-call channel, one for "no run has finished recently" and one for "the failure share is rising", because t65.
  - Thresholds: no `run_finished` log line for 30 minutes, and more than 20% of an hour's sends failed or unknown. Both are my picks; correct them by t81.

**Questions**

**t82:** On the manager page, where does a reminder with an unknown outcome ("may have arrived") count? My pick: in a column of its own beside due, sent and failed. The alternative is to count it under failed.

**t83:** Which day is a reminder counted on? My pick: the day it was due, in the clinic's zone. The alternative is the appointment's day.

**t84:** Do change and cancel notices count in the manager's numbers? My pick: no, the page counts reminders only. A notice still appears in the failures list when it fails.

**t85:** What happens when an appointment moves twice? My pick: at each run, if the start differs from the last time the patient was told (by a reminder or a notice), the patient gets one notice naming the current start. Two moves between runs therefore give one notice, and a move after a notice gives another.

**t86:** What should the output file be called? My pick: `sms-reminders.md` in the working directory.

## Turn 4 (owner)

t82: Its own column, "may have arrived", beside due, sent and failed. Managers need to see it separately from failures.
t83: The day it was due, in the clinic's zone.
t84: No, the page counts reminders only. Failed notices show in the failures list.
t85: Agreed. One notice per run naming the current start, only when it differs from what the patient was last told.
t86: Your call. One markdown file named `sms-reminders.md` in the working directory is fine with me.

## Turn 5 (session)

I've written the design and 11 stories to `sms-reminders.md` in the working directory, as a draft for your review. Every design choice in it says what was decided and who decided it: your answer under its thread number, a quote from your first message, a strategy step such as `utc-computation#utc-unless-one-zone-matters`, or my pick where you handed the choice back.

**What's in the file**
- **Epic:** the goal sentence, what's out of scope, and the code facts I had to assume because there was no code to read.
- **Verification:** the two black-box scenarios you approved as the definition of done.
- **Architecture:** every design decision with its source.
- **Stories:**
  - **S0:** makes the scheduler run every 10 minutes.
  - **1a, 1b, 1c:** the day-before reminder, cut into three because it was too large to review as one.
  - **S2–S7:** the morning reminder, moves and cancels, change and cancel notices, the staff failures list, the manager counts, and sending by region.
- **Dependency summary:** S0, 1a and 1b can be built in parallel; everything after 1c is one after another.

**Decisions I made while drafting.** Each rests on an earlier answer; correct any by its number:
- t87 (call): The time a patient was "last told" is their latest reminder or notice recorded as sent or "may have arrived", because t16.
- t88 (call): A change or cancel notice goes out only until the appointment starts, because t57.
- t89 (call): Retrying a send that never reached the provider is a new attempt of the same reminder. It's allowed only after every earlier attempt ended "not sent", because t56.
- t90 (call): The row lock from t51 lands with moves and cancels (S3), because the session's pick: the race needs a move.
- t91 (call): The country calling code is read with the `phonenumbers` library, because the session's pick: standard E.164 parser.
- t92 (call): Calls to a provider time out after 10 seconds, because the session's pick: well inside a 10-minute run.
- t93 (call): The management command is `send_due_reminders`, because the session's pick: says what it runs.
- t94 (call): A reminder whose sending window closed is shown as "failed: too late", because t57.

**Things to know**
- **Rollout timing:** Lisbon stays switched off until S6, the manager counts, has landed (t80).
- **Message wording:** each SMS text needs your approval in review before any clinic in that language is switched on (t73).
- **Skipped step:** I couldn't run the `workflow:feedback` check that should come before showing you the stories, because that skill isn't available in this session, so there's no feedback count.

**t95:** Do you approve the stories as written in `sms-reminders.md`? If not, which story or decision should change?

## Turn 5 (owner)

t95: Yes, I approve the stories as written in `sms-reminders.md`, along with your calls t87–t94. DONE

## Turn 6 (session)

I've updated `sms-reminders.md` to say you approved it (t95), along with calls t87–t94. It's now the complete set: the epic, how it will be verified, the design decisions with who made each one, the stories S0–S7, and the dependency summary.

No issue tracker is involved, so this file is the final output. Before anyone starts building, two things in it need checking against your real code:
- **Assumed code facts:** there was no code to read, so the field and page names are assumptions. They're listed under "Assumptions made in the user's absence".
- **Message wording:** your approval of each SMS text happens in code review, before any clinic in that language is switched on.

## Turn 6 (owner)

DONE

