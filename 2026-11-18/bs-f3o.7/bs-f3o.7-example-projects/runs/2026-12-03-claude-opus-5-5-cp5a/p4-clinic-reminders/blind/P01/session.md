# Session P01

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory has no code in it: there is no `manage.py` and no Django project, so nothing can be read there. Until you point me at the code, I'll treat code facts as questions for you.

This is phase 1 of 5, **Goal**. Four questions:

**t1:** Who is the main actor, and what is the single reason they want this? Here are the options I see:
- (a) "As a clinic owner, I need each patient sent an SMS reminder before their appointment, so that fewer patients miss their appointments."
- (b) The same sentence with the patient as the actor, so that they don't forget an appointment.
- (c) The same sentence with the receptionist as the actor, so that they spend less time phoning patients.

I'd pick (a), because your request says owners are the ones asking. But "fewer no-shows" is my guess at the reason, not your words. Which actor is it, and what is the reason in your words? If two reasons are left, I'll keep one here and the other becomes a separate feature.

The other items on your list, such as the provider per region, the manager view and the clinic-by-clinic rollout, read to me as checks on that capability or as later stories. Phase 4 (Skeleton) and phase 5 (Slices) will sort them. This question doesn't decide that.

**t2:** Here are some out-of-scope lines to strike or keep. None of them settles how the system is built.
- Patients replying by SMS to confirm or cancel (two-way SMS).
- Channels other than SMS, such as email, push notifications or voice calls.
- Clinics writing or editing the reminder wording themselves.
- Reminders for anything other than a booked appointment, such as recalls or marketing.

Which do you keep, and is anything missing?

**t3:** This is the exit test. In one sentence, what is true after this ships that is not true today?

**t4:** Where is the codebase? It isn't in this working directory. If you can give me a path, I'll read the models for appointments, clinics, time zones and patient phone numbers, plus the booking and bulk-move entry points, before I ask anything the code could answer. If there's no code to share, say so, and I'll ask about those facts directly.

## Turn 1 (owner)

t1: (a), clinic owner. The reason in my words: fewer patients miss their appointments, so slots aren't wasted.

t2: Keep all four out of scope. Also add: reminders for appointments booked less than 24 hours ahead get only the 08:00 reminder (if still ahead). That is in scope, not out.

t3: Patients at the two Lisbon clinics get their 24-hour and 08:00 reminders by SMS, once each, matching their current appointment.

t4: There's no code to share. Ask me those facts directly.

## Turn 2 (session)

That settles the Goal:

> As a clinic owner, I need each patient sent an SMS reminder before their appointment, so that fewer patients miss their appointments and slots aren't wasted.

There are five out-of-scope lines: the four from t2, and **t2's new rule, which is in scope.** An appointment booked less than 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead. The exit test is t3.

This work builds code, so the architecture phase will run after this one. **Phase 2, Verification**, comes next. Here are the decisions the rules settle:

- t5 (call): The black-box tests are written in Python, because "It is written in Python with Django and Postgres".
- t6 (call): The black-box tests drive the app through its HTTP pages, the ones receptionists use, because testing__black-box-integration#enter-through-public-interface.
- t7 (call): Postgres and whatever runs the reminders run for real in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): Both SMS providers are stubbed at their HTTP APIs in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): Each provider gets consumer-side contract tests covering only the calls and responses we use, because testing__contract#identify-what-you-use.
- t10 (call): A provider that publishes an API spec has those contract tests checked against it, because testing__contract#validate-against-artifact.
- t11 (call): Both provider adapters pass one shared compliance suite for the sending interface, because compliance-test-suites#two-implementations-one-contract.
- t12 (call): The rule for which reminders are due is unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
- t13 (call): The black-box happy path moves a test-controlled clock forward through the reminder times, because time-in-tests#how-tests-get-times; not old fixed data: reminders unfold over time.
- t14 (call): That clock is passed in where the test builds the reminder run, and the shipped app reads no time setting, because time-in-tests#controlled-clock-as-collaborator.
- t15 (call): Unit tests run with pytest and pytest-django, because the session's pick: parametrize fits example tables.
- t16 (call): The feature gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.

I can't show you the happy-path draft yet. It has to say when a reminder counts as on time, and only you can decide that. Questions:

**t17:** How late may a reminder go out and still count as on time? (a) up to 5 minutes, (b) up to 15 minutes, (c) up to 1 hour. I'd pick (b), because a run every few minutes on a single web process is cheap.

**t18:** Which failure is the one unhappy black-box scenario? Here are the top two by harm:
- (a) **An appointment moved after it was booked still gets a reminder for its old time.** This is a wrong result that can't be undone, since an SMS can't be recalled. The patient comes at the wrong time, so the slot is wasted, which is the opposite of the goal.
- (b) **A provider times out, and the patient ends up with the reminder twice, or with none while staff believe it went.** This is also a wrong result, but usually less harmful than (a).

I'd pick (a).

**t19:** In your item 6, "patients are not left with a wrong impression of what was sent", what is the wrong impression? (a) getting the same reminder twice after a timeout and resend; (b) holding a reminder with an old time after the appointment moved; (c) both. I'd pick (c).

**t20:** If an appointment is moved or cancelled after a reminder for it has already gone out, what does the patient get? (a) a short SMS with the new time, or saying it's cancelled; (b) nothing, staff phone them; (c) nothing, and the next reminder carries the new time. I'd pick (a). If you choose it, it may become its own story.

**t21:** What does the **patient** do next with **the reminder SMS**? My guess is that they turn up, or phone the clinic if they can't. That would mean the SMS shows the clinic's name, the date, the local time and the clinic's phone number. What do they do, and what must the SMS show for that?

**t22:** Which language is the SMS in? (a) one language per clinic, set on the clinic; (b) the patient's own language; (c) one language for everyone. I'd pick (a).

**t23:** What does the **receptionist** do next with **a reminder that failed** because the number was rejected or the provider timed out? My guess is that they phone the patient and correct the number, and the reminder is sent again if it's still ahead of the appointment. What do they do?

**t24:** What does the **manager** do next with **the view of whether reminders are working**? My guess is that they look at each clinic's counts of reminders sent, failed and waiting over the last 7 days, and when failures rise they ask staff to fix numbers or contact you. What do they do, and what must they see to do it?

These are code facts, which you said to ask directly:

**t25:** Does a clinic record its time zone today? If it does, as what: an IANA name such as `Europe/Lisbon`, a UTC offset, or only a country?

**t26:** How are appointment times stored: as a UTC instant, or as local date and time plus the clinic's zone?

**t27:** Where is a patient's mobile number kept, in what format (international `+351…` or local), and can it be missing?

**t28:** How do staff move many appointments when a doctor is ill? Is it one form that moves a doctor's whole day, or many single moves one after another?

## Turn 2 (owner)

t17: (b), up to 15 minutes late still counts as on time.

t18: (a), an appointment moved after booking still gets a reminder for its old time.

t19: (c), both. Remember that a duplicate is worse than a missed one, so after a timeout, err on the side of not resending.

t20: (a), a short SMS with the new time, or saying the appointment is cancelled.

t21: They turn up, or phone the clinic if they can't come. The SMS shows the clinic's name, the date, the local time and the clinic's phone number.

t22: (a), one language per clinic, set on the clinic. Which languages each clinic uses is not decided yet.

t23: They see it in a list of failed reminders on the clinic's admin page. They phone the patient and correct the number. The reminder is then sent again only if it is still ahead of the appointment.

t24: For each clinic and each day, they look at how many reminders were due, sent and failed. When failures rise, they ask that clinic's staff to fix numbers, or they contact us.

t25: Yes. Each clinic has one time zone, set on the clinic, stored as an IANA name such as `Europe/Lisbon`.

t26: As a UTC instant (Django with USE_TZ on). Bookings are entered in the clinic's local time and converted.

t27: On the patient record, as free text. Most numbers are international (`+351…`), but some older ones are local. It can be missing.

t28: One bulk form. Staff pick the doctor and the day, and move all of those appointments to another doctor or date in a single save.

## Turn 3 (session)

I have the answers to t17 to t28. Phase 2 needs a few more things: your approval of the happy path, the facts the unhappy path depends on, and the next-step question for a new kind of output.

**t29:** Do you approve this happy-path draft? It covers the reminder rules, the 15-minute window (t17), the SMS contents (t21) and the Europe provider.

```gherkin
Scenario: a patient booked at a Lisbon clinic gets both reminders, each once and on time
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And patient P with mobile number "+351 912 345 678"
  And the receptionist has booked P at C for 2027-03-10 at 14:00
  When the time passes to 2027-03-10 at 14:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-09 14:00 and 14:15 Lisbon time
  And that reminder names "Clinic One", 2027-03-10, 14:00 and "+351 210 000 001"
  And the Europe provider received one 08:00 reminder to "+351 912 345 678" between 2027-03-10 08:00 and 08:15 Lisbon time
  And that reminder names "Clinic One", 2027-03-10, 14:00 and "+351 210 000 001"
  And no other message was sent to "+351 912 345 678"
  And the rest-of-world provider received no message
```

The scenario checks what the SMS contains but not its wording, because the language is still open (t22).

**t30:** Which language do the two Lisbon clinics' SMS use, and who writes the wording of each kind of message: the 24-hour reminder, the 08:00 reminder, the moved message and the cancelled message? Options: (a) you give me the texts now; (b) a developer drafts them and you approve them before rollout; (c) left open, so each story checks content but not wording. I'd pick (b).

**t31:** t20 added a new output, **the moved or cancelled SMS**. What does the **patient** do next with it? My guess is the same as with a reminder: they turn up at the new time or phone the clinic. That would mean the moved message shows the clinic's name, the new date, the new local time and the clinic's phone number, and the cancelled one shows the clinic's name, the cancelled date and time, and the phone number. What do they do, and what must each message show?

The unhappy path is the move (t18). I need two code facts before I can draft it:

**t32:** Besides the bulk form, can a receptionist move a single appointment, for example by editing it on a page? If so, which page?

**t33:** When the bulk form moves a doctor's day to another date, does each appointment keep its time of day? Or do staff choose new times, or do the appointments fill the new day in order?

## Turn 3 (owner)

t29: Yes, approved.

t30: The language isn't decided yet; leave it to the session's rules or a later decision. Wording: (b), a developer drafts each text and I approve it before rollout.

t31: Yes, same as a reminder: they turn up at the new time or phone the clinic. The moved message shows the clinic's name, the new date, the new local time and the clinic's phone number. The cancelled message shows the clinic's name, the cancelled date and time, and the phone number.

t32: Yes. A receptionist can edit a single appointment on its appointment edit page and change the date, time or doctor there, or cancel it.

t33: Each appointment keeps its time of day on the new date. Staff don't choose new times in the bulk form.

## Turn 4 (session)

## Phase 2 continued: the unhappy path

You answered t32 and t33, so here is the draft:

**t88** (asked below) covers it.

## Phase 3, Architecture

These are the decisions the rules, your request and your answers settle. Correct any of them by its number.

**Language and wording**
- t34 (call): Each clinic has a language setting for its SMS, with no default value, because the session's pick, owner deferred (t30).
- t35 (call): Reminders can't be turned on for a clinic until its language is set, because the session's pick, owner deferred (t30).

**Capabilities and who owns what**
- t36 (call): The feature adds a capability that decides which SMS each patient is due about their appointment and records each one, because domain-first-packaging#identify-domains.
- t37 (call): The feature adds a capability that sends one SMS through the provider for its number, because domain-first-packaging#identify-domains.
- t38 (call): Appointments, clinics and patients stay in the existing booking code, and the new capabilities read them only through functions that code exposes, because boundary-communication#remove-back-doors.
- t39 (call): The booking code owns each appointment's time and status, and t36's capability only reads them, because boundary-communication#single-owner.
- t40 (call): t36's capability owns the message records, and the staff list and the manager counts read them through it, because boundary-communication#single-owner.
- t41 (call): t37's capability owns which provider serves which number, because boundary-communication#single-owner.
- t42 (call): The run that reads appointments, decides, sends and records sits in a coordinating module that imports both capabilities, and neither capability imports the other, because domain-first-packaging#no-sibling-domain-imports.

**Logic kept apart from outside calls**
- t43 (call): Which messages are due is decided by one pure function of the appointments, the past message events, the clinic settings and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t44 (call): Choosing the provider for a number, and writing a message's text, are pure functions too, because compute-or-coordinate#logic-apart-from-collaborators.
- t45 (call): The run is handed its clock, appointment reader, message store and sender already set up, because testing__unit#collaborators-received-set-up.
- t46 (call): Provider API types stay inside each provider's adapter, because domain-first-packaging#wrap-external-at-boundary.
- t47 (call): Each adapter turns its provider's failures into failure types of our own, which the run tells apart, because failure-identity#translate-at-entry.

**What happens if a run stops part way**
- t48 (call): The run stores a "message due" event before anything sends that message, because design-for-replay#act-only-after-stored.
- t49 (call): Before calling the provider, the sender stores a "send started" event for the due message, because design-for-replay#outside-effect-once-per-event.
- t50 (call): After the call, the sender stores the provider's answer as an event, because design-for-replay#outside-effect-once-per-event.
- t51 (call): If a run stops after "send started" with no answer stored, the message is recorded as "not known" and is never sent again, because t19.
- t52 (call): A "message due" event is unique for each appointment, message kind and appointment time, and a Postgres constraint enforces that, because "A patient never gets the same reminder twice".
- t53 (call): A reminder for an appointment's new time counts as a new reminder, not a repeat, because "the patient's reminders match the new situation".
- t54 (call): The staff list and the manager counts read a message-status table that only a projector over the events writes, because design-for-replay#state-only-from-projectors.
- t55 (call): The events, the projector and its checkpoint all live in the app's Postgres, with no message broker, because design-for-replay.md, Small systems too.
- t56 (call): Sending an SMS is the only change the feature makes in a provider's system, because "Reminders go out through the right provider".

**Time**
- t57 (call): The 08:00 reminder is worked out in the clinic's own time zone, because "at 08:00 on the day of the appointment, in the clinic's local time".
- t58 (call): That zone is the IANA name already set on each clinic, because t25.
- t59 (call): An appointment's start is kept as local date and time plus the clinic's zone, not as a UTC instant, because utc-computation#utc-unless-one-zone-matters.
- t60 (call): The 24-hour reminder is due 24 elapsed hours before the start, because "a reminder 24 hours before their appointment".
- t61 (call): Unit tests of the due rule use one clinic zone east of UTC and one west of it, at moments that fall on different dates in the two zones, because utc-computation#test-east-and-west.

t59 changes how booking stores times today (t26), so it becomes its own story in the booking code, separate from the reminder stories.

**Running in the background, slicing and rollout**
- t62 (call): A new worker process on the PaaS runs the reminder run once a minute, because the session's pick: no broker, fits the 15-minute window.
- t63 (call): A slice 0 wires up that worker and does nothing else, because thin-vertical-slice#needs-slice-zero.
- t64 (call): The feature is cut into parts, each its own vertical slice, because thin-vertical-slice#one-slice-not-split.
- t65 (call): Each story ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t66 (call): No story mixes reorganising code with new behaviour, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t67 (call): Reminders have an on/off switch on each clinic, off by default, because "We roll this out clinic by clinic".
- t68 (call): The switch is turned on first for the two Lisbon clinics, because t3.
- t69 (call): The manager's "failed" count includes messages that were due but never went out, so a stopped worker shows up as failures, because dont-fly-blind#vanity-metrics.
- t70 (call): An operator alert fires when the worker stops completing runs, because dont-fly-blind#no-failure-signals.
- t71 (call): Only the run, the failed-message list and the daily counts are public in t36's capability, because intentionally-public#default-unexported.
- t72 (call): The reasoning behind these decisions, such as "a duplicate is worse than a missed one", is written once, in this file's design section, because say-it-once#feature-reasoning-in-design-doc.

**Questions**

**t73:** What should t36's capability be called? It owns all four kinds of message, not only reminders.
- `reminders`: names the main use, but the moved and cancelled messages aren't reminders.
- `appointment_notices`: every message is about an appointment, and the name covers all four kinds. "Notice" can sound formal.
- `patient_messages`: names who receives them, but suggests any message to a patient, including the out-of-scope marketing and two-way messages.
- `appointment_texts`: covers all four kinds, but ties the domain to SMS.
- `nudges`: friendly, but sounds like marketing.

I recommend `appointment_notices`, per domain-first-packaging#name-for-domain. Which do you pick?

**t74:** What should t37's capability be called?
- `sms`: says exactly what it does.
- `outbound_sms`: also says no inbound, which matches the out-of-scope line, but is longer.
- `texting`: informal.
- `sms_routing`: stresses picking the provider, but suggests it doesn't send.
- `sms_gateway`: a technical role, which identify-domains warns against.

I recommend `sms`. Which do you pick?

**t75:** Where does the manager's daily view (t24) live? (a) in t36's capability, which owns the records it counts; (b) in a separate reporting capability that reads through t36's capability. I'd pick (a).

**t76:** What decides a patient's region, and so their provider? (a) the country code of the patient's number, with a list of countries for each provider and one provider as the default for every country not listed; (b) the clinic's country. I'd pick (a).

**t77:** What happens with a local number that has no `+country` prefix, and with a missing one? (a) a local number is read with the clinic's country code, and a missing or unreadable number puts the message on the staff failed list as "no usable number"; (b) a local number is treated like a missing one. I'd pick (a).

**t78:** Who changes which provider serves a country, and how? (a) your own staff, in a table in the Django admin, taking effect at once; (b) a config value, changed by a deploy. I'd pick (a).

**t79:** Which provider failures are retried? (a) only a failure where the request never reached the provider, such as connection refused, is retried until the 15-minute window ends; a timeout or a provider server error is "not known" and isn't retried; a rejected number is final. (b) Nothing is retried. I'd pick (a).

**t80:** If a message's 15-minute window passes without it going out, for example because the worker was down, what happens? (a) it is skipped and counted as failed; (b) it is sent late as long as the appointment is still ahead. I'd pick (a), which matches your rule that late bookings get no 24-hour reminder.

**t81:** An appointment is moved or cancelled after a message about it ended up "not known". Does the patient get the moved or cancelled message? (a) yes, because they may have the old time; (b) no. I'd pick (a).

**t82:** Staff correct the number of a patient whose message is "not known". Is it sent again? (a) no, because they may already have it; (b) yes, if it's still ahead of the appointment. I'd pick (a).

**t83:** What appears on the staff failed list, and when does an entry leave it? My pick: rejected numbers, "not known", no usable number, and missed windows; an entry leaves the list when the appointment's start has passed, or when a later message for that appointment has been accepted by the provider. What should it hold, and when should an entry leave it?

**t84:** Who turns reminders on for a clinic, and does the switch stay once every clinic has it? (a) your own staff, in the Django admin, and the switch is removed once all clinics are on; (b) your own staff, and the switch stays so a clinic can be left off; (c) the clinic's owner, on their admin page, and the switch stays. I'd pick (b).

**t85:** Does the app send any SMS today, for example a booking confirmation? If so, through what code? The answer decides whether provider adapters already exist (earned-abstraction#search-before-implementing).

**t86:** Do clinics already record a phone number and a country?

**t87:** Do you approve this unhappy-path draft?

```gherkin
Scenario: an appointment moved before its reminders is reminded only at its new time
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And patient P with mobile number "+351 912 345 678"
  And appointment A for P at C on 2027-03-10 at 14:00, booked by the receptionist
  When the receptionist moves A to 2027-03-12 at 10:00 on its edit page
  And the time passes to 2027-03-12 at 10:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-11 10:00 and 10:15 Lisbon time
  And that reminder names 2027-03-12 and 10:00
  And the Europe provider received one 08:00 reminder to "+351 912 345 678" between 2027-03-12 08:00 and 08:15 Lisbon time
  And that reminder names 2027-03-12 and 10:00
  And no other message was sent to "+351 912 345 678"
```

The draft has no moved message, because no reminder had gone out before the move (t20).

## Turn 4 (owner)

t73: Your call, tell me what you pick and why.
t74: Your call, tell me what you pick and why.
t75: Your call, tell me what you pick and why.
t76: (a), the country code of the patient's number, with a default provider for countries not listed.
t77: (a). Read a local number with the clinic's country code. A missing or unreadable number goes on the failed list as "no usable number".
t78: (a). Our own staff change it in a table in the Django admin, and it takes effect at once.
t79: (a). Retry only when the request never reached the provider. A duplicate is worse than a missed reminder, so a timeout stays "not known".
t80: (a). Skip it and count it as failed.
t81: (a). Yes, send the moved or cancelled message.
t82: (a). No, don't send it again.
t83: Agreed, both what the list holds and when an entry leaves it.
t84: (b). Our own staff turn it on in the Django admin, and the switch stays.
t85: Yes. Booking confirmations go out today through the booking views, which call each provider's client directly.
t86: Yes. Each clinic already has a phone number and a country.
t87: Approved.

## Turn 5 (session)

I've taken t73 to t75 back from you and made the picks below. I made t71 conflict with t42, so I'm correcting it. Your answer to t85 also settles a few more things.

**Picks you handed back**
- t88 (call): t36's capability is called `appointment_notices`, because the session's pick, owner deferred (t73): it names all four message kinds without tying them to SMS.
- t89 (call): t37's capability is called `sms`, because the session's pick, owner deferred (t74): it says exactly what it does and names no vendor.
- t90 (call): The managers' daily counts live in `appointment_notices`, because the session's pick, owner deferred (t75): that capability owns the records being counted.

**Exports and failures**
- t91 (call): The main type `appointment_notices` exports is `appointment_notices.Due`, a message due to a patient, because domain-first-packaging#exports-extend-package-name; not `.Notice`: that repeats the package name.
- t92 (call): The sending interface is `sms.Sender`, because domain-first-packaging#exports-extend-package-name.
- t93 (call): `sms` gives its own failure type to each failure the run handles differently: a rejected number, a request that never reached the provider, and an unknown result, because failure-identity#give-failure-identity.
- t94 (call): This replaces t71: the run is public in the coordinating module from t42, not in `appointment_notices`, because domain-first-packaging#no-sibling-domain-imports.

**What already exists (t85, t86)**
- t95 (call): Booking confirmations keep sending the way they do today, untouched by this feature, because earned-abstraction#keep-duplication-under-three.
- t96 (call): The `sms` adapters wrap the existing provider clients, because t85.
- t97 (call): Phone numbers are parsed with the `phonenumbers` library, using the clinic's country (t86) for local numbers, because the session's pick: it handles local numbers by country.

**The clinic switch and the alert**
- t98 (call): The per-clinic switch is a long-lived setting, kept as a normal field on the clinic, because t84.
- t99 (call): The switch is called `sends_appointment_notices`, and true means the clinic's messages go out, because flag-your-changes#name-and-classify-flag.
- t100 (call): The run's tests cover one clinic with the switch on and one with it off, because flag-your-changes#wire-behind-flag-off.
- t101 (call): The operator alert fires after 5 minutes without a completed run, because the session's pick: a third of the window.
- t102 (call): You approve the texts a developer drafts before a clinic is switched on, because t30.

**The planned slices (t63, t64)**, for you to correct now if anything looks wrong:
- **Slice 0:** the worker runs once a minute, records that it ran, and the operator alert fires when it stops.
- **Slice 1, the walking skeleton:** the 24-hour reminder through the Europe provider. Then one slice each for the following parts:
  - the 08:00 reminder
  - reminders following single and bulk moves and cancellations
  - the moved and cancelled messages
  - the provider chosen by the number's country and switchable in the admin
  - the retry rules for provider failures
  - the staff failed list
  - resending after a corrected number
  - the managers' daily counts
  - appointment times kept as local time
  - a language required before a clinic is switched on

Two questions about who sees what are left before I draft:

**t103:** Is "manager" a role the app has today, and where do managers see the daily counts? (a) on a page in the app showing only the clinics they manage; (b) in the Django admin, for all clinics. I'd pick (a). If no manager role exists today, say so, because then some story has to create one.

**t104:** Who sees a clinic's failed list on its admin page? (a) any staff user of that clinic; (b) only that clinic's managers. I'd pick (a).

## Turn 5 (owner)

t103: There's no manager role in the app today, so a story has to create one. Go with (a): a page in the app showing only the clinics that manager manages.

t104: (a), any staff user of that clinic.

## Turn 6 (session)

The answer to t103 brings in one more decision, and the stories need a file to go in:

**t105:** Who makes a user the manager of a clinic? (a) your own staff, in the Django admin, the same way they handle providers (t78) and the clinic switch (t84); (b) the clinic's owner, from their admin page. I'd pick (a).

**t106:** What should the markdown file holding the design and the stories be called? I'd pick `sms-reminders.md` in the working directory.

Once you've answered both, I'll draft every story, run the handoff checklist, and show you the result before treating it as final.

## Turn 6 (owner)

t105: (a), our own staff assign clinic managers in the Django admin, same as providers and the clinic switch.

t106: One markdown file, `sms-reminders.md` in the working directory, is fine.

## Turn 7 (session)

Planning the stories turned up three decisions that only you can make. Your earlier answers don't cover them, and I won't draft stories that rest on open questions. First, the calls the drafting needs:

- t107 (call): A moved message goes out within 15 minutes of the move, the same window as a reminder, because t17.
- t108 (call): A moved or cancelled message whose 15-minute window passes unsent is skipped and counted as failed, because t80.
- t109 (call): If an appointment moves again after a moved message went out, the patient gets another moved message with the newest time, because t19.
- t110 (call): A message counts on the clinic's local date of its due time in the managers' daily counts, because utc-computation#utc-unless-one-zone-matters.

**t111:** Both reminders for an appointment were rejected. Staff correct the number at 09:00 on the appointment day. What is sent? (a) only the newest rejected message, here the 08:00 reminder; (b) every rejected message still ahead of the appointment, so here both; (c) none, because a reminder after its time reads oddly. I'd pick (a), because one message gives the patient the right time without doubling up.

**t112:** A message was listed as "no usable number" because the number was missing or couldn't be read. Staff then add or correct the number. Is the message sent, under the same rule as t111? (a) yes; (b) no, only rejected messages are resent. I'd pick (a), because the patient has received nothing, so nothing can be duplicated.

**t113:** In the managers' daily counts, where does a "not known" message go? (a) under failed, alongside rejected, no usable number and missed; (b) under sent; (c) in its own "not known" column. I'd pick (c), because it is neither confirmed nor known to have failed, and t24's three counts would hide it either way.

## Turn 7 (owner)

t111: (a), only the newest rejected message, so here the 08:00 reminder, and only if the appointment is still ahead.
t112: (a), yes, same rule as t111.
t113: (c), its own "not known" column.

## Turn 8 (session)

I've written the design and 13 stories to `sms-reminders.md` and marked the file as a draft until you review it. I haven't run the feedback step (workflow:feedback) that normally comes before showing stories, because it isn't available in this session, so I have no counts line for it.

Every design choice in the file sits in a table row saying what was decided and who decided it: your answer by thread number, the strategy step cited, or "session's pick" for my own technical choices. There are no assumptions and no open decisions. Which language each clinic's SMS uses is set by your staff before that clinic is switched on, which story 12 enforces.

One more decision came up while drafting:
- t114 (call): A message resent after a number is corrected goes out within 15 minutes of the correction, because t17.

**The stories:**
- **0:** the worker runs once a minute and an alert fires when it stops (slice 0).
- **1:** the 24-hour reminder (slice 1). Edge rows cover bookings made less than 24 hours ahead, the 15-minute lateness window and a daylight-saving change.
- **2:** the 08:00 reminder, with edge rows.
- **3:** reminders follow single moves, bulk moves and cancellations.
- **4:** the moved message.
- **5:** the cancelled message.
- **6:** the provider is chosen by the number's country, and your staff can switch it.
- **7:** a failed send is never sent twice.
- **8:** the staff failed list.
- **9:** a rejected message is resent after the number is corrected.
- **10:** the managers' daily counts, including creating the manager role.
- **11:** appointments are stored as clinic-local time.
- **12:** a clinic's language must be set before reminders can be turned on.

Lanes and serial work are in the dependency summary at the end of the file. The two Lisbon clinics can be switched on once story 3 lands.

Three things to look at while reviewing:
- **Story 11 widens the scope.** It changes how booking stores appointment times today (t26), because the time-zone rule (t59) requires keeping times as local time plus zone. It has nothing to do with reminders and blocks nothing. If you'd rather leave booking alone, reply with "t59: …" and I'll remove the story and the design row.
- **The patient never learns the doctor changed.** When an appointment only moves to another doctor at the same time, no moved message goes out (story 4). That's because your moved message (t31) shows clinic, date, time and phone, but not the doctor.
- **Clinics outside Europe wait for story 6.** Until it lands, every message goes through the Europe provider.

**t115:** Do you approve the stories in `sms-reminders.md` as written, or what should change?

## Turn 8 (owner)

t115: Approved as written. Keep story 11, and no moved message when only the doctor changes is fine. DONE

## Turn 9 (session)

`sms-reminders.md` is now marked approved (t115), and nothing else in it changed. It records that you're keeping story 11 and that changing only the doctor sends no moved message.

The file holds the design and all 13 stories, numbered 0 to 12. Each design choice says who made it: your answer by thread number, a strategy step, or my own pick. Work starts with story 0, the worker that runs every minute, then story 1, the 24-hour reminder.

## Turn 9 (owner)

DONE

