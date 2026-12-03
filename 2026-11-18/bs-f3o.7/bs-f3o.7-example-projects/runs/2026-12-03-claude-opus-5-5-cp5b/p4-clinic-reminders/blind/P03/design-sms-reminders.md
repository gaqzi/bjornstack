# SMS reminders for patients

Epic first, then the stories, then the dependency summary. Every design
choice carries its thread number (tN) and its source: a strategy step
as `<strategy>#<id>`, the first prompt's words in quotes, the owner's
answer to a thread, or "the session's pick, owner deferred" where the
owner handed a question back.

---

## Epic

As a clinic owner, I need my patients sent SMS reminders before their
appointment, so that fewer of them miss it. (t1, owner)

What is true after it ships (t2, owner): patients at clinics we've
switched on get an SMS 24 hours before and at 08:00 clinic-local time
on the day, never twice, matching their current booking.

### Out of scope

- Email or app-push reminders; only SMS. (t4, owner)
- Patient replies to an SMS, such as "C" to cancel; reminders are
  one-way. (t4, owner)
- Reminders to doctors or staff. (t4, owner)
- Clinics writing their own reminder wording. (t4, owner)
- A day-before reminder for an appointment booked, or moved (t62),
  less than 24 hours ahead; it gets only the 08:00 one, if that is
  still ahead. (t4, owner)
- Preventing two receptionists from booking the same slot; two
  appointments in one slot are two appointments. (t76, owner)
- Erasing a patient's stored reminder history on request. It gets its
  own story later. (owner, after the draft)

### Assumptions made in the user's absence

The code was not available in this session (t3, owner: "record what
you can't check as assumptions"). The stories are written as if these
hold:

- A1. Each clinic record holds an IANA time zone name.
- A2. Appointment start times are stored as Django aware datetimes
  (UTC in Postgres). The structural story ST changes this (t41, t94).
  If they are already local time plus zone, ST is dropped.
- A3. Booking does not record when an appointment's current start time
  was set. Story 1b adds that (t93).
- A4. A cancelled appointment stays in the database with a cancelled
  status; it is not deleted.
- A5. Each patient has one mobile number, stored with its country
  calling code (such as `+351…`).
- A6. Staff have roles that include receptionist and manager, and each
  manager is linked to the clinics they manage.
- A7. Each clinic has an admin page that its staff can open (t19).
- A8. The app has no code that sends SMS today, so there is no
  existing sender to reuse (earned-abstraction#search-before-implementing
  could not be run without the code).
- A9. The app already reports errors to an error tracker, and the PaaS
  offers a scheduler that can run a management command every few
  minutes.

### Open decisions for the user

None. Every question was answered or handed back and picked (marked
"owner deferred").

### Roles

- **Patient**: receives the SMS.
- **Receptionist**: books, moves and cancels appointments, sees the
  failed list, edits a patient's number, and marks a patient "no SMS
  reminders".
- **Manager**: sees the reminder overview for the clinics they manage.
- **Operator**: your team, as Django admin superusers. Operators switch
  clinics on (t71), map country calling codes to providers (t69) and
  edit the SMS texts (t84).

---

## Verification (epic acceptance)

**Feature boundaries.**
- The reminder run, which is a management command (t21).
- The clinic's failed-reminder list (t19).
- The managers' overview page (t20).

The run's pair is here. Each page's pair is the black-box line of the
story that builds the page (S4, S5).

**Entry points.**
- The tests drive the receptionists' existing booking endpoints to
  book, move and cancel (t7,
  testing__black-box-integration#enter-through-public-interface).
- They run the reminder command, built in the test with a clock the
  test controls (t13, t14).

**Observed state.**
- The SMS requests each stubbed provider received.
- The reminder records, read through the clinic's failed list and the
  overview where a story names them.

**Stubbed.**
- The two SMS providers, the heartbeat monitor and the error tracker
  are stubbed.
- Postgres, the booking pages and the run itself run for real (t6,
  testing__black-box-integration#real-inside-stub-outside).

**Contract and compliance tests.**
- Each provider has consumer contract tests covering only the
  requests and answers our sender uses (t8,
  testing__contract#identify-what-you-use).
- Both provider adapters pass one shared suite for the sending
  interface (t9, compliance-test-suites#two-implementations-one-contract).

**Time.**
- Black-box tests control the clock, because their subject is
  reminders going out as time passes (t13,
  time-in-tests#how-tests-get-times, case 3).
- The clock is passed in where the test builds the run. The shipped
  app has no setting that overrides "now" (t14,
  time-in-tests#controlled-clock-as-collaborator).
- Every due-time decision is unit-tested with "now" passed in as data
  (t12, time-in-tests#how-tests-get-times, case 1).
- Every computation that turns a time into a date or a time of day is
  tested with a zone east of UTC and one west of it
  (utc-computation#test-east-and-west).
- The suite runs with the machine's zone set east of UTC and again
  west of it (utc-computation#run-tests-in-other-zones).

**Layers.**
- Each rule's cases are unit tests of the pure function that holds
  the rule: due times, the morning cut-off, provider choice, text
  rendering, failure classification and overview counts.
- The run is tested through the entry point only for the pair below
  and for the black-box lines the stories add (t15,
  testing#push-tests-down, testing#layer-by-what-you-verify).
- Black-box tests and unit tests are both written in Python (t10).
  Unit tests run with pytest and pytest-django (t11, the session's
  pick).
- Run count: every test is deterministic and runs once.

**What each output's recipient does next.**
- **Reminder SMS** (t18, owner): the patient comes to the appointment,
  or phones the clinic to change it. The SMS shows the clinic's name,
  the appointment date and time, and the clinic's phone number. It has
  no link and accepts no reply.
- **Failed reminder** (t19, owner): the receptionist sees it in the
  failed list on the clinic's admin page, phones the patient and
  corrects the number. Later reminders go to the corrected number. The
  failed reminder is not sent again automatically, "because a
  duplicate is worse than a missed reminder".
- **Overview** (t20, owner): the manager looks at it per clinic per
  day, with counts of reminders due, sent, failed and overdue and the
  time of the last run. If failures or overdue reminders climb, they
  ask staff to fix numbers or contact your team.

**Unhappy path ranking** (t16,
testing__black-box-integration#one-happy-one-unhappy):
1. A reminder goes out with the old time after a move or cancellation:
   a wrong result, and the SMS can't be taken back. This is the one
   picked.
2. The same reminder is sent twice.
3. A rejected number goes unnoticed.
4. A clinic that isn't switched on gets reminders.

The pair (t17, approved by the owner):

```gherkin
Background:
  Given clinic C switched on for reminders, in time zone "Etc/GMT-2"
  And patient P with a phone number in the Europe region
  And a receptionist booked P at C for 2030-03-14 10:00 local time

Scenario: a booked patient gets the 24-hour reminder
  When the reminder run runs at 2030-03-13 08:05 UTC
  Then the Europe provider has received one SMS to P's number
  And the SMS holds "10:00"
  And P's 24-hour reminder for that appointment is recorded as sent

Scenario: a moved appointment is not reminded at its old time
  Given a receptionist moved P's appointment to 2030-03-16 10:00 local time
  When the reminder run runs at 2030-03-13 08:05 UTC
  Then no provider has received an SMS to P's number
```

Black-box: both scenarios above.

---

## Design (epic design)

### Architecture

**How the run starts**
- t21: The PaaS's scheduler runs a Django management command every 5
  minutes. Source: t5, owner: "we'd rather not pay for an always-on
  process". Runner-up: a worker process, rejected for its always-on
  cost. The owner accepted reminders arriving up to 5 minutes late.
- t53: There is a slice 0, the scheduled command alone. Source:
  thin-vertical-slice#needs-slice-zero ("The app runs nothing in the
  background today").

**Capabilities and names**
- t22: A new capability decides and records each patient's reminders.
  Source: domain-first-packaging#identify-domains.
- t80: It is named `reminders`. Source: t56, the session's pick, owner
  deferred, because it is the prompt's own noun for it.
- t23: A new capability sends a text to a phone number through the
  right provider. Source: domain-first-packaging#identify-domains.
- t81: It is named `sms`. Source: t57, the session's pick, owner
  deferred, because it names the channel, not a vendor. Runner-up:
  `outbound_sms`, rejected because no inbound SMS is planned.
- t82: The overview and the failed list live in `reminders`. Source:
  t58, the session's pick, owner deferred, because they read only
  reminder records.
- t88: The scheduled command lives in a small coordinating app,
  `reminder_run`, which imports both capabilities. Source: t26. It is
  not inside `reminders`, because that would make `reminders` import
  `sms`.
- t89: `reminders` exports `reminders.Due` (one reminder to send now)
  and `reminders.Kind` (day-before or morning-of), and `sms` exports
  `sms.Sender` and `sms.Result`. No export repeats its package's name.
  Source: domain-first-packaging#exports-extend-package-name.
- t51: Each package exports only what the run or a page calls. Source:
  intentionally-public#default-unexported.

**Who owns what**
- t24: The existing booking code owns appointments and is the only
  code that books, moves and cancels them. Source:
  boundary-communication#single-owner.
- t25: `reminders` reads appointments, patient numbers, the opt-out
  mark and clinic zones only through functions the booking code
  offers, never through its tables. Source:
  boundary-communication#remove-back-doors.
- t103: The "no SMS reminders" mark is kept on the patient record,
  which the booking code owns. Source: boundary-communication#single-owner.
- t26: The run coordinates the two capabilities, and neither imports
  the other. Source: domain-first-packaging#no-sibling-domain-imports.
- t27: Provider types never appear outside `sms`; it turns each
  provider's answer into an `sms.Result`. Source:
  domain-first-packaging#wrap-external-at-boundary.
- t30: `reminders` owns the reminder records. The overview and the
  failed list read them only through its functions. Source:
  boundary-communication#single-owner.
- t31: The two provider adapters stay separate, with no shared base.
  Source: earned-abstraction#keep-duplication-under-three.

**Decisions apart from coordination**
- t28: Every decision is a pure function of "now" and its data. That
  covers which reminders are due, the morning cut-off, which provider
  a number goes to, the rendered text, how a provider's answer is
  classified, whether a correction is owed, and the overview counts.
  The run only fetches, calls and stores. Source:
  compute-or-coordinate#logic-apart-from-collaborators.
- t29: The run receives every collaborator ready-made, the clock
  included. Source: testing__unit#collaborators-received-set-up.
- t55: Each run reads the current bookings, so a bulk move needs no
  path of its own. Source: the session's pick, because one path then
  serves every move.

**Replay and never twice**
- t32: Each step in a reminder's life is stored as an event that is
  never edited: due, sent, rejected, outcome unknown, not reached,
  missed. A projector keeps each reminder's latest status from these
  events, and nothing else writes that status. Source:
  design-for-replay#state-as-only-record.
- t33: The run stores a "reminder due" event before it calls any
  provider. Source: design-for-replay#act-only-after-stored.
- t34: After the "due" event is stored, the run's next step is the
  provider call. Source: design-for-replay#act-only-after-stored.
- t35: The run then stores the provider's answer as an outcome event.
  Source: design-for-replay#outside-effect-once-per-event.
- Order of a run: store "due", call the provider, store the outcome.
  The run reads no inputs from a system it does not own, so it has
  nothing to acknowledge.
- t36: A "due" event with no outcome after a stop is never sent again,
  and the next run records it as outcome unknown. Source: t19, owner:
  "a duplicate is worse than a missed reminder".
- t37: The store refuses a second "due" event for the same
  appointment, kind and start time, so two overlapping runs cannot
  both send. Source: design-for-replay.md, Terms (Unique values).
  This rule has no id.

**Failures**
- t38: A timeout is not retried and is recorded as outcome unknown.
  Source: t19.
- t39: A rejected number is not retried and is recorded as rejected.
  Source: t19.
- t67, owner: Only a request that never reached the provider is
  retried, at the next run, until the reminder's cut-off (t61). A
  timeout or a server error after sending is outcome unknown, and a
  rejected number is final.
- t95: A number with no country calling code, or one no provider is
  mapped for, is recorded as rejected and not sent. Source: t67, "a
  rejected number is final".
- t96: "Sent" means the provider accepted the message. Source: t65,
  owner (a): outcome unknown is shown as "may not have been sent".

**Time and zones**
- t40: The clinic's time zone decides when 08:00 is and which day an
  appointment falls on. Source: the prompt, "in the clinic's local
  time".
- t41: Appointment times are kept as local date and time plus the
  clinic's zone name, and turned into UTC only when a reminder's time
  is worked out. Source: utc-computation#utc-unless-one-zone-matters.
  The zone is the clinic's own, because the prompt says so (t40).
- t94: The structural story ST makes this change before slice 1b.
  Source: t41.
- t42: Every other instant (a run, a send) is kept in UTC. Source:
  utc-computation#convert-to-utc-on-entry.
- t59, owner: "24 hours before" means the same local clock time on the
  day before.
- t60, owner: An appointment at or before 08:00 local time gets no
  morning reminder.
- t61, owner: A reminder can go out any time before the appointment
  starts. A day-before reminder still unsent when the 08:00 one is due
  is recorded as missed and not sent.
- t62, owner: A move counts as a new booking.
- t93: Booking records when each appointment's current start time was
  set. Source: t62. Existing appointments get their creation time if
  it is recorded, or else the migration's time.
- t63, owner: A new time gets its own reminders.
- t64, owner: When a clinic is switched on, reminders whose time has
  already passed are skipped.
- t43: The overview's days are each clinic's local days. Source: t20,
  "per clinic per day".
- No time in this feature arrives with its own offset from an outside
  source, so no offset is kept (utc-computation#keep-offset-people-read
  does not apply).

**Providers and texts**
- t68, owner: A patient's region is decided by the phone number's
  country calling code.
- t69, owner: Operators edit the mapping from calling code to provider
  in Django admin, and a change takes effect at the next run.
- t83: Each clinic has one SMS language, a setting operators fill in,
  with no default. Source: t70, the session's pick, owner deferred,
  because one language per clinic is the simplest that serves several
  countries.
- t84: Each text, per language and kind (day-before, morning-of,
  moved, cancelled), is a template operators edit in Django admin. Its
  placeholders are `{clinic}`, `{date}`, `{time}` and `{phone}`.
  Source: t70, the session's pick, owner deferred, because wording
  changes then need no deploy.
- t85: A clinic cannot be switched on until it has a language and that
  language has every text the switched-on stories send. Source: t83.
- t86: Dates in texts read YYYY-MM-DD and times read HH:MM on a
  24-hour clock. Source: the session's pick, because these formats are
  unambiguous in every country.

**Corrections**
- t66, owner: When an appointment is moved or cancelled after one of
  its reminders went out, the patient gets one short correction SMS.
  This is its own slice.
- t97: A correction is owed when the patient's last SMS about the
  appointment was sent or has an unknown outcome, and it names a time
  that is no longer the appointment's time. Source: t65, because an
  outcome-unknown SMS may have reached the patient.
- t98: A correction goes only while the time it corrects is still
  ahead. Source: t61, "any time before the appointment starts".

**Opt-out**
- t73, owner: A receptionist marks a patient "no SMS reminders" when
  the patient asks. A marked patient gets no reminders and no
  corrections.
- t102: A marked patient's reminders are not counted as due. Source:
  t73.

**Rollout and signals**
- t46: Reminders are switched on per clinic by a setting on the
  clinic, off by default. Source: the prompt, "clinic by clinic, not
  to everyone at once".
- t47: The setting is named `sms_reminders`, and true means reminders
  are sent for that clinic. Source: flag-your-changes#name-and-classify-flag.
- t72, owner: It stays a per-clinic setting for good. It is a
  targeting flag, so it has no removal date
  (flag-your-changes#remove-rollout-flags does not apply).
- t71, owner: Operators switch clinics on in Django admin.
- t48: Clinics are switched on a few at a time, starting with the two
  Lisbon clinics (t78, owner), and more are added only while the
  overview looks healthy. Source: flag-your-changes#activate-progressively.
- t49: Before the first clinic is switched on, a failed run and a late
  run each raise an alert someone reads. Source:
  dont-fly-blind#no-failure-signals.
- t75, owner: A failed run is reported as an error-tracker event, and
  an outside heartbeat monitor alerts after 15 minutes without a ping.
- t50: The overview shows reminders due beside sent, failed and
  overdue. Source: dont-fly-blind#vanity-metrics, and t20, owner.
- t100: The overview counts due reminders from the current bookings,
  not from stored "due" events, so a stopped run cannot lower the
  count. Source: dont-fly-blind#vanity-metrics.
- t74, owner: A reminder is overdue when it has no send outcome (sent,
  rejected or outcome unknown) 15 minutes after its time. A missed
  reminder counts as overdue.
- t77, owner: Managers see the overview for the clinics they manage.
  All staff of a clinic see its failed list on the clinic's admin
  page.

**Shipping and the cut**
- t44: Each slice ships and rolls back on its own. Source:
  many-more-much-smaller-steps#shared-rollback-fate.
- t45: Restructuring the booking code (ST) ships apart from the
  behaviour that needs it. Source:
  many-more-much-smaller-steps#mixed-structural-behavioral.
- t54: The feature is cut into the parts the prompt names, each a
  vertical slice, with the day-before reminder first. Source:
  thin-vertical-slice#one-slice-not-split, case 1.
- t99: Slice 1 is cut by layer into 1a, the Europe provider adapter
  (horizontal), and 1b, the day-before reminder end to end (vertical,
  the walking skeleton). Source: thin-vertical-slice#one-slice-not-split,
  case 3. The cut ships safely because `sms_reminders` is off by
  default.
- Size reason for t99: about 800 changed lines uncut (about 300 for
  the provider adapter with its contract and compliance tests, about
  500 for the run, rules, events, texts and switch), against about 500
  for ordinary application code.
- Slice marks: S0 is slice 0. ST is structural. 1a is horizontal. 1b,
  S2, S3, S4, S5, S6 and S7 are vertical.
- t52: The feature's reasoning is kept once, in this file's design
  section. Source: say-it-once#feature-reasoning-in-design-doc.
- t87: This file is `docs/sms-reminders.md`. Source: t79, the session's
  pick, owner deferred, because it names the feature and sits with
  other docs.

### Shared contracts (decided once here)

- **Reminder key:** (appointment id, kind, the local start time the
  reminder names). It is unique on "due" events (t37).
- **`sms.Result` values:** `sent` (with the provider's message id),
  `rejected` (with the provider's reason), `outcome_unknown`,
  `not_reached`.
- **Migrations:**
  - `reminders` and `sms` each own their own migrations.
  - Booking's migrations for the start-time-set field (1b), the local
    start time (ST) and the opt-out mark (S7) are numbered in the
    order those stories land.
- **Who edits the run:** 1b, S2, S3, S4, S6 and S7 all edit the run's
  send path, so they land one after another, never in parallel.

---

## Stories

### S0. Run the reminder command every five minutes

Slice 0. A technical outcome for the operators: the scheduled path
runs in production and shows it ran. It sends nothing.

Out of scope: any reminder work.

Acceptance:

```gherkin
Scenario: a run is recorded and reported to the heartbeat monitor
  When the reminder command runs at 2030-03-13 08:05 UTC
  Then a "run finished" event is stored with finish time 2030-03-13 08:05 UTC
  And the heartbeat monitor has received one ping

Scenario: a run that fails is reported
  Given the reminder store cannot be written
  When the reminder command runs
  Then the error tracker has received one event naming the reminder run
  And the heartbeat monitor has received no ping
```

- The PaaS scheduler is set to run the reminder command every 5
  minutes in production.
- The heartbeat monitor is set to alert after 15 minutes without a
  ping.

Black-box: both scenarios.

Notes:
- The heartbeat URL is a setting read at startup.

### ST. Keep each appointment's start as the clinic's clock time

Structural. Booking keeps each appointment's start as local date and
time plus the clinic's zone name instead of a UTC instant. Story 1b
needs this.

Acceptance:
- Every existing booking test passes unchanged.
- After the migration, each appointment's local start equals its old
  UTC instant shown in its clinic's zone.

Black-box: none.

Constraints:
- The migration can be reversed and converts every existing
  appointment row, cancelled ones included.
- Booking's functions for other code return the local start time and
  the zone name.

Notes:
- Drop this story if booking already stores local time plus zone (A2).

### 1a. Send a text through the Europe provider

Slice 1a, horizontal. `sms.Sender` sends a text to a number through
the Europe provider and reports one `sms.Result`. Nothing reaches a
user until 1b.

Out of scope: choosing between providers (S3).

Acceptance:

```gherkin
Scenario Outline: each provider answer becomes one result
  Given the Europe provider answers a send with <answer>
  When the sender sends "Test" to "+351912345678"
  Then the result is <result>

  Examples:
    | answer                                   | result          |
    | accepted, message id "eu-1"              | sent "eu-1"     |
    | number rejected, reason "invalid number" | rejected "invalid number" |
    | no answer before the timeout             | outcome_unknown |
    | an HTTP 5xx after the request was sent   | outcome_unknown |
    | connection refused                       | not_reached     |
```

Black-box: none.

Constraints:
- No provider type or exception escapes `sms`.
- The Europe adapter passes the shared compliance suite for
  `sms.Sender`, and the provider's consumer contract tests cover each
  answer in the table.

### 1b. Remind a patient the day before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need my patients sent a reminder the day before
their appointment, so that fewer of them miss it.

Out of scope: the morning reminder (S2), numbers outside Europe (S3),
the failed list (S4).

Acceptance:

```gherkin
Background:
  Given clinic C "Clínica Sol" with phone "+351210000000"
  And C is in time zone "Europe/Lisbon" and switched on for reminders
  And C's language has the day-before text "{clinic}: appointment {date} {time}. Call {phone} to change."
  And patient P with number "+351912345678"

Scenario Outline: the day-before reminder goes at the same clock time the day before
  Given C's time zone is "<zone>"
  And a receptionist booked P at C on 2030-01-02 for <start> local time
  When the reminder run runs at <run at> UTC
  Then the Europe provider has received <count> SMS to "+351912345678"

  Examples:
    | zone          | start            | run at           | count |
    | Europe/Lisbon | 2030-03-31 10:00 | 2030-03-30 09:58 | 0     |
    | Europe/Lisbon | 2030-03-31 10:00 | 2030-03-30 10:02 | 1     |
    | Etc/GMT-2     | 2030-06-12 01:00 | 2030-06-10 22:58 | 0     |
    | Etc/GMT-2     | 2030-06-12 01:00 | 2030-06-10 23:02 | 1     |
    | Etc/GMT+5     | 2030-06-12 21:00 | 2030-06-12 01:58 | 0     |
    | Etc/GMT+5     | 2030-06-12 21:00 | 2030-06-12 02:02 | 1     |

Scenario: the reminder carries the clinic's text
  Given a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then the Europe provider has received "Clínica Sol: appointment 2030-03-14 10:00. Call +351210000000 to change." to "+351912345678"

Scenario: a second run does not send the same reminder again
  Given a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  And the reminder run ran at 2030-03-13 10:02 UTC
  When the reminder run runs at 2030-03-13 10:07 UTC
  Then the Europe provider has received one SMS to "+351912345678" in all

Scenario: a late run still sends before the appointment
  Given a receptionist booked P at C on 2030-01-02 for 2030-03-14 18:00 local time
  When the reminder run runs at 2030-03-13 23:30 UTC
  Then the Europe provider has received one SMS to "+351912345678"

Scenario Outline: only a booking made 24 hours ahead gets the day-before reminder
  Given a receptionist booked P at C at <booked at> local time for 2030-03-14 10:00
  When the reminder run runs at 2030-03-13 12:00 UTC
  Then the Europe provider has received <count> SMS to "+351912345678"

  Examples:
    | booked at        | count |
    | 2030-03-13 09:59 | 1     |
    | 2030-03-13 10:01 | 0     |

Scenario: a moved appointment is reminded at its new time
  Given a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  And the reminder run ran at 2030-03-13 10:02 UTC
  And a receptionist moved the appointment on 2030-03-13 to 2030-03-20 10:00
  When the reminder run runs at 2030-03-19 10:02 UTC
  Then the Europe provider has received an SMS to "+351912345678" holding "2030-03-20 10:00"

Scenario: a cancelled appointment gets no reminder
  Given a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  And a receptionist cancelled the appointment on 2030-03-10
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then no provider has received an SMS to "+351912345678"

Scenario: a clinic not switched on sends nothing
  Given C is switched off for reminders
  And a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then no provider has received an SMS to "+351912345678"

Scenario: a reminder whose time passed before switch-on is skipped
  Given a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  And C was switched on at 2030-03-13 11:00 UTC
  When the reminder run runs at 2030-03-13 11:05 UTC
  Then no provider has received an SMS to "+351912345678"
```

- Django admin refuses to switch on a clinic whose language lacks the
  day-before text, and names the missing text.

Black-box: the epic's pair.

Constraints:
- The "due" event is stored, and committed, before the provider call.
  The store refuses a second "due" event for the same reminder key
  (t37).
- A "due" event left without an outcome by a stopped run is recorded
  as outcome unknown by the next run, and is never sent (t36).
- Booking records when each appointment's current start time was set,
  on booking and on every move, and the migration fills existing rows
  as t93 says.

Depends on: S0, ST, 1a.

### S2. Remind a patient at 08:00 on the day

As a clinic owner, I need my patients reminded on the morning of their
appointment, so that fewer of them miss it.

Out of scope: changes to the day-before rule other than its cut-off.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone "Europe/Lisbon", switched on for reminders
  And C's language has the morning text "{clinic}: today {time}. Call {phone} to change."
  And patient P with number "+351912345678"

Scenario Outline: the morning reminder goes at 08:00 clinic time for appointments after 08:00
  Given C's time zone is "<zone>"
  And a receptionist booked P at C on 2030-01-02 for <start> local time
  When the reminder run runs at <run at> UTC
  Then the Europe provider has received <count> morning SMS to "+351912345678"

  Examples:
    | zone          | start            | run at           | count |
    | Europe/Lisbon | 2030-03-14 10:00 | 2030-03-14 07:58 | 0     |
    | Europe/Lisbon | 2030-03-14 10:00 | 2030-03-14 08:02 | 1     |
    | Europe/Lisbon | 2030-03-14 08:00 | 2030-03-14 08:02 | 0     |
    | Europe/Lisbon | 2030-03-14 08:01 | 2030-03-14 08:02 | 1     |
    | Etc/GMT-2     | 2030-06-12 09:00 | 2030-06-12 06:02 | 1     |
    | Etc/GMT+5     | 2030-06-12 09:00 | 2030-06-12 13:02 | 1     |

Scenario: a day-before reminder unsent by 08:00 is missed, not sent
  Given a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  And no reminder run ran between 2030-03-13 10:00 and 2030-03-14 08:00 UTC
  When the reminder run runs at 2030-03-14 08:02 UTC
  Then the Europe provider has received one SMS to "+351912345678"
  And that SMS holds "today 10:00"
  And P's day-before reminder is recorded as missed

Scenario Outline: a late morning reminder goes only before the appointment starts
  Given a receptionist booked P at C on 2030-01-02 for <start> local time
  When the reminder run runs at <run at> UTC
  Then the Europe provider has received <count> morning SMS to "+351912345678"

  Examples:
    | start            | run at           | count |
    | 2030-03-14 11:00 | 2030-03-14 10:30 | 1     |
    | 2030-03-14 10:00 | 2030-03-14 10:05 | 0     |

Scenario Outline: a booking or move made today gets the morning reminder only if 08:00 is still ahead
  Given a receptionist booked P at C at <booked at> local time for 2030-03-14 11:00
  When the reminder run runs at 2030-03-14 10:00 UTC
  Then the Europe provider has received <count> SMS to "+351912345678"

  Examples:
    | booked at        | count |
    | 2030-03-14 07:00 | 1     |
    | 2030-03-14 09:00 | 0     |
```

- Django admin refuses to switch on a clinic whose language lacks the
  morning text.

Black-box: none.

Depends on: 1b.

### S3. Send reminders outside Europe through the other provider

As a clinic owner, I need each reminder sent through the provider for
the patient's region, and the mapping changeable, so that every
patient can be reached.

Out of scope: more than the two providers.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone "Europe/Lisbon", switched on for reminders
  And the provider mapping sends "+351" to the Europe provider
  And the provider mapping sends every code it does not list to the rest-of-world provider

Scenario Outline: the number's calling code picks the provider
  Given patient P with number <number>
  And a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then <provider> has received one SMS to <number>

  Examples:
    | number           | provider                    |
    | "+351912345678"  | the Europe provider         |
    | "+15551234567"   | the rest-of-world provider  |

Scenario: an operator's change to the mapping holds from the next run
  Given patient P with number "+351912345678"
  And a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  And an operator mapped "+351" to the rest-of-world provider in Django admin
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then the rest-of-world provider has received one SMS to "+351912345678"

Scenario: a number without a calling code is rejected, not sent
  Given patient P with number "912345678"
  And a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then no provider has received an SMS to "912345678"
  And P's day-before reminder is recorded as rejected with reason "no country calling code"
```

Black-box: the rest-of-world row of the first outline.

Constraints:
- The rest-of-world adapter passes the same compliance suite as the
  Europe adapter, and has its own consumer contract tests.

Depends on: S2.

### S4. Tell clinic staff which reminders failed

As a receptionist, I need to see each reminder that was rejected or
may not have been sent, so that I can phone the patient and fix their
number.

Out of scope: sending a failed reminder again; the failed reminder is
never resent (t19).

Acceptance:

```gherkin
Background:
  Given clinic C in time zone "Europe/Lisbon", switched on for reminders
  And patient P with number "+351912345678"
  And a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time

Scenario: a rejected number is listed
  Given the Europe provider rejects "+351912345678" with reason "invalid number"
  And the reminder run ran at 2030-03-13 10:02 UTC
  When receptionist R of C opens C's admin page
  Then the failed list shows P's day-before reminder with "+351912345678"
  And it shows the status rejected with reason "invalid number"

Scenario: a timeout is listed as may not have been sent
  Given the Europe provider does not answer before the timeout
  And the reminder run ran at 2030-03-13 10:02 UTC
  When receptionist R of C opens C's admin page
  Then the failed list shows P's day-before reminder with the status "may not have been sent"

Scenario: a request that never reached the provider is retried at the next run
  Given the Europe provider refused the connection at the run at 2030-03-13 10:02 UTC
  When the reminder run runs at 2030-03-13 10:07 UTC
  Then the Europe provider has received one SMS to "+351912345678"
  And the failed list on C's admin page shows no reminder for P

Scenario: a corrected number gets the next reminder and the failed one is not resent
  Given the Europe provider rejected "+351912345678" at the run at 2030-03-13 10:02 UTC
  And receptionist R changed P's number to "+351913333333"
  When the reminder run runs at 2030-03-14 08:02 UTC
  Then the Europe provider has received one SMS to "+351913333333"
  And that SMS is P's morning reminder

Scenario: staff of another clinic cannot see C's failed list
  Given receptionist S works only at clinic D
  When S opens C's admin page
  Then S is refused with 403
```

- Each failed entry shows the patient, the number tried, the text
  tried and the time tried, in C's time zone.

Black-box: "a rejected number is listed" and "staff of another clinic
cannot see C's failed list".

Depends on: S3.

### S5. Show managers whether reminders are working

As a manager, I need each clinic's reminders due, sent, failed and
overdue per day, so that I notice when reminders stop working.

Out of scope: no-show statistics.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone "Europe/Lisbon", switched on for reminders
  And manager M manages C

Scenario Outline: each day's counts
  Given C's reminders for 2030-03-14 are <state>
  When M opens the overview at <now> UTC
  Then C's row for 2030-03-14 shows due <due>, sent <sent>, failed <failed>, overdue <overdue>

  Examples:
    | state                                              | now              | due | sent | failed | overdue |
    | two due at 08:00, both sent                        | 2030-03-14 09:00 | 2   | 2    | 0      | 0       |
    | two due at 08:00, one sent, one rejected           | 2030-03-14 09:00 | 2   | 1    | 1      | 0       |
    | two due at 08:00, one outcome unknown, none sent   | 2030-03-14 09:00 | 2   | 0    | 1      | 1       |
    | two due at 08:00, no run since                     | 2030-03-14 08:14 | 2   | 0    | 0      | 0       |
    | two due at 08:00, no run since                     | 2030-03-14 08:16 | 2   | 0    | 0      | 2       |
    | one day-before reminder recorded missed            | 2030-03-14 09:00 | 1   | 0    | 0      | 1       |

Scenario: the overview shows when the run last finished
  Given the reminder run last finished at 2030-03-14 08:05 UTC
  When M opens the overview
  Then the overview shows "2030-03-14 08:05" as the last run in C's time zone

Scenario: a receptionist cannot open the overview
  Given receptionist R works at C
  When R opens the overview
  Then R is refused with 403
```

- The overview lists only the clinics M manages.

Black-box: the first row of the outline and "a receptionist cannot
open the overview".

Constraints:
- "Due" is counted from the current bookings, not from stored "due"
  events (t100).

Depends on: S4.

### S6. Correct a patient whose reminded time has changed

As a clinic owner, I need a patient told when the time their last SMS
named has moved or been cancelled, so that they don't come at the
wrong time.

Out of scope: corrections for appointments never reminded.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone "Europe/Lisbon", switched on for reminders
  And C's language has the moved text "{clinic}: your appointment is now {date} {time}. Call {phone}."
  And C's language has the cancelled text "{clinic}: your appointment {date} {time} is cancelled. Call {phone}."
  And patient P with number "+351912345678"
  And a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time
  And P's day-before reminder was sent at 2030-03-13 10:02 UTC

Scenario: a move after a reminder sends one correction
  Given a receptionist moved the appointment to 2030-03-15 10:00
  When the reminder run runs at 2030-03-13 12:00 UTC
  Then the Europe provider has received an SMS to "+351912345678" holding "now 2030-03-15 10:00"
  And a run at 2030-03-13 12:05 UTC sends P nothing more

Scenario: a cancellation after a reminder sends one correction
  Given a receptionist cancelled the appointment
  When the reminder run runs at 2030-03-13 12:00 UTC
  Then the Europe provider has received an SMS to "+351912345678" holding "2030-03-14 10:00 is cancelled"

Scenario: a second move corrects the time the correction named
  Given a receptionist moved the appointment to 2030-03-15 10:00
  And the reminder run ran at 2030-03-13 12:00 UTC
  And a receptionist moved the appointment to 2030-03-16 10:00
  When the reminder run runs at 2030-03-13 13:00 UTC
  Then the Europe provider has received an SMS to "+351912345678" holding "now 2030-03-16 10:00"

Scenario: no correction once the old time has passed
  Given a receptionist cancelled the appointment at 2030-03-14 10:30 local time
  When the reminder run runs at 2030-03-14 10:35 UTC
  Then no provider has received a correction to "+351912345678"

Scenario: a bulk move sends one correction per reminded patient
  Given patients Q and S were each booked at C for 2030-03-14 10:00 and reminded
  And a receptionist moved P's, Q's and S's appointments at once to 2030-03-21 10:00
  When the reminder run runs at 2030-03-13 12:00 UTC
  Then each of P, Q and S has received one SMS holding "now 2030-03-21 10:00"
```

- An outcome-unknown reminder whose time changed also gets a
  correction (t97).
- A reminder recorded as rejected gets no correction.
- Django admin refuses to switch on a clinic whose language lacks the
  moved or the cancelled text.

Black-box: "a move after a reminder sends one correction".

Constraints:
- Each correction is a "correction due" event, stored under the key
  (appointment id, the time it corrects) before the provider call, and
  never sent twice.

Depends on: S4.

### S7. Stop reminders for a patient who asks

As a receptionist, I need to mark a patient "no SMS reminders", so
that a patient who asked is not texted.

Out of scope: patients opting out by SMS reply.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone "Europe/Lisbon", switched on for reminders
  And patient P with number "+351912345678"
  And a receptionist booked P at C on 2030-01-02 for 2030-03-14 10:00 local time

Scenario: a marked patient gets no reminder
  Given receptionist R marked P "no SMS reminders" on P's page
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then no provider has received an SMS to "+351912345678"

Scenario: a marked patient gets no correction
  Given P's day-before reminder was sent at 2030-03-13 10:02 UTC
  And receptionist R marked P "no SMS reminders"
  And a receptionist moved the appointment to 2030-03-15 10:00
  When the reminder run runs at 2030-03-13 12:00 UTC
  Then no provider has received an SMS to "+351912345678" after 2030-03-13 10:02 UTC

Scenario: unmarking restores later reminders
  Given receptionist R marked P "no SMS reminders"
  And R removed the mark on 2030-03-12
  When the reminder run runs at 2030-03-13 10:02 UTC
  Then the Europe provider has received one SMS to "+351912345678"
```

- The overview does not count a marked patient's reminders as due.

Black-box: "a marked patient gets no reminder".

Depends on: S5, S6.

---

## Dependency summary

```
S0 ──┐
ST ──┼──> 1b ──> S2 ──> S3 ──> S4 ──┬──> S5 ──┐
1a ──┘                              └──> S6 ──┴──> S7
```

- S0, ST and 1a can run in parallel.
- 1b to S4 are serial, because each edits the run's send path.
- S5 and S6 can run in parallel: S5 adds a page, and S6 adds the
  correction path.
- S7 needs both, because it changes the run's filtering and the
  overview's counts.

## Filing

The stories are not filed as beads. This file holds them. When they
are filed, each story's title becomes the bead title. Its sentence and
out-of-scope line go in `--description`, its acceptance goes in
`--acceptance` through a quoted heredoc, and its constraints go in
`--design`. Each takes `--parent <epic>`, and each "Depends on" becomes
a `blocks` edge.
