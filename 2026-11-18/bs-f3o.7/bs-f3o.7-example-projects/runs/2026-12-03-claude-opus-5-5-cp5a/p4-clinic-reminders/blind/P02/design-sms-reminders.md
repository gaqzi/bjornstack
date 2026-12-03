# SMS appointment reminders

## Epic

As a clinic owner, I need each patient sent an SMS reminder before their
appointment, so that fewer appointments are missed.

What is true once it ships (owner, t5): patients at the clinics switched on
automatically get SMS reminders 24 hours before and at 08:00 local time on
the day, never twice, matching any moves or cancellations, and managers can
see per clinic each day how many were due, sent and failed.

Out of scope (owner, t4):
- Patients replying to the SMS, such as to confirm or cancel.
- Reminders by any channel other than SMS (email, push, voice).
- Clinics writing their own reminder wording.
- Stopping two receptionists from booking the same slot.

### Open decisions for the user

- **Which languages the fixed set of reminder texts holds** (t19). Each
  clinic has one language, picked from a fixed set of our texts; which
  languages are in that set is not decided. It decides how the date is
  worded in every SMS. Affects: "Remind a patient 24 hours before their
  appointment", "Remind a patient at 08:00 on the day of their
  appointment", "Tell a patient when a reminded appointment is moved or
  cancelled".

### Verification

Shared setup used by the scenarios that say "as the epic":

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient P whose mobile number has a European country code
```

All times are local at C unless a step says otherwise. "The time reaches X"
means the reminder run passes each minute up to X; "the run first passes at
X" means it was down until X.

Feature-level pair (owner approved, t24 and t25; one happy and one unhappy
per testing__black-box-integration#one-happy-one-unhappy; unhappy pick t17):

```gherkin
Scenario: a booked patient is reminded the day before and on the morning
  Given it is 2027-03-01 09:00 at C
  When a receptionist books P at C for 2027-03-10 10:00
  And the time reaches 2027-03-10 08:00 at C
  Then the Europe provider has received two SMS to P's number
  And the first was sent at 2027-03-09 10:00 at C, holding "Northside Clinic", "10:00" and "010 555 0100"
  And the second was sent at 2027-03-10 08:00 at C, holding "Northside Clinic", "10:00" and "010 555 0100"
  And the rest-of-world provider has received no SMS

Scenario: a moved appointment is reminded at its new time only
  Given P booked at C for 2027-03-10 10:00
  And it is 2027-03-01 09:00 at C
  When a receptionist moves P's appointment to 2027-03-12 14:30
  And the time reaches 2027-03-12 08:00 at C
  Then the Europe provider has received two SMS to P's number
  And the first was sent at 2027-03-11 14:30 at C, holding "14:30"
  And the second was sent at 2027-03-12 08:00 at C, holding "14:30"
```

| Decision | What was decided | Who decided |
|---|---|---|
| Entry points | The receptionist's booking pages over HTTP, and the reminder management command (one pass) | testing__black-box-integration#enter-through-public-interface (t8) |
| What runs reminders | A Django management command doing one pass, run every minute by a new worker process | the session's pick: nothing runs in the background today (t7) |
| Real and stubbed | Postgres and the reminder command run for real; both SMS providers are stubbed | testing__black-box-integration#real-inside-stub-outside (t9) |
| Observed state | What each provider stub received; from the staff-list and counts stories on, those pages | testing__black-box-integration#enter-through-public-interface (t8) |
| E2E test language | Python | prompt: "It is written in Python with Django and Postgres" (t6) |
| Unit test harness | Python with pytest and pytest-django | the session's pick: the usual Django harness (t15) |
| Contract tests | Consumer-side contract tests per provider, covering only the calls and responses our code relies on | testing__contract#identify-what-you-use (t10) |
| Compliance suite | Both provider adapters pass one shared compliance suite | compliance-test-suites#two-implementations-one-contract (t11) |
| Time in unit tests | Which reminder is due is unit tested with "now" passed in as data | time-in-tests#how-tests-get-times (t12) |
| Time in black-box tests | The tests control the clock, because reminders unfold as time passes | time-in-tests#how-tests-get-times (t13) |
| How the clock enters | Passed in where the program is built; no shipped setting overrides "now" | time-in-tests#controlled-clock-as-collaborator (t14) |
| Black-box budget | The pair above, plus a story's scenario only where the pair cannot show its rule | testing#budget-each-layer, testing#push-tests-down |

What each actor does with each output next:
- Patient, with a reminder SMS: comes to the appointment, or phones the
  clinic if they can't make it (owner, t21).
- Patient, with a moved or cancelled notice: comes at the new time, or
  phones the clinic if it doesn't suit them or they didn't expect the
  cancellation (owner, t105).
- Staff, with a reminder that did not reach the patient: see it on the
  failed-reminders list on the clinic's admin page, phone the patient, and
  correct the number on the patient record (owner, t22, t75).
- Manager, with a clinic's daily counts: when "failed" is above zero, opens
  that clinic's failed-reminders list and asks the clinic's staff to follow
  up (owner, t23).

## Architecture

Each line is what was decided, then who decided it.

### Capabilities and boundaries

- Booking, which exists today, owns clinics, patients, appointments and
  slots. Source: prompt, "Receptionists book patients into slots" (t26).
- Reminders is a capability of its own that decides which reminder is due
  and records each one. Source: domain-first-packaging#identify-domains (t27).
- Sending an SMS through the provider for a phone number's region is a
  capability of its own. Source: domain-first-packaging#identify-domains (t28).
- The reminders capability is named `reminders`. Source: the prompt's noun
  "reminder" names the patient's message in every use (t29).
- The SMS capability is named `sms`. Source: the session's pick, owner
  deferred: it names the one thing it sends (t85).
- Reminders and `sms` never import each other; the reminder run coordinates
  both. Source: domain-first-packaging#no-sibling-domain-imports (t30).
- Reminders reads appointments and clinics only through functions booking
  exports, never its tables. Source: boundary-communication#remove-back-doors (t31).
- Each capability is a top-level directory named for it. Source:
  structure-is-intent#tree-shows-boundaries (t32).
- `reminders` exports `reminders.send_due`, one pass of the run, and keeps
  everything else unexported. Source: intentionally-public#default-unexported (t59).
- `sms` exports only `sms.send` and its result type `sms.Outcome`. Source:
  intentionally-public#promote-on-concrete-need (t86).

### Logic apart from outside calls

- Which reminders are due is one pure function of the appointments, the
  clinic zones, the recorded reminders and "now". Source:
  compute-or-coordinate#logic-apart-from-collaborators (t33).
- Which provider serves a phone number is a pure function of the number and
  the routing table. Source: compute-or-coordinate#logic-apart-from-collaborators (t34).
- The reminder text is a pure function of the clinic, the appointment and the
  clinic's language. Source: compute-or-coordinate#logic-apart-from-collaborators (t35).
- The reminder run receives its clock, booking reader, reminder store and
  provider router already set up. Source: testing__unit#collaborators-received-set-up (t36).

### Who owns which data

- Booking is the single owner of appointment times. Source:
  boundary-communication#single-owner (t37).
- Reminders is the single owner of reminder records; the staff list and the
  manager counts read them only through reminders. Source:
  boundary-communication#single-owner (t38).
- `sms` owns the table of Europe country codes and the provider serving each
  region. Source: boundary-communication#single-owner (t39).

### Providers and failures

- Both providers sit behind one send interface each adapter implements.
  Source: prompt, "We want to be able to switch providers" (t40).
- No shared code is extracted from the two adapters. Source:
  earned-abstraction#keep-duplication-under-three (t41).
- No code calls the providers today, so both adapters are new. Source:
  owner, t65.
- A rejected number and a timeout are distinct outcomes the run compares.
  Source: failure-identity#give-failure-identity (t87).
- Each adapter turns its provider's responses into `sms` outcomes; no
  provider error passes beyond it. Source: failure-identity#translate-at-entry (t88).
- A send to a provider times out after 10 seconds. Source: the session's
  pick: well inside a one-minute pass (t121).
- The Europe provider accepts an idempotency key; the rest-of-world provider
  does not. Source: owner, t73.
- A provider error or refused connection is retried each pass; a rejected
  number is permanent and never retried. Source: owner, t76.
- The 30 minutes of retries count from the first attempt. Source: t76,
  "retried each pass for up to 30 minutes" (t115).
- At the Europe provider a timeout is retried with the reminder's key on the
  same terms as a provider error. Source: owner, t74 (t94).
- At the rest-of-world provider a timeout is never retried and shows as "may
  have been sent". Source: owner, t74 (t95); a duplicate is worse than a
  missed reminder.
- A retry goes to the provider of the first attempt, even if the region's
  provider changed in between. Source: t94 (t122).
- The provider for a patient is chosen by the country code of the patient's
  phone number. Source: owner, t20.
- A table in the Django admin lists the country codes that count as Europe
  and names the provider serving each region; we supply and maintain the
  codes. Source: owner, t77 (t97).
- Until the rest-of-world slice lands, a number outside Europe gets no
  reminder and is recorded as "no provider for region". Source: t82 (t98).
- Provider credentials and endpoints are environment settings. Source: the
  session's pick: usual for secrets on a PaaS (t61).
- The feature changes nothing at the providers except sending each SMS.
  Source: prompt, "Reminders go out through the right provider" (t48).

### What happens if a run stops part way

In this order:

1. The run stores a "reminder attempted" event keyed by appointment,
   reminder kind and appointment start, before calling a provider. Source:
   design-for-replay#act-only-after-stored (t42).
2. The run calls the provider. Source: design-for-replay#act-only-after-stored (t44).
3. The run stores the provider's outcome as an event of its own. Source:
   design-for-replay#outside-effect-once-per-event (t45).

- The store refuses a second "reminder attempted" event with the same key.
  Source: design-for-replay#outside-effect-once-per-event (t43).
- A projector keeps the reminder status the staff list and counts read.
  Source: design-for-replay#state-only-from-projectors (t46).
- Reminders are decided from the appointment as it stands when the run
  passes, so a move or cancel, single or bulk, needs no work when made.
  Source: prompt, "including when many are moved at once" (t47).
- No input is read from a system the feature does not own, so there is no
  acknowledgement, copy or loss to settle.

### Reminder rules

- Two reminders: one 24 hours before, one at 08:00 clinic time on the day.
  Source: prompt, items 1 and 2.
- "24 hours before" is exactly 24 elapsed hours. Source: owner, t68.
- The 24-hour reminder is sent only if its time is at or after the moment
  the appointment was booked or last moved; booked exactly 24 hours ahead
  still gets it. Source: owner, t69 (t92, reworked by t114).
- The 08:00 reminder is not sent when the appointment starts at or before
  08:00, or was booked after 08:00 that day. Source: owner, t70.
- A reminder not attempted within 60 minutes after it fell due is skipped,
  counted as failed and shown as "not sent"; at exactly 60 minutes it is
  still sent. Source: owner, t71 and t111 (t93, t113).
- The SMS holds the clinic's name, the appointment's local date and time,
  and the clinic's phone number. Source: owner, t18.
- The SMS is in the clinic's one language, from a fixed set of our texts.
  Source: owner, t19; which languages: open, see Open decisions for the user.
- When an appointment is moved or cancelled after a reminder was sent or
  "may have been sent", the patient gets a moved notice with the new time,
  or a cancelled notice with the cancelled time, each holding the clinic's
  name and phone. Source: owner, t72, t106, t107.
- Each move gets its own notice; the same notice never goes twice. Source:
  owner, t108.
- A patient marked "no SMS reminders" by staff gets no SMS of any kind and is
  not counted as due. Source: owner, t84, t109, t124.
- A patient with no mobile number gets no reminder, is not counted as due and
  is not listed. Source: owner, t119.
- Appointments already booked when a clinic is switched on get the reminders
  still due. Source: owner, t80.

### Clock and zone

- Reminder times are computed in each clinic's own zone, passed in as an
  input. Source: prompt, "at 08:00 on the day of the appointment, in the
  clinic's local time" (t49). This is the one zone that matters, and why.
- A clinic's zone is read from its clinic record. Source: owner, t67 (t91).
- Appointment times are kept as local date and time plus the clinic's zone
  name. Source: utc-computation#utc-unless-one-zone-matters (t50).
- They are UTC instants today, so a story converts them, before any reminder
  logic. Source: owner, t66 (t89).
- Every instant, the clock included, is converted to UTC where it enters the
  code. Source: utc-computation#convert-to-utc-on-entry (t51).
- A manager's "day" is the clinic's local date. Source: t49 (t52).
- No time enters with a source offset a reader cares about, so no offset is
  kept.

### Staff list and counts

- The clinic's admin page lists its rejected, failed, "not sent" and "may
  have been sent" reminders and change notices. Source: owner, t75 (t96).
- An entry stays on the list until its appointment's start has passed.
  Source: owner, t117.
- The counts cover the clinic's last 30 local days, one row per day, today
  included. Source: owner, t118.
- The counts show due, sent, failed and "may have been sent" per kind (24-hour
  reminder, 08:00 reminder, change notice). Source: owner, t110 and t123.
- Every view of the counts shows "due" beside "sent", never "sent" alone.
  Source: dont-fly-blind#vanity-metrics (t58).
- Staff and managers see the list and the counts only for the clinics they
  can already access. Source: owner, t83 (t103).

### Rollout, signals and reasoning

- Sending is switched on per clinic by a flag that defaults to off. Source:
  prompt, "We roll this out clinic by clinic" (t54).
- The flag is named `sms_reminders`; true means reminders are sent for that
  clinic. Source: flag-your-changes#name-and-classify-flag (t55).
- It is a lasting per-clinic setting, not a rollout flag, set by our own
  staff in the Django admin. Source: owner, t78 and t79 (t99).
- The two Lisbon clinics go first, widened as their counts stay healthy.
  Source: owner, t79 (t100); flag-your-changes#activate-progressively (t56).
- No clinic is switched on until the manager counts and the on-call alert
  have shipped. Source: dont-fly-blind#no-failure-signals (t101); owner, t112.
- Each clinic's daily counts are the feature's health signal. Source: t5 (t57).
- The PaaS emails the on-call when no reminder pass has finished for 10
  minutes. Source: owner, t81 (t102).
- That alert ships in slice 0. Source: the session's pick: it watches slice
  0's worker (t116).
- The worker ships as its own change before any reminder logic. Source:
  many-more-much-smaller-steps#shared-rollback-fate (t53).
- The appointment-time conversion changes no behaviour and ships alone.
  Source: many-more-much-smaller-steps#mixed-structural-behavioral (t90).
- The feature's reasoning is kept once, in this file's design. Source:
  say-it-once#feature-reasoning-in-design-doc (t60).

### Slices

- Slice 0 adds the worker process, which runs the reminder command every
  minute and only logs each pass. Source: thin-vertical-slice#needs-slice-zero (t62).
- The feature is cut into the parts the prompt names, each a vertical slice,
  most wanted first. Source: thin-vertical-slice#one-slice-not-split (t63);
  order: owner, t82 and t112.
- Slice 1 is cut by layer behind `sms_reminders` into 1a, 1b and 1c. Source:
  thin-vertical-slice#one-slice-not-split (t104).
- Size reason for that cut: about 650 changed lines uncut, against about 250
  for a slice that holds the once-only guard, which is concurrency code; no
  cut by part or by what the user does is left inside it.

| Slice | Story | Mark |
|---|---|---|
| 0 | Show the reminder worker running on the PaaS | slice 0 |
| – | Keep appointment times in the clinic's local time | structural |
| 1a | Know what became of an SMS sent through the Europe provider | horizontal |
| 1b | Record each reminder attempt once | horizontal |
| 1c | Remind a patient 24 hours before their appointment | horizontal, shows use |
| 2 | Let staff stop SMS to a patient | vertical |
| 3 | Remind patients whose numbers are outside Europe | vertical |
| 4 | Remind a patient at 08:00 on the day of their appointment | vertical |
| 5 | Tell a patient when a reminded appointment is moved or cancelled | vertical |
| 6 | Show staff the reminders that did not reach a patient | vertical |
| 7 | Show managers each day's due, sent and failed reminders | vertical |
| 8 | Change which provider serves a region | vertical |

### Shared contracts parallel work relies on

- Status labels on the list: "rejected", "failed", "not sent", "may have been
  sent".
- Kinds: 24-hour reminder, 08:00 reminder, moved notice, cancelled notice.
- Once-only key: appointment, kind, appointment start.
- Migrations: booking's live in booking, reminders' in `reminders`, the
  routing table's in `sms`, so parallel stories never number into one app.

---

## Stories

### Show the reminder worker running on the PaaS

Slice 0. It proves the new background path, a worker process running the
reminder command every minute, for the people who run the system. No
business work.

Acceptance:
- The PaaS runs a worker process beside the web process, from the app's process definition
- Every minute the worker runs the reminder command, which only logs "reminder pass finished" with the pass's UTC time
- With the worker stopped for 10 minutes, the PaaS emails the on-call

Black-box: none.

Notes: the alert is checked once on staging by stopping the worker.

---

### Keep appointment times in the clinic's local time

Structural. Booking's stored appointment times change from UTC instants to
local date and time plus the clinic's zone name, with no change users see.
"Remind a patient 24 hours before their appointment" needs it.

Acceptance:
- Every appointment that existed before the migration shows the same local date and time on the booking pages after it
- The existing booking tests pass unchanged

Constraints:
- The migration converts each instant into the zone on its clinic's record, and ships with no reminder code.

---

### Know what became of an SMS sent through the Europe provider

Slice 1a, horizontal.

As a clinic owner, I need every answer from the Europe provider turned into
one of our outcomes, so that each reminder's fate is known.

Acceptance:

```gherkin
Scenario Outline: the Europe provider's answer becomes an outcome
  Given the Europe provider answers a send with <answer>
  When an SMS is sent to number N with key K
  Then the outcome is <outcome>

  Examples:
    | answer                      | outcome        |
    | accepted                    | sent           |
    | number rejected             | rejected       |
    | no answer within 10 seconds | timed out      |
    | server error                | provider error |
    | connection refused          | provider error |

Scenario: a repeat with the same key reaches the patient once
  Given an SMS sent to number N with key K
  When the SMS is sent to N again with key K
  Then the Europe provider has delivered one SMS to N
```

Black-box: none.

Constraints:
- No provider type or error passes beyond the adapter.

Notes: the outline is the contract test against a stub of the provider, and
its rows open the compliance suite the rest-of-world adapter also passes.

---

### Record each reminder attempt once

Slice 1b, horizontal.

As a clinic owner, I need each reminder attempt recorded once before it is
sent, so that no patient gets the same reminder twice.

Acceptance:

```gherkin
Background:
  Given an attempt recorded for appointment A, kind 24-hour, start 2027-03-10 10:00

Scenario: a second attempt with the same key is refused
  When an attempt for A, kind 24-hour, start 2027-03-10 10:00 is recorded
  Then it is refused
  And A has one recorded attempt

Scenario: a moved appointment's attempt is a new one
  When an attempt for A, kind 24-hour, start 2027-03-12 14:30 is recorded
  Then A has two recorded attempts
```

Black-box: none.

Constraints:
- The refusal is a database uniqueness rule, so two runs at once cannot both record the same attempt.
- Stored events are never edited.

---

### Remind a patient 24 hours before their appointment

Slice 1c, the walking skeleton.

As a clinic owner, I need each patient sent an SMS 24 hours before their
appointment, so that fewer appointments are missed.

Out of scope: the 08:00 reminder; numbers outside Europe; showing failures
to staff. Each has its own story.

Acceptance:

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient P whose mobile number has a European country code

Scenario Outline: the 24-hour reminder goes out once, within its window
  Given P booked at C at <booked> for 2027-03-10 10:00
  When the run first passes at <pass>
  Then the Europe provider has received <count> 24-hour reminders for P

  Examples:
    | booked           | pass             | count |
    | 2027-03-01 09:00 | 2027-03-09 09:59 | 0     |
    | 2027-03-01 09:00 | 2027-03-09 10:00 | 1     |
    | 2027-03-01 09:00 | 2027-03-09 11:00 | 1     |
    | 2027-03-01 09:00 | 2027-03-09 11:01 | 0     |
    | 2027-03-09 10:00 | 2027-03-09 10:00 | 1     |
    | 2027-03-09 10:01 | 2027-03-09 10:02 | 0     |

Scenario: the reminder names the clinic, the time and the clinic's phone
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When the time reaches 2027-03-09 10:00
  Then the Europe provider's SMS to P holds "Northside Clinic"
  And it holds "10:00"
  And it holds "010 555 0100"

Scenario: across a clock change the reminder keeps 24 elapsed hours
  Given clinic L in zone "Europe/Lisbon", switched on for reminders
  And P booked at L on 2027-03-01 for 2027-03-28 10:00
  When the run first passes at 2027-03-27 09:00 at L
  Then the Europe provider has received one 24-hour reminder for P

Scenario: a clinic not switched on sends nothing
  Given clinic D, not switched on for reminders
  And P booked at D on 2027-03-01 for 2027-03-10 10:00
  When the time reaches 2027-03-09 11:00 at D
  Then the Europe provider has received no SMS for P

Scenario: a cancelled appointment gets no reminder
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When a receptionist cancels it on 2027-03-02
  And the time reaches 2027-03-09 11:00
  Then the Europe provider has received no SMS for P

Scenario: a timed-out reminder is retried with the same key
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  And the Europe provider times out on the first send
  When the time reaches 2027-03-09 10:01
  Then the Europe provider was asked twice with one key
  And P has received one 24-hour reminder

Scenario Outline: retries stop 30 minutes after the first attempt
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  And the Europe provider answers every send with <answer>
  When the time reaches 2027-03-09 <last>
  Then the Europe provider was asked <asks> times

  Examples:
    | answer          | last  | asks |
    | provider error  | 10:30 | 31   |
    | provider error  | 10:31 | 31   |
    | number rejected | 10:05 | 1    |
```

Black-box: the window outline's second row, and "a clinic not switched on sends nothing".

Constraints:
- The run reads the clock once per pass and passes "now" to the due computation.
- Booking exports each appointment's booked-or-last-moved time, and this story adds that record if booking keeps none today.
- How the date is worded follows the clinic's language, from a set still open (see Open decisions for the user).

Depends on: Show the reminder worker running on the PaaS; Keep appointment
times in the clinic's local time; Know what became of an SMS sent through
the Europe provider; Record each reminder attempt once.

---

### Let staff stop SMS to a patient

Slice 2, vertical.

As a clinic owner, I need staff to be able to mark a patient "no SMS
reminders", so that patients who don't want texts get none.

Out of scope: patients setting the mark themselves.

Acceptance:

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient P whose mobile number has a European country code

Scenario: a marked patient gets no reminder
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When a staff member marks P "no SMS reminders" on P's record
  And the time reaches 2027-03-09 11:00
  Then the Europe provider has received no SMS for P

Scenario: clearing the mark lets reminders go out again
  Given P marked "no SMS reminders"
  And P booked at C on 2027-03-01 for 2027-03-10 10:00
  When a staff member clears the mark on 2027-03-02
  And the time reaches 2027-03-09 10:00
  Then the Europe provider has received one 24-hour reminder for P
```

Black-box: "a marked patient gets no reminder".

Depends on: Remind a patient 24 hours before their appointment.

---

### Remind patients whose numbers are outside Europe

Slice 3, vertical.

As a clinic owner, I need patients whose numbers are outside Europe reminded
through the rest-of-world provider, so that they miss fewer appointments too.

Acceptance:

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient Q whose country code is not in the Europe table
  And Q booked at C on 2027-03-01 for 2027-03-10 10:00

Scenario: the reminder goes through the rest-of-world provider
  When the time reaches 2027-03-09 10:00
  Then the rest-of-world provider has received one 24-hour reminder for Q
  And the Europe provider has received no SMS for Q

Scenario: a timeout is never retried
  Given the rest-of-world provider times out on every send
  When the time reaches 2027-03-09 10:05
  Then the rest-of-world provider was asked once

Scenario: a provider error is retried
  Given the rest-of-world provider answers its first send with a server error
  When the time reaches 2027-03-09 10:01
  Then the rest-of-world provider was asked twice
  And Q has received one 24-hour reminder
```

- The rest-of-world adapter passes the same compliance suite as the Europe adapter, except the key-repeat case

Black-box: "the reminder goes through the rest-of-world provider".

Depends on: Remind a patient 24 hours before their appointment.

---

### Remind a patient at 08:00 on the day of their appointment

Slice 4, vertical.

As a clinic owner, I need each patient sent an SMS at 08:00 clinic time on
the day of their appointment, so that fewer appointments are missed.

Acceptance:

```gherkin
Scenario Outline: the 08:00 reminder goes out once, within its window
  Given clinic K with local time <offset>, switched on for reminders
  And P booked at K at <booked> for <appointment>
  When the run first passes at <pass> at K
  Then the Europe provider has received <count> 08:00 reminders for P

  Examples:
    | offset    | booked           | appointment      | pass             | count |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 07:59 | 0     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 08:00 | 1     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 09:00 | 1     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 09:01 | 0     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 08:00 | 2027-03-10 08:00 | 0     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 07:30 | 2027-03-10 08:00 | 0     |
    | UTC+02:00 | 2027-03-10 07:59 | 2027-03-10 10:00 | 2027-03-10 08:00 | 1     |
    | UTC+02:00 | 2027-03-10 08:01 | 2027-03-10 10:00 | 2027-03-10 08:02 | 0     |
    | UTC+09:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 08:00 | 1     |
    | UTC-10:00 | 2027-03-01 09:00 | 2027-03-10 20:00 | 2027-03-10 08:00 | 1     |
```

- The 08:00 reminder holds the clinic's name, the appointment's local time and the clinic's phone, as the 24-hour one does

Black-box: none; the epic's happy path shows it.

Depends on: Remind a patient 24 hours before their appointment.

---

### Tell a patient when a reminded appointment is moved or cancelled

Slice 5, vertical.

As a clinic owner, I need a patient who was already reminded told of a move
or a cancellation, so that they don't come at a time that no longer holds.

Acceptance:

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient P whose mobile number has a European country code
  And P booked at C on 2027-03-01 for 2027-03-10 10:00
  And P's 24-hour reminder sent at 2027-03-09 10:00

Scenario: a move is told once, with the new time
  When a receptionist moves P's appointment to 2027-03-12 14:30 at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then the Europe provider has received one moved notice for P
  And it holds "14:30"
  And it holds "Northside Clinic"
  And it holds "010 555 0100"

Scenario: a cancellation is told with the cancelled time
  When a receptionist cancels P's appointment at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then the Europe provider has received one cancelled notice for P holding "10:00"

Scenario: each move gets its own notice
  When a receptionist moves P's appointment to 2027-03-12 14:30 at 2027-03-09 12:00
  And a receptionist moves it to 2027-03-12 16:00 at 2027-03-09 13:00
  And the time reaches 2027-03-09 13:05
  Then the Europe provider has received two moved notices for P
  And the first holds "14:30"
  And the second holds "16:00"

Scenario: staff moving many appointments at once tells each patient
  Given patient R booked at C on 2027-03-01 for 2027-03-10 11:00
  And R's 24-hour reminder sent at 2027-03-09 11:00
  When staff move P's appointment to 2027-03-12 14:30 and R's to 2027-03-12 15:30 in one bulk move at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then P has received one moved notice holding "14:30"
  And R has received one moved notice holding "15:30"

Scenario: a patient marked "no SMS reminders" gets no notice
  Given P marked "no SMS reminders" on 2027-03-09 11:00
  When a receptionist cancels P's appointment at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then the Europe provider has received no notice for P

Scenario: a move before any reminder gets no notice
  Given patient S booked at C on 2027-03-01 for 2027-03-20 10:00
  When a receptionist moves S's appointment to 2027-03-21 10:00 on 2027-03-02
  And the time reaches 2027-03-02 12:00
  Then the Europe provider has received no SMS for S
```

- A notice is also sent when the earlier reminder is "may have been sent" (a rest-of-world timeout)

Black-box: "staff moving many appointments at once tells each patient".

Constraints:
- A notice's once-only key is the appointment, the kind of notice and the appointment start the change produced.

Depends on: Let staff stop SMS to a patient; Remind patients whose numbers
are outside Europe.

---

### Show staff the reminders that did not reach a patient

Slice 6, vertical.

As a clinic owner, I need staff to see each reminder that didn't reach its
patient, so that they can phone the patient before the appointment.

Acceptance:

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient P whose mobile number has a European country code
  And P booked at C on 2027-03-01 for 2027-03-10 10:00

Scenario Outline: a reminder that did not reach the patient is listed with its status
  Given P's 24-hour reminder <cause>
  When a staff member of C opens the failed-reminders list on C's admin page at 2027-03-09 12:00
  Then it lists P's 24-hour reminder for 2027-03-10 10:00 as "<status>"

  Examples:
    | cause                                   | status             |
    | was rejected by the provider            | rejected           |
    | got provider errors for 30 minutes      | failed             |
    | was not attempted within 60 minutes     | not sent           |
    | timed out at the rest-of-world provider | may have been sent |

Scenario Outline: an entry stays until the appointment starts
  Given P's 24-hour reminder was rejected by the provider
  When a staff member of C opens the list at <time>
  Then P's reminder is <shown>

  Examples:
    | time             | shown  |
    | 2027-03-10 09:59 | listed |
    | 2027-03-10 10:00 | absent |

Scenario: a sent reminder is not listed
  Given P's 24-hour reminder was sent
  When a staff member of C opens the list at 2027-03-09 12:00
  Then the list is empty

Scenario: another clinic's staff do not see C's reminders
  Given P's 24-hour reminder was rejected by the provider
  When a staff member of clinic D only opens D's list at 2027-03-09 12:00
  Then the list is empty
```

- Failed 08:00 reminders and failed change notices are listed the same way, each with its kind
- Managers of C see the same list

Black-box: the "rejected" row.

Depends on: Remind patients whose numbers are outside Europe; Remind a
patient at 08:00 on the day of their appointment; Tell a patient when a
reminded appointment is moved or cancelled.

---

### Show managers each day's due, sent and failed reminders

Slice 7, vertical.

As a clinic owner, I need managers to see each day's reminder counts per
clinic, so that they notice when reminders stop reaching patients.

Acceptance:

```gherkin
Background:
  Given clinic C "Northside Clinic" with local time UTC+02:00
  And manager M of C

Scenario Outline: each reminder counts once, by what became of it
  Given a <kind> for a patient at C, due 2027-03-09 10:00, that <case>
  When M opens C's reminder counts at 2027-03-10 09:00
  Then the 2027-03-09 row for <kind> shows due <due>, sent <sent>, failed <failed>, may have been sent <maybe>

  Examples:
    | kind             | case                                       | due | sent | failed | maybe |
    | 24-hour reminder | was sent                                   | 1   | 1    | 0      | 0     |
    | 24-hour reminder | was rejected                               | 1   | 0    | 1      | 0     |
    | 24-hour reminder | got provider errors for 30 minutes         | 1   | 0    | 1      | 0     |
    | 24-hour reminder | was not attempted within 60 minutes        | 1   | 0    | 1      | 0     |
    | 24-hour reminder | timed out at the rest-of-world provider    | 1   | 0    | 0      | 1     |
    | 24-hour reminder | is for a patient with no mobile number     | 0   | 0    | 0      | 0     |
    | 24-hour reminder | is for a patient marked "no SMS reminders" | 0   | 0    | 0      | 0     |
    | 08:00 reminder   | was sent                                   | 1   | 1    | 0      | 0     |
    | change notice    | was sent                                   | 1   | 1    | 0      | 0     |

Scenario Outline: a reminder counts on the clinic's local date
  Given clinic K with local time <offset> and manager N of K
  And a 24-hour reminder at K, due <due at K>, that was sent
  When N opens K's reminder counts at 2027-03-11 09:00 at K
  Then the 2027-03-09 row for 24-hour reminders shows due 1

  Examples:
    | offset    | due at K         |
    | UTC+02:00 | 2027-03-09 00:30 |
    | UTC-05:00 | 2027-03-09 22:00 |

Scenario: the counts cover the last 30 local days
  When M opens C's reminder counts at 2027-03-31 09:00
  Then the first row is 2027-03-02
  And the last row is 2027-03-31

Scenario: another clinic's manager does not see C's counts
  Given manager N of clinic D only
  When N opens the reminder counts
  Then no row for C is shown
```

- A reminder due later today counts as due and under no other column

Black-box: the "was sent" row for 24-hour reminders.

Depends on: Show staff the reminders that did not reach a patient.

---

### Change which provider serves a region

Slice 8, vertical.

As a clinic owner, I need our staff to change which provider serves a
region, so that a provider can be switched without a deploy.

Acceptance:

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient P whose mobile number has a European country code

Scenario: a switched region sends through its new provider
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When our staff set the Europe region to the rest-of-world provider in the Django admin on 2027-03-05
  And the time reaches 2027-03-09 10:00
  Then the rest-of-world provider has received one 24-hour reminder for P
  And the Europe provider has received no SMS for P

Scenario: a code added to the Europe table routes to the Europe provider
  Given patient Q whose country code is not in the Europe table
  And Q booked at C on 2027-03-01 for 2027-03-10 10:00
  When our staff add Q's country code to the Europe table on 2027-03-05
  And the time reaches 2027-03-09 10:00
  Then the Europe provider has received one 24-hour reminder for Q

Scenario: a retry stays with the provider of the first attempt
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  And the Europe provider times out on the first send at 2027-03-09 10:00
  When our staff set the Europe region to the rest-of-world provider at 2027-03-09 10:00:30
  And the time reaches 2027-03-09 10:01
  Then the Europe provider was asked twice with one key
  And the rest-of-world provider has received no SMS for P
```

Black-box: "a switched region sends through its new provider".

Depends on: Remind patients whose numbers are outside Europe.

---

## Dependencies

| Story | Depends on |
|---|---|
| Show the reminder worker running on the PaaS | – |
| Keep appointment times in the clinic's local time | – |
| Know what became of an SMS sent through the Europe provider | – |
| Record each reminder attempt once | – |
| Remind a patient 24 hours before their appointment | the four above |
| Let staff stop SMS to a patient | Remind a patient 24 hours before their appointment |
| Remind patients whose numbers are outside Europe | Remind a patient 24 hours before their appointment |
| Remind a patient at 08:00 on the day of their appointment | Remind a patient 24 hours before their appointment |
| Tell a patient when a reminded appointment is moved or cancelled | Let staff stop SMS to a patient; Remind patients whose numbers are outside Europe |
| Show staff the reminders that did not reach a patient | Remind patients whose numbers are outside Europe; Remind a patient at 08:00 on the day of their appointment; Tell a patient when a reminded appointment is moved or cancelled |
| Show managers each day's due, sent and failed reminders | Show staff the reminders that did not reach a patient |
| Change which provider serves a region | Remind patients whose numbers are outside Europe |

What can run in parallel:
- The first four stories run in parallel: booking, `sms` and `reminders` are
  separate apps with their own migrations.
- After the 24-hour reminder lands, "Let staff stop SMS to a patient",
  "Remind patients whose numbers are outside Europe" and "Remind a patient at
  08:00 on the day of their appointment" can run in parallel. The 08:00 and
  outside-Europe stories both change the reminder run's pass, so land one
  before the other is merged.
- "Change which provider serves a region" can run beside the change-notice,
  staff-list and counts stories.

Release gate: the Lisbon clinics are switched on only after "Show managers
each day's due, sent and failed reminders" and the slice 0 alert have
shipped (t101, t112).
