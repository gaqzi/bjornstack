# SMS reminders

Thread numbers (tN) refer to the definition session. Each decision says
what was decided and who decided it: the owner's answer, the first
prompt's words, the strategy step cited as `<strategy>#<step>`, or "the
session's pick" for a builder's choice (or "owner deferred" when the
owner handed the question back).

---

## Epic: SMS reminders for patients

As a clinic owner, I need each patient reminded by SMS before their
appointment, so that fewer appointments are missed. (Owner, t2.)

What is true after it ships (owner, t6): patients at the clinics we have
switched on, starting with the two in Lisbon, get a reminder 24 hours
before and at 08:00 local on the day, never twice. Managers can see, per
clinic, how many were due, sent and failed each day.

### Out of scope

- Two-way SMS: patients cannot confirm, cancel or reply through a
  reminder. (Owner, t5.)
- Channels other than SMS, such as email or push. (Owner, t5.)
- Clinic staff editing the reminder wording in the app. (Owner, t5.)
- Reminders for staff or doctors. (Owner, t5.)
- Fixing the double-booking race between receptionists. Reminders follow
  whatever was booked. (Owner, t3.)
- A resend button for failed messages. (Owner, t23.)
- Delivery receipts. A message counts as sent when the provider accepts
  it. (Owner, t93.)
- Changing anything at the providers beyond sending each message, such
  as registering numbers, sender IDs or templates. (Owner, t92.)

### Verification

**Entry point.** The black-box tests drive the app through its staff
pages over HTTP: booking, moving and cancelling appointments, the
patient edit page, the clinic's staff page and the manager's page.
Django admin is used for the clinic switch and the provider settings.
(t7, testing__black-box-integration#enter-through-public-interface.)

**Runs for real.** Postgres and the reminder worker's pass run for real.
(t8, testing__black-box-integration#real-inside-stub-outside.)

**Stubbed.** Both SMS providers. Each provider is replaced by a local
HTTP stub that records every message it receives and answers as the
test tells it to. (t9, testing__black-box-integration#real-inside-stub-outside.
The stub is the session's pick: it is the only boundary we don't own.)

**Observed.** The messages each provider stub has received, the clinic's
failed list on the clinic's staff page, and the manager's page.

**Time.**
- Every decision about when a message is due is unit-tested with "now"
  passed in as data, with no clock. (t16, time-in-tests#how-tests-get-times,
  case 1.)
- The black-box tests control the clock, because a reminder unfolds as
  time passes after booking. (t17, time-in-tests#how-tests-get-times,
  case 3.)
- That clock is passed in where the test builds the worker's pass. No
  setting in the shipped app overrides "now". (t18,
  time-in-tests#controlled-clock-as-collaborator.)
- The pass reads the clock once and hands that instant to every
  decision. (t34, time-in-tests#clock-in-coordination-only.)
- Every time decision is tested with a zone east and a zone west of the
  computation's zone, each at a moment that falls on different dates.
  (t51, utc-computation#test-east-and-west.)
- The whole suite runs twice, with the machine's zone set to UTC+2 and to
  UTC-5. (t52, utc-computation#run-tests-in-other-zones.)
- Black-box data is dated in 2031, far from any run date.
  (time-in-tests#fixed-times-far-from-boundaries.)

**Budget.**
- The feature has one boundary, the staff pages, and so one happy and one
  unhappy black-box scenario. (t10, testing#budget-each-layer;
  testing__black-box-integration#one-happy-one-unhappy.)
- Every rule's cases are proven in unit tests of the function that holds
  the rule, not through the pages. (t19, testing#push-tests-down,
  testing#layer-by-what-you-verify.)
- The kinds of logic proven in unit tests are:
  - when each reminder and notice is due
  - the clinic's local day and 08:00
  - the late window
  - the quiet hours
  - parsing numbers
  - picking a region's provider
  - turning provider answers into outcomes
  - the message text and date format
  - the daily counts
- The rule that a duplicate is worse than a missed reminder (owner, t21)
  is proven in unit tests of the outcome and retry decisions, with an
  edge case for every answer. See the story "Settle every message as sent
  or failed, never sending it twice".

**Contract and compliance tests.**
- Each provider gets consumer-side contract tests that cover only what
  the app sends and reads back. (t11, testing__contract#identify-what-you-use.)
- Those contract tests run against a stub of the provider. (t12,
  testing__contract#tests-against-stub.)
- Both provider adapters pass one shared compliance suite, which is
  written when the second adapter lands. (t13,
  compliance-test-suites#two-implementations-one-contract.)

**Languages and harness.**
- The black-box tests are in Python. (t14, the prompt says "written in
  Python with Django".)
- The unit tests are in Python under pytest with pytest-django. (t15, the
  session's pick: the most widely used Django test tooling.)
- Run count: one run of each test. Every test is deterministic.

**What each actor does with each output next.**
- A patient's reminder: they come, or they call the clinic. The reminder
  carries the clinic's name, the date and time, and the clinic's phone
  number. (Owner, t22.)
- A patient's moved or cancelled notice: they come at the new time, or
  they call the clinic. The notice carries the clinic's name, the new date
  and time (or "cancelled"), and the clinic's phone number. (Owner, t118.)
- A receptionist's failed message: they see it in their clinic's failed
  list with its reason, phone the patient and fix the number on the
  patient's record. Later messages go to the fixed number. There is no
  resend. (Owner, t23.)
- A manager's daily counts: when "failed" is above zero, they open that
  day's failed list for the clinic. (Owner, t24.)

**Happy path** (approved by the owner, t20). It passes in full once "Show
managers each clinic's reminders due, sent and failed" lands. The slice 1b
story makes its provider lines pass.

```gherkin
Scenario: a booked patient is reminded 24 hours before
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678" holding "10:00"
  And the manager's page for Lisbon Baixa on 2031-05-13 shows due 1
  And it shows sent 1
  And it shows failed 0
```

**Unhappy path** (picked by the owner, t21 (a)). A moved appointment is
still reminded at its old time. This is a wrong result, and it is the
hardest failure to undo: the patient comes at the wrong time.

```gherkin
Scenario: a moved appointment is not reminded at its old time
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  And P's appointment moved to 2031-05-15 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"
  And the manager's page for Lisbon Baixa on 2031-05-13 shows due 0
```

### Architecture

**Which capabilities the system owns, and their names**
- Booking, the app's existing code for booking patients into slots, is a
  capability the feature reads from. (t25, the prompt says "Receptionists
  book patients into slots".)
- Reminders is a capability of its own. (t26,
  domain-first-packaging#identify-domains.)
- It is named `reminders`. (t27, the prompt uses "reminder" for one thing
  throughout.)
- Sending a text through a provider is a capability of its own, apart
  from reminders. (t28, domain-first-packaging#identify-domains.)
- It is named `sms`. (t98, the session's pick, owner deferred: it's the
  team's own word, and its exports read cleanly. The other candidates
  were `texting`, `messaging`, `outbound_sms` and `sms_gateway`;
  domain-first-packaging#name-for-domain.)
- Each capability is its own top-level Django app. (t29,
  structure-is-intent#tree-shows-boundaries.)
- The reminder pass is a coordinating module above the capabilities, and
  no capability imports another. (t30,
  domain-first-packaging#no-sibling-domain-imports.)
- That module is named `reminder_run`. (t31, the session's pick: it names
  what it does.)

**Which steps decide on data, apart from the steps that call outside systems**
- Every decision is a pure function of its inputs, kept apart from the
  code that touches the database, the clock or a provider. That covers due
  messages, the late window, quiet hours, region, outcome, wording and
  counts. (t32, compute-or-coordinate#logic-apart-from-collaborators.)
- `reminder_run` is handed its clock, appointment reader, reminder store
  and sender already set up. (t33, testing__unit#collaborators-received-set-up.)

**Which one part owns each piece of shared data**
- Booking is the single owner of appointments. (t35,
  boundary-communication#single-owner.)
- `reminder_run` reads appointments only through a function that booking
  exposes, never through booking's tables. (t36,
  boundary-communication#remove-back-doors.)
- The patient code owns the mobile number and the no-SMS flag. (t37,
  boundary-communication#single-owner.)
- Staff set "no SMS" on the patient's edit page in the app. (t128, t4 says
  it is a flag "that staff set".)
- The clinic code owns the clinic's zone, phone number, country, language
  and reminders switch. (t38, boundary-communication#single-owner.)
- Country and language are new fields. (Owner, t121 and t89; t110.)
- `reminders` owns the reminder and notice records. The counts and the
  failed list read them only through `reminders`. (t39,
  boundary-communication#single-owner.)
- `sms` owns which provider serves which region, and the list of
  "Europe" country codes. (t40, boundary-communication#single-owner.)
- Both are Django admin settings, and a change takes effect on the next
  send. (Owner, t88; t108.)
- Booking stamps each appointment with the instant it got its current
  start, when it is booked and on every move. Booking's function exposes
  the stamp. (t133, the session's pick, owner deferred: one field serves
  both the late-booking rule and the late-move rule. The owner said the
  record keeps no such time today, t130.)
- Appointments that exist before the stamp count as booked long ago. Their
  reminders go out as usual. (t134, the session's pick, owner deferred:
  existing bookings keep getting reminders.)

**Another case of work the code already does**
- Neither provider is called today. Both adapters are new. (Owner, t79.)
- The two adapters share the send interface and nothing more. (t41,
  earned-abstraction#keep-duplication-under-three.)
- A region's provider is chosen by which adapter is handed to the send,
  never by a setting inside one shared sender. (t42,
  earned-abstraction#extract-shared-part.)

**What happens if a pass stops between acting and recording**
- A "reminder" here means each message: a 24-hour reminder, an 08:00
  reminder, or a moved or cancelled notice. Each is identified by its
  appointment, its kind and the appointment start it is about.
- Order of each attempt (design-for-replay#act-only-after-stored):
  1. Store an "attempt started" event naming the message and its attempt
     number. (t104, refines t43.)
  2. Call the provider.
  3. Store the provider's answer as "message sent" or "message failed",
     with the reason. (t44, design-for-replay#outside-effect-once-per-event.)
- Postgres refuses a second "attempt started" event with the same attempt
  number for the same message. Two passes at once therefore cannot both
  send it. (t105, which replaces t45;
  design-for-replay#outside-effect-once-per-event.)
- A pass that stops between the provider call and storing the answer
  leaves an "attempt started" with no answer. The next pass records that
  message as failed with reason "outcome unknown" and never sends it
  again. (t103, owner t84: a duplicate is worse than a missed reminder.)
- The providers' idempotency keys are not relied on. (Owner, t83: unknown,
  so plan as if neither provider takes one.)
- Events are rows in a table in the app's Postgres database. (t46, the
  prompt says "Django and Postgres".)
- The counts and the failed list are read from those events.
- Every pass reads the current appointments instead of keeping a schedule
  of its own, so moves, cancellations and bulk moves need no extra wiring.
  (t47, the session's pick.)
- Notices are sent and recorded the same way as reminders. (t107,
  design-for-replay#outside-effect-once-per-event.)
- The feature reads no input that waits in a system it does not own. The
  provider's answer is the synchronous reply to the send. So no
  acknowledgement, no-copy or loss question arises.

**Which clock and zone decides the date**
- Each clinic's zone decides the date and the 08:00. (t48, owner t1:
  "Each clinic has one time zone, set on the clinic".) Why: patients read
  their appointment and the 08:00 reminder on the clinic's clock.
- Appointment times are kept as local date and time plus the clinic's
  zone name. Each occurrence is converted to UTC when needed. (t49,
  utc-computation#utc-unless-one-zone-matters.)
- Every other instant, the clock included, is UTC from the moment it
  enters the code. (t50, utc-computation#convert-to-utc-on-entry.)
- No time arrives with a source's own offset, so no offset is kept.
- "24 hours before" means the same clock time on the previous day, in the
  clinic's zone. (Owner, t81.)
- A message is sent only up to 2 hours after its time, and never after
  the appointment's start. Otherwise it is recorded as failed with reason
  "missed". (Owner, t82.)
- An appointment booked, or moved, to less than 24 hours ahead gets no
  24-hour reminder. It gets the 08:00 reminder only if 08:00 on the day
  was still ahead when it was booked or moved. (Owner, t82 and t129.)
- Notices are held between 21:00 and 08:00 in the clinic's time and sent
  at 08:00. 21:00 itself is held. (Owner, t119.)
- Dates in messages use Django's locale format for the clinic's language.
  (t125, t89 sets the language on each clinic.)
- Counts and the failed list group each message by the day it was due,
  in the clinic's zone. (Owner, t90.)

**Which failures a caller handles differently, and where each is translated**
- `sms` reports four outcomes, each of which `reminder_run` handles
  differently (failure-identity#give-failure-identity):
  - sent, with the provider's message id
  - `sms.NumberRejected`: the provider refused the number. It is never
    retried, and the reason is "number rejected". (t53, t117.)
  - `sms.Unreachable`: the provider surely sent nothing. Examples are a
    refused connection or a refusal of the request other than the number.
    It is retried on later passes within the 2-hour window, then recorded
    with reason "provider unreachable". (t101, owner t84.)
  - `sms.OutcomeUnknown`: a timeout, or a server error after the request
    reached the provider. It is never retried, and the reason is "outcome
    unknown". (t102, owner t84.)
- A provider call times out after 10 seconds. (The session's pick: short
  enough to keep a pass moving.)
- Each adapter turns its provider's errors into these outcomes and lets
  no provider error past it. (t54, failure-identity#translate-at-entry.)
- Each message's failure is reported on its own, never merged across a
  pass. (t55, failure-identity#split-by-what-caller-acts-on.)
- A mobile number is parsed when a message is sent, with the
  `phonenumbers` library. (t111, the session's pick.)
- A number without "+" is read as a number of the clinic's country.
  (Owner, t122.)
- A number that still can't be parsed is never sent. It is recorded as
  failed with reason "number not valid". (Owner, t122.)
- A patient with "no SMS" set, or with no mobile number, gets no message
  and is not counted as due. (Owner, t4 and t90.)
- The region is the country code of the patient's mobile number. (Owner,
  t87.)

**Which changes ship and roll back on their own**
- Each story ships and rolls back on its own, adding only new tables and
  columns. (t63, many-more-much-smaller-steps#shared-rollback-fate.)
- Any reshaping of existing booking, patient or clinic code that a story
  needs lands first, as a structural story of its own. (t64,
  many-more-much-smaller-steps#mixed-structural-behavioral.)

**What needs a flag, and how it is turned on, widened and removed**
- A per-clinic switch decides whether that clinic's patients are
  messaged. (t56, the prompt says "We roll this out clinic by clinic".)
- It is a rollout flag, removed once every clinic is on. (t57, the prompt
  says "not to everyone at once".)
- It is named `sms_reminders`, and true means messages go out for that
  clinic. (t58, flag-your-changes#name-and-classify-flag.)
- It is off by default. (t59, flag-your-changes#wire-behind-flag-off.)
- Its removal condition is written beside it in the code: remove it when
  every clinic is on. (t62, flag-your-changes#name-and-classify-flag.)
- The removal is its own later change. (flag-your-changes#remove-rollout-flags.)
- Your team sets it per clinic in Django admin. (t60, the session's pick:
  no new page is needed.)
- The clinic's country is set in Django admin as well. (t126, the
  session's pick: same place as the switch.)
- The two Lisbon clinics are switched on first, and others follow as the
  manager's counts stay healthy. (t61, owner t6;
  flag-your-changes#activate-progressively.)
- A clinic can't be switched on while its language has no wording or it
  has no country. (Owner t123; t127.)

**What signal shows each change failing**
- The "due" count is worked out from the appointments, not from the
  pass's own records, so a stopped pass shows as due but neither sent nor
  failed. (t65, dont-fly-blind#vanity-metrics.)
- The manager's page shows when the pass last finished. (t66,
  dont-fly-blind#no-failure-signals.)
- The worker checks in with a Sentry cron monitor on every pass, so a
  stopped worker raises an alert. (t113, dont-fly-blind#no-failure-signals.)
- A failed pass is reported to Sentry. (t112, owner t91.)
- The pass logs one structured event per send attempt, carrying its
  decision and outcome. (t67, dont-fly-blind#no-failure-signals.)

**What each package exports**
- Each package exposes only the names its `__init__.py` lists. (t68,
  intentionally-public#default-unexported.)
- `reminders` exports these names (t69 to t72,
  domain-first-packaging#exports-extend-package-name):
  - `reminders.due`: the messages due at an instant
  - `reminders.Log`: the stored events
  - `reminders.daily_counts`: a clinic's due, sent and failed counts for a
    day
  - `reminders.failures`: a clinic's failed messages for a day
- `sms` exports these names (t116, t117, t101, t102,
  domain-first-packaging#exports-extend-package-name):
  - `sms.send`
  - `sms.NumberRejected`
  - `sms.Unreachable`
  - `sms.OutcomeUnknown`
- Booking exposes one function returning the appointments of a set of
  clinics that start within a window, each with its start stamp.
  (boundary-communication#explicit-contract.)

**Where the reasoning is kept**
- In this file's epic section. (t73, say-it-once#feature-reasoning-in-design-doc.)

**Background process**
- Messages are sent from a worker process from the same codebase, which
  runs one pass a minute beside the web process. (t99, the session's pick,
  owner deferred: a test can build the pass with a clock it controls.)

**Wording**
- The wording lives in the repository, one template per language, and
  the owner supplies the text. (t109, t5 rules out staff editing it in
  the app; owner t89.)

**Unit tests**
- They run in Python under pytest with pytest-django. (t15.)

**First-slice decisions**
- There is a slice 0: the codebase has never run a background process.
  It only runs the worker and checks in. (t74,
  thin-vertical-slice#needs-slice-zero; the prompt says "The app runs
  nothing in the background today".)
- The feature is cut by part, one vertical slice per part, the most
  wanted first. (t75, thin-vertical-slice#one-slice-not-split, case 1.)
  The parts are:
  - the 24-hour reminder
  - moved and cancelled appointments
  - moved and cancelled notices
  - settling failures
  - the 08:00 reminder
  - patients who can't or won't get SMS
  - region routing
  - switching a region's provider
  - the staff failed list
  - the managers' counts
  - refusing an incomplete clinic
- Slice 1 is the 24-hour reminder. (t76, the prompt lists it first.)
- Slice 1 sends through the Europe provider. (t77, owner t6: "starting
  with the two in Lisbon".)
- Slice 1 is cut by layer into 1a and 1b, behind the clinic switch.
  (thin-vertical-slice#one-slice-not-split, case 3, the session's pick
  under that step.)
- Size reason for that cut: about 750 changed lines uncut (adapter and
  contract tests about 250; pass, due rule, events, switch and black-box
  test about 500), against about 500 for ordinary application code.
- Slice marks:
  - "Run the reminder worker and know when it stops" is slice 0.
  - "Send a text through the Europe provider" is slice 1a, horizontal.
  - "Remind a patient the day before their appointment" is slice 1b,
    vertical, the walking skeleton.
  - Every later story is vertical.

**What parallel stories would collide on**
- The send path is `reminder_run`, `reminders.due` and the outcome
  decision. Every story that changes it is serial, in the order of the
  dependency summary.
- Only that serial lane adds migrations to `reminders`, `sms`, booking,
  patients and clinics.
- "Show a clinic's staff which messages failed and why", "Show managers
  each clinic's reminders due, sent and failed" and "Refuse to switch on
  a clinic that can't be messaged properly" add no migrations.
  - The first owns `reminders.failures` and the clinic's staff page.
  - The second owns `reminders.daily_counts` and the manager's page.
  - The third owns the clinic admin form's validation.
  - None of them edits `reminders.due`.
- Reasons are spelled exactly: "number rejected", "provider unreachable",
  "outcome unknown", "number not valid", "missed".
- Message kinds are spelled exactly: 24-hour reminder, 08:00 reminder,
  moved notice, cancelled notice.

---

## Stories

### Run the reminder worker and know when it stops

Slice 0. For the team that runs the app: a worker process runs beside
the web process on the PaaS, passes once a minute, and Sentry alerts the
team when it stops. Every later story's sending rides on it.

Acceptance:
- The PaaS runs a `worker` process from the same codebase beside the web
  process.
- The worker logs one line per pass, with the pass's start instant in UTC.
- Each pass checks in with a Sentry cron monitor named "reminder-run".
- Sentry reports a missed check-in for "reminder-run" when the worker is
  stopped.
- An exception raised inside a pass is reported to Sentry, and the next
  pass still runs.

Black-box: none.

Constraints:
- The pass does no reminder work: it only logs and checks in
  (thin-vertical-slice#slice-zero-wires-only).

### Send a text through the Europe provider

Slice 1a, horizontal (cut by layer, see Architecture). For the
`reminder_run` pass in "Remind a patient the day before their
appointment": `sms.send` delivers a text through the Europe provider and
reports the provider's answer as an `sms` outcome.

Out of scope: choosing a provider by region; the rest-of-world provider.

Acceptance:

```gherkin
Scenario Outline: the Europe provider's answer becomes the send's outcome
  Given the Europe provider answers a send with <answer>
  When the text "Lembrete" is sent to "+351912345678"
  Then the outcome is <outcome>

  Examples:
    | answer                                  | outcome                                        |
    | accepted, with id "eu-123"              | sent, with provider id "eu-123"                |
    | number refused                          | sms.NumberRejected for "+351912345678"         |
    | connection refused                      | sms.Unreachable                                |
    | request refused for invalid credentials | sms.Unreachable                                |
    | no answer within 10 seconds             | sms.OutcomeUnknown                             |
    | server error after receiving the text   | sms.OutcomeUnknown                             |
```

Black-box: none.

Constraints:
- No exception or type from the provider's client passes above the
  adapter (failure-identity#translate-at-entry).
- The provider's credentials are read from environment variables, never
  from the repository.

Notes:
- The contract tests cover only the send call and the answers in the
  table above (testing__contract#identify-what-you-use).

### Remind a patient the day before their appointment

Slice 1b, the walking skeleton.

As a clinic owner, I need each patient of a switched-on clinic texted
the day before their appointment, so that fewer appointments are missed.

Out of scope:
- The 08:00 reminder.
- Moves and cancellations.
- Settling provider failures.
- Choosing a provider by region. Every number goes through the Europe
  provider until "Send each number through its region's provider".

Acceptance:

```gherkin
Background:
  Given patient P with mobile "912 345 678"

Scenario: a booked patient is reminded the day before
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, language pt, phone "+351 213 456 789", switched on for reminders
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678"
  And that message holds "Lisbon Baixa"
  And that message holds "14/05/2031"
  And that message holds "10:00"
  And that message holds "+351 213 456 789"

Scenario: a later pass sends nothing more
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, switched on for reminders
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  And P's 24-hour reminder went out at 2031-05-13 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678"

Scenario: a clinic that is not switched on reminds nobody
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, switched off for reminders
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"

Scenario: an appointment booked before reminders existed is reminded
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, switched on for reminders
  And P booked at Lisbon Baixa for 2031-05-14 10:00 before reminders existed
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678"

Scenario Outline: the 24-hour reminder goes out only within its window
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, switched on for reminders
  And P booked at Lisbon Baixa on <booked> for <appointment>
  When the first pass after <booked> runs at <pass> in Lisbon
  Then the Europe provider has received <count> messages to "+351912345678"

  Examples:
    | booked           | appointment      | pass             | count |
    | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-13 09:59 | 0     |
    | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-13 10:00 | 1     |
    | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-13 12:00 | 1     |
    | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-13 12:01 | 0     |
    | 2031-05-13 09:59 | 2031-05-14 10:00 | 2031-05-13 10:00 | 1     |
    | 2031-05-13 10:01 | 2031-05-14 10:00 | 2031-05-13 10:02 | 0     |
    | 2031-03-01 09:00 | 2031-03-31 10:00 | 2031-03-30 09:59 | 0     |
    | 2031-03-01 09:00 | 2031-03-31 10:00 | 2031-03-30 10:00 | 1     |
```

The last two rows straddle the clock change in Lisbon on 2031-03-30. The
reminder goes out at the same clock time on the previous day.

Black-box: the epic's happy path. Its provider lines pass with this
story, and its manager's-page lines pass with "Show managers each
clinic's reminders due, sent and failed".

Constraints:
- Two passes running at once send at most one message per reminder. The
  unique constraint on "attempt started" decides it, not a check in
  Python.
- `reminder_run` reads appointments only through booking's exposed
  function, never through booking's tables.
- Booking stamps the instant an appointment got its current start when
  it is booked. Existing appointments get no stamp, and the due rule
  treats them as booked long ago.
- The clinic's country, language and `sms_reminders` switch are new
  fields on the clinic record. The switch is off by default, with its
  removal condition beside it in the code.

Notes:
- The owner supplies the Portuguese wording before this story lands.
- Two of the scenarios above are the epic's happy path, written per
  story.

Depends on: "Run the reminder worker and know when it stops"; "Send a
text through the Europe provider".

### Remind patients of the appointment they actually have

As a clinic owner, I need each patient's reminders to follow every move
and cancellation, so that no patient is reminded of an appointment they
no longer have.

Out of scope: telling an already reminded patient about the change. That
is "Tell a reminded patient their appointment moved or was cancelled".

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351912345678"

Scenario: a moved appointment is not reminded at its old time
  Given P booked at Lisbon Baixa for 2031-05-14 10:00
  And P's appointment moved on 2031-05-01 to 2031-05-15 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"

Scenario: a moved appointment is reminded at its new time
  Given P booked at Lisbon Baixa for 2031-05-14 10:00
  And P's appointment moved on 2031-05-01 to 2031-05-15 10:00
  When it is 2031-05-14 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678"
  And that message holds "15/05/2031"

Scenario: a cancelled appointment is not reminded
  Given P booked at Lisbon Baixa for 2031-05-14 10:00
  And P's appointment cancelled on 2031-05-01
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"

Scenario: a whole day moved at once is reminded at the new times
  Given doctor D's 30 appointments at Lisbon Baixa on 2031-05-14, each for a different patient
  And a receptionist moved all of D's 2031-05-14 appointments to 2031-05-21 on 2031-05-12, in one action
  When it is 2031-05-13 23:59 in Lisbon
  Then the Europe provider has received no message for any of D's 30 patients

Scenario: a move to less than 24 hours ahead gets no 24-hour reminder
  Given P booked at Lisbon Baixa for 2031-05-20 10:00
  And P's appointment moved at 2031-05-13 15:00 to 2031-05-14 10:00
  When it is 2031-05-13 15:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"
```

Black-box: the epic's unhappy path. Its provider line passes with this
story, and its manager's-page line passes with "Show managers each
clinic's reminders due, sent and failed".

Constraints:
- Booking stamps the instant an appointment got its current start on
  every move, the bulk move included.
- A pass reads an appointment's start and stores its "attempt started"
  event in one transaction, so a move that commits first is seen.
- A bulk move does no reminder work at move time. The next pass reads the
  new times.

Depends on: "Remind a patient the day before their appointment".

### Settle every message as sent or failed, never sending it twice

As a clinic owner, I need a message the provider may already have sent
never to be sent again, so that no patient gets the same message twice.

Out of scope: showing failures to staff, which is "Show a clinic's staff
which messages failed and why".

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, switched on for reminders
  And patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00

Scenario Outline: the provider's first answer settles the reminder
  Given the Europe provider answers <answer>
  When it is 2031-05-13 10:00 in Lisbon
  Then P's 24-hour reminder is <outcome>

  Examples:
    | answer                                | outcome                              |
    | accepted                              | sent                                 |
    | number refused                        | failed with reason "number rejected" |
    | no answer within 10 seconds           | failed with reason "outcome unknown" |
    | server error after receiving the text | failed with reason "outcome unknown" |

Scenario: a timed-out reminder is never sent again
  Given the Europe provider timed out on P's 24-hour reminder at 2031-05-13 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678"

Scenario: a pass that stopped mid-send never sends again
  Given an attempt at P's 24-hour reminder started at 2031-05-13 10:00 and stored no answer
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"
  And P's 24-hour reminder is failed with reason "outcome unknown"

Scenario Outline: an unreachable provider is tried again until the window ends
  Given the Europe provider has been unreachable since 2031-05-13 10:00
  When it is <pass> in Lisbon
  Then P's 24-hour reminder is <state>

  Examples:
    | pass             | state                                     |
    | 2031-05-13 10:01 | waiting for another attempt               |
    | 2031-05-13 12:00 | waiting for another attempt               |
    | 2031-05-13 12:01 | failed with reason "provider unreachable" |

Scenario: an unreachable provider that recovers sends the reminder once
  Given the Europe provider was unreachable at 2031-05-13 10:00
  And the Europe provider accepts messages from 2031-05-13 10:01
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678"
  And P's 24-hour reminder is sent

Scenario: a number that can't be read is never sent
  Given patient Q with mobile "call reception"
  And Q booked at Lisbon Baixa for 2031-05-14 11:00
  When it is 2031-05-13 11:00 in Lisbon
  Then the Europe provider has received no message for Q
  And Q's 24-hour reminder is failed with reason "number not valid"

Scenario: a reminder past its window is recorded as missed
  Given no pass ran between 2031-05-13 09:00 and 2031-05-13 12:01
  When it is 2031-05-13 12:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"
  And P's 24-hour reminder is failed with reason "missed"
```

Black-box: none.

Constraints:
- The decision between retry, settled and never again is made by code on
  the outcome `sms.send` returned and the stored events, in one pure
  function.
- A failure in one message's send doesn't stop the pass from sending the
  others.

Notes:
- This story has more scenarios than usual, because the owner's rule
  that a duplicate is worse than a missed reminder (t21, t84) is proven
  here at every edge.

Depends on: "Remind patients of the appointment they actually have".

### Tell a reminded patient their appointment moved or was cancelled

As a clinic owner, I need a patient who may already have been reminded
to be told when their appointment moves or is cancelled, so that they
don't come at the old time.

Out of scope: notices to patients who had no reminder yet. Their
reminders simply follow the new time.

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, language pt, phone "+351 213 456 789", switched on for reminders
  And patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00

Scenario: a reminded patient is told of a move
  Given P's 24-hour reminder was sent at 2031-05-13 10:00
  When a receptionist moves P's appointment to 2031-05-15 11:00 at 2031-05-13 14:00
  Then by 2031-05-13 14:01 the Europe provider has received a second message to "+351912345678"
  And that message holds "15/05/2031"
  And that message holds "11:00"
  And that message holds "Lisbon Baixa"
  And that message holds "+351 213 456 789"

Scenario: a reminded patient is told of a cancellation
  Given P's 24-hour reminder was sent at 2031-05-13 10:00
  When a receptionist cancels P's appointment at 2031-05-13 14:00
  Then by 2031-05-13 14:01 the Europe provider has received a second message to "+351912345678"
  And that message is the pt cancellation wording
  And that message holds "14/05/2031"
  And that message holds "+351 213 456 789"

Scenario: a reminder of unknown outcome still leads to a notice
  Given P's 24-hour reminder failed with reason "outcome unknown" at 2031-05-13 10:00
  When a receptionist cancels P's appointment at 2031-05-13 14:00
  Then by 2031-05-13 14:01 the Europe provider has received a second message to "+351912345678"

Scenario: a patient not yet reminded gets no notice
  When a receptionist moves P's appointment to 2031-05-20 10:00 at 2031-05-12 14:00
  Then by 2031-05-12 14:01 the Europe provider has received no message to "+351912345678"

Scenario Outline: a notice is held through the night
  Given P's 24-hour reminder was sent at 2031-05-13 10:00
  When a receptionist moves P's appointment to 2031-05-16 10:00 at <moved>
  Then the notice goes out on the pass at <sent>

  Examples:
    | moved            | sent             |
    | 2031-05-13 20:58 | 2031-05-13 20:59 |
    | 2031-05-13 21:00 | 2031-05-14 08:00 |
    | 2031-05-14 07:59 | 2031-05-14 08:00 |
```

Black-box: none.

Constraints:
- A notice is settled like a reminder, by the rules of "Settle every
  message as sent or failed, never sending it twice": at most one per
  move or cancellation, never retried after an unknown outcome.

Notes:
- The owner supplies the pt moved and cancelled wordings before this
  story lands.

Depends on: "Settle every message as sent or failed, never sending it
twice".

### Remind a patient at 08:00 on the day

As a clinic owner, I need each patient texted at 08:00 on the day of
their appointment, in the clinic's time, so that fewer appointments are
missed.

Acceptance:

```gherkin
Background:
  Given patient P with mobile "+351912345678"

Scenario Outline: the 08:00 reminder follows the clinic's clock
  Given clinic C in zone <zone>, switched on for reminders
  And P booked at C on <booked> for <appointment>, both in C's local time
  When the first pass after <booked> runs at <pass> UTC
  Then P's 08:00 reminder is <state>

  Examples:
    | zone          | booked           | appointment      | pass                 | state      |
    | Europe/Lisbon | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-14T06:59:00Z | not sent   |
    | Europe/Lisbon | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-14T07:00:00Z | sent       |
    | Etc/GMT-9     | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-13T22:59:00Z | not sent   |
    | Etc/GMT-9     | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-13T23:00:00Z | sent       |
    | Etc/GMT+10    | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-14T08:30:00Z | not sent   |
    | Etc/GMT+10    | 2031-05-01 09:00 | 2031-05-14 10:00 | 2031-05-14T18:00:00Z | sent       |
    | Europe/Lisbon | 2031-03-01 09:00 | 2031-03-30 10:00 | 2031-03-30T06:59:00Z | not sent   |
    | Europe/Lisbon | 2031-03-01 09:00 | 2031-03-30 10:00 | 2031-03-30T07:00:00Z | sent       |
    | Europe/Lisbon | 2031-05-01 09:00 | 2031-05-14 08:00 | 2031-05-14T07:00:00Z | sent       |
    | Europe/Lisbon | 2031-05-01 09:00 | 2031-05-14 07:30 | 2031-05-14T07:00:00Z | not sent   |
    | Europe/Lisbon | 2031-05-14 07:59 | 2031-05-14 15:00 | 2031-05-14T07:00:00Z | sent       |
    | Europe/Lisbon | 2031-05-14 08:30 | 2031-05-14 15:00 | 2031-05-14T07:31:00Z | not sent   |
    | Europe/Lisbon | 2031-05-01 09:00 | 2031-05-14 11:00 | 2031-05-14T09:00:00Z | sent       |
    | Europe/Lisbon | 2031-05-01 09:00 | 2031-05-14 11:00 | 2031-05-14T09:01:00Z | missed     |
```

Notes on the rows:
- Etc/GMT-9 is UTC+9, and Etc/GMT+10 is UTC-10. Each straddles a UTC date.
- Lisbon changes its clocks on 2031-03-30.
- An 08:00 appointment is reminded at its start, because the rule says
  "never after the start".
- A booking made after 08:00 on the day gets no 08:00 reminder.
- The last two rows are the 2-hour late window.

Black-box: none.

Depends on: "Tell a reminded patient their appointment moved or was
cancelled".

### Send no messages to a patient who can't or won't get SMS

As a clinic owner, I need patients marked "no SMS", and patients with no
mobile number, left out of reminders, so that we text only patients who
can and will receive them.

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders

Scenario: a patient marked "no SMS" is not reminded
  Given patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  And a receptionist set "no SMS" on P's edit page
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received no message to "+351912345678"

Scenario: a patient whose "no SMS" was cleared is reminded again
  Given patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  And a receptionist cleared "no SMS" on P's edit page on 2031-05-12
  When it is 2031-05-13 10:01 in Lisbon
  Then the Europe provider has received one message to "+351912345678"

Scenario: a patient with no mobile number is not reminded
  Given patient Q with no mobile number
  And Q booked at Lisbon Baixa for 2031-05-14 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then no provider has received a message for Q
  And Q has no failed message for 2031-05-13
```

Black-box: none.

Constraints:
- Existing patients start with "no SMS" cleared.
- A patient marked "no SMS" gets no moved or cancelled notice either.

Depends on: "Remind a patient at 08:00 on the day".

### Send each number through its region's provider

As a clinic owner, I need each patient's messages sent through the
provider for the region of their mobile number, so that every patient
is reached through the provider we chose for them.

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, country PT, switched on for reminders
  And the "Europe" country list holds PT and DE

Scenario Outline: the number's country code picks the provider
  Given patient P with mobile <mobile>
  And P booked at Lisbon Baixa for 2031-05-14 10:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the <provider> provider has received one message to <number>

  Examples:
    | mobile           | provider      | number           |
    | "912 345 678"    | Europe        | "+351912345678"  |
    | "+4915112345678" | Europe        | "+4915112345678" |
    | "+5511912345678" | rest-of-world | "+5511912345678" |
    | "+14155550123"   | rest-of-world | "+14155550123"   |
```

- The rest-of-world adapter gives the same outcome as the Europe adapter
  for every answer in the table of "Send a text through the Europe
  provider".
- The "Europe" country list is editable in Django admin.

Black-box: none.

Constraints:
- Both adapters pass one shared compliance suite, parameterized by a
  factory per adapter (compliance-test-suites#shared-test-function).
- The rest-of-world provider's credentials are read from environment
  variables.

Depends on: "Send no messages to a patient who can't or won't get SMS".

### Change which provider serves a region

As a member of our team, I need to change which provider serves a region
in Django admin, so that we can move a region off a failing or costly
provider without a deploy.

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00

Scenario: a region's next message goes through its new provider
  Given Europe was set to the rest-of-world provider in Django admin at 2031-05-13 09:00
  When it is 2031-05-13 10:01 in Lisbon
  Then the rest-of-world provider has received one message to "+351912345678"
  And the Europe provider has received no message to "+351912345678"

Scenario: a retry after the change goes through the new provider
  Given the Europe provider was unreachable at 2031-05-13 10:00
  And Europe was set to the rest-of-world provider in Django admin at 2031-05-13 10:00:30
  When it is 2031-05-13 10:01 in Lisbon
  Then the rest-of-world provider has received one message to "+351912345678"
```

Black-box: none.

Constraints:
- The region's provider setting is read at each send, never cached for
  the worker's lifetime.

Depends on: "Send each number through its region's provider".

### Show a clinic's staff which messages failed and why

As a receptionist, I need my clinic's failed messages listed with their
reason, so that I can phone the patient and fix their number.

Out of scope: resending (owner, t23).

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders
  And receptionist R of Lisbon Baixa
  And patient P "Ana Silva" with mobile "+351912345678"
  And P booked at Lisbon Baixa for 2031-05-14 10:00

Scenario Outline: a failed message is listed with its reason
  Given P's <kind> due on <day> failed with reason <reason>
  When R opens Lisbon Baixa's failed list for <day>
  Then the list shows "Ana Silva"
  And the list shows <kind> against "Ana Silva"
  And the list shows <reason> against "Ana Silva"

  Examples:
    | kind              | day        | reason                 |
    | 24-hour reminder  | 2031-05-13 | "number rejected"      |
    | 24-hour reminder  | 2031-05-13 | "provider unreachable" |
    | 24-hour reminder  | 2031-05-13 | "outcome unknown"      |
    | 24-hour reminder  | 2031-05-13 | "number not valid"     |
    | 08:00 reminder    | 2031-05-14 | "missed"               |
    | cancelled notice  | 2031-05-13 | "number rejected"      |

Scenario: a fixed number gets the next reminder
  Given P's 24-hour reminder due on 2031-05-13 failed with reason "number rejected"
  And R changed P's mobile to "+351 913 000 000" on P's edit page at 2031-05-13 11:00
  When it is 2031-05-14 08:00 in Lisbon
  Then the Europe provider has received P's 08:00 reminder at "+351913000000"

Scenario: staff of another clinic can't see the list
  Given clinic "Porto Centro" in zone Europe/Lisbon
  And receptionist S of Porto Centro
  When S opens Lisbon Baixa's failed list for 2031-05-13
  Then the app answers 403
```

- The failed list is on the clinic's staff page in the app.

Black-box: none.

Notes:
- The list groups each message by the day it was due, in the clinic's
  zone, the same as the manager's counts.

Depends on: "Settle every message as sent or failed, never sending it
twice"; "Remind a patient at 08:00 on the day".

### Show managers each clinic's reminders due, sent and failed

As a clinic manager, I need each of my clinics' reminders counted per
day as due, sent and failed, so that I can tell whether reminders are
working.

Out of scope: moved and cancelled notices (owner, t132).

Acceptance:

```gherkin
Background:
  Given clinic "Lisbon Baixa" in zone Europe/Lisbon, switched on for reminders
  And manager M of Lisbon Baixa

Scenario: a day's reminders are counted by how they ended
  Given patient A's 24-hour reminder due on 2031-05-13 was sent
  And patient B's 24-hour reminder due on 2031-05-13 failed with reason "number rejected"
  And patient C's 08:00 reminder due on 2031-05-13 failed with reason "missed"
  When M opens the manager's page for Lisbon Baixa on 2031-05-13
  Then the page shows due 3
  And it shows sent 1
  And it shows failed 2
  And it links to Lisbon Baixa's failed list for 2031-05-13

Scenario: a reminder the pass never handled shows as due only
  Given patient A booked at Lisbon Baixa for 2031-05-14 10:00
  And the last pass finished at 2031-05-13 09:00
  When M opens the manager's page for Lisbon Baixa on 2031-05-13 at 2031-05-13 11:00
  Then the page shows due 1
  And it shows sent 0
  And it shows failed 0
  And it shows the last pass finished at "13/05/2031 09:00"

Scenario: patients who can't or won't get SMS are not due
  Given patient A with "no SMS" set, booked at Lisbon Baixa for 2031-05-14 10:00
  And patient B with no mobile number, booked at Lisbon Baixa for 2031-05-14 11:00
  When M opens the manager's page for Lisbon Baixa on 2031-05-13
  Then the page shows due 0

Scenario: notices are not counted
  Given patient A's cancelled notice for 2031-05-13 was sent
  When M opens the manager's page for Lisbon Baixa on 2031-05-13
  Then the page shows due 0
  And it shows sent 0

Scenario: a manager sees only their own clinics
  Given clinic "Porto Centro" in zone Europe/Lisbon
  And manager N of Porto Centro
  When N opens the manager's page for Lisbon Baixa on 2031-05-13
  Then the app answers 403
```

Black-box: none. The epic's happy and unhappy paths pass in full once
this lands.

Constraints:
- "Due" is worked out from booking's appointments with `reminders.due`'s
  rules, not from the pass's records (dont-fly-blind#vanity-metrics).
- The day is the clinic's local day. The unit tests of `reminders.daily_counts`
  use a clinic east of UTC and one west of it
  (utc-computation#test-east-and-west).

Depends on: "Settle every message as sent or failed, never sending it
twice"; "Remind a patient at 08:00 on the day".

### Refuse to switch on a clinic that can't be messaged properly

As a member of our team rolling reminders out, I need switching on
refused for a clinic that lacks what its messages need, so that no
clinic goes live sending texts we can't write or numbers we can't read.

Acceptance:

```gherkin
Scenario Outline: switching on checks the clinic's language and country
  Given clinic "Lisbon Baixa" with language <language> and country <country>, switched off for reminders
  And wordings exist for pt only
  When a team member switches Lisbon Baixa on in Django admin
  Then the admin shows <result>

  Examples:
    | language | country | result                                     |
    | pt       | PT      | Lisbon Baixa switched on                   |
    | fr       | PT      | refused with "no wording for language fr"  |
    | pt       | none    | refused with "clinic has no country"       |
    | none     | PT      | refused with "clinic has no language"      |
```

Black-box: none.

Depends on: "Remind a patient the day before their appointment".

---

## Dependency summary

Serial lane: each story here edits the send path, so they land in order.

1. Run the reminder worker and know when it stops, and Send a text through
   the Europe provider. These two can run in parallel.
2. Remind a patient the day before their appointment
3. Remind patients of the appointment they actually have
4. Settle every message as sent or failed, never sending it twice
5. Tell a reminded patient their appointment moved or was cancelled
6. Remind a patient at 08:00 on the day
7. Send no messages to a patient who can't or won't get SMS
8. Send each number through its region's provider
9. Change which provider serves a region

Can run in parallel with the serial lane:
- Refuse to switch on a clinic that can't be messaged properly, once
  "Remind a patient the day before their appointment" lands.
- Show a clinic's staff which messages failed and why, once "Remind a
  patient at 08:00 on the day" lands.
- Show managers each clinic's reminders due, sent and failed, once "Remind
  a patient at 08:00 on the day" lands. It can run in parallel with the
  staff failed list.

Rollout: switch on the two Lisbon clinics after "Settle every message as
sent or failed, never sending it twice" and "Show managers each clinic's
reminders due, sent and failed" have landed. Before any clinic outside
Europe is switched on, "Send each number through its region's provider"
must have landed.
