# SMS reminders for patients

Status: approved by the owner as written (t115). Story 11 is kept, and no moved message is sent when only the doctor changes.

Thread numbers (t1 … t114) refer to the definition session. "Owner" means
the clinic app's owner answered under that number. A strategy step is cited as
`<strategy>#<step>`. "Session's pick" is a builder's choice the owner may
correct. "Session's pick, owner deferred" means the owner handed the decision back.

---

## Epic

### Goal

> As a clinic owner, I need each patient sent an SMS reminder before their
> appointment, so that fewer patients miss their appointments and slots
> aren't wasted.

(Owner, t1.)

**What is true after this ships** (owner, t3): Patients at the two Lisbon
clinics get their 24-hour and 08:00 reminders by SMS, once each, matching
their current appointment.

**In scope, stated by the owner (t2):** an appointment booked less than 24
hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead.

**Out of scope**
- Patients replying by SMS to confirm or cancel (two-way SMS). (Owner, t2.)
- Channels other than SMS, such as email, push notifications or voice calls. (Owner, t2.)
- Clinics writing or editing the message wording themselves. (Owner, t2.)
- Messages about anything other than a booked appointment, such as recalls or marketing. (Owner, t2.)
- Booking confirmations: they keep sending as they do today, and the provider table below does not affect them. (t95.)

### Verification

**Entry points.** The app's own HTTP pages:
- the receptionist's booking page
- the appointment edit page (t32)
- the bulk move form (t28)
- the patient record page
- the clinic admin page
- the Django admin
- the manager's daily-counts page, which is new

The reminder worker runs the reminder run. (t6:
testing__black-box-integration#enter-through-public-interface.)

**What is observed.** The messages each provider stub received and when;
the failed list on the clinic admin page; the manager's daily-counts page.

**What runs for real and what is stubbed.** Postgres, the web app and the
reminder run run for real. Both SMS providers are stubbed at their HTTP APIs.
Each stub records every request with its time, and can be told to refuse
connections, time out, answer with a server error or reject a number.
(t7, t8: testing__black-box-integration#real-inside-stub-outside.)

**Time.** The black-box tests build the app and the reminder run with a clock
the test controls and moves forward. "The time passes to X" in a scenario
means the test moves that clock to X, and the reminder run runs once for each
minute passed. Nothing in the shipped app reads a time setting. (t13:
time-in-tests#how-tests-get-times; t14:
time-in-tests#controlled-clock-as-collaborator.) The rules about which
messages are due are unit-tested with "now" passed in as data (t12:
time-in-tests#how-tests-get-times). Those unit tests use one clinic zone east
of UTC and one west of it, at moments that fall on different dates in the two
zones (t61: utc-computation#test-east-and-west).

**Languages and harness.** Black-box tests in Python (t5: "It is written in
Python with Django and Postgres"). Unit tests in Python with pytest and
pytest-django (t15: session's pick, parametrize fits the example tables).

**Contract tests.** Each provider has consumer-side contract tests covering
only the calls and responses we use, run against its stub (t9:
testing__contract#identify-what-you-use). A provider that publishes an API
spec has those tests checked against it (t10:
testing__contract#validate-against-artifact).

**Compliance suite.** Both provider adapters pass one shared suite for
`sms.Sender`, parameterised by a factory per adapter (t11:
compliance-test-suites#two-implementations-one-contract).

**Black-box budget.** One happy and one unhappy scenario for the feature
(t16: testing__black-box-integration#one-happy-one-unhappy). Each story's last
acceptance line names any it adds.

**The unhappy path chosen** (owner, t18): out of the failures ranked by harm,
the owner picked an appointment moved after booking that still gets a
reminder for its old time. It is a wrong result that can't be undone, and the
slot is wasted.

**What each actor does with each output next**
- The reminder SMS: the patient turns up, or phones the clinic if they can't
  come. The SMS shows the clinic's name, the date, the local time and the
  clinic's phone number. (Owner, t21.)
- The moved or cancelled SMS: the patient turns up at the new time, or phones
  the clinic. The moved message shows the clinic's name, the new date, the new
  local time and the clinic's phone number. The cancelled message shows the
  clinic's name, the cancelled date and time, and the phone number. (Owner,
  t31.)
- A failed message: the receptionist sees it in the failed list on the
  clinic's admin page, phones the patient and corrects the number. A rejected
  message is then sent again only if it is still ahead of the appointment.
  (Owner, t23, t82, t111, t112.)
- The daily counts: for each clinic and each day, the manager looks at how
  many messages were due, sent and failed. When failures rise, they ask that
  clinic's staff to fix numbers, or contact the app's operators. (Owner, t24.)
  Not known has its own column (owner, t113).

**Feature-level scenarios** (owner approved: t29, t87)

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And patient P with mobile number "+351 912 345 678"

Scenario: a patient booked at a Lisbon clinic gets both reminders, each once and on time
  Given the receptionist has booked P at C for 2027-03-10 at 14:00
  When the time passes to 2027-03-10 at 14:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-09 14:00 and 14:15 Lisbon time
  And that reminder names "Clinic One", 2027-03-10, 14:00 and "+351 210 000 001"
  And the Europe provider received one 08:00 reminder to "+351 912 345 678" between 2027-03-10 08:00 and 08:15 Lisbon time
  And that reminder names "Clinic One", 2027-03-10, 14:00 and "+351 210 000 001"
  And no other message was sent to "+351 912 345 678"
  And the rest-of-world provider received no message

Scenario: an appointment moved before its reminders is reminded only at its new time
  Given appointment A for P at C on 2027-03-10 at 14:00, booked by the receptionist
  When the receptionist moves A to 2027-03-12 at 10:00 on its edit page
  And the time passes to 2027-03-12 at 10:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-11 10:00 and 10:15 Lisbon time
  And that reminder names 2027-03-12 and 10:00
  And the Europe provider received one 08:00 reminder to "+351 912 345 678" between 2027-03-12 08:00 and 08:15 Lisbon time
  And that reminder names 2027-03-12 and 10:00
  And no other message was sent to "+351 912 345 678"
```

Black-box: both scenarios above.

### Design

#### Rules the owner set

| Decision | Decided by |
|---|---|
| A reminder up to 15 minutes late counts as on time. | Owner, t17 |
| Both a repeated reminder and a reminder holding an old time count as a wrong impression. A duplicate is worse than a missed message, so after a timeout the system does not resend. | Owner, t19 |
| When an appointment is moved or cancelled after a message about it went out, the patient gets a short moved or cancelled SMS. | Owner, t20 |
| The SMS is in one language per clinic, set on the clinic. Which language each clinic uses is not decided yet. | Owner, t22 |
| A developer drafts each message text, and the owner approves it before a clinic is switched on. | Owner, t30, t102 |
| The region is the country code of the patient's number. A table lists the countries for each provider, plus one default provider for every country not listed. | Owner, t76 |
| A local number is read with the clinic's country code. A missing or unreadable number goes on the failed list as "no usable number". | Owner, t77 |
| The app's own staff change the provider table in the Django admin, and changes take effect at once. | Owner, t78 |
| Only a request that never reached the provider (such as connection refused) is retried, until its 15-minute window ends. A timeout or a provider server error is "not known" and is not retried. A rejected number is final. | Owner, t79 |
| A message whose 15-minute window passes unsent is skipped and counted as failed ("missed"). | Owner, t80 |
| A moved or cancelled message is also sent when the earlier message is "not known". | Owner, t81 |
| A "not known" message is not sent again after staff correct the number. | Owner, t82 |
| The failed list holds rejected number, not known, no usable number and missed. An entry leaves the list when the appointment's start has passed, or when a later message for that appointment has been accepted by the provider. | Owner, t83 |
| The app's own staff turn reminders on per clinic in the Django admin, and the switch stays after every clinic is on. | Owner, t84 |
| Managers see the daily counts on a page in the app, showing only the clinics they manage. There is no manager role yet, so one is created. | Owner, t103 |
| Any staff user of a clinic sees that clinic's failed list. | Owner, t104 |
| The app's own staff assign clinic managers in the Django admin. | Owner, t105 |
| After a number is corrected or added, only the newest rejected or "no usable number" message is sent, and only while the appointment is still ahead. | Owner, t111, t112 |
| In the daily counts, "not known" has its own column. | Owner, t113 |

#### Architecture

**Capabilities and who owns what**

| Decision | Decided by |
|---|---|
| A new capability, `appointment_notices`, decides which SMS each patient is due about their appointment and records each one. | t36: domain-first-packaging#identify-domains; name t88: session's pick, owner deferred |
| A new capability, `sms`, sends one SMS through the provider for its number. | t37: domain-first-packaging#identify-domains; name t89: session's pick, owner deferred |
| The managers' daily counts live in `appointment_notices`. | t90: session's pick, owner deferred |
| Appointments, clinics and patients stay in the existing booking code. The new capabilities read them only through functions that code exposes. | t38: boundary-communication#remove-back-doors |
| The booking code owns each appointment's time and status. `appointment_notices` only reads them. | t39: boundary-communication#single-owner |
| `appointment_notices` owns the message records. The staff failed list and the manager counts read them through it. | t40: boundary-communication#single-owner |
| `sms` owns which provider serves which number. | t41: boundary-communication#single-owner |
| The reminder run sits in a coordinating module that imports both capabilities. Neither capability imports the other, and the run is public there. | t42, t94: domain-first-packaging#no-sibling-domain-imports |
| The main type `appointment_notices` exports is `appointment_notices.Due`, a message due to a patient. | t91: domain-first-packaging#exports-extend-package-name |
| The sending interface is `sms.Sender`. | t92: domain-first-packaging#exports-extend-package-name |
| Only what has a caller outside `appointment_notices` is public: the due decision, the event store, the failed list and the daily counts. | t71 as corrected by t94: intentionally-public#default-unexported |

**Logic apart from outside calls**

| Decision | Decided by |
|---|---|
| Which messages are due is one pure function of the appointments, the past message events, the clinic settings, the patients' numbers and "now". | t43: compute-or-coordinate#logic-apart-from-collaborators |
| Choosing the provider for a number, and writing a message's text, are pure functions. | t44: compute-or-coordinate#logic-apart-from-collaborators |
| The run is handed its clock, appointment reader, message store and sender already set up. | t45: testing__unit#collaborators-received-set-up |
| Provider API types stay inside each provider's adapter. | t46: domain-first-packaging#wrap-external-at-boundary |
| Each adapter turns its provider's failures into failure types of our own. | t47: failure-identity#translate-at-entry |
| `sms` reports three failures the run handles differently: a rejected number, a request that never reached the provider, and an unknown result. | t93: failure-identity#give-failure-identity |
| The `sms` adapters wrap the existing provider clients. | t96: t85 |
| Booking confirmations keep their current sending path. | t95: earned-abstraction#keep-duplication-under-three |
| Phone numbers are parsed with the `phonenumbers` library, using the clinic's country for local numbers. | t97: session's pick, handles local numbers by country |

**What happens if a run stops part way**

The order for each message is:
1. Store the "message due" event.
2. Store "send started".
3. Call the provider.
4. Store the provider's answer.

Nothing is sent before step 1 is stored.

| Decision | Decided by |
|---|---|
| The run stores a "message due" event before anything sends that message. | t48: design-for-replay#act-only-after-stored |
| Before calling the provider, the sender stores "send started" for the due message. | t49: design-for-replay#outside-effect-once-per-event |
| After the call, the sender stores the provider's answer as an event. | t50: design-for-replay#outside-effect-once-per-event |
| If a run stops after "send started" with no answer stored, the message is recorded as "not known" and is never sent again. | t51: owner, t19 |
| A "message due" event is unique for each appointment, message kind and appointment time, and a Postgres unique constraint enforces that. | t52: "A patient never gets the same reminder twice" |
| A reminder for an appointment's new time counts as a new reminder, not a repeat. | t53: "the patient's reminders match the new situation" |
| The staff list and the manager counts read a message-status table that only a projector over the events writes. | t54: design-for-replay#state-only-from-projectors |
| The events, the projector and its checkpoint live in the app's Postgres, with no message broker. | t55: design-for-replay.md, Small systems too |
| Sending an SMS is the only change the feature makes in a provider's system. | t56: "Reminders go out through the right provider" |

The design-for-replay "Small systems too" section has no step id.

**Time**

| Decision | Decided by |
|---|---|
| The 08:00 reminder is worked out in the clinic's own time zone. | t57: "at 08:00 on the day of the appointment, in the clinic's local time" |
| That zone is the IANA name already set on each clinic. | t58: owner, t25 |
| An appointment's start is kept as local date and time plus the clinic's zone, not as a UTC instant. This changes booking storage (t26) and is story 11. | t59: utc-computation#utc-unless-one-zone-matters |
| The 24-hour reminder is due 24 elapsed hours before the start, so across a clock change it sits an hour off the start's clock time. | t60: "a reminder 24 hours before their appointment" |
| A moved message goes out within 15 minutes of the move. A resent message goes out within 15 minutes of the number being corrected. | t107, t114: owner, t17 |
| A moved or cancelled message whose window passes unsent is skipped and counted as failed. | t108: owner, t80 |
| An appointment moved again after a moved message went out gets another moved message with the newest time. | t109: owner, t19 |
| A message counts on the clinic's local date of its due time in the daily counts. | t110: utc-computation#utc-unless-one-zone-matters |

**Running in the background, rollout and signals**

| Decision | Decided by |
|---|---|
| A new worker process on the PaaS runs the reminder run once a minute. | t62: session's pick, no broker, fits the 15-minute window |
| Provider calls time out after 10 seconds. | Session's pick: well inside a one-minute run |
| Each clinic has an SMS language setting with no default value. | t34: session's pick, owner deferred |
| Reminders can't be turned on for a clinic until its language is set. | t35: session's pick, owner deferred |
| Reminders have a switch on each clinic, `sends_appointment_notices`, off by default. True means the clinic's messages go out. | t67: "We roll this out clinic by clinic"; t99: flag-your-changes#name-and-classify-flag |
| The switch is a long-lived setting, kept as a normal clinic field, and is never removed. | t98: owner, t84 |
| The run's tests cover one clinic with the switch on and one with it off. | t100: flag-your-changes#wire-behind-flag-off |
| The switch is turned on first for the two Lisbon clinics, then widened clinic by clinic. Before a clinic is switched on, the app's staff set its language, and the owner approves that language's texts. | t68: owner, t3; t102: owner, t30 |
| The manager's "failed" count includes messages that were due and never went out, so a stopped worker shows up as failures. | t69: dont-fly-blind#vanity-metrics |
| An operator alert fires after 5 minutes without a completed run. | t70: dont-fly-blind#no-failure-signals; t101: session's pick, a third of the window |
| The reasoning behind these decisions is kept once, in this design section. | t72: say-it-once#feature-reasoning-in-design-doc |

**First slice and cut**

| Decision | Decided by |
|---|---|
| There is a slice 0, because the app runs nothing in the background today. Slice 0 wires up the worker and does no business work. | t63: thin-vertical-slice#needs-slice-zero |
| The feature is cut by its parts: message kinds, triggers, outputs. Each part is its own vertical slice, with the 24-hour reminder as slice 1. | t64: thin-vertical-slice#one-slice-not-split |
| Each story ships and rolls back on its own. | t65: many-more-much-smaller-steps#shared-rollback-fate |
| No story mixes reorganising code with new behaviour. | t66: many-more-much-smaller-steps#mixed-structural-behavioral |

The slices, in order:
- Slice 0 (story 0)
- Slice 1, vertical (story 1)
- Vertical slices: stories 2 to 12

No cut was made because something was too large to review, so no slice has
a size reason.

#### Shared contracts

These apply to every story that touches them:
- **Message kinds:** 24-hour reminder, 08:00 reminder, moved message, cancelled message.
- **Message outcomes:** accepted, rejected number, not known, no usable number, missed.
  These are the failed list's reasons (all except accepted) and the counts'
  categories: sent = accepted; not known on its own; failed = rejected number,
  no usable number and missed.
- **Due-event identity:** appointment, message kind and appointment start (t52).
  The constraint is created in story 1 and named `appointment_notices_due_unique`.
- **Clinic fields:** `sends_appointment_notices` and `sms_language` are added in
  story 1. The manager relation is added in story 10.
- **Provider table:** country to provider, plus a default provider. It is added in story 6.

#### What parallel work would collide on

- **The due-decision function:** stories 1, 2, 3, 4, 5 and 9 edit it, so they run in that order.
- **The sender path:** stories 1, 6 and 7 edit it, so they run in that order.
- **The message-status projector:** stories 1, 8 and 10 edit it, so they run in that order.
- **The booking read function:** story 1 creates it and story 11 changes what is
  behind it, so story 11 runs after story 3.
- **Migrations:** each Django app's migrations are numbered by the story that
  lands first. A story rebases its migration number onto main before merging.

### Assumptions made in the user's absence

None. The owner was present for the whole session.

### Open decisions for the user

None. Which language each clinic uses is set by the app's own staff at
switch-on (t34, t35). It is not a decision these stories wait on.

---

## Stories

### 0. Run a reminder worker every minute and alert when it stops

Slice 0. As the app's operators, we need a worker process that completes a
run every minute and raises an alert when it stops, so that the reminders can
rely on it.

Out of scope: any reminder, message or business work.

Acceptance:
- The PaaS runs a worker process alongside the web process, defined in the app's process configuration.
- Each minute the worker completes a run that does nothing but record its completion time, visible in the worker's logs.
- When no run has completed for 5 minutes, the operator alert fires to the app's operators.
- Stopping the worker leaves the web process serving bookings.

Black-box: none.

Notes:
- The alert uses the PaaS's own log or metric alerting.

---

### 1. Remind a patient by SMS 24 hours before their appointment

Slice 1, the walking skeleton. As a clinic owner, I need each patient sent an
SMS reminder 24 hours before their appointment, so that fewer patients miss
their appointments.

Out of scope:
- The 08:00 reminder (story 2).
- Moves and cancellations (story 3).
- Choosing a provider by country: every message goes through the Europe provider until story 6.
- Provider failures (story 7).

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And patient P with mobile number "+351 912 345 678"

Scenario: a 24-hour reminder goes out once, on time, with the appointment's details
  Given it is 2027-03-08 at 12:00 in Lisbon
  And the receptionist has booked P at C for 2027-03-10 at 14:00
  When the time passes to 2027-03-10 at 14:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-09 14:00 and 14:15 Lisbon time
  And that reminder names "Clinic One", 2027-03-10, 14:00 and "+351 210 000 001"
  And no other 24-hour reminder was sent to "+351 912 345 678"

Scenario: a clinic with reminders off sends nothing
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic D "Clinic Two" in time zone Europe/Lisbon, with reminders off
  And patient Q with mobile number "+351 913 111 222"
  And the receptionist has booked Q at D for 2027-03-10 at 14:00
  When the time passes to 2027-03-10 at 14:00 in Lisbon
  Then no message was sent to "+351 913 111 222"

Scenario Outline: an appointment booked less than 24 hours ahead gets no 24-hour reminder
  Given it is <booked at> in Lisbon
  And the receptionist has booked P at C for <appointment>
  When the time passes to <appointment> in Lisbon
  Then the Europe provider received <count> 24-hour reminders to "+351 912 345 678"

  Examples:
    | booked at        | appointment      | count |
    | 2027-03-08 12:00 | 2027-03-09 12:01 | 1     |
    | 2027-03-08 12:00 | 2027-03-09 12:00 | 1     |
    | 2027-03-08 12:00 | 2027-03-09 11:59 | 0     |

Scenario Outline: a 24-hour reminder more than 15 minutes late is skipped
  Given it is 2027-03-08 at 12:00 in Lisbon
  And the receptionist has booked P at C for 2027-03-10 at 14:00
  And the reminder worker is stopped from 2027-03-09 13:55 until <restart>
  When the time passes to 2027-03-10 at 14:00 in Lisbon
  Then the Europe provider received <count> 24-hour reminders to "+351 912 345 678"

  Examples:
    | restart          | count |
    | 2027-03-09 14:14 | 1     |
    | 2027-03-09 14:15 | 1     |
    | 2027-03-09 14:16 | 0     |

Scenario: the 24-hour reminder counts elapsed hours across a clock change
  Given it is 2027-03-25 at 12:00 in Lisbon
  And the receptionist has booked P at C for 2027-03-28 at 14:00
  When the time passes to 2027-03-28 at 14:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-27 13:00 and 13:15 Lisbon time
```

- The app's staff can turn `sends_appointment_notices` on and off for a clinic, and set its SMS language, in the Django admin.
- The 24-hour reminder's text is written in the clinic's SMS language.

Black-box: the first scenario, as the first step toward the epic's happy path.

Constraints:
- The "message due" event is stored before "send started", and "send started" before the provider call. (t48, t49.)
- The unique constraint `appointment_notices_due_unique` stops two overlapping runs from both storing the same due message. (t52.)
- `appointment_notices` reads appointments only through a read function the booking code exposes. (t38.)

Depends on: story 0.

Notes:
- The Europe provider's adapter wraps its existing client, the one the booking views call for confirmations (t96).

---

### 2. Remind a patient at 08:00 on the day of their appointment

As a clinic owner, I need each patient sent a second SMS reminder at 08:00
clinic time on the appointment day, so that fewer patients miss their
appointments.

Out of scope: moves and cancellations (story 3).

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And patient P with mobile number "+351 912 345 678"

Scenario Outline: the 08:00 reminder goes out only if 08:00 is ahead of the booking and before the start
  Given it is <booked at> in Lisbon
  And the receptionist has booked P at C for <appointment>
  When the time passes to <appointment> in Lisbon
  Then the 08:00 reminders the Europe provider received for "+351 912 345 678" are <received>

  Examples:
    | booked at        | appointment      | received                                     |
    | 2027-03-08 12:00 | 2027-03-10 14:00 | one, between 2027-03-10 08:00 and 08:15      |
    | 2027-03-08 12:00 | 2027-03-10 08:10 | one, between 2027-03-10 08:00 and 08:10      |
    | 2027-03-08 12:00 | 2027-03-10 08:00 | none                                         |
    | 2027-03-10 07:59 | 2027-03-10 10:00 | one, between 2027-03-10 08:00 and 08:15      |
    | 2027-03-10 08:00 | 2027-03-10 10:00 | one, between 2027-03-10 08:00 and 08:15      |
    | 2027-03-10 08:01 | 2027-03-10 10:00 | none                                         |
    | 2027-03-26 12:00 | 2027-03-28 10:00 | one, between 2027-03-28 08:00 and 08:15      |
```

- The 08:00 reminder names the clinic's name, the date, the local time and the clinic's phone number, in the clinic's SMS language.

Black-box: none; the epic's happy path covers the 08:00 reminder.

Depends on: story 1.

---

### 3. Keep a patient's reminders on their appointment's current time

As a clinic owner, I need a patient's reminders to follow their appointment
when it is moved or cancelled, so that patients don't come at a time that no
longer holds.

Out of scope: the moved and cancelled messages (stories 4 and 5).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And doctor D at C
  And patient P with mobile number "+351 912 345 678"

Scenario: an appointment moved on its edit page is reminded at its new time only
  Given appointment A for P with D on 2027-03-10 at 14:00, booked by the receptionist
  When the receptionist moves A to 2027-03-12 at 10:00 on its edit page
  And the time passes to 2027-03-12 at 10:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-11 10:00 and 10:15 Lisbon time
  And the Europe provider received one 08:00 reminder to "+351 912 345 678" between 2027-03-12 08:00 and 08:15 Lisbon time
  And no other message was sent to "+351 912 345 678"

Scenario: a cancelled appointment gets no reminder
  Given appointment A for P with D on 2027-03-10 at 14:00, booked by the receptionist
  When the receptionist cancels A on its edit page
  And the time passes to 2027-03-10 at 14:00 in Lisbon
  Then no message was sent to "+351 912 345 678"

Scenario: a doctor's day moved to another date in the bulk form is reminded on the new date
  Given appointment A1 for P with D on 2027-03-10 at 10:00
  And patient Q with mobile number "+351 913 111 222"
  And appointment A2 for Q with D on 2027-03-10 at 15:00
  When staff move D's appointments on 2027-03-10 to 2027-03-12 in the bulk form
  And the time passes to 2027-03-12 at 16:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-11 10:00 and 10:15 Lisbon time
  And the Europe provider received one 08:00 reminder to "+351 912 345 678" between 2027-03-12 08:00 and 08:15 Lisbon time
  And the Europe provider received one 24-hour reminder to "+351 913 111 222" between 2027-03-11 15:00 and 15:15 Lisbon time
  And the Europe provider received one 08:00 reminder to "+351 913 111 222" between 2027-03-12 08:00 and 08:15 Lisbon time
  And no other message was sent to "+351 912 345 678"
  And no other message was sent to "+351 913 111 222"

Scenario: a day moved to another doctor at the same time keeps one reminder of each kind
  Given appointment A for P with D on 2027-03-10 at 14:00
  And doctor E at C
  And the time has passed to 2027-03-09 at 16:00 in Lisbon
  When staff move D's appointments on 2027-03-10 to doctor E in the bulk form
  And the time passes to 2027-03-10 at 14:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678"
  And the Europe provider received one 08:00 reminder to "+351 912 345 678"
  And no other message was sent to "+351 912 345 678"

Scenario: an appointment moved after its 24-hour reminder is reminded again for the new time
  Given appointment A for P with D on 2027-03-10 at 14:00, booked by the receptionist
  And the time has passed to 2027-03-09 at 16:00 in Lisbon
  When the receptionist moves A to 2027-03-11 at 14:00 on its edit page
  And the time passes to 2027-03-11 at 14:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 912 345 678" between 2027-03-10 14:00 and 14:15 Lisbon time
  And the Europe provider received one 08:00 reminder to "+351 912 345 678" between 2027-03-11 08:00 and 08:15 Lisbon time
  And the Europe provider received no 08:00 reminder to "+351 912 345 678" on 2027-03-10
```

Black-box: the bulk move to another date.

Constraints:
- The run decides from appointment state as the booking code has committed it, so a bulk save still in progress is seen whole or not at all.

Depends on: story 2.

---

### 4. Tell a reminded patient the new time of their moved appointment

As a clinic owner, I need a patient who was already sent a message about an
appointment to be told its new time when it moves, so that they don't come
at the old time.

Out of scope: cancellations (story 5); the reminders for the new time (story 3).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And patient P with mobile number "+351 912 345 678"
  And appointment A for P at C on 2027-03-10 at 14:00, booked by the receptionist

Scenario: a move after the 24-hour reminder sends a moved message with the new time
  Given the time has passed to 2027-03-09 at 16:00 in Lisbon
  When the receptionist moves A to 2027-03-12 at 10:00 on its edit page
  And the time passes to 2027-03-09 at 17:00 in Lisbon
  Then the Europe provider received one moved message to "+351 912 345 678" between 2027-03-09 16:00 and 16:15 Lisbon time
  And that message names "Clinic One", 2027-03-12, 10:00 and "+351 210 000 001"

Scenario: a move before any message sends no moved message
  When the receptionist moves A to 2027-03-12 at 10:00 on its edit page
  And the time passes to 2027-03-12 at 10:00 in Lisbon
  Then the Europe provider received no moved message to "+351 912 345 678"

Scenario: a move after a reminder whose outcome is not known still sends a moved message
  Given the Europe provider times out on the 24-hour reminder to "+351 912 345 678"
  And the time has passed to 2027-03-09 at 16:00 in Lisbon
  When the receptionist moves A to 2027-03-12 at 10:00 on its edit page
  And the time passes to 2027-03-09 at 17:00 in Lisbon
  Then the Europe provider received one moved message to "+351 912 345 678" between 2027-03-09 16:00 and 16:15 Lisbon time

Scenario: a second move sends a second moved message with the newest time
  Given the time has passed to 2027-03-09 at 16:00 in Lisbon
  And the receptionist has moved A to 2027-03-12 at 10:00 on its edit page
  And the time has passed to 2027-03-09 at 17:00 in Lisbon
  When the receptionist moves A to 2027-03-13 at 09:00 on its edit page
  And the time passes to 2027-03-09 at 18:00 in Lisbon
  Then the Europe provider received a second moved message to "+351 912 345 678" between 2027-03-09 17:00 and 17:15 Lisbon time
  And that message names 2027-03-13 and 09:00

Scenario Outline: a moved message is sent only when the time changed and within its window
  Given the time has passed to 2027-03-09 at 16:00 in Lisbon
  And <condition>
  When <change>
  And the time passes to 2027-03-09 at 17:00 in Lisbon
  Then the Europe provider received <count> moved messages to "+351 912 345 678"

  Examples:
    | condition                                                                | change                                                                 | count |
    | doctor E at C                                                            | the receptionist changes A's doctor to E on its edit page              | 0     |
    | the reminder worker is stopped from 2027-03-09 16:00 until 16:16         | the receptionist moves A to 2027-03-12 at 10:00 on its edit page       | 0     |
    | the reminder worker is stopped from 2027-03-09 16:00 until 16:15         | the receptionist moves A to 2027-03-12 at 10:00 on its edit page       | 1     |
```

- A move made in the bulk form gives the same moved message as one made on the edit page.

Black-box: none.

Depends on: story 3, story 7.

---

### 5. Tell a reminded patient their appointment was cancelled

As a clinic owner, I need a patient who was already sent a message about an
appointment to be told when it is cancelled, so that they don't come for an
appointment that no longer exists.

Out of scope: moves (story 4).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, phone "+351 210 000 001", with reminders on
  And patient P with mobile number "+351 912 345 678"
  And appointment A for P at C on 2027-03-10 at 14:00, booked by the receptionist

Scenario: a cancellation after the 24-hour reminder sends a cancelled message
  Given the time has passed to 2027-03-09 at 16:00 in Lisbon
  When the receptionist cancels A on its edit page
  And the time passes to 2027-03-09 at 17:00 in Lisbon
  Then the Europe provider received one cancelled message to "+351 912 345 678" between 2027-03-09 16:00 and 16:15 Lisbon time
  And that message names "Clinic One", 2027-03-10, 14:00 and "+351 210 000 001"

Scenario: a cancellation before any message sends nothing
  When the receptionist cancels A on its edit page
  And the time passes to 2027-03-10 at 14:00 in Lisbon
  Then no message was sent to "+351 912 345 678"

Scenario: a cancellation after a reminder whose outcome is not known still sends a cancelled message
  Given the Europe provider times out on the 24-hour reminder to "+351 912 345 678"
  And the time has passed to 2027-03-09 at 16:00 in Lisbon
  When the receptionist cancels A on its edit page
  And the time passes to 2027-03-09 at 17:00 in Lisbon
  Then the Europe provider received one cancelled message to "+351 912 345 678" between 2027-03-09 16:00 and 16:15 Lisbon time
```

Black-box: none.

Depends on: story 4.

---

### 6. Send each patient's messages through the provider for their number's country

As a clinic owner, I need each message to go through the provider for the
patient's country, and our staff able to change that provider, so that
patients everywhere can be reached when a provider has to be swapped.

Out of scope: provider failures (story 7); booking confirmations (t95).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, country Portugal, with reminders on
  And the provider table lists Portugal under the Europe provider
  And the provider table's default is the rest-of-world provider

Scenario Outline: the number's country picks the provider
  Given patient P with mobile number <number>
  And the receptionist has booked P at C for 2027-03-10 at 14:00
  When the time passes to 2027-03-09 at 15:00 in Lisbon
  Then the <provider> received one 24-hour reminder to <sent to>

  Examples:
    | number             | provider               | sent to         |
    | "+351 912 345 678" | Europe provider        | "+351912345678" |
    | "+1 415 555 0100"  | rest-of-world provider | "+14155550100"  |
    | "912 345 678"      | Europe provider        | "+351912345678" |

Scenario: our staff switch a country's provider and the next message follows at once
  Given patient P with mobile number "+351 912 345 678"
  And the receptionist has booked P at C for 2027-03-10 at 14:00
  And the time has passed to 2027-03-09 at 13:00 in Lisbon
  When our staff move Portugal to the rest-of-world provider in the Django admin
  And the time passes to 2027-03-09 at 15:00 in Lisbon
  Then the rest-of-world provider received one 24-hour reminder to "+351912345678"
  And the Europe provider received no message
```

- The Django admin lets the app's staff list countries under each provider, and set exactly one default provider.
- The rest-of-world provider's adapter passes the shared `sms.Sender` compliance suite and has its own contract tests.

Black-box: the provider switch.

Depends on: story 1.

Notes:
- The rest-of-world adapter wraps its existing client, the one the booking views call for confirmations (t96).

---

### 7. Never send a message twice when a provider fails

As a clinic owner, I need a failed send retried only when the provider never
got it, so that no patient gets the same message twice.

Out of scope: showing failures to staff (story 8).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, with reminders on
  And patient P with mobile number "+351 912 345 678"
  And the receptionist has booked P at C for 2027-03-10 at 14:00

Scenario Outline: a request that never reached the provider is retried inside its window
  Given the Europe provider refuses connections from 2027-03-09 13:55 until <until>
  When the time passes to 2027-03-09 at 15:00 in Lisbon
  Then the 24-hour reminders the Europe provider accepted for "+351 912 345 678" are <accepted>

  Examples:
    | until            | accepted                                  |
    | 2027-03-09 14:05 | one, between 2027-03-09 14:05 and 14:15   |
    | 2027-03-09 14:15 | one, at 2027-03-09 14:15                  |
    | 2027-03-09 14:16 | none                                      |

Scenario Outline: a request that reached the provider is never sent again
  Given the Europe provider <answer> to the 24-hour reminder for "+351 912 345 678"
  When the time passes to 2027-03-09 at 23:00 in Lisbon
  Then the Europe provider received one 24-hour reminder request for "+351 912 345 678"

  Examples:
    | answer                      |
    | times out                   |
    | answers with a server error |
    | rejects the number          |

Scenario: a worker that stops mid-send does not send again after it restarts
  Given the reminder worker stops after starting to send the 24-hour reminder to "+351 912 345 678" and before recording the provider's answer
  When the reminder worker restarts
  And the time passes to 2027-03-09 at 23:00 in Lisbon
  Then the Europe provider received one 24-hour reminder request for "+351 912 345 678"
```

Black-box: the "times out" row.

Constraints:
- Only `sms` adapters see provider answers. The run decides on `sms`'s three failure types, never on provider status codes or messages. (t47, t93.)

Depends on: story 6.

Notes:
- A provider call times out after 10 seconds (design, session's pick).

---

### 8. Show clinic staff which messages did not reach a patient

As a receptionist, I need to see which messages did not reach a patient, so
that I can phone them and fix their number.

Out of scope: resending after a correction (story 9); the managers' counts (story 10).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, with reminders on
  And staff user R of C
  And patient P with mobile number "+351 912 345 678"
  And the receptionist has booked P at C for 2027-03-10 at 14:00

Scenario Outline: each kind of failure is listed with its reason
  Given <cause>
  And the time has passed to 2027-03-09 at 15:00 in Lisbon
  When R opens C's admin page
  Then the failed list shows P's 24-hour reminder for 2027-03-10 14:00 with reason <reason>

  Examples:
    | cause                                                              | reason            |
    | the Europe provider rejects the number "+351 912 345 678"          | rejected number   |
    | the Europe provider times out on the 24-hour reminder              | not known         |
    | P has no mobile number                                             | no usable number  |
    | P's mobile number is "call reception"                              | no usable number  |
    | the reminder worker is stopped from 2027-03-09 13:55 until 14:30   | missed            |

Scenario Outline: an entry leaves the list when the appointment starts
  Given the Europe provider rejects the number "+351 912 345 678"
  And the time has passed to <opened at> in Lisbon
  When R opens C's admin page
  Then the failed list <shows> P's 24-hour reminder

  Examples:
    | opened at        | shows         |
    | 2027-03-10 13:59 | shows         |
    | 2027-03-10 14:00 | does not show |

Scenario: an entry leaves the list once a later message for the appointment is accepted
  Given the Europe provider times out on the 24-hour reminder
  And the time has passed to 2027-03-10 at 08:15 in Lisbon
  And the Europe provider has accepted the 08:00 reminder to "+351 912 345 678"
  When R opens C's admin page
  Then the failed list does not show P's 24-hour reminder

Scenario: staff of another clinic cannot see the list
  Given clinic D "Clinic Two"
  And staff user S of D
  And the Europe provider rejects the number "+351 912 345 678"
  And the time has passed to 2027-03-09 at 15:00 in Lisbon
  When S requests C's admin page
  Then S is refused, as the app refuses any page of a clinic S is not staff of
```

Black-box: the "rejected number" row.

Depends on: story 7.

---

### 9. Send a rejected message again once staff correct the number

As a receptionist, I need the newest message a patient missed to go out once
I correct their number, so that the patient still gets reminded.

Out of scope: "not known" messages, which are never resent (t82).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, with reminders on
  And patient P with mobile number "+351 912 345 678"
  And the receptionist has booked P at C for 2027-03-10 at 14:00

Scenario Outline: the newest rejected message goes to the corrected number while the appointment is ahead
  Given the Europe provider rejects the number "+351 912 345 678"
  And the time has passed to <corrected at> in Lisbon
  When the receptionist corrects P's mobile number to "+351 913 000 000" on P's patient page
  And the time passes to <until> in Lisbon
  Then the Europe provider received <received> to "+351 913 000 000"
  And no other message was sent to "+351 913 000 000"

  Examples:
    | corrected at     | until            | received                                                        |
    | 2027-03-09 15:00 | 2027-03-09 16:00 | one 24-hour reminder, between 2027-03-09 15:00 and 15:15        |
    | 2027-03-10 09:00 | 2027-03-10 10:00 | one 08:00 reminder, between 2027-03-10 09:00 and 09:15          |
    | 2027-03-10 13:59 | 2027-03-10 15:00 | one 08:00 reminder, between 2027-03-10 13:59 and 14:00          |
    | 2027-03-10 14:00 | 2027-03-10 15:00 | no message                                                      |

Scenario: a message with no usable number goes out once the number is added
  Given P has no mobile number
  And the time has passed to 2027-03-09 at 15:00 in Lisbon
  When the receptionist sets P's mobile number to "+351 913 000 000" on P's patient page
  And the time passes to 2027-03-09 at 16:00 in Lisbon
  Then the Europe provider received one 24-hour reminder to "+351 913 000 000" between 2027-03-09 15:00 and 15:15 Lisbon time

Scenario: a message whose outcome is not known is not sent again after a correction
  Given the Europe provider times out on the 24-hour reminder to "+351 912 345 678"
  And the time has passed to 2027-03-09 at 15:00 in Lisbon
  When the receptionist corrects P's mobile number to "+351 913 000 000" on P's patient page
  And the time passes to 2027-03-09 at 16:00 in Lisbon
  Then no message was sent to "+351 913 000 000"
```

Black-box: none.

Depends on: story 5, story 8.

---

### 10. Show a manager daily reminder counts for the clinics they manage

As a manager, I need to see each day's count of messages due, sent, failed
and not known for each clinic I manage, so that I know when to ask a clinic
to fix numbers or to contact the app's operators.

Out of scope: per-patient detail (the failed list, story 8).

Acceptance:

```gherkin
Background:
  Given it is 2027-03-08 at 12:00 in Lisbon
  And clinic C "Clinic One" in time zone Europe/Lisbon, with reminders on
  And clinic D "Clinic Two" in time zone Europe/Lisbon, with reminders on
  And user M, whom our staff made manager of C in the Django admin

Scenario: a day's messages are counted by outcome
  Given patient P with mobile number "+351 912 345 678", booked at C for 2027-03-10 at 14:00
  And patient Q with mobile number "+351 913 111 222", booked at C for 2027-03-10 at 14:00
  And patient U with mobile number "+351 914 222 333", booked at C for 2027-03-10 at 14:00
  And the Europe provider rejects the number "+351 913 111 222"
  And the Europe provider times out on the 24-hour reminder to "+351 914 222 333"
  And the time has passed to 2027-03-09 at 15:00 in Lisbon
  When M opens the daily counts page
  Then the row for "Clinic One" on 2027-03-09 shows due 3, sent 1, failed 1, not known 1

Scenario: messages that never went out count as failed
  Given patient P with mobile number "+351 912 345 678", booked at C for 2027-03-10 at 14:00
  And the reminder worker is stopped from 2027-03-09 13:55 until 14:30
  And the time has passed to 2027-03-09 at 15:00 in Lisbon
  When M opens the daily counts page
  Then the row for "Clinic One" on 2027-03-09 shows due 1, sent 0, failed 1, not known 0

Scenario: a message counts on the clinic's local date
  Given clinic W "Clinic West" in time zone Etc/GMT+5, with reminders on
  And M is manager of W
  And patient V with mobile number "+351 915 333 444", booked at W for 2027-03-10 at 21:00 W time
  And the time has passed to 2027-03-10 at 03:00 UTC
  When M opens the daily counts page
  Then the row for "Clinic West" on 2027-03-09 shows due 1, sent 1, failed 0, not known 0

Scenario: a manager sees only the clinics they manage
  Given patient Q with mobile number "+351 913 111 222", booked at D for 2027-03-10 at 14:00
  And the time has passed to 2027-03-09 at 15:00 in Lisbon
  When M opens the daily counts page
  Then the page shows no row for "Clinic Two"

Scenario: a user who manages no clinic is refused the page
  Given user N, manager of no clinic
  When N opens the daily counts page
  Then N is refused, as the app refuses a page a user has no access to
```

- The Django admin lets the app's staff make a user the manager of one or more clinics, and remove that.

Black-box: the first scenario.

Depends on: story 8.

---

### 11. Keep an appointment at the clinic time it was booked for

As a receptionist, I need an appointment to stay at the clinic-local time it
was booked for, even if the zone's rules change before it, so that the patient
is told, and comes at, the time we agreed.

Out of scope: changing how times are shown or entered on any page.

Acceptance:

```gherkin
Scenario: a change to the zone's rules keeps the appointment's local time
  Given clinic C "Clinic One" in time zone Europe/Lisbon, with reminders on
  And appointment A at C on 2030-07-10 at 14:00, booked by the receptionist
  When the time zone database changes Europe/Lisbon's offset for July 2030
  Then A's edit page shows 2030-07-10 at 14:00
  And A's 08:00 reminder names 14:00
```

- Each existing appointment, after migration, shows the same local date and time on its edit page as before the migration.

Black-box: none.

Constraints:
- The migration converts each existing UTC start into the clinic's zone at migration time, and keeps it as local date and time plus zone name. (t59.)
- The booking read function that `appointment_notices` uses keeps its signature. (t38.)

Depends on: story 3.

Notes:
- The scenario's changed zone rule is loaded as test time zone data, not changed in the shipped app.

---

### 12. Refuse to turn reminders on for a clinic with no SMS language

As the app's operators, we need the switch refused for a clinic with no SMS
language, so that no patient gets a message in a language nobody chose.

Out of scope: choosing which language a clinic uses.

Acceptance:

```gherkin
Scenario: switching on a clinic with no language is refused
  Given clinic C "Clinic One" with no SMS language, with reminders off
  When our staff turn reminders on for C in the Django admin
  Then the admin refuses the change with "set the clinic's SMS language first"
  And C still has reminders off

Scenario: switching on a clinic with a language is saved
  Given clinic C "Clinic One" with an SMS language set, with reminders off
  When our staff turn reminders on for C in the Django admin
  Then C has reminders on
```

Black-box: none.

Depends on: story 1.

---

## Dependency summary

| Story | Depends on |
|---|---|
| 0. Run a reminder worker every minute and alert when it stops | none |
| 1. Remind a patient by SMS 24 hours before their appointment | 0 |
| 2. Remind a patient at 08:00 on the day of their appointment | 1 |
| 3. Keep a patient's reminders on their appointment's current time | 2 |
| 4. Tell a reminded patient the new time of their moved appointment | 3, 7 |
| 5. Tell a reminded patient their appointment was cancelled | 4 |
| 6. Send each patient's messages through the provider for their number's country | 1 |
| 7. Never send a message twice when a provider fails | 6 |
| 8. Show clinic staff which messages did not reach a patient | 7 |
| 9. Send a rejected message again once staff correct the number | 5, 8 |
| 10. Show a manager daily reminder counts for the clinics they manage | 8 |
| 11. Keep an appointment at the clinic time it was booked for | 3 |
| 12. Refuse to turn reminders on for a clinic with no SMS language | 1 |

Once story 1 lands, four lanes can run in parallel:
- 2 → 3 → 11
- 6 → 7 → 8 → 10
- 12
- 4 and 5 join the first two lanes once both 3 and 7 have landed. 9 waits on 5 and 8.

The epic's "What parallel work would collide on" section is why the
due-decision stories (1, 2, 3, 4, 5, 9) and the sender stories (1, 6, 7) are
serial.

The Lisbon clinics can be switched on after story 3, because story 1 sends
everything through the Europe provider. Rolling out a clinic outside the
Europe provider's countries waits on story 6.
