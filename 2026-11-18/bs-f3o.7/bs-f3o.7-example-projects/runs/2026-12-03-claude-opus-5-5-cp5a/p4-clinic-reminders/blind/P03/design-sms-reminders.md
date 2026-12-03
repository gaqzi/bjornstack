# SMS reminders for patients

## Epic

As a clinic owner, I need my patients reminded by SMS before each
appointment, so that fewer appointments are missed.

Exit test (owner, t3): Patients at the two Lisbon clinics get one reminder
24 hours before and one at 08:00 clinic-local on the day. Neither reminder is
ever sent twice, and managers can see per clinic each day how many were due,
sent and failed.

### Out of scope (owner, t2, t76)

- Two receptionists booking the same slot: an existing booking problem the
  reminders do not fix.
- Patients replying to a reminder, such as to confirm or cancel by SMS.
- Reminders by any channel other than SMS (email, push).
- Clinics or patients choosing reminder times: they are fixed at 24 hours
  before and 08:00 clinic-local on the day.
- Patients opting out of reminders: the clinic decides.
- Any "your appointment has changed / been cancelled" message (t76).

### Assumptions

The owner could not share the code (t4) and asked for the assumptions about
it to be recorded here. Facts the owner stated are marked as theirs.

- Each clinic has one time zone, set on the clinic (owner, t4).
- Appointments are booked in the clinic's local time (owner, t4).
- The app does not send any SMS today (owner, t69).
- Both providers accept a client reference and drop a repeated request that
  carries it (owner, t70).
- The PaaS's built-in alerts email the engineering team (owner, t84).
- The clinic has an admin page that staff use (owner, t22).
- A clinic record holds the clinic's name and its time zone name.
- An appointment record holds its clinic, patient, doctor, and local date
  and time.
- A patient record holds a mobile number as text.
- Receptionists book, move and cancel appointments through staff pages over
  HTTP. Staff move a doctor's appointments for a day together through one
  staff action, the bulk move.
- Staff use the Django admin.
- A manager role exists that can see every clinic. Receptionists do not
  have it.
- The PaaS can run a second process type from the same release as the web
  process, and its alerts can fire on the absence or presence of log
  events.

### Open decisions for the user

None. Every question in the session was answered by the owner or handed
back and settled as a call.

### Verification

Every decision below has its thread number, what was decided, and who
decided it.

Entry point, what is observed, and what is stubbed:

- t5: The tests book, move and cancel appointments through the
  receptionists' existing booking pages over HTTP.
  Source: testing__black-box-integration#enter-through-public-interface.
- t6: The tests send reminders by running the new reminder sender for real,
  as the deployed app runs it.
  Source: testing__black-box-integration#real-inside-stub-outside.
- t7: The tests judge the result by the SMS each stubbed provider received
  and the time it received them.
  Source: testing__black-box-integration#real-inside-stub-outside.
- t8: Both SMS providers are stubbed at their HTTP APIs.
  Source: testing__black-box-integration#real-inside-stub-outside.
- t9: Postgres runs for real in the tests.
  Source: testing__black-box-integration#real-inside-stub-outside.

Contract and compliance tests:

- t10: Provider contract tests cover only the send call and the replies our
  code acts on: accepted, number refused, timeout and error.
  Source: testing__contract#identify-what-you-use.
- t11: Those contract tests run against a stub of each provider.
  Source: testing__contract#tests-against-stub.
- t12: Each provider stub's expectations are checked against that
  provider's published API spec where one exists.
  Source: testing__contract#validate-against-artifact.
- t13: Every SMS provider passes one shared compliance suite.
  Source: compliance-test-suites#two-implementations-one-contract.

Languages and harness:

- t14: The black-box tests are written in Python.
  Source: the prompt, "written in Python with Django".
- t15: The unit tests are written in Python.
  Source: the prompt, "written in Python with Django".
- t16: Both kinds of test run on Django's own test runner.
  Source: the session's pick; it ships with Django and adds nothing.

Time in tests:

- t17: Unit tests pass the current time in as data when deciding which
  reminders are due.
  Source: time-in-tests#how-tests-get-times.
- t18: The black-box tests control the clock and move it forward.
  Source: time-in-tests#how-tests-get-times. Not past-dated data, because
  past appointments get no reminders.
- t19: That clock is passed in where the test builds the app (the web app
  and the worker). The shipped app has no setting that replaces the clock.
  Source: time-in-tests#controlled-clock-as-collaborator.

The unhappy path:

- t20: The feature's unhappy path is a moved appointment.
  Source: testing__black-box-integration#one-happy-one-unhappy. Not a
  cancelled one, because a move also needs rescheduling.
  Ranking of the failures a clinic could hit:
  1. A moved appointment is reminded at its old time. Wrong result: the
     patient arrives at the wrong time.
  2. A cancelled appointment is still reminded. Wrong result: a wasted
     trip.
  3. A reminder is sent twice. Degraded.
  4. A timed-out reminder is shown wrongly to staff. Degraded.
  5. No reminder is sent. Degraded.

  Failures 2 to 5 are scenarios in the stories whose rules they show.

What the actor does with each output next:

- t21 (owner): Managers open the failed reminders to see which patients
  missed a reminder. If one clinic's failures stand out, they follow up
  with that clinic.
- t22 (owner): Staff phone the patient. For a refused number, they correct
  it in the patient record. Refused numbers show up in a list on the
  clinic's admin page. Nothing is re-sent automatically.

The black-box suite runs the epic's pair below plus the scenarios each
story's black-box line adds. Every other rule is proven in unit tests.

Happy path (approved by the owner, t23):

```gherkin
Scenario: a patient at a Lisbon clinic gets both reminders
  Given clinic L in time zone Europe/Lisbon, with reminders switched on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-10 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-09 10:30 Lisbon time, an SMS to +351912345678 naming L, 10 June 2027 and 10:30
  And the Europe provider received, at 2027-06-10 08:00 Lisbon time, an SMS to +351912345678 naming L, 10 June 2027 and 10:30
  And no other SMS to +351912345678 was received by either provider
```

Unhappy path (approved by the owner, t24):

```gherkin
Scenario: a moved appointment is reminded only at its new time
  Given clinic L in time zone Europe/Lisbon, with reminders switched on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And the receptionist moved it on 2027-06-02 to 2027-06-17 10:30
  When the time reaches 2027-06-17 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, an SMS to +351912345678 naming 17 June 2027 and 10:30
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, an SMS to +351912345678 naming 17 June 2027 and 10:30
  And no SMS naming 10 June 2027 was received by either provider
```

### Architecture

Each decision gives its thread number, what was decided, and who decided
it: a strategy step, the prompt's words, the owner's answer, "the session's
pick, owner deferred" for an item the owner handed back, or "the session's
pick" for a builder's choice.

#### Capabilities and names

- t25: Appointments, the existing booking of patients into slots, is one
  capability the system owns.
  Source: domain-first-packaging#identify-domains.
- t26: Reminders is a capability of its own.
  Source: domain-first-packaging#identify-domains.
- t27: It is named `reminders`.
  Source: domain-first-packaging#name-for-domain; the prompt uses
  "reminder" for one thing throughout.
- t28: Sending SMS through the providers is a capability of its own.
  Source: domain-first-packaging#identify-domains.
- t85: The SMS capability is named `sms`. It names the channel it owns.
  Source: the session's pick, owner deferred (t68).
  - The other candidates were `texting`, `messaging`, `sms_gateway` and
    `outbound_sms`.
- t29: Appointments, reminders and `sms` never import one another. A
  coordinator, the reminder sender, calls `reminders` and `sms`.
  Source: domain-first-packaging#no-sibling-domain-imports.
- t62: Each package exports only what another package calls.
  Source: intentionally-public#default-unexported.
- t63: Reminders exports `reminders.Planned` (one reminder planned for an
  appointment) and `reminders.Attempt` (one try at sending it).
  Source: domain-first-packaging#exports-extend-package-name.
- `sms` exports `sms.Provider` (the send interface) and `sms.Outcome` (a
  provider's answer).
  Source: domain-first-packaging#exports-extend-package-name.

#### Data ownership

- t30: Appointments owns appointment data. Reminders reads it only through
  the appointment events that appointments stores.
  Source: boundary-communication#remove-back-doors.
- t31: Reminders owns the record of every planned reminder and every send
  attempt.
  Source: boundary-communication#single-owner.
- t32: `sms` owns which provider serves which region.
  Source: boundary-communication#single-owner.
- t33: The sender reads the patient's number at the moment it sends, not a
  copy taken at booking.
  Source: owner, t22, "correct it in the patient record".
- t53: All reminder data is stored in Postgres.
  Source: the prompt, "Django and Postgres".

#### Computation apart from coordination

- t34: Every decision the feature makes on data is a pure function, kept
  apart from the code that stores, sends and serves pages. That includes
  which reminders an appointment gets and when, which provider a number
  goes to, and each day's counts.
  Source: compute-or-coordinate#logic-apart-from-collaborators.
- t35: The sender receives the clock, the providers and the store already
  set up.
  Source: testing__unit#collaborators-received-set-up.

#### Another case of existing work

- t69 (owner): The app sends no SMS today, so the provider adapters are
  new. No existing case is reused.
  Source: earned-abstraction#search-before-implementing.
- t36: Each provider sits behind one send interface, `sms.Provider`.
  Source: the prompt, "We want to be able to switch providers".

#### Regions and providers

- t73 (owner): A patient's region is decided by the country code of their
  mobile number.
- t95: Europe is a list of country calling codes that staff edit. Every
  other code is the rest of the world.
  Source: the prompt, "one for Europe and one for the rest of the world".
- t74 (owner): Staff change which provider serves a region in the Django
  admin. The change takes effect from the next send.
- t96: A number's country code and validity are read with the
  `phonenumbers` library.
  Source: the session's pick; it is widely used and maintained.
- t100: The Lisbon clinics are switched on only after "Send reminders to
  numbers outside Europe through the rest-of-world provider" has landed.
  Source: the prompt, "through the right provider for the patient's
  region".

#### Clock and zone

The 08:00 reminder is read against the clinic's clock. Its zone is the one
set on the clinic (owner, t4). Every other instant is UTC.

- t37: Appointment times stay as the clinic's local date and time plus the
  clinic's zone name.
  Source: utc-computation#utc-unless-one-zone-matters.
- t38: The 08:00 reminder is computed in the clinic's own zone.
  Source: the prompt, "08:00 on the day of the appointment, in the
  clinic's local time".
- t39: The 24-hour reminder is due 24 elapsed hours before the
  appointment.
  Source: the prompt, "24 hours before their appointment". Not the same
  local time the day before, which is an hour off at clock changes.
- t40: Each moment a reminder is due is converted to UTC when it is
  planned.
  Source: utc-computation#convert-to-utc-on-entry.
- t41: The manager's counts group reminders by the clinic-local date they
  were due.
  Source: owner, t3, "per clinic each day".
- t42: The due-time unit tests use clinics east and west of UTC, at
  moments that fall on different dates.
  Source: utc-computation#test-east-and-west.
- t43: The sender's tests run with the machine's zone set east of UTC and
  again west of it.
  Source: utc-computation#run-tests-in-other-zones.
- No input arrives with a time carrying its source's own offset, so no
  offset is kept.

#### Which reminders exist

- t75 (owner): A reminder whose moment has already passed when the
  appointment is booked or moved is skipped. An appointment booked less
  than 24 hours ahead gets only the 08:00 reminder, if 08:00 is still
  ahead. An appointment at or before 08:00 gets no 08:00 reminder.
- t102: A reminder whose moment falls in the same minute as the booking is
  still sent.
  Source: owner, t75, "booked less than 24 hours ahead". Not skipped,
  because that would contradict t75's wording.
- t77 (owner): "The same reminder" means the same appointment, the same
  kind, and the same appointment time.
- t76 (owner): After a move or a cancellation, the patient gets only the
  reminders for the new situation. No change notice is sent.
- t80 (owner): When a clinic is switched on, its future appointments get
  reminders, with t75 applied.

#### What a run does after a stop

- t86: Appointment rows are written only by a projector of stored
  appointment events.
  Source: design-for-replay#state-only-from-projectors.
  - The owner handed this back (t83), and the rule settles it. The
    structural story "Record each appointment change as a stored event"
    lands before slice 1.
- t44: A booking, move or cancellation stores its appointment event first.
  The appointment row follows from that event (as reworded by t86).
  Source: design-for-replay#act-only-after-stored.
- t45: A bulk move stores all of its appointment events in one write.
  Source: tenets/design-for-replay.md, Many records at once.
  - This rule has no id for this item.
- t46: Reminders are planned and withdrawn only by a reaction that reads
  appointment events in order from its stored checkpoint.
  Source: design-for-replay#state-only-from-projectors.
- t47: The sender stores an "attempt started" event before it calls a
  provider.
  Source: design-for-replay#act-only-after-stored.
- t48: The provider's answer is stored as its own event before anything
  acts on it.
  Source: design-for-replay#outside-effect-once-per-event.
- t89: Each reminder's client reference is "reminders-" followed by the
  reminder's id, the same on every request for that reminder.
  Source: tenets/design-for-replay.md, Outside work that cannot be undone.
  - This rule has no id for this item.
- The order for one reminder is:
  1. Store "attempt started".
  2. Call the provider with the client reference.
  3. Store the provider's answer.
- A second run that finds "attempt started" with no answer stored calls
  the provider again with the same client reference. The provider drops
  the repeat (owner, t70).
- t49: An appointment change and a send attempt for the same appointment
  can never happen at the same time.
  Source: the prompt, "including when many are moved at once".
- t50: The only thing the feature changes at a provider is the SMS it
  sends. Nothing is read from the providers except their answers to a send
  (owner, t72: "sent" means accepted by the provider).
  Source: the prompt, "Reminders go out through the right provider".

#### Failures

- t71 (owner): A timeout is retried with the same client reference, up to
  the appointment time. Failures that prove nothing was sent are also
  retried, up to the appointment time.
- t91: Every failure except the provider refusing the number is retried.
  Source: owner, t71.
- t90: A retry goes to the same provider as the reminder's first attempt.
  Source: owner, t71, "retry with the same key". Not the current provider,
  because the key only dedupes there.
- t92: Each retry waits twice as long as the one before, up to a cap.
  Source: the session's pick; it lets a struggling provider recover.
  - Size: the first retry comes after 1 minute, and the wait is capped at
    30 minutes.
- t82 (owner): A patient with no mobile number, or one that fails our own
  check, is sent nothing and appears in the same admin list as refused
  numbers.
- t93: A reminder that is past due and still being retried is listed for
  staff as "still trying".
  Source: the prompt, "When a provider times out or rejects a number,
  staff can find out".
- t103 (owner): A listed reminder stays on the clinic's admin page until
  its appointment has passed, even after staff correct the number.
- t72 (owner): "Sent" means the provider accepted the SMS.
- t94: "Failed" counts reminders whose number was refused, reminders that
  couldn't be sent at all, and reminders that gave up.
  Source: owner, t3, "how many were due, sent and failed".

#### Runtime

- t51: A worker process separate from the web process runs the sender once
  a minute.
  Source: the session's pick; 08:00 sends need minute-level timing.
- t52: The worker uses Postgres as its only queue.
  Source: the session's pick; no new infrastructure to run.

#### Rollout flag

- t54: No reminder is sent for a clinic whose switch is off. This is
  checked at the moment of sending.
  Source: flag-your-changes#wire-behind-flag-off.
- t55: The switch is per clinic, starting with the two Lisbon clinics.
  Source: flag-your-changes#activate-progressively.
- t56: The switch is named `sms_reminders`. True means that clinic's
  reminders go out.
  Source: flag-your-changes#name-and-classify-flag.
- t78 (owner): It is a rollout flag, removed once every clinic is on.
- t79 (owner): Staff flip it per clinic in the Django admin.
- t101: The `sms_reminders` flag is removed in a change of its own once
  every clinic is on.
  Source: flag-your-changes#remove-rollout-flags.

#### Shipping and rollback

- t57: Each slice ships and rolls back on its own. Switching a clinic off
  reverts what that clinic sees.
  Source: many-more-much-smaller-steps#shared-rollback-fate.
- t58: No story mixes structural and behavioural change.
  Source: many-more-much-smaller-steps#mixed-structural-behavioral.

#### Failure signals

- t59: The worker logs one structured event per pass and one per attempt,
  each carrying the clinic, the reminder kind and the outcome.
  Source: dont-fly-blind#no-failure-signals.
- t60: The manager page shows the due count next to the sent and failed
  counts, never sent alone.
  Source: dont-fly-blind#vanity-metrics.
- t61: The manager page shows when the sender last ran.
  Source: dont-fly-blind#no-failure-signals.
- t97: The PaaS alerts email engineering when the worker stops logging
  passes.
  Source: owner, t84.
  - Size: after 5 minutes without a pass.
- t98: The PaaS alerts also email engineering when a reminder stays unsent
  past its moment.
  Source: dont-fly-blind#no-failure-signals.
  - Size: after 15 minutes.

#### Pages and texts

- t99: The manager page lists only clinics with `sms_reminders` on.
  Source: the session's pick; there is nothing to show for the others.
- t65: The manager page shows one clinic-local day at a time, today by
  default.
  Source: the session's pick; every day stays reachable.
- t81 (owner): The reminder texts are:
  - Day before: "Reminder: you have an appointment at {clinic} on {date} at {time}."
  - Morning of: "Reminder: your appointment at {clinic} is today at {time}."
- t87: The reminders are written in English.
  Source: the session's pick, owner deferred (t81); it matches the wording
  the owner gave.
- t88: The date is written like "10 June 2027" and the time in 24-hour
  form like "10:30".
  Source: the session's pick, owner deferred (t81); there is no day/month
  order to misread.

#### Where the reasoning lives

- t64: The feature's reasoning is kept in this design section.
  Source: say-it-once#feature-reasoning-in-design-doc.

#### First-slice decisions

- t66: Slice 0 adds the worker process on the PaaS, which runs once a
  minute and logs each pass and nothing else. The codebase has never run a
  background process.
  Source: thin-vertical-slice#needs-slice-zero.
- t67: Each part the prompt names becomes its own vertical slice, with the
  24-hour reminder first.
  Source: thin-vertical-slice#one-slice-not-split.
- Every slice and its mark:
  - Slice 0: "Run a reminder worker beside the web process".
  - Structural, before slice 1: "Record each appointment change as a
    stored event".
  - Slice 1, vertical, the walking skeleton: "Remind a patient the day
    before their appointment".
  - Vertical: every later story.
- No cut was made because something was too large to review.

#### Shared contracts

The event names, kinds and reasons below are the session's pick: they name
what each fact records.

- Appointment events, stored by appointments:
  - `AppointmentRecorded`: an appointment that existed before the
    migration.
  - `AppointmentBooked`
  - `AppointmentMoved`: carries the old and the new local time.
  - `AppointmentCancelled`

  Each carries the appointment id, the clinic id, the patient id, the
  doctor id, the local date and time, and the clinic's zone name.
- Reminder kinds: `day_before`, `morning_of`.
- Reminder events, stored by reminders:
  - `ReminderPlanned`: reminder id, appointment id, kind, the appointment
    local time it names, the due moment in UTC.
  - `ReminderWithdrawn`
  - `ReminderAttemptStarted`: reminder id, provider, client reference.
  - `ReminderAccepted`
  - `ReminderRefused`
  - `ReminderNotAnswered`
  - `ReminderGaveUp`
  - `ReminderUnsendable`: reason "no mobile number" or "not a valid mobile
    number".
- Counts: "sent" counts `ReminderAccepted`. "Failed" counts
  `ReminderRefused`, `ReminderUnsendable` and `ReminderGaveUp` (t94).
- Reasons shown on the clinic's admin page:
  - "number refused by provider"
  - "no mobile number"
  - "not a valid mobile number"
  - "provider did not answer, still trying"
  - "provider did not answer, gave up"
- Migrations: the planning lane and the sending lane both add migrations
  to the `reminders` app. Whichever merges second renumbers its
  migrations.
- The sending code (the worker's send step) is changed by the sending lane
  only, in order. The planning reaction is changed by the planning lane
  only, in order.

---

## Stories

### Run a reminder worker beside the web process

Slice 0. For the people who run the system: it adds the worker that every
reminder story uses. It does no business work.

Acceptance:
- The PaaS runs a worker process from the same release as the web process
- The worker logs one structured "reminder worker pass" event per minute
- When the worker has logged no pass for 5 minutes, the PaaS emails the
  engineering team

Black-box: none.

Notes: The worker is a Django management command that the PaaS's process
definition starts.

### Record each appointment change as a stored event

Structural. Booking, moving, cancelling and bulk moving each store an
appointment event, and a projector writes the appointment rows from those
events. "Remind a patient the day before their appointment" and every
later reminder story read these events.

Acceptance:
- Every existing test of booking, moving, cancelling and bulk moving
  passes unchanged
- Every appointment that exists before the migration has a stored
  `AppointmentRecorded` event
- Rebuilding the appointment rows from the stored events gives the same
  rows

Black-box: none.

Constraints:
- Two receptionists booking the same slot get the same outcome they get
  today.
- A bulk move stores all of its events in one write, so a failure part way
  stores none of them.
- A receptionist sees their change on the next page load, as they do
  today.
- Stored events are never edited.

Notes: I couldn't estimate the size without the code. If it goes over
about 250 changed lines (the limit for concurrency work), cut it into one
structural story per action: booking, moving, cancelling, bulk moving.

### Remind a patient the day before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need each patient texted 24 hours before their
appointment, so that fewer appointments are missed.

Out of scope: the 08:00 reminder; moves and cancellations; failures.

Acceptance:

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon
  And patient P with mobile number +351912345678

Scenario: a patient booked well ahead is reminded 24 hours before
  Given sms_reminders is on for L
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the Europe provider received, at 2027-06-09 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 10 June 2027 at 10:30." for +351912345678
  And no other SMS to +351912345678 was received by either provider

Scenario: the reminder keeps 24 hours across the clock change
  Given sms_reminders is on for L
  And P's appointment at L at 2027-03-28 10:30, booked by the receptionist on 2027-03-20
  When the time reaches 2027-03-28 00:00 in Lisbon
  Then the Europe provider received, at 2027-03-27 09:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 28 March 2027 at 10:30." for +351912345678

Scenario Outline: a late booking gets the day-before reminder only if 24 hours remain
  Given sms_reminders is on for L
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist at <booked>
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then the Europe provider received the day-before reminder for +351912345678 <when>

  Examples:
    | booked           | when                            |
    | 2027-06-09 10:29 | at 2027-06-09 10:30 Lisbon time |
    | 2027-06-09 10:30 | at 2027-06-09 10:30 Lisbon time |
    | 2027-06-09 10:31 | never                           |

Scenario: a clinic switched off before the reminder's moment sends nothing
  Given sms_reminders is on for L
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And staff switched sms_reminders off for L on 2027-06-05
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then neither provider received an SMS to +351912345678
```

Black-box: the booked-well-ahead scenario, which is the first half of the
epic's happy path.

Constraints:
- An "attempt started" event is stored before the provider is called.

Depends on: Run a reminder worker beside the web process; Record each
appointment change as a stored event.

Notes: Until "Send reminders to numbers outside Europe through the
rest-of-world provider" lands, every number goes to the Europe provider.
No clinic is switched on before then (t100).

### Remind a patient at 08:00 on the day of their appointment

As a clinic owner, I need each patient texted at 08:00 clinic time on the
day of their appointment, so that fewer appointments are missed.

Acceptance:

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678

Scenario: a patient is reminded at 08:00 on the day
  Given P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678

Scenario Outline: the morning reminder is sent only while 08:00 is ahead and before the appointment
  Given P's appointment at L at <appointment>, booked by the receptionist at <booked>
  When the time reaches <appointment> in Lisbon
  Then the Europe provider received the morning-of reminder for +351912345678 <when>

  Examples:
    | appointment      | booked           | when                            |
    | 2027-06-10 10:30 | 2027-06-09 22:00 | at 2027-06-10 08:00 Lisbon time |
    | 2027-06-10 10:30 | 2027-06-10 07:59 | at 2027-06-10 08:00 Lisbon time |
    | 2027-06-10 10:30 | 2027-06-10 08:00 | at 2027-06-10 08:00 Lisbon time |
    | 2027-06-10 10:30 | 2027-06-10 08:01 | never                           |
    | 2027-06-10 08:00 | 2027-06-01 09:00 | never                           |
    | 2027-06-10 08:01 | 2027-06-01 09:00 | at 2027-06-10 08:00 Lisbon time |
```

Black-box: the epic's happy path, which this story completes.

Depends on: Remind a patient the day before their appointment.

### Remind a patient of the new time when their appointment is moved

As a clinic owner, I need a moved appointment reminded only at its new
time, so that fewer appointments are missed.

Out of scope: any "your appointment changed" message (t76).

Acceptance:

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment A at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01

Scenario: a moved appointment is reminded only at its new time
  Given the receptionist moved A on 2027-06-02 to 2027-06-17 10:30
  When the time reaches 2027-06-17 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
  And no SMS naming "10 June 2027" was received by either provider

Scenario: a move after the day-before reminder brings no change notice
  Given the receptionist moved A on 2027-06-09 12:00 to 2027-06-17 10:30
  When the time reaches 2027-06-17 08:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
  And no other SMS to +351912345678 was received after 2027-06-09 12:00

Scenario: a move to less than 24 hours ahead gets only the morning reminder
  Given the receptionist moved A on 2027-06-09 12:00 to 2027-06-10 09:00
  When the time reaches 2027-06-10 09:00 in Lisbon
  Then the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 09:00." for +351912345678
  And no other SMS to +351912345678 was received after 2027-06-09 12:00

Scenario: a move back to a time already reminded does not repeat that reminder
  Given the receptionist moved A on 2027-06-09 11:00 to 2027-06-11 10:30
  And the receptionist moved A on 2027-06-09 11:30 back to 2027-06-10 10:30
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then the Europe provider received "Reminder: you have an appointment at Lisbon Central on 10 June 2027 at 10:30." for +351912345678 once
  And the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
```

Black-box: the first scenario, which is the epic's unhappy path.

Constraints:
- An appointment change and a send attempt for the same appointment can
  never happen at the same time, so an old-time reminder never goes out
  after a move is stored.

Depends on: Remind a patient at 08:00 on the day of their appointment.

### Stop reminding a patient whose appointment is cancelled

As a clinic owner, I need a cancelled appointment never reminded, so that
patients don't come for nothing.

Acceptance:

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment A at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01

Scenario: a cancelled appointment gets no reminder
  Given the receptionist cancelled A on 2027-06-02
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then neither provider received an SMS to +351912345678

Scenario: a cancellation after the day-before reminder stops the morning reminder
  Given the receptionist cancelled A on 2027-06-09 12:00
  When the time reaches 2027-06-10 10:30 in Lisbon
  Then no SMS to +351912345678 was received after 2027-06-09 12:00
```

Black-box: none.

Constraints:
- An appointment change and a send attempt for the same appointment can
  never happen at the same time.

Depends on: Remind a patient of the new time when their appointment is
moved.

### Keep reminders right when a doctor's appointments are moved together

As a clinic owner, I need every appointment in a bulk move reminded only
at its new time, so that fewer appointments are missed.

Acceptance:

```gherkin
Scenario: a bulk move reminds each patient only at the new time
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And patient Q with mobile number +351912345679
  And P's appointment with doctor D at L at 2027-06-10 10:30, booked on 2027-06-01
  And Q's appointment with doctor D at L at 2027-06-10 11:30, booked on 2027-06-01
  And staff moved D's appointments on 2027-06-10 to 2027-06-17, keeping their times, on 2027-06-08
  When the time reaches 2027-06-17 12:00 in Lisbon
  Then the Europe provider received, at 2027-06-16 10:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-16 11:30 Lisbon time, "Reminder: you have an appointment at Lisbon Central on 17 June 2027 at 11:30." for +351912345679
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345678
  And the Europe provider received, at 2027-06-17 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 11:30." for +351912345679
  And no SMS naming "10 June 2027" was received by either provider
```

Black-box: this scenario.

Constraints:
- An appointment change and a send attempt for the same appointment can
  never happen at the same time, for every appointment in the move.

Depends on: Remind a patient of the new time when their appointment is
moved.

### Send reminders to numbers outside Europe through the rest-of-world provider

As a clinic owner, I need each reminder sent through the provider for the
patient's region, so that patients with non-European numbers are reminded
too.

Acceptance:

```gherkin
Scenario Outline: the provider is chosen by the number's country code
  Given Europe's list holds country codes 351 and 34
  And clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number <number>
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the <provider> provider received the day-before reminder for <number>

  Examples:
    | number        | provider      |
    | +351912345678 | Europe        |
    | +34612345678  | Europe        |
    | +12025550123  | rest-of-world |
    | +447700900123 | rest-of-world |
```

- Staff can add country codes to Europe's list, and remove them, in the
  Django admin

Black-box: the +12025550123 row.

Depends on: Remind a patient the day before their appointment.

Notes: The rest-of-world adapter joins the shared provider compliance
suite (t13).

### Let staff change which provider serves a region

As a clinic owner, I need staff to switch a region's provider without a
deploy, so that reminders keep going out when a provider is replaced.

Acceptance:

```gherkin
Scenario: a region's new provider is used from the next send
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And staff set Europe's provider to the rest-of-world provider on 2027-06-05
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the rest-of-world provider received the day-before reminder for +351912345678
  And the Europe provider received nothing
```

Black-box: none.

Depends on: Send reminders to numbers outside Europe through the
rest-of-world provider.

### Show staff the patients a reminder could not reach

As a clinic owner, I need staff to see each patient whose reminder could
not be sent, so that they can phone the patient instead.

Acceptance:

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on

Scenario: a number the provider refuses is listed and not retried
  Given patient P with mobile number +351912345678
  And the Europe provider refuses +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then L's admin page lists P, +351912345678, 10 June 2027 10:30, the day-before reminder and "number refused by provider"
  And the Europe provider received one request for P's day-before reminder

Scenario Outline: a number we cannot send to is listed and nothing is sent
  Given patient Q with mobile number <number>
  And Q's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then L's admin page lists Q with "<reason>"
  And neither provider received a request for Q

  Examples:
    | number  | reason                    |
    | none    | no mobile number          |
    | "12345" | not a valid mobile number |

Scenario: a corrected number is used for the next reminder
  Given patient P with mobile number +351912345678
  And the Europe provider refuses +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And staff corrected P's number to +351912345670 on 2027-06-09 13:00
  When the time reaches 2027-06-10 08:30 in Lisbon
  Then the Europe provider received, at 2027-06-10 08:00 Lisbon time, "Reminder: your appointment at Lisbon Central is today at 10:30." for +351912345670

Scenario Outline: a listed reminder stays until its appointment has passed
  Given patient P with mobile number +351912345678
  And the Europe provider refuses +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01
  And staff corrected P's number to +351912345670 on 2027-06-09 13:00
  When staff open L's admin page at <opened> Lisbon time
  Then P's day-before reminder <shown>

  Examples:
    | opened           | shown                                       |
    | 2027-06-10 10:30 | is listed with "number refused by provider" |
    | 2027-06-10 10:31 | is not listed                               |
```

Black-box: the refused-number scenario.

Depends on: Let staff change which provider serves a region, because it
changes the same sending code.

### Keep trying a reminder the provider did not answer, without sending it twice

As a clinic owner, I need a reminder that the provider did not answer
retried safely, so that patients are reminded once even when a provider
struggles.

Acceptance:

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And patient P with mobile number +351912345678
  And P's appointment at L at 2027-06-10 10:30, booked by the receptionist on 2027-06-01

Scenario Outline: a failure other than a refused number is retried with the same reference
  Given the Europe provider <answer> on its first request for P's day-before reminder
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the Europe provider received a second request for P's day-before reminder at 2027-06-09 10:31 Lisbon time
  And both requests carry the client reference of P's day-before reminder

  Examples:
    | answer                 |
    | times out              |
    | refuses the connection |
    | answers with an error  |

Scenario: a reminder still being retried is shown to staff
  Given the Europe provider times out on every request
  When the time reaches 2027-06-09 10:45 in Lisbon
  Then L's admin page lists P's day-before reminder with "provider did not answer, still trying"

Scenario: retrying stops at the appointment time
  Given the Europe provider times out on every request
  When the time reaches 2027-06-10 12:00 in Lisbon
  Then no request for P's day-before reminder was received after 2027-06-10 10:30 Lisbon time
  And L's admin page lists P's day-before reminder with "provider did not answer, gave up"

Scenario: a worker stopped before recording the provider's answer retries with the same reference
  Given the worker stopped after the Europe provider accepted P's day-before reminder and before recording it
  When the worker runs again
  Then the Europe provider received a second request carrying the client reference of P's day-before reminder

Scenario: a retry stays with the reminder's first provider
  Given the Europe provider times out on its first request for P's day-before reminder
  And staff set Europe's provider to the rest-of-world provider on 2027-06-09 10:30
  When the time reaches 2027-06-09 12:00 in Lisbon
  Then the Europe provider received the second request for P's day-before reminder
  And the rest-of-world provider received no request for P's day-before reminder
```

- When a reminder is still unsent 15 minutes after its moment, the PaaS
  emails the engineering team

Black-box: the "times out" row.

Depends on: Show staff the patients a reminder could not reach.

### Show managers each day whether reminders are working

As a manager, I need each clinic's reminders for a day counted as due,
sent and failed, so that I can follow up with a clinic whose failures
stand out.

Acceptance:

```gherkin
Background:
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders on
  And clinic M "Lisbon Norte" in time zone Europe/Lisbon, with sms_reminders on

Scenario: a day's reminders are counted per clinic
  Given P's, Q's and R's day-before reminders at L were due on 2027-06-09
  And the Europe provider accepted P's and Q's
  And the Europe provider refused R's number
  When the manager opens the reminders page for 2027-06-09
  Then L's row shows due 3, sent 2, failed 1
  And M's row shows due 0, sent 0, failed 0

Scenario: the failed count opens the failed reminders
  Given R's day-before reminder at L, due on 2027-06-09, was refused by the Europe provider
  When the manager opens L's failed reminders for 2027-06-09
  Then the list shows R, R's number, the appointment's date and time, and "number refused by provider"

Scenario: a reminder counts on the clinic-local date it was due
  Given P's day-before reminder at L was due at 2027-06-09 23:30 UTC
  When the manager opens the reminders page for 2027-06-10
  Then L's row shows due 1

Scenario: a reminder still being retried is due but not yet sent or failed
  Given P's day-before reminder at L, due on 2027-06-09, is still being retried
  When the manager opens the reminders page for 2027-06-09
  Then L's row shows due 1, sent 0, failed 0
```

- The page shows when the sender last ran
- A receptionist who opens the page gets 403

Black-box: the per-clinic counts scenario.

Depends on: Keep trying a reminder the provider did not answer, without
sending it twice.

### Remind patients already booked when a clinic is switched on

As a clinic owner, I need a clinic's existing bookings reminded from the
moment it is switched on, so that its patients miss fewer appointments
from day one.

Acceptance:

```gherkin
Scenario Outline: switching on plans reminders for future appointments
  Given clinic L "Lisbon Central" in time zone Europe/Lisbon, with sms_reminders off
  And patient P with mobile number +351912345678
  And P's appointment at L at <appointment>, booked by the receptionist on 2027-06-01
  And staff switched sms_reminders on for L at 2027-06-09 12:00
  When the time reaches 2027-06-12 00:00 in Lisbon
  Then P's day-before reminder was <day before>
  And P's morning-of reminder was <morning of>

  Examples:
    | appointment      | day before                               | morning of                               |
    | 2027-06-11 10:30 | received at 2027-06-10 10:30 Lisbon time | received at 2027-06-11 08:00 Lisbon time |
    | 2027-06-10 10:30 | never received                           | received at 2027-06-10 08:00 Lisbon time |
    | 2027-06-09 15:00 | never received                           | never received                           |
```

Black-box: none.

Depends on: Remind a patient at 08:00 on the day of their appointment.

---

## Dependency summary

- "Run a reminder worker beside the web process" and "Record each
  appointment change as a stored event" have no dependencies and can run
  in parallel.
- "Remind a patient the day before their appointment" needs both of them.
- After it, two lanes run in parallel:
  - **Planning lane**, in order:
    1. Remind a patient at 08:00 on the day of their appointment
    2. Remind a patient of the new time when their appointment is moved
    3. Stop reminding a patient whose appointment is cancelled
    4. Keep reminders right when a doctor's appointments are moved
       together

    "Remind patients already booked when a clinic is switched on" also
    needs only the 08:00 story. It changes the same planning reaction, so
    it runs in this lane after the stories ahead of it.
  - **Sending lane**, in order:
    1. Send reminders to numbers outside Europe through the rest-of-world
       provider
    2. Let staff change which provider serves a region
    3. Show staff the patients a reminder could not reach
    4. Keep trying a reminder the provider did not answer, without
       sending it twice
    5. Show managers each day whether reminders are working
- The two lanes share the `reminders` migrations. Whichever merges second
  renumbers its migrations.
- Rollout: the Lisbon clinics are switched on once the rest-of-world story
  has landed (t100). The exit test (t3) is met once both lanes have
  landed.
- The removal of the `sms_reminders` flag is a later change of its own,
  once every clinic is on (t101).
