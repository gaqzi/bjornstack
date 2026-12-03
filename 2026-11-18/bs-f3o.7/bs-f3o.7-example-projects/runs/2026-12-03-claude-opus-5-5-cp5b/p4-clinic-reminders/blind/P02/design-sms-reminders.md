# SMS appointment reminders

Design and stories for SMS reminders in the clinic booking app (Python,
Django, Postgres, one web process on a PaaS). Thread numbers (t1, t2, …)
refer to the definition session; each decision below names its source:
a strategy step cited as `<strategy>#<id>`, the owner's answer by thread,
or the first prompt's words in quotes.

---

## Epic

As a clinic owner, I need patients reminded by SMS before their
appointments, so that fewer booked slots go unused. (t1)

What is true after it ships (t2): every patient at a clinic with
reminders switched on gets one SMS 24 hours before and one at 08:00
clinic-local time on the day, each exactly once and matching the current
booking, and managers can see per clinic how many were due, sent and
failed each day.

### Out of scope

- Patients replying to the SMS (to confirm, cancel or rebook).
- Channels other than SMS: no email, push or voice.
- Reminders for anything except booked appointments: no recalls,
  follow-ups or marketing.
- Fixing two receptionists booking the same slot; reminders follow
  whatever booking the system holds.
- An SMS telling the patient their appointment was moved or cancelled;
  reception tells patients as today (t68).
- Providers' delivery reports; "sent" means the provider accepted the
  SMS (t77).

### Glossary

- **Clinic time**: the local date and time in the clinic's own zone,
  which is set on the clinic (t74).
- **Pass**: one run of the reminder worker; it runs every minute (t20).
- **24-hour reminder**: kind `day_before`, due 24 elapsed hours before the
  start (t42).
- **Morning reminder**: kind `morning_of`, due at 08:00 clinic time on
  the appointment's day.
- **The same reminder**: the same appointment, the same kind and the same
  start time (t67).
- **Routing table**: country calling code → provider, plus an optional
  default, edited by the team running the app in Django admin (t61).
- **Your team / the operator**: the people running the app, who use
  Django admin (t61).

### Assumptions about the codebase

The owner could not share the code (t3). These facts shape the stories
and are unverified; an implementer checks each one first.

- A1. An existing Django app (called "the booking code" here) holds
  Clinic, Patient and Appointment. An appointment has a clinic, a
  patient, a start, and a way to mark it cancelled. Stories S1b, S2 and
  S4–S6 rest on this.
- A2. Patient has one phone number field. Some numbers have no country
  code (t81). Stories S1a, S1b and S4 rest on this.
- A3. Appointment starts are stored as UTC instants today (t75, owner's
  answer), and receptionists book in clinic time. Story S-A rests on this.
- A4. The booking code records when an appointment got its current start
  (booked or last moved). t69 needs this. If it does not, S1b adds it.
- A5. Staff move appointments, singly or in bulk, through the booking
  code. Nothing in this feature hooks into the move itself (t35). Stories
  S1b and S2 rest on this.
- A6. Managers and receptionists are tied to one or more clinics
  (t18, t102, owner's answers). The clinic has an admin page where staff
  work (t15, owner's answer). Stories S4 and S5 rest on this.
- A7. The receptionist pages are Django views that a test can drive over
  HTTP. The epic's verification rests on this.

### Open decisions for the user

- O1. **Launch languages and their texts** (t72): which languages ship,
  and the one fixed text for each. Each text carries the clinic's name,
  the appointment's date and time, and the clinic's phone number (t14,
  t90). S1b's mechanism is built without the decision. But a clinic's
  switch cannot be turned on until its language has a text, so no clinic
  goes live on S1b until O1 is answered. Affects S1b and S2.

---

### Verification (epic acceptance)

**Entry points.** The tests drive two boundaries
(testing__black-box-integration#one-happy-one-unhappy, t12):

1. **Sending reminders.** Receptionists book, move and cancel through
   the existing receptionist pages over HTTP (A7). Time then passes for
   the reminder worker. The test observes the SMS requests received by
   the stubbed providers.
2. **Managers' reminder report.** A manager opens the report page over
   HTTP. The test observes the page.

**Stubs.** Django, Postgres and the reminder worker run for real, and
both SMS providers are stubbed at their HTTP boundary
(testing__black-box-integration#real-inside-stub-outside, t5). Each stub
is a local HTTP server started by the test. It records every request
and can accept, reject the number, give no answer, refuse the
connection, rate-limit, or refuse credentials.

**Time** (t8, t9, t99):
- The black-box tests control the clock. It is passed into the worker
  where the test builds it (time-in-tests#controlled-clock-as-collaborator).
- "When it is T clinic time" means the worker has made one pass a minute
  up to and including T, unless a Given says no pass ran after some
  time.
- The decisions about whether a reminder is due take "now" as data, and
  unit tests check them with no clock (time-in-tests#how-tests-get-times).
- Test dates sit in 2031, far from any run date
  (time-in-tests#fixed-times-far-from-boundaries).
- No setting in the shipped app replaces the clock.
- The suite runs twice: once with the machine's zone east of UTC and
  once west of it (utc-computation#run-tests-in-other-zones).
- Each computation that turns a time into a date or time of day has
  unit cases east and west of the clinic's zone
  (utc-computation#test-east-and-west).

**Languages and harness:**
- The tests that drive the entry point are Python, because "written in
  Python with Django" (t4).
- Unit tests are Python, under pytest with pytest-django (t10, the
  session's pick).
- The rules deciding what is sent, when and through which provider are
  proven in unit tests, not through the entry point (testing#push-tests-down,
  testing#layer-by-what-you-verify, t11). This covers due times, late
  windows, routing, reading numbers, classifying answers and report
  counts.

**Contract and compliance** (t6, t7):
- Each provider gets consumer contract tests of only the requests and
  answers our adapter uses: send, accepted, number rejected, rate
  limited, credentials refused and server error
  (testing__contract#identify-what-you-use, testing__contract#tests-against-stub).
- Both provider adapters pass one shared compliance suite for the
  `sms` sender interface (compliance-test-suites#two-implementations-one-contract).
  The suite iterates the declared edge cases, such as numbers with and
  without a country code (compliance-test-suites#declared-edge-cases).

**What each actor does with each output next** (t14–t16):
- **The reminder SMS.** The patient reads the clinic name, local date
  and time, and the clinic's phone number, and phones if they can't
  come.
- **A failed reminder.** Staff see it in the list on the clinic's admin
  page, with the patient, the appointment and the reason. They call the
  patient and fix the number, and the reminder is retried if it is
  still due.
- **A day's counts.** When "failed" or "not sent" isn't zero, the
  manager opens the list of those reminders for that day.

**Unhappy paths chosen:**
- **Sending:** a moved appointment reminded for its old time. This is a
  wrong result, and bulk moves make it the most frequent case (t17,
  owner's pick of the top two).
- **Report:** exposure of another clinic's counts (t18).

**Happy and unhappy scenarios.** Both happy drafts were approved in t19;
t99 moved their dates to 2031.

```gherkin
Scenario: a booked patient gets the 24-hour reminder
  Given clinic C with reminders switched on
  And patient P with phone number "+33 6 12 34 56 78"
  And a receptionist booked P at C for 2031-03-10 14:00 clinic time
  When it is 2031-03-09 14:00 clinic time
  Then the Europe provider has received one SMS to "+33 6 12 34 56 78"
  And its text holds "14:00"

Scenario: a moved appointment gets no reminder for its old time
  Given clinic C with reminders switched on
  And patient P with phone number "+33 6 12 34 56 78"
  And a receptionist booked P at C for 2031-03-10 14:00 clinic time
  And a receptionist moved that appointment to 2031-03-12 10:00 clinic time
  When it is 2031-03-09 14:00 clinic time
  Then the Europe provider has received no SMS to "+33 6 12 34 56 78"

Scenario: a manager sees the day's reminder counts
  Given clinic C with reminders switched on
  And a reminder at C due on 2031-03-09 that was sent
  And a reminder at C due on 2031-03-09 that failed
  When C's manager opens C's reminder report for 2031-03-09
  Then the report shows due 2
  And the report shows sent 1
  And the report shows failed 1

Scenario: a manager cannot see another clinic's counts
  Given clinic C with reminders switched on
  And clinic D with reminders switched on
  And manager M tied to clinic D only
  When M opens C's reminder report for 2031-03-09
  Then M is refused with status 403
```

Run count: one run each; nothing in these tests is non-deterministic.

---

### Architecture (epic design)

Each line gives the decision, then who decided it.

**Capabilities and names**

| Decision | Source |
|---|---|
| The feature adds a reminders capability | domain-first-packaging#identify-domains (t21) |
| It is named `reminders` | prompt: "SMS reminders for patients", one noun throughout (t22) |
| Sending an SMS through a provider is a capability of its own | domain-first-packaging#identify-domains (t23) |
| It is named `sms`. Candidates: `sms`, `texting`, `messaging`, `outbound_sms`, `phone_messages` | the session's pick, owner deferred (t59 → t82); argued from domain-first-packaging#name-for-domain |
| Choosing the provider for a number belongs to `sms` | the session's pick, owner deferred (t60 → t83) |
| The managers' report belongs to `reminders` | prompt: "Managers can see whether reminders are working" (t24) |
| The staff list of failed reminders belongs to `reminders` | owner, t15 (t25) |
| The function picking due reminders is exported as `reminders.find_due` | domain-first-packaging#exports-extend-package-name (t34) |
| `reminders` and `sms` export only what the worker and the pages call | intentionally-public#default-unexported (t33) |

**Ownership and boundaries**

| Decision | Source |
|---|---|
| Appointments, patients and clinics stay owned by the booking code; `reminders` only reads them | boundary-communication#single-owner (t26) |
| `reminders` reads them only through a query the booking code exports, never its tables | boundary-communication#remove-back-doors (t27) |
| The worker is the coordinating layer that calls booking, `reminders` and `sms`; none imports another | domain-first-packaging#no-sibling-domain-imports (t28) |
| Deciding which reminders are due is a pure function of appointments, recorded reminders and "now" | compute-or-coordinate#logic-apart-from-collaborators (t29) |
| The pass receives its clock, the booking query, the reminder store and the SMS sender fully set up | testing__unit#collaborators-received-set-up (t30) |
| Both providers sit behind one `sms` sender interface | prompt: "We want to be able to switch providers" (t31) |
| Each provider adapter turns HTTP answers into our own outcomes; no provider code is seen above it | failure-identity#translate-at-entry (t32) |
| No shared sending framework beyond that one interface; the app sends no SMS today | earned-abstraction#keep-duplication-under-three; owner, t63 (t86) |
| Region = the number's country calling code, looked up in a routing table edited in Django admin, with a default | owner, t61 |
| A number without a country code is read with the clinic's calling code | owner, t81 |
| Clinics get a calling-code setting, required before the switch can be turned on | owner, t104 |

**Running in the background**

| Decision | Source |
|---|---|
| A second, always-on worker process runs a pass every minute and uses Postgres as its queue | the session's pick, owner deferred (t13 → t20) |
| Reminders are worked out from the appointments' current state on every pass, so a move or cancellation (single or bulk) needs no action when made | the session's pick: bulk moves need no bookkeeping (t35) |

**What happens if a pass stops between acting and recording**

The order is: store the decision, call the provider, store the answer.

| Decision | Source |
|---|---|
| The pass first stores its decision to send a reminder | design-for-replay#act-only-after-stored (t36) |
| It calls the provider only after that decision is stored | design-for-replay#act-only-after-stored (t37) |
| It then stores the provider's answer as a record of its own | design-for-replay#outside-effect-once-per-event (t38) |
| A decision that has a stored answer is not sent again (t39), except as the next row allows | design-for-replay#outside-effect-once-per-event (t39) |
| A decision is tried again only when its last answer was "never reached the provider", "rate limited" or "credentials refused", while still due | owner, t66 (t87) |
| A rejected number, or a missing one, is tried again once the patient's number changes, while still due | owner, t15, t66 (t53) |
| A decision still without an answer when its pass ends is recorded "not confirmed" and never sent again | owner, t65 (t88) |
| Postgres refuses a second send decision for the same appointment, kind and start, so two passes at once send once | owner, t67 (t85) |
| A provider call with no answer within 10 seconds counts as a timeout | the session's pick: well inside a one-minute pass (t89) |
| A timeout is never resent, because neither provider deduplicates by reference | owner, t64, t65 |

There is no input from another system to acknowledge: appointments are
the app's own data, and delivery reports are not used (t77). The feature
changes nothing at the providers except sending each SMS (t78).

**Clock and zone**

| Decision | Source |
|---|---|
| The clinic's own zone decides 08:00 | prompt: "at 08:00 on the day of the appointment, in the clinic's local time" (t40) |
| Each clinic has one zone, set on the clinic | owner, t74 |
| An appointment's start is kept as clinic-local date and time plus the zone's name, not a UTC instant | utc-computation#utc-unless-one-zone-matters (t41) |
| Changing that storage is its own structural story, landing before slice 1b | many-more-much-smaller-steps#mixed-structural-behavioral (t49, t96) |
| The 24-hour reminder is due 24 elapsed hours before the start | prompt: "24 hours before their appointment" (t42) |
| A report day is the clinic's local day | utc-computation#utc-unless-one-zone-matters (t43) |
| Every other instant (decided, sent, answered) is kept in UTC | utc-computation#convert-to-utc-on-entry (t44) |

Which zone, and why: each clinic's own zone, because patients and
managers read reminders and report days on the clinic's clock.

**Reminder rules the owner set**

| Decision | Source |
|---|---|
| A reminder whose due time had passed when the appointment was booked or moved is skipped; a booking made less than 24 hours ahead gets only the 08:00 reminder, if 08:00 is still ahead | owner, t69 |
| A skipped reminder is not counted as due | owner, t69 (t92) |
| An overdue 24-hour reminder is still sent until the morning reminder falls due; with no morning reminder, until the appointment starts | owner, t70, t100 |
| An overdue morning reminder is still sent until the appointment starts | owner, t70 |
| No morning reminder for an appointment starting at or before 08:00 | owner, t71 |
| Both kinds use the one text of the clinic's language, which carries the date | owner, t72 (t90) |
| Your team sets each clinic's language in Django admin | the session's pick: same place as the routing table (t91) |
| Staff can mark a patient "no SMS reminders"; such a patient has no reminders due | owner, t73 (t93) |
| When the mark is removed, only reminders falling due afterwards go out; none is sent late for the time it was set | owner, t106 |
| Reminder records are kept as long as the appointment record and removed with it | owner, t80 |

**Provider answers** (approved in t66; outcome names are a shared contract)

| Provider answer | Outcome | Reason shown | Tried again |
|---|---|---|---|
| Accepted | sent | — | — |
| Number rejected | failed | "number rejected" | after the number changes, while still due |
| No answer within 10 seconds, or a server error after the request was sent | failed | "not confirmed" | never (t65) |
| Connection refused (request never reached the provider) | not sent | "never reached the provider" | next pass, while still due |
| Rate limited | not sent | "rate limited" | next pass, while still due |
| Our credentials refused | not sent | "credentials refused" | next pass, while still due; Sentry alert (t95) |
| Patient has no phone number (no provider called) | failed | "no phone number" | after a number is added, while still due |
| No route and no default for the number (no provider called) | failed | "no provider for the number's region" | after a route is added, while still due |
| Late window closed before it went out (no provider called) | not sent | "too late" | never |

**Rollout, flags and signals**

| Decision | Source |
|---|---|
| A clinic's reminders go out only while that clinic's switch is on | prompt: "We roll this out clinic by clinic" (t45) |
| The switch is named `sms_reminders`; true means the clinic's reminders are sent | flag-your-changes#name-and-classify-flag (t46) |
| It is a permanent per-clinic setting, never removed; not a rollout flag, because t2 keeps a per-clinic switch | flag-your-changes#name-and-classify-flag; the session's pick, owner deferred (t76 → t84) |
| It is turned on for one clinic first (the first are the two Lisbon clinics, t62) and widened clinic by clinic | flag-your-changes#activate-progressively (t47) |
| Each slice ships and rolls back on its own | many-more-much-smaller-steps#shared-rollback-fate (t48) |
| The worker logs one structured event per pass and per provider answer | dont-fly-blind#no-failure-signals (t50) |
| The health signal counts reminders due but not sent, not only those sent | dont-fly-blind#vanity-metrics (t51) |
| Sentry alerts when no pass has finished for 5 minutes, or a reminder still has no answer 15 minutes after it was due | owner, t79 |
| The feature's reasoning is kept once, in this file's design | say-it-once#feature-reasoning-in-design-doc (t52) |

**Permissions**

| Decision | Source |
|---|---|
| A manager sees the report only for the clinics they are tied to | owner, t18 (t54) |
| A receptionist sees the failed list only for their own clinics | owner, t102 |
| Opening another clinic's report or list returns status 403 | the session's pick: Django's default for denied permission (t94) |
| The report can be opened for any day from the clinic's switch-on day up to today | owner, t103 |

**First-slice decisions**

| Decision | Source |
|---|---|
| Slice 0 proves the new worker process runs on the PaaS | thin-vertical-slice#needs-slice-zero (t56) |
| The feature is cut by part, each part its own vertical slice | thin-vertical-slice#one-slice-not-split (t57) |
| The 24-hour reminder is slice 1 | prompt: "1. Each patient gets a reminder 24 hours before their appointment" (t58) |
| Slice 1 sends through the Europe provider | owner, t62 |
| Slice 1 is cut by layer, behind the switch while off: 1a `sms` routing and Europe provider, 1b the 24-hour reminder | thin-vertical-slice#one-slice-not-split (t97) |
| Opting a patient out is its own vertical slice | thin-vertical-slice#one-slice-not-split (t98) |

Size reason for the slice-1 cut: about 800 changed lines uncut, against
about 500.

The slices:
- **S0:** slice 0.
- **S-A:** structural.
- **S1a:** horizontal (slice 1a).
- **S1b:** vertical (slice 1b, the walking skeleton's use).
- **S2–S6:** each vertical.

**Shared contracts parallel stories must not collide on**

- **Clinic settings.** Calling code, language and `sms_reminders` are
  fields of the booking code's Clinic, added by S1b's migration. S-A's
  migration lands first, and no other story adds a Clinic migration.
- **Routing table.** Owned by `sms`, created by S1a. S3 adds a provider
  choice and no schema.
- **Reminder records.** Owned by `reminders`, created by S1b. Their
  outcomes and reasons are exactly the table above, and S4 and S5 read
  them by those values.
- **`find_due`.** S1b, S2, S4, S5 and S6 all change it, so they run in
  series.
- **Errors.** Another clinic's page gets 403. A report day outside the
  allowed range gets 404.

---

## Stories

### S0. Keep a reminder worker running beside the web app

Slice 0. A technical outcome for the people who run the app: a worker
process deploys with the app on the PaaS and finishes a pass every
minute, so the later slices have somewhere to send reminders from. It
does no reminder work (thin-vertical-slice#slice-zero-wires-only).

Acceptance:
- The PaaS process definition starts the worker as its own process
  beside the web process, and both are running after a deploy.
- Each finished pass writes one structured log event,
  "reminder pass finished", with the pass's start instant in UTC.
- A pass that raises an error is reported to Sentry, and the next pass
  still starts a minute later.
- Sentry alerts when no pass has finished for 5 minutes.

Black-box: none.

Constraints:
- The worker reads the clock once per pass and passes that instant to
  everything in the pass (time-in-tests#clock-in-coordination-only).
- The clock enters the worker where it is built, and nothing in the
  shipped app reads a test setting to change "now"
  (time-in-tests#controlled-clock-as-collaborator).

Depends on: none.

---

### S-A. Store appointment starts as the clinic's local time

Structural. It changes how appointment starts are stored, from UTC
instants to the clinic's local date and time plus the clinic's zone name
(t41, A3). S1b needs this.

Acceptance:
- Every existing test passes unchanged.
- Every existing appointment shows the same date and time on the
  receptionist pages after the migration as before it.

Constraints:
- The migration converts each stored instant with the zone of its
  appointment's clinic, and its reverse migration restores the instants.
- Booking code turns a local start into an instant only where it needs
  one, in the clinic's zone at that start (utc-computation#compute-in-its-zone).

Depends on: none.

---

### S1a. Send a text through the provider routed for the number's country code

Slice 1a, horizontal: nothing calls it until S1b.

As the team running the app, I need each text sent through the provider
routed for its number's country code, so that each region's texts go
through the provider we chose.

Out of scope: the rest-of-world provider (S3); any reminder (S1b).

Acceptance:

```gherkin
Scenario Outline: a number goes to the provider routed for its country code
  Given the routing table routes "+351" to the Europe provider
  And the routing table's default is <default>
  When a text is sent to <number> for a clinic with calling code "+351"
  Then the Europe provider receives a text to <sent to>

  Examples:
    | default            | number              | sent to         |
    | none               | "+351 912 345 678"  | "+351912345678" |
    | none               | "912 345 678"       | "+351912345678" |
    | the Europe provider | "+1 202 555 0143"  | "+12025550143"  |

Scenario: a number with no route and no default is not sent
  Given the routing table routes "+351" to the Europe provider
  And the routing table has no default
  When a text is sent to "+1 202 555 0143" for a clinic with calling code "+351"
  Then no provider receives a text
  And the outcome is failed with reason "no provider for the number's region"

Scenario Outline: the provider's answer becomes our outcome
  Given a number routed to the Europe provider
  And the Europe provider <answers>
  When a text is sent to that number
  Then the outcome is <outcome> with reason <reason>

  Examples:
    | answers                              | outcome  | reason                       |
    | accepts the text                     | sent     | none                         |
    | rejects the number                   | failed   | "number rejected"            |
    | gives no answer within 10 seconds    | failed   | "not confirmed"              |
    | answers with a server error          | failed   | "not confirmed"              |
    | refuses the connection               | not sent | "never reached the provider" |
    | says we are rate limited             | not sent | "rate limited"               |
    | refuses our credentials              | not sent | "credentials refused"        |
```

- Your team can edit the routing table in Django admin (country calling
  code → provider, and a default). Only providers that exist can be
  chosen.

Black-box: none.

Constraints:
- No provider's response codes or types appear outside its adapter
  (failure-identity#translate-at-entry).
- `sms` imports nothing from the booking code or `reminders`
  (domain-first-packaging#no-sibling-domain-imports).

Notes:
- The contract tests and the compliance suite this story starts are in
  the epic's verification.

Depends on: none.

---

### S1b. Remind a patient by SMS 24 hours before their appointment

Slice 1b, the walking skeleton's use.

As a clinic owner, I need each patient texted 24 hours before their
appointment, so that fewer booked slots go unused.

Out of scope: the 08:00 reminder (S2); the rest-of-world provider (S3);
the staff list and retries (S4); the report (S5); opting out (S6).

Acceptance:

```gherkin
Background:
  Given clinic C "Riverside Clinic" in zone "Europe/Lisbon" with phone number "+351 210 000 000", calling code "+351" and reminders switched on
  And the routing table routes "+33" to the Europe provider
  And patient P with phone number "+33 6 12 34 56 78"

Scenario: the reminder tells the patient where and when
  Given a receptionist booked P at C for 2031-03-10 14:00 clinic time
  When it is 2031-03-09 14:00 clinic time
  Then the Europe provider has received one SMS to "+33 6 12 34 56 78"
  And its text holds "14:00"
  And its text holds "Riverside Clinic"
  And its text holds "+351 210 000 000"
  And its text holds the date 10 March 2031 as C's language writes it

Scenario Outline: the 24-hour reminder goes out once, from its due time until it is too late
  Given a receptionist booked P at C at <booked at> for <start> clinic time
  And no reminder pass ran after <last pass> clinic time
  When it is <now> clinic time
  Then the Europe provider has received <count> 24-hour reminders for that appointment

  Examples:
    | booked at        | start            | last pass        | now              | count |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-09 13:58 | 2031-03-09 13:59 | 0     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-09 13:59 | 2031-03-09 14:00 | 1     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-09 14:04 | 2031-03-09 14:05 | 1     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-09 13:00 | 2031-03-10 07:59 | 1     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-09 13:00 | 2031-03-10 08:00 | 0     |
    | 2031-03-01 09:00 | 2031-03-10 07:30 | 2031-03-09 07:00 | 2031-03-10 07:29 | 1     |
    | 2031-03-01 09:00 | 2031-03-10 07:30 | 2031-03-09 07:00 | 2031-03-10 07:30 | 0     |
    | 2031-03-09 13:59 | 2031-03-10 14:00 | 2031-03-09 13:59 | 2031-03-09 14:00 | 1     |
    | 2031-03-09 14:01 | 2031-03-10 14:00 | 2031-03-09 14:01 | 2031-03-09 14:02 | 0     |
    | 2031-03-01 09:00 | 2031-03-30 14:00 | 2031-03-29 12:58 | 2031-03-29 12:59 | 0     |
    | 2031-03-01 09:00 | 2031-03-30 14:00 | 2031-03-29 12:59 | 2031-03-29 13:00 | 1     |

Scenario: a send that got no answer is not sent again
  Given a receptionist booked P at C for 2031-03-10 14:00 clinic time
  And the Europe provider gave no answer to P's 24-hour reminder at 2031-03-09 14:00 clinic time
  When it is 2031-03-09 14:05 clinic time
  Then the Europe provider has received one SMS to "+33 6 12 34 56 78"

Scenario: a moved appointment is reminded for its new start
  Given a receptionist booked P at C for 2031-03-10 14:00 clinic time
  And a receptionist moved that appointment to 2031-03-12 10:00 clinic time
  When it is 2031-03-11 10:00 clinic time
  Then the Europe provider has received one SMS to "+33 6 12 34 56 78"
  And its text holds "10:00"

Scenario: an appointment moved back after its reminder went out is not reminded again
  Given a receptionist booked P at C for 2031-03-10 14:00 clinic time
  And P's 24-hour reminder for it went out at 2031-03-09 14:00 clinic time
  And at 2031-03-09 14:30 clinic time a receptionist moved that appointment to 2031-03-12 10:00
  And at 2031-03-09 14:40 clinic time a receptionist moved that appointment back to 2031-03-10 14:00
  When it is 2031-03-09 15:00 clinic time
  Then the Europe provider has received one SMS to "+33 6 12 34 56 78"

Scenario: a cancelled appointment gets no reminder
  Given a receptionist booked P at C for 2031-03-10 14:00 clinic time
  And a receptionist cancelled that appointment
  When it is 2031-03-09 14:00 clinic time
  Then the Europe provider has received no SMS to "+33 6 12 34 56 78"

Scenario: a clinic with reminders switched off sends none
  Given clinic D with reminders switched off
  And a receptionist booked P at D for 2031-03-10 14:00 clinic time
  When it is 2031-03-09 14:00 clinic time
  Then the Europe provider has received no SMS to "+33 6 12 34 56 78"
```

- In Django admin your team can set a clinic's calling code, language
  and `sms_reminders`. Turning `sms_reminders` on is refused while the
  calling code is empty, or while the language is empty or has no text.
- Sentry alerts when a reminder still has no answer 15 minutes after it
  was due.

Black-box: the epic's two sending scenarios, which this story makes pass.

Constraints:
- A unique constraint on appointment, kind and start makes a second send
  decision fail, so two passes at once send a reminder once (t85).
- The pass reads each appointment and stores its decision in one
  transaction that holds the appointment's row lock, so a move commits
  either wholly before the decision or wholly after it.
- The pass reads only appointments that start after now and at most 24
  hours after now, so a pass stays small however many appointments are
  moved at once.

Notes:
- The order "store decision, call provider, store answer" and the
  "not confirmed" rule are in the epic's Architecture, under "What
  happens if a pass stops".
- If the booking code doesn't record when an appointment got its current
  start (A4), this story adds it. The "booked at" column needs it.
- No clinic goes live on this story until open decision O1 gives its
  language a text.

Depends on: S0, S-A, S1a.

---

### S2. Remind a patient at 08:00 clinic time on the day of their appointment

Slice 2, vertical.

As a clinic owner, I need each patient texted at 08:00 clinic time on
their appointment's day, so that fewer booked slots go unused.

Out of scope: a different text for this kind; both kinds use the
language's one text (t90).

Acceptance:

```gherkin
Background:
  Given clinic C "Riverside Clinic" in zone "Europe/Lisbon" with calling code "+351" and reminders switched on
  And the routing table routes "+33" to the Europe provider
  And patient P with phone number "+33 6 12 34 56 78"

Scenario Outline: the morning reminder goes out at 08:00 clinic time until the appointment starts
  Given a receptionist booked P at C at <booked at> for <start> clinic time
  And no reminder pass ran after <last pass> clinic time
  When it is <now> clinic time
  Then the Europe provider has received <count> morning reminders for that appointment

  Examples:
    | booked at        | start            | last pass        | now              | count |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-10 07:58 | 2031-03-10 07:59 | 0     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-10 07:59 | 2031-03-10 08:00 | 1     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-10 08:04 | 2031-03-10 08:05 | 1     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-10 07:00 | 2031-03-10 13:59 | 1     |
    | 2031-03-01 09:00 | 2031-03-10 14:00 | 2031-03-10 07:00 | 2031-03-10 14:00 | 0     |
    | 2031-03-01 09:00 | 2031-03-10 08:00 | 2031-03-10 07:59 | 2031-03-10 08:00 | 0     |
    | 2031-03-01 09:00 | 2031-03-10 08:01 | 2031-03-10 07:59 | 2031-03-10 08:00 | 1     |
    | 2031-03-10 07:59 | 2031-03-10 14:00 | 2031-03-10 07:59 | 2031-03-10 08:00 | 1     |
    | 2031-03-10 08:01 | 2031-03-10 14:00 | 2031-03-10 08:01 | 2031-03-10 08:02 | 0     |

Scenario: a booking made less than 24 hours ahead gets only the morning reminder
  Given a receptionist booked P at C at 2031-03-09 18:00 for 2031-03-10 14:00 clinic time
  When it is 2031-03-10 08:00 clinic time
  Then the Europe provider has received one morning reminder for that appointment
  And the Europe provider has received no 24-hour reminder for that appointment

Scenario Outline: 08:00 follows the clinic's own zone
  Given clinic E in zone <zone> with calling code "+351" and reminders switched on
  And a receptionist booked P at E for 2031-03-10 14:00 clinic time
  When it is <now> UTC
  Then the Europe provider has received <count> morning reminders for that appointment

  Examples:
    | zone        | now              | count |
    | "Etc/GMT-2" | 2031-03-10 05:59 | 0     |
    | "Etc/GMT-2" | 2031-03-10 06:00 | 1     |
    | "Etc/GMT+5" | 2031-03-10 12:59 | 0     |
    | "Etc/GMT+5" | 2031-03-10 13:00 | 1     |
```

Black-box: none.

Notes:
- "Etc/GMT-2" is UTC+02:00 and "Etc/GMT+5" is UTC-05:00. Both are
  fixed offsets that point at no place.

Depends on: S1b.

---

### S3. Route each country's reminders through the provider we choose

Slice 3, vertical.

As the team running the app, I need to choose the provider for each
country calling code, so that every patient's reminder goes through a
provider that serves their number.

Out of scope: more than the two providers.

Acceptance:

```gherkin
Background:
  Given clinic C in zone "Europe/Lisbon" with calling code "+351" and reminders switched on
  And patient Q with phone number "+1 202 555 0143"
  And a receptionist booked Q at C for 2031-03-10 14:00 clinic time

Scenario: a number routed to the rest-of-world provider gets its reminder there
  Given the routing table routes "+1" to the rest-of-world provider
  When it is 2031-03-09 14:00 clinic time
  Then the rest-of-world provider has received one SMS to "+1 202 555 0143"
  And the Europe provider has received no SMS to "+1 202 555 0143"

Scenario: a country code with no route of its own goes to the default
  Given the routing table has no route for "+1"
  And the routing table's default is the rest-of-world provider
  When it is 2031-03-09 14:00 clinic time
  Then the rest-of-world provider has received one SMS to "+1 202 555 0143"

Scenario: a changed route takes effect for the next reminder
  Given the routing table routes "+1" to the Europe provider
  And at 2031-03-09 13:00 clinic time your team changed the route for "+1" to the rest-of-world provider in Django admin
  When it is 2031-03-09 14:00 clinic time
  Then the rest-of-world provider has received one SMS to "+1 202 555 0143"
  And the Europe provider has received no SMS to "+1 202 555 0143"
```

- The rest-of-world provider can be chosen for any route, and for the
  default, in Django admin.

Black-box: none.

Notes:
- The rest-of-world adapter gets its own contract tests and passes the
  shared compliance suite (epic verification).

Depends on: S1b.

---

### S4. Show staff which reminders did not go out, and retry when it is safe

Slice 4, vertical.

As a receptionist, I need to see each reminder that did not go out and
why, so that I can reach the patient another way.

Out of scope: notifying staff by email or SMS; the list is only on the
clinic's admin page (t15).

Acceptance:

```gherkin
Background:
  Given clinic C in zone "Europe/Lisbon" with calling code "+351" and reminders switched on
  And the routing table routes "+33" to the Europe provider
  And receptionist R tied to C
  And patient P with phone number "+33 6 12 34 56 78"
  And a receptionist booked P at C for 2031-03-10 14:00 clinic time

Scenario Outline: a reminder that did not go out is listed with its reason
  Given the Europe provider <answers> at 2031-03-09 14:00 clinic time and after
  When R opens C's failed reminders at 2031-03-09 14:05 clinic time
  Then the list shows P's 24-hour reminder for 2031-03-10 14:00 with reason <reason>

  Examples:
    | answers                  | reason                       |
    | rejects the number       | "number rejected"            |
    | gives no answer          | "not confirmed"              |
    | refuses the connection   | "never reached the provider" |
    | says we are rate limited | "rate limited"               |
    | refuses our credentials  | "credentials refused"        |

Scenario Outline: a reminder with nowhere to go is listed with its reason
  Given patient S with phone number <number>
  And a receptionist booked S at C for 2031-03-10 14:00 clinic time
  When R opens C's failed reminders at 2031-03-09 14:05 clinic time
  Then the list shows S's 24-hour reminder for 2031-03-10 14:00 with reason <reason>

  Examples:
    | number            | reason                                |
    | ""                | "no phone number"                     |
    | "+1 202 555 0143" | "no provider for the number's region" |

Scenario: a reminder leaves the list when its appointment starts
  Given the Europe provider rejected the number for P's 24-hour reminder at 2031-03-09 14:00 clinic time
  When R opens C's failed reminders at 2031-03-10 14:00 clinic time
  Then the list does not show P's 24-hour reminder

Scenario Outline: a reminder is tried again only when it is safe
  Given the Europe provider <answered> for P's 24-hour reminder at 2031-03-09 14:00 clinic time
  And the Europe provider accepts texts from 2031-03-09 14:01 clinic time
  When it is 2031-03-09 14:01 clinic time
  Then the Europe provider has accepted <count> SMS to "+33 6 12 34 56 78"

  Examples:
    | answered                     | count |
    | refused the connection       | 1     |
    | said we were rate limited    | 1     |
    | refused our credentials      | 1     |
    | rejected the number          | 0     |
    | gave no answer               | 0     |

Scenario: a rejected number is tried again after staff correct it
  Given the Europe provider rejected "+33 6 12 34 56 78" for P's 24-hour reminder at 2031-03-09 14:00 clinic time
  And at 2031-03-09 15:00 clinic time R changed P's phone number to "+33 6 98 76 54 32"
  When it is 2031-03-09 15:01 clinic time
  Then the Europe provider has accepted one SMS to "+33 6 98 76 54 32"
  And R's list of C's failed reminders does not show P's 24-hour reminder

Scenario: a receptionist cannot see another clinic's failed reminders
  Given clinic D
  And receptionist T tied to clinic D only
  When T opens C's failed reminders
  Then T is refused with status 403
```

- The list orders reminders by appointment start, soonest first.
- A "credentials refused" answer raises a Sentry alert.

Black-box: the "rejects the number" row of the first outline.

Notes:
- The reasons and outcomes are the epic's provider-answer table.
- "Still due" for a retry means inside the late windows of S1b and S2.

Depends on: S2 (both change `find_due`).

---

### S5. Let a manager see each day whether reminders went out

Slice 5, vertical.

As a clinic manager, I need each day's count of reminders due, sent,
failed and not sent for my clinic, so that I notice when patients are
not being reminded.

Out of scope: counts across clinics in one view; exports.

Acceptance:

```gherkin
Background:
  Given clinic C in zone "Europe/Lisbon" with reminders switched on since 2031-03-01
  And manager M tied to C

Scenario Outline: each reminder counts once, on its clinic-local due day
  Given a reminder at C due at <due at> clinic time that <what happened>
  When M opens C's reminder report for 2031-03-09
  Then the report shows due <due>
  And the report shows sent <sent>
  And the report shows failed <failed>
  And the report shows not sent <not sent>

  Examples:
    | due at           | what happened                                 | due | sent | failed | not sent |
    | 2031-03-09 23:59 | was sent                                      | 1   | 1    | 0      | 0        |
    | 2031-03-10 00:00 | was sent                                      | 0   | 0    | 0      | 0        |
    | 2031-03-09 14:00 | had its number rejected                       | 1   | 0    | 1      | 0        |
    | 2031-03-09 14:00 | got no answer                                 | 1   | 0    | 1      | 0        |
    | 2031-03-09 14:00 | never reached the provider                    | 1   | 0    | 0      | 1        |
    | 2031-03-09 14:00 | was dropped as too late                       | 1   | 0    | 0      | 1        |
    | 2031-03-09 14:00 | was skipped because it was booked after it    | 0   | 0    | 0      | 0        |

Scenario: the manager opens the reminders that did not go out that day
  Given patient P
  And P's 24-hour reminder at C due at 2031-03-09 14:00 clinic time had its number rejected
  When M opens C's failed and not-sent reminders for 2031-03-09 from the report
  Then the list shows P's 24-hour reminder with reason "number rejected"

Scenario Outline: the report covers the days since the switch went on
  When M opens C's reminder report for <day> on 2031-03-09
  Then M gets status <status>

  Examples:
    | day        | status |
    | 2031-02-28 | 404    |
    | 2031-03-01 | 200    |
    | 2031-03-09 | 200    |
    | 2031-03-10 | 404    |
```

- When a late window closes on a reminder that never went out, the pass
  records it as not sent with reason "too late".

Black-box: the epic's two report scenarios, which this story makes pass.

Depends on: S4 (the per-day list is S4's list narrowed to one day, t101).

---

### S6. Stop SMS reminders for a patient who does not want them

Slice 6, vertical.

As a receptionist, I need to mark a patient "no SMS reminders", so that
the patient gets no texts they asked not to get.

Out of scope: patients opting out by replying to the SMS.

Acceptance:

```gherkin
Background:
  Given clinic C in zone "Europe/Lisbon" with calling code "+351" and reminders switched on
  And the routing table routes "+33" to the Europe provider
  And patient P with phone number "+33 6 12 34 56 78"
  And a receptionist booked P at C for 2031-03-10 14:00 clinic time

Scenario: a patient marked "no SMS reminders" gets none and none are due
  Given a receptionist marked P "no SMS reminders"
  When it is 2031-03-10 08:00 clinic time
  Then the Europe provider has received no SMS to "+33 6 12 34 56 78"
  And C's reminder report for 2031-03-09 shows due 0

Scenario: a patient whose mark is removed gets the next reminder due
  Given a receptionist marked P "no SMS reminders"
  And at 2031-03-09 20:00 clinic time a receptionist removed P's "no SMS reminders" mark
  When it is 2031-03-10 08:00 clinic time
  Then the Europe provider has received one morning reminder for that appointment
  And the Europe provider has received no 24-hour reminder for that appointment
```

- The mark is set and removed on the patient page that receptionists
  already edit.

Black-box: none.

Notes:
- In the second scenario, the 24-hour reminder fell due while the mark
  was set, so it was never due and is not sent late (t106).

Depends on: S5 (both change `find_due` and the report's count of due).

---

## Dependency summary

| Story | Depends on | Can run in parallel with |
|---|---|---|
| S0 Keep a reminder worker running | — | S-A, S1a |
| S-A Store appointment starts as clinic-local time | — | S0, S1a |
| S1a Send a text through the routed provider | — | S0, S-A |
| S1b 24-hour reminder | S0, S-A, S1a | — |
| S2 08:00 reminder | S1b | S3 |
| S3 Route each country through the chosen provider | S1b | S2, S4, S5, S6 (touches only `sms` and its admin) |
| S4 Staff see failures; safe retries | S2 | S3 |
| S5 Managers' daily report | S4 | S3 |
| S6 Opt a patient out | S5 | S3 |

S1b, S2, S4, S5 and S6 run in series because each changes
`reminders.find_due` or the pass's answer handling. S3 is the only story
that can run beside them.
