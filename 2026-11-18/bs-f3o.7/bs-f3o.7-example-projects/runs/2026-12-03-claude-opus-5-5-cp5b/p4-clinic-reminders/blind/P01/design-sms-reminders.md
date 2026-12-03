# SMS reminders for patients

Epic first, stories after, dependency summary at the end. Every design
choice names who decided it: the owner's answer (thread number), the
first prompt's words, a strategy step (`<strategy>#<id>`), or the
session's pick. Thread numbers (t1, t2, …) refer to the definition
session.

## Epic

### Description

As a clinic owner, I need my patients reminded of their appointments by
SMS, so that fewer patients miss their appointment. (t1, t2, t5)

What is true once this ships (t3, the owner's words): patients at
clinics that have reminders switched on get an SMS 24 hours before and
at 08:00 clinic-local time on the day, never twice, matching their
current appointment.

Out of scope (t18):

- Patients replying to a reminder SMS (to confirm, cancel or ask).
- Reminders through any channel other than SMS.
- Stopping two receptionists from booking the same slot.
- Reminder times other than 24 hours before and 08:00 on the day.

#### Open decisions for the user

- **Which language each clinic's reminders use** (t77, t101). Clinics
  store no language today (t85). Until this is decided, every reminder
  uses the wording agreed in t77. Affects: Remind a patient 24 hours
  before their appointment; Remind a patient at 08:00 on the day.

### Verification (acceptance)

**Entry points.** The tests drive the receptionists' existing book,
move, bulk-move and cancel views over HTTP, the reminder worker's run,
the clinic's failed-reminders list, the manager's reminders page and the
admin pages our staff use (t7, testing__black-box-integration#enter-through-public-interface).
Clinics and patients are set up through the app's existing pages, not
by importing its packages.

**Observed.** What each SMS provider stub received, the pages named
above, and what the error-tracker stub received (t9).

**Real and stubbed.** Postgres and the reminder worker run for real
(t8). Both SMS providers and the error tracker are stubbed at their
HTTP APIs (t9, testing__black-box-integration#real-inside-stub-outside).

**Mechanisms.**

- Time: the black-box tests control the clock (t10,
  time-in-tests#how-tests-get-times, case 3: reminders unfold as time
  passes). The clock is passed in where the worker builds the reminder
  run; nothing in the shipped app overrides "now" (t11,
  time-in-tests#controlled-clock-as-collaborator). "When it is X at C"
  means the test moves the clock a minute at a time up to X, running
  the worker once per minute. "fell due while the reminder worker was
  stopped" means the test moves the clock past the due time without
  running the worker. Black-box scenarios never depend on when a
  booking or move was made; rows that do are proven in unit tests
  (time-in-tests#fixed-times-far-from-boundaries).
- Provider stubs: one local HTTP stub per provider, recording every
  request. Each can be set, per number, to accept, reject the number,
  not answer within the timeout, or refuse the connection.
- Error-tracker stub: records check-ins and alerts.
- No eval: nothing here runs a model.

**Unit layer.** Decisions on data are pure functions given "now" and
the data, proven in unit tests rather than through the entry point (t12,
t13, testing#push-tests-down, testing#layer-by-what-you-verify): which
reminders are due, which provider a number goes to, what a provider's
answer means, which local day a reminder counts on, and when a run's
failures alert. Every one that turns a time into a date or a time of
day is tested east and west of its zone
(utc-computation#test-east-and-west), and every path that reads the
clock runs under a machine zone east and west of UTC
(utc-computation#run-tests-in-other-zones). Unit tests are in Python
under Django's own test runner (t16).

**Contract and compliance.** Each provider has consumer-side contract
tests for what we use: the send call, its timeout, and its
rejected-number answer (t14, testing__contract#identify-what-you-use,
testing__contract#tests-against-stub; validated against a published
spec where the provider has one, testing__contract#validate-against-artifact).
Both provider adapters pass one shared compliance suite (t15,
compliance-test-suites#two-implementations-one-contract,
compliance-test-suites#shared-test-function); it lands with the second
adapter.

**Feature-level pairs.** One happy and one unhappy scenario per
boundary (t17, testing#budget-each-layer,
testing__black-box-integration#one-happy-one-unhappy). The unhappy
side is the top failure by harm.

Boundary 1, patients sent reminders. Happy approved in t19. Unhappy
picked in t20: being reminded of the old time after a move is a wrong
result that defeats the goal.

```gherkin
Scenario: a booked patient is reminded 24 hours before
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-11 10:30 at C
  Then one SMS to N has been sent

Scenario: a moved appointment is not reminded at its old time
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And a receptionist has moved A to 2031-03-14 10:30
  When it is 2031-03-11 10:30 at C
  Then no SMS to N has been sent
```

Boundary 2, the clinic's failed-reminders list. Approved in t111. The
unhappy side is the worst failure there: staff seeing another clinic's
patient.

```gherkin
Scenario: staff see a reminder whose number was rejected
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And the provider rejects N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of C opens C's failed reminders list
  Then the list shows A's 24-hour reminder with reason "number rejected"

Scenario: staff of another clinic do not see it
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And clinic D with reminders switched on
  And patient P with mobile number N
  And the provider rejects N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of D opens D's failed reminders list
  Then the list is empty
```

Boundary 3, the manager's reminders page. Approved in t119, with the
owner's change to the second scenario. The unhappy side is the worst
failure there: a stopped worker making the page look quiet instead of
behind.

```gherkin
Scenario: a manager sees each clinic's reminders for the day
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P1 with mobile number N1
  And patient P2 with mobile number N2
  And the provider does not answer for N2
  And appointment A1 for P1 at C at 2031-03-12 10:30
  And appointment A2 for P2 at C at 2031-03-12 11:30
  And A1's 24-hour reminder has fallen due
  And A2's 24-hour reminder has fallen due
  When a manager opens the reminders page
  Then C's row for 2031-03-11 shows due 2, sent 1, failed 0, not known 1

Scenario: reminders that fell due while the worker was stopped show as not sent
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder fell due while the reminder worker was stopped
  When a manager opens the reminders page
  Then C's row for 2031-03-11 shows due 1, sent 0, failed 0, not known 0, not sent 1
```

**What each actor does next with each output.**

- The reminder SMS: the patient comes, or phones the clinic to move the
  appointment, so the SMS shows the clinic's phone number (t21).
- A failed reminder on the clinic's list: staff phone the patient and
  correct the number in the patient's record (t22).
- The manager's reminders page: per clinic, per day, due, sent and
  failed. When one region's sends fail, managers get that region
  switched to the other provider. When one clinic stands out, they chase
  that clinic about its patients' numbers (t23).
- An alert email: the on-call developer checks the manager page and the
  worker's logs, then restarts the worker or asks staff to switch that
  region's provider (t109).

### Design

#### Architecture

Each line: what was decided — who decided it.

**Capabilities and naming**

- Reminders is a capability of its own, in a package named `reminders`
  — domain-first-packaging#identify-domains (t24); the prompt's
  "a reminder 24 hours before their appointment" (t25).
- Sending a text through a provider is a capability of its own, in a
  package named `sms` — domain-first-packaging#identify-domains (t26);
  the session's pick, owner deferred (t64, t88): it is the word the
  owners use.
- Booking (existing code) owns appointments —
  boundary-communication#single-owner (t27).
- `reminders` owns the record of each reminder and its outcome —
  boundary-communication#single-owner (t28).
- `sms` owns which provider each region uses and the list of country
  codes that count as Europe — boundary-communication#single-owner
  (t29); owner, t68.
- The patient code owns the patient's mobile number and the new
  "no SMS reminders" field — owner, t76, t87 (t98).
- The clinic code owns each clinic's time zone and phone number, which
  exist today — owner, t85.
- The reminder run reads other parts' data only through functions their
  owners expose, never their tables —
  boundary-communication#remove-back-doors (t30).
- Booking's contract gives, for each appointment, its start (local
  date and time plus the clinic's zone), its patient, its clinic, and
  the moment it got its current start —
  boundary-communication#explicit-contract (t114).
- Neither `reminders` nor `sms` imports booking or each other; one
  reminder run coordinates them —
  domain-first-packaging#no-sibling-domain-imports (t31).
- The reminder run lives in the project package that holds the
  settings — the session's pick: it already imports every app (t32).
- `reminders` and `sms` export only what the reminder run calls —
  intentionally-public#promote-on-concrete-need (t36, t89). Export
  names extend the package name and do not repeat it
  (domain-first-packaging#exports-extend-package-name): `reminders.due`,
  `reminders.claim`, `reminders.record`, `sms.send`, `sms.Answer`.

**Compute and coordinate**

- Every decision the run makes is a pure function given "now" and the
  data — compute-or-coordinate#logic-apart-from-collaborators (t33).
- The run receives its collaborators already built (the clock, the
  readers of booking, patients and clinics, the reminder store, the
  provider senders, the error tracker) —
  testing__unit#collaborators-received-set-up (t34).
- The two provider adapters share one send interface and no other
  code — earned-abstraction#keep-duplication-under-three (t35). The app
  sends no SMS today (t84), so these are the first two cases.

**Replay, outcomes and failures**

- Events are rows in an append-only Postgres table in `reminders` —
  design-for-replay.md, "Small systems too" (t40). That section has no
  id.
- A projector keeps the reminder status table that the pages read —
  design-for-replay#state-only-from-projectors (t41).
- Order of one send: store "reminder claimed", then call the provider,
  then store the provider's answer as an event of its own —
  design-for-replay#act-only-after-stored (t37),
  design-for-replay#outside-effect-once-per-event (t38).
- A claimed reminder is never sent again by a later run or after a
  crash — the owner, t20: "a duplicate reminder is worse for us than
  an occasional missed one".
- Postgres refuses a second claim for the same reminder — the
  session's pick: holds when two runs overlap (t39).
- Two reminders are the same reminder when their appointment, kind
  (24-hour or 08:00), appointment start and mobile number all match —
  owner, t71 and t74 (t92). Numbers are compared in E.164 form.
- A reminder goes to a corrected number only when the earlier send was
  rejected — owner, t74 (t93).
- The run reads each appointment as it stands when the reminder falls
  due, so moves and cancels, one or many, need no step of their own —
  the session's pick: bulk moves need nothing extra (t42).
- Booking stores an "appointment moved" event, with the moment of the
  move, for every move — design-for-replay#state-as-only-record (t112,
  owner deferred in t106).
- A bulk move stores all its move events in one write —
  design-for-replay.md, "Many records at once" (t113). That section has
  no id.
- A provider's answer means one of four things:
  - **sent**: the provider accepted it.
  - **rejected**: the provider refused the number. Not retried until
    staff correct the number (t74, t91).
  - **not sent**: the connection was refused before the request was
    sent. Retried on the next run while the reminder is still due (t43,
    t124).
  - **not known whether sent**: a timeout, a stop between the claim and
    the answer, or any other answer. Never retried — owner, t65 (t90,
    t125).
- The provider call times out after 10 seconds — the session's pick:
  well above normal answers (t123).
- The app keeps no copy of anything from the providers and reads no
  delivery reports — owner, t80. It changes nothing in the providers'
  systems other than sending messages — owner, t81. With no inputs
  from an outside system, there is no acknowledgement and there are no
  losses to accept.

**Time**

- The clinic's time zone decides 08:00 on the day — the prompt's "at
  08:00 on the day of the appointment, in the clinic's local time"
  (t46). Why that zone: the patient reads the reminder against the
  clinic's clock.
- Appointment times are kept as local date and time plus the clinic's
  zone name — utc-computation#utc-unless-one-zone-matters (t47). They
  are UTC instants today (t86), so a structural story converts them
  (t99).
- The 24-hour reminder is due 24 elapsed hours before the appointment's
  instant — the prompt's "a reminder 24 hours before their appointment"
  (t48).
- An appointment that got its current start less than 24 hours ahead,
  by booking or by a move, gets no 24-hour reminder — owner, t69 and
  t105 (t94).
- A 24-hour reminder that could not go out on time is still sent until
  the 08:00 reminder's time or the appointment's start, whichever comes
  first; after that it is skipped — owner, t69.
- The 08:00 reminder is due only when its appointment got its current
  start before 08:00 on the day. It is sent from 08:00 until the
  appointment starts — owner, t69 and t105.
- An appointment that starts at or before 08:00 gets no 08:00
  reminder — owner, t70.
- The manager page counts days by each clinic's local date — owner,
  t23 (t49).
- No input arrives with its source's own offset, so no offset is kept
  (utc-computation#keep-offset-people-read does not apply).

**What patients and staff see**

- The SMS reads "Reminder: your appointment at {clinic} is on {date}
  at {time}. To move it, call {clinic phone}." with no patient or
  doctor name — owner, t77 (t100).
- The date is written as 2031-03-12 and the time as 10:30 — the
  session's pick: unambiguous in every country (t122).
- The clinic's failed-reminders list holds the reminders that were
  rejected, not known whether sent, or not sent because the patient has
  no mobile number. Each stays until its appointment's time has
  passed — owner, t22, t73, t75. A reminder that reaches a corrected
  number leaves the list — owner, t22 (t126).
- Failure reasons as shown: "number rejected", "not known whether
  sent", "no mobile number".
- Only clinic staff of that clinic see its list — t111.
- The manager page shows due, sent, failed, not known and not sent, per
  clinic per local day — owner, t23, t110, t119. "Not sent" is due minus
  sent, failed and not known (t121). "Due" counts from the appointments,
  not from what the run claimed — dont-fly-blind#vanity-metrics (t118).
  It shows due against sent, not the sent count alone —
  dont-fly-blind#vanity-metrics (t55).
- Managers are our own staff and see all clinics — owner, t78.
- An opted-out patient's reminders are not due — owner, t76 (t127).

**Rollout**

- Each clinic has a reminders switch, off by default — the prompt's "We
  roll this out clinic by clinic" (t50),
  flag-your-changes#wire-behind-flag-off.
- It is named `sms_reminders`; true means the clinic's patients are
  being reminded — flag-your-changes#name-and-classify-flag (t51).
- It is a rollout flag, removed in its own change once every clinic has
  it — owner, t79 (t96), flag-your-changes#remove-rollout-flags. The
  removal condition is written beside the flag in code.
- The switches live in a table in `reminders`, not on the clinic
  record — the session's pick: removed with the flag (t97).
- Our own staff flip it, not the clinics — the prompt's "We roll this
  out clinic by clinic" (t52).
- Pilot: the two Lisbon clinics together, then widened while the
  manager page stays healthy — owner, t53 (t95),
  flag-your-changes#activate-progressively.
- No clinic is switched on until the staff list, the manager page and
  the alerts have landed — dont-fly-blind#no-failure-signals (t103).

**Signals**

- Each run writes one structured log line with its counts —
  dont-fly-blind#no-failure-signals (t54).
- The manager page shows when the last reminder run finished —
  dont-fly-blind#no-failure-signals (t56).
- The worker checks in with the error tracker's cron monitor on every
  run. A missed check-in emails the on-call developer — owner, t107
  (t115).
- In one run, when more than half of at least 5 sends to one provider
  are rejected or not known whether sent, the error tracker emails the
  on-call developer — owner, t108.
- Alerts go to the on-call developer through the error tracker's email
  alerts — owner, t82 (t102).

**Delivery**

- Each slice ships and rolls back on its own —
  many-more-much-smaller-steps#shared-rollback-fate (t57).
- A structural change booking needs is its own story, landing before
  slice 1 — many-more-much-smaller-steps#mixed-structural-behavioral
  (t58).
- This file is the feature's design document —
  say-it-once#feature-reasoning-in-design-doc (t59).
- The worker is a long-running PaaS process running a Django management
  command that loops once a minute — the session's pick: no broker or
  scheduler needed. The runner-up was a scheduler add-on, rejected
  because of its coarser timing (t61).

#### First-slice decisions

- **Slice 0: yes** — thin-vertical-slice#needs-slice-zero (t60): "The
  app runs nothing in the background today". It is the worker running
  once a minute, logging and checking in, and nothing else (t116,
  thin-vertical-slice#slice-zero-wires-only).
- **Cut: by part**, one vertical slice per part the prompt names, the
  most wanted first — thin-vertical-slice#one-slice-not-split (t62,
  t104, t117, t128, t129, t130).
- **Slice 1 cut by layer**, behind the switch, into 1a (the Europe
  provider's adapter) and 1b (the 24-hour reminder sent through it) —
  thin-vertical-slice#one-slice-not-split (t63). Provider choice: owner,
  t83.
  Size reason: about 650 changed lines uncut, against about 250 for
  code that handles concurrency.
- Until the routing slice lands, every reminder goes through the Europe
  provider. The pilot clinics are in Lisbon — owner, t83.

Slices, in order:

| Slice | Story | Mark |
|-------|-------|------|
| 0 | Run the reminder worker beside the web app | slice 0 |
| — | Keep appointment times on the clinic's clock | structural |
| 1a | Hand a text to the Europe provider and learn what became of it | horizontal |
| 1b | Remind a patient 24 hours before their appointment | vertical (walking skeleton) |
| 2 | Remind a patient at 08:00 on the day | vertical |
| 3 | Keep reminders true to moved and cancelled appointments | vertical |
| 4 | Show clinic staff which reminders failed | vertical |
| 5 | Tell managers whether reminders are going out | vertical |
| 6 | Alert the on-call developer when a provider is failing | vertical |
| 7 | Send a reminder again once staff correct a rejected number | vertical |
| 8 | Send each reminder through its region's provider | vertical |
| 9 | Let our staff change where each number's reminders are sent | vertical |
| 10 | Stop reminders for a patient who asks | vertical |

Slices 4, 5 and 6 come before 7 to 10 because t103 holds the pilot
until those signals exist.

#### Shared contracts (what parallel stories must agree on)

- Outcome names: sent, rejected, not sent, not known whether sent.
- Reason texts on the staff list: "number rejected", "not known whether
  sent", "no mobile number".
- Reminder kinds: 24-hour, 08:00.
- Reminder identity: appointment, kind, start, E.164 mobile number.
- Event names in `reminders`: reminder claimed, reminder sent, reminder
  rejected, reminder not sent, reminder outcome not known. In booking:
  appointment moved.
- Migrations: `reminders` migrations are numbered in story order. A
  story landing out of order renumbers its own migration, never another
  story's.
- The reminder run's due decision (`reminders.due`) is edited by slices
  1b, 2, 3, 7, 8 and 10, so those stories run in series.

---

## Stories

### Run the reminder worker beside the web app

Slice 0. A technical outcome for the people who run the system: the
first background process the app has ever run is deployed and seen
working. It does no reminder work.

Out of scope: reading appointments or sending anything.

Acceptance:

- The PaaS runs one reminder worker process beside the web process.
- Once a minute, the worker logs one structured line "reminder run
  finished" with the run's start time.
- Each run checks in with the error tracker's cron monitor for the
  reminder worker.
- The error tracker's cron monitor for the reminder worker is set to
  email the on-call developer when a check-in is missed.

Black-box: none.

Notes: The worker is a Django management command that loops once a
minute and is declared as a process type on the PaaS.

### Keep appointment times on the clinic's clock

Structural. Moves appointment start times from UTC instants to local
date and time plus the clinic's zone name, with no change in behaviour.
Remind a patient 24 hours before their appointment needs it.

Acceptance:

- Every existing test passes unchanged.
- For every existing appointment, the stored local date, time and zone,
  converted back, give the instant it had before the migration.
- Booking pages show every appointment at the same clock time as
  before.

Constraints:

- The migration converts each existing appointment with its clinic's
  zone as stored at migration time, and can be reversed.

Notes: The app uses Django's USE_TZ today (t86).

### Hand a text to the Europe provider and learn what became of it

Slice 1a, horizontal, behind the `sms_reminders` switch, which nothing
turns on yet. It is the first adapter behind `sms.send`.

As a clinic owner, I need texts handed to the Europe provider with a
clear answer about each one, so that no reminder is ever sent twice.

Out of scope: choosing a provider by region; the rest-of-world
provider.

Acceptance:

- Sending to a number the Europe provider accepts gives the answer
  sent, with the provider's message id.
- Sending to a number the Europe provider refuses gives the answer
  rejected, with the provider's reason.
- A send with no answer within 10 seconds gives the answer not known
  whether sent.
- A send whose connection is refused before the request is sent gives
  the answer not sent.
- Any other answer from the Europe provider gives the answer not known
  whether sent.
- Numbers are sent in E.164 form.

Black-box: none.

Constraints:

- No type from the provider's client library appears in `sms.send`'s
  signature or in `sms.Answer`
  (domain-first-packaging#wrap-external-at-boundary).

Notes: The provider's credentials come from settings, read where the
worker builds the sender.

### Remind a patient 24 hours before their appointment

Slice 1b, the walking skeleton.

As a clinic owner, I need each patient sent an SMS 24 hours before
their appointment, so that fewer patients miss their appointment.

Out of scope: the 08:00 reminder; moves and cancellations; showing
failures to staff.

Acceptance:

```gherkin
Background:
  Given patient P with mobile number N

Scenario: a booked patient is reminded 24 hours before
  Given clinic C "Riverside Clinic" with phone "+351 210 000 000", time zone UTC+02:00 and reminders switched on
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-11 10:30 at C
  Then one SMS to N has been sent
  And it reads "Reminder: your appointment at Riverside Clinic is on 2031-03-12 at 10:30. To move it, call +351 210 000 000."

Scenario Outline: the 24-hour reminder goes out once, inside its window
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And a receptionist booked appointment A for P at C at <appointment> on <booked at>
  When the reminder worker runs at <run at>, its first run since A was booked
  Then A's 24-hour reminder is <outcome>

  Examples:
    | appointment      | booked at        | run at           | outcome  |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-11 10:29 | not sent |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-11 10:30 | sent     |
    | 2031-03-12 10:30 | 2031-03-11 10:30 | 2031-03-11 10:30 | sent     |
    | 2031-03-12 10:30 | 2031-03-11 10:31 | 2031-03-11 10:31 | not sent |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-12 07:59 | sent     |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-12 08:00 | not sent |
    | 2031-03-12 07:30 | 2031-03-01 09:00 | 2031-03-12 07:29 | sent     |
    | 2031-03-12 07:30 | 2031-03-01 09:00 | 2031-03-12 07:30 | not sent |

Scenario Outline: 24 hours are counted in elapsed time across a clock change
  Given clinic L in time zone Europe/Lisbon with reminders switched on
  And a receptionist booked appointment A for P at L at 2031-03-30 10:30 on 2031-03-01 09:00
  When the reminder worker runs at <run at>, its first run since A was booked
  Then A's 24-hour reminder is <outcome>

  Examples:
    | run at           | outcome  |
    | 2031-03-29 09:29 | not sent |
    | 2031-03-29 09:30 | sent     |

Scenario: a later run does not send the reminder again
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder was sent at 2031-03-11 10:30
  When it is 2031-03-11 10:45 at C
  Then one SMS to N has been sent in all

Scenario: a reminder the provider did not answer is not tried again
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And the provider does not answer for N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-11 10:45 at C
  Then the provider has been asked once to send to N

Scenario: a reminder whose connection was refused goes out on the next run
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And the provider refuses the connection at 2031-03-11 10:30
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-11 10:31 at C
  Then one SMS to N has been sent

Scenario: a clinic with reminders switched off sends none
  Given clinic C in time zone UTC+02:00 with reminders switched off
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-11 10:30 at C
  Then no SMS to N has been sent
```

Black-box: a booked patient is reminded 24 hours before.

Constraints:

- The "reminder claimed" event is stored before the provider is called,
  and the provider's answer is stored as an event of its own after it.
- Postgres refuses a second claim for the same reminder, so two runs
  that overlap during a deploy cannot both send it.
- The run reads the clock once per pass and hands that instant to every
  decision it makes (time-in-tests#clock-in-coordination-only).
- The run reads appointments, patients and clinics only through
  functions their owners expose.

Depends on: Run the reminder worker beside the web app; Keep
appointment times on the clinic's clock; Hand a text to the Europe
provider and learn what became of it.

Notes: The "booked at" and "run at" rows are proven in unit tests of
`reminders.due`. Rows where "booked at" equals "run at" are bookings
made less than 24 hours ahead or exactly 24 hours ahead.

### Remind a patient at 08:00 on the day

Slice 2.

As a clinic owner, I need each patient sent an SMS at 08:00 on the day
of their appointment, in the clinic's local time, so that fewer patients
miss their appointment.

Out of scope: moves and cancellations.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N

Scenario Outline: the 08:00 reminder goes out once, inside its window
  Given a receptionist booked appointment A for P at C at <appointment> on <booked at>
  When the reminder worker runs at <run at>, its first run since A was booked
  Then A's 08:00 reminder is <outcome>

  Examples:
    | appointment      | booked at        | run at           | outcome  |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-12 07:59 | not sent |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-12 08:00 | sent     |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-12 10:29 | sent     |
    | 2031-03-12 10:30 | 2031-03-01 09:00 | 2031-03-12 10:30 | not sent |
    | 2031-03-12 10:30 | 2031-03-12 07:59 | 2031-03-12 08:00 | sent     |
    | 2031-03-12 10:30 | 2031-03-12 08:00 | 2031-03-12 08:00 | not sent |
    | 2031-03-12 08:00 | 2031-03-01 09:00 | 2031-03-12 08:00 | not sent |
    | 2031-03-12 07:30 | 2031-03-01 09:00 | 2031-03-12 08:00 | not sent |

Scenario: a patient booked well ahead gets both reminders
  Given a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-12 08:00 at C
  Then two SMS to N have been sent in all
```

Black-box: a patient booked well ahead gets both reminders.

Depends on: Remind a patient 24 hours before their appointment.

Notes: The outline rows are proven in unit tests of `reminders.due`,
with clinic zones east and west of UTC (utc-computation#test-east-and-west).

### Keep reminders true to moved and cancelled appointments

Slice 3.

As a clinic owner, I need reminders to follow each appointment's
current time, including when staff move many at once, so that no patient
comes at a time that is no longer theirs.

Out of scope: telling a patient by SMS that their appointment moved or
was cancelled; staff tell them (t72).

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N

Scenario: a moved appointment is not reminded at its old time
  Given a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And a receptionist has moved A to 2031-03-14 10:30
  When it is 2031-03-11 10:30 at C
  Then no SMS to N has been sent

Scenario: an appointment moved after its reminder went out is reminded of its new time
  Given a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder was sent at 2031-03-11 10:30
  And a receptionist moved A to 2031-03-14 15:00 on 2031-03-11 11:00
  When it is 2031-03-13 15:00 at C
  Then two SMS to N have been sent in all
  And the second holds "2031-03-14 at 15:00"

Scenario Outline: a move that leaves less than 24 hours gets only the 08:00 reminder
  Given a receptionist booked appointment A for P at C at 2031-03-20 10:30 on 2031-03-01 09:00
  And a receptionist moved A to 2031-03-12 11:00 on <moved at>
  When the reminder worker runs at <run at>, its first run since A was moved
  Then A's <kind> reminder for 2031-03-12 11:00 is <outcome>

  Examples:
    | moved at         | run at           | kind    | outcome  |
    | 2031-03-11 10:59 | 2031-03-11 11:00 | 24-hour | sent     |
    | 2031-03-11 11:01 | 2031-03-11 11:01 | 24-hour | not sent |
    | 2031-03-11 11:01 | 2031-03-12 08:00 | 08:00   | sent     |
    | 2031-03-12 08:30 | 2031-03-12 08:30 | 08:00   | not sent |

Scenario: a cancelled appointment is not reminded
  Given a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And a receptionist has cancelled A
  When it is 2031-03-12 08:00 at C
  Then no SMS to N has been sent

Scenario: appointments moved together are each reminded of their new time
  Given patient P2 with mobile number N2
  And a receptionist has booked appointment A1 for P at C at 2031-03-12 10:30
  And a receptionist has booked appointment A2 for P2 at C at 2031-03-12 11:30
  And staff have moved A1 and A2 together, to 2031-03-19 10:30 and 2031-03-19 11:30
  When it is 2031-03-18 11:30 at C
  Then one SMS to N has been sent in all
  And one SMS to N2 has been sent in all
```

Black-box: a moved appointment is not reminded at its old time;
appointments moved together are each reminded of their new time.

Constraints:

- Every move, single or bulk, stores an "appointment moved" event with
  the moment of the move, and a bulk move stores all its events in one
  write.

Depends on: Remind a patient at 08:00 on the day.

Notes: Booking's contract gives the moment each appointment got its
current start, the later of when it was booked and its last "appointment
moved" event. The outline rows are proven in unit tests of
`reminders.due`.

### Show clinic staff which reminders failed

Slice 4.

As a clinic receptionist, I need to see which of my clinic's patients'
reminders failed, so that I can phone them and correct their number.

Out of scope: sending again after a correction; the manager page.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N

Scenario Outline: staff see a reminder that did not go out, with its reason
  Given <provider behaviour> for N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of C opens C's failed reminders list
  Then the list shows A's 24-hour reminder with reason "<reason>"

  Examples:
    | provider behaviour             | reason                   |
    | the provider rejects           | number rejected          |
    | the provider does not answer   | not known whether sent   |

Scenario: staff see a patient who has no mobile number
  Given patient P2 with no mobile number
  And a receptionist has booked appointment A for P2 at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of C opens C's failed reminders list
  Then the list shows A's 24-hour reminder with reason "no mobile number"

Scenario Outline: a failed reminder stays listed until its appointment's time
  Given the provider rejects N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of C opens C's failed reminders list at <opened at>
  Then the list shows <shown>

  Examples:
    | opened at        | shown                     |
    | 2031-03-12 10:29 | A's 24-hour reminder      |
    | 2031-03-12 10:30 | nothing                   |

Scenario: staff of another clinic do not see it
  Given clinic D with reminders switched on
  And the provider rejects N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder has fallen due
  When a staff member of D opens D's failed reminders list
  Then the list is empty
```

Black-box: the "number rejected" row; staff of another clinic do not
see it.

Constraints:

- A not-known reminder is never shown as sent anywhere a staff member
  can see it (t66).

Depends on: Remind a patient 24 hours before their appointment.

Notes: The list lives on the clinic's admin page (t22) and reads the
reminder status table only through `reminders`.

### Tell managers whether reminders are going out

Slice 5.

As a manager on our staff, I need each clinic's reminders counted per
day, so that I can see when a region or a clinic is failing.

Out of scope: alerting; switching providers.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on

Scenario: a manager sees each clinic's reminders for the day
  Given patient P1 with mobile number N1
  And patient P2 with mobile number N2
  And the provider does not answer for N2
  And appointment A1 for P1 at C at 2031-03-12 10:30
  And appointment A2 for P2 at C at 2031-03-12 11:30
  And A1's 24-hour reminder has fallen due
  And A2's 24-hour reminder has fallen due
  When a manager opens the reminders page
  Then C's row for 2031-03-11 shows due 2, sent 1, failed 0, not known 1

Scenario: reminders that fell due while the worker was stopped show as not sent
  Given patient P with mobile number N
  And appointment A for P at C at 2031-03-12 10:30
  And A's 24-hour reminder fell due while the reminder worker was stopped
  When a manager opens the reminders page
  Then C's row for 2031-03-11 shows due 1, sent 0, failed 0, not known 0, not sent 1

Scenario Outline: a reminder counts on the clinic's local day
  Given patient P with mobile number N
  And appointment A for P at C at <appointment>
  And A's 24-hour reminder has been sent
  When a manager opens the reminders page
  Then C's row for <day> shows sent 1

  Examples:
    | appointment      | day        |
    | 2031-03-12 00:30 | 2031-03-11 |
    | 2031-03-12 23:30 | 2031-03-11 |

Scenario: clinic staff cannot open the reminders page
  Given a staff member of C
  When the staff member opens the reminders page
  Then the page is refused
```

- The reminders page shows when the last reminder run finished.

Black-box: none beyond the epic's pair for this boundary.

Depends on: Remind a patient 24 hours before their appointment.

Notes: "Due" counts from booking's appointments for clinics switched on,
not from claims. The local-day rows are proven in unit tests, east and
west of UTC.

### Alert the on-call developer when a provider is failing

Slice 6.

As the on-call developer, I need an email when one provider fails most
of a run's sends, so that I can switch that region before many patients
miss their reminder.

Out of scope: alerting on a stopped worker, which slice 0's check-in
covers.

Acceptance:

```gherkin
Scenario Outline: a run alerts when more than half of at least 5 sends to one provider fail
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And a reminder run sends <sends> reminders through the Europe provider
  And <failed> of them are rejected or not known whether sent
  When the run finishes
  Then the error tracker has received <alerts> alert naming "Europe provider"

  Examples:
    | sends | failed | alerts |
    | 5     | 3      | one    |
    | 5     | 2      | no     |
    | 4     | 4      | no     |
    | 6     | 3      | no     |
    | 6     | 4      | one    |
```

Black-box: the row with 5 sends and 3 failed.

Depends on: Remind a patient 24 hours before their appointment.

Notes: The error tracker emails the on-call developer for each alert
(t82).

### Send a reminder again once staff correct a rejected number

Slice 7.

As a clinic receptionist, I need a reminder that went to a rejected
number sent to the corrected number, so that the patient still gets it.

Out of scope: sending again after an answer of not known whether sent.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30

Scenario Outline: a corrected number gets the reminder while it is still due
  Given the provider rejects N
  And A's 24-hour reminder was rejected at 2031-03-11 10:30
  When a staff member changes P's mobile number to M at <changed at>
  Then <sms> SMS to M has been sent by the next reminder run

  Examples:
    | changed at       | sms |
    | 2031-03-12 07:58 | one |
    | 2031-03-12 08:00 | no  |

Scenario: a reminder sent to a corrected number leaves the failed list
  Given the provider rejects N
  And A's 24-hour reminder was rejected at 2031-03-11 10:30
  And a staff member changed P's mobile number to M at 2031-03-11 12:00
  When a staff member of C opens C's failed reminders list at 2031-03-11 12:05
  Then the list is empty

Scenario: a reminder not known to be sent is not sent to a new number
  Given the provider does not answer for N
  And A's 24-hour reminder was not known whether sent at 2031-03-11 10:30
  When a staff member changes P's mobile number to M at 2031-03-11 12:00
  Then no SMS to M has been sent by 2031-03-11 12:05
```

Black-box: none.

Constraints:

- Numbers are compared in E.164 form, so a number written another way is
  the same number.

Depends on: Show clinic staff which reminders failed.

### Send each reminder through its region's provider

Slice 8.

As a clinic owner, I need each patient's reminder sent through the
provider for their number's region, so that patients outside Europe are
reminded too.

Out of scope: staff changing the routing.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And the Europe list holds country code "+351"

Scenario: a European number goes through the Europe provider
  Given patient P with mobile number "+351 912 000 001"
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30
  When it is 2031-03-11 10:30 at C
  Then the Europe provider has sent one SMS to "+351 912 000 001"

Scenario: a number from outside the Europe list goes through the rest-of-world provider
  Given patient Q with mobile number R, whose country code is not on the Europe list
  And a receptionist has booked appointment A for Q at C at 2031-03-12 10:30
  When it is 2031-03-11 10:30 at C
  Then the rest-of-world provider has sent one SMS to R
```

Black-box: a number from outside the Europe list goes through the
rest-of-world provider.

Constraints:

- The rest-of-world adapter gives the same four answers, under the same
  conditions, as the Europe adapter.

Depends on: Remind a patient 24 hours before their appointment.

Notes: The shared compliance suite and the rest-of-world contract tests
land here (epic, Contract and compliance).

### Let our staff change where each number's reminders are sent

Slice 9.

As one of our own staff, I need to change which provider serves a
region and which country codes count as Europe, so that I can move
reminders off a failing provider.

Out of scope: clinics changing routing.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number "+351 912 000 001"
  And the Europe list holds country code "+351"
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30

Scenario: a switched region's next reminder goes through the other provider
  Given one of our staff has set the Europe region to the rest-of-world provider
  When it is 2031-03-11 10:30 at C
  Then the rest-of-world provider has sent one SMS to "+351 912 000 001"

Scenario: a code removed from the Europe list goes through the rest-of-world provider
  Given one of our staff has removed "+351" from the Europe list
  When it is 2031-03-11 10:30 at C
  Then the rest-of-world provider has sent one SMS to "+351 912 000 001"

Scenario: clinic staff cannot change the routing
  Given a staff member of C
  When the staff member opens the routing settings
  Then the page is refused
```

Black-box: a switched region's next reminder goes through the other
provider.

Depends on: Send each reminder through its region's provider.

### Stop reminders for a patient who asks

Slice 10.

As a clinic receptionist, I need to mark a patient "no SMS reminders",
so that a patient who asked to stop gets none.

Out of scope: patients opting out by replying to an SMS.

Acceptance:

```gherkin
Background:
  Given clinic C in time zone UTC+02:00 with reminders switched on
  And patient P with mobile number N
  And a receptionist has booked appointment A for P at C at 2031-03-12 10:30

Scenario: a patient marked "no SMS reminders" is not reminded
  Given a receptionist has ticked "no SMS reminders" on P's record
  When it is 2031-03-12 08:00 at C
  Then no SMS to N has been sent

Scenario: a patient unmarked before a reminder is reminded again
  Given a receptionist ticked "no SMS reminders" on P's record on 2031-03-05
  And a receptionist unticked it on 2031-03-10
  When it is 2031-03-11 10:30 at C
  Then one SMS to N has been sent

Scenario: an opted-out patient's reminders are not counted as due
  Given a receptionist has ticked "no SMS reminders" on P's record
  And A's 24-hour reminder time has passed
  When a manager opens the reminders page
  Then C's row for 2031-03-11 shows due 0
```

Black-box: a patient marked "no SMS reminders" is not reminded.

Constraints:

- Adding the field to the patient record migrates existing patients
  with it unticked.

Depends on: Tell managers whether reminders are going out.

---

## Dependencies

- Run the reminder worker beside the web app; Keep appointment times on
  the clinic's clock; Hand a text to the Europe provider and learn what
  became of it: no dependencies, can run in parallel.
- Remind a patient 24 hours before their appointment: after all three
  above.
- Remind a patient at 08:00 on the day → Keep reminders true to moved
  and cancelled appointments: in series after the 24-hour reminder.
- Show clinic staff which reminders failed; Tell managers whether
  reminders are going out; Alert the on-call developer when a provider
  is failing: each after the 24-hour reminder. They read the reminder
  status and do not edit `reminders.due`, so they can run in parallel
  with each other and with the 08:00 and move stories.
- Send a reminder again once staff correct a rejected number: after Show
  clinic staff which reminders failed, and in series with the other
  stories that edit `reminders.due`.
- Send each reminder through its region's provider → Let our staff
  change where each number's reminders are sent: in series.
- Stop reminders for a patient who asks: after Tell managers whether
  reminders are going out.
- Stories that edit `reminders.due` (24-hour, 08:00, moves, corrected
  number, routing, opt-out) land one at a time.
- The pilot switch-on for the two Lisbon clinics waits for the staff
  list, the manager page and the alert (t103).
