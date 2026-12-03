# SMS appointment reminders

Epic first, then the stories (structural stories A and B, slice 0, then S1–S12), then the dependency summary.

Every design choice below says what was decided and who decided it. The thread number (tN) is the one used in the definition session.

- **Rule step**: written `<strategy>#<step>`, the project's strategy step that settles the choice.
- **Owner**: the owner's own answer, written `owner, tN`, quoting their words where they matter.
- **Prompt**: the words of the original request, in quotes.
- **Session's pick**: a builder's choice that doesn't change what anyone can do.
- **Session's pick, owner deferred**: the owner was asked and handed the choice back.

---

## Epic: SMS reminders for patients

As a clinic owner, I need each patient reminded by SMS before their appointment, so that fewer patients miss their appointment. *(owner, t2)*

**Done when** *(owner, t4)*: patients at clinics where it's switched on get an SMS 24 hours before and at 08:00 clinic time on the day, exactly once each, matching their current appointment.

**Out of scope** *(owner, t3)*
- Patients replying to the SMS to confirm, cancel or move their appointment.
- Reminders by any channel other than SMS, such as email or push.
- Clinics writing or editing their own reminder wording.
- Changing how receptionists book slots, including two receptionists racing for the same slot.

All eight items in the request belong to this one epic, with no second feature *(owner, t2)*:
- Items 1 and 2 are the two kinds of reminder.
- Items 3 to 7 are checks on the reminders.
- Item 8 is a design decision, settled under Rollout below.

### Shared vocabulary and contracts

Every story uses these terms. Stories must not redefine them.

- **Clinic-local time.** Every time in a scenario is the clinic's local time unless it carries a `Z`. The test clinics use zone `Europe/Lisbon`, the owner's own example (t68, t84).
- **Switched on.** The clinic's `sms_reminders` flag is true. It can only be true while the clinic's reminder language is set (t96).
- **Kinds of message.**
  - The **24-hour reminder** is due exactly 24 elapsed hours before the start (t76).
  - The **day-of reminder** is due at 08:00 clinic time on the appointment's day (prompt; t77, t116).
  - A **correction** tells the patient their appointment was moved (with the new date and time) or cancelled (t79).
- **Same reminder.** One reminder is one appointment, one kind and one start time (owner, t79a). A moved appointment therefore gets new reminders for its new time.
- **Provider outcomes** (t51). The `sms` send function returns exactly one of:
  - `sent`
  - `number rejected`
  - `outcome unknown` (the provider timed out, or a pass stopped before recording an answer)
  - `not sent` (the provider refused before accepting the message)
- **Failure reasons.** A reminder recorded as failed carries one of these reasons, as text shown to staff (t101, t81, t92, t78):
  - "no number"
  - "number not usable"
  - "number rejected"
  - "outcome unknown"
  - "too late"
- **Region.** The region comes from the number's country calling code (t72). A number typed without a country code is read as a number in the clinic's country (t104). Which countries count as Europe follows the existing confirmation module's list (t117).
- **Events** in the `reminders` app (t27, t38):
  - `reminders.Planned`
  - `reminders.Withdrawn`
  - `reminders.Attempted`, which carries an attempt number
  - `reminders.Sent`
  - `reminders.Failed`, which carries a reason
- **"time passes to X"** (in scenarios): the reminder run's clock moves forward to X, with one pass per minute.
- **"the Europe provider received …" / "the global provider received …"**: the messages captured at that provider's stub.
- **"refuses"**: the provider answers `not sent`.
- **"does not answer"**: the send times out.
- **"rejects"**: the provider answers `number rejected`.

### Verification

**Entry points the black-box tests drive.** Both tests are Python, using pytest-django and Django's test client.
- **Booking.** Receptionists book through the form under `/clinic/<id>/appointments/new/` (owner, t14).
- **Bulk move.** Staff move a doctor's day through the "move doctor's day" form under `/clinic/<id>/doctors/<id>/move/` (owner, t14).
- **The reminder run.** The test builds the run with a clock it controls and drives one pass per minute of controlled time.
  - The controlled clock starts at 00:00 on the day before the first due reminder.
  - The booking pages read the real clock. Appointment dates are in 2031, far from any real run date (time-in-tests#fixed-times-far-from-boundaries).

**What is observed.**
- The messages each provider stub received: who each went to, when, and the text.
- For the failure stories, the reminder's recorded state, read through what `reminders` exports.

**What is stubbed.** The European and global SMS providers are stubbed as HTTP endpoints at each provider's URL. Django, Postgres and the reminder run itself run for real (t10).

```gherkin
Scenario: a booked patient gets each reminder once
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, on 2031-03-01
  When time passes to 15:00 on 2031-03-12
  Then the Europe provider received a 24-hour reminder to "+351912345678" at 14:00 on 2031-03-11
  And the Europe provider received a day-of reminder to "+351912345678" at 08:00 on 2031-03-12
  And no other message to "+351912345678" was sent

Scenario: a bulk-moved appointment is reminded at its new time only
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And doctor D at C
  And a receptionist booked P with D at C for 14:00 on 2031-03-12, on 2031-03-01
  And staff moved D's appointments on 2031-03-12 to 2031-03-14, P's to 10:00, on 2031-03-05
  When time passes to 11:00 on 2031-03-14
  Then the Europe provider received a 24-hour reminder to "+351912345678" at 10:00 on 2031-03-13
  And the Europe provider received a day-of reminder to "+351912345678" at 08:00 on 2031-03-14
  And no other message to "+351912345678" was sent
```

- The happy path was approved by the owner (t18). It was fixed so the booking is made more than 24 hours ahead.
- The unhappy path is the owner's pick (t17a). It ranks top as a wrong result: the patient comes on the wrong day, which is exactly the no-show this feature exists to prevent. Its runner-up, a cancelled appointment still reminded, is a scenario in S6.
- The pair is the feature's whole black-box budget, with one boundary: the staff web pages plus the run (t11, testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy).
  - S1 makes the happy path pass as far as its 24-hour reminder, and S4 completes it.
  - S5 makes the unhappy path pass.
- **What is proven in unit tests.** These run in Python with pytest-django and take literal data with "now" passed in (t9, testing#push-tests-down, testing#layer-by-what-you-verify):
  - due times and what is planned or withdrawn, given the appointments, settings and "now";
  - converting a number to E.164 and deciding its region;
  - choosing the provider;
  - deciding when a correction is owed;
  - grouping the manager counts by day.

  The reminder run is a coordinator, tested with every collaborator replaced by a test double (testing__unit#double-every-collaborator).
- **Time.**
  - The black-box tests control the clock and move it forward, because reminders unfold as time passes (t6, time-in-tests#how-tests-get-times).
  - The controlled clock is passed in where the run is built. No setting in the shipped app overrides "now" (t7, time-in-tests#controlled-clock-as-collaborator).
  - The run reads the clock once per pass (t8, time-in-tests#clock-in-coordination-only).
  - Unit tests pass "now" in as data (t9).
  - Due-time tests use clinics east and west of UTC (t48, utc-computation#test-east-and-west).
  - The test suite runs with the machine's zone set east of UTC and again west of it (t49, utc-computation#run-tests-in-other-zones).
- **Providers.**
  - Each provider adapter has consumer contract tests covering only send, its timeout and its rejected-number response (t12, testing__contract#identify-what-you-use).
  - The global provider's contract tests are also checked against its OpenAPI spec (t63, testing__contract#validate-against-artifact).
  - The European provider has only HTML docs, so its contract tests stand as the living spec (owner, t16).
  - Both adapters pass one shared compliance suite (t13, compliance-test-suites#two-implementations-one-contract).
- **What each actor does with the output next.**
  - **Patient, with a reminder SMS:** reads it and comes in; if they can't make it, phones the clinic (owner, t19).
  - **Staff, with a failed reminder:** see it in the list on the clinic's admin page, phone the patient and correct the number. The reminder is retried only if it is still ahead and was never sent: "a duplicate is worse than a miss" (owner, t20).
  - **Manager, with the counts:** sees due, sent and failed per clinic per day. If many fail, they report it to the owner, who switches that region's provider or switches the clinic off (owner, t21).

### Architecture

**Capabilities and structure**

| # | Decision | Decided by |
|---|---|---|
| t22 | A `reminders` Django app owns the reminders capability. | domain-first-packaging#identify-domains, from "Owners want SMS reminders for patients" |
| t23, t85 | An `sms` app owns sending one SMS through the provider set for the patient's region. It stresses the channel and nothing wider. | domain-first-packaging#identify-domains; the name is the session's pick, owner deferred |
| t24 | Booking stays the existing capability that owns appointments and patients. | prompt: "Receptionists book patients into slots" |
| t25 | Booking, reminders and `sms` never import each other. The booking views and the reminder run coordinate between them. | domain-first-packaging#no-sibling-domain-imports |
| t26 | Each capability is its own top-level Django app. | structure-is-intent#tree-shows-boundaries |
| t27 | Events are named in the past tense without repeating "reminder" (see Shared vocabulary). | domain-first-packaging#exports-extend-package-name |
| t28 | Each app exports only what the views, the run and the staff pages call. | intentionally-public#default-unexported |
| — | No provider client library type appears in what `sms` exports. | domain-first-packaging#wrap-external-at-boundary |

**Logic apart from wiring**

| # | Decision | Decided by |
|---|---|---|
| t29 | Planning is one pure function. It takes the appointments, the clinic settings and "now", and returns which reminders an appointment should have and when each is due. | compute-or-coordinate#logic-apart-from-collaborators |
| t30 | Which provider serves a patient is a pure function of the patient's region and the region-to-provider setting. | compute-or-coordinate#logic-apart-from-collaborators |
| t31 | The run only coordinates. It receives booking's reader, the event store, the provider choice and the clock already built. | testing__unit#collaborators-received-set-up |

**Who owns which data**

| # | Decision | Decided by |
|---|---|---|
| t32 | Booking owns appointments. Reminders reads them only through a function booking exports. | boundary-communication#single-owner |
| t33 | No reminders code queries booking's tables directly. | boundary-communication#remove-back-doors |
| t93 | Booking owns the patient record, including the mobile number and the new opt-out checkbox. Reminders reads it only through booking's exported reader. | boundary-communication#single-owner |
| t34 | Reminders owns what was planned, sent or failed. The staff and manager pages read it only through what reminders exports. | boundary-communication#single-owner |
| t35 | `sms` owns the region-to-provider setting. | boundary-communication#single-owner |
| t36 | Reminders owns the per-clinic switch and the clinic's reminder language. | boundary-communication#single-owner |
| t37 | Each pass reads upcoming appointments from booking and plans or withdraws reminders from what it finds. The runner-up, booking notifying reminders on each change, misses changes made outside the views. | session's pick: catches every way appointments change |
| t103 | Each pass reads the appointments in one transaction, so it sees a bulk move entirely or not at all. | owner, t70: "commits all its moves in one transaction" |

**What happens if a run stops part way** (one pass, in order)

| # | Decision | Decided by |
|---|---|---|
| t38 | Reminders keeps its own table of events, and its current state is built only from them. | design-for-replay#state-only-from-projectors |
| t39 | 1. Store `Planned` before anything sends the reminder. | design-for-replay#act-only-after-stored |
| t40 | 2. Store `Attempted`, with its attempt number, before calling the provider. | design-for-replay#outside-effect-once-per-event |
| t41 | 3. Once the provider answers, store `Sent` or `Failed` with that answer. | design-for-replay#outside-effect-once-per-event |
| t42 | An `Attempted` with nothing after it is never sent again, and counts as failed with reason "outcome unknown". | owner, t20: "never resend unless we know the first one didn't go out" |
| t110 (revises t43) | A unique constraint covers the reminder and its attempt number. A new attempt starts only after a `Failed` that says the message didn't go out (`not sent`, or `number rejected` once the number is fixed). | owner, t20: "retried only if it is still ahead and was never sent" |
| t102 | That constraint, not the dyno count, is what keeps passes running at once from sending the same reminder twice. | session's pick: deploys briefly run two dynos |
| t111 | A reminder is planned only if its due time is still ahead at the first pass that sees the appointment's current start. | owner, t18 and t77: "only if 08:00 is still ahead" |
| t44 | At the providers, the feature changes nothing except sending SMS. Nothing is read back from them; no lookup exists. | prompt: "Reminders go out through the right provider"; owner, t80 |
| — | Neither provider accepts an idempotency key, so the reminder's own `Attempted` record is the guard against repeats. A repeat after a crash is never risked: such a reminder counts as "outcome unknown". | owner, t80; design-for-replay, section "Outside work that cannot be undone" (this section has no id) |

**Clock and zone**

The clinic's zone matters because the prompt reads the day-of reminder against the clinic's clock: "08:00 … in the clinic's local time". Each clinic's zone is stored on the clinic as an IANA name (owner, t68).

| # | Decision | Decided by |
|---|---|---|
| t45 | Due times are computed in UTC, with the clinic's zone as an input to the 08:00 time and the appointment day. | utc-computation#utc-unless-one-zone-matters |
| t46, t87 | An appointment's start is kept as clinic-local date and time plus the clinic's zone name. Today it is a UTC `DateTimeField` (owner, t69), so structural story A changes this and converts the existing rows. | utc-computation#utc-unless-one-zone-matters; many-more-much-smaller-steps#mixed-structural-behavioral |
| t88 | The UTC field stays until every reader has moved to the local fields. | grow-dont-break#grow-then-prune-internal |
| t47 | The run converts "now" to UTC once per pass. | utc-computation#convert-to-utc-on-entry |
| t50 | Staff and manager pages convert times to the clinic's zone as the last step before showing them. | utc-computation#local-time-only-for-people |
| t76 | "24 hours before" means exactly 24 elapsed hours. | owner, t76 |
| t109 | Manager counts put each reminder on the clinic-local day it was due. | owner, t109 |

**Sending, numbers and providers**

| # | Decision | Decided by |
|---|---|---|
| t89 | Structural story B moves the existing confirmation-SMS module (owner, t74) into `sms`, behind one send function that returns the provider outcomes. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t90 | Reminders send through that same function, with no second provider client. | earned-abstraction#search-before-implementing |
| t91 | Each provider is its own adapter behind that function, with no shared base class. | earned-abstraction#keep-duplication-under-three |
| t51 | Each adapter turns its provider's answers into the `sms` outcomes. | failure-identity#translate-at-entry |
| t52 | The run branches on each outcome as a value it compares, never on the message text. | failure-identity#compare-identity-not-text |
| t92 | The run converts each mobile number to E.164 before planning. A number it can't convert is not sent, and is listed for staff. | scrub-on-entry#validate-at-boundary; owner, t81: "put both there" |
| t104 | A number with no country code is read in the clinic's country, which is set on each clinic. | owner, t104 |
| t72 | The region comes from the number's country calling code. | owner, t72 |
| t117 | Which countries count as Europe matches the existing confirmation module's list. The owner will settle the list later. | session's pick, owner deferred |
| t73 | A per-region provider setting in the Django admin takes effect at the next send. | owner, t73 |
| t105 | Booking confirmations follow the same per-region setting. | owner, t105 |
| t77, t116 | No day-of reminder for an appointment starting at or before 08:00. An appointment booked less than 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead. | owner, t77 and t116 |
| t78 | A reminder may go out up to 2 hours late, and only while the appointment hasn't started. Past that it fails with reason "too late". | owner, t78 |
| t107 | After staff fix a rejected number, the reminder is retried only within that same window. | owner, t107 |
| t79 | A moved appointment gets reminders for its new time. A correction is sent only when a reminder for the old situation was already sent. | owner, t79 |
| t106 | A correction is sent only while the old start is still ahead. | owner, t106 |
| t81, t94 | A patient with the opt-out checkbox ticked gets no reminder and no correction. | owner, t81 |
| t121 | The opt-out doesn't stop booking confirmation SMS. | owner, t121 |
| t95 | Each clinic has a reminder-language setting with no default. | session's pick, owner deferred (t82) |
| t96 | `sms_reminders` can't be switched on while the clinic's language is empty. | session's pick, owner deferred (t82) |
| t97 | The 24-hour, day-of and correction texts are kept per language, as data the owner supplies. Each text gives the clinic's name and the local date and time. | session's pick, owner deferred; owner, t82 |

**Staff and managers**

| # | Decision | Decided by |
|---|---|---|
| t101 | The clinic's admin page shows each failed reminder with its reason. | owner, t20 and t81 |
| t108 | An entry stays in that list until its appointment's start has passed. Staff can't dismiss it. | owner, t108 |
| t75 | Roles are Django groups tied to clinics. Staff see only their own clinic's list, and managers only their own clinic's counts. | owner, t75 |
| t83, t100 | The manager page shows per-clinic daily due, sent and failed counts, "last run at", and the number of overdue unsent reminders. | owner, t83 |

**Rollout**

| # | Decision | Decided by |
|---|---|---|
| t53 | Reminders are gated per clinic. | flag-your-changes#decide-what-needs-flag, from "We roll this out clinic by clinic" |
| t54 | The gate is a long-lived targeting flag on the clinic, `sms_reminders`. True means the clinic's patients get reminders. | flag-your-changes#name-and-classify-flag; owner, t21 |
| t55 | It starts off for every clinic. | flag-your-changes#wire-behind-flag-off |
| t56 | It is switched on one clinic at a time, and widened while the manager counts stay healthy. The two Lisbon clinics go first. | flag-your-changes#activate-progressively; owner, t84 |
| t57 | It is kept after full rollout, because switching a clinic off stays a real need. | owner, t21 |
| t84 | No clinic is switched on until S1 to S6 have landed. | owner, t84 |

**Signals**

| # | Decision | Decided by |
|---|---|---|
| t58 | Each pass logs one structured event with the due, sent and failed counts per clinic. | dont-fly-blind#no-failure-signals |
| t98 | Each pass checks in with a Sentry Crons monitor, so a stopped worker alerts the on-call developer. | dont-fly-blind#no-failure-signals; owner, t83: "We use Sentry" |
| t99 | Run errors go to Sentry. | owner, t83 |
| t59 | Manager counts set due against sent and failed, never sent alone. | dont-fly-blind#vanity-metrics |

**Delivery**

| # | Decision | Decided by |
|---|---|---|
| t86 | Background work runs as a Heroku worker dyno, a second Procfile process doing one pass a minute. Heroku Scheduler's 10-minute floor would make 08:00 slip, and a thread in the web dyno dies on each restart. | session's pick, owner deferred (Heroku: owner, t67) |
| t64 | Slice 0 runs the first background job and shows a pass running, doing no reminder work. | thin-vertical-slice#needs-slice-zero, from "The app runs nothing in the background today" |
| t60 | The background runner ships on its own before any reminder logic. | many-more-much-smaller-steps#shared-rollback-fate |
| t61 | Any restructuring of booking or SMS code is its own story, before the behaviour that needs it. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t65 | The feature is cut by part, with each part the prompt names as its own vertical slice. | thin-vertical-slice#one-slice-not-split |
| t112 | The 24-hour part is cut by how much it covers, into S1, S2 and S3. | thin-vertical-slice#one-slice-not-split |
| t113 | Moves and cancellations are cut into parts: S5 (moved), S6 (cancelled) and S7 (the correction message). | thin-vertical-slice#one-slice-not-split; owner, t79 |
| t84 | Slice order: 24-hour reminder, day-of, moves and cancellations, rest-of-world provider, provider switching, staff failure list, manager counts. | owner, t84 |
| t114 | The opt-out is the last slice, after the parts in t84's order. | owner, t84 fixed the order of the prompt's parts |
| t115 | The stories run as one serial chain on the run's code. Only S11 can run in parallel, once S3 lands. | session's pick: they share one write path |
| t62 | The feature's reasoning lives in this file. | say-it-once#feature-reasoning-in-design-doc |

Size reason for t112: the 24-hour part is about 650 changed lines uncut. It handles concurrency (the attempt constraint), so the limit is about 250.

Slice marks:

| Story | Mark |
|---|---|
| Slice 0 | slice 0 |
| A, B | structural |
| S1 | vertical, slice 1, the walking skeleton |
| S2–S12 | vertical |

**Parallel work.**
- Migrations in `reminders` are numbered in story order. S11 adds no migration.
- Constraint and index names, and who creates them, belong to the `reminders` story that first adds the table: S1.

---

## Stories

### A (structural): Keep each appointment's start in the clinic's local time

Changes booking so each appointment's start is kept as clinic-local date and time plus the clinic's zone name, beside the existing UTC field. S1 needs this.

Acceptance:
- Every existing test passes unchanged.
- After the migration, every existing appointment's local start, read in its clinic's zone, is the same instant as its UTC start.
- The booking form and the "move doctor's day" form write the local start and zone along with the UTC start.

Black-box: none.

Constraints:
- The UTC start field stays until every reader has moved to the local fields (t88).

Notes:
- Removing the UTC field is a follow-up for the issue tracker once its last reader has moved.

### B (structural): Send every SMS through the `sms` app

Moves the existing confirmation-SMS module into the `sms` app, behind one send function that returns the provider outcomes. S1 needs this.

Acceptance:
- Every existing test passes unchanged.
- A booking confirmation goes to the same provider and number as before.
- The European and global adapters pass one shared compliance suite.
- Each adapter's contract tests cover send, its timeout and its rejected-number response. The send function returns `sent`, `outcome unknown` and `number rejected` for these.
- The global adapter's contract tests are checked against the provider's OpenAPI spec.

Black-box: none.

Constraints:
- No type from a provider's client library appears in what `sms` exports.

### Slice 0: Run a reminder pass every minute in the background

Technical outcome, for the on-call developer: a worker process runs one pass a minute, so the stories that follow have somewhere to plan and send reminders from. No pass reads appointments or sends anything.

Acceptance:
- The Procfile declares a `worker` process, and the Heroku app runs one worker dyno beside the web dyno.
- Each pass writes one structured log line with its start time in UTC.
- Each pass checks in with a Sentry Crons monitor, and Sentry alerts the on-call developer when a check-in is missed.
- An error raised in a pass is reported to Sentry, and the next pass still runs.

Black-box: none.

Constraints:
- The clock is passed in where the worker builds the run, and nothing in the shipped app overrides it.

### S1: Text a patient 24 hours before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need a patient at a switched-on clinic texted 24 hours before their appointment, so that fewer patients miss their appointment.

Out of scope:
- Numbers not already in international format (S2).
- Sends the provider doesn't accept, and passes that run late (S3).
- The day-of reminder (S4).
- Patients outside Europe (S8).

Acceptance:

```gherkin
Scenario Outline: the 24-hour reminder goes out once when it was still ahead at booking
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at <booked at>
  When time passes to 23:00 on 2031-03-11
  Then the Europe provider received <count> 24-hour reminders to "+351912345678"

  Examples:
    | booked at           | count |
    | 10:00 on 2031-03-01 | 1     |
    | 13:59 on 2031-03-11 | 1     |
    | 14:01 on 2031-03-11 | 0     |

Scenario: the reminder names the clinic and the local time
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  When time passes to 23:00 on 2031-03-11
  Then the Europe provider received a message to "+351912345678" at 14:00 on 2031-03-11
  And that message holds "Alfa" and "14:00"

Scenario: across the change to summer time the reminder comes 24 elapsed hours before
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-30, at 10:00 on 2031-03-01
  When time passes to 23:00 on 2031-03-29
  Then the Europe provider received a 24-hour reminder to "+351912345678" at 13:00 on 2031-03-29

Scenario: a clinic with reminders switched off sends none
  Given clinic D "Beta" with zone Europe/Lisbon and reminders switched off
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at D for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  When time passes to 23:00 on 2031-03-11
  Then no message to "+351912345678" was sent

Scenario: reminders cannot be switched on for a clinic with no language
  Given clinic E "Gama" with no reminder language
  When an owner ticks sms_reminders for E in the Django admin and saves
  Then the save is refused with an error against E's reminder language
  And E's reminders are still switched off
```

- A clinic saved without touching `sms_reminders` has it off.

Black-box: the epic's happy path, as far as its 24-hour reminder.

Constraints:
- The unique constraint on reminder and attempt number lets two passes running at once send a reminder at most once (t110).
- `Planned` is stored before `Attempted`, and `Attempted` before the provider is called (t39, t40).
- Reminders reads appointments and patients only through booking's exported reader (t32, t93).

Depends on: Slice 0, A, B.

Notes:
- The texts for the clinic's language come from the per-language text data (t97). The owner supplies the first languages before the Lisbon clinics are switched on.

### S2: Remind patients whose number was typed without a country code

As a clinic owner, I need reminders to reach patients whose mobile was typed in local format, so that fewer patients miss their appointment.

Out of scope:
- Showing staff a number that can't be used (S10).
- Correcting numbers on the patient record.

Acceptance:

```gherkin
Scenario Outline: a mobile number is read in the clinic's country
  Given clinic C "Alfa" with zone Europe/Lisbon, country PT and reminders switched on
  And patient P whose mobile is "<typed>"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  When time passes to 23:00 on 2031-03-11
  Then P's 24-hour reminder is recorded as <state>

  Examples:
    | typed             | state                                  |
    | 912 345 678       | sent to "+351912345678"                |
    | +351 912 345 678  | sent to "+351912345678"                |
    | 00351 912345678   | sent to "+351912345678"                |
    |                   | failed with reason "no number"         |
    | call her daughter | failed with reason "number not usable" |
```

Black-box: none.

Constraints:
- The number is converted to E.164 where reminders reads it from booking, and planning and sending use only the converted number (t92).

Depends on: S1.

### S3: Send a reminder at most once when sending goes wrong

As a clinic owner, I need a reminder that couldn't go out on time retried only when it surely didn't go out, so that no patient gets the same reminder twice.

Out of scope:
- Showing failures to staff (S10).
- Counting failures for managers (S11).

Acceptance:

```gherkin
Background:
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01

Scenario: a send that timed out is not tried again
  Given the Europe provider does not answer any send
  When time passes to 23:00 on 2031-03-11
  Then the Europe provider was asked once to send to "+351912345678"
  And P's 24-hour reminder is recorded as failed with reason "outcome unknown"

Scenario: a rejected number is not tried again by the run
  Given the Europe provider rejects "+351912345678"
  When time passes to 23:00 on 2031-03-11
  Then the Europe provider was asked once to send to "+351912345678"
  And P's 24-hour reminder is recorded as failed with reason "number rejected"

Scenario Outline: a refused send is tried again for up to 2 hours
  Given the Europe provider refuses every send until <until> on 2031-03-11
  When time passes to 23:00 on 2031-03-11
  Then P's 24-hour reminder is recorded as <state>

  Examples:
    | until | state                           |
    | 15:59 | sent at 15:59 on 2031-03-11     |
    | 16:01 | failed with reason "too late"   |

Scenario Outline: a reminder goes out at most 2 hours late after passes stop
  Given no pass runs from 13:59 until <resume> on 2031-03-11
  When time passes to 23:00 on 2031-03-11
  Then P's 24-hour reminder is recorded as <state>

  Examples:
    | resume | state                           |
    | 15:59  | sent at 15:59 on 2031-03-11     |
    | 16:01  | failed with reason "too late"   |

Scenario: a reminder whose pass stopped mid-send is not sent again
  Given a pass recorded an attempt of P's 24-hour reminder at 14:00 on 2031-03-11 and stopped before any answer was recorded
  When time passes to 23:00 on 2031-03-11
  Then no further send to "+351912345678" was requested
  And P's 24-hour reminder is recorded as failed with reason "outcome unknown"
```

Black-box: none.

Constraints:
- A new attempt takes the next attempt number, and starts only after a `Failed` saying the message didn't go out (t110).

Depends on: S2.

### S4: Text a patient at 08:00 on the day of their appointment

As a clinic owner, I need each patient texted at 08:00 clinic time on the day of their appointment, so that fewer patients miss their appointment.

Out of scope:
- Moved and cancelled appointments (S5, S6).

Acceptance:

```gherkin
Background:
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"

Scenario Outline: the day-of reminder goes out at 08:00 when it is still ahead
  Given a receptionist booked P at C for <start> on 2031-03-12, at <booked at>
  When time passes to 23:00 on 2031-03-12
  Then the Europe provider received <day-of>

  Examples:
    | start | booked at           | day-of                                                                  |
    | 14:00 | 10:00 on 2031-03-01 | a day-of reminder to "+351912345678" at 08:00 on 2031-03-12             |
    | 14:00 | 07:59 on 2031-03-12 | a day-of reminder to "+351912345678" at 08:00 on 2031-03-12             |
    | 14:00 | 08:01 on 2031-03-12 | no day-of reminder to "+351912345678"                                   |
    | 08:01 | 10:00 on 2031-03-01 | a day-of reminder to "+351912345678" at 08:00 on 2031-03-12             |
    | 08:00 | 10:00 on 2031-03-01 | no day-of reminder to "+351912345678"                                   |
    | 07:30 | 10:00 on 2031-03-01 | no day-of reminder to "+351912345678"                                   |

Scenario Outline: a late day-of reminder is not sent once the appointment has started
  Given a receptionist booked P at C for 09:00 on 2031-03-12, at 10:00 on 2031-03-01
  And no pass runs from 07:59 until <resume> on 2031-03-12
  When time passes to 23:00 on 2031-03-12
  Then P's day-of reminder is recorded as <state>

  Examples:
    | resume | state                           |
    | 08:59  | sent at 08:59 on 2031-03-12     |
    | 09:01  | failed with reason "too late"   |
```

Black-box: the epic's happy path, now complete.

Depends on: S3.

### S5: Remind a moved appointment at its new time only

As a clinic owner, I need a moved patient reminded of the new time only, so that the patient comes at the new time.

Out of scope:
- Telling the patient that the appointment moved (S7).

Acceptance:

```gherkin
Background:
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And doctor D at C
  And a receptionist booked P with D at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01

Scenario: a bulk-moved appointment is reminded at its new time only
  Given staff moved D's appointments on 2031-03-12 to 2031-03-14, P's to 10:00, on 2031-03-05
  When time passes to 11:00 on 2031-03-14
  Then the Europe provider received a 24-hour reminder to "+351912345678" at 10:00 on 2031-03-13
  And the Europe provider received a day-of reminder to "+351912345678" at 08:00 on 2031-03-14
  And no other message to "+351912345678" was sent

Scenario: a move after the 24-hour reminder went out gets the new time's reminders
  Given P's 24-hour reminder was sent at 14:00 on 2031-03-11
  And a receptionist moved P's appointment to 16:00 on 2031-03-13, at 15:00 on 2031-03-11
  When time passes to 17:00 on 2031-03-13
  Then the Europe provider received a 24-hour reminder to "+351912345678" at 16:00 on 2031-03-12
  And the Europe provider received a day-of reminder to "+351912345678" at 08:00 on 2031-03-13
  And no day-of reminder to "+351912345678" was sent on 2031-03-12

Scenario Outline: a move to less than 24 hours ahead gets no 24-hour reminder
  Given a receptionist moved P's appointment to 10:00 on 2031-03-12, at <moved at>
  When time passes to 23:00 on 2031-03-12
  Then the Europe provider received <24-hour>
  And the Europe provider received a day-of reminder to "+351912345678" at 08:00 on 2031-03-12

  Examples:
    | moved at            | 24-hour                                                            |
    | 09:59 on 2031-03-11 | a 24-hour reminder to "+351912345678" at 10:00 on 2031-03-11       |
    | 10:01 on 2031-03-11 | no 24-hour reminder to "+351912345678"                             |
```

Black-box: the epic's unhappy path.

Constraints:
- Each pass reads appointments in one transaction, so it never sees part of a bulk move (t103).

Depends on: S4.

Notes:
- How the "move doctor's day" form writes rows is under `/clinic/<id>/doctors/<id>/move/`.

### S6: Send no reminders for a cancelled appointment

As a clinic owner, I need a cancelled appointment's reminders withdrawn, so that the patient doesn't come in for nothing.

Out of scope:
- Telling the patient about the cancellation (S7).

Acceptance:

```gherkin
Scenario Outline: reminders stop once the appointment is cancelled
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  And a receptionist cancelled P's appointment at <cancelled at>
  When time passes to 23:00 on 2031-03-12
  Then the reminders the Europe provider received for P's appointment are <reminders>

  Examples:
    | cancelled at        | reminders                                     |
    | 13:59 on 2031-03-11 | none                                          |
    | 14:01 on 2031-03-11 | the 24-hour reminder at 14:00 on 2031-03-11   |
    | 07:59 on 2031-03-12 | the 24-hour reminder at 14:00 on 2031-03-11   |
    | 08:01 on 2031-03-12 | both reminders                                |
```

Black-box: none.

Depends on: S5.

Notes:
- A cancellation sets the appointment's status field; rows are never deleted (owner, t70).

### S7: Tell a patient who was already reminded that their appointment changed

As a clinic owner, I need a patient who was already reminded of the old time told of the change, so that the patient isn't left with the old time.

Out of scope:
- A correction when no reminder for the old situation went out.

Acceptance:

```gherkin
Background:
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01

Scenario: a moved appointment's patient is told the new time
  Given P's 24-hour reminder was sent at 14:00 on 2031-03-11
  And a receptionist moved P's appointment to 16:00 on 2031-03-13, at 15:00 on 2031-03-11
  When time passes to 15:05 on 2031-03-11
  Then the Europe provider received a correction to "+351912345678" holding "Alfa" and "16:00"

Scenario: a cancelled appointment's patient is told it was cancelled
  Given P's 24-hour reminder was sent at 14:00 on 2031-03-11
  And a receptionist cancelled P's appointment at 15:00 on 2031-03-11
  When time passes to 15:05 on 2031-03-11
  Then the Europe provider received a cancellation correction to "+351912345678" holding "Alfa"

Scenario: no correction when no reminder had gone out
  Given a receptionist moved P's appointment to 16:00 on 2031-03-13, at 10:00 on 2031-03-05
  When time passes to 23:00 on 2031-03-11
  Then no correction to "+351912345678" was sent

Scenario Outline: no correction once the old start has passed
  Given P's day-of reminder was sent at 08:00 on 2031-03-12
  And a receptionist cancelled P's appointment at <cancelled at> on 2031-03-12
  When time passes to 23:00 on 2031-03-12
  Then the Europe provider received <corrections>

  Examples:
    | cancelled at | corrections                                                  |
    | 13:59        | one cancellation correction to "+351912345678"               |
    | 14:01        | no correction to "+351912345678"                             |
```

Black-box: none.

Constraints:
- Each correction goes through the same `Planned`, `Attempted`, `Sent`/`Failed` order and attempt constraint as a reminder, so it is sent at most once (t110).

Depends on: S6.

### S8: Remind patients outside Europe through the global provider

As a clinic owner, I need patients with numbers outside Europe reminded through the global provider, so that they miss fewer appointments too.

Out of scope:
- Changing which provider serves a region (S9).

Acceptance:

```gherkin
Scenario Outline: the provider follows the number's region
  Given clinic C "Alfa" with zone Europe/Lisbon, country PT and reminders switched on
  And patient Q whose mobile is "<mobile>"
  And a receptionist booked Q at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  When time passes to 23:00 on 2031-03-11
  Then the <provider> provider received a 24-hour reminder to "<e164>"

  Examples:
    | mobile           | provider | e164          |
    | +351 912 345 678 | Europe   | +351912345678 |
    | +1 202 555 0143  | global   | +12025550143  |
```

Black-box: none.

Depends on: S7.

Notes:
- Which countries count as Europe follows the list the existing confirmation module uses today (t117).

### S9: Switch a region's provider in the Django admin

As the owner, I need to choose which provider serves each region, so that I can move a region off a failing provider.

Out of scope:
- Adding a third provider.

Acceptance:

```gherkin
Background:
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"

Scenario: reminders follow a region's new provider
  Given a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  And the owner set region Europe to the global provider in the Django admin at 12:00 on 2031-03-11
  When time passes to 23:00 on 2031-03-11
  Then the global provider received a 24-hour reminder to "+351912345678" at 14:00 on 2031-03-11
  And the Europe provider received no message to "+351912345678"

Scenario: a booking confirmation follows the switch too
  Given the owner set region Europe to the global provider in the Django admin
  When a receptionist books P at C for 14:00 on 2031-03-12
  Then the global provider received a booking confirmation to "+351912345678"
```

Black-box: none.

Constraints:
- An attempt already stored keeps the provider it was started with.

Depends on: S8.

### S10: Show staff the reminders that failed, and retry once the number is fixed

As clinic staff, I need to see which reminders failed and why, so that I can phone the patient and fix their number.

Out of scope:
- Dismissing an entry.
- Resending a reminder whose outcome is unknown.

Acceptance:

```gherkin
Background:
  Given clinic C "Alfa" with zone Europe/Lisbon, country PT and reminders switched on

Scenario Outline: a failed reminder is listed with its reason
  Given patient P whose mobile is "<mobile>"
  And the Europe provider <answer>
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  When a staff member of C opens C's admin page at 16:30 on 2031-03-11
  Then the failed-reminders list shows P's 24-hour reminder for 14:00 on 2031-03-12 with "<reason>"

  Examples:
    | mobile            | answer                                 | reason            |
    |                   | accepts every send                     | no number         |
    | call her daughter | accepts every send                     | number not usable |
    | +351 912 345 678  | rejects "+351912345678"                | number rejected   |
    | +351 912 345 678  | does not answer any send               | outcome unknown   |
    | +351 912 345 678  | refuses every send until 16:30         | too late          |

Scenario: staff of another clinic cannot see the list
  Given staff member S of clinic D "Beta" only
  When S opens C's admin page
  Then S is refused

Scenario Outline: an entry stays until its appointment has started
  Given patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  And the Europe provider rejected "+351912345678" for P's 24-hour reminder at 14:00 on 2031-03-11
  When a staff member of C opens C's admin page at <opened at> on 2031-03-12
  Then the failed-reminders list <shows>

  Examples:
    | opened at | shows                            |
    | 13:59     | shows P's 24-hour reminder       |
    | 14:01     | does not show P's 24-hour reminder |

Scenario Outline: a fixed number gets the reminder within 2 hours of its due time
  Given patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  And the Europe provider rejected "+351912345678" for P's 24-hour reminder at 14:00 on 2031-03-11
  And a staff member changed P's mobile to "+351 913 000 111" at <fixed at> on 2031-03-11
  When time passes to 23:00 on 2031-03-11
  Then the Europe provider received <retry>

  Examples:
    | fixed at | retry                                                                 |
    | 15:59    | a 24-hour reminder to "+351913000111" at 15:59 on 2031-03-11          |
    | 16:01    | no message to "+351913000111"                                         |

Scenario: a reminder whose outcome is unknown is not sent again after the number changes
  Given patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  And the Europe provider did not answer P's 24-hour reminder at 14:00 on 2031-03-11
  And a staff member changed P's mobile to "+351 913 000 111" at 14:30 on 2031-03-11
  When time passes to 23:00 on 2031-03-11
  Then no message to "+351913000111" was sent
```

- The failed-reminders list offers no way to dismiss an entry.
- Times in the list are shown in the clinic's zone.

Black-box: none.

Constraints:
- The page reads failures only through what `reminders` exports (t34), and staff are matched to clinics by their Django group (t75).

Depends on: S9.

### S11: Show managers whether reminders are working

As a clinic manager, I need each day's due, sent and failed reminder counts for my clinic, so that I can report a failing provider.

Out of scope:
- Counts across clinics on one page.
- Alerts to managers.

Acceptance:

```gherkin
Scenario: a day's counts for the clinic
  Given clinic C "Alfa" with zone Europe/Lisbon, country PT and reminders switched on
  And three patients with mobiles "+351 912 000 001", "+351 912 000 002" and "" booked at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  When a manager of C opens C's reminder counts at 23:00 on 2031-03-11
  Then the row for 2031-03-11 shows due 3, sent 2 and failed 1

Scenario Outline: a reminder counts on the clinic-local day it was due
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for <start>, at 10:00 on 2031-07-01
  When a manager of C opens C's reminder counts at 23:59 on 2031-07-15
  Then the row for 2031-07-15 shows due 1

  Examples:
    | start               |
    | 00:30 on 2031-07-16 |
    | 23:30 on 2031-07-16 |

Scenario: the page shows when the run last ran and what is overdue
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01
  And no pass has run since 13:58 on 2031-03-11
  When a manager of C opens C's reminder counts at 14:30 on 2031-03-11
  Then the page shows the last run at 13:58 on 2031-03-11
  And the page shows 1 overdue unsent reminder

Scenario: managers of another clinic cannot see the counts
  Given clinic C "Alfa" with zone Europe/Lisbon
  And manager M of clinic D "Beta" only
  When M opens C's reminder counts
  Then M is refused
```

Black-box: none.

Constraints:
- The page reads counts only through what `reminders` exports (t34), and managers are matched to clinics by their Django group (t75).

Depends on: S3. Can run in parallel with S4–S10.

### S12: Let a patient opt out of SMS reminders

As a patient, I need to be able to say no to SMS reminders, so that I'm not texted reminders I didn't want.

Out of scope:
- Patients opting out by replying to an SMS (t3).
- Stopping the booking confirmation SMS (owner, t121).

Acceptance:

```gherkin
Background:
  Given clinic C "Alfa" with zone Europe/Lisbon and reminders switched on
  And patient P whose mobile is "+351 912 345 678"
  And a receptionist booked P at C for 14:00 on 2031-03-12, at 10:00 on 2031-03-01

Scenario: an opted-out patient gets no reminders
  Given a receptionist ticked P's SMS-reminder opt-out on 2031-03-01
  When time passes to 23:00 on 2031-03-12
  Then no reminder to "+351912345678" was sent

Scenario: opting out after the 24-hour reminder stops the day-of reminder
  Given P's 24-hour reminder was sent at 14:00 on 2031-03-11
  And a receptionist ticked P's SMS-reminder opt-out at 15:00 on 2031-03-11
  When time passes to 23:00 on 2031-03-12
  Then no day-of reminder to "+351912345678" was sent

Scenario: an opted-out patient gets no correction
  Given P's 24-hour reminder was sent at 14:00 on 2031-03-11
  And a receptionist ticked P's SMS-reminder opt-out at 15:00 on 2031-03-11
  And a receptionist moved P's appointment to 16:00 on 2031-03-13, at 16:00 on 2031-03-11
  When time passes to 23:59 on 2031-03-11
  Then no correction to "+351912345678" was sent
```

- The patient form shows the SMS-reminder opt-out checkbox to receptionists and staff.

Black-box: none.

Constraints:
- The opt-out lives on booking's patient record, and reminders reads it only through booking's exported reader (t93).

Depends on: S10.

Notes:
- The opt-out stops reminders and corrections only. An opted-out patient still gets the booking confirmation SMS (owner, t121).

---

## Dependency summary

```
Slice 0 ─┐
A ───────┼─> S1 -> S2 -> S3 -> S4 -> S5 -> S6 -> S7 -> S8 -> S9 -> S10 -> S12
B ───────┘                 └─> S11 (parallel with S4–S10)
```

- Slice 0, A and B can run in parallel. They touch different apps: the Procfile and worker, booking, and `sms`.
- S1 to S10 and S12 are serial, because they all change the reminder run's plan-and-send path (t115).
- S11 only reads what `reminders` exports and adds no migration.
- Switch-on gate: no clinic is switched on until S1–S6 have landed (t84). The two Lisbon clinics go first, and need their language texts supplied first (t96, t97).
