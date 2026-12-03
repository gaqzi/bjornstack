# SMS reminders for patients

Each decision below names who made it. The forms used are:

- "owner, tN": the owner's answer on thread tN.
- A quoted line: the owner's first prompt.
- `strategy#step`: a step of a project strategy.
- "session's pick": a builder's choice.
- "session's pick, owner deferred (tN)": the owner handed thread tN back.

## Epic

As a clinic owner, I need my patients reminded by SMS before their
appointments, so that fewer booked slots go unused. (owner, t2)

What is true after it ships (owner, t4): patients in clinics that have
reminders turned on get exactly one SMS 24 hours before their appointment
and one at 08:00 local time on the day, both matching their current
appointment. Managers can see, per clinic per day, how many were due,
sent and failed.

### Out of scope (owner, t3)

- Patients replying to a reminder, for example to confirm or cancel.
- Reminders by any channel other than SMS.
- Reminder times other than 24 hours before and 08:00 local on the day.
- Clinics editing the reminder wording.
- Stopping two receptionists from booking the same slot.

### Open decisions for the user

- **Which language each clinic uses** (owner, t31 and t48: not decided
  yet). Each clinic has a language setting that staff fill in. A clinic
  cannot be turned on until it is set. Affects Slice 1 and Slice 2.
- **Which calling codes are on the Europe list** (owner, t49: not decided
  yet). Staff keep the list in Django admin. Fill it in before the
  Lisbon clinics are turned on. Otherwise Lisbon numbers go to the
  rest-of-world provider. Affects Slice 7, and Slice 2 until Slice 7
  lands.
- **The wording of each reminder text in each language** (owner, t31:
  the owner supplies the texts). Each text holds the clinic's name, the
  date, the local time and the clinic's phone number. Slice 2 needs the
  day-before text and Slice 6 the same-day text, in each language a
  clinic is set to.

### Facts given by the owner

- Each clinic has one time zone, set on the clinic. Appointments are
  booked in the clinic's local time. (owner, t1, t37)
- About 120 clinics in 9 countries, and about 6,000 appointments a day.
  (owner, t1)
- Today an appointment's start is a Django `DateTimeField` with
  `USE_TZ` on. (owner, t37)
- The clinic settings page is a page in the app. The clinic's
  receptionists and its manager can open it. (owner, t50)
- Neither provider accepts an idempotency key or a lookup by our own
  reference. (owner, t27)
- Sentry is used for errors, and the PaaS has log alerts. (owner, t102)
- The first clinics to turn on are the two in Lisbon. (owner, t36)
- There is no SMS opt-out today. (owner, t32)

### Domain rules decided

| Rule | Decided by |
|------|------------|
| "Sent" means the provider accepted the message. No delivery reports are read. | owner, t18 |
| A booking or move less than 24 hours ahead gets no day-before reminder. It gets only the 08:00 reminder, if that is still ahead. | owner, t22 |
| An appointment that starts before 08:00 local gets no same-day reminder. | owner, t23 |
| A reminder may go out up to 60 minutes after it was due. After that it is missed, and counted as failed. | owner, t24 |
| "24 hours before" means the same clock time on the day before, across daylight-saving changes too. | owner, t25 |
| A move or cancellation after a reminder went out sends nothing extra. A moved appointment gets reminders for its new time under the usual rules. | owner, t26 |
| An outcome that can't be known (a timeout, or a server error after the request went out) is recorded as unknown and never resent. A missed reminder is better than a duplicate. | owner, t28; call t40 |
| A send the provider surely did not take (no connection, or a "try later" answer) is tried again on each pass, until 60 minutes after it was due. | call t39, from t24 |
| A number the provider rejects is recorded as rejected, with the provider's reason. | call t41, from t19 |
| A patient's region comes from the country code of their phone number. | owner, t29 |
| A number whose calling code is not on the Europe list goes to the rest-of-world provider. | call t69, from "one for Europe and one for the rest of the world" |
| Staff choose the provider for each region in Django admin, one setting per region, effective from the next send. | owner, t30 |
| One text per reminder type and language, holding the clinic's name, the date, the local time and the clinic's phone number. | owner, t31, t21 |
| A patient with no mobile number gets no SMS. The reminder is recorded as "no number" and counted as failed. | owner, t32 |
| Managers see their own clinics. Owners see all clinics. | owner, t33 |
| The managers' page shows due, sent, failed and unknown. Failed counts rejected, missed and no-number reminders. | owner, t34 |
| A "day" on the managers' page is the clinic's local date on which the reminder was due. | call t44, utc-computation#utc-unless-one-zone-matters |
| A reminder is identified by its appointment, its type and the start time it names, so it is never sent twice. | call t72, from "A patient never gets the same reminder twice" |
| When a clinic is turned on, its existing future appointments get reminders, starting from the next reminder that falls due. | owner, t36 |
| Staff find failed reminders in a list on the clinic settings page, then phone the patient and fix the number. | owner, t19, t50 |
| The failed list shows each reminder that was rejected, missed, had no number, or has an unknown outcome, each with its reason. | call t42, from t19, t20, t28 |
| Staff reach the failed list from the clinic settings page, and managers from a day's counts. | call t43, from t19, t20 |
| The settings page shows today's failed list, with a date the reader can change. | call t106, from t20 |
| A manager or receptionist opening another clinic's page is answered 403. | call t46, session's pick: Django's usual permission answer |
| Each reminder's status is one of: due, sent, rejected, unknown, missed, no number, skipped. | call t107, from t18, t22, t23, t24, t28, t32, t41 |

What each actor does next with each output:

- A patient comes to the appointment, or phones the clinic to cancel.
  That is why the SMS holds the clinic's phone number. (owner, t21)
- A receptionist phones the patient behind a failed reminder and fixes
  the number. (owner, t19)
- A manager opens a day's failed list to see which patients were
  affected and why. (owner, t20)

### Verification

**Entry points and what is observed**

- The reminder run.
  - Setup goes through the booking pages, with the Django test client
    used as a receptionist.
  - The reminder worker's pass runs with a clock the test controls.
  - Observed: the SMS the provider stubs received, and each reminder's
    status.
- The managers' counts page, over HTTP. Observed: the page.
- Two stories add their own boundary pair:
  - Slice 1, for the reminder settings in Django admin.
  - Slice 5, for the failed list on the clinic settings page.

**What runs for real and what is stubbed**

- Django, Postgres and the reminder worker run for real.
- Both SMS providers are stubbed at their HTTP APIs, and each stub
  records the messages it receives.
- Decided by call t6, testing__black-box-integration#real-inside-stub-outside.

**Contract and compliance tests**

- Each provider has consumer-side contract tests for only the calls we
  make: a send, a rejected number, a timeout. (call t7,
  testing__contract#identify-what-you-use)
- Both provider adapters pass one shared compliance suite for the send
  interface. (call t8,
  compliance-test-suites#two-implementations-one-contract)

**Time**

- Which reminders are due, and when, is tested in unit tests with "now"
  passed in as data. (call t9, time-in-tests#how-tests-get-times)
- The black-box tests set and move a clock of their own. Their subject
  is reminders going out as time passes. (call t10,
  time-in-tests#how-tests-get-times)
- That clock is passed to the worker where it is built. Nothing shipped
  reads a test setting for "now". (call t11,
  time-in-tests#controlled-clock-as-collaborator)
- In a scenario, "the time at C reaches T" means the test sets its
  clock to T and the worker runs one pass. "The worker's next pass runs
  at T" means a single pass at T after the gap the scenario names. Each
  black-box scenario runs once and must pass.
- Every time-of-day computation is tested with a clinic zone east of
  UTC and one west of it, at moments that fall on different dates.
  (call t12, utc-computation#test-east-and-west)
- Tests that read the clock run with the machine's zone set east of UTC
  and again west of it. (call t86,
  utc-computation#run-tests-in-other-zones)

**Languages and harness**

- The black-box tests are written in Python. (call t5, from "It is
  written in Python with Django and Postgres")
- The unit tests are written in Python. (call t13, same source)
- The unit tests run under pytest with pytest-django. (call t14,
  session's pick: the usual Django test harness)

**Unit tests and the black-box budget**

- These are proven in unit tests, not through the pages: due times and
  skips, the 60-minute window, provider choice, sorting provider answers
  into outcomes, the texts, and the daily counts. (call t16,
  testing#push-tests-down, testing#layer-by-what-you-verify)
- Each boundary gets one happy and one unhappy black-box scenario.
  (call t15, testing#budget-each-layer,
  testing__black-box-integration#one-happy-one-unhappy)
  - The reminder run's unhappy path is a moved appointment being
    reminded of its old time. (owner, t17)
  - The managers' page's unhappy path is a manager opening another
    clinic's counts, because data exposure ranks first. (call t45)
  - Both pairs were approved by the owner (t51, t52).

**Black-box pairs**

Reminder run:

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"

Scenario: a booked patient is reminded the day before
  Given a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received one SMS to "+351910000001" holding "Clinic One", "10:00" and "+351210000000"

Scenario: a moved appointment is not reminded at its old time
  Given a receptionist booked P at C for 2031-03-12 10:00
  And a receptionist moved that appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"
```

Managers' counts page:

```gherkin
Scenario: a manager sees a day's reminder counts for their clinic
  Given clinic C with reminders turned on
  And manager M of C
  And a reminder due at C on 2031-03-11 that E accepted
  And a reminder due at C on 2031-03-11 whose number E rejected
  When M opens C's reminder counts for 2031-03-11
  Then the page shows due 2, sent 1, failed 1, unknown 0

Scenario: a manager cannot see another clinic's counts
  Given clinic A
  And clinic B
  And manager M of A
  When M opens B's reminder counts for 2031-03-11
  Then M is answered 403
```

### Architecture

The owner can overturn any call below by its thread number.

**Capabilities and names**

- t53: Booking (the appointments, clinics and patients that exist today)
  is one capability. (domain-first-packaging#identify-domains)
- t54: Reminders is a new capability: deciding which reminder is due,
  recording what happened to it, and counting outcomes.
  (domain-first-packaging#identify-domains)
- t55: Sending an SMS through the provider for a number's region is a
  separate new capability. (domain-first-packaging#identify-domains)
- t56: The reminders capability is named `reminders`, because the prompt
  uses "reminder" for one thing throughout.
  (domain-first-packaging#name-for-domain)
- t103: The SMS capability is named `sms`. It names the channel and keeps
  the providers behind it. Other candidates were `texting`,
  `sms_routing`, `messaging` and `outbound_sms`. (session's pick, owner
  deferred (t100); domain-first-packaging#name-for-domain)
- t57: Each name `reminders` exports adds a word instead of repeating
  "reminder", as in `reminders.Outcome`.
  (domain-first-packaging#exports-extend-package-name)
- t58: Each capability is its own Django app.
  (structure-is-intent#tree-shows-boundaries)
- t59: `reminders` never imports booking or `sms`. It defines the
  appointment source and the sender it needs, and the worker's wiring
  supplies them. (domain-first-packaging#no-sibling-domain-imports)
- t60: The clinic settings page shows the failed list through a template
  fragment that `reminders` provides.
  (domain-first-packaging#no-sibling-domain-imports)
- t61: Everything in `reminders` and `sms` other than its exports stays
  private. (intentionally-public#default-unexported)

**Logic kept apart from the parts that call out**

- t62: Every decision is a pure function given its data and "now". Only
  the worker's pass fetches, records and sends.
  (compute-or-coordinate#logic-apart-from-collaborators)
- t63: The pass receives its clock, appointment source, event store and
  sender already built. (testing__unit#collaborators-received-set-up)

**Who owns which data**

- t64: Booking owns appointments, clinics and patients' mobile numbers.
  (boundary-communication#single-owner)
- t65: The pass reads those only through functions booking exposes,
  never through its tables. (boundary-communication#remove-back-doors)
- t108: When an appointment was booked or last moved comes from
  booking's public functions. Add it there if booking does not keep it.
  (from t22)
- t66: `reminders` owns each clinic's reminder settings: on/off and
  language. (boundary-communication#single-owner)
- t67: `reminders` owns reminder events and outcomes. The managers' page
  and the failed list read them only through `reminders`.
  (boundary-communication#single-owner)
- t68: `sms` owns the Europe list of calling codes and the provider for
  each region, and staff keep both in Django admin. This is because the
  countries are not decided yet. (session's pick, owner deferred (t49);
  boundary-communication#single-owner)

**Reuse**

- t70: The two provider adapters share the send interface but no base
  code. (earned-abstraction#keep-duplication-under-three)
- t71: Before building, the implementer searches the code for an
  existing outbound notification to reuse.
  (earned-abstraction#search-before-implementing)

**If the worker stops between sending and recording**

- t73: Reminder events go in one append-only Postgres table and are
  never edited. (design-for-replay#events-unedited-tombstone-removal)
- t74: The order for each send is:
  1. Store "attempted", naming the reminder, the number and the
     provider.
  2. Call the provider.
  3. Store its answer as an event.

  (design-for-replay#act-only-after-stored)
- t75: The provider's answer is stored as its own event: accepted,
  rejected, not taken or unknown.
  (design-for-replay#outside-effect-once-per-event)
- t76: An attempt with no stored answer is recorded as unknown on the
  next pass, and is not resent. Neither provider takes an idempotency
  key (t27), so our own record is the guard. (owner, t28)
- t77: A projector over the events keeps each reminder's current status,
  and that status is what pages read.
  (design-for-replay#state-only-from-projectors)
- t78: Booking's tables stay as they are, and each pass reads the
  appointments' current state. This follows moves of any size.
  (session's pick)
- t79: Recording an attempt locks the appointment's row and re-checks
  its start and status in that same transaction. A move waits
  milliseconds at most. (session's pick)
- t80: The providers only receive messages. Nothing is read back from
  them, so no input from them needs acknowledging. (owner, t18)

**Clock and zone**

- t81: The zone set on each clinic decides its local dates and its
  08:00. (from "Each clinic has one time zone, set on the clinic";
  utc-computation#utc-unless-one-zone-matters)
- t82: An appointment's start is kept as a local date and time plus the
  clinic's zone name. (utc-computation#utc-unless-one-zone-matters)
- t83: Changing from today's UTC field (t37) is a structural story of
  its own, landing before Slice 1.
  (many-more-much-smaller-steps#mixed-structural-behavioral)
- t84: Each pass reads the clock once and hands that instant to every
  decision. (time-in-tests#clock-in-coordination-only)
- t85: The clock reading is converted to UTC as it is read.
  (utc-computation#convert-to-utc-on-entry)
- No input brings a time with its source's own offset, so no offset is
  kept.

**Failures**

- t87: A send returns one of four outcomes, which the pass compares:
  accepted, rejected with the provider's reason, not taken, or unknown.
  (failure-identity#give-failure-identity)
- t88: Each provider adapter turns its own HTTP errors and timeouts into
  those outcomes. (failure-identity#translate-at-entry)
- t89: One reminder's failure never stops the pass for the others.
  (failure-identity#split-by-what-caller-acts-on)

**Rollback, flag and signals**

- t90: The worker, the storage change and each slice ship and roll back
  as separate deploys. (many-more-much-smaller-steps#shared-rollback-fate)
- t38: Reminders are turned on and off per clinic by a lasting setting
  that staff change in Django admin. It is kept after every clinic is
  on, because clinics that join later need it too. (session's pick,
  owner deferred (t35))
- t91: That setting is a targeting flag and is never removed.
  (flag-your-changes#name-and-classify-flag)
- t92: The flag is named `sends_reminders`.
  (flag-your-changes#name-and-classify-flag)
- t93: It defaults to off for every clinic.
  (flag-your-changes#wire-behind-flag-off)
- t94: It is turned on for the two Lisbon clinics first, then for more
  clinics. (owner, t36; flag-your-changes#activate-progressively)
- Lisbon is turned on only once Slices 0 to 7 have landed, because a
  duplicate reminder is worse than a missed one. (owner, t101)
- t109: Until Slice 7 lands, every number goes through the Europe
  provider. (session's pick: Lisbon starts after Slice 7)
- t105: Slice 8 lands after Lisbon is on. It is a new page and needs no
  flag. (owner, t101)
- t104: Slice 0 includes a Sentry alert when 5 minutes pass without a
  finished worker pass. (owner, t102; dont-fly-blind#no-failure-signals)
- t95: The managers' day counts compare due against sent, failed and
  unknown, not a running total. (dont-fly-blind#vanity-metrics)

**Reasoning**

- t96: The feature's reasoning is kept once, in this file.
  (say-it-once#feature-reasoning-in-design-doc)

**Slices**

- t97: There is a slice 0: a worker process that runs a pass every
  minute and only logs it. The app runs nothing in the background today.
  (thin-vertical-slice#needs-slice-zero)
- t98: The feature is cut into the parts the owner named, with the
  24-hour reminder first. (thin-vertical-slice#one-slice-not-split,
  case 1)
- t99: The 24-hour reminder is cut again by what the user does: staff
  turn a clinic on, then patients receive the reminder.
  (thin-vertical-slice#one-slice-not-split, case 2)

Size reason for t99: the 24-hour reminder uncut is about 580 changed
lines, against about 500.

| Slice | Mark |
|-------|------|
| Keep a reminder worker running every minute | slice 0 |
| Keep each appointment's start in the clinic's local time | structural |
| Turn reminders on for one clinic at a time | vertical (slice 1, the walking skeleton) |
| Remind a patient the day before their appointment | vertical |
| Remind patients of the time their appointment has now | vertical |
| Never send a reminder that may already have gone out | vertical |
| Show clinic staff which reminders did not go out | vertical |
| Remind a patient at 08:00 on the day of their appointment | vertical |
| Send each reminder through the provider set for its region | vertical |
| Show managers each day's reminder counts for their clinics | vertical |

**Shared resources for stories in flight at the same time**

- `reminders` owns the reminder events table and the status projection.
  The stories that change the send path are serial and change it in
  order: "Remind a patient the day before…", "Remind patients of the
  time…", "Never send a reminder…", "Remind a patient at 08:00…", "Send
  each reminder through…".
- Migrations are numbered in the order the stories land, within each
  app.

---

## Stories

### Keep a reminder worker running every minute

Slice 0. For the people who run the app: a worker process that the
reminder stories run in.

Acceptance:
- The PaaS runs a second process type, the reminder worker, next to the
  web process.
- Each minute the worker finishes one pass, logs its start instant in
  UTC, and does nothing else.
- Sentry gets a check-in after each pass and alerts when 5 minutes go by
  without one.

Black-box: none.

Constraints:
- The worker reads the clock once per pass, from a clock passed to it
  where it is built.

### Keep each appointment's start in the clinic's local time

Structural. This changes how an appointment's start is stored: from a
UTC instant to a local date and time plus the clinic's zone name. "Remind
a patient the day before their appointment" and "Remind a patient at
08:00 on the day of their appointment" need it.

Acceptance:
- For every existing appointment, the local start read in its clinic's
  zone equals what it showed before the migration.
- Every existing test passes unchanged.

Constraints:
- The migration converts each stored instant using the clinic's zone
  rules at that instant, and it can be reversed.

### Turn reminders on for one clinic at a time

Slice 1, the walking skeleton.

As a member of our staff, I need to turn reminders on per clinic, so that
each clinic starts only when we choose.

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" with reminders off

Scenario: a clinic with a language is turned on
  Given C's language is set to L
  When a staff member turns reminders on for C in Django admin
  Then C's reminders are on

Scenario: a clinic without a language is refused
  Given C has no language set
  When a staff member turns reminders on for C in Django admin
  Then admin shows "Set the clinic's language before turning reminders on" against the reminders setting
  And C's reminders are off
```

- A clinic created after this lands has reminders off and no language.
- The language is chosen from the languages the reminder texts are
  written in.

Black-box: both scenarios.

Constraints:
- The setting is kept in `reminders`, keyed by clinic, never on
  booking's clinic table.

### Remind a patient the day before their appointment

As a clinic owner, I need each patient texted at the same clock time the
day before their appointment, so that fewer booked slots go unused.

Out of scope: the same-day reminder; choosing a provider by region.

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"

Scenario: a booked patient is reminded the day before
  Given a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received one SMS to "+351910000001" holding "Clinic One", "10:00" and "+351210000000"

Scenario: the reminder is not sent again on the next pass
  Given a receptionist booked P at C for 2031-03-12 10:00
  And P's reminder was sent at 2031-03-11 10:00
  When the time at C reaches 2031-03-11 10:01
  Then E has received 1 SMS to "+351910000001" in all

Scenario: a clinic turned off sends nothing
  Given a receptionist booked P at C for 2031-03-12 10:00
  And staff turned reminders off for C
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"

Scenario: appointments booked before the clinic was turned on are reminded
  Given staff turned reminders off for C
  And a receptionist booked P at C for 2031-03-12 10:00
  And staff turned reminders on for C
  When the time at C reaches 2031-03-11 10:00
  Then E has received one SMS to "+351910000001"

Scenario Outline: the reminder goes at the same clock time the day before
  Given a receptionist booked P at C for <appointment>
  When the time at C reaches <time>
  Then E has received <count> SMS to "+351910000001"

  Examples:
    | appointment      | time             | count |
    | 2031-03-12 10:00 | 2031-03-11 09:59 | 0     |
    | 2031-03-12 10:00 | 2031-03-11 10:00 | 1     |
    | 2031-03-30 10:00 | 2031-03-29 10:00 | 1     |
    | 2031-10-26 10:00 | 2031-10-25 10:00 | 1     |

Scenario Outline: a booking less than 24 hours ahead gets no day-before reminder
  Given it is <booked at> at C
  And a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:30
  Then E has received <count> SMS to "+351910000001"

  Examples:
    | booked at        | count |
    | 2031-03-11 09:59 | 1     |
    | 2031-03-11 10:00 | 1     |
    | 2031-03-11 10:01 | 0     |
```

Black-box: the booked patient reminded the day before.

Constraints:
- Each send stores "attempted" before E is called, and stores E's answer
  after the call.

Depends on: Keep a reminder worker running every minute; Keep each
appointment's start in the clinic's local time; Turn reminders on for one
clinic at a time.

Notes: In Lisbon, clocks go forward overnight before 2031-03-30 and back
overnight before 2031-10-26.

### Remind patients of the time their appointment has now

As a clinic owner, I need reminders to name the appointment's current
time, so that a moved patient comes when the doctor is there.

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"
  And a receptionist booked P at C for 2031-03-12 10:00

Scenario: a moved appointment is not reminded at its old time
  Given a receptionist moved P's appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"

Scenario: a moved appointment is reminded at its new time
  Given a receptionist moved P's appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-12 15:00
  Then E has received one SMS to "+351910000001" holding "15:00"

Scenario: a cancelled appointment is not reminded
  Given a receptionist cancelled P's appointment
  When the time at C reaches 2031-03-11 10:00
  Then E has received no SMS to "+351910000001"

Scenario: appointments moved together are each reminded at their new time
  Given patient Q with mobile number "+351910000002"
  And a receptionist booked Q at C for 2031-03-12 11:00
  And a receptionist moved P's and Q's appointments in one bulk move to 2031-03-14 10:00 and 2031-03-14 11:00
  When the time at C reaches 2031-03-13 11:00
  Then E has received one SMS to "+351910000001" holding "10:00"
  And E has received one SMS to "+351910000002" holding "11:00"

Scenario: a move after the reminder went out gets only the new reminder
  Given P's reminder was sent at 2031-03-11 10:00
  And a receptionist moved P's appointment to 2031-03-13 15:00
  When the time at C reaches 2031-03-12 15:00
  Then E has received 2 SMS to "+351910000001" in all
  And the last holds "15:00"

Scenario: an appointment moved back to a time already reminded is not reminded again
  Given P's reminder was sent at 2031-03-11 10:00
  And a receptionist moved P's appointment to 2031-03-13 10:00
  And a receptionist moved P's appointment back to 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:05
  Then E has received 1 SMS to "+351910000001" in all
```

Black-box: the moved appointment not reminded at its old time.

Constraints:
- Recording an attempt locks the appointment's row and re-checks its
  start and status in the same transaction.

Depends on: Remind a patient the day before their appointment.

### Never send a reminder that may already have gone out

As a clinic owner, I need a reminder tried again only when the provider
surely did not take it, so that patients can trust what they were sent.

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"
  And a receptionist booked P at C for 2031-03-12 10:00

Scenario Outline: E's answer decides whether the reminder is tried again
  Given E <answers> on P's first try at 2031-03-11 10:00
  When the time at C reaches 2031-03-11 10:01
  Then P's reminder has been tried <tries> times
  And P's reminder is <status>

  Examples:
    | answers                   | tries | status   |
    | accepts                   | 1     | sent     |
    | rejects the number        | 1     | rejected |
    | times out                 | 1     | unknown  |
    | fails with a server error | 1     | unknown  |
    | refuses the connection    | 2     | sent     |
    | says to try later         | 2     | sent     |

Scenario Outline: tries stop 60 minutes after the due time
  Given E says to try later on every send
  When the time at C reaches <time>
  Then P's reminder's last try was at <last>
  And P's reminder is <status>

  Examples:
    | time             | last             | status |
    | 2031-03-11 11:00 | 2031-03-11 11:00 | due    |
    | 2031-03-11 11:01 | 2031-03-11 11:00 | missed |

Scenario Outline: a late pass sends only within 60 minutes of the due time
  Given the worker made no pass after 2031-03-11 09:58
  When the worker's next pass runs at <time> at C
  Then P's reminder is <status>

  Examples:
    | time             | status |
    | 2031-03-11 11:00 | sent   |
    | 2031-03-11 11:01 | missed |

Scenario: a send cut off before E's answer was stored is not repeated
  Given the worker stopped after asking E to send P's reminder and before storing E's answer
  When the worker's next pass runs at 2031-03-11 10:01 at C
  Then E has been asked to send to "+351910000001" once
  And P's reminder is unknown

Scenario: a patient with no mobile number is not texted
  Given patient R with no mobile number
  And a receptionist booked R at C for 2031-03-12 11:00
  When the time at C reaches 2031-03-11 11:00
  Then R's reminder is no number
```

Black-box: none.

Constraints:
- Each provider adapter turns its own HTTP errors and timeouts into the
  four send outcomes, and no provider error type reaches `reminders`.

Depends on: Remind patients of the time their appointment has now.

### Show clinic staff which reminders did not go out

As a receptionist, I need the clinic's failed reminders listed with their
reason, so that I can phone the patient and fix the number.

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with reminders on
  And receptionist S of C
  And patient P "Patient One" with mobile number "+351910000001"

Scenario Outline: a reminder that did not go out is listed with its reason
  Given P's reminder due at C on 2031-03-11 10:00 is <status>
  When S opens C's settings page for 2031-03-11
  Then the failed list shows "Patient One", "+351910000001" and "<reason>"

  Examples:
    | status    | reason                                 |
    | rejected  | Number rejected by the provider        |
    | unknown   | May not have been sent                 |
    | missed    | Not sent within 60 minutes of its time |
    | no number | No mobile number                       |

Scenario: a sent reminder is not listed
  Given P's reminder due at C on 2031-03-11 10:00 is sent
  When S opens C's settings page for 2031-03-11
  Then the failed list for 2031-03-11 is empty

Scenario: a receptionist of another clinic cannot see C's list
  Given receptionist T of clinic D
  When T opens C's settings page for 2031-03-11
  Then T is answered 403
```

- For a rejected reminder, the provider's own reason is shown under the
  row.

Black-box: the rejected row listed; the other clinic's receptionist
answered 403.

Depends on: Never send a reminder that may already have gone out.

### Remind a patient at 08:00 on the day of their appointment

As a clinic owner, I need each patient texted at 08:00 clinic time on the
day, so that fewer booked slots go unused.

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with phone number "+351210000000", language L and reminders on
  And the Europe region is sent through provider E
  And patient P with mobile number "+351910000001"

Scenario: the same-day reminder names the clinic, time and phone
  Given a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-12 08:00
  Then E has received an SMS to "+351910000001" at 2031-03-12 08:00 holding "Clinic One", "10:00" and "+351210000000"

Scenario Outline: the same-day reminder goes at 08:00 unless the appointment starts earlier
  Given a receptionist booked P at C for <appointment>
  When the time at C reaches <time>
  Then P's same-day reminder is <status>

  Examples:
    | appointment      | time             | status  |
    | 2031-03-12 10:00 | 2031-03-12 07:59 | due     |
    | 2031-03-12 10:00 | 2031-03-12 08:00 | sent    |
    | 2031-03-12 08:00 | 2031-03-12 08:00 | sent    |
    | 2031-03-12 07:59 | 2031-03-12 08:00 | skipped |

Scenario: a booking made less than 24 hours ahead gets only the same-day reminder
  Given it is 2031-03-11 12:00 at C
  And a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-12 08:00
  Then E has received 1 SMS to "+351910000001" in all

Scenario: a booking made on the day after 08:00 gets no reminder
  Given it is 2031-03-12 08:30 at C
  And a receptionist booked P at C for 2031-03-12 15:00
  When the time at C reaches 2031-03-12 08:31
  Then P's same-day reminder is skipped

Scenario: a number fixed after a rejection is used for the same-day reminder
  Given a receptionist booked P at C for 2031-03-12 10:00
  And E rejected "+351910000001" for P's day-before reminder
  And a receptionist changed P's mobile number to "+351910000003"
  When the time at C reaches 2031-03-12 08:00
  Then E has received one SMS to "+351910000003"
```

- The language list offers only languages that have both reminder texts.

Black-box: none.

Depends on: Never send a reminder that may already have gone out.

### Send each reminder through the provider set for its region

As a member of our staff, I need to set which provider serves each
region, so that we can switch providers without a deploy.

Acceptance:

```gherkin
Background:
  Given clinic C "Clinic One" in zone "Europe/Lisbon" with language L and reminders on
  And the Europe list holds "+351"
  And the Europe region is sent through provider E
  And the rest-of-world region is sent through provider W

Scenario Outline: a number goes to its region's provider
  Given patient P with mobile number <number>
  And a receptionist booked P at C for 2031-03-12 10:00
  When the time at C reaches 2031-03-11 10:00
  Then <provider> has received one SMS to <number>

  Examples:
    | number          | provider |
    | "+351910000001" | E        |
    | N2              | W        |

Scenario: a provider switch applies from the next send
  Given patient P with mobile number "+351910000001"
  And a receptionist booked P at C for 2031-03-12 10:00
  And staff set the Europe region to be sent through W
  When the time at C reaches 2031-03-11 10:00
  Then W has received one SMS to "+351910000001"
  And E has received no SMS to "+351910000001"
```

- Only users with the Django admin permission for region settings can
  change the Europe list or a region's provider.

Black-box: none.

Depends on: Remind a patient at 08:00 on the day of their appointment.

Notes:
- N2 is any number whose calling code is not on the Europe list; the
  implementer picks it.
- W's adapter joins the shared compliance suite and gets its own
  contract tests.

### Show managers each day's reminder counts for their clinics

As a clinic manager, I need each clinic's due, sent, failed and unknown
counts per day, so that I can tell whether reminders are working.

Acceptance:

```gherkin
Background:
  Given clinic C in zone "Europe/Lisbon" with reminders on
  And manager M of C

Scenario: a manager sees a day's reminder counts for their clinic
  Given a reminder due at C on 2031-03-11 that E accepted
  And a reminder due at C on 2031-03-11 whose number E rejected
  When M opens C's reminder counts for 2031-03-11
  Then the page shows due 2, sent 1, failed 1, unknown 0

Scenario: a manager cannot see another clinic's counts
  Given clinic B
  When M opens B's reminder counts for 2031-03-11
  Then M is answered 403

Scenario Outline: each status counts in one column
  Given one reminder due at C on 2031-03-11 that is <status>
  When M opens C's reminder counts for 2031-03-11
  Then the page shows due <due>, sent <sent>, failed <failed>, unknown <unknown>

  Examples:
    | status    | due | sent | failed | unknown |
    | sent      | 1   | 1    | 0      | 0       |
    | rejected  | 1   | 0    | 1      | 0       |
    | missed    | 1   | 0    | 1      | 0       |
    | no number | 1   | 0    | 1      | 0       |
    | unknown   | 1   | 0    | 0      | 1       |
    | due       | 1   | 0    | 0      | 0       |

Scenario: a reminder counts on the clinic's local date
  Given one reminder due at C at 2031-06-11 00:30 local time that is sent
  When M opens C's reminder counts for 2031-06-11
  Then the page shows due 1, sent 1, failed 0, unknown 0

Scenario: an owner sees any clinic's counts
  Given owner O
  When O opens C's reminder counts for 2031-03-11
  Then O is shown C's counts
```

- Each day's failed count links to that day's failed list for the
  clinic.

Black-box: the manager sees the counts; the other clinic's counts answer
403.

Depends on: Show clinic staff which reminders did not go out.

---

## Dependencies

Landing order:

1. These three can run in parallel:
   - Keep a reminder worker running every minute
   - Keep each appointment's start in the clinic's local time
   - Turn reminders on for one clinic at a time
2. Remind a patient the day before their appointment (needs all three).
3. Remind patients of the time their appointment has now.
4. Never send a reminder that may already have gone out.
5. These two can run in parallel:
   - Show clinic staff which reminders did not go out
   - Remind a patient at 08:00 on the day of their appointment
6. Send each reminder through the provider set for its region (after the
   08:00 story).
7. Show managers each day's reminder counts for their clinics (after the
   failed-list story).

Steps 2 to 4, the 08:00 story and step 6 all change the send path, so
they land one at a time in that order.

Rollout:

1. All stories except the managers' counts have landed.
2. The open decisions above are filled in for Lisbon: the language, the
   Europe list and the texts.
3. Staff turn on the two Lisbon clinics. (owner, t36, t101)
4. The managers' counts story lands.
5. Staff turn on more clinics.
