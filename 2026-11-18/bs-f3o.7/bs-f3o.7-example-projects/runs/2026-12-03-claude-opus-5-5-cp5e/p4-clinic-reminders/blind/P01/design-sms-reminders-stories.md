# SMS appointment reminders

Every design choice below says who made it: the owner (with the thread
number of their answer), the first prompt, a strategy step cited as
`<strategy>#<id>`, or "the session's pick" (a builder's choice, or one
the owner handed back: "owner deferred").

## Epic

As a clinic owner, I need each patient reminded of their appointment by
SMS, so that fewer appointments go missed.

**Done when (t7, owner):** Patients at the two Lisbon clinics get their
24-hour and 08:00 SMS reminders exactly once, matching their current
appointment, without staff doing anything.

**Out of scope (t6, owner; t71, owner):**
- Patients replying to the SMS to confirm or cancel.
- Reminders by email, push or any channel other than SMS.
- Owners or clinics editing the reminder wording themselves.
- Stopping two receptionists from booking the same slot.
- Patients opting out of reminders.

### Open decisions for the user

- **Which countries start on the European list (t95).** Support staff
  keep the list in Django admin (owner, t95), but its starting content
  is undecided. Portugal must be on it before the Lisbon clinics are
  switched on. Affects S1, S4 and the Lisbon go-live.

## Verification

Owner-approved happy path (t23); unhappy pick (t18, owner).

- **Entry points:**
  - Receptionists booking, moving, bulk-moving and cancelling, over HTTP
    through the Django test client.
  - The sending pass, built as the management command builds it, with a
    clock the test controls (t14), run pass by pass.
  - The failure list and the Reminders section on the clinic's admin
    page, over HTTP.
- **Observed:** the requests each provider stub received; the clinic's
  failure list; the managers' counts.
- **Real and stubbed:** Django and Postgres run for real; both SMS
  providers are stubbed at their HTTP APIs with `responses`
  (testing__black-box-integration#real-inside-stub-outside, t8; t101).
- **Clock:** booking reads the same controlled clock, so "on 2027-03-01
  a receptionist booked" is a time the test sets
  (time-in-tests#controlled-clock-as-collaborator, t14).
- **Test data:** each test scopes its data to its own clinic
  (testing__black-box-integration#scope-data-per-test).
- **Languages and harness:** black-box tests are in Python, because the
  app is "written in Python with Django and Postgres" (t9); unit tests
  run under pytest with pytest-django (the session's pick, t10).
- **Proven in unit tests, not through the entry point**
  (testing#push-tests-down, testing#layer-by-what-you-verify):
  - due times and reminder windows, with "now" passed in
    (time-in-tests#how-tests-get-times, t13);
  - a number's region;
  - message text;
  - translating provider replies into outcomes;
  - grouping the daily counts.
- **Zones in tests:** zone tests use one zone east and one west of UTC,
  and clock-reading tests run under machine zones on both sides
  (utc-computation#test-east-and-west,
  utc-computation#run-tests-in-other-zones).
- **Contract tests:** each provider gets consumer contract tests for the
  send call and the replies our code acts on
  (testing__contract#identify-what-you-use, t11).
- **Compliance suite:** both adapters, and any stateful fake provider,
  pass one shared suite
  (compliance-test-suites#two-implementations-one-contract, t12).
- **Black-box budget:** one happy and one unhappy scenario for the
  reminder boundary (testing#budget-each-layer,
  testing__black-box-integration#one-happy-one-unhappy, t15).
- **What the actors do next:**
  - Patients read the SMS and come, or phone the clinic; nothing comes
    back into the system (owner, t20).
  - Receptionists correct a rejected number, and the system sends that
    reminder again while it is still before the appointment; for a
    timeout they only see it and phone the patient if they want
    (owner, t21).
  - Managers read per-clinic, per-day due, sent and failed counts and
    tell support when failures rise (owner, t22).

```gherkin
Scenario: a booked patient gets both reminders, each once
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with reminders switched on
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  When time runs from the booking until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly two messages for "+351912345678"
  And the first is the 24-hour reminder, sent on the first pass at or after 2027-03-09 15:00 Lisbon time
  And the second is the day-of reminder, sent on the first pass at or after 2027-03-10 08:00 Lisbon time

Scenario: a European number never goes to the rest-of-world provider
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with reminders switched on
  And Portugal on the European list
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  And the European provider refuses every connection
  When time runs from the booking until 2027-03-10 15:00 Lisbon time
  Then the rest-of-world provider received no message for "+351912345678"
```

S1 is the first step toward the happy path, and S3 makes it pass. S4
makes the unhappy path pass.

## Architecture

### Capabilities and ownership

| Decision | Decided by |
|---|---|
| `reminders` is a capability of its own (t26) | domain-first-packaging#identify-domains |
| It is named `reminders` (t27) | the prompt's one noun for it, "reminder" |
| `sms` is a separate capability that sends a text through a provider (t28) | domain-first-packaging#identify-domains |
| It is named `sms`; it names its one channel exactly (t72) | the session's pick, owner deferred (t56), argued from domain-first-packaging#name-for-domain |
| `sms` exports `sms.Sender`, the send interface each adapter implements (t73) | domain-first-packaging#exports-extend-package-name |
| `reminders`, `sms` and booking never import each other; the sending pass coordinates them (t29) | domain-first-packaging#no-sibling-domain-imports |
| Booking owns appointments; `reminders` reads them only through booking's public functions (t30) | boundary-communication#single-owner |
| `reminders` owns each reminder's record and outcome; the failure list and the managers' counts read them through `reminders` (t31) | boundary-communication#remove-back-doors |
| `sms` owns the European country list, beside the region routing it decides (t102) | boundary-communication#single-owner |
| The switch, wording and language code live in a per-clinic reminder settings record owned by `reminders` (t100) | the session's pick: the clinic model stays untouched |
| `reminders` exports only the sending pass, the failure list and the daily counts (t52) | intentionally-public#default-unexported |

### Computing and coordinating

| Decision | Decided by |
|---|---|
| Due times, windows, region and message text are pure functions that take "now" as input (t32) | compute-or-coordinate#logic-apart-from-collaborators |
| The pass receives its clock, its appointment reader and its per-region senders already set up (t33) | testing__unit#collaborators-received-set-up |
| Each provider is its own adapter behind one send interface; the two share no code (t34) | earned-abstraction#keep-duplication-under-three |
| No code calls either provider today; accounts only (t57) | owner |
| Provider calls use `requests`, stubbed in tests with `responses` (t101) | the session's pick: plain HTTP stubbing |
| Numbers are parsed with `phonenumbers` (t80) | the session's pick: standard, maintained number parsing |

### Storing before acting, once per reminder

| Decision | Decided by |
|---|---|
| Before calling a provider, the pass stores a "sending" record under a unique key of appointment, kind and start, so a second pass cannot claim it (t35) | design-for-replay#act-only-after-stored |
| Each outcome is stored as its own record after the call; the pass skips any reminder that has a record (t36) | design-for-replay#outside-effect-once-per-event |
| A crash between the provider call and storing the outcome leaves "outcome unknown", never a resend (t37) | owner, t21: "a duplicate is worse than a missed reminder" |
| The feature changes nothing at the providers beyond sending messages (t38) | prompt: "Owners want SMS reminders for patients" |
| Neither provider accepts an idempotency key; both reject a bad number in the send reply (t60) | owner |
| The pass locks the appointment's row from re-reading its start until the outcome is stored, so a move waits for one send and never crosses it (t87) | owner, t64 |

The sending pass runs in one program on a schedule, so the store is a
Postgres table of reminder records in `reminders`, appended to and never
edited (design-for-replay, "Small systems too"; this section has no id).

### Time

Zone: each clinic's own zone, already set on the clinic (owner, t58).
The owner reads "08:00" on the clinic's clock, so that zone is an input
of the day-of computation (utc-computation#utc-unless-one-zone-matters).

| Decision | Decided by |
|---|---|
| 08:00 is computed in the clinic's zone, passed in as an input (t39) | utc-computation#utc-unless-one-zone-matters |
| Appointment starts are kept as local date and time plus the clinic's zone name, converted to UTC only when a reminder time is computed (t40, t74) | utc-computation#utc-unless-one-zone-matters |
| Existing starts, stored as UTC instants by Django's default, are converted in a structural story before slice 1 (t75) | the session's pick, owner deferred (t58) |
| The 24-hour reminder falls at the start instant minus 24 hours; not the same clock time the day before (t41) | prompt: "a reminder 24 hours before their appointment" |
| Every other instant (now, sent-at, record times) is UTC from entry (t42) | utc-computation#convert-to-utc-on-entry |
| The managers' daily counts group reminders by the clinic-local date of their due time (t98) | utc-computation#utc-unless-one-zone-matters |

No input brings a time with its source's own offset, so no offset is
kept (utc-computation#keep-offset-people-read does not apply).

### Reminder rules

| Decision | Decided by |
|---|---|
| A reminder whose time had already passed when the appointment's start was set is skipped; a booking under 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead (t83) | owner, t62 |
| Booking stores when each appointment's start was last set; `reminders` reads it through booking (t84) | owner, t62 |
| A reminder is identified by appointment, kind and start, so a moved appointment gets reminders for its new start (t85) | owner, t64 |
| A cancelled appointment gets no further reminders and no cancellation SMS (t86) | owner, t64 |
| A reminder due while no pass ran goes out on the first pass after, if its window is open (t63) | owner |
| A reminder's window closes when the next kind falls due or the appointment starts (t82) | owner, t61, t63 |
| After staff correct a rejected number, the next pass sends that reminder again if its window is open (t88) | owner, t21 |
| Each clinic's wording is one template set by our support staff in Django admin, naming the clinic, the date and the local time (t76) | owner, t66 |
| Both reminder kinds use the clinic's one wording (t103) | owner, t66 |
| The date and time are formatted for a language code set on the clinic beside its wording (t77) | the session's pick, owner deferred (t66): no fixed locale list needed |
| A clinic's switch can't be turned on while its wording is empty (t78) | the session's pick, owner deferred (t66): prevents blank SMS |

### Failures

| Decision | Decided by |
|---|---|
| Each adapter translates its provider's replies into our outcomes: "number rejected", "outcome unknown", "not sent" (t43) | failure-identity#translate-at-entry |
| "Not sent" only when certainly not sent: the connection failed before the request went out, or a reply refused without sending (rate limited, credentials refused); every other failure is "outcome unknown" and never resent (t81) | owner, t61 |
| A "not sent" reminder is tried again on each pass until its window closes (t82) | owner, t61 |
| Each reminder's failure is recorded on its own, so one failure never stops the others (t44) | failure-identity#split-by-what-caller-acts-on |
| A number that can't be parsed, or placed in a region, is recorded as failed with reason "no usable number" and shown on the failure list (t89) | owner, t65 |
| "Failed" in the managers' counts means every reminder on the clinic's failure list (t99) | owner, t65 |

### Regions and providers

| Decision | Decided by |
|---|---|
| Providers are split by region for data protection: European numbers stay with the European provider (t17) | owner |
| A number's region comes from its country code, or from the clinic's country when it has none (t79) | owner, t19, t59 |
| Which countries count as Europe is a list support staff keep in Django admin (t95) | owner; starting content open, see Open decisions for the user |
| Each region's provider is a Django admin setting, changed without a deploy (t67) | owner |
| Which regions a provider may serve is declared beside its adapter in code: the European provider may serve both regions, the rest-of-world provider only the rest of the world (t97) | owner, t17, which restricts only European numbers |
| Django admin refuses to set a region's provider to one not approved for that region (t94) | owner, t67 |
| A European number is never sent through the other provider, even when the European one is down (t93) | owner, t17 |

### Rollout

| Decision | Decided by |
|---|---|
| Rollout is a per-clinic switch (t45) | prompt: "We roll this out clinic by clinic" |
| It is named `sms_reminders`; true means reminders go out for that clinic (t46) | flag-your-changes#name-and-classify-flag |
| It is a rollout flag, turned on by support in Django admin, and removed once every clinic is on (t68) | owner (flag-your-changes#remove-rollout-flags) |
| It goes on first for the two Lisbon clinics, then one clinic at a time (t47) | flag-your-changes#activate-progressively; owner, t68 |
| Each slice ships and rolls back on its own; turning a clinic's switch off is the fast rollback (t48) | many-more-much-smaller-steps#shared-rollback-fate |
| No story mixes reorganising code with new behaviour (t49) | many-more-much-smaller-steps#mixed-structural-behavioral |

### Signals

| Decision | Decided by |
|---|---|
| Each pass and each send outcome emits a structured log event (t50) | dont-fly-blind#no-failure-signals |
| The health signal is reminders past due and still unsent, not the count sent (t51) | dont-fly-blind#vanity-metrics |
| Each scheduled pass checks in with a Sentry cron monitor (t90) | owner, t70 |
| A reminder still unsent past its due time is reported to Sentry (t91) | owner, t70 |
| The report fires at five minutes past due; this allows one slow pass (t96) | the session's pick |
| A provider refusing our credentials is reported to Sentry (t92) | owner, t70 |
| Receptionists see only their own clinic's failure list; managers see per-clinic, per-day due, sent and failed counts for the clinics they manage (t69) | owner |
| The managers' counts are a "Reminders" section on the clinic's admin page, beside the failure list (t104) | the session's pick: one place per clinic |

### Delivery

| Decision | Decided by |
|---|---|
| The sending pass is a PaaS scheduled job calling a Django management command every minute; not a worker process, which is one more process to keep alive (t24) | the session's pick, owner deferred (t16) |
| There is a slice 0, because this is the codebase's first scheduled job (t25) | thin-vertical-slice#needs-slice-zero |
| The feature is cut into one vertical slice per part the prompt names (t54) | thin-vertical-slice#one-slice-not-split |
| Slice 1 is the 24-hour reminder (t55) | prompt, which lists it first |
| The feature's reasoning is kept once, in this file (t53) | say-it-once#feature-reasoning-in-design-doc |
| This file is `sms-reminders-stories.md` in the working directory (t107) | the session's pick, owner deferred (t106): named for the feature, beside the work |

Slice marks: S0 is slice 0; S-struct is structural; S1 through S7 are
vertical. No cut was made for size: each slice is estimated under its
limit, about 250 changed lines for S1 and S2, which handle concurrency,
and about 500 for the rest.

### Shared resources for parallel work

- Each story adds its own migrations, in its own app, numbered at merge.
- The only parallel pair, S5 and S6, touches different apps: S5 changes
  `sms`, S6 changes `reminders`.

---

## Stories

### S0. Run the reminder pass every minute on the PaaS

Slice 0. A technical outcome for the people who run the system: the
first scheduled job runs on the PaaS. It does no reminder work.

Acceptance:
- The PaaS schedule runs `python manage.py send_due_reminders` every
  minute.
- Each run writes one structured log event, "reminder pass finished",
  with its start and end in UTC.
- Each run checks in with a Sentry cron monitor, and Sentry alerts when
  a check-in is missed.
- The pass reads no appointments and sends nothing.

Black-box: none.

### S-struct. Keep each appointment's start as the time the clinic booked it

Structural: booking stores each appointment's start as local date and
time plus the clinic's zone name, instead of a UTC instant. S1 and S3
need it.

Acceptance:
- Every existing test passes unchanged.
- Every appointment shows the same start on the booking pages before
  and after the migration.

Constraints:
- The migration converts each stored UTC start into its clinic's zone,
  and it can be reversed.
- Booking's public function for reading an appointment returns its
  start as local date and time with the clinic's zone name.

Notes: t75 assumed UTC storage because it is Django's default; if
booking already stores local time plus zone, this story reduces to that
public function.

### S1. Remind a European patient by SMS 24 hours before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need each patient with a European number reminded
by SMS 24 hours before their appointment, so that fewer appointments go
missed.

Out of scope: the day-of reminder (S3); moves and cancellations (S2);
non-European numbers (S4); telling staff about failures (S6).

Acceptance:

```gherkin
Background:
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with wording "{clinic}: consulta a {date} às {time}." and language pt-PT
  And support switched reminders on for "Lisboa Centro"
  And Portugal on the European list
  And patient P with mobile "+351912345678"

Scenario: a booked patient gets the 24-hour reminder once
  Given on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly one message for "+351912345678"
  And its text is "Lisboa Centro: consulta a 10/03/2027 às 15:00."
  And it was sent on the first pass at or after 2027-03-09 15:00 Lisbon time

Scenario Outline: a booking less than 24 hours ahead gets no 24-hour reminder
  Given at <booked> Lisbon time a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received <count> messages for "+351912345678"

  Examples:
    | booked           | count |
    | 2027-03-09 15:00 | 1     |
    | 2027-03-09 15:01 | 0     |

Scenario: across the clock change the reminder keeps to 24 hours
  Given on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-28 15:00
  When time runs until 2027-03-28 15:00 Lisbon time
  Then the European provider received exactly one message for "+351912345678"
  And it was sent on the first pass at or after 2027-03-27 14:00 Lisbon time

Scenario: a clinic with reminders switched off sends nothing
  Given on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  And on 2027-03-02 support switched reminders off for "Lisboa Centro"
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received no message for "+351912345678"

Scenario: a reminder whose send timed out is never sent again
  Given on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  And the European provider times out on every request
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly one request for "+351912345678"

Scenario: a reminder that fell due while no pass ran goes out on the next pass
  Given on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  And no pass runs from 2027-03-09 14:50 to 2027-03-09 16:10 Lisbon time
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly one message for "+351912345678"
  And it was sent on the first pass at or after 2027-03-09 16:10 Lisbon time
```

- Django admin refuses to switch reminders on for a clinic whose wording
  is empty, and says the wording is missing.
- A reminder still unsent five minutes after its due time is reported to
  Sentry, with the clinic, the appointment and the reminder kind.

Black-box: a booked patient gets the 24-hour reminder once.

Constraints:
- The pass stores a "sending" record, under a unique key of appointment,
  kind and start, before calling the provider, and the outcome after,
  so two overlapping passes cannot both send.
- Until S6, every provider failure is stored as "outcome unknown".
- The pass reads each appointment's start, zone and when the start was
  last set only through booking's public functions, and booking stores
  when the start was set.
- Only the European adapter exists in this story, and it passes its
  contract tests and the shared compliance suite.

Depends on: S0. Run the reminder pass every minute on the PaaS; S-struct.
Keep each appointment's start as the time the clinic booked it.

### S3. Remind a patient at 08:00 on the day of the appointment, in the clinic's time

Vertical.

As a clinic owner, I need each patient reminded by SMS at 08:00 clinic
time on the day of their appointment, so that fewer appointments go
missed.

Out of scope: moves and cancellations (S2).

Acceptance:

```gherkin
Background:
  Given patient P with mobile "+351912345678"
  And Portugal on the European list

Scenario Outline: the day-of reminder goes at 08:00 on the clinic's clock
  Given clinic C in zone <zone> with reminders switched on
  And on 2027-03-01 a receptionist booked P at C for <start> in <zone>
  When time runs until <start> in <zone>
  Then the European provider sent P a message on the first pass at or after <due>

  Examples:
    | zone          | start            | due               |
    | Europe/Lisbon | 2027-03-10 15:00 | 2027-03-10T08:00Z |
    | Europe/Lisbon | 2027-03-28 15:00 | 2027-03-28T07:00Z |
    | Etc/GMT-10    | 2027-03-10 15:00 | 2027-03-09T22:00Z |
    | Etc/GMT+5     | 2027-03-10 15:00 | 2027-03-10T13:00Z |

Scenario: an appointment before 08:00 gets no day-of reminder
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with reminders switched on
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 07:30
  When time runs until 2027-03-10 07:30 Lisbon time
  Then the European provider received exactly one message for "+351912345678"
  And it was sent on the first pass at or after 2027-03-09 07:30 Lisbon time

Scenario Outline: a late booking gets only the reminders still ahead of it
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with reminders switched on
  And at <booked> Lisbon time a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received <count> messages for "+351912345678"

  Examples:
    | booked           | count |
    | 2027-03-09 16:00 | 1     |
    | 2027-03-10 08:00 | 1     |
    | 2027-03-10 08:01 | 0     |

Scenario: a 24-hour reminder still unsent at 08:00 is dropped
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with reminders switched on
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  And no pass runs from 2027-03-09 14:00 to 2027-03-10 08:30 Lisbon time
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly one message for "+351912345678"
  And it was sent on the first pass at or after 2027-03-10 08:30 Lisbon time
```

Black-box: none.

Notes: the epic's happy path passes once this story lands.

Depends on: S1. Remind a European patient by SMS 24 hours before their
appointment.

### S2. Keep a patient's reminders on their appointment's current time

Vertical.

As a clinic owner, I need reminders to follow an appointment when staff
move or cancel it, so that patients come at the right time.

Out of scope: an SMS announcing a move or a cancellation (t64).

Acceptance:

```gherkin
Background:
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with wording "{clinic}: consulta a {date} às {time}." and language pt-PT
  And support switched reminders on for "Lisboa Centro"
  And Portugal on the European list
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00

Scenario: a move before any reminder leaves only the new time's reminders
  Given on 2027-03-05 a receptionist moved P's appointment to 2027-03-12 10:00
  When time runs until 2027-03-12 10:00 Lisbon time
  Then the European provider received exactly two messages for "+351912345678"
  And both texts are "Lisboa Centro: consulta a 12/03/2027 às 10:00."

Scenario: a move after the 24-hour reminder brings reminders for the new time
  Given on 2027-03-09 16:00 a receptionist moved P's appointment to 2027-03-12 10:00
  When time runs until 2027-03-12 10:00 Lisbon time
  Then the European provider received exactly two messages with text "Lisboa Centro: consulta a 12/03/2027 às 10:00."

Scenario: a move past the new time's 24-hour point brings only the day-of reminder
  Given on 2027-03-09 16:00 a receptionist moved P's appointment to 2027-03-10 11:00
  When time runs until 2027-03-10 11:00 Lisbon time
  Then the European provider received exactly one message with text "Lisboa Centro: consulta a 10/03/2027 às 11:00."

Scenario: a cancelled appointment gets no further reminders
  Given on 2027-03-09 16:00 a receptionist cancelled P's appointment
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly one message for "+351912345678"

Scenario: a bulk move when a doctor is ill moves every patient's reminders
  Given doctor D at "Lisboa Centro" with 40 patients booked on 2027-03-10, each with a Portuguese mobile
  And on 2027-03-05 a receptionist bulk-moved D's 2027-03-10 appointments to 2027-03-17 at the same times
  When time runs until 2027-03-17 18:00 Lisbon time
  Then each of the 40 patients received exactly two messages naming "17/03/2027"
  And no message names "10/03/2027"
```

Black-box: none.

Constraints:
- The pass locks the appointment's row from re-reading its start until
  the outcome is stored, so a move or bulk move waits for that one send
  and never crosses it.

Depends on: S3. Remind a patient at 08:00 on the day of the appointment,
in the clinic's time (both change the due-time computation and the pass).

### S4. Send reminders for non-European numbers through the rest-of-world provider

Vertical.

As a clinic owner, I need reminders for numbers outside Europe sent
through the rest-of-world provider, so that every patient is reminded,
not only European ones.

Acceptance:

```gherkin
Background:
  Given clinic "Lisboa Centro" in Portugal, zone Europe/Lisbon, with reminders switched on

Scenario: a number from a country not on the European list
  Given the European list without Portugal
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the rest-of-world provider received exactly two messages for "+351912345678"
  And the European provider received no message for "+351912345678"

Scenario: a number with no country code takes the clinic's country
  Given Portugal on the European list
  And patient R with mobile "912345678"
  And on 2027-03-01 a receptionist booked R at "Lisboa Centro" for 2027-03-10 15:00
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly two messages for "+351912345678"

Scenario: a European number waits rather than going to the rest-of-world provider
  Given Portugal on the European list
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  And the European provider refuses every connection
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the rest-of-world provider received no message for "+351912345678"
```

Black-box: a European number never goes to the rest-of-world provider
(the epic's unhappy path).

Constraints:
- No code path sends a European number through an adapter not declared
  approved for Europe, including when the European provider is down.
- The rest-of-world adapter passes its contract tests and the shared
  compliance suite.

Depends on: S2. Keep a patient's reminders on their appointment's
current time.

### S5. Change which provider serves a region

Vertical.

As a clinic owner, I need support to switch a region's provider without
a deploy, so that a failing or costly provider can be replaced.

Acceptance:

```gherkin
Background:
  Given clinic "Lisboa Centro" in Portugal, zone Europe/Lisbon, with reminders switched on
  And the European list without Portugal
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00

Scenario: the rest-of-world region switched to the European provider
  Given on 2027-03-05 support set the rest-of-world region's provider to the European provider
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly two messages for "+351912345678"

Scenario: Europe cannot be given a provider not approved for it
  When support sets the European region's provider to the rest-of-world provider
  Then Django admin refuses with "not approved for Europe"
  And the European region's provider is still the European provider
```

Black-box: none.

Depends on: S4. Send reminders for non-European numbers through the
rest-of-world provider. Runs in parallel with S6.

### S6. Tell clinic staff which reminders failed

Vertical.

As a receptionist, I need to see which of my clinic's reminders failed
and why, so that I can fix the number or phone the patient.

Acceptance:

```gherkin
Background:
  Given clinic "Lisboa Centro" in Portugal, zone Europe/Lisbon, with reminders switched on
  And Portugal on the European list
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00

Scenario Outline: each provider reply ends in its outcome
  Given the European provider answers <reply> to every request
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the failure list of "Lisboa Centro" shows P's 24-hour reminder as "<shown>"
  And the European provider received <attempts> requests for P's 24-hour reminder

  Examples:
    | reply               | shown           | attempts                                   |
    | no reply in time    | outcome unknown | 1                                          |
    | a server error      | outcome unknown | 1                                          |
    | number rejected     | number rejected | 1                                          |
    | connection refused  | not sent        | one per pass until 2027-03-10 08:00 Lisbon |
    | rate limited        | not sent        | one per pass until 2027-03-10 08:00 Lisbon |
    | credentials refused | not sent        | one per pass until 2027-03-10 08:00 Lisbon |

Scenario: a corrected number gets the reminder that was rejected
  Given the European provider rejected "+351912345678" for P's 24-hour reminder at 2027-03-09 15:00
  When at 2027-03-09 16:00 a receptionist corrects P's mobile to "+351913000000"
  Then the European provider received a message for "+351913000000" on the next pass
  And the failure list of "Lisboa Centro" no longer shows P's 24-hour reminder

Scenario: a provider that recovers inside the window sends the reminder
  Given the European provider refuses connections until 2027-03-09 18:00 Lisbon time
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly two messages for "+351912345678"
  And the failure list of "Lisboa Centro" is empty

Scenario: a number that cannot be placed is listed
  Given patient Q with mobile "12"
  And on 2027-03-01 a receptionist booked Q at "Lisboa Centro" for 2027-03-10 15:00
  When time runs until 2027-03-10 15:00 Lisbon time
  Then the failure list of "Lisboa Centro" shows Q's 24-hour reminder as "no usable number"

Scenario: a receptionist sees only their own clinic's failures
  Given clinic "Lisboa Norte" with receptionist N
  And P's 24-hour reminder shown on the failure list of "Lisboa Centro" as "number rejected"
  When N opens the failure list of "Lisboa Norte"
  Then P's reminder is not shown
```

- A "credentials refused" reply is reported to Sentry, naming the
  provider.
- Each failure list row shows the patient, the appointment's start in
  clinic time, the reminder kind and the reason.

Black-box: none.

Constraints:
- Each adapter translates its provider's replies into these outcomes,
  and nothing above the adapter sees a provider's own error.

Depends on: S4. Send reminders for non-European numbers through the
rest-of-world provider. Runs in parallel with S5.

### S7. Show managers whether reminders are working

Vertical.

As a clinic manager, I need each clinic's reminders counted per day as
due, sent and failed, so that I can tell support when failures rise.

Acceptance:

```gherkin
Scenario: a day's counts on the clinic's clock
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with reminders switched on
  And manager M of "Lisboa Centro"
  And on 2027-03-10 Lisbon time four reminders at "Lisboa Centro" fell due
  And two of them were sent
  And one was shown as "number rejected"
  And one was shown as "outcome unknown"
  When M opens the Reminders section of "Lisboa Centro"
  Then the row for 2027-03-10 shows due 4, sent 2, failed 2

Scenario: a reminder counts on the clinic's date, not the UTC date
  Given clinic C in zone Etc/GMT-10 with reminders switched on
  And manager M of C
  And a reminder at C due at 2027-03-09T22:00Z was sent
  When M opens the Reminders section of C
  Then the row for 2027-03-10 shows due 1, sent 1, failed 0

Scenario: only the clinic's managers see its counts
  Given clinic "Lisboa Centro" with receptionist R
  When R opens the Reminders section of "Lisboa Centro"
  Then the section is refused
```

- A reminder that is due but still being retried counts as due, and as
  neither sent nor failed.

Black-box: none.

Depends on: S6. Tell clinic staff which reminders failed.

---

## Dependency summary

- S0 and S-struct can run in parallel; S1 needs both.
- Then S1 → S3 → S2 → S4, one after another, because each changes the
  sending pass.
- After S4, S5 and S6 can run in parallel: S5 changes `sms` and S6
  changes `reminders`, so their migrations don't collide.
- S7 comes after S6.
