# Epic: SMS reminders for patients

As a clinic owner, I need my patients reminded by SMS before each
appointment, so that fewer appointment slots are lost to no-shows.
(Owner, t1.)

What is true after it ships (owner, t3): patients at the clinics we
switch on get an SMS 24 hours before their appointment and another at
08:00 clinic-local time on the day, matching any moves or
cancellations, and managers can see per clinic how many reminders were
due, sent and failed each day.

## Out of scope

Owner, t4:

- Patients replying to the SMS (to confirm, cancel or reschedule).
- Reminders by email, push or any channel other than SMS.
- Two receptionists booking the same slot; that is a separate problem.
- Reminders for anything other than appointments (recalls, follow-ups,
  billing).
- Any change to how appointments are booked or moved, beyond keeping
  reminders in step with them.

Also out of scope, by the owner's answers:

- An extra "moved" or "cancelled" SMS after a reminder has gone out (t71).
- Patients opting out of SMS (t78).
- Resending a failed reminder, automatically or by a button (t23).
- Exporting the report, or alerts to managers (t24).
- Delivery receipts: "sent" means the provider accepted the message (t69).

## Code facts (from the owner; no code was available in the session)

- Appointments are in the Django app `appointments`. Receptionists book,
  move and cancel on `/clinic/<id>/appointments/`. A move edits the same
  row (new start, possibly a new doctor). A cancel sets the status to
  cancelled, and the row stays. (t16, t58)
- The bulk move is a staff page that moves every selected appointment
  in one request and one transaction, editing each row in place like a
  single move. (t17)
- `Clinic` has `name`, `phone_number`, `time_zone` (an IANA name) and a
  country. `Patient.phone_number` is stored as entered: mostly, but not
  reliably, in international format. Patients have no country or
  address. (t18, t58)
- Start times are a `DateTimeField` with `USE_TZ=True`, stored as UTC.
  Receptionists book in clinic-local time. (t59)
- Roles: receptionist and manager. Each staff user belongs to exactly
  one clinic. (t19)
- `/clinic/<id>/admin/` can be opened only by that clinic's receptionists
  and managers. (t60)
- Nothing sends SMS today. There are accounts with both providers.
  Neither provider takes an idempotency key; both offer a status lookup
  by message id. (t57, t61)
- Alerting available: Sentry and PaaS log alerts. (t79)

## Verification

Entry points and observation:

- Reminders going out: the receptionist's appointment pages and the
  staff bulk-move page set up the appointments; the reminder run is
  driven with a clock the test sets and moves forward. What is observed
  is the messages the stubbed SMS providers received.
- Reminders report: `GET /clinic/<id>/reminders/`, observed through its
  response.

Decisions:

| Decision | Who decided |
|---|---|
| End-to-end tests are written in Python | t5, prompt: "It is written in Python with Django" |
| Unit tests run in Python with pytest and pytest-django | t6, the session's pick: standard Django test tooling |
| Postgres and the reminder run are real in black-box tests; the two providers are stubbed at their HTTP boundary | t7, testing__black-box-integration#real-inside-stub-outside |
| Each provider gets consumer contract tests of only the send call and the responses we act on (accepted, timeout, number rejected, unavailable) | t8, testing__contract#identify-what-you-use |
| Those contract tests run against a stub of each provider | t9, testing__contract#tests-against-stub |
| Both provider adapters pass one shared compliance suite, each through its own factory | t10, compliance-test-suites#two-implementations-one-contract |
| Which reminder is due at a given moment is unit-tested with "now" passed in as data | t11, time-in-tests#how-tests-get-times |
| Black-box tests run the reminders with a clock the test sets and moves forward; not fixed data, because the subject is time passing | t12, time-in-tests#how-tests-get-times |
| That clock is passed in as a collaborator where the run is built in the test; no shipped code reads a setting that overrides "now" | t13, time-in-tests#controlled-clock-as-collaborator |
| When each reminder is due, the message text, reading numbers, the provider choice and the daily counts are proven in unit tests, not through the entry point | t14, testing#push-tests-down |
| Two boundaries, with one happy and one unhappy black-box scenario each | t15, testing#budget-each-layer |
| Unhappy path for reminders: the bulk move | owner, t21 |
| Unhappy path for the report: another clinic's manager is refused (it exposes data) | owner approved, t27 |
| A user from another clinic gets 403 | t56, the session's pick: Django's default permission refusal |

Unit tests of time-of-day logic use a zone east of UTC and one west of
it, and the clock-reading path runs under a machine zone on each side
(utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones).

What each actor does next with each output:

- Failed reminder → staff see it in a list on `/clinic/<id>/admin/` with
  the reason, phone the patient and fix the number. Nothing is resent.
  (owner, t23)
- A day's counts for a clinic → the manager compares due against sent
  and failed, and asks staff about the failures. (owner, t24)
- Reminder SMS → the patient comes, or phones the clinic. (owner, t25)

Feature-level scenarios. Owner approved them all: t20, t22, t26, t27.

```gherkin
Scenario: a booked patient gets both reminders, once each
  Given clinic C switched on for reminders, in time zone "Etc/GMT-2"
  And patient P with phone number "+447700900123"
  And a receptionist booked P at C for 2031-03-11 14:00 clinic time
  When time passes from 2031-03-09 12:00 to 2031-03-11 14:00 clinic time
  Then the SMS provider received a reminder to "+447700900123" at 2031-03-10 14:00 clinic time
  And it received a reminder to "+447700900123" at 2031-03-11 08:00 clinic time
  And it received no other message to "+447700900123"

Scenario: a bulk move is reminded at the new time only
  Given clinic C switched on for reminders, in time zone "Etc/GMT-2"
  And patient P with phone number "+447700900123"
  And a receptionist booked P at C with doctor D for 2031-03-11 14:00 clinic time
  And staff bulk-moved doctor D's appointments on 2031-03-11 to 2031-03-13, same times
  When time passes from 2031-03-09 12:00 to 2031-03-13 14:00 clinic time
  Then the SMS provider received a reminder to "+447700900123" at 2031-03-12 14:00 clinic time
  And it received a reminder to "+447700900123" at 2031-03-13 08:00 clinic time
  And it received no other message to "+447700900123"

Scenario: a manager sees a day's reminders for their clinic
  Given clinic C switched on for reminders
  And three appointments at C on 2031-03-11 whose reminders fall due on 2031-03-10
  And the SMS provider rejects the phone number of one of those patients
  When time passes to the end of 2031-03-10 clinic time
  And a manager of C opens the reminders report for C
  Then the row for 2031-03-10 shows due 3, sent 2, failed 1

Scenario: a manager cannot see another clinic's reminders
  Given clinic C switched on for reminders
  And clinic B
  And a manager of B
  When the manager of B opens the reminders report for C
  Then the response is 403 Forbidden
```

Black-box: these four scenarios, two per boundary.

## Design

### Architecture

Each line gives what was decided, then who decided it.

Capabilities and packages:

- The feature adds two capabilities beside the existing `appointments`:
  reminders, and sending one SMS through a provider. — t28,
  domain-first-packaging#identify-domains
- The reminders capability is the Django app `reminders`. — t29, prompt:
  "Owners want SMS reminders for patients"
- The SMS capability is the Django app `sms`. — t82, the session's pick,
  owner deferred: it is the clinics' own word for it.
- Neither `reminders` nor `sms` imports the other. The reminder run
  coordinates the two. — t30, domain-first-packaging#no-sibling-domain-imports
- The worker is the management command `run_reminders`, in a
  coordinating module that wires `appointments`, `reminders` and `sms`
  together. — t95, domain-first-packaging#no-sibling-domain-imports
- `reminders` exports only the run, the daily counts and the failures
  list. — t52, intentionally-public#default-unexported
- Those exports are `reminders.send_due`, `reminders.daily_counts` and
  `reminders.failures`. — t53, domain-first-packaging#exports-extend-package-name
- `sms` exports only `sms.send` and the outcomes it returns. — t91,
  intentionally-public#default-unexported
- The outcomes are `sms.Sent`, `sms.Rejected`, `sms.TimedOut`,
  `sms.Unavailable` and `sms.InvalidNumber`. — t92,
  domain-first-packaging#exports-extend-package-name
- Each provider gets its own adapter behind one send interface, with no
  shared base class (two cases). — t89, earned-abstraction#keep-duplication-under-three

Compute and coordinate:

- Which reminders are due, the message text, the provider choice and
  the daily counts are pure functions of their data and "now". — t34,
  compute-or-coordinate#logic-apart-from-collaborators
- The reminder run is handed the clock, the `sms.send` collaborator and
  the appointment reader ready-made. — t35,
  testing__unit#collaborators-received-set-up
- The run reads the clock once per run and passes that instant on. —
  time-in-tests#clock-in-coordination-only

Data ownership:

- `appointments` owns appointment rows, and reminders only read them. —
  t31, boundary-communication#single-owner
- Reminders read appointments only through functions `appointments`
  exports: booked appointments starting in a window, and a locked read
  of one appointment. — t32, boundary-communication#remove-back-doors
- `reminders` owns the reminder records. The report and the failures
  list read them only through `reminders`' exports. — t33,
  boundary-communication#single-owner
- `sms` owns the country-to-provider table and the reading of phone
  numbers. — t90, boundary-communication#single-owner

Replay, once only, and concurrency:

- Before each send, the run stores a "reminder attempted" event naming
  the appointment, the kind, the start and the text. Then it calls the
  provider, then it stores the outcome. — t36,
  design-for-replay#act-only-after-stored
- A run skips any reminder that already has an attempted event for the
  same appointment, kind and start. — t37,
  design-for-replay#outside-effect-once-per-event
- A unique database constraint on appointment, kind and start refuses a
  second attempted event. — t38, prompt: "A patient never gets the same
  reminder twice"
- The run locks the appointment row while it checks the start and
  stores the attempted event, so a single or bulk move commits wholly
  before or after. — t39, prompt: "including when many are moved at once"
- A timed-out send is not retried; staff see "timed out, may have been
  sent". — owner, t67: "A duplicate is worse than a missed reminder."
- An attempt that still has no outcome after 10 minutes is recorded as
  failed with "outcome unknown, may have been sent" and is never
  resent. — t94, from t67
- The providers' status lookup is not used. — t93, from t69 ("sent"
  means the provider accepted it). A timeout returns no message id to
  look up anyway.
- When the provider definitely did not take the message (connection
  refused, or a server error before acceptance), it is retried on each
  run within the lateness window, then marked failed with "provider
  unavailable". — owner, t68
- A rejected number is permanent and is not retried. — owner, t67/t68
- No input comes from a system the feature does not own. The providers
  answer each send synchronously. So there is no acknowledgement, no
  copy and no loss to decide. Besides the sends, the feature changes
  nothing at the providers. — owner, t74

Time:

- The 24-hour reminder is due 24 hours of elapsed time before the
  start; not the same clock time the day before, which DST shifts. —
  t40, prompt: "a reminder 24 hours before their appointment"
- The 08:00 reminder and the report's days are computed in the clinic's
  own time zone, read from `Clinic.time_zone`. Why: patients and
  managers read them on the clinic's clock. — t41,
  utc-computation#utc-unless-one-zone-matters
- Every other instant is converted to UTC where it enters, the clock
  included. — t42, utc-computation#convert-to-utc-on-entry
- Appointments keep their booked clinic-local date and time plus the
  clinic's zone name, alongside the UTC field, and the instant the start
  was last set. Receptionists book and move as today; the UTC field is
  still written for existing pages. — t81,
  utc-computation#utc-unless-one-zone-matters (the owner handed t59
  back; the rule decides it)
- A reminder goes out from its due time until 2 hours after, and never
  once the appointment has started. Otherwise it is failed with "not
  sent in time". — owner, t65
- The 24-hour reminder is skipped for anything booked less than 24
  hours ahead. A same-day booking made after 08:00 gets no 08:00
  reminder. — owner, t64
- A move counts like a booking made at the moment of the move. — owner,
  t99
- The 08:00 reminder is skipped when the appointment starts at or
  before 08:00. — owner, t66
- The report counts each reminder on the clinic-local day it falls
  due. — t43, from t3

Message, numbers and providers:

- Text: "Reminder: your appointment at {clinic name} is on {Tue 11
  Mar} at {14:00}. Call {clinic phone} to change it." There is no
  doctor's name, so a change of doctor alone sends nothing new. — owner,
  t77
- Every reminder is in English. — t86, the session's pick, owner
  deferred: the only approved text. Patients of the Lisbon clinics get
  English until a language is decided.
- A number is read in its country code. A number without one is read as
  being in its clinic's country. — owner, t72
- A missing or unreadable number is not sent, and is failed with "no
  valid phone number". — owner, t70
- The provider is chosen by the number's country from a
  country-to-provider table in Django admin, with a default provider for
  countries not listed. Admin users edit it, and no deploy is needed.
  "Europe" is the set of countries mapped to the Europe provider. —
  owner, t73

Rollout, flags and signals:

- Each clinic gets an on/off switch, off by default, turned on one
  clinic at a time by our team in Django admin. — t46,
  flag-your-changes#activate-progressively; owner, t75
- The switch is a long-lived targeting flag kept after rollout, because
  a clinic must be able to stop SMS. — t84,
  flag-your-changes#name-and-classify-flag (the owner handed t76 back;
  the rule decides it)
- The switch is `Clinic.sms_reminders`; true means reminders are
  sent. — t85, flag-your-changes#name-and-classify-flag
- The report and the failures list have no code flag; access is by role
  and clinic. — t47, flag-your-changes#decide-what-needs-flag
- The report is at `/clinic/<id>/reminders/`. — t55, the session's pick:
  matches the appointments page's path
- Managers of the clinic only. — owner, t100
- The report shows the last 14 clinic-local days, today first. Today's
  row may be partial. — owner, t101
- The report always shows due beside sent and failed. — t44,
  dont-fly-blind#vanity-metrics
- Each run and each send log one structured event with the clinic,
  appointment, kind, provider and outcome. — t45,
  dont-fly-blind#no-failure-signals
- A PaaS log alert fires when no run has completed for 10 minutes, and
  send errors go to Sentry. — t96, owner t79
- The first clinics to switch on are the two in Lisbon. — owner, t80

Shipping and slicing:

- Each slice ships as its own deploy and does nothing until a clinic is
  switched on. — t50, many-more-much-smaller-steps#shared-rollback-fate
- No story mixes restructuring existing code with new behaviour. — t51,
  many-more-much-smaller-steps#mixed-structural-behavioral
- The runner is a second, long-running worker process that runs every
  minute. — t83, the session's pick, owner deferred: 08:00 and the
  2-hour window need minute steps
- There is a slice 0: a worker process the app has never run. It runs
  and reports, and sends nothing. — t48, thin-vertical-slice#needs-slice-zero
- The feature is cut by part, with each part the prompt names as its own
  vertical slice. — t49, thin-vertical-slice#one-slice-not-split
- The bulk move has no story of its own; its scenarios are in the
  move-or-cancel story, because it edits rows like a single move. —
  t97, owner fact t17
- Reading numbers without a country code is its own slice right after
  slice 1, before Lisbon is switched on. — t98, from t72
- Slice 1 is the 24-hour reminder, sent only through the Europe
  provider. — t87, the session's pick, owner deferred: Lisbon goes
  first, and it is in Europe.
- Choosing the provider by region is the last slice. — t88, the
  session's pick, owner deferred: Lisbon needs only the Europe provider.
- The feature's reasoning is kept once, in this design section. — t54,
  say-it-once#feature-reasoning-in-design-doc

Slice marks, in order:

| Slice | Story | Mark |
|---|---|---|
| 0 | Run reminder work in the background beside the web app | slice 0 |
| — | Keep each appointment's booked clinic time and when it was set | structural |
| 1 | Text each patient 24 hours before their appointment | vertical, the walking skeleton |
| 2 | Reach a patient whose number was entered without a country code | vertical |
| 3 | Text each patient at 08:00 clinic time on the day of their appointment | vertical |
| 4 | Keep reminders in step with a moved or cancelled appointment | vertical |
| 5 | Show staff each reminder that did not go out, and why | vertical |
| 6 | Keep trying a provider that is briefly unavailable | vertical |
| 7 | Show managers how a clinic's reminders went each day | vertical |
| 8 | Send each reminder through the provider for its number's country | vertical |

No cut was made because something was too large to review, so there is
no size reason to record. The move-or-cancel story handles concurrency,
so it is held to about 250 changed lines.

### Shared contracts (decided once, so parallel stories don't collide)

- Reminder kinds: `24h` and `0800`. Reminder key: appointment, kind and
  start (local start plus zone).
- Failure reasons, spelled exactly: "number rejected by provider",
  "timed out, may have been sent", "no valid phone number", "not sent
  in time", "outcome unknown, may have been sent", "provider
  unavailable".
- Migrations: the structural story adds the appointment fields; slice 1
  adds the reminder event table, its unique constraint and
  `Clinic.sms_reminders`; the provider-table migration belongs to the
  last slice. Each story numbers its migration after the one it depends
  on.

---

# Stories

## Run reminder work in the background beside the web app

Slice 0. For the people who run the app: a worker process runs every
minute beside the web process and reports each run. It sends no
reminders.

Acceptance:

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

- The PaaS process file declares the worker `run_reminders` beside the
  web process.

Black-box: none; both scenarios are observed on the deployed app.

Notes: `run_reminders` lives in the coordinating module that wires
`appointments`, `reminders` and `sms`.

## Keep each appointment's booked clinic time and when it was set

Structural: stores each appointment's start as clinic-local date and
time plus the clinic's zone name, and the instant that start was last
set, alongside the existing UTC field. "Text each patient 24 hours
before their appointment" needs it.

Acceptance:

- Every existing test passes unchanged.
- After the migration, every existing appointment holds its clinic-local
  start and its clinic's zone name, converted from its UTC start.
- Booking, moving one appointment and the bulk move each write the local
  start, the zone name and the instant the start was set, alongside the
  UTC start.

Constraints:

- Existing appointments take the migration's instant as "start set at".
  No clinic is switched on yet, so this changes no reminder.

Depends on: Run reminder work in the background beside the web app.

## Text each patient 24 hours before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need each patient texted 24 hours before their
appointment, so that fewer slots are lost to no-shows.

Out of scope: the 08:00 reminder; numbers without a country code;
listing failures for staff; choosing a provider by region. Every
reminder goes through the Europe provider until "Send each reminder
through the provider for its number's country" lands.

Acceptance:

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

- Django admin shows an "SMS reminders" switch on each clinic, off for
  every existing clinic.

Black-box: the epic's reminders happy path, up to its first reminder.

Constraints:

- The "reminder attempted" event is committed before the provider is
  called, and the outcome is stored after the call.
- A unique constraint on appointment, kind and start refuses a second
  attempted event.
- The run reads the clock once per run and passes that instant to the
  due computation.

Depends on: Run reminder work in the background beside the web app;
Keep each appointment's booked clinic time and when it was set.

Notes:

- The Europe adapter starts the shared compliance suite with its own
  factory, and its contract tests run against its stub.

## Reach a patient whose number was entered without a country code

As a clinic owner, I need a number entered in national form read as
being in the clinic's country, so that patients whose numbers were
typed locally get their reminders too.

Out of scope: listing unreadable numbers for staff.

Acceptance:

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

Depends on: Text each patient 24 hours before their appointment.

Notes: Number reading lives in `sms`, which owns it.

## Text each patient at 08:00 clinic time on the day of their appointment

As a clinic owner, I need each patient texted at 08:00 clinic time on
the day of their appointment, so that the patient is reminded on the
morning of their appointment.

Acceptance:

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

## Keep reminders in step with a moved or cancelled appointment

As a clinic owner, I need reminders to follow each appointment's
current time and status, so that patients come at the time their
appointment has now.

Out of scope: any extra "moved" or "cancelled" text.

Acceptance:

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

Scenario Outline: a short-notice move is treated like a new booking
  Given a receptionist moved P's appointment at <moved at> to <new start>, clinic time
  When time passes from <moved at> to <new start>, clinic time
  Then the SMS provider received <count> messages to "+447700900123" after <moved at>

  Examples:
    | moved at         | new start        | count |
    | 2031-03-10 12:00 | 2031-03-11 12:00 | 2     |
    | 2031-03-10 12:01 | 2031-03-11 12:00 | 1     |
    | 2031-03-11 07:00 | 2031-03-11 15:00 | 1     |
    | 2031-03-11 08:30 | 2031-03-11 15:00 | 0     |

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

Black-box: the epic's reminders unhappy path, the bulk move.

Constraints:

- The run locks the appointment row while it checks the start and
  stores the attempted event, so a single or bulk move commits wholly
  before or after.

Depends on: Text each patient at 08:00 clinic time on the day of their
appointment.

## Show staff each reminder that did not go out, and why

As a receptionist, I need each reminder that did not go out listed with
its reason, so that I can phone the patient and fix their number.

Acceptance:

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

## Keep trying a provider that is briefly unavailable

As a clinic owner, I need a reminder retried while its provider cannot
take it, so that a short outage does not cost a reminder.

Acceptance:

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

## Show managers how a clinic's reminders went each day

As a clinic manager, I need each day's due, sent and failed reminder
counts for my clinic, so that I can see whether reminders are working.

Out of scope: exporting the counts; alerts to managers.

Acceptance:

```gherkin
Scenario: a manager sees a day's reminders for their clinic
  Given clinic C switched on for reminders
  And three appointments at C on 2031-03-11 whose reminders fall due on 2031-03-10
  And the SMS provider rejects the phone number of one of those patients
  When time passes to the end of 2031-03-10 clinic time
  And a manager of C opens the reminders report for C
  Then the row for 2031-03-10 shows due 3, sent 2, failed 1

Scenario: a reminder counts on the clinic's day it fell due
  Given clinic C in time zone "Etc/GMT-2", switched on for reminders
  And a receptionist booked an appointment at C at 2031-03-01 10:00 for 2031-03-11 00:30, clinic time
  And the reminder run sent its 24-hour reminder at 2031-03-10 00:30, clinic time
  When a manager of C opens the reminders report for C at 2031-03-10 12:00, clinic time
  Then the row for 2031-03-10 shows due 1, sent 1, failed 0
  And the row for 2031-03-09 shows due 0, sent 0, failed 0

Scenario: today's row counts what is still to come
  Given clinic C in time zone "Etc/GMT-2", switched on for reminders
  And a receptionist booked an appointment at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  And the reminder run sent its 08:00 reminder at 2031-03-11 08:00, clinic time
  And a receptionist booked an appointment at C at 2031-03-01 10:00 for 2031-03-12 14:00, clinic time
  When a manager of C opens the reminders report for C at 2031-03-11 09:00, clinic time
  Then the row for 2031-03-11 shows due 2, sent 1, failed 0

Scenario: the report shows the last 14 days, today first
  Given clinic C in time zone "Etc/GMT-2", switched on for reminders
  When a manager of C opens the reminders report for C at 2031-03-20 12:00, clinic time
  Then the first row is for 2031-03-20
  And the last row is for 2031-03-07
  And the report has 14 rows

Scenario Outline: only the clinic's own managers see its report
  Given clinic C switched on for reminders
  And clinic B
  And <user>
  When <user> opens the reminders report for C
  Then the response is 403 Forbidden

  Examples:
    | user               |
    | a manager of B     |
    | a receptionist of C |
```

Black-box: the epic's report pair: "a manager sees a day's reminders for
their clinic" and "a manager cannot see another clinic's reminders".

Constraints:

- A reminder not due because of the short-notice rules counts as due on
  no day.

Depends on: Show staff each reminder that did not go out, and why.

## Send each reminder through the provider for its number's country

As a clinic owner, I need each reminder sent through the provider set
for its number's country, so that we can change providers per region
without a deploy.

Acceptance:

```gherkin
Scenario Outline: the provider follows the number's country
  Given the provider table maps PT and GB to the Europe provider and every other country to the rest-of-world provider
  And clinic C in country PT and time zone "Europe/Lisbon", switched on for reminders
  And patient P with phone number <entered>
  And a receptionist booked P at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the <provider> received a message to <sent to>

  Examples:
    | entered         | sent to         | provider               |
    | "912345678"     | "+351912345678" | Europe provider        |
    | "+447700900123" | "+447700900123" | Europe provider        |
    | "+12025550123"  | "+12025550123"  | rest-of-world provider |

Scenario: changing a country's provider takes effect without a deploy
  Given the provider table maps GB to the Europe provider
  And clinic C in country PT and time zone "Europe/Lisbon", switched on for reminders
  And patient P with phone number "+447700900123", booked at C at 2031-03-01 10:00 for 2031-03-11 14:00, clinic time
  And an admin user changed GB to the rest-of-world provider on 2031-03-05
  When the reminder run passes at 2031-03-10 14:00, clinic time
  Then the rest-of-world provider received a message to "+447700900123"
  And the Europe provider received no message to "+447700900123"
```

- Django admin lists the country-to-provider table and its default
  provider. Only admin users can edit it.

Black-box: none.

Depends on: Keep trying a provider that is briefly unavailable.

Notes:

- The rest-of-world adapter joins the compliance suite with its own
  factory and gets its own contract tests against its stub.

---

# Dependency summary

1. Run reminder work in the background beside the web app
2. Keep each appointment's booked clinic time and when it was set
3. Text each patient 24 hours before their appointment
4. Then, in parallel: Reach a patient whose number was entered without
   a country code, and Text each patient at 08:00 clinic time on the
   day of their appointment
5. Keep reminders in step with a moved or cancelled appointment (after
   the 08:00 story)
6. Show staff each reminder that did not go out, and why
7. Then, in parallel: Keep trying a provider that is briefly
   unavailable, and Show managers how a clinic's reminders went each day
8. Send each reminder through the provider for its number's country
   (after the retry story: both change the `sms` send path)

Switch on the Lisbon clinics once stories 1 to 6 have landed: the
Lisbon numbers need national-number reading, and staff need the
failures list.
