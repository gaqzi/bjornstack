# SMS appointment reminders

Thread numbers (t1, t2, …) refer to the definition session. "Owner" means
an answer the owner gave under that number. A strategy step is cited as
`<strategy>#<step>`. "Session's pick" marks a builder's choice the owner
may correct. "Session's pick, owner deferred" marks an item the owner
handed back.

---

## Epic

As a clinic owner, I need my patients reminded of their appointments by
SMS, so that fewer appointments are missed. (owner, t2)

What is true after it ships (owner, t6): patients at the clinics we've
switched on, starting with the two in Lisbon, get an SMS 24 hours before
and at 08:00 local time on the day, never twice, matching their current
booking.

### Out of scope (owner, t7)

- Reminders by email, voice call or push notification.
- Any other SMS: booking confirmations, marketing, or messages to staff.
- Patients choosing their own reminder times, or turning reminders off.
- Changing what happens today when two receptionists book the same slot.
- Reading SMS replies from patients (owner, t26).

### Open threads

None. Every thread asked in the session has the owner's answer, or was
handed back and settled as the session's pick.

---

## Verification (epic acceptance)

**Entry points.** The tests start where people and the scheduler start
things:
- the receptionists' own booking pages: book, move, cancel, bulk move
  and bulk cancel (owner, t25);
- the clinic's admin page, which holds the rejected-number list (owner,
  t27, t91);
- the managers' counts page (owner, t28, t91);
- one pass of `manage.py send_reminders`, the command the PaaS scheduler
  runs every minute (t29, t103).

**What is observed.** The requests each provider's stand-in received:
the number, the text, and the time on the test's clock. Also what the
pages show.

**What runs for real and what is stubbed.** Django, Postgres and the
reminder run are real (t9, t10;
testing__black-box-integration#real-inside-stub-outside). MessageBird and
Twilio are replaced by local HTTP stand-ins that record each request and
answer as the test tells them: accept, reject the number, time out,
answer with a server error, or refuse the connection (t11, same step).

**Time.**
- Every decision about when a reminder or notice is due is a function
  that takes "now", the appointment and the clinic's zone as data. Those
  decisions are unit-tested with no clock (t14,
  time-in-tests#how-tests-get-times).
- The black-box tests move a clock they control forward one minute at a
  time and run one pass at each minute, as the scheduler would (t15,
  time-in-tests#how-tests-get-times).
- That clock is handed to the run where the test builds it. Nothing in
  the shipped app reads a time setting (t16,
  time-in-tests#controlled-clock-as-collaborator).
- In scenarios, Given steps happen before the time the When starts from,
  unless a step says when.
- "It is <time>" sets the test's clock for the booking pages as well;
  scenarios that use it are proven in unit tests.

**Test language.** The black-box tests are Python (t8). Unit tests are
Python, run with pytest and pytest-django (t17).

**Contract tests.**
- MessageBird and Twilio each get consumer contract tests for only the
  calls and answers we use (t12, testing__contract#identify-what-you-use).
- Both clients pass one shared send suite written beside `sms.Sender`
  (t13, compliance-test-suites#two-implementations-one-contract).

**Proven in unit tests, not through the entry points**
(testing#push-tests-down, testing#layer-by-what-you-verify):
- when each reminder is due, including clock changes and skipped hours;
- the skip rules (t22);
- the late window (t38);
- the night hold (t40);
- reading phone numbers (t39);
- choosing the provider (t23);
- rendering the texts;
- counting by day.

Every time-to-date computation is tested with a zone east and a zone west
of UTC, at moments that fall on different dates in the two
(utc-computation#test-east-and-west). Paths that read the clock run under
a machine zone east and west of UTC (utc-computation#run-tests-in-other-zones).

**What each actor does next with what they get** (owner):
- Patient, with a reminder: reads it and comes in, or phones the clinic
  to change it. SMS replies are not read (t26).
- Receptionist, with a list entry: corrects the patient's number. The
  entry then leaves the list (t27).
- Manager, with a day's counts: reads them and acts outside the app
  (t28).

**The feature's black-box pair.** Approved by the owner as the definition
of done (t36). The failure case is the top-ranked failure
(testing#budget-each-layer,
testing__black-box-integration#one-happy-one-unhappy; t18): a moved
appointment reminded at its old time is a wrong result that can't be
unsent. A rejected number left silent ranks lower, as a degraded
experience.

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And reminders are switched on for that clinic in Portuguese
  And patient P with phone "+351 912 345 678"
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30

Scenario: a booked patient is reminded the day before and at 08:00 on the day
  When time passes from 2031-06-11 09:00 to 2031-06-12 10:30 Lisbon time
  Then the Europe provider received exactly two messages for +351912345678
  And the first, at 2031-06-11 10:30 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 12/06/2031 às 10:30. Para alterar ou cancelar, ligue +351 213 000 000."
  And the second, at 2031-06-12 08:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 12/06/2031 às 10:30. Para alterar ou cancelar, ligue +351 213 000 000."
  And the rest-of-world provider received no messages

Scenario: a moved appointment is reminded at its new time only
  Given the receptionist has moved P's appointment to 2031-06-19 at 14:00
  When time passes from 2031-06-11 09:00 to 2031-06-19 14:00 Lisbon time
  Then the Europe provider received exactly two messages for +351912345678
  And the first, at 2031-06-18 14:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 19/06/2031 às 14:00. Para alterar ou cancelar, ligue +351 213 000 000."
  And the second, at 2031-06-19 08:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 19/06/2031 às 14:00. Para alterar ou cancelar, ligue +351 213 000 000."
```

The Europe provider is MessageBird and the rest-of-world provider is
Twilio (owner, t89). The dates are in June, when Lisbon is one hour ahead
of UTC, so code that treats clinic time as UTC fails these tests.

Black-box: the two scenarios above, and no others in the feature.

---

## Architecture (epic design)

This section is the feature's design document
(say-it-once#feature-reasoning-in-design-doc, t76). Each line gives what
was decided and who decided it.

### Capabilities and names

| Decision | Decided by |
|---|---|
| Booking, which exists, owns appointments, clinics and patients' phone numbers | boundary-communication#single-owner (t42) |
| Reminding patients is its own capability, named `reminders` | domain-first-packaging#identify-domains (t43); name: session's pick, owner deferred (t94), argued from domain-first-packaging#name-for-domain: the change SMS exists only because a reminder was sent |
| Sending an SMS through the provider for a number's country is its own capability, named `sms` | domain-first-packaging#identify-domains (t44); name: session's pick, owner deferred (t95) |
| The rejected-number list and the daily counts live in `reminders` | session's pick, owner deferred (t96): both are views of reminder records |
| `reminders` exposes `run_pass`, `rejected_numbers` and `daily_counts`; `sms` exposes `Sender` | domain-first-packaging#exports-extend-package-name (t101, t102) |
| Each new package exposes only what the command and the two pages call | intentionally-public#default-unexported (t75) |
| The scheduled command is `manage.py send_reminders` | session's pick (t103) |

### How the parts talk

| Decision | Decided by |
|---|---|
| `reminders` reads appointments, clinics and phone numbers only through functions booking exposes for it | boundary-communication#remove-back-doors (t45) |
| The command builds the run with a booking reader, an `sms.Sender` and the clock as collaborators, so no capability imports another | domain-first-packaging#no-sibling-domain-imports, testing__unit#collaborators-received-set-up (t46) |
| Every rule is a plain function given its data, apart from the run that calls collaborators | compute-or-coordinate#logic-apart-from-collaborators (t47) |
| The run reads the clock once per pass and passes that moment to every decision | time-in-tests#clock-in-coordination-only (t48) |
| `reminders` owns every record of a reminder or notice: decided, attempted, outcome | boundary-communication#single-owner (t49) |
| The pages read those records only through `reminders` | boundary-communication#remove-back-doors (t50) |
| The MessageBird and Twilio clients share no base code; both fit `sms.Sender` | earned-abstraction#keep-duplication-under-three (t51) |

### Records, crashes and never twice

| Decision | Decided by |
|---|---|
| Reminder records are events in a Postgres table that is only ever added to | design-for-replay#state-as-only-record (t52) |
| A "send started" event is stored before a provider is called | design-for-replay#act-only-after-stored (t53) |
| The provider's answer is stored as its own event after the call | design-for-replay#outside-effect-once-per-event (t54) |
| A provider that drops repeats would get the "send started" event's ID as its key | design-for-replay#outside-effect-once-per-event (t55) |
| Neither MessageBird nor Twilio is treated as dropping repeats until its API docs show it does, so no story builds the retry-with-key path | session's pick, owner deferred (t100) |
| A "send started" with no outcome is never sent again through a provider that doesn't drop repeats; it is recorded as "unknown" | owner (t21, t37), t56 |
| The database allows only one "send started" per appointment, reminder kind and appointment start | owner (t21: "A duplicate reminder is worse than a missed one"), t57 |
| Only one pass runs at a time, using a Postgres advisory lock | session's pick (t58) |
| Each pass works out what is due from the current appointments and the stored events, with nothing scheduled ahead, so moves and bulk moves need no hook in booking | session's pick (t59) |
| The list and the counts are queries over the events, with no separate summary tables | session's pick (t60) |
| A change counts as made at the pass that first notices it | session's pick: booking records no move time (t105) |
| Reminder records are kept as long as the appointment is kept | owner (t93) |

### Time and zones

| Decision | Decided by |
|---|---|
| The clinic's time zone field decides every reminder time, the night hold and the day a count falls on | "at 08:00 on the day of the appointment, in the clinic's local time"; utc-computation#utc-unless-one-zone-matters (t61) |
| Appointment starts are kept as the clinic's local date and time plus the zone's name, not as a UTC moment | utc-computation#utc-unless-one-zone-matters (t62) |
| Every other moment, including event times and the clock, is UTC from where it enters | utc-computation#convert-to-utc-on-entry (t63) |
| "24 hours before" means the same clock time the day before, in clinic time | owner (t85) |
| A reminder time in the hour skipped when clocks go forward is sent at the first minute after that hour | session's pick (t104) |
| No input carries a time with its own offset, so no offset is kept | utc-computation#keep-offset-people-read does not apply |

### Rules from the owner

| Decision | Decided by |
|---|---|
| An 08:00 reminder may go out up to 08:05; the scheduler runs every minute | owner (t19); session's pick, owner deferred (t29) |
| The SMS is a fixed text per language, naming the clinic, the date and time in clinic time, and the clinic's phone | owner (t20) |
| Each clinic has a reminder language, kept next to `sms_reminders` in configuration; Portuguese (Portugal) is the only language with text; dates are written 12/06/2031 and times 10:30; both reminders use one text | session's pick, owner deferred (t30, t31, t32, t33, t98) |
| The app refuses to start if a clinic is switched on with a language that has no text | t99 |
| Reminder text: "<clinic>: tem consulta em <DD/MM/YYYY> às <HH:MM>. Para alterar ou cancelar, ligue <clinic phone>." | owner (t36) |
| Moved text: "<clinic>: a sua consulta passou para <DD/MM/YYYY> às <HH:MM>. Dúvidas: ligue <clinic phone>." Cancelled text: "<clinic>: a sua consulta de <DD/MM/YYYY> às <HH:MM> foi cancelada. Dúvidas: ligue <clinic phone>." | owner (t40) |
| A reminder whose time had passed when the appointment was booked is skipped; an 08:00 reminder at or after the start is skipped | owner (t22) |
| A move counts like a booking: a reminder whose time had passed when the appointment was moved is skipped, and the 08:00 reminder still goes if 08:00 was still ahead | owner (t112) |
| Booking records when an appointment's start was last set, whether by a booking or a move; today it records only when the appointment was booked | owner (t112, t105) |
| A patient already reminded of a time that moves or is cancelled gets one change SMS | owner (t21, t40) |
| A change made between 21:00 and 08:00 clinic time waits until 08:00, unless the old appointment time is before then | owner (t40) |
| A doctor-only bulk move leaves reminders as they are and sends no change SMS | owner (t41) |
| A reminder may go out up to one hour late, never at or after the start; otherwise it counts as failed | owner (t38) |
| Region is the country code of the phone number, looked up in a country-to-provider table that developers change in configuration | owner (t23) |
| A country not in the table goes to Twilio | "one for Europe and one for the rest of the world" (t80) |
| Numbers are sent to providers in international form (+351912345678) | session's pick (t34) |
| A number without a country code is read as being in the clinic's country; an unreadable number goes on the list as "not a phone number" and is not sent | owner (t39) |
| Numbers are read with the `phonenumbers` library | session's pick (t81) |
| The clinic's country for reading numbers comes from its time zone, using the tz database's zone table | session's pick: no clinic country field is known (t24) |
| After a provider rejects a number, later reminders to that number are skipped and counted as failed until staff correct it | owner (t106) |
| The list has one entry per patient, holding the latest problem: patient, number as typed, reason, appointment | owner (t107) |
| An "unknown" send appears on the same list with the reason "may not have been sent"; that entry leaves once the appointment time has passed (the session's reading of "once handled and the appointment time has passed") | owner (t21, t108) |
| A rejected or unknown change SMS goes on the same list | owner (t110) |
| A rejected-number entry leaves when the patient's current number no longer matches the rejected one | owner (t27) |
| Counts are per clinic per clinic-local due date; failed covers rejected, skipped for a rejected number, not sent within the hour, and unknown; change SMS are not counted | owner (t87, t88, t106, t109) |
| Only managers see the counts | owner (t91) |

### Provider failures

| Decision | Decided by |
|---|---|
| Each client reports one of three failures: number rejected, not accepted, outcome unknown | failure-identity#give-failure-identity (t64) |
| Each client turns its provider's HTTP errors and timeouts into those three and passes none of the provider's own errors on | failure-identity#translate-at-entry (t65) |
| A refused connection, or an error before the provider accepted the request, is "not accepted" and is retried each pass until an hour late | owner (t38), t66 |
| A timeout, or a server error once the request was sent, is "outcome unknown" | owner (t21), t67 |
| Each send is one operation with one failure, so nothing is split | failure-identity#split-by-what-caller-acts-on does not apply |

### Rollout, rollback and signals

| Decision | Decided by |
|---|---|
| A per-clinic setting `sms_reminders`, off by default, decides whether a clinic's patients get any SMS | "We roll this out clinic by clinic" (t70); flag-your-changes#decide-what-needs-flag |
| `sms_reminders` is a permanent per-clinic setting, not a temporary rollout switch, so it is not removed | session's pick, owner deferred (t97); flag-your-changes#name-and-classify-flag |
| Developers change it in configuration | owner (t86) |
| Turned on for the two Lisbon clinics first, then widened clinic by clinic | flag-your-changes#activate-progressively (t72) |
| Lisbon is switched on only after these stories land: "Run the reminder pass every minute", "Keep appointment start times in clinic time", "Remind a patient the day before their appointment", "Remind a patient at 08:00 on the day of their appointment", "Show receptionists the patients whose numbers a provider rejected", "Never repeat a reminder that may already have gone out" and "Give up on a reminder that is an hour late"; the rest can follow | owner (t114) |
| Keeping appointment starts as local time is its own structural change, landing first | many-more-much-smaller-steps#mixed-structural-behavioral (t68) |
| Each story ships and rolls back on its own | many-more-much-smaller-steps#shared-rollback-fate (t69) |
| Each pass logs one structured entry with counts of due, sent, rejected, not accepted and unknown | dont-fly-blind#no-failure-signals (t73) |
| Health is judged by failed and late sends, not by sent count | dont-fly-blind#vanity-metrics (t74) |
| A log-based alert on the PaaS tells the developers when no pass has been logged for 10 minutes | owner (t92) |

### Slices

| Decision | Decided by |
|---|---|
| Slice 0 is the app's first scheduled job: the command runs every minute and only logs that it ran | thin-vertical-slice#needs-slice-zero (t77): "The app runs nothing in the background today" |
| The feature is cut into one vertical slice per kind, case or trigger, with the day-before reminder first | thin-vertical-slice#one-slice-not-split, case 1 (t78) |
| Moves, cancels and bulk moves are scenarios inside the day-before and 08:00 stories | t79, following t59 |

The cut is by part, so no slice was cut for size. Slice 1 is estimated at
about 450 changed lines, against about 500 for ordinary application code.

Slice marks: "Run the reminder pass every minute" is slice 0. "Keep
appointment start times in clinic time" is structural. "Remind a patient
the day before their appointment" is slice 1, the walking skeleton,
vertical. Every other story is vertical.

### Shared things parallel work would collide on

- Every behavioural story changes the same pass (`reminders.run_pass`).
  They are therefore serial, in the order of the dependency summary.
- The reminder events table and its unique key on appointment, kind and
  appointment start are created by slice 1. Later stories add event
  kinds; they don't add tables.
- Kinds of event: day-before reminder, 08:00 reminder, change notice.
  Outcomes: sent, number rejected, not accepted, outcome unknown, skipped
  for a rejected number, too late.
- List reasons, as shown: "number rejected by provider", "not a phone
  number", "may not have been sent".

---

## Stories

### Run the reminder pass every minute

Slice 0. Gives the developers who run the app a scheduled job that runs
every minute and can be seen running, so that the reminder work has
somewhere to run.

Out of scope: any reminder work.

Acceptance:
- The PaaS scheduler runs `python manage.py send_reminders` every minute.
- Each run logs one structured `reminder_pass` entry with its start time in UTC and its duration, and exits with status 0.
- A log-based alert on the PaaS tells the developers when no `reminder_pass` entry has been logged for 10 minutes.
- The command does nothing else.

Black-box: none.

---

### Keep appointment start times in clinic time

Structural. Changes how booking stores an appointment's start, from a UTC
moment to the clinic's local date and time plus the zone's name (t62).
"Remind a patient the day before their appointment" needs it. Behaviour
does not change.

Acceptance:
- Every existing appointment shows the same date and time on the receptionists' pages after the migration as before it.
- Every existing test passes unchanged.

Constraints:
- Whatever stops two receptionists booking the same slot today still holds on the new fields.
- The migration converts each existing appointment using its own clinic's zone, inside one transaction.

Black-box: none.

---

### Remind a patient the day before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need my patients sent an SMS at the same clock time
the day before their appointment, so that fewer appointments are missed.

Out of scope: the 08:00 reminder; numbers outside the countries the
table sends to MessageBird; numbers without a country code; what a
rejection or a timeout does.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"

Scenario: the reminder names the clinic, the appointment's date and time, and the clinic's phone
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  When time passes through 2031-06-11, Lisbon time
  Then MessageBird received exactly one message for +351912345678
  And that message reads "Clínica Lisboa Centro: tem consulta em 12/06/2031 às 10:30. Para alterar ou cancelar, ligue +351 213 000 000."

Scenario Outline: the reminder goes at the same clock time the day before
  Given the receptionist has booked P at that clinic on <appointment>
  When time passes through <day before>, Lisbon time
  Then MessageBird received exactly one message for +351912345678
  And that message was sent at <sent> Lisbon time

  Examples:
    | appointment      | day before | sent             |
    | 2031-06-12 10:30 | 2031-06-11 | 2031-06-11 10:30 |
    | 2031-03-31 10:30 | 2031-03-30 | 2031-03-30 10:30 |
    | 2031-10-27 10:30 | 2031-10-26 | 2031-10-26 10:30 |
    | 2031-03-31 01:30 | 2031-03-30 | 2031-03-30 02:00 |

Scenario Outline: a reminder whose time passed before the booking is skipped
  Given it is <booked at> Lisbon time
  And the receptionist books P at that clinic on 2031-06-12 at 10:30
  When time passes until 2031-06-11 23:59 Lisbon time
  Then MessageBird received <messages> for +351912345678 on 2031-06-11

  Examples:
    | booked at        | messages              |
    | 2031-06-11 10:29 | one message, at 10:30 |
    | 2031-06-11 10:31 | no messages           |

Scenario Outline: a reminder whose time passed before a move is skipped
  Given the receptionist has booked P at that clinic on 2031-06-20 at 10:30
  And it is <moved at> Lisbon time
  And the receptionist moves P's appointment to 2031-06-12 at 10:30
  When time passes until 2031-06-11 23:59 Lisbon time
  Then MessageBird received <messages> for +351912345678 on 2031-06-11

  Examples:
    | moved at         | messages              |
    | 2031-06-11 10:29 | one message, at 10:30 |
    | 2031-06-11 10:31 | no messages           |

Scenario: a moved appointment is reminded the day before its new time only
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And the receptionist has moved P's appointment to 2031-06-19 at 14:00
  When time passes from 2031-06-11 09:00 to 2031-06-18 15:00 Lisbon time
  Then MessageBird received exactly one message for +351912345678
  And that message, at 2031-06-18 14:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 19/06/2031 às 14:00. Para alterar ou cancelar, ligue +351 213 000 000."

Scenario: a cancelled appointment gets no reminder
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And the receptionist has cancelled P's appointment
  When time passes from 2031-06-11 09:00 to 2031-06-12 10:30 Lisbon time
  Then MessageBird received no messages

Scenario: a bulk move reminds each patient the day before their new day
  Given patient Q with phone "+351 913 000 111"
  And the receptionist has booked P with doctor D at that clinic on 2031-06-12 at 10:30
  And the receptionist has booked Q with doctor D at that clinic on 2031-06-12 at 11:00
  And the staff have moved doctor D's appointments on 2031-06-12 to 2031-06-13
  When time passes from 2031-06-11 09:00 to 2031-06-12 12:00 Lisbon time
  Then MessageBird received exactly two messages
  And the message for +351912345678, at 2031-06-12 10:30 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 13/06/2031 às 10:30. Para alterar ou cancelar, ligue +351 213 000 000."
  And the message for +351913000111, at 2031-06-12 11:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 13/06/2031 às 11:00. Para alterar ou cancelar, ligue +351 213 000 000."

Scenario: a clinic that is not switched on sends nothing
  Given clinic "Clínica Lisboa Norte" in zone Europe/Lisbon with sms_reminders off
  And patient R with phone "+351 914 000 222"
  And the receptionist has booked R at "Clínica Lisboa Norte" on 2031-06-12 at 10:30
  When time passes through 2031-06-11, Lisbon time
  Then MessageBird received no messages for +351914000222
```

Black-box: none.

Constraints:
- Only one pass runs at a time, held by a Postgres advisory lock.
- The database refuses a second "send started" event for the same appointment, reminder kind and appointment start.
- The "send started" event is committed before MessageBird is called, and the outcome event is committed after the call returns.

Depends on: Run the reminder pass every minute; Keep appointment start
times in clinic time.

Notes:
- Booking records only when an appointment was booked today (t105); this story adds when its start was last set, by a booking or a move.
- This story builds the black-box harness, MessageBird's stand-in and the controlled clock that the epic's pair runs on; the pair passes once the 08:00 story lands.
- The MessageBird client joins the shared send suite and gets its contract tests, as the epic's verification says.

---

### Remind a patient at 08:00 on the day of their appointment

As a clinic owner, I need my patients sent an SMS at 08:00 clinic time on
the day of their appointment, so that fewer appointments are missed.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"

Scenario: the 08:00 reminder reads like the day-before reminder
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  When time passes from 2031-06-12 00:00 to 2031-06-12 12:00 Lisbon time
  Then MessageBird received exactly one message for +351912345678
  And that message, at 2031-06-12 08:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 12/06/2031 às 10:30. Para alterar ou cancelar, ligue +351 213 000 000."

Scenario Outline: the 08:00 reminder goes only if 08:00 was ahead at booking and is before the start
  Given it is <booked at> Lisbon time
  And the receptionist books P at that clinic on 2031-06-12 at <start>
  When time passes until 2031-06-12 12:00 Lisbon time
  Then MessageBird received <messages> for +351912345678 on 2031-06-12

  Examples:
    | booked at        | start | messages              |
    | 2031-06-01 09:00 | 10:30 | one message, at 08:00 |
    | 2031-06-12 07:59 | 10:30 | one message, at 08:00 |
    | 2031-06-12 08:01 | 10:30 | no messages           |
    | 2031-06-01 09:00 | 08:01 | one message, at 08:00 |
    | 2031-06-01 09:00 | 08:00 | no messages           |
    | 2031-06-01 09:00 | 07:30 | no messages           |

Scenario Outline: a move too late for the day-before reminder still gets the 08:00 reminder while 08:00 is ahead
  Given the receptionist has booked P at that clinic on 2031-06-20 at 10:30
  And it is <moved at> Lisbon time
  And the receptionist moves P's appointment to 2031-06-12 at 10:30
  When time passes until 2031-06-12 12:00 Lisbon time
  Then MessageBird received <messages> for +351912345678 on 2031-06-12

  Examples:
    | moved at         | messages              |
    | 2031-06-11 15:00 | one message, at 08:00 |
    | 2031-06-12 07:59 | one message, at 08:00 |
    | 2031-06-12 08:01 | no messages           |

Scenario: an appointment moved later on the same day is reminded of its new time
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And the receptionist has moved P's appointment to 2031-06-12 at 15:00
  When time passes from 2031-06-12 00:00 to 2031-06-12 12:00 Lisbon time
  Then MessageBird received exactly one message for +351912345678
  And that message, at 2031-06-12 08:00 Lisbon time, reads "Clínica Lisboa Centro: tem consulta em 12/06/2031 às 15:00. Para alterar ou cancelar, ligue +351 213 000 000."

Scenario: a cancelled appointment gets no 08:00 reminder
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And the receptionist has cancelled P's appointment
  When time passes from 2031-06-12 00:00 to 2031-06-12 12:00 Lisbon time
  Then MessageBird received no messages
```

Black-box: none.

Depends on: Remind a patient the day before their appointment.

Notes:
- The epic's black-box pair passes once this story lands.

---

### Send each reminder through the provider for the patient's phone country

As a clinic owner, I need each reminder sent through the provider for the
patient's phone country, so that patients with numbers outside Europe are
reminded too.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese

Scenario Outline: the phone's country picks the provider
  Given the country-to-provider table lists Portugal under MessageBird
  And patient P with phone <phone>
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  When time passes through 2031-06-11, Lisbon time
  Then <provider> received exactly one message for <sent to>
  And <other provider> received no messages

  Examples:
    | phone               | provider    | sent to        | other provider |
    | "+351 912 345 678"  | MessageBird | +351912345678  | Twilio         |
    | "+55 11 91234 5678" | Twilio      | +5511912345678 | MessageBird    |

Scenario: a country the developers move to Twilio is sent through Twilio
  Given the country-to-provider table lists Portugal under Twilio
  And patient P with phone "+351 912 345 678"
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  When time passes through 2031-06-11, Lisbon time
  Then Twilio received exactly one message for +351912345678
  And MessageBird received no messages
```

- The app refuses to start when the country-to-provider table names a provider other than MessageBird or Twilio, and the error names that entry.

Black-box: none.

Depends on: Remind a patient the day before their appointment.

Notes:
- The Twilio client joins the shared send suite and gets its contract tests, as the epic's verification says.

---

### Show receptionists the patients whose numbers a provider rejected

As a receptionist, I need to see the patients whose numbers a provider
rejected, so that I can correct them before their next reminder.

Out of scope: numbers we can't read ourselves; sends whose outcome is
unknown.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30

Scenario: a rejected number is listed on the clinic's admin page
  Given MessageBird rejects +351912345678 as an invalid number
  When time passes through 2031-06-11, Lisbon time
  Then the clinic's admin page lists P with number "+351 912 345 678", reason "number rejected by provider" and appointment 12/06/2031 10:30

Scenario: later reminders to a rejected number are not attempted
  Given MessageBird rejects +351912345678 as an invalid number
  When time passes from 2031-06-11 09:00 to 2031-06-12 12:00 Lisbon time
  Then MessageBird received exactly one request for +351912345678

Scenario: a corrected number leaves the list and gets the next reminder
  Given MessageBird rejected P's day-before reminder to +351912345678
  And the receptionist has changed P's phone to "+351 912 345 679"
  When time passes from 2031-06-12 00:00 to 2031-06-12 12:00 Lisbon time
  Then MessageBird received exactly one message for +351912345679, at 2031-06-12 08:00 Lisbon time
  And the clinic's admin page lists no entry for P
```

Black-box: none.

Depends on: Remind a patient the day before their appointment.

Notes:
- The list shows one entry per patient, holding the latest problem (t107).

---

### Read a typed phone number as the clinic would dial it

As a receptionist, I need a number typed without a country code read as
being in the clinic's country, and one that isn't a number listed for me,
so that I don't have to type the code for local patients.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese

Scenario Outline: a readable number is sent in international form
  Given patient P with phone <typed>
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  When time passes through 2031-06-11, Lisbon time
  Then MessageBird received exactly one message for <sent to>

  Examples:
    | typed              | sent to       |
    | "912 345 678"      | +351912345678 |
    | "+351 912 345 678" | +351912345678 |
    | "00351 912345678"  | +351912345678 |

Scenario Outline: a number that can't be read is listed and not sent
  Given patient P with phone <typed>
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  When time passes through 2031-06-11, Lisbon time
  Then MessageBird received no messages
  And Twilio received no messages
  And the clinic's admin page lists P with number <typed>, reason "not a phone number" and appointment 12/06/2031 10:30

  Examples:
    | typed             |
    | "call her mother" |
    | "912"             |
```

Black-box: none.

Depends on: Show receptionists the patients whose numbers a provider
rejected.

---

### Never repeat a reminder that may already have gone out

As a clinic owner, I need a reminder whose outcome is unknown never sent
again, so that no patient gets the same reminder twice.

Out of scope: retrying through a provider that drops repeats (t100).

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30

Scenario Outline: a send with an unknown outcome is not repeated and is listed
  Given MessageBird <answers> the first request for +351912345678
  When time passes through 2031-06-11, Lisbon time
  Then MessageBird received exactly one request for +351912345678
  And the clinic's admin page lists P with number "+351 912 345 678", reason "may not have been sent" and appointment 12/06/2031 10:30

  Examples:
    | answers               |
    | times out on          |
    | answers 500 to        |
    | answers 503 to        |

Scenario: a pass that stopped mid-send does not send again
  Given the reminder run stopped after starting P's day-before reminder at 2031-06-11 10:30 and before recording MessageBird's answer
  When time passes from 2031-06-11 10:31 to 2031-06-11 12:00 Lisbon time
  Then MessageBird received no requests for +351912345678
  And the clinic's admin page lists P with number "+351 912 345 678", reason "may not have been sent" and appointment 12/06/2031 10:30

Scenario: the 08:00 reminder still goes after an unknown day-before reminder
  Given MessageBird times out on the first request for +351912345678
  When time passes from 2031-06-11 09:00 to 2031-06-12 09:00 Lisbon time
  Then MessageBird received exactly two requests for +351912345678
  And the second was sent at 2031-06-12 08:00 Lisbon time

Scenario: the entry leaves the list once the appointment time has passed
  Given MessageBird timed out on P's day-before reminder
  When time passes until 2031-06-12 10:31 Lisbon time
  Then the clinic's admin page lists no entry for P
```

Black-box: none.

Depends on: Show receptionists the patients whose numbers a provider
rejected.

Notes:
- If MessageBird's or Twilio's API docs show that it drops a repeated client ID, the retry path in t55 becomes a story of its own.

---

### Give up on a reminder that is an hour late

As a clinic owner, I need a reminder that couldn't go out on time sent
late only within the hour and before the appointment, so that no patient
gets a reminder too late to help.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"

Scenario Outline: a refused send is retried until an hour late
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And MessageBird refuses connections until <back> Lisbon time on 2031-06-11
  When time passes through 2031-06-11, Lisbon time
  Then MessageBird received <messages> for +351912345678

  Examples:
    | back  | messages              |
    | 10:45 | one message, at 10:45 |
    | 11:30 | one message, at 11:30 |
    | 11:31 | no messages           |

Scenario Outline: a late 08:00 reminder never goes at or after the start
  Given the receptionist has booked P at that clinic on 2031-06-12 at 08:30
  And MessageBird refuses connections until <back> Lisbon time on 2031-06-12
  When time passes from 2031-06-12 00:00 to 2031-06-12 12:00 Lisbon time
  Then MessageBird received <messages> for +351912345678

  Examples:
    | back  | messages              |
    | 08:29 | one message, at 08:29 |
    | 08:30 | no messages           |

Scenario: a reminder missed while no pass ran is sent within the hour
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And no reminder pass runs between 2031-06-11 10:00 and 2031-06-11 11:19 Lisbon time
  When time passes through 2031-06-11, Lisbon time
  Then MessageBird received exactly one message for +351912345678, at 2031-06-11 11:20 Lisbon time
```

Black-box: none.

Depends on: Remind a patient the day before their appointment.

---

### Tell a reminded patient when their appointment moves or is cancelled

As a patient who was already reminded, I need to be told when my
appointment moves or is cancelled, so that I don't come at the old time.

Out of scope: holding changes made at night (next story).

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"
  And the receptionist has booked P at that clinic on 2031-06-12 at 10:30

Scenario: a reminded patient is told the new time
  Given MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And it is 2031-06-11 14:00 Lisbon time
  And the receptionist moves P's appointment to 2031-06-19 at 14:00
  When time passes until 2031-06-11 15:00 Lisbon time
  Then MessageBird received exactly one message for +351912345678 after 14:00
  And that message, by 14:01 Lisbon time, reads "Clínica Lisboa Centro: a sua consulta passou para 19/06/2031 às 14:00. Dúvidas: ligue +351 213 000 000."

Scenario: a reminded patient is told of a cancellation
  Given MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And it is 2031-06-11 14:00 Lisbon time
  And the receptionist cancels P's appointment
  When time passes until 2031-06-11 15:00 Lisbon time
  Then MessageBird received exactly one message for +351912345678 after 14:00
  And that message, by 14:01 Lisbon time, reads "Clínica Lisboa Centro: a sua consulta de 12/06/2031 às 10:30 foi cancelada. Dúvidas: ligue +351 213 000 000."

Scenario: a patient not yet reminded gets no change message
  Given it is 2031-06-05 14:00 Lisbon time
  And the receptionist moves P's appointment to 2031-06-19 at 14:00
  When time passes until 2031-06-05 15:00 Lisbon time
  Then MessageBird received no messages

Scenario: a doctor-only bulk move sends nothing
  Given MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And it is 2031-06-11 14:00 Lisbon time
  And the staff move doctor D's appointments on 2031-06-12 to doctor E, same day and times
  When time passes until 2031-06-11 15:00 Lisbon time
  Then MessageBird received no messages after 14:00

Scenario: a bulk cancel tells each reminded patient
  Given MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And it is 2031-06-11 14:00 Lisbon time
  And the staff cancel doctor D's appointments on 2031-06-12
  When time passes until 2031-06-11 15:00 Lisbon time
  Then MessageBird received exactly one message for +351912345678 after 14:00
  And that message reads "Clínica Lisboa Centro: a sua consulta de 12/06/2031 às 10:30 foi cancelada. Dúvidas: ligue +351 213 000 000."

Scenario: a rejected change message is listed
  Given MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And MessageBird rejects +351912345678 as an invalid number from 2031-06-11 12:00
  And it is 2031-06-11 14:00 Lisbon time
  And the receptionist cancels P's appointment
  When time passes until 2031-06-11 15:00 Lisbon time
  Then the clinic's admin page lists P with number "+351 912 345 678", reason "number rejected by provider" and appointment 12/06/2031 10:30
```

In the bulk cancel scenario, P's appointment is with doctor D.

Black-box: none.

Constraints:
- The database refuses a second change message for the same appointment and the same reminded start time.

Depends on: Show receptionists the patients whose numbers a provider
rejected.

---

### Hold a change message made at night until 08:00

As a patient who was already reminded, I need a change made at night sent
at 08:00 unless my old appointment comes first, so that I'm not woken by
it and still hear in time.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"

Scenario Outline: a change noticed at night waits for 08:00
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And it is <changed at> Lisbon time
  And the receptionist cancels P's appointment
  When time passes until 2031-06-12 12:00 Lisbon time
  Then MessageBird received the cancellation message for +351912345678 at <sent> Lisbon time

  Examples:
    | changed at       | sent             |
    | 2031-06-11 20:59 | 2031-06-11 20:59 |
    | 2031-06-11 21:00 | 2031-06-12 08:00 |
    | 2031-06-12 07:59 | 2031-06-12 08:00 |
    | 2031-06-12 08:00 | 2031-06-12 08:00 |

Scenario: a night change goes at once when the old time is before 08:00
  Given the receptionist has booked P at that clinic on 2031-06-12 at 07:30
  And MessageBird sent P the day-before reminder at 2031-06-11 07:30 Lisbon time
  And it is 2031-06-11 23:00 Lisbon time
  And the receptionist cancels P's appointment
  When time passes until 2031-06-11 23:30 Lisbon time
  Then MessageBird received exactly one message for +351912345678 after 23:00
  And that message, by 23:01 Lisbon time, reads "Clínica Lisboa Centro: a sua consulta de 12/06/2031 às 07:30 foi cancelada. Dúvidas: ligue +351 213 000 000."

Scenario: two moves in one night send one message with the latest time
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And the receptionist moved P's appointment to 2031-06-19 at 14:00 at 2031-06-11 22:00 Lisbon time
  And the receptionist moved P's appointment to 2031-06-20 at 09:00 at 2031-06-11 23:00 Lisbon time
  When time passes until 2031-06-12 09:00 Lisbon time
  Then MessageBird received exactly one message for +351912345678 after 2031-06-11 21:00
  And that message, at 2031-06-12 08:00 Lisbon time, reads "Clínica Lisboa Centro: a sua consulta passou para 20/06/2031 às 09:00. Dúvidas: ligue +351 213 000 000."

Scenario: moved back to the reminded time before 08:00 sends nothing
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And the receptionist moved P's appointment to 2031-06-19 at 14:00 at 2031-06-11 22:00 Lisbon time
  And the receptionist moved P's appointment back to 2031-06-12 at 10:30 at 2031-06-11 23:00 Lisbon time
  When time passes until 2031-06-12 07:59 Lisbon time
  Then MessageBird received no messages for +351912345678 after 2031-06-11 21:00
```

The last scenario ends at 07:59 so that the 08:00 reminder is outside its
window.

Black-box: none.

Depends on: Tell a reminded patient when their appointment moves or is
cancelled.

---

### Show managers each day's due, sent and failed reminders

As a clinic manager, I need each day's count of reminders due, sent and
failed for my clinic, so that I can tell whether reminders are working.

Acceptance:

```gherkin
Background:
  Given clinic "Clínica Lisboa Centro" in zone Europe/Lisbon with phone "+351 213 000 000"
  And sms_reminders is on for that clinic with language Portuguese
  And patient P with phone "+351 912 345 678"

Scenario Outline: each outcome is counted on the day the reminder was due
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And MessageBird <answer> +351912345678 on 2031-06-11
  When time passes through 2031-06-11, Lisbon time
  Then the manager's counts page shows for 2031-06-11 due 1, sent <sent>, failed <failed>

  Examples:
    | answer                        | sent | failed |
    | accepts messages for          | 1    | 0      |
    | rejects as invalid            | 0    | 1      |
    | times out on                  | 0    | 1      |
    | refuses connections all day for | 0  | 1      |

Scenario: a reminder skipped for a rejected number counts as failed
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And MessageBird rejected P's day-before reminder to +351912345678
  When time passes from 2031-06-12 00:00 to 2031-06-12 12:00 Lisbon time
  Then the manager's counts page shows for 2031-06-12 due 1, sent 0, failed 1

Scenario: the day is the clinic's local date the reminder was due
  Given the receptionist has booked P at that clinic on 2031-06-12 at 00:30
  When time passes from 2031-06-10 22:00 to 2031-06-11 02:00 Lisbon time
  Then the manager's counts page shows for 2031-06-11 due 1, sent 1, failed 0

Scenario: change messages are not counted
  Given the receptionist has booked P at that clinic on 2031-06-12 at 10:30
  And MessageBird sent P the day-before reminder at 2031-06-11 10:30 Lisbon time
  And it is 2031-06-11 14:00 Lisbon time
  And the receptionist cancels P's appointment
  When time passes until 2031-06-11 23:59 Lisbon time
  Then the manager's counts page shows for 2031-06-11 due 1, sent 1, failed 0

Scenario: a receptionist cannot see the counts
  When a receptionist of that clinic opens the counts page
  Then the receptionist is refused the page
```

Black-box: none.

Depends on: Show receptionists the patients whose numbers a provider
rejected; Never repeat a reminder that may already have gone out; Give up
on a reminder that is an hour late.

Notes:
- In the third scenario, 00:30 on 11 June in Lisbon is 23:30 UTC on 10 June, so counting by UTC date would fail.
- Manager and receptionist roles already exist in the app (t91).

---

## Dependency summary

| Story | Depends on |
|---|---|
| Run the reminder pass every minute (slice 0) | none |
| Keep appointment start times in clinic time (structural) | none |
| Remind a patient the day before their appointment (slice 1) | Run the reminder pass every minute; Keep appointment start times in clinic time |
| Remind a patient at 08:00 on the day of their appointment | Remind a patient the day before their appointment |
| Send each reminder through the provider for the patient's phone country | Remind a patient the day before their appointment |
| Show receptionists the patients whose numbers a provider rejected | Remind a patient the day before their appointment |
| Read a typed phone number as the clinic would dial it | Show receptionists the patients whose numbers a provider rejected |
| Never repeat a reminder that may already have gone out | Show receptionists the patients whose numbers a provider rejected |
| Give up on a reminder that is an hour late | Remind a patient the day before their appointment |
| Tell a reminded patient when their appointment moves or is cancelled | Show receptionists the patients whose numbers a provider rejected |
| Hold a change message made at night until 08:00 | Tell a reminded patient when their appointment moves or is cancelled |
| Show managers each day's due, sent and failed reminders | Show receptionists the patients whose numbers a provider rejected; Never repeat a reminder that may already have gone out; Give up on a reminder that is an hour late |

**What can run in parallel.** "Run the reminder pass every minute" and
"Keep appointment start times in clinic time" can run at the same time.
After slice 1, every behavioural story changes `reminders.run_pass`, so
they run one after another in the order listed, never in parallel.

**Before Lisbon is switched on (owner, t114).** These stories must land
first:
- "Run the reminder pass every minute"
- "Keep appointment start times in clinic time"
- "Remind a patient the day before their appointment"
- "Remind a patient at 08:00 on the day of their appointment"
- "Show receptionists the patients whose numbers a provider rejected"
- "Never repeat a reminder that may already have gone out"
- "Give up on a reminder that is an hour late"

The other stories can land after Lisbon is switched on.
