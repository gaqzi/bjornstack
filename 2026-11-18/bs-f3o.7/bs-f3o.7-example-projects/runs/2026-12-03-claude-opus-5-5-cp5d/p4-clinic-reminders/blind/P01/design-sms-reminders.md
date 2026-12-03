# SMS appointment reminders

Status: approved by the owner (t103), with calls t95–t102 kept. The
languages and their texts stay an open decision.

Thread numbers (t1, t2, …) refer to the definition session. "Owner" means
the decision is the owner's answer on that thread. A rule cited as
`<strategy>#<step>` is from the project's guidance. "Session's pick" is a
builder's choice the owner may overrule. "Session's pick, owner deferred"
is a choice the owner handed back.

---

## Epic

As a clinic owner, I need each patient reminded of their appointment by
SMS, so that fewer patients miss their appointments. (Owner, t2)

What is true after this ships (owner, t3): patients at the clinics it is
switched on for get an SMS 24 hours before and at 08:00 clinic-local on
the day, never twice, and staff and managers can see what was sent and
what failed.

### Out of scope

- Patients replying to an SMS to confirm or cancel; there is no two-way messaging. (Owner, t4)
- Channels other than SMS, such as email, push or voice. (Owner, t4)
- Clinics writing or editing the wording of reminders. (Owner, t4)
- Reminders for anything other than a booked appointment, such as recalls, test results or marketing. (Owner, t4)
- Patient opt-out and consent rules; every patient with a phone number gets reminders for now. (Owner, t5)
- Stopping two receptionists from booking the same slot. (Owner, t81)
- Resending a failed reminder from the staff list; staff phone the patient. (Owner, t23)
- Managers switching providers; they raise problems with the app team. (Owner, t24)

### Open decisions for the user

- **Which languages the reminders start with, and the text in each.** Each
  clinic has one SMS language (owner, t22), and the app team writes one
  fixed text per language (t61). Which languages and what wording are not
  decided yet. This affects "Remind a patient 24 hours before their
  appointment", "Remind a patient at 08:00 on the day of their
  appointment" and "Tell a patient when an appointment they were reminded
  of changes". Their scenarios check only the clinic name, the time and
  the clinic phone. No clinic can be switched on until its language's
  texts exist.

### Verification

| Decision | Decided by |
|---|---|
| Staff and managers seeing what was sent and what failed is part of this feature | t6, from the owner's t3 |
| Black-box tests drive the booking pages over HTTP | t7, prompt: "Receptionists book patients into slots" |
| The reminder sender and Postgres run for real | t8, testing__black-box-integration#real-inside-stub-outside |
| Both SMS providers are stubbed at their HTTP APIs | t9, testing__black-box-integration#real-inside-stub-outside |
| Tests observe the messages each provider stub received, and the staff and manager pages | t10, testing__black-box-integration#enter-through-public-interface |
| Each provider gets consumer-side contract tests for the send call and the responses the code reads | t11, testing__contract#identify-what-you-use |
| Every provider adapter passes one shared compliance suite | t12, compliance-test-suites#two-implementations-one-contract |
| The shared suite lands together with the second adapter, in "Send each patient's reminders through the provider for their number's country" | t99, compliance-test-suites#two-implementations-one-contract |
| Black-box tests are written in Python | t13, prompt: "written in Python with Django" |
| Unit tests pass "now" in as data to every decision about when something is due | t14, time-in-tests#how-tests-get-times |
| Black-box tests use a clock the test controls and moves forward | t15, time-in-tests#how-tests-get-times |
| That clock is passed in where the app and the sender are built; the shipped program has no setting that overrides "now" | t16, time-in-tests#controlled-clock-as-collaborator |
| Every decision rule is proven in unit tests, not through the pages | t17, testing#push-tests-down |
| Unit tests run under pytest with pytest-django | t18, session's pick: common Django test harness |
| Happy and unhappy path below | Owner, t26 and t27; unhappy path picked by owner, t19 |

**Entry points:** the booking pages (book, move, cancel) over HTTP; the
sender, a management command the scheduler runs (t76); the clinic admin
page; the managers' reminder counts page; the health page.

**Observed:** what each provider stub received, the clinic admin page's
list of reminders that did not reach patients, the managers' counts, and
the health page's answer.

**Stubbed:** the Europe provider and the rest-of-world provider, at
their HTTP APIs. Everything that deploys with the app runs for real.

**Unit-tested rather than driven through the pages** (testing#push-tests-down,
testing#layer-by-what-you-verify): when each reminder is due, including
time zones and daylight saving; whether a reminder or a correction is
owed; which provider a number goes to; reading a phone number; how each
provider answer is classified; the daily counts; and the overdue check.

**What each actor does next with what this feature gives them:**
- **The patient, with the reminder SMS:** turns up, or calls the clinic
  to change the appointment. So the SMS holds the clinic name, the date,
  the local time and the clinic phone. (Owner, t21)
- **A receptionist, with a reminder the staff list shows as not reaching
  the patient:** phones the patient. There is no resend. (Owner, t23)
- **A manager, with the daily counts:** raises anything that looks off
  with the app team. (Owner, t24)

**Feature-level pair.** "Remind a patient 24 hours before their
appointment" makes both pass except the happy path's last step, the
manager's view, which "Show managers each day's reminder counts for
their clinics" completes.

```gherkin
Scenario: a booked patient is reminded 24 hours before
  Given clinic C "Harbour Clinic" with phone "0100 200 300" and reminders switched on
  And patient P with a phone number in the Europe provider's region
  When a receptionist books P at C for 14:30 on 10 June
  And the clock reaches 14:30 on 9 June, C's local time
  Then P receives one SMS through the Europe provider
  And that SMS holds "Harbour Clinic"
  And that SMS holds "14:30"
  And that SMS holds "0100 200 300"
  And the manager's view for C shows 9 June with 1 due, 1 sent and 0 failed

Scenario: a moved appointment is reminded at its new time only
  Given clinic C with reminders switched on
  And patient P with a phone number in the Europe provider's region
  And appointment A for P at C at 14:30 on 10 June
  When a receptionist moves A to 16:00 on 11 June
  And the clock reaches 14:30 on 9 June, C's local time
  And the clock reaches 16:00 on 10 June, C's local time
  Then P receives one SMS through the Europe provider
  And that SMS holds "16:00"
```

### Design

The reasoning behind the design is kept in this section
(say-it-once#feature-reasoning-in-design-doc, t59).

#### Architecture

**Capabilities and who owns what**

| Decision | Decided by |
|---|---|
| The reminder capability is a Django app named `reminders` | t28, prompt: "Each patient gets a reminder 24 hours before their appointment", with every other use of the word naming the same message |
| The SMS-sending capability is a Django app named `sms` | t66, session's pick, owner deferred: it names the channel and nothing more (from candidates `sms`, `texting`, `messaging`, `sms_delivery`, `outbox`; domain-first-packaging#name-for-domain) |
| Each capability is its own top-level Django app | t60, structure-is-intent#tree-shows-boundaries |
| Appointments, patients and clinics stay owned by the existing booking code | t29, boundary-communication#single-owner |
| `reminders` owns the reminder records; the staff list and the manager counts read them only through it | t30, boundary-communication#single-owner |
| `reminders` owns the per-clinic switch and the clinic's SMS language | t89, boundary-communication#single-owner |
| `reminders` owns the clinic's dialing code, a new setting the app team fills in through Django admin | t95, owner's t91 |
| `reminders` reads appointments only through a function the booking code exports, never booking's tables | t31, boundary-communication#remove-back-doors |
| Booking does not import `reminders` | t32, domain-first-packaging#no-sibling-domain-imports |
| Each package makes public only what another package calls today | t58, intentionally-public#promote-on-concrete-need |

**Computing versus calling outside systems**

| Decision | Decided by |
|---|---|
| Each sender run works out which reminders are due from the current appointments, so moves, bulk moves and cancellations need no hook in booking | t33, session's pick: bulk moves need no extra path |
| Deciding which reminders and corrections are due is a pure function of appointments, reminder records, clinic settings and "now" | t34, compute-or-coordinate#logic-apart-from-collaborators |
| Picking the provider from the phone number's country code is a pure function | t38, compute-or-coordinate#logic-apart-from-collaborators |
| Each sender run is handed its clock, booking reader, reminder store and SMS sender ready to use | t35, testing__unit#collaborators-received-set-up |

**Providers**

| Decision | Decided by |
|---|---|
| A patient's region is the country code of their phone number | Owner, t20 |
| A local-format number takes the clinic's dialing code | Owner, t74 |
| A number that cannot be read, or a local-format number at a clinic with no dialing code, is not sent and is listed as "number not valid" | Owner, t74; t96 |
| Both provider adapters implement one send interface | t36, prompt: "We want to be able to switch providers" |
| The two adapters share no code beyond that interface | t37, earned-abstraction#keep-duplication-under-three |
| The country code → provider mapping is a table the app team edits in Django admin, so a change needs no deploy | t73, session's pick, owner deferred: switching needs no deploy |
| A country code with no row goes to the rest-of-world provider | Owner, t73 |
| Rejections come back in the send response; there are no delivery-report callbacks | Owner, t72 |

**Never twice: what is recorded, and what happens after a crash**

The order for every SMS (design-for-replay#act-only-after-stored):
1. Store a "send started" event. It holds the appointment, the kind
   (24-hour, 08:00 or correction), the start time the SMS states, the
   number, the provider and the text.
2. Call the provider.
3. Store the answer as its own event: sent, rejected, not valid, not
   accepted, unknown, or not sent once retries end.

| Decision | Decided by |
|---|---|
| "Send started" is stored before the provider is called | t39, design-for-replay#act-only-after-stored |
| The provider's answer is stored as its own event | t40, design-for-replay#outside-effect-once-per-event |
| A reminder with "send started" and no answer is shown as unknown and never sent again; a missed reminder is better than a duplicate | t41, owner's t25 |
| The database refuses a second "send started" for the same reminder | t42, prompt: "A patient never gets the same reminder twice" |
| Each kind of reminder is sent at most once per appointment, however often it is moved | t85, owner's t67 |
| A correction is sent at most once per new start time, or per cancellation | t86, prompt: "A patient never gets the same reminder twice" |
| A reminder is tried again only when its last attempt was answered "not accepted" | t87, owner's t71 |
| The staff list and the manager counts are built from the reminder events | t43, design-for-replay#state-only-from-projectors |
| The events, and how far each reader of them has got, are kept in Postgres tables | t44, design-for-replay, Small systems too |

This rule has no step id there; the citation names the section.

A run that stops after storing "send started" but before storing the
answer leaves that SMS shown as unknown. No later run sends it
(owner, t25).

**Time**

| Decision | Decided by |
|---|---|
| The clinic's time zone decides which day an appointment falls on and when 08:00 is | t45, prompt: "in the clinic's local time" |
| Appointment start times are kept as a local date and time plus the clinic's zone name | t46, utc-computation#utc-unless-one-zone-matters |
| Booking's stored local start time, read with the clinic's stored zone, already satisfies t46, so booking's storage does not change | t83, owner's t75 |
| Every other moment, such as when an SMS was sent, is kept in UTC from the point it enters | t47, utc-computation#convert-to-utc-on-entry |
| "24 hours before" means exactly 24 hours earlier, even across a daylight-saving change | Owner, t69 |
| A reminder whose time had already passed when the appointment was booked or moved is skipped; one missed for any other reason is sent late, as long as the appointment has not started | Owner, t68 |
| An appointment's current time counts as set at booking's last-changed time | t84, owner's t75; not a separate record, since booking keeps none |
| No 08:00 reminder when the appointment starts at or before 08:00 | Owner, t70 |
| Manager counts group reminders by the clinic-local day they were due | t88, utc-computation#utc-unless-one-zone-matters |

**Failures**

| Decision | Decided by |
|---|---|
| A rejected number is a failure the code can tell apart from others | t48, failure-identity#give-failure-identity |
| An unknown outcome is a failure the code can tell apart from others | t49, failure-identity#give-failure-identity |
| "Not accepted" (connection refused, rate limited, credentials refused) is tried again on each run until the appointment starts, then recorded as "not sent" | Owner, t71 |
| A provider error after the request was sent, other than a rejected number, counts as unknown | t98, owner's t25 |
| Each adapter turns its provider's errors into these failures and passes no provider-specific error on | t50, failure-identity#translate-at-entry |
| A sender run records each SMS's failure separately | t51, failure-identity#split-by-what-caller-acts-on |
| The staff list on the clinic admin page shows rejected numbers, numbers not valid, unknown outcomes and reminders not sent | Owner, t23 and t80 |
| The staff list includes corrections that did not reach the patient | t100, owner's t25 |
| A patient with no phone number gets no reminder | t62, owner's t5 |

**Rollout and signals**

| Decision | Decided by |
|---|---|
| A per-clinic switch named `sms_reminders`; on means reminders are sent for that clinic | t52, flag-your-changes#name-and-classify-flag |
| The switch starts off for every clinic; a clinic that is off gets nothing sent | t53, flag-your-changes#wire-behind-flag-off |
| The app team turns it on one clinic at a time | t54, prompt: "We roll this out clinic by clinic" |
| `sms_reminders` is a rollout switch, removed once every clinic is on | t77, session's pick, owner deferred: nobody asked for a permanent opt-out |
| The switch and its off path are removed in their own change | t82, flag-your-changes#remove-rollout-flags |
| The manager's "due" count comes from the appointments, not from what the sender did | t55, dont-fly-blind#vanity-metrics |
| A reminder is overdue once it is 15 minutes past its time with no "send started" | t90, owner's t78 |
| A health page reports overdue reminders; the existing uptime monitor polls it and alerts Slack | Owner, t92 |
| The health page answers without login and shows only whether reminders are overdue and how many | t97, session's pick: monitor needs no credentials |
| The health page answers 200 "ok", or 503 "overdue: <count>" | t102, session's pick: plain status the monitor reads |
| Manager counts per clinic and day: due, sent, failed, unknown; corrections are not counted | Owner, t24, t80 and t93 |
| Managers see counts only for their own clinics | Owner, t79 |

**Running the sender, shipping and slicing**

| Decision | Decided by |
|---|---|
| The sender is a management command the PaaS scheduler runs every 5 minutes; reminders may go out up to 5 minutes late | t76, session's pick, owner deferred: uses the existing scheduler, no extra process; lateness by owner, t76 |
| Each language has one fixed reminder text, written by the app team | t61, owner's t4 |
| Slice 0, each later slice, and any change to booking ship as separate changes | t56, many-more-much-smaller-steps#shared-rollback-fate |
| Any reorganisation of the booking code is its own structural story, landed before the story that needs it | t57, many-more-much-smaller-steps#mixed-structural-behavioral |
| There is a slice 0 for the app's first scheduled job | t63, thin-vertical-slice#needs-slice-zero |
| The feature is cut into one vertical slice per part your prompt names | t64, thin-vertical-slice#one-slice-not-split |
| Slice 1 is the 24-hour reminder through the Europe provider | t65, your prompt lists it first |
| Slice 1 stays one story | t101, thin-vertical-slice#one-slice-not-split |

Slice 1 is estimated at about 480 changed lines against about 500 for
ordinary code. Its only concurrency code is one unique constraint, so it
is judged as ordinary code.

Slices: "Run the reminder sender on the PaaS scheduler" is slice 0. Every
other story is a vertical slice, except "Remove the sms_reminders switch
once every clinic is on", which is a structural change.

**Shared contracts** (decided here, so that stories do not each invent
their own)

- Reminder kinds: `day_before` (the 24-hour reminder), `day_of` (the
  08:00 reminder), `correction`.
- Events in `reminders`: `send_started`, `sent`, `rejected`,
  `number_not_valid`, `not_accepted`, `not_sent`, `outcome_unknown`.
  Stored events are never edited.
- Unique keys: a `day_before` or `day_of` send is unique per (appointment,
  kind). A `correction` is unique per (appointment, the new start time or
  "cancelled"). A new attempt is allowed only after a `not_accepted`.
- Staff list statuses, exactly as shown: "number rejected", "number not
  valid", "unknown", "not sent".
- Failures `sms` reports: `sms.Rejected`, `sms.NotAccepted`,
  `sms.OutcomeUnknown` (domain-first-packaging#exports-extend-package-name;
  no export repeats the package name).
- Migrations: only in `reminders` and `sms`. The stories that add them
  land in sequence. "Alert the app team in Slack when reminders are
  overdue" adds none.

**Unit tests:** Python, under pytest with pytest-django (t18). The due
rules, provider choice, number reading and counts are pure functions,
tested on literal data with no database.

---

## Stories

### Run the reminder sender on the PaaS scheduler

Slice 0.

As a developer on the app team, I need the sender command run by the
PaaS scheduler every 5 minutes, so that reminder work has a place to run.

Out of scope: reading appointments or sending anything.

Acceptance:
- The PaaS scheduler runs the sender management command every 5 minutes in production.
- Each run writes one log line holding "sender run finished" and the run's start time in UTC.
- Running the command by hand exits with status 0 and writes the same line.

Black-box: none.

Constraints:
- The command does no business work: it reads no appointments and calls no provider.

---

### Remind a patient 24 hours before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need each patient sent an SMS 24 hours before their
appointment, so that fewer patients miss their appointments.

Out of scope: the 08:00 reminder; corrections after a reminder went out;
the rest-of-world provider and local-format numbers; showing failures to
staff; trying again when a provider did not take a message.

Acceptance:

```gherkin
Background:
  Given clinic C "Harbour Clinic" with phone "0100 200 300"
  And patient P with a phone number in the Europe provider's region

Scenario: the reminder names the clinic, the time and the clinic's phone
  Given reminders are switched on for C
  When a receptionist books P at C for 14:30 on 10 June
  And the clock reaches 14:30 on 9 June, C's local time
  Then P receives one SMS through the Europe provider
  And that SMS holds "Harbour Clinic"
  And that SMS holds "14:30"
  And that SMS holds "0100 200 300"

Scenario Outline: the 24-hour reminder goes out once its time has come
  Given reminders are switched on for C
  And it is <booked at>, C's local time
  When a receptionist books appointment A for P at C for 14:30 on 10 June
  And the sender next runs at <run at>, C's local time
  Then P has been sent <count> 24-hour reminder for A

  Examples:
    | booked at       | run at           | count |
    | 09:00 on 1 June | 14:25 on 9 June  | 0     |
    | 09:00 on 1 June | 14:30 on 9 June  | 1     |
    | 09:00 on 1 June | 18:00 on 9 June  | 1     |
    | 09:00 on 1 June | 14:30 on 10 June | 0     |
    | 14:25 on 9 June | 14:30 on 9 June  | 1     |
    | 14:35 on 9 June | 14:40 on 9 June  | 0     |

Scenario Outline: 24 hours is counted across a daylight-saving change
  Given reminders are switched on for C
  And C's clocks move forward one hour at 02:00 on 10 June
  And appointment A for P at C at 14:30 on 10 June
  When the sender runs at <run at>, C's local time
  Then P has been sent <count> 24-hour reminder for A

  Examples:
    | run at          | count |
    | 13:25 on 9 June | 0     |
    | 13:30 on 9 June | 1     |

Scenario: a moved appointment is reminded at its new time only
  Given reminders are switched on for C
  And appointment A for P at C at 14:30 on 10 June
  When a receptionist moves A to 16:00 on 11 June
  And the clock reaches 14:30 on 9 June, C's local time
  And the clock reaches 16:00 on 10 June, C's local time
  Then P receives one SMS through the Europe provider
  And that SMS holds "16:00"

Scenario: a cancelled appointment is not reminded
  Given reminders are switched on for C
  And appointment A for P at C at 14:30 on 10 June
  When a receptionist cancels A
  And the clock reaches 14:30 on 9 June, C's local time
  Then P receives no SMS

Scenario: a reminder is sent once however often the sender runs
  Given reminders are switched on for C
  And appointment A for P at C at 14:30 on 10 June
  When the clock reaches 14:30 on 9 June, C's local time
  And the clock reaches 14:35 on 9 June, C's local time
  Then P receives one SMS through the Europe provider

Scenario: a reminder whose send timed out is not sent again
  Given reminders are switched on for C
  And appointment A for P at C at 14:30 on 10 June
  And the Europe provider times out on every send
  When the clock reaches 14:30 on 9 June, C's local time
  And the clock reaches 14:35 on 9 June, C's local time
  Then the Europe provider was asked once to send P's reminder

Scenario: a clinic never switched on sends nothing
  Given appointment A for P at C at 14:30 on 10 June
  And reminders were never switched on for C
  When the clock reaches 14:30 on 9 June, C's local time
  Then P receives no SMS
```

Black-box: the reminder that names the clinic, the time and the clinic's
phone (the epic's happy path, up to its manager-view step), and the moved
appointment (the epic's unhappy path).

Constraints:
- No SMS is sent unless its "send started" insert succeeded first, and the database refuses a second one for the same appointment and kind, so two overlapping sender runs cannot both send it.
- The sender reads appointments only through a function the booking app exports, never through booking's tables.
- The `sms_reminders` switch carries a note in code saying it is removed once every clinic is on.

Depends on: Run the reminder sender on the PaaS scheduler.

Notes:
- Booking stores start times as local time without a zone; read them with the clinic's stored zone (t83).
- The reminder text depends on the open decision on languages; the scenarios check only the clinic name, time and phone.

---

### Remind a patient at 08:00 on the day of their appointment

Vertical slice.

As a clinic owner, I need each patient sent an SMS at 08:00 clinic time
on the day of their appointment, so that fewer patients miss their
appointments.

Out of scope: the 24-hour reminder.

Acceptance:

```gherkin
Background:
  Given clinic C with reminders switched on
  And patient P with a phone number in the Europe provider's region

Scenario Outline: the 08:00 reminder goes out once its time has come
  Given it is <booked at>, C's local time
  When a receptionist books appointment A for P at C for <starts at>
  And the sender next runs at <run at>, C's local time
  Then P has been sent <count> 08:00 reminder for A

  Examples:
    | starts at        | booked at        | run at           | count |
    | 14:30 on 10 June | 09:00 on 1 June  | 07:55 on 10 June | 0     |
    | 14:30 on 10 June | 09:00 on 1 June  | 08:00 on 10 June | 1     |
    | 14:30 on 10 June | 09:00 on 1 June  | 11:00 on 10 June | 1     |
    | 14:30 on 10 June | 09:00 on 1 June  | 14:30 on 10 June | 0     |
    | 14:30 on 10 June | 07:55 on 10 June | 08:00 on 10 June | 1     |
    | 14:30 on 10 June | 08:05 on 10 June | 08:10 on 10 June | 0     |
    | 08:00 on 10 June | 09:00 on 1 June  | 08:00 on 10 June | 0     |
    | 08:05 on 10 June | 09:00 on 1 June  | 08:00 on 10 June | 1     |

Scenario Outline: 08:00 is read on the clinic's clock
  Given C's zone is <zone>
  And appointment A for P at C at 14:30 on 10 June
  When the sender runs at <run at>, UTC
  Then P has been sent <count> 08:00 reminder for A

  Examples:
    | zone      | run at           | count |
    | UTC+10:00 | 21:55 on 9 June  | 0     |
    | UTC+10:00 | 22:00 on 9 June  | 1     |
    | UTC-05:00 | 08:00 on 10 June | 0     |
    | UTC-05:00 | 13:00 on 10 June | 1     |
```

Black-box: none.

Depends on: Remind a patient 24 hours before their appointment.

Notes:
- The 08:00 text depends on the open decision on languages.

---

### Tell a patient when an appointment they were reminded of changes

Vertical slice.

As a clinic owner, I need a patient who was reminded of a time that no
longer holds to be sent a correction, so that no patient turns up at a
time we told them that is no longer right.

Out of scope: a correction when no reminder had gone out yet, since the
reminders then simply follow the current time.

Acceptance:

```gherkin
Background:
  Given clinic C "Harbour Clinic" with phone "0100 200 300" and reminders switched on
  And patient P with a phone number in the Europe provider's region
  And appointment A for P at C at 14:30 on 10 June
  And P was sent the 24-hour reminder for A

Scenario: a moved appointment gets one correction with its new time
  When a receptionist moves A to 16:00 on 11 June
  And the sender runs at 15:00 on 9 June, C's local time
  Then P is sent one correction for A
  And that correction holds "16:00"
  And that correction holds "0100 200 300"

Scenario: a moved appointment's 24-hour reminder is not sent again
  When a receptionist moves A to 16:00 on 11 June
  And the sender runs at 16:00 on 10 June, C's local time
  Then P has been sent one 24-hour reminder for A

Scenario: a cancelled appointment gets one cancellation notice
  When a receptionist cancels A
  And the sender runs at 15:00 on 9 June, C's local time
  Then P is sent one cancellation notice for A
  And that notice holds "14:30"
  And that notice holds "Harbour Clinic"

Scenario: a correction is sent once however often the sender runs
  When a receptionist moves A to 16:00 on 11 June
  And the sender runs at 15:00 on 9 June, C's local time
  And the sender runs at 15:05 on 9 June, C's local time
  Then P is sent one correction for A

Scenario: each later move gets its own correction
  When a receptionist moves A to 16:00 on 11 June
  And the sender runs at 15:00 on 9 June, C's local time
  And a receptionist moves A to 17:00 on 11 June
  And the sender runs at 15:30 on 9 June, C's local time
  Then P is sent one correction holding "16:00"
  And P is sent one correction holding "17:00"

Scenario: a bulk move corrects every reminded patient once
  Given 30 more appointments at C on 10 June, each for its own patient and each already sent its 24-hour reminder
  When a staff member moves every appointment at C on 10 June to the same times on 11 June
  And the sender runs at 15:00 on 9 June, C's local time
  Then each of the 31 patients is sent one correction
```

Black-box: none.

Constraints:
- A sender run still working when the next one starts sends no correction twice; the stored key guarantees this, not the timing of the runs.

Depends on: Remind a patient at 08:00 on the day of their appointment.

Notes:
- The time a patient was told is in that SMS's "send started" event (t39).
- The correction and cancellation texts depend on the open decision on languages.

---

### Show staff which patients' reminders did not reach them

Vertical slice.

As a receptionist, I need to see the patients whose reminder did not
reach them, so that I can phone them before their appointment.

Out of scope: resending from the list (t23); trying again when a
provider did not take a message.

Acceptance:

```gherkin
Background:
  Given clinic C with reminders switched on
  And patient P "Robin Ashe" with phone number "+E 5550100"
  And appointment A for P at C at 14:30 on 10 June

Scenario Outline: a reminder that did not reach the patient is listed with why
  Given the Europe provider answers P's send with <answer>
  When the sender runs at 14:30 on 9 June, C's local time
  And a receptionist at C opens C's admin page
  Then the list of reminders that did not reach patients shows "Robin Ashe", 14:30 on 10 June, "+E 5550100" and "<status>"

  Examples:
    | answer            | status          |
    | a rejected number | number rejected |
    | no answer in time | unknown         |
    | a server error    | unknown         |

Scenario: a number that cannot be read is listed and not sent
  Given P's phone number is "55-01AB"
  When the sender runs at 14:30 on 9 June, C's local time
  And a receptionist at C opens C's admin page
  Then P receives no SMS
  And the list of reminders that did not reach patients shows "Robin Ashe" with "number not valid"

Scenario: a rejected reminder is not tried again
  Given the Europe provider rejects P's number
  When the sender runs at 14:30 on 9 June, C's local time
  And the sender runs at 14:35 on 9 June, C's local time
  Then the Europe provider was asked once to send P's reminder

Scenario: a reminder that reached the patient is not listed
  When the sender runs at 14:30 on 9 June, C's local time
  And a receptionist at C opens C's admin page
  Then the list of reminders that did not reach patients has no row for "Robin Ashe"
```

Black-box: none.

Constraints:
- The list is shown only on C's admin page, which the app already restricts to C's staff (t79).

Depends on: Tell a patient when an appointment they were reminded of changes.

Notes:
- "+E" stands for any country code the test picks; until "Send each patient's reminders through the provider for their number's country" lands, every number goes to the Europe provider.
- A failed correction is listed the same way (t100).

---

### Send each patient's reminders through the provider for their number's country

Vertical slice.

As someone on the app team, I need the provider for each country code
set in a table we edit, so that we can move a country to another
provider without a deploy.

Out of scope: managers changing providers (t24).

Acceptance:

```gherkin
Background:
  Given clinic C with reminders switched on
  And the provider table sends country code E to the Europe provider
  And the provider table has no row for country code W

Scenario Outline: a reminder goes through the provider for its number's country
  Given C's dialing code is <dialing code>
  And patient P with phone number <number>
  And appointment A for P at C at 14:30 on 10 June
  When the sender runs at 14:30 on 9 June, C's local time
  Then P receives one SMS through <provider>

  Examples:
    | number       | dialing code | provider                   |
    | "+E 5550100" | W            | the Europe provider        |
    | "+W 5550100" | E            | the rest-of-world provider |
    | "5550100"    | E            | the Europe provider        |
    | "5550100"    | W            | the rest-of-world provider |

Scenario: a country moved to another provider is sent through it
  Given patient P with phone number "+E 5550100"
  And appointment A for P at C at 14:30 on 10 June
  When a team member sets country code E to the rest-of-world provider in Django admin
  And the sender runs at 14:30 on 9 June, C's local time
  Then P receives one SMS through the rest-of-world provider

Scenario: a local-format number at a clinic with no dialing code is not sent
  Given C has no dialing code
  And patient P "Robin Ashe" with phone number "5550100"
  And appointment A for P at C at 14:30 on 10 June
  When the sender runs at 14:30 on 9 June, C's local time
  Then P receives no SMS
  And C's list of reminders that did not reach patients shows "Robin Ashe" with "number not valid"
```

Black-box: none.

Constraints:
- Only the app team's staff accounts can edit the provider table and the clinics' dialing codes in Django admin.

Depends on: Show staff which patients' reminders did not reach them.

Notes:
- E and W stand for any two country codes the test picks.
- The rest-of-world adapter and the shared compliance suite land here (t99).

---

### Try again when a provider certainly did not take the message

Vertical slice.

As a clinic owner, I need a reminder that the provider certainly did not
take to be tried again until the appointment starts, so that a short
provider outage does not cost a patient their reminder.

Acceptance:

```gherkin
Background:
  Given clinic C with reminders switched on
  And patient P "Robin Ashe" with a phone number in the Europe provider's region
  And appointment A for P at C at 14:30 on 10 June

Scenario Outline: the provider's answer decides whether the next run tries again
  Given the Europe provider answers P's first send with <answer>
  And the Europe provider accepts every later send
  When the sender runs at 14:30 on 9 June, C's local time
  And the sender runs at 14:35 on 9 June, C's local time
  Then the Europe provider was asked <asks> times to send P's reminder

  Examples:
    | answer               | asks |
    | a refused connection | 2    |
    | a rate limit         | 2    |
    | refused credentials  | 2    |
    | a rejected number    | 1    |
    | no answer in time    | 1    |
    | a server error       | 1    |

Scenario: a reminder still being tried is not listed for staff
  Given the Europe provider refuses every connection
  When the sender runs at 14:25 on 10 June, C's local time
  And a receptionist at C opens C's admin page
  Then the list of reminders that did not reach patients has no row for "Robin Ashe"

Scenario: a reminder never taken before the appointment starts is listed as not sent
  Given the Europe provider refuses every connection
  When the sender runs at 14:30 on 10 June, C's local time
  And a receptionist at C opens C's admin page
  Then the list of reminders that did not reach patients shows "Robin Ashe" with "not sent"
```

Black-box: none.

Depends on: Send each patient's reminders through the provider for their number's country.

Notes:
- Each adapter maps its provider's own errors onto these answers (t50); its contract tests pin which responses count as which.

---

### Show managers each day's reminder counts for their clinics

Vertical slice.

As a clinic manager, I need each day's reminder counts for my clinics,
so that I can tell whether reminders are working.

Out of scope: switching providers (t24); counting corrections (t93).

Acceptance:

```gherkin
Background:
  Given clinic C with reminders switched on
  And manager M of C
  And appointment A at C at 14:30 on 10 June for a patient with a phone number

Scenario Outline: each outcome is counted in its column
  Given A's 24-hour reminder ended as <outcome>
  When M opens the reminder counts page
  Then 9 June for C shows 1 due, <sent> sent, <failed> failed and <unknown> unknown

  Examples:
    | outcome          | sent | failed | unknown |
    | sent             | 1    | 0      | 0       |
    | number rejected  | 0    | 1      | 0       |
    | number not valid | 0    | 1      | 0       |
    | not sent         | 0    | 1      | 0       |
    | unknown          | 0    | 0      | 1       |

Scenario: a reminder the sender never started still counts as due
  Given no sender run since 14:00 on 9 June, C's local time
  When M opens the reminder counts page at 15:00 on 9 June, C's local time
  Then 9 June for C shows 1 due, 0 sent, 0 failed and 0 unknown

Scenario: corrections are not counted
  Given A's 24-hour reminder was sent
  And A's patient was sent a correction on 9 June
  When M opens the reminder counts page
  Then 9 June for C shows 1 due, 1 sent, 0 failed and 0 unknown

Scenario: a reminder counts on the clinic's day
  Given C's zone is UTC+10:00
  And A's 08:00 reminder was sent at 22:00 on 9 June, UTC
  When M opens the reminder counts page
  Then 10 June for C shows 1 due, 1 sent, 0 failed and 0 unknown

Scenario: a manager sees only their own clinics
  Given clinic D with reminders switched on
  And M is not a manager of D
  When M opens the reminder counts page
  Then the page shows no row for D
```

Black-box: none added; this story completes the epic's happy path (its
manager-view step).

Depends on: Try again when a provider certainly did not take the message.

Notes:
- "Due" means a reminder whose send time fell on that clinic-local day under the 24-hour and 08:00 rules, skipped reminders excluded (t68, t70), taken from the appointments, not from the sender (t55).

---

### Alert the app team in Slack when reminders are overdue

Vertical slice.

As someone on the app team, I need to be alerted when reminders are 15
minutes overdue, so that we fix the sender before patients go
unreminded.

Acceptance:

```gherkin
Scenario Outline: the health page reports overdue reminders
  Given clinic C with reminders switched on
  And appointment A at C at 14:30 on 10 June for a patient with a phone number
  And no sender run since 14:00 on 9 June, C's local time
  When the uptime monitor requests the health page at <at>, C's local time
  Then the page answers <status> with "<body>"

  Examples:
    | at              | status | body       |
    | 14:44 on 9 June | 200    | ok         |
    | 14:45 on 9 June | 503    | overdue: 1 |

Scenario: a reminder the sender started is not overdue
  Given clinic C with reminders switched on
  And appointment A at C at 14:30 on 10 June for a patient with a phone number
  And A's 24-hour reminder was started at 14:30 on 9 June with an unknown outcome
  When the uptime monitor requests the health page at 15:00 on 9 June, C's local time
  Then the page answers 200 with "ok"

Scenario: a clinic not switched on is not watched
  Given clinic D with reminders never switched on
  And appointment B at D at 14:30 on 10 June for a patient with a phone number
  When the uptime monitor requests the health page at 15:00 on 9 June, D's local time
  Then the page answers 200 with "ok"
```

- The uptime monitor polls the health page and posts to the app team's Slack alert channel while it answers 503.
- The health page shows no patient, appointment or clinic data.

Black-box: both rows of "the health page reports overdue reminders", the
pair for the health page, a boundary the epic's pair does not cover.

Depends on: Remind a patient 24 hours before their appointment.

---

### Remove the sms_reminders switch once every clinic is on

Structural: removes the per-clinic switch and its off path once every
clinic has reminders on (t77, t82). No behavioural story needs it; it
ends the rollout.

Acceptance:
- No code, setting or admin field named `sms_reminders` remains, apart from the migration that drops it.
- Every remaining test passes; the only tests removed are the off-path scenarios ("a clinic never switched on sends nothing", "a clinic not switched on is not watched").

Depends on: every clinic switched on, and every other story in this file.

---

## Dependency summary

```
Run the reminder sender on the PaaS scheduler                    (slice 0)
└─ Remind a patient 24 hours before their appointment            (slice 1)
   ├─ Remind a patient at 08:00 on the day of their appointment
   │  └─ Tell a patient when an appointment they were reminded of changes
   │     └─ Show staff which patients' reminders did not reach them
   │        └─ Send each patient's reminders through the provider for their number's country
   │           └─ Try again when a provider certainly did not take the message
   │              └─ Show managers each day's reminder counts for their clinics
   └─ Alert the app team in Slack when reminders are overdue     (parallel with the chain above)
Remove the sms_reminders switch once every clinic is on           (after all, and after full rollout)
```

The chain is serial for two reasons. Every story in it changes the
sender run or the due computation. The manager counts need the failure
outcomes that the two stories before them add. "Alert the app team in
Slack when reminders are overdue" only reads the due computation and
adds no migration, so it can run beside the chain once slice 1 has
landed.
