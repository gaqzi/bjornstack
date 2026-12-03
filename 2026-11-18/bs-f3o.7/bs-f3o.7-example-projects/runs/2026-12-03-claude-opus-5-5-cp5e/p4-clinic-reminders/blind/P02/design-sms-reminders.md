# SMS appointment reminders

Status: approved by the owner (t95), with the session's calls t87–t94. Thread numbers (t1, t2, …) refer to
the definition session; each decision below names its source: the owner's
answer under a thread, the first prompt's words, a strategy step as
`<strategy>#<id>`, or the session's pick.

---

## Epic

As a clinic owner, I need each patient reminded by SMS before their
appointment, so that fewer patients miss their appointments. (t1)

What is true after it ships (t2): patients at clinics where it is switched on
get an SMS 24 hours before and at 08:00 clinic time on the day, and nobody has
to phone them.

### Out of scope

- Patients replying to an SMS to confirm, cancel or reschedule. (t3)
- Reminders by email, push notification or voice. (t3)
- Clinics writing or editing the reminder text themselves. (t3)
- Patients opting out of reminders. (t3)
- Two receptionists booking the same slot; two appointments in one slot each
  get their own reminders. (t50)
- A "send again" button for a failed reminder: a duplicate is worse than a
  missed reminder. (t16)

### Assumptions made in the user's absence

There is no code to read (t4). The owner asked for code facts to be recorded
as assumptions. Each story is written as if they hold.

- The Django project has a `Clinic` with a name and one time zone name (t4
  confirms the zone), a `Patient` with a mobile number that may be blank, and
  an `Appointment` with a patient, a clinic, a local start date and time (t4:
  "booked in the clinic's local time") and a status that is either booked or
  cancelled. Cancelling keeps the row. Affects 1c, S3, S4.
- Appointments do not record today when their current start was set. Slice
  1c starts recording it when an appointment is booked, and S3 does so when
  one is moved. Affects 1c, S3.
- Staff have an appointment page and a clinic admin page. Managers have a
  role scoped to their clinics. Operators use Django admin. Staff see only
  their own clinic. Affects 1c, S5, S6, S7.
- Staff move many appointments at once with an existing bulk-move action that
  sets each moved appointment's new start in one request. Affects S3.
- Each provider documents which of its responses means "number rejected".
  The vendors' names are not known to this file; the implementer names each
  client after its vendor. Affects 1b, S7.

### Open decisions for the user

None. Every item was answered by the owner or handed back and settled as
"the session's pick, owner deferred".

---

## Verification (the epic's acceptance)

Entry point and observation:

- The black-box tests drive the reminder run the way the scheduler starts it.
  They set up and read state through the staff pages over HTTP.
  (t5, testing__black-box-integration#enter-through-public-interface)
- Postgres and the reminder run run for real. Both SMS providers are stubbed
  at their HTTP boundary, and the stubs record every message they receive.
  (t6, testing__black-box-integration#real-inside-stub-outside)
- Each provider has consumer-side contract tests covering only send, timeout
  and number-rejected. (t7, testing__contract#identify-what-you-use)
- Both provider clients pass one shared compliance suite, written once beside
  their interface. Each client supplies its own factory.
  (t8, compliance-test-suites#shared-test-function)
- The E2E tests are written in Python. (t9, "It is written in Python with
  Django")
- The unit tests run in Python under pytest with pytest-django. (t10, the
  session's pick)
- Which reminders are due, given the appointments, what is recorded and
  "now", is tested with "now" passed in as data.
  (t11, time-in-tests#how-tests-get-times)
- The black-box tests control the clock. The clock is passed in where the
  reminder run is built, and nothing in the shipped program reads a test
  setting for the time. (t12, time-in-tests#controlled-clock-as-collaborator)
- These are proven in unit tests, not through the entry point:
  - due times in the clinic's zone, including DST and dates east and west
    of UTC;
  - provider choice;
  - what a move or cancel does to pending reminders;
  - failure classification.

  (t13, testing#push-tests-down, testing#layer-by-what-you-verify,
  utc-computation#test-east-and-west)
- The test dates are in 2040, far from any real run date. The zone in the
  scenarios is a bare UTC+02:00 offset and stands for no place.
  (time-in-tests#fixed-times-far-from-boundaries)

What the actor does with each output next:

- With a failed reminder (t16), staff see it in a list on the clinic's admin
  page, phone the patient and correct the number on the record. Any reminder
  still ahead goes to the corrected number. There is no "send again".
- With the reminder numbers (t17), managers see, per clinic and day, how many
  reminders were due, sent, failed and "may have arrived" (t82). If failures
  climb they contact whoever runs the app, and nothing more happens in the
  app.

The pair (t15 approved; testing#budget-each-layer,
testing__black-box-integration#one-happy-one-unhappy). The unhappy path is
the moved appointment (t14): a reminder naming the old time is a wrong
result the patient acts on and that cannot be unsent.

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

---

## Architecture (the epic's design)

### Capabilities and names

- Three capabilities: appointments (already exists), `reminders`, and `sms`
  (sending a text through the providers).
  (t18, domain-first-packaging#identify-domains)
- `reminders` is named after the prompt's noun. (t19, "SMS reminders for
  patients")
- `sms` is the session's pick, owner deferred (t52 → t66): it owns getting a
  text to a number, whoever supplies the service. The candidates were
  `texting`, `sms_routing`, `outbound_sms` and `messaging`.
  (domain-first-packaging#name-for-domain)
- The managers' daily counts and the staff failures list belong to
  `reminders`. (t20, "Managers can see whether reminders are working")
- `reminders` and `sms` never import each other. The reminder run, a
  coordinator, calls both. (t21, domain-first-packaging#no-sibling-domain-imports)
- `sms` exports `send` and the three failures `NumberRejected`, `NotSent` and
  `OutcomeUnknown`. (t67, domain-first-packaging#exports-extend-package-name)
- `reminders` exports `send_due`, `failures` and `daily_counts`.
  (t68, domain-first-packaging#exports-extend-package-name)
- Everything else stays unexported. (t46, intentionally-public#default-unexported)
- The management command is `send_due_reminders`. (t93, the session's pick)

### Computation apart from coordination

- Which reminders and notices are due, given the appointments, the records
  and "now", is a pure function. (t22, compute-or-coordinate#logic-apart-from-collaborators)
- Choosing the provider for a number from the routing table is a pure
  function. (t23, compute-or-coordinate#logic-apart-from-collaborators)
- The run receives its clock, appointment reader, SMS sender and record store
  already set up, and reads the clock once per run.
  (t24, testing__unit#collaborators-received-set-up, time-in-tests#clock-in-coordination-only)

### Ownership of shared data

- Appointments stay owned by the booking code. `reminders` reads them only
  through a function the booking code exposes, never through its tables.
  (t25, boundary-communication#remove-back-doors)
- That function gives each appointment's start, its status and the moment
  its current start was set. (t77, from t58)
- `reminders` owns the reminder records. The staff and manager pages read
  them through its exported functions. (t26, boundary-communication#single-owner)
- `sms` owns the routing table from country calling code to provider.
  (t27, boundary-communication#single-owner)

### Another case of existing work

- Nothing in the app sends SMS today (t55). The two provider clients are the
  first two cases. They implement one sending interface and share no base
  code. (earned-abstraction#search-before-implementing,
  earned-abstraction#keep-duplication-under-three)

### The rules

- A reminder is identified by its appointment, its kind and the start time
  it names. (t59) The kinds are `day-before`, `morning`, `change notice` and
  `cancel notice`. Notices are covered in S4.
- The day-before reminder is due 24 elapsed hours before the start (t30), but
  only if the current start was set before that moment. (t58)
- The morning reminder is due at 08:00 on the appointment's date in the
  clinic's zone (t31), but only if 08:00 is before the start and the current
  start was set before 08:00. (t58)
- Each run works out reminders from the appointments' current start and
  status, so a bulk move needs no handling of its own. (t28, the session's
  pick)
- When an appointment is cancelled, none of its unsent reminders go out. (t29)
- A reminder goes out at the first run at or after its moment. Its window
  closes when the appointment starts, or, for the day-before reminder, at the
  morning reminder's moment, whichever comes first. After the window closes
  it is recorded as "failed: too late". (t57, t94)
- Change and cancel notices:
  - At each run, when an appointment's current start differs from what the
    patient was last told, or the appointment was cancelled after they were
    told, the patient gets one notice. A change notice names the current
    start. (t60, t85)
  - "Last told" is the latest reminder or notice recorded as sent or "may
    have arrived". (t87, from t16)
  - A notice goes out only until the appointment's start. (t88, from t57)
- The texts:
  - Each kind has a fixed text naming the clinic, the date and the local
    start time. (t61)
  - Texts exist per kind and per language. Each clinic has a language
    setting. (t69, the session's pick, owner deferred)
  - A clinic can be switched on only when texts exist in its language.
    (t70, the session's pick, owner deferred)
  - The first texts are in the language of the two Lisbon clinics. (t71,
    from t64)
  - Dates follow the language's usual format, and times use a 24-hour clock.
    (t72, the session's pick, owner deferred)
  - The implementer drafts the wording, and the owner approves it in review
    before a clinic in that language is switched on. (t73, the session's
    pick, owner deferred)

### Zone and clock

- One clinic's clock decides what "08:00 on the day" means, so the clinic's
  zone is an input. Reminder moments are computed from the appointment's
  local date and time plus the clinic's zone name, and converted to UTC each
  time they are needed. (t32, utc-computation#utc-unless-one-zone-matters)
- Why this zone: "08:00 on the day of the appointment, in the clinic's local
  time" is read against the clinic's clock. Each clinic has one zone, set on
  the clinic. (t4)
- Every other instant, such as run times and sent-at times, is UTC from where
  it enters. (t33, utc-computation#convert-to-utc-on-entry)
- No time in this feature arrives from another source with its own offset, so
  no offset is kept. (utc-computation#keep-offset-people-read does not apply)

### Replay: what a run does after a stop

- Order for each send:
  1. Store an attempt record holding the reminder's key, the number, the
     provider and the text.
  2. Call the provider.
  3. Store the outcome.

  (t34, design-for-replay#act-only-after-stored)
- Attempt and outcome records are appended and never edited.
  (design-for-replay#events-unedited-tombstone-removal)
- An attempt from an earlier run with no outcome is recorded as "may have
  arrived" and never sent again. (t35, from t16)
- Postgres refuses two attempts with the same reminder key and try number,
  so overlapping runs cannot both send. (t36, from t16)
- A send that never reached the provider can be retried as a new try of the
  same reminder. A new try is allowed only when every earlier try of that
  reminder ended "not sent". (t89, from t56)
- The run re-reads the appointment and locks its row while it stores an
  attempt, so a move made during the run cannot send the old time. (t51, the
  session's pick) This lands in S3, the story that has moves. (t90)
- No input waits in a system the feature does not own. The feature changes
  nothing at the providers beyond sending.

### Failures

- `sms` reports three failures that the run handles differently: `NumberRejected`
  (permanent, staff fix the number), `NotSent` (the request never reached the
  provider, retried at each run until the window closes) and `OutcomeUnknown`
  (timeout or a provider error after the request was sent, never retried).
  (t38, failure-identity#give-failure-identity; t37, t56)
- Each provider client turns its provider's errors into those three at the
  point where it calls out. (t39, failure-identity#translate-at-entry)
- A run reports each reminder's failure on its own.
  (t40, failure-identity#split-by-what-caller-acts-on)
- A patient with no mobile number gets "failed: no number". (t41)
- A send still not reaching the provider when its window closes gets "failed:
  provider unreachable". (t75)
- Provider calls time out after 10 seconds. (t92, the session's pick)
- Failed reminders and reminders whose outcome is unknown both appear in the
  failures list on the clinic's admin page. Unknown ones read "may have
  arrived". (t42, t60)

States shown to staff, a fixed set: `sent`, `may have arrived`,
`failed: number rejected`, `failed: no number`,
`failed: provider unreachable`, `failed: too late`.

### Routing

- The country calling code of the patient's mobile number decides the
  region. (t53)
- The code is read with the `phonenumbers` library. (t91, the session's pick)
- An admin-edited routing table maps country calling codes to a provider.
  Any code it doesn't list goes to a default provider. A change takes effect
  from the next run. (t54, t76)

### Flag and rollout

- `sms_reminders`, a per-clinic switch: true means reminders are sent for that
  clinic, and it defaults to off. (t43, flag-your-changes#name-and-classify-flag)
- Operators switch clinics on one at a time, starting with the two Lisbon
  clinics. (t44, flag-your-changes#activate-progressively; t64)
- `sms_reminders` is a rollout flag. It is removed in its own change once every
  clinic is on, and a dated removal note sits beside it in code.
  (t74, the session's pick, owner deferred; flag-your-changes#remove-rollout-flags)
- `sms_reminders` stays off for the Lisbon clinics until S6 lands.
  (t80, dont-fly-blind#no-failure-signals)

### Signals

- Each run writes one structured log line, `reminders.run_finished`, holding
  the counts of reminders due, sent, failed (by reason) and "may have
  arrived", and how late its latest send was. (t45, dont-fly-blind#vanity-metrics)
- Two log-based alerts go to the ops on-call channel. (t81, t65)
- Alert thresholds: no `reminders.run_finished` line for 30 minutes, and more
  than 20% of an hour's sends failed or "may have arrived". These are the
  session's picks.
- The manager page counts due, sent, failed and "may have arrived" per clinic
  and day. The day is the day each reminder was due, in the clinic's zone.
  Only reminders are counted, not notices. (t17, t82, t83, t84)

### Where the reasoning lives

This section is the feature's design document. Code states a requirement in
one sentence where it matters. (t47, say-it-once#feature-reasoning-in-design-doc)

### Unit-test language and harness

Python, pytest with pytest-django. (t10)

### Slices

- Slice 0: the scheduler runs a job for the first time, so slice 0 proves it.
  (t48, thin-vertical-slice#needs-slice-zero)
- The feature is cut into one vertical slice per part the prompt names: the
  day-before reminder, the morning reminder, moves and cancels, change
  notices, the failures list, the manager counts and routing by region.
  (t49, thin-vertical-slice#one-slice-not-split)
- Slice 1 is cut by layer behind `sms_reminders` into 1a, 1b and 1c. (t79,
  thin-vertical-slice#one-slice-not-split, case 3)
- Size reason for the slice 1 cut: uncut it is about 650 changed lines.
  Because it holds a concurrency guard, the limit is about 250. After the
  cut, 1a holds the guard (about 200 lines), 1b is about 250 lines of
  ordinary code, and 1c is about 350 lines of ordinary code.
- Order: S0, 1a, 1b, 1c, S2, S3, S4, S5, S6, S7. (t78, the session's pick,
  owner deferred: the Lisbon clinics need only the European provider, so
  routing by region matters only once a non-European clinic is switched on)

| Story | Slice | Mark |
|-------|-------|------|
| S0 Run the reminder job every 10 minutes | 0 | slice 0 |
| 1a Record each reminder attempt once | 1a | horizontal |
| 1b Send a text through the European provider | 1b | horizontal |
| 1c Remind a patient the day before their appointment | 1c | vertical (walking skeleton) |
| S2 Remind a patient at 08:00 on the day | 2 | vertical |
| S3 Keep reminders on the appointment's current time | 3 | vertical |
| S4 Tell a reminded patient their appointment moved or was cancelled | 4 | vertical |
| S5 Show staff whose reminders failed | 5 | vertical |
| S6 Show managers whether reminders went out | 6 | vertical |
| S7 Send through the provider for the patient's region | 7 | vertical |

### What parallel agents would collide on

- All new migrations live in the `reminders` and `sms` apps and are numbered
  in story order. Booking-app migrations (the moment the start was set, the
  clinic's language, `sms_reminders`) belong to 1c, except the move write,
  which belongs to S3.
- The attempt and outcome tables, their unique keys and their names belong to
  1a. Later stories only add columns through their own migrations.
- The staff states and the reminder kinds above are the shared vocabulary.
  No story adds a state without changing this section.
- The run (`reminders.send_due`) is edited by 1c, S2, S3, S4, S5 and S7, so
  those stories are serial.

---

## Stories

### S0. Run the reminder job every 10 minutes

Slice 0. For the people who run the app: the PaaS scheduler starts the
reminder run every 10 minutes, and each run reports that it finished. This
gives slice 1c a run to live in.

Out of scope: reading or sending any reminder.

Acceptance:

- The PaaS scheduler lists a production job running
  `python manage.py send_due_reminders` every 10 minutes.
- Each run writes one structured log line, `reminders.run_finished`, holding
  the run's start and finish in UTC.
- The run reads and writes no table.
- A log-based alert to the ops on-call channel fires when no
  `reminders.run_finished` line has appeared for 30 minutes.

Black-box: none.

### 1a. Record each reminder attempt once

Slice 1a, horizontal, behind `sms_reminders`. It reorganises nothing. It
builds the records that 1c needs so that a reminder is never sent twice.

Out of scope: deciding which reminders are due; calling a provider.

Acceptance:

```gherkin
Background:
  Given appointment A1 at 2040-03-10 14:00 local time
  And try 1 of A1's day-before reminder for 2040-03-10 14:00 stored, to "+351910000001"

Scenario: a second first try of the same reminder is refused
  When try 1 of A1's day-before reminder for 2040-03-10 14:00 is stored again
  Then the store refuses it
  And A1 has one day-before attempt for 2040-03-10 14:00

Scenario: a reminder for a moved start is a different reminder
  When try 1 of A1's day-before reminder for 2040-03-12 10:00 is stored
  Then the store accepts it
  And A1 has one day-before attempt for 2040-03-12 10:00

Scenario: a new try follows a try that ended not sent
  Given try 1 ended not sent
  When try 2 of A1's day-before reminder for 2040-03-10 14:00 is stored
  Then the store accepts it

Scenario: no new try follows a try that was sent
  Given try 1 ended sent
  When try 2 of A1's day-before reminder for 2040-03-10 14:00 is stored
  Then the store refuses it

Scenario: a try has one outcome
  Given try 1 ended sent
  When outcome "may have arrived" is stored for try 1
  Then the store refuses it
```

Black-box: none.

Constraints:

- Postgres enforces one attempt per reminder key (appointment, kind, start)
  and try number, and one outcome per attempt.
- The store refuses a try after one that ended in anything but not sent,
  inside the same transaction that inserts the try.
- Attempt and outcome rows are only ever inserted. Each attempt holds the
  number, the provider and the text it sent.

### 1b. Send a text through the European provider

Slice 1b, horizontal, behind `sms_reminders`. It gives 1c a way to send one
text, and says plainly how a send failed.

Out of scope: choosing a provider by region (S7); retrying.

Acceptance:

```gherkin
Scenario Outline: the provider's answer is reported as one of four outcomes
  Given the European provider <answers>
  When a text "Harbour Clinic: see you 2040-03-10 14:00" is sent to "+351910000001" through it
  Then the send is reported as <reported>

  Examples:
    | answers                                     | reported        |
    | accepts the message                         | sent            |
    | rejects the number as invalid               | NumberRejected  |
    | refuses the connection                      | NotSent         |
    | does not answer within 10 seconds           | OutcomeUnknown  |
    | answers with a server error                 | OutcomeUnknown  |
```

- The reported failure carries the number and the provider's own message, so
  a human can act on it without reading the code.

Black-box: none.

Constraints:

- No type or error from the provider's HTTP library appears above the client.
  The client translates them where it calls out.

Notes:

- The client's contract tests cover only send, timeout and number-rejected
  (t7). The shared compliance suite for the sending interface is written here
  with this client's factory (t8), and S7 adds the second factory.
- The provider's documentation says which response means a rejected number.

### 1c. Remind a patient the day before their appointment

Slice 1, the walking skeleton (1c, the layer that shows use).

As a clinic owner, I need each patient sent an SMS 24 hours before their
appointment, so that fewer patients miss it.

Out of scope: the morning reminder (S2); moves and cancels (S3);
classifying failures (S5). Until S5, any failed send is recorded as "may
have arrived" and is not sent again.

Acceptance:

```gherkin
Background:
  Given clinic C "Harbour Clinic" in a zone at UTC+02:00 with reminders switched on
  And patient P with mobile number "+351910000001"
  And appointment A1 for P at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00

Scenario Outline: the day-before reminder goes out from its moment until its window closes
  When the reminder run runs at <run at> at C
  Then the European provider received <count> messages to "+351910000001"
  And the staff view of A1 shows <day-before>

  Examples:
    | run at           | count | day-before                                 |
    | 2040-03-09 13:50 | 0     | no day-before reminder                     |
    | 2040-03-09 14:00 | 1     | day-before sent at 2040-03-09 14:00        |
    | 2040-03-10 07:50 | 1     | day-before sent at 2040-03-10 07:50        |
    | 2040-03-10 08:00 | 0     | day-before failed: too late                |

Scenario: the reminder names the clinic and the start time
  When the reminder run runs at 2040-03-09 14:00 at C
  Then the European provider's message to "+351910000001" holds "Harbour Clinic"
  And that message holds "14:00"

Scenario: a later run does not send the reminder again
  Given the day-before reminder for A1 was sent at 2040-03-09 14:00
  When the reminder run runs at 2040-03-09 14:10 at C
  Then the European provider received no message to "+351910000001" at 14:10

Scenario: a run that stopped mid-send leaves the reminder as may have arrived
  Given the 2040-03-09 14:00 run stopped after starting A1's day-before send
  When the reminder run runs at 2040-03-09 14:10 at C
  Then the European provider received no message to "+351910000001"
  And the staff view of A1 shows day-before may have arrived

Scenario Outline: a booking made after the day-before moment gets no day-before reminder
  Given appointment A2 for P at C at 2040-03-10 14:00 local time, booked at <booked at>
  When the reminder run runs at 2040-03-09 15:10 at C
  Then the staff view of A2 shows <day-before>

  Examples:
    | booked at        | day-before                          |
    | 2040-03-09 13:50 | day-before sent at 2040-03-09 15:10 |
    | 2040-03-09 14:00 | no day-before reminder              |

Scenario: 24 hours before is 24 elapsed hours across a clock change
  Given clinic D in a zone that moves its clocks from 01:00 to 02:00 on 2040-03-25, with reminders switched on
  And appointment A3 for P at D at 2040-03-25 14:00 local time, booked at 2040-03-01 10:00
  When the reminder run runs at 2040-03-24 13:00 at D
  Then the staff view of A3 shows day-before sent at 2040-03-24 13:00

Scenario: a clinic that is not switched on sends nothing
  Given clinic E with reminders switched off
  And appointment A4 for P at E at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00
  When the reminder run runs at 2040-03-09 14:00 at E
  Then the European provider received no message for A4

Scenario: a clinic whose language has no texts cannot be switched on
  Given clinic F whose language has no reminder texts
  When an operator switches reminders on for F in admin
  Then admin refuses with "no reminder texts for F's language"
  And reminders stay switched off for F
```

- The day-before text exists in the Lisbon clinics' language, and the owner
  has approved its wording in review.
- The day-before text names the clinic, the appointment's date in the
  language's usual format, and its local start time on a 24-hour clock.

Black-box: the epic's happy path, up to its day-before reminder. This story
builds the black-box harness and the unit harness.

Constraints:

- The attempt is stored before the provider is called, and the outcome is
  stored after.
- The run reads the clock once per run, and computes the due reminders in a
  pure function given "now".
- Booking an appointment records the moment its start was set. The booking
  code exposes start, status and that moment through one function, and
  `reminders` reads no booking table.

Depends on: S0, 1a, 1b.

Notes:

- `sms_reminders`, the clinic's language and the moment the start was set are
  booking-app migrations owned by this story.

### S2. Remind a patient at 08:00 on the day

Slice 2, vertical.

As a clinic owner, I need each patient sent an SMS at 08:00 clinic time on
the day of their appointment, so that fewer patients miss it.

Out of scope: moves and cancels (S3).

Acceptance:

```gherkin
Background:
  Given clinic C "Harbour Clinic" in a zone at UTC+02:00 with reminders switched on
  And patient P with mobile number "+351910000001"

Scenario Outline: the morning reminder goes out at 08:00 when that is before the start
  Given appointment A1 for P at C at <starts> local time, booked at <booked at>
  When the reminder run runs at <run at> at C
  Then the staff view of A1 shows <morning>

  Examples:
    | starts           | booked at        | run at           | morning                              |
    | 2040-03-10 14:00 | 2040-03-01 10:00 | 2040-03-10 07:50 | no morning reminder                  |
    | 2040-03-10 14:00 | 2040-03-01 10:00 | 2040-03-10 08:00 | morning sent at 2040-03-10 08:00     |
    | 2040-03-10 14:00 | 2040-03-01 10:00 | 2040-03-10 13:50 | morning sent at 2040-03-10 13:50     |
    | 2040-03-10 14:00 | 2040-03-01 10:00 | 2040-03-10 14:00 | morning failed: too late             |
    | 2040-03-10 08:00 | 2040-03-01 10:00 | 2040-03-10 08:00 | no morning reminder                  |
    | 2040-03-10 07:30 | 2040-03-01 10:00 | 2040-03-10 08:00 | no morning reminder                  |
    | 2040-03-10 14:00 | 2040-03-09 15:00 | 2040-03-10 08:00 | morning sent at 2040-03-10 08:00     |
    | 2040-03-10 14:00 | 2040-03-10 09:00 | 2040-03-10 09:10 | no morning reminder                  |

Scenario: the morning reminder names the clinic and the start time
  Given appointment A1 for P at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00
  When the reminder run runs at 2040-03-10 08:00 at C
  Then the European provider's message to "+351910000001" holds "Harbour Clinic"
  And that message holds "14:00"
```

- The morning text exists in the Lisbon clinics' language, and the owner has
  approved its wording in review.

Black-box: the epic's happy path, completed.

Depends on: 1c.

### S3. Keep reminders on the appointment's current time

Slice 3, vertical.

As a clinic owner, I need a patient's reminders to follow their appointment
when it is moved or cancelled, so that patients don't come at the wrong time.

Out of scope: telling the patient about the change (S4).

Acceptance:

```gherkin
Background:
  Given clinic C "Harbour Clinic" in a zone at UTC+02:00 with reminders switched on
  And patient P with mobile number "+351910000001"
  And appointment A1 for P at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00

Scenario: no reminder goes out for the old time
  Given staff moved A1 to 2040-03-12 10:00 local time on 2040-03-08 12:00
  When the reminder run runs at 2040-03-09 14:00 at C
  Then the European provider received no message to "+351910000001"

Scenario: the day-before reminder goes out for the new time
  Given staff moved A1 to 2040-03-12 10:00 local time on 2040-03-08 12:00
  When the reminder run runs at 2040-03-11 10:00 at C
  Then the European provider's message to "+351910000001" holds "10:00"
  And the staff view of A1 shows day-before sent at 2040-03-11 10:00

Scenario: a cancelled appointment gets no reminder
  Given staff cancelled A1 on 2040-03-08 12:00
  When the reminder run runs at 2040-03-09 14:00 at C
  Then the European provider received no message to "+351910000001"

Scenario: an appointment moved after its day-before reminder gets fresh reminders
  Given the day-before reminder for A1 was sent at 2040-03-09 14:00
  And staff moved A1 to 2040-03-12 10:00 local time on 2040-03-09 16:00
  When the reminder run runs at 2040-03-11 10:00 at C
  Then the staff view of A1 shows day-before sent at 2040-03-11 10:00

Scenario: an appointment moved to under 24 hours ahead gets only the morning reminder
  Given staff moved A1 to 2040-03-10 11:00 local time on 2040-03-09 15:00
  When the reminder run runs at 2040-03-10 08:00 at C
  Then the staff view of A1 shows morning sent at 2040-03-10 08:00
  And the staff view of A1 shows no day-before reminder

Scenario: every appointment in a bulk move gets reminders for its new time
  Given 40 appointments for 40 patients at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00
  And staff moved all 40 at once to 2040-03-12 10:00 local time on 2040-03-08 12:00
  When the reminder run runs at 2040-03-11 10:00 at C
  Then the European provider received one message holding "10:00" for each of the 40 patients
```

Black-box: the epic's unhappy path.

Constraints:

- The run re-reads each appointment and locks its row in the transaction that
  stores the attempt, so a move committed during the run cannot send the old
  time.
- Moving an appointment, singly or in bulk, records the moment its new start
  was set.
- The run reads a clinic's due appointments in one query, not one query per
  appointment.

Depends on: S2.

### S4. Tell a reminded patient their appointment moved or was cancelled

Slice 4, vertical.

As a clinic owner, I need a patient who was already reminded to be told when
their appointment moves or is cancelled, so that they don't come at the time
they were first told.

Out of scope: telling patients who were never reminded (their next reminder
already names the current time).

Acceptance:

```gherkin
Background:
  Given clinic C "Harbour Clinic" in a zone at UTC+02:00 with reminders switched on
  And patient P with mobile number "+351910000001"
  And appointment A1 for P at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00
  And the day-before reminder for A1 was sent at 2040-03-09 14:00

Scenario: a move after a reminder sends one change notice
  Given staff moved A1 to 2040-03-12 10:00 local time on 2040-03-09 16:00
  When the reminder run runs at 2040-03-09 16:10 at C
  Then the European provider's message to "+351910000001" holds "10:00"
  And the staff view of A1 shows change notice sent at 2040-03-09 16:10

Scenario: a cancel after a reminder sends one cancel notice
  Given staff cancelled A1 on 2040-03-09 16:00
  When the reminder run runs at 2040-03-09 16:10 at C
  Then the staff view of A1 shows cancel notice sent at 2040-03-09 16:10

Scenario: two moves between runs send one notice with the latest time
  Given staff moved A1 to 2040-03-12 10:00 local time on 2040-03-09 16:00
  And staff moved A1 to 2040-03-13 09:00 local time on 2040-03-09 16:05
  When the reminder run runs at 2040-03-09 16:10 at C
  Then the European provider received one message to "+351910000001" since 16:00
  And that message holds "09:00"

Scenario: a move back to the time the patient was told sends nothing
  Given staff moved A1 to 2040-03-12 10:00 local time on 2040-03-09 16:00
  And staff moved A1 to 2040-03-10 14:00 local time on 2040-03-09 16:05
  When the reminder run runs at 2040-03-09 16:10 at C
  Then the European provider received no message to "+351910000001" since 16:00

Scenario: a move after a change notice sends another notice
  Given the change notice for A1 naming 2040-03-12 10:00 was sent at 2040-03-09 16:10
  And staff moved A1 to 2040-03-12 11:00 local time on 2040-03-09 17:00
  When the reminder run runs at 2040-03-09 17:10 at C
  Then the European provider's message to "+351910000001" holds "11:00"

Scenario: a later run sends the notice only once
  Given the change notice for A1 naming 2040-03-12 10:00 was sent at 2040-03-09 16:10
  When the reminder run runs at 2040-03-09 16:20 at C
  Then the European provider received no message to "+351910000001" since 16:10

Scenario: a reminder that may have arrived counts as told
  Given appointment A2 for P at C at 2040-03-10 15:00 local time, booked at 2040-03-01 10:00
  And A2's day-before reminder may have arrived
  And staff moved A2 to 2040-03-12 10:00 local time on 2040-03-09 16:00
  When the reminder run runs at 2040-03-09 16:10 at C
  Then the staff view of A2 shows change notice sent at 2040-03-09 16:10

Scenario: no notice goes out once the appointment has started
  Given staff cancelled A1 on 2040-03-10 13:55
  When the reminder run runs at 2040-03-10 14:00 at C
  Then the European provider received no message to "+351910000001" since 13:55
```

- The change notice and the cancel notice exist in the Lisbon clinics'
  language, and the owner has approved their wording in review.
- The change notice names the clinic, the new date and the new local start
  time. The cancel notice names the clinic and the cancelled date and time.

Black-box: none.

Depends on: S3.

### S5. Show staff whose reminders failed

Slice 5, vertical.

As a receptionist, I need to see which patients' reminders failed or may not
have arrived, so that I can phone them and correct their number.

Out of scope: a "send again" button (t16).

Acceptance:

```gherkin
Background:
  Given clinic C "Harbour Clinic" in a zone at UTC+02:00 with reminders switched on
  And patient P with mobile number "+351910000001"
  And appointment A1 for P at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00

Scenario: a rejected number is listed and not retried
  Given the European provider rejects "+351910000001" as invalid
  When the reminder run runs at 2040-03-09 14:00 at C
  Then C's failures list shows A1's day-before as failed: number rejected
  And the 2040-03-09 14:10 run sends no message to "+351910000001"

Scenario: a timeout is listed as may have arrived and not retried
  Given the European provider does not answer within 10 seconds
  When the reminder run runs at 2040-03-09 14:00 at C
  Then C's failures list shows A1's day-before as may have arrived
  And the 2040-03-09 14:10 run sends no message to "+351910000001"

Scenario: a send that did not reach the provider is retried at the next run
  Given the European provider refused the connection at the 2040-03-09 14:00 run
  When the reminder run runs at 2040-03-09 14:10 at C
  Then the staff view of A1 shows day-before sent at 2040-03-09 14:10
  And C's failures list does not show A1

Scenario: a send that never reaches the provider fails when its window closes
  Given the European provider refused the connection at every run from 2040-03-09 14:00 to 2040-03-10 07:50
  When the reminder run runs at 2040-03-10 08:00 at C
  Then C's failures list shows A1's day-before as failed: provider unreachable

Scenario: a patient with no mobile number is listed
  Given patient Q with no mobile number
  And appointment A2 for Q at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00
  When the reminder run runs at 2040-03-09 14:00 at C
  Then C's failures list shows A2's day-before as failed: no number

Scenario: a corrected number receives the next reminder
  Given A1's day-before failed: number rejected
  And staff corrected P's mobile number to "+351910000002"
  When the reminder run runs at 2040-03-10 08:00 at C
  Then the European provider received a message to "+351910000002"

Scenario: a reminder whose window closed is listed
  Given A1's day-before failed: too late
  When staff at C open C's failures list
  Then the list shows A1's day-before as failed: too late

Scenario: a failed notice is listed
  Given the European provider rejects "+351910000001" as invalid
  And A1's day-before reminder was sent at 2040-03-09 14:00
  And staff moved A1 to 2040-03-12 10:00 local time on 2040-03-09 16:00
  When the reminder run runs at 2040-03-09 16:10 at C
  Then C's failures list shows A1's change notice as failed: number rejected

Scenario: staff of another clinic do not see C's failures
  Given A1's day-before failed: number rejected
  And clinic D with receptionist S
  When S opens D's failures list
  Then the list does not show A1
```

- Each row in the list shows the patient, the appointment's local start, the
  kind, the state, and the number it was sent to.
- `reminders.run_finished` holds the counts of failed (by reason) and "may
  have arrived".
- A log-based alert to the ops on-call channel fires when more than 20% of an
  hour's sends failed or "may have arrived".

Black-box: none.

Depends on: S4.

### S6. Show managers whether reminders went out

Slice 6, vertical.

As a clinic manager, I need to see per clinic and day how many reminders
were due, sent, failed and may have arrived, so that I can tell whether
reminders are working.

Out of scope: any action from the page (t17); counting notices (t84).

Acceptance:

```gherkin
Background:
  Given clinic C in a zone at UTC+02:00 with reminders switched on
  And manager M of C

Scenario: a day's reminders are counted by state
  Given C has six reminders due on 2040-03-09: three sent, one failed: number rejected, one failed: too late and one may have arrived
  When M opens the reminders page for C
  Then the row for 2040-03-09 shows due 6, sent 3, failed 2, may have arrived 1

Scenario: a reminder is counted on the day it was due in the clinic's zone
  Given a reminder at C due at 2040-03-09 23:30 local time and sent at 2040-03-10 00:10 local time
  When M opens the reminders page for C
  Then the row for 2040-03-09 counts it as sent
  And the row for 2040-03-10 does not count it

Scenario: notices are not counted
  Given a change notice at C sent on 2040-03-09
  And no reminder at C due on 2040-03-09
  When M opens the reminders page for C
  Then the page shows no row for 2040-03-09

Scenario: a manager sees only their clinics
  Given clinic D with reminders due on 2040-03-09
  When M opens the reminders page for D
  Then the page is refused as forbidden
```

Black-box: none.

Notes:

- While a "not sent" retry is still in its window, due exceeds the sum of the
  other three columns.

Depends on: S5.

### S7. Send through the provider for the patient's region

Slice 7, vertical.

As a clinic owner, I need each patient's reminders sent through the provider
for their region, switchable without a redeploy, so that reminders reach
patients wherever their number is from.

Out of scope: choosing a provider by clinic; more than one provider per
country calling code.

Acceptance:

```gherkin
Background:
  Given clinic C in a zone at UTC+02:00 with reminders switched on
  And the routing table maps 351 to the European provider
  And the routing table's default is the rest-of-world provider

Scenario Outline: a reminder goes through the provider for its number's country calling code
  Given patient P with mobile number <number>
  And appointment A1 for P at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00
  When the reminder run runs at 2040-03-09 14:00 at C
  Then the <provider> received the message to <number>

  Examples:
    | number          | provider                |
    | "+351910000001" | European provider       |
    | "+99912345678"  | rest-of-world provider  |

Scenario: an operator's change of route applies from the next run
  Given patient P with mobile number "+351910000001"
  And appointment A1 for P at C at 2040-03-10 14:00 local time, booked at 2040-03-01 10:00
  And an operator changed 351 to the rest-of-world provider in admin at 2040-03-09 13:55
  When the reminder run runs at 2040-03-09 14:00 at C
  Then the rest-of-world provider received the message to "+351910000001"

Scenario: the default route cannot be removed
  When an operator deletes the routing table's default in admin
  Then admin refuses with "the routing table needs a default provider"
```

Black-box: none.

Constraints:

- Provider choice is a pure function of the number and the routing table,
  which is read once per run.

Depends on: S6.

Notes:

- The rest-of-world client gets its own contract tests (t7) and passes the
  compliance suite through its own factory (t8).

---

## Dependency summary

- S0, 1a and 1b have no dependencies and can run in parallel. They touch
  separate apps and migrations.
- 1c needs S0, 1a and 1b.
- After 1c, the stories are serial in this order: S2 → S3 → S4 → S5 → S6 →
  S7. Each edits the run (`reminders.send_due`) or reads the states the one
  before it adds.
- Switching on the two Lisbon clinics waits for S6 (t80). Switching on a
  clinic outside the European provider's codes waits for S7.
- Removing `sms_reminders` is a later change, once every clinic is on (t74).
