# SMS appointment reminders

Thread numbers (t1, t2, …) refer to the story-definition session that
produced this file. "Owner" means the owner's answer under that thread.

---

## Epic

As a clinic owner, I need each patient sent an SMS reminder before their
appointment, so that fewer patients miss their appointments.

After this ships, patients at the clinics we've switched on get an SMS
the day before and on the morning of their appointment, and it always
matches their current booking. (Owner, t3)

Fewer receptionist phone calls is a side effect, not a goal. (Owner, t1)

### Out of scope (owner, t2)

- Patients replying to or confirming by SMS; messages are one-way.
- Reminders by email, push or any channel other than SMS.
- Clinics editing the reminder text themselves.
- Fixing two receptionists booking the same slot; reminders follow
  whatever booking exists.

### Verification

| Decision | Decided by |
|---|---|
| End-to-end tests are written in Python. | t4: "It is written in Python with Django and Postgres" |
| End-to-end tests run Django and Postgres for real and stub both SMS providers at their HTTP APIs. | t5: testing__black-box-integration#real-inside-stub-outside |
| Tests set up appointments through the existing booking pages over HTTP and trigger sending through the `send_reminders` management command, one reminder run per call. | t6: the session's pick: any scheduler can run it |
| Tests judge the result by the SMS each provider stub received. | t7: testing__black-box-integration#enter-through-public-interface |
| Each provider has contract tests covering only the calls and answers our code uses: send one SMS, accepted, rejected number, rate-limited / try later, no answer. | t8: testing__contract#identify-what-you-use |
| The two provider adapters pass one shared compliance suite. | t9: compliance-test-suites#two-implementations-one-contract |
| Which messages are due at a given moment is unit-tested with that moment passed in as data. | t10: time-in-tests#how-tests-get-times (case 1) |
| The two end-to-end scenarios use a clock the test controls, because reminders unfold as time passes. | t11: time-in-tests#how-tests-get-times (case 3) |
| That clock is handed to the reminder run where the test builds it; the shipped app has no setting that overrides the time. | t12: time-in-tests#controlled-clock-as-collaborator |
| Due times, choosing a provider, matching reminders to the current booking, the figures' arithmetic and the window rules are unit-tested, not end to end. | t13: testing#push-tests-down, testing#layer-by-what-you-verify |
| Unit tests are written in Python. | t14: "written in Python with Django" |
| Unit tests run under pytest with pytest-django. | t15: the session's pick: common Django test harness |
| The functions that turn an instant into a clinic-local date or time are unit-tested with clinics east and west of UTC, at moments that fall on different dates in UTC and in the clinic's zone. | utc-computation#test-east-and-west |

**What each person does with what the feature gives them**

- A patient receiving a reminder comes to the appointment, or phones the
  clinic to move or cancel it. The reminder carries the clinic's name,
  the appointment's date and time in clinic time, and the clinic's phone
  number. (Owner, t17)
- A patient receiving a move or cancel notice comes at the new time or
  not at all, and phones the clinic if the new time doesn't suit. The
  notice carries the clinic's name, the old date and time, the new date
  and time or "cancelled", and the clinic's phone number. (Owner, t100)
- A receptionist seeing a failed send phones the patient, fixes the
  number, and marks the failure as dealt with so it leaves the list on
  the clinic's admin page. (Owner, t18)
- A manager reads one clinic's figures, per day: how many reminders were
  due, sent and failed. Managers don't open individual reminders.
  (Owner, t19)

**The end-to-end pair (approved by the owner, t16).** The ranking that
picked the unhappy path, worst first: a reminder for an appointment's old
time; a send recorded wrongly; a duplicate reminder; the wrong provider.
The owner added that a duplicate is worse than a missed reminder (t16).

```gherkin
Scenario: a booked patient gets the day-before reminder
  Given clinic C, switched on for reminders, in a zone fixed at UTC+02:00
  And patient P, whose region sends through provider E
  And a receptionist has booked P at C for 2031-05-14 10:00 clinic time
  When the reminder run happens at 2031-05-13 10:00 clinic time
  Then provider E has received one SMS to P's number for the 2031-05-14 10:00 appointment

Scenario: a moved appointment gets no reminder for its old time
  Given clinic C, switched on for reminders, in a zone fixed at UTC+02:00
  And patient P, whose region sends through provider E
  And a receptionist has booked P at C for 2031-05-14 10:00 clinic time
  And a receptionist has moved it to 2031-05-16 10:00 clinic time
  When the reminder run happens at 2031-05-13 10:00 clinic time
  Then no provider has received an SMS for P
```

The test that a slice-1 run sends is the failing test slice 1 makes pass.
The moved-appointment scenario passes once "Remind a moved patient of the
new time, however many were moved" lands.

### Architecture

#### Capabilities and names

| Decision | Decided by |
|---|---|
| Two new capabilities: sending appointment reminders, and sending SMS through providers. | t20: domain-first-packaging#identify-domains, applied to "Each patient gets a reminder" and "Reminders go out through the right provider" |
| The reminders capability is named `reminders`. Candidates were `reminders`, `appointment_reminders`, `patient_notices`, `reminder_schedule`. | t69: the session's pick, owner deferred (owner, t48): the owner's own word; move and cancel notices exist only to correct reminders |
| The SMS capability is named `sms_dispatch`. Candidates were `sms_dispatch`, `sms_delivery`, `messaging`, `texting`. | t70: the session's pick, owner deferred (owner, t49): it chooses a route and hands the message over; delivery to the phone isn't tracked (t53) |
| The staff failure list and the manager figures belong to `reminders`. | t21: "Managers can see whether reminders are working" |
| Neither capability imports the other. The `send_reminders` management command is a coordinating layer that calls both. | t22, t75: domain-first-packaging#no-sibling-domain-imports |
| `reminders` exposes only what the run and the admin pages call. | t86 (replaces t45): intentionally-public#default-unexported |
| `reminders.due_messages` returns the sends due now. | t87: domain-first-packaging#exports-extend-package-name |
| `reminders.History` records attempts and outcomes, and answers the failure list and the figures. | t88: be-your-name#overloaded-names (one job: the reminder record) |
| `reminders.Kind` names the four kinds of message: day-before, morning, moved notice, cancelled notice. | t89: domain-first-packaging#exports-extend-package-name |
| `sms_dispatch.send` takes a number and a text and returns an `sms_dispatch.Outcome`. | t90: domain-first-packaging#exports-extend-package-name |
| The four outcomes are sent, rejected, unclear and not sent. | t91: owner, t61 |
| `sms_dispatch.Route` is the admin-edited table of which provider each country code uses. | t92: owner, t55 |
| Provider responses are translated into `sms_dispatch.Outcome` where they enter `sms_dispatch`; no provider type or error leaves it. | t23: failure-identity#translate-at-entry |
| Each provider gets its own adapter behind one sender interface, with no shared base code. Nothing in the app calls a provider today (owner, t51). | t76: earned-abstraction#keep-duplication-under-three |

#### Compute and coordinate

| Decision | Decided by |
|---|---|
| Deciding which messages are due is a pure function of the appointments, each clinic's zone, the recorded history and the current moment. | t24: compute-or-coordinate#logic-apart-from-collaborators |
| Choosing a provider is a pure function of the number's country code and the route table. | t25: compute-or-coordinate#logic-apart-from-collaborators |
| The run is handed the clock, the booking code, `reminders.History` and the SMS sender ready to use. | t26: testing__unit#collaborators-received-set-up |

#### Ownership of shared data

| Decision | Decided by |
|---|---|
| The booking code stays the one owner of appointments. | t27: boundary-communication#single-owner |
| `reminders` reads appointments only through a function the booking code exposes, never through its tables. | t28: boundary-communication#remove-back-doors |
| For each appointment, that function gives its current local date and time, its status, the patient's mobile number and opt-out, and when it got its current time. Every path that books or moves (bulk moves included) sets that last field. | t77: owner, t56 |
| `reminders` owns the reminder history, and the admin pages change it only through `reminders.History`. | t29: boundary-communication#single-owner |
| The opt-out tick box is on the existing patient record, which the existing patient code keeps owning. | t82: boundary-communication#single-owner |
| Each run reads every appointment's current time, rather than booking announcing each change. | t30: the session's pick: bulk moves need no extra code. Runner-up was booking events, rejected because it would mean rewriting the booking code. |

#### Replay and once-only sending

| Decision | Decided by |
|---|---|
| Reminder history is stored as Postgres rows that are only ever added to, never changed. | t31: the session's pick: Postgres already runs |
| A run first commits a record that it is about to send. | t32: design-for-replay#act-only-after-stored |
| Then it calls the provider. | t32: design-for-replay#act-only-after-stored |
| Then it records the outcome as a second row. | t33: design-for-replay#outside-effect-once-per-event |
| An attempt with no recorded outcome counts as unclear, and is never sent again. | t34: owner, t16 |
| Each send attempt carries a sequence number, and the database refuses a second attempt with the same number for the same message, so two overlapping runs cannot both send. A message is identified by appointment, kind and the appointment time it is for. | t84 (replaces t35): owner, t60 and t61 |
| A new attempt is allowed only after a rejection followed by a changed number within the window, or after a send that definitely didn't go out. | t85: owner, t61 |
| Marking a failure as dealt with is stored as its own row; nothing is edited. | design-for-replay#events-unedited-tombstone-removal |
| The feature reads no input from a system it doesn't own: providers' immediate answers only, no delivery reports. So there is nothing to acknowledge, no copy question and no losses to accept. | Owner, t53 |
| No provider accepts an idempotency key, so the history is the only guard against repeats. A run that stops between calling the provider and recording the outcome leaves the send unclear, and it is never resent. | Owner, t52; design-for-replay, "Outside work that cannot be undone" (this section has no id) |

#### Time

| Decision | Decided by |
|---|---|
| Appointment times are kept as local date and time plus the clinic's zone name. | t36: utc-computation#utc-unless-one-zone-matters |
| Which zone: each clinic's own, because the 08:00 reminder is read against the clinic's clock. Lisbon clinics use `Europe/Lisbon`. | t37: "at 08:00 on the day of the appointment, in the clinic's local time"; t99: owner, t65 |
| The day-before reminder is due 24 elapsed hours before the appointment, even across a daylight-saving change. | t38: "a reminder 24 hours before their appointment" |
| The morning reminder is due at 08:00 clinic time on the appointment's date. There is none when the appointment starts at or before 08:00. | Owner, t57; t113: owner, t79 (at 08:00, the appointment has started) |
| A message is due only if its due time came after the appointment got its current time. Booked or moved less than 24 hours ahead means no day-before reminder, only the morning one if that is still ahead. | t78, t80: owner, t56 and t58 |
| A due reminder is sent up to 2 hours late if the appointment hasn't started. Otherwise it is skipped and not counted as due. | t79: owner, t56 |
| A notice goes out at the next run, at any hour. | Owner, t102 |
| The manager figures count each reminder on the clinic's local date of its due time. | t39: utc-computation#utc-unless-one-zone-matters |
| A provider call times out after 10 seconds. | t104: the session's pick: well under the 5-minute run |

#### What is sent, and to whom

| Decision | Decided by |
|---|---|
| A patient's region is the country code of their mobile number. | t81: owner, t54 |
| Country codes without a route of their own use the default route, which is the rest-of-world provider. | t110: "one for Europe and one for the rest of the world" |
| Your team changes routes in the Django admin; a change applies from the next run. | Owner, t55 |
| A moved appointment gets reminders again for its new time, even if they already went out for the old time. | Owner, t58 |
| A notice is due when the appointment's current time or status differs from the last time the patient was told: a reminder or notice that was sent, or whose outcome was unclear. A rejected send told the patient nothing. | Owner, t59 (c), t101 |
| Notices follow the reminders' rules: never resent when unclear, and listed on the failure list when they fail. | t96: owner, t61 |
| Opted-out patients get no SMS of any kind, and appear neither in the figures nor on the failure list. | t83, t105: owner, t63 |
| A patient with no mobile number gets no SMS; the appointment goes on the failure list as "no number". | Owner, t62 |
| Each clinic has a language setting edited by your team in the Django admin; the SMS uses your team's text for that language. | t72: the session's pick, owner deferred (owner, t64) |
| The texts per language are kept in a table your team edits in the Django admin. | t111: the session's pick: no deploy to fix wording |
| A clinic can't be switched on until its language has a text. | t73: t72 |

#### Failures

| Decision | Decided by |
|---|---|
| Rejected: the provider refuses the number. Not resent to the same number. | Owner, t61 |
| Unclear: the provider was reached and gave no clear answer (timeout, or any other answer than accepted, rejected or try later). Never resent. | Owner, t16 and t61 |
| Not sent: the request never reached the provider (connection refused, DNS failure), or the provider answered "rate limited" / "try later". Retried at each run while the window is open. | Owner, t61 |
| A message still not sent when its window closes goes on the failure list as "not sent", and counts as failed. | t106: "staff can find out" |
| The failure list shows rejected, unclear, not sent and no number. | t94: owner, t18, t61 and t62 |
| In the figures, unclear counts as failed. | Owner, t103 |
| A reminder counts once in the figures, by its last outcome. | t107: owner, t19 |
| A no-number reminder counts as due and failed. | t108: owner, t62 |
| Notices are not counted in the figures. | Owner, t19 ("how many reminders") |

#### Permissions

| Decision | Decided by |
|---|---|
| "Receptionist" and "manager" are the app's existing per-clinic roles. | t112: "Receptionists book patients" and "Managers can see" |
| A clinic's failure list is seen and cleared only by that clinic's staff. | Owner, t67 |
| A clinic's managers see only their own clinic's figures; your team sees every clinic. | Owner, t67 |
| Your team flips the clinic switch and edits routes and texts in the Django admin. | Owner, t55 and t65 |

#### Rollout, signals, delivery

| Decision | Decided by |
|---|---|
| Sending is controlled by a per-clinic switch, `sms_reminders`, which starts off; on means reminders go out for that clinic. | t41: "We roll this out clinic by clinic"; t42: flag-your-changes#name-and-classify-flag |
| The switch is a long-lived setting that stays after rollout, so a clinic can turn reminders off. | t93: owner, t65 |
| Clinics are switched on a few at a time, Lisbon first, and more are added while their figures stay healthy. | t43: flag-your-changes#activate-progressively; owner, t65 |
| When a clinic is switched on, every future appointment gets reminders, including those booked before. | Owner, t65 |
| Each slice ships as its own deploy and can be rolled back on its own. | t40: many-more-much-smaller-steps#shared-rollback-fate |
| Each run logs one structured event per message it decides on, and counts how many reminders are overdue. | t44: dont-fly-blind#vanity-metrics |
| A reminder is overdue when it fell due more than 15 minutes ago and has no attempt. | t109: the session's pick: three missed runs |
| An alert goes to your team through the hosting platform when no run has finished for 15 minutes, or when any reminder is overdue. | t95: owner, t66; dont-fly-blind#no-failure-signals |
| The hosting platform's scheduler runs `send_reminders` every 5 minutes. | t74: owner, t50 |
| The reasoning behind this design is kept once, in this file. | t46: say-it-once#feature-reasoning-in-design-doc |

#### Slices

| Decision | Decided by |
|---|---|
| There is a slice 0: the app's first scheduled job, a reminder run that only logs. | t47: thin-vertical-slice#needs-slice-zero |
| The feature is cut so that each part the prompt or the owner's answers name is its own vertical slice. Nothing was cut for size. | t97: thin-vertical-slice#one-slice-not-split (case 1) |
| Slice 1, the walking skeleton, is the day-before reminder through the Europe provider, behind the clinic switch. | t98: owner, t65 (Lisbon first) |

All slices are vertical except slice 0.

#### Shared resources parallel work would collide on

- Migrations: `reminders` and `sms_dispatch` each have their own
  migration sequence. Each story adds its migrations on top of `main`
  at merge time; a story that finds a newer migration in its app
  renumbers its own before merging.
- `reminders.due_messages` is the one function that decides what is
  due. Every story that changes it is serial; see the dependency summary.
- `sms_dispatch.Outcome` holds all four values from slice 1 onwards. No
  later story adds one.
- Permission errors on the admin pages are the app's existing 403
  response.

---

## Stories

### 0. Run the reminder job every 5 minutes, watched by an alert

Slice 0. It wires the app's first scheduled job, a `send_reminders` run
that does no reminder work yet, for the team that runs the app. "Remind
a patient by SMS the day before their appointment" needs it.

Acceptance:
- The hosting platform's scheduler runs `send_reminders` every 5
  minutes in production.
- Each run logs one structured event saying it finished, with its start
  and end instants in UTC.
- When no run has finished for 15 minutes, your team gets an alert
  through the hosting platform.
- The run sends nothing and calls no provider.

Black-box: none.

Notes: the scheduler is the hosting platform's own (owner, t50).

---

### 1. Remind a patient by SMS the day before their appointment

Slice 1, the walking skeleton.

As a clinic owner, I need each patient texted 24 hours before their
appointment, so that fewer patients miss it.

Out of scope: the 08:00 reminder; the rest-of-world provider (every SMS
goes through provider E in this story); moves, cancellations and the
failure list.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon with phone "+351 210 000 000" and a text for its language
  And C is switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"

Scenario: the day-before reminder goes out
  Given a receptionist has booked P at C for 2031-05-14 10:00
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider E has received one SMS to "+351 912 345 678"
  And that SMS holds "Lisbon Central Clinic"
  And that SMS holds the date and time 2031-05-14 10:00 in the clinic language's text format
  And that SMS holds "+351 210 000 000"

Scenario: a later run does not send it again
  Given a receptionist has booked P at C for 2031-05-14 10:00
  And the reminder run happened at 2031-05-13 10:00 Lisbon time
  When the reminder run happens at 2031-05-13 10:05 Lisbon time
  Then provider E has received exactly one SMS to "+351 912 345 678" in total

Scenario Outline: the day-before reminder's window
  Given a receptionist booked P at C for <appointment> at <booked at>
  When the reminder run happens at <run at> Lisbon time
  Then provider E has received <count> SMS to "+351 912 345 678"

  Examples:
    | appointment      | booked at        | run at           | count |
    | 2031-05-14 10:00 | 2031-05-01 09:00 | 2031-05-13 09:55 | 0     |
    | 2031-05-14 10:00 | 2031-05-01 09:00 | 2031-05-13 10:00 | 1     |
    | 2031-05-14 10:00 | 2031-05-01 09:00 | 2031-05-13 12:00 | 1     |
    | 2031-05-14 10:00 | 2031-05-01 09:00 | 2031-05-13 12:01 | 0     |
    | 2031-05-14 10:00 | 2031-05-13 09:59 | 2031-05-13 10:00 | 1     |
    | 2031-05-14 10:00 | 2031-05-13 10:01 | 2031-05-13 10:05 | 0     |
    | 2031-03-30 10:00 | 2031-03-01 09:00 | 2031-03-29 08:55 | 0     |
    | 2031-03-30 10:00 | 2031-03-01 09:00 | 2031-03-29 09:00 | 1     |

Scenario: a clinic switched off sends nothing
  Given a receptionist has booked P at C for 2031-05-14 10:00
  And our team has switched C off for reminders
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider E has received no SMS to "+351 912 345 678"

Scenario: an appointment booked before the clinic was switched on is reminded
  Given C is switched off for reminders
  And a receptionist has booked P at C for 2031-05-14 10:00
  And our team has switched C on for reminders
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider E has received one SMS to "+351 912 345 678"

Scenario: a send that timed out is not sent again
  Given a receptionist has booked P at C for 2031-05-14 10:00
  And provider E gave no answer within 10 seconds to the 2031-05-13 10:00 run's SMS to "+351 912 345 678"
  When the reminder run happens at 2031-05-13 10:05 Lisbon time
  Then provider E has received exactly one SMS request to "+351 912 345 678" in total

Scenario: a run that stopped mid-send does not send again
  Given a receptionist has booked P at C for 2031-05-14 10:00
  And the 2031-05-13 10:00 run stopped after recording it was sending P's day-before reminder and before provider E answered
  When the reminder run happens at 2031-05-13 10:05 Lisbon time
  Then provider E has received no SMS to "+351 912 345 678"
```

- The Django admin refuses to switch on a clinic whose language has no
  text, and names the missing language.
- Each run logs one structured event per message it decides on, giving
  the appointment, the kind, the decision and the outcome.
- When a reminder fell due more than 15 minutes ago and has no attempt,
  your team gets an alert through the hosting platform.

Black-box: the epic's happy path.

Constraints:
- The record of an attempt is committed before the provider is called,
  and the database refuses a second attempt with the same sequence
  number for one message, so overlapping runs cannot both send.
- `sms_dispatch.send` maps every provider answer to one of sent,
  rejected, unclear and not sent, and no provider type leaves
  `sms_dispatch`.
- Appointment times are read as local date and time plus the clinic's
  zone name, and the due time is computed as 24 elapsed hours before.
- The clinic switch, the clinic language and the texts are editable only
  by your team in the Django admin.

Notes:
- 2031-03-30 is the day Lisbon's clocks go forward at 01:00 UTC, so the
  day-before reminder for 10:00 that day is due at 09:00 local on the
  29th.
- Provider E's adapter, the sender interface and the compliance suite
  start here; provider E's contract tests cover accepted, rejected, try
  later and no answer.

Depends on: Run the reminder job every 5 minutes, watched by an alert.

---

### 2. Remind a patient at 08:00 on the day of their appointment

As a clinic owner, I need each patient texted at 08:00 clinic time on
the day of their appointment, so that fewer patients forget it that day.

Out of scope: any reminder time other than 08:00.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"

Scenario Outline: the morning reminder's window
  Given a receptionist booked P at C for <appointment> at <booked at>
  When the reminder run happens at <run at> Lisbon time
  Then provider E has received <count> morning reminder to "+351 912 345 678"

  Examples:
    | appointment      | booked at        | run at           | count |
    | 2031-05-14 14:00 | 2031-05-01 09:00 | 2031-05-14 07:55 | 0     |
    | 2031-05-14 14:00 | 2031-05-01 09:00 | 2031-05-14 08:00 | 1     |
    | 2031-05-14 14:00 | 2031-05-01 09:00 | 2031-05-14 10:00 | 1     |
    | 2031-05-14 14:00 | 2031-05-01 09:00 | 2031-05-14 10:01 | 0     |
    | 2031-05-14 09:00 | 2031-05-01 09:00 | 2031-05-14 09:00 | 0     |
    | 2031-05-14 08:00 | 2031-05-01 09:00 | 2031-05-14 08:00 | 0     |
    | 2031-05-14 07:30 | 2031-05-01 09:00 | 2031-05-14 08:00 | 0     |
    | 2031-05-14 14:00 | 2031-05-14 08:01 | 2031-05-14 08:05 | 0     |
    | 2031-05-14 10:00 | 2031-05-13 20:00 | 2031-05-14 08:00 | 1     |

Scenario: a patient booked less than 24 hours ahead gets only the morning reminder
  Given a receptionist booked P at C for 2031-05-14 10:00 at 2031-05-13 20:00
  When the reminder run happens at 2031-05-13 20:05 Lisbon time
  Then provider E has received no SMS to "+351 912 345 678"
```

- The morning reminder carries the same three items as the day-before
  one: the clinic's name, the appointment's date and time, and the
  clinic's phone number.

Black-box: none.

Constraints:
- 08:00 is computed in the clinic's zone from its zone name, never from
  the server's zone or an offset carried by a value.

Depends on: Remind a patient by SMS the day before their appointment.

---

### 3. Send each patient's SMS through the provider for their number's country

As a clinic owner, I need each SMS sent through the provider that serves
the patient's country, so that patients outside Europe get their
reminders too.

Out of scope: changing routes (see "Let our team change which provider a
country uses").

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And route: country code 351 uses provider E
  And route: the default uses provider W

Scenario Outline: a patient's number picks the provider
  Given patient P with mobile <mobile>
  And a receptionist has booked P at C for 2031-05-14 10:00
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider <provider> has received one SMS to <mobile>
  And provider <other> has received no SMS to <mobile>

  Examples:
    | mobile              | provider | other |
    | "+351 912 345 678"  | E        | W     |
    | "+990 123 456 789"  | W        | E     |
```

Black-box: none.

Constraints:
- Provider W's adapter passes the same compliance suite as provider E's,
  and has its own contract tests for accepted, rejected, try later and
  no answer.

Notes: +990 is an unassigned country code, so it stands for any code
with no route of its own.

Depends on: Remind a patient by SMS the day before their appointment.

---

### 4. Let our team change which provider a country uses

As a clinic owner, I need our team to move a country to another
provider, so that reminders keep going out when a provider stops serving
us well.

Out of scope: who else may edit routes (only our team, in the Django
admin).

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00
  And route: country code 351 uses provider E

Scenario: a change applies from the next run
  Given our team changed route 351 to provider W in the Django admin at 2031-05-13 09:58
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider W has received one SMS to "+351 912 345 678"

Scenario: a change does not resend what already went out
  Given the reminder run happened at 2031-05-13 10:00 Lisbon time
  And our team changed route 351 to provider W in the Django admin at 2031-05-13 10:02
  When the reminder run happens at 2031-05-13 10:05 Lisbon time
  Then provider W has received no SMS to "+351 912 345 678"
```

- The Django admin lists every route with its country code (or
  "default") and provider, and only your team can change them.

Black-box: none.

Depends on: Send each patient's SMS through the provider for their number's country.

---

### 5. Send no reminders for a cancelled appointment

As a clinic owner, I need a cancelled appointment to get no reminders,
so that patients don't turn up to an appointment that no longer exists.

Out of scope: telling a patient who was already reminded (see "Tell a
patient when a time they were reminded of has changed").

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00
  And a receptionist has cancelled it on 2031-05-12

Scenario Outline: no reminder after cancelling
  When the reminder run happens at <run at> Lisbon time
  Then provider E has received no SMS to "+351 912 345 678"

  Examples:
    | run at           |
    | 2031-05-13 10:00 |
    | 2031-05-14 08:00 |
```

Black-box: none.

Depends on: Remind a patient at 08:00 on the day of their appointment.

---

### 6. Remind a moved patient of the new time, however many were moved

As a clinic owner, I need reminders to follow an appointment when staff
move it, so that patients come at the new time.

Out of scope: the notice telling a patient of the move (see "Tell a
patient when a time they were reminded of has changed").

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P with mobile "+351 912 345 678"

Scenario: a moved appointment is reminded for its new time
  Given a receptionist booked P at C for 2031-05-14 10:00 at 2031-05-01 09:00
  And a receptionist moved it to 2031-05-16 10:00 at 2031-05-02 09:00
  When the reminder run happens at 2031-05-15 10:00 Lisbon time
  Then provider E has received one SMS to "+351 912 345 678" holding the date and time 2031-05-16 10:00

Scenario: an appointment already reminded is reminded again for its new time
  Given a receptionist booked P at C for 2031-05-14 10:00 at 2031-05-01 09:00
  And the reminder run happened at 2031-05-13 10:00 Lisbon time
  And a receptionist moved it to 2031-05-16 10:00 at 2031-05-13 11:00
  When the reminder run happens at 2031-05-15 10:00 Lisbon time
  Then provider E receives during that run one SMS to "+351 912 345 678" holding the date and time 2031-05-16 10:00

Scenario: an appointment moved less than 24 hours ahead gets no day-before reminder
  Given a receptionist booked P at C for 2031-05-14 10:00 at 2031-05-01 09:00
  And a receptionist moved it to 2031-05-16 10:00 at 2031-05-15 11:00
  When the reminder run happens at 2031-05-15 11:05 Lisbon time
  Then provider E has received no SMS to "+351 912 345 678"

Scenario: every appointment in a bulk move is reminded for its new time
  Given patient P1 with mobile "+351 912 000 001" booked at C for 2031-05-14 09:00
  And patient P2 with mobile "+351 912 000 002" booked at C for 2031-05-14 10:00
  And patient P3 with mobile "+351 912 000 003" booked at C for 2031-05-14 11:00
  And a receptionist has moved all three to the same times on 2031-05-16 in one bulk move on 2031-05-12
  When the reminder run happens at 2031-05-15 11:00 Lisbon time
  Then provider E has received one SMS to "+351 912 000 001" holding the date and time 2031-05-16 09:00
  And provider E has received one SMS to "+351 912 000 002" holding the date and time 2031-05-16 10:00
  And provider E has received one SMS to "+351 912 000 003" holding the date and time 2031-05-16 11:00
```

Black-box: the epic's unhappy path.

Constraints:
- The bulk move changes appointments through the booking code, which
  sets each appointment's "got its current time" moment, so no bulk path
  writes the table around it.

Depends on: Send no reminders for a cancelled appointment.

---

### 7. Tell a patient when a time they were reminded of has changed

As a clinic owner, I need a patient who was told one time to be told
when it changes, so that no patient acts on a reminder that is no longer
true.

Out of scope: notices for changes the patient was never told about.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon with phone "+351 210 000 000", switched on for reminders
  And patient P with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00

Scenario: a patient reminded of a moved time is told the new one
  Given the reminder run happened at 2031-05-13 10:00 Lisbon time
  And a receptionist has moved the appointment to 2031-05-16 10:00 at 2031-05-13 11:00
  When the reminder run happens at 2031-05-13 11:05 Lisbon time
  Then provider E receives during that run one SMS to "+351 912 345 678"
  And that SMS holds "Lisbon Central Clinic"
  And that SMS holds the old date and time 2031-05-14 10:00
  And that SMS holds the new date and time 2031-05-16 10:00
  And that SMS holds "+351 210 000 000"

Scenario: a patient reminded of a cancelled appointment is told
  Given the reminder run happened at 2031-05-13 10:00 Lisbon time
  And a receptionist has cancelled the appointment at 2031-05-13 18:00
  When the reminder run happens at 2031-05-14 08:00 Lisbon time
  Then provider E receives during that run one SMS to "+351 912 345 678"
  And that SMS holds the date and time 2031-05-14 10:00
  And that SMS holds the clinic language's word for "cancelled"

Scenario Outline: which earlier sends lead to a notice
  Given the 2031-05-13 10:00 run's day-before reminder to P was <earlier outcome>
  And <change>
  When the reminder run happens at 2031-05-13 11:05 Lisbon time
  Then provider E receives during that run <count> SMS to "+351 912 345 678"

  Examples:
    | earlier outcome | change                                                                 | count |
    | sent            | a receptionist moved it to 2031-05-16 10:00 at 11:00                   | 1     |
    | unclear         | a receptionist moved it to 2031-05-16 10:00 at 11:00                   | 1     |
    | rejected        | a receptionist moved it to 2031-05-16 10:00 at 11:00                   | 0     |
    | sent            | a receptionist moved it to 2031-05-16 10:00 at 11:00 and back at 11:02 | 0     |

Scenario: a moved appointment no reminder had gone out for gets no notice
  Given a receptionist has moved the appointment to 2031-05-16 10:00 on 2031-05-12
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider E has received no SMS to "+351 912 345 678"

Scenario: a rejected notice is on the failure list
  Given the reminder run happened at 2031-05-13 10:00 Lisbon time
  And a receptionist has moved the appointment to 2031-05-16 10:00 at 2031-05-13 11:00
  And provider E rejects "+351 912 345 678" at the 2031-05-13 11:05 run
  When a receptionist of C opens C's reminder failures page
  Then the page lists P's moved notice for 2031-05-16 10:00 as rejected
```

Black-box: none.

Constraints:
- A notice that times out is never resent, as a reminder isn't.

Depends on: Remind a moved patient of the new time, however many were
moved; Show staff a reminder the provider rejected; Show staff a send we
could not confirm.

---

### 8. Show staff a reminder the provider rejected

As a receptionist, I need to see each reminder the provider rejected, so
that I can phone the patient and fix their number.

Out of scope: resending after the fix (see "Resend a rejected reminder
once staff fix the number"); clearing the entry (see "Let staff clear a
failure they have dealt with").

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00
  And provider E rejected "+351 912 345 678" at the 2031-05-13 10:00 run

Scenario: the rejected reminder is listed for the clinic's staff
  When receptionist R of C opens C's reminder failures page
  Then the page lists "Rita Lopes", 2031-05-14 10:00, day-before, rejected

Scenario: another clinic's staff cannot see it
  Given clinic C2 "Porto Clinic"
  And receptionist R2 of C2
  When R2 opens C's reminder failures page
  Then the response is 403
```

Black-box: both scenarios (the failure list's boundary pair).

Constraints:
- The page reads failures only through `reminders.History`.

Depends on: Remind a patient by SMS the day before their appointment.

---

### 9. Show staff a send we could not confirm

As a receptionist, I need to see each reminder whose sending we could
not confirm, so that I can phone the patient rather than assume they
were told.

Out of scope: resending it, which never happens (owner, t16).

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00

Scenario: a timed-out reminder is listed as unclear
  Given provider E gave no answer within 10 seconds at the 2031-05-13 10:00 run
  When receptionist R of C opens C's reminder failures page
  Then the page lists "Rita Lopes", 2031-05-14 10:00, day-before, unclear

Scenario: a reminder whose run stopped mid-send is listed as unclear
  Given the 2031-05-13 10:00 run stopped after recording it was sending P's day-before reminder and before provider E answered
  And the reminder run happened at 2031-05-13 10:05 Lisbon time
  When receptionist R of C opens C's reminder failures page
  Then the page lists "Rita Lopes", 2031-05-14 10:00, day-before, unclear
```

Black-box: none.

Depends on: Show staff a reminder the provider rejected.

---

### 10. Show staff an appointment whose patient has no mobile number

As a receptionist, I need to see each appointment we could not remind
because the patient has no mobile number, so that I can get one.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with no mobile number
  And a receptionist has booked P at C for 2031-05-14 10:00

Scenario: a reminder due for a patient with no number is listed
  Given the reminder run happened at 2031-05-13 10:00 Lisbon time
  When receptionist R of C opens C's reminder failures page
  Then the page lists "Rita Lopes", 2031-05-14 10:00, day-before, no number

Scenario: no provider is called
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then no provider has received an SMS request for P
```

Black-box: none.

Depends on: Show staff a reminder the provider rejected.

---

### 11. Let staff clear a failure they have dealt with

As a receptionist, I need to mark a failure as dealt with, so that my
list shows only what still needs a call.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"
  And patient Q "João Reis" with mobile "+351 912 999 999"
  And C's reminder failures page lists P's 2031-05-14 10:00 day-before reminder as rejected
  And C's reminder failures page lists Q's 2031-05-14 11:00 day-before reminder as unclear

Scenario: a cleared failure leaves the list
  When receptionist R of C marks P's failure as dealt with
  Then C's reminder failures page no longer lists "Rita Lopes"
  And C's reminder failures page still lists "João Reis", 2031-05-14 11:00, day-before, unclear

Scenario: another clinic's staff cannot clear it
  Given receptionist R2 of clinic C2 "Porto Clinic"
  When R2 marks P's failure as dealt with
  Then the response is 403
  And C's reminder failures page still lists "Rita Lopes"
```

Black-box: none.

Constraints:
- Marking as dealt with is stored as its own row in the reminder
  history; the failure itself is not edited or deleted.

Depends on: Show staff a send we could not confirm.

---

### 12. Retry a send that never reached the provider

As a clinic owner, I need a reminder that definitely didn't go out to
be tried again while it is still useful, so that a short provider outage
costs no reminders.

Out of scope: retrying a rejected or unclear send.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00

Scenario Outline: a send that didn't go out is retried within the window
  Given at the 2031-05-13 10:00 run provider E <first answer>
  When the reminder run happens at <retry at> Lisbon time
  Then provider E has received <count> SMS to "+351 912 345 678"

  Examples:
    | first answer                          | retry at         | count |
    | could not be reached                  | 2031-05-13 10:05 | 1     |
    | answered "rate limited, try later"    | 2031-05-13 10:05 | 1     |
    | could not be reached until 12:00      | 2031-05-13 12:00 | 1     |
    | could not be reached until 12:05      | 2031-05-13 12:05 | 0     |

Scenario: a reminder whose window closed unsent is a failure
  Given provider E could not be reached by any run from 2031-05-13 10:00 to 2031-05-13 12:00
  And the reminder run happened at 2031-05-13 12:05 Lisbon time
  When receptionist R of C opens C's reminder failures page
  Then the page lists "Rita Lopes", 2031-05-14 10:00, day-before, not sent
```

Black-box: none.

Depends on: Show staff a send we could not confirm.

---

### 13. Show managers each day's reminder figures for their clinic

As a manager, I need my clinic's reminders due, sent and failed per day,
so that I can tell whether reminders are working.

Out of scope: opening individual reminders (owner, t19).

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And manager M of C

Scenario: a day's figures count each reminder once by its last outcome
  Given on 2031-05-13 C had these day-before reminders: two sent, one rejected, one unclear, one not sent, one for a patient with no number
  And one rejected reminder on 2031-05-13 was sent after a receptionist fixed the number
  And one notice was sent on 2031-05-13
  And one reminder on 2031-05-13 was skipped because its window had closed before the clinic was switched on
  When M opens C's reminder figures page
  Then the row for 2031-05-13 shows due 7, sent 3, failed 4

Scenario Outline: a reminder counts on the clinic's local date of its due time
  Given a reminder at C fell due at <due at> Lisbon time and was sent
  When M opens C's reminder figures page
  Then the row for <day> shows sent 1

  Examples:
    | due at           | day        |
    | 2031-11-13 23:30 | 2031-11-13 |
    | 2031-11-14 00:30 | 2031-11-14 |

Scenario: a manager of another clinic cannot see these figures
  Given manager M2 of clinic C2 "Porto Clinic"
  When M2 opens C's reminder figures page
  Then the response is 403

Scenario: our team sees every clinic's figures
  Given clinic C2 "Porto Clinic"
  When a member of our team opens the reminder figures page
  Then the page shows rows for "Lisbon Central Clinic"
  And the page shows rows for "Porto Clinic"
```

- The page shows one row per local day for the last 7 days.

Black-box: the first and third scenarios (the figures page's boundary pair).

Notes: in November Lisbon is on UTC+00:00, so the outline's rows test
the local date. The east/west unit tests (utc-computation#test-east-and-west)
use clinics with zones fixed east and west of UTC.

Depends on: Show staff an appointment whose patient has no mobile
number; Retry a send that never reached the provider.

---

### 14. Let staff stop SMS for a patient who opts out

As a receptionist, I need to record that a patient wants no SMS, so that
we stop texting someone who asked us not to.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00

Scenario: an opted-out patient gets no SMS
  Given receptionist R of C ticked "no SMS" on P's record
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider E has received no SMS to "+351 912 345 678"

Scenario: an opted-out patient is on neither page
  Given receptionist R of C ticked "no SMS" on P's record
  And the reminder run happened at 2031-05-13 10:00 Lisbon time
  When receptionist R of C opens C's reminder failures page
  Then the page does not list "Rita Lopes"

Scenario: unticking restores reminders
  Given receptionist R of C ticked "no SMS" on P's record
  And receptionist R of C unticked it at 2031-05-13 09:00
  When the reminder run happens at 2031-05-13 10:00 Lisbon time
  Then provider E has received one SMS to "+351 912 345 678"
```

- The tick box is on the existing patient page, editable by the staff of
  the patient's clinic.

Black-box: none.

Constraints:
- An opted-out patient's due reminders are not counted in the figures.
- The tick box is a new field on the existing patient record, added by a
  migration that leaves every existing patient opted in.

Depends on: Show staff an appointment whose patient has no mobile number.

---

### 15. Resend a rejected reminder once staff fix the number

As a receptionist, I need a reminder to go out once I have fixed a
rejected number, so that the patient is still reminded if it is not too
late.

Acceptance:

```gherkin
Background:
  Given clinic C "Lisbon Central Clinic" in zone Europe/Lisbon, switched on for reminders
  And patient P "Rita Lopes" with mobile "+351 912 345 678"
  And a receptionist has booked P at C for 2031-05-14 10:00
  And provider E rejected "+351 912 345 678" at the 2031-05-13 10:00 run

Scenario Outline: a fixed number is reminded within the window
  Given receptionist R of C changed P's mobile to "+351 913 111 111" at <fixed at>
  When the reminder run happens at <run at> Lisbon time
  Then provider E has received <count> SMS to "+351 913 111 111"

  Examples:
    | fixed at         | run at           | count |
    | 2031-05-13 11:00 | 2031-05-13 11:05 | 1     |
    | 2031-05-13 11:58 | 2031-05-13 12:00 | 1     |
    | 2031-05-13 12:01 | 2031-05-13 12:05 | 0     |

Scenario: an unchanged number is not tried again
  When the reminder run happens at 2031-05-13 10:05 Lisbon time
  Then provider E has received exactly one SMS request to "+351 912 345 678" in total

Scenario: a changed number after an unclear send is not tried
  Given patient Q "João Reis" with mobile "+351 912 999 999"
  And a receptionist has booked Q at C for 2031-05-14 11:00
  And provider E gave no answer within 10 seconds to Q's reminder at the 2031-05-13 11:00 run
  And receptionist R of C changed Q's mobile to "+351 913 222 222" at 2031-05-13 11:30
  When the reminder run happens at 2031-05-13 11:35 Lisbon time
  Then provider E has received no SMS to "+351 913 222 222"
```

Black-box: none.

Depends on: Show staff a reminder the provider rejected; Retry a send
that never reached the provider.

---

## Dependency summary

```
0  Run the reminder job every 5 minutes, watched by an alert
└─ 1  Remind a patient by SMS the day before their appointment
   ├─ 3  Send each patient's SMS through the provider for their number's country
   │  └─ 4  Let our team change which provider a country uses
   ├─ 2  Remind a patient at 08:00 on the day of their appointment
   │  └─ 5  Send no reminders for a cancelled appointment
   │     └─ 6  Remind a moved patient of the new time, however many were moved
   └─ 8  Show staff a reminder the provider rejected
      ├─ 9  Show staff a send we could not confirm
      │  ├─ 11 Let staff clear a failure they have dealt with
      │  └─ 12 Retry a send that never reached the provider
      │     └─ 15 Resend a rejected reminder once staff fix the number
      └─ 10 Show staff an appointment whose patient has no mobile number
         └─ 14 Let staff stop SMS for a patient who opts out
7  Tell a patient when a time they were reminded of has changed: needs 6, 8 and 9
13 Show managers each day's reminder figures for their clinic: needs 10 and 12
```

Three stories can run in parallel once slice 1 lands, and each lane
starts with one of them:

- `sms_dispatch` lane: 3 → 4.
- `reminders.due_messages` lane: 2 → 5 → 6.
- Failure list lane: 8 → 9 → 11.

Every story that changes `reminders.due_messages` is serial with the
others that do, even across lanes: 2, 5, 6, 7, 10, 12, 14 and 15. Merge
them in the order of the dependency graph.
