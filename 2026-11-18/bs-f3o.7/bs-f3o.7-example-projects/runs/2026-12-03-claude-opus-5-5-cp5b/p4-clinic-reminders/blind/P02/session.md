# Session P02

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've started on the Goal phase. I couldn't find any code in the working directory: there's no `manage.py`, `README.md` or `CLAUDE.md`. I need the codebase before the architecture phase, because it settles the booking models, time zones and provider wiring.

**Draft story sentence**

> As a clinic owner, I need patients reminded by SMS before their appointments, so that fewer booked slots go unused.

**t1.** Who is the actor, and why do they want this? I see two options:
- **(a)** The clinic owner, so that fewer booked slots go unused (fewer no-shows).
- **(b)** The patient, so that they don't forget their appointment.

I'd pick (a), because you said the owners are the ones asking. If the reason is something else, like fewer calls to reception or a contractual promise, tell me the single reason that matters most.

**t2.** In one sentence: once this ships, what is true that isn't true today?

**t3.** Where is the codebase? Please give me a path I can read: the Django project root, or at least the app that holds appointments, clinics and patients.

**Proposed out-of-scope lines.** Strike any that are wrong:
- Patients replying to the SMS (to confirm, cancel or rebook) is not part of this.
- No channels other than SMS, such as email, push or voice.
- No reminders for anything except booked appointments: no recalls, follow-ups or marketing.
- This doesn't fix two receptionists booking the same slot. The reminders follow whatever booking the system holds.

Once the Goal is settled, I'll sort your eight items into checks on the reminder capability and separate features. Then I'll go through verification and design one numbered thread at a time.

## Turn 1 (owner)

t1: (a), the clinic owner, so that fewer booked slots go unused.

t2: Every patient at a clinic with reminders switched on gets one SMS 24 hours before and one at 08:00 clinic-local time on the day, each exactly once and matching the current booking, and managers can see per clinic how many were due, sent and failed each day.

t3: I can't share the codebase in this session. Work from the first prompt and my answers, and list any model or wiring assumptions in the file as open points.

Out-of-scope lines: all four are correct, keep them.

## Turn 2 (session)

The Goal is settled. The work builds code, so the architecture phase will run after this one. Next is **Verification**: how we'll know it works.

**Goal (settled)**
> As a clinic owner, I need patients reminded by SMS before their appointments, so that fewer booked slots go unused.

Your four out-of-scope lines stay as written.

**Calls** (correct any by its number):

- t4 (call): The tests that drive the entry point are written in Python, because "written in Python with Django".
- t5 (call): The black-box tests run Django, Postgres and the reminder sender for real, and stub both SMS providers at their HTTP boundary, because testing__black-box-integration#real-inside-stub-outside.
- t6 (call): Each provider gets consumer contract tests of only the requests and answers our code uses, because testing__contract#identify-what-you-use.
- t7 (call): Both provider adapters pass one shared compliance suite for the SMS-sender interface, because compliance-test-suites#two-implementations-one-contract.
- t8 (call): The decision whether a reminder is due takes "now" as data and is unit-tested without a clock, because time-in-tests#how-tests-get-times.
- t9 (call): The black-box tests control the clock, which is passed in where the reminder sender is built, because time-in-tests#controlled-clock-as-collaborator.
- t10 (call): Unit tests run in Python under pytest with pytest-django, because the session's pick: same language, standard Django test runner.
- t11 (call): The rules deciding what is sent, when and through which provider are proven in unit tests rather than through the entry point, because testing#push-tests-down.
- t12 (call): Each feature boundary gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.

I see two boundaries: **sending reminders** (driven by the background run, with bookings made through the receptionist pages) and the **managers' reminder report** (a page).

**Questions:**

**t13.** Nothing runs in the background today. How should the reminder sender run on your PaaS?
- (a) A management command that the PaaS scheduler runs every few minutes.
- (b) A second, always-on worker process that runs a pass every minute and uses Postgres as its queue.
- (c) A task queue such as Celery with a broker.

I'd pick (b). It needs no new infrastructure apart from the process, and it can hit 08:00 to the minute. Option (a) depends on how fine-grained your scheduler is. Which does your PaaS support, and which do you want?

**t14.** What does the patient do with a reminder SMS next? My guess: they read the date, time and clinic, and phone the clinic if they can't come. That means the SMS carries the clinic's name, the appointment's local date and time, and the clinic's phone number.

**t15.** What does a receptionist do with a failed reminder next? My guess: they see it listed for their clinic with the patient, the appointment and the reason. They call the patient and correct the number. If the reminder is still due, it is then retried.

**t16.** What does a manager do with a day's due/sent/failed counts for their clinic next? My guess: when "failed" or "due but not sent" isn't zero, they open the list of those reminders for that day.

**t17.** The unhappy black-box scenario for sending. These are the top two failures, both wrong results that send the patient to the wrong place in time:
- (a) A moved appointment's reminder goes out for the old time. Bulk moves when a doctor is ill make this the most frequent case.
- (b) A cancelled appointment still gets a reminder, so the patient turns up for nothing.

I'd pick (a). Which do you want?

**t18.** The unhappy scenario for the report: is a manager tied to one clinic (or a set of clinics) in the app today? If so, I'd pick "a manager cannot see another clinic's counts", because exposure ranks highest. If managers see every clinic, I'd pick wrong counts instead: a reminder for a cancelled appointment counted as due.

**t19.** Do you approve these happy-path drafts?

```gherkin
Scenario: a booked patient gets the 24-hour reminder
  Given clinic C with reminders switched on
  And patient P with phone number "+33 6 12 34 56 78"
  And a receptionist booked P at C for 2027-03-10 14:00 clinic time
  When it is 2027-03-09 14:00 clinic time
  Then the Europe provider has received one SMS to "+33 6 12 34 56 78"
  And its text holds "14:00"

Scenario: a manager sees the day's reminder counts
  Given clinic C with reminders switched on
  And on 2027-03-09 one reminder at C was sent and one failed
  When C's manager opens C's reminder report for 2027-03-09
  Then the report shows due 2, sent 1, failed 1
```

## Turn 2 (owner)

t4–t12: no corrections, the calls stand.
t13: your call, tell me what you pick and why.
t14: yes. The SMS shows the clinic name, the local date and time, and the clinic's phone number, and the patient phones if they can't come.
t15: yes. Staff see failed reminders in a list on the clinic's admin page, with the patient, the appointment and the reason. They call the patient, fix the number, and the reminder is retried if it is still due.
t16: yes. When failed or "due but not sent" isn't zero, they open the list of those reminders for that day.
t17: (a), the moved appointment's reminder going out for the old time.
t18: yes, each manager is tied to their own clinic or set of clinics. Use "a manager cannot see another clinic's counts".
t19: approved, both drafts.

## Turn 3 (session)

The verification phase is done. You handed t13 back, so t20 below records my pick for it. Next is the **architecture** phase. Below are the decisions that the prompt, your answers or a rule already settle, then the questions only you can answer. I won't draft any stories until every question is answered.

**Calls** (correct any by its number):

- t20 (call): The reminder sender runs as a second always-on worker process that makes a pass every minute and uses Postgres as its queue, because the session's pick, owner deferred: no broker, exact to the minute.
- t21 (call): The feature adds a reminders capability, because domain-first-packaging#identify-domains.
- t22 (call): That capability is named `reminders`, because the prompt says "SMS reminders for patients" and uses that one noun for it throughout.
- t23 (call): Sending an SMS through a provider is a capability of its own, apart from reminders, because domain-first-packaging#identify-domains.
- t24 (call): The managers' report belongs to `reminders`, because "Managers can see whether reminders are working".
- t25 (call): The staff list of failed reminders belongs to `reminders`, because t15.
- t26 (call): Appointments, patients and clinics stay owned by the existing booking code, and `reminders` only reads them, because boundary-communication#single-owner.
- t27 (call): `reminders` reads appointments only through a query that the booking code exports, never from its tables, because boundary-communication#remove-back-doors.
- t28 (call): The worker is the coordinating layer that calls booking, `reminders` and the SMS sender, and none of them imports another, because domain-first-packaging#no-sibling-domain-imports.
- t29 (call): Deciding which reminders are due is a pure function of the appointments, the reminders already recorded and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t30 (call): The worker's pass receives its clock, the booking query, the reminder store and the SMS sender fully set up, because testing__unit#collaborators-received-set-up.
- t31 (call): Both providers sit behind one SMS-sender interface, because "We want to be able to switch providers".
- t32 (call): Each provider adapter turns its provider's HTTP answers into our own outcomes, so no provider code is seen above it, because failure-identity#translate-at-entry.
- t33 (call): `reminders` exports only what the worker and the pages call, because intentionally-public#default-unexported.
- t34 (call): The function that picks due reminders is exported as `reminders.find_due`, because domain-first-packaging#exports-extend-package-name.
- t35 (call): Reminders are worked out from the appointments' current state on every pass, so a move or cancellation needs no action when it is made, whether single or bulk, because the session's pick: bulk moves need no bookkeeping.
- t36 (call): The pass first stores its decision to send a reminder, because design-for-replay#act-only-after-stored.
- t37 (call): The pass calls the provider only after that decision is stored, because design-for-replay#act-only-after-stored.
- t38 (call): The pass then stores the provider's answer as a record of its own, because design-for-replay#outside-effect-once-per-event.
- t39 (call): A decision that has a stored answer is never sent again, because design-for-replay#outside-effect-once-per-event.
- t40 (call): The clinic's own time zone decides when the morning reminder goes out, because "at 08:00 on the day of the appointment, in the clinic's local time".
- t41 (call): An appointment's start is kept as the clinic's local date and time plus the zone's name, because utc-computation#utc-unless-one-zone-matters.
- t42 (call): The first reminder is due 24 elapsed hours before the start, because "24 hours before their appointment".
- t43 (call): A day in the report is the clinic's local day, because utc-computation#utc-unless-one-zone-matters.
- t44 (call): Every other instant, such as when a reminder was sent, is kept in UTC, because utc-computation#convert-to-utc-on-entry.
- t45 (call): A clinic's reminders go out only while that clinic's reminder switch is on, because "We roll this out clinic by clinic".
- t46 (call): The switch is named `sms_reminders`, and true means the clinic's reminders are sent, because flag-your-changes#name-and-classify-flag.
- t47 (call): The switch is turned on for one clinic first and then widened clinic by clinic, because flag-your-changes#activate-progressively.
- t48 (call): Each slice below ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t49 (call): Any change to how appointment times are stored is its own structural story, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t50 (call): The worker logs one structured event per pass and one per provider answer, because dont-fly-blind#no-failure-signals.
- t51 (call): The health signal counts reminders that were due but not sent, not only those sent, because dont-fly-blind#vanity-metrics.
- t52 (call): The feature's reasoning is kept once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t53 (call): Once a rejected number is corrected, the reminder is sent again if it is still due, because t15.
- t54 (call): A manager sees the report only for the clinics they are tied to, because t18.
- t55 (call): Failed reminders are listed on the clinic's admin page, because t15.
- t56 (call): A slice 0 proves that the new worker process runs on the PaaS, because thin-vertical-slice#needs-slice-zero.
- t57 (call): The feature is cut by part, and each part is its own vertical slice, because thin-vertical-slice#one-slice-not-split.
- t58 (call): The 24-hour reminder is slice 1, because "1. Each patient gets a reminder 24 hours before their appointment".

The proposed slices are below; t62 settles which provider slice 1 uses:
- **Slice 0:** the worker runs.
- **Slice 1 (vertical):** the 24-hour reminder through one provider, at clinics that have the switch on.
- **Slice 2 (vertical):** the 08:00 reminder.
- **Slice 3 (vertical):** the second provider and changing a region's provider.
- **Slice 4 (vertical):** staff find out about failures and fix them.
- **Slice 5 (vertical):** the managers' report.

**Questions** (each needs your answer):

**t59.** What should the SMS-sending capability be called?
- `sms`: names the channel the way you and the clinics do, and `sms.send` and `sms.Provider` read well. It can read like a protocol library.
- `texting`: plain words for what it does. It's slightly informal.
- `messaging`: suggests email and chat too, which are out of scope. Misleading.
- `outbound_sms`: precise about direction. It's long, and inbound SMS is out of scope anyway.
- `phone_messages`: vague, and could mean voicemail.

I'd pick `sms`, per domain-first-packaging#name-for-domain.

**t60.** Does choosing the provider for a number belong to the SMS capability or to `reminders`? I'd pick the SMS capability, so any future SMS is routed the same way.

**t61.** How is a patient's region decided, and how is the provider changed?
- (a) By the phone number's country calling code, through a routing table you edit in Django admin. The table maps country codes to a provider and has a default.
- (b) By the clinic's country.
- (c) By the patient's address.

I'd pick (a).

**t62.** Which provider should slice 1 send through? I'd pick the Europe provider. Until slice 3 lands, a number with no route is not sent and is recorded with the reason "no provider for the number's region".

**t63.** Does the app already send SMS through either provider today? If so, for what?

**t64.** Do both providers accept an idempotency key or client reference, so that a repeated request with the same key sends nothing twice?

**t65.** What should happen when a provider times out, or the worker stops mid-call, so we don't know whether the SMS went out?
- (a) Never resend. Record it as "not confirmed", count it as failed and list it for staff.
- (b) Resend with the idempotency key, if t64 says both providers support one. Otherwise (a).
- (c) Resend and accept a rare duplicate.

I'd pick (b), falling back to (a). Option (c) breaks your "never twice".

**t66.** Do you approve this table of provider answers?

| Provider answer | Recorded as | Tried again? |
|---|---|---|
| Accepted | sent | — |
| Number rejected | failed, "number rejected" | only after the number changes (t53) |
| Request never reached the provider (connection refused) | not sent | next pass, while still due |
| Rate limited | not sent | next pass, while still due |
| Our credentials refused | not sent, operator alerted | next pass, while still due |
| Timeout, or a server error after the request was sent | per t65 | per t65 |
| Patient has no phone number | failed, "no phone number" | after a number is added |

**t67.** What counts as "the same reminder"? I'd pick the same appointment, the same kind (24-hour or morning) and the same start time. So an appointment moved away and later moved back to its original time doesn't get that reminder a second time.

**t68.** Suppose a reminder already went out and the appointment is then moved or cancelled. Does the patient get an SMS saying so?
- (a) No. Reminders for the new time go out as normal, and reception tells the patient as it does today.
- (b) Yes, a "moved to …" or "cancelled" SMS.

I'd pick (a).

**t69.** What if a reminder's due time had already passed when the appointment was booked or moved? For example, a booking made 10 hours ahead, or one made at 10:00 for 14:00 the same day. I'd pick: that reminder is skipped.

**t70.** Suppose the worker was down and a reminder is overdue. I'd pick:
- The 24-hour reminder is still sent until the same appointment's 08:00 reminder falls due. After that it's dropped and counted as "due but not sent".
- The 08:00 reminder is still sent until the appointment starts.

**t71.** Should an appointment starting at or before 08:00 get a morning-of reminder? I'd pick no.

**t72.** What language is the SMS written in? I'd pick a language setting per clinic, with one fixed text per language that you maintain. The date and time are written the clinic's local way. Which languages do you need at launch?

**t73.** Can a patient opt out of SMS reminders? I'd pick: staff can mark a patient "no SMS reminders". Such a patient gets none, and their reminders don't count as due.

**t74.** Does each clinic record its time zone in the app today? If not, I'd pick adding a required zone setting per clinic, which must be filled in before the clinic's switch can be turned on.

**t75.** How are appointment start times stored today: as UTC instants (Django's `USE_TZ` default) or as local times? If you don't know, I'll record it as an assumption.

**t76.** Is `sms_reminders` a permanent clinic setting, or a rollout flag that is removed once every clinic has it? I'd pick permanent, because your t2 answer says "a clinic with reminders switched on".

**t77.** Should we use the providers' delivery reports (callbacks saying whether the SMS reached the phone)? I'd pick no: "sent" means the provider accepted it.

**t78.** Apart from sending each SMS, does the feature change anything at the providers, such as contact lists, opt-out lists or sender IDs? I'd pick nothing.

**t79.** What does your team use to get alerted today (an error tracker, the PaaS's metrics, something else)? I'd pick an alert in that tool when no pass has finished for 5 minutes, or when a reminder is still unsent 15 minutes after it was due.

**t80.** How long are reminder records kept? They hold the phone number and the text that was sent. I'd pick: as long as the appointment record, removed with it.

**t81.** Are patients' phone numbers stored in international form (with a country code)? If some aren't, I'd pick reading them with the clinic's country code.

## Turn 3 (owner)

t59: Your call, tell me what you pick and why.
t60: Your call, tell me what you pick and why.
t61: (a), by the number's country code, with a routing table we edit in Django admin.
t62: The Europe provider, since the first clinics are the two in Lisbon.
t63: No, the app sends no SMS today.
t64: Neither provider guarantees that a repeated request with the same reference is sent only once.
t65: (a). A duplicate annoys patients more than an occasional missed reminder.
t66: Approved.
t67: Yes, same appointment, same kind, same start time.
t68: (a).
t69: Yes, skip it. A booking made less than 24 hours ahead gets only the 08:00 reminder, if 08:00 is still ahead.
t70: Agreed on both.
t71: No.
t72: One fixed text per language, set per clinic. The launch languages are not decided yet, so leave that to a later decision.
t73: Yes, as you describe.
t74: Yes. Each clinic has one time zone, set on the clinic.
t75: As UTC instants, the Django default. Appointments are booked in the clinic's local time.
t76: Your call, tell me what you pick and why.
t77: No. "Sent" means the provider accepted it.
t78: Nothing.
t79: We use an error tracker (Sentry). Your alerts there are fine.
t80: As long as the appointment record, removed with it.
t81: Not all of them. Read those with the clinic's country code.

## Turn 4 (session)

You handed t59, t60 and t76 back, so I picked for them (t82–t84). Your answers also settle several more design points, listed below. I have five questions left (t99–t103) and then the file name (t104). After that I'll draft all the stories in one go.

**Calls** (correct any by its number):

- t82 (call): The SMS-sending capability is named `sms`, because the session's pick, owner deferred: matches how clinics name it.
- t83 (call): Choosing the provider for a number belongs to `sms`, because the session's pick, owner deferred: future texts route the same way.
- t84 (call): `sms_reminders` is a permanent per-clinic setting and is never removed, because flag-your-changes#name-and-classify-flag; not a rollout flag: t2 keeps a per-clinic switch.
- t85 (call): Postgres refuses a second send decision for the same appointment, kind and start, because t67.
- t86 (call): No shared sending framework is built beyond the one provider interface, because earned-abstraction#keep-duplication-under-three.
- t87 (call): A decision is tried again only when its last answer was "never reached the provider", "rate limited" or "credentials refused", because t66.
- t88 (call): A decision that still has no answer when the pass that made it ends is recorded as "not confirmed" and never sent again, because t65.
- t89 (call): A provider call with no answer within 10 seconds counts as a timeout, because the session's pick: well inside a one-minute pass.
- t90 (call): Both reminder kinds use the one text of the clinic's language, and that text carries the date, because t72.
- t91 (call): Your team sets each clinic's language in Django admin, because the session's pick: same place as the routing table.
- t92 (call): A reminder skipped because its due time had passed at booking is not counted as due, because t69.
- t93 (call): A patient marked "no SMS reminders" has no reminders due, because t73.
- t94 (call): Opening another clinic's report or failed list returns status 403, because the session's pick: Django's default for denied permission.
- t95 (call): A "credentials refused" answer raises a Sentry alert, because t79.
- t96 (call): A structural story converting stored appointment starts to clinic-local time lands before the 24-hour reminder, because t41.
- t97 (call): Slice 1 is cut by layer, behind the switch while it is off: 1a is `sms` with routing and the Europe provider, and 1b is the 24-hour reminder, because thin-vertical-slice#one-slice-not-split.
  - Size reason: about 800 changed lines uncut, against about 500.
- t98 (call): Opting a patient out is its own vertical slice, because thin-vertical-slice#one-slice-not-split.
- t99 (call): Test dates sit in 2031, far from any run date, so the approved drafts move from 2027 to 2031 with nothing else changed, because time-in-tests#fixed-times-far-from-boundaries.

**Slices now:**
- **Slice 0:** the worker runs.
- **Structural:** appointment starts are stored as clinic-local time.
- **Slice 1a (horizontal):** `sms` routing and the Europe provider.
- **Slice 1b (vertical):** the 24-hour reminder.
- **Slice 2 (vertical):** the 08:00 reminder.
- **Slice 3 (vertical):** the rest-of-world provider and changing routes.
- **Slice 4 (vertical):** provider failures. Staff see them, and the safe ones are retried.
- **Slice 5 (vertical):** the managers' report.
- **Slice 6 (vertical):** opting a patient out.

**Questions:**

**t100.** t70 says an overdue 24-hour reminder still goes out "until the 08:00 reminder falls due". An appointment starting at or before 08:00 has no 08:00 reminder (t71). How long does its overdue 24-hour reminder stay sendable? I'd pick: until the appointment starts.

**t101.** Which failed reminders does the staff list on the clinic's admin page show? I'd pick:
- It shows those whose appointment hasn't started yet, the soonest appointment first.
- A reminder leaves the list once it is sent on a retry or its appointment starts.
- The manager's per-day list (t16) is the same list narrowed to one day, showing both failed and not sent.

**t102.** Are receptionists tied to clinics the same way managers are (t18), so they see only their own clinics' failed lists? I'd pick yes.

**t103.** Which days can a manager open in the report? I'd pick any day from when the clinic's switch was turned on up to today.

**t104.** Does each clinic record its country or calling code today, which t81 needs for numbers without a country code? If not, I'd pick adding a calling-code setting on the clinic that must be filled in before its switch can be turned on.

**t105.** What should the stories file be called, and where should it go? I'd pick `sms-reminders.md` in the working directory.

## Turn 4 (owner)

t100: Yes, until the appointment starts.

t101: Yes, as you describe: not-yet-started appointments, soonest first; a reminder leaves the list when it is sent on retry or its appointment starts; the manager's per-day list is that list narrowed to one day, showing failed and not sent.

t102: Yes, receptionists see only their own clinics' failed lists.

t103: Any day from when the clinic's switch was turned on up to today.

t104: No, clinics don't record a country or calling code today. Add the calling-code setting, and require it before the switch can be turned on.

t105: Put the design and all the stories in one markdown file, `sms-reminders.md`, in the working directory.

No corrections to t82–t99.

## Turn 5 (session)

I've written the design and all ten stories to `sms-reminders.md` in the working directory.

The file has one epic section followed by the stories:
- **Epic:** goal, out of scope, glossary, assumptions about the code, open decisions, verification, and architecture.
- **Stories:** each says which slice it is, has scenarios with dates in 2031, and ends with a black-box line.
- **Dependency summary:** at the end.

Every design choice is a table row naming its source: the strategy step, your answer by thread number, or your prompt's words in quotes. The four tests that must pass before the feature is done are the epic's two pairs: the 24-hour reminder plus a moved appointment for sending, and the report counts plus another clinic's report refused.

**Stories:**
- **S0** (slice 0): the worker runs beside the web process.
- **S-A** (structural): appointment starts are stored as clinic-local time.
- **S1a:** a text goes through the provider routed for its country code.
- **S1b:** the 24-hour reminder.
- **S2:** the 08:00 reminder.
- **S3:** choosing the provider per country.
- **S4:** staff see failed reminders, and the safe ones are retried.
- **S5:** the managers' daily report.
- **S6:** opting a patient out.

S0, S-A and S1a can run in parallel. S3 can run beside everything after S1b. The rest run one after another because they all change `find_due`.

**Still open:**
- **O1, launch languages and their texts (t72).** This blocks switching on any clinic, but not building anything.
- **Assumptions A1–A7** are facts the code would settle. The one most likely to cost work is A4: whether the booking code records when an appointment got its current start. If it doesn't, S1b adds it.

**Problems I found while drafting:**
- S1b, S4 and S5 each have more than five scenarios, a warning sign for size. I kept them whole because phase 3's cut doesn't allow splitting a slice by rule.
- I couldn't run the `workflow:feedback` review step because no skill tool is available here, so there's no feedback counts line.

**Questions:**

**t106.** S6's second scenario assumes something you haven't decided. A receptionist removes a patient's opt-out after their 24-hour reminder's due time has passed. Does that reminder still go out late, inside its usual late window? I'd pick no: it was never due while the patient was opted out, so only reminders falling due after the mark is removed go out. That's how the draft reads now.

**t107.** Please review `sms-reminders.md`. Do you approve the stories as written, or which should change?

## Turn 5 (owner)

t106: Agreed, no late send. Only reminders that fall due after the opt-out is removed go out. Missing one is acceptable; sending one late and unexpectedly is not what we want.

t107: Approved as written. DONE

## Turn 6 (session)

`sms-reminders.md` is final. I added your t106 answer in two places: as a row in the architecture section's rules table, and as the source on S6's note. When a patient's opt-out is removed, only reminders that fall due afterwards go out, and nothing is sent late.

Two things remain open, and both are written in the file:
- **O1, the launch languages and their texts:** this doesn't stop any story being built, but no clinic can have reminders switched on until its language has a text.
- **Assumptions A1–A7 about your code:** whoever implements the stories should check these first. A4 is the one most likely to add work: whether the booking code records when an appointment got its current start. If it doesn't, S1b adds that.

The stories haven't been filed anywhere else.

## Turn 6 (owner)

DONE

