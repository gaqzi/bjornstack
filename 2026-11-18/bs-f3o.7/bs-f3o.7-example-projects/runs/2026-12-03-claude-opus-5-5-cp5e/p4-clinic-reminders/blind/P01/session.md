# Session P01

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find the app's code: there's no `manage.py` in the working directory, and I can't list directories from here. So before going further I need you to tell me where the code is, along with the questions below.

We're in phase 1 (Goal). Please answer each one as "t<n>: ...".

**t1.** Where is the Django codebase? I need it for the entry points, the `Appointment`/`Clinic`/`Patient` models, the bulk-move view and how providers are wired today.
- Options: a path I can read, or "there is no code yet, design against the description."
- My pick: give me the path. The stories will name real views and models from it.

**t2.** Why do owners want SMS reminders? I'm asking for the single reason, which becomes the outcome.
- Options:
  - (a) fewer patients miss appointments, so slots aren't wasted
  - (b) less reception time spent phoning patients
  - (c) patients turn up on time
- My pick: (a).

**t3.** Who is the actor in the feature sentence?
- Options:
  - (a) the clinic owner: *As a clinic owner, I need each patient reminded of their appointment by SMS, so that fewer appointments go missed.*
  - (b) the patient: *As a patient, I need an SMS reminder before my appointment, so that I don't forget it.*
- My pick: (a), since owners are the ones asking and they pay for the SMS.

**t4 (call):** Items 6 (staff can find out about failures) and 7 (managers can see whether reminders work) are checks on the reminder capability, not separate features, because `SKILL.md, 1. Goal` sorts as a check anything nobody would want without the capability, and nobody wants failure visibility for reminders that don't exist.

**t5 (call):** Items 1 and 2 (the 24-hour reminder and the 08:00 reminder) are two kinds of one capability, not two features, because `SKILL.md, 1. Goal` says "a kind, case or trigger of the same capability, such as … another reminder, is a part of this feature."

**t6.** Proposed out-of-scope lines. Strike or keep each one:
- (a) Patients replying to the SMS to confirm or cancel.
- (b) Reminders by email, push or any channel other than SMS.
- (c) Owners or clinics editing the reminder wording themselves.
- (d) Stopping two receptionists from booking the same slot. That race is noted, but fixing booking itself isn't part of this feature.
- My pick: keep all four.

**t7.** Exit test: in one sentence, what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: There's no code for you to read here; design against the description.
t2: (a), fewer missed appointments so slots aren't wasted.
t3: (a), the clinic owner.
t4: Agreed.
t5: Agreed.
t6: Keep all four.
t7: Patients at the two Lisbon clinics get their 24-hour and 08:00 SMS reminders exactly once, matching their current appointment, without staff doing anything.

## Turn 2 (session)

Phase 2, Verification, is how we'll know this works. These calls are settled by the prompt or a rule. Reply "t<n>: ..." to correct any of them.

- **t8 (call):** The black-box tests run Django, Postgres and the reminder sending pass for real, and stub both SMS providers at their HTTP APIs, because testing__black-box-integration#real-inside-stub-outside.
- **t9 (call):** The black-box tests are written in Python, because "written in Python with Django and Postgres".
- **t10 (call):** Unit tests run in Python under pytest with pytest-django, because the session's pick: standard Django harness, plain functions.
- **t11 (call):** Each provider gets consumer contract tests covering only the send call and the replies our code acts on, because testing__contract#identify-what-you-use.
- **t12 (call):** Both provider adapters, and any fake provider that keeps state, pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
- **t13 (call):** Which reminders are due, and the instant each one falls on, are unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
- **t14 (call):** The black-box tests pass a clock they control into the sending pass where the test builds it, because time-in-tests#controlled-clock-as-collaborator.
- **t15 (call):** The pair is one happy and one unhappy scenario for the reminder boundary, because testing__black-box-integration#one-happy-one-unhappy.

Questions. Each needs your answer.

**t16.** The app runs nothing in the background today, so something has to wake up and send due reminders. What can your PaaS run?
- Options:
  - (a) a scheduled job (cron) that runs a Django management command every minute
  - (b) a second, always-on worker process
  - (c) both are available
- My pick: (a), if your PaaS offers it, because it's the least new infrastructure.

**t17.** Why are the providers split by region?
- Options:
  - (a) data protection: European patients' numbers must stay with the European provider
  - (b) cost or deliverability only
- My pick: (a). It changes how bad a wrong-provider send is.

**t18.** Which failure is the one unhappy black-box scenario?
- Options:
  - (a) A European patient's reminder goes out through the rest-of-world provider. That's data exposure if t17 is (a).
  - (b) After a bulk move, a patient still gets a reminder for the old time. That's a wrong result: the patient shows up at the wrong time.
- My pick: (a) if t17 is (a), and (b) if t17 is (b).

**t19.** What decides a patient's region?
- Options:
  - (a) the country code of the patient's mobile number
  - (b) the clinic's country
- My pick: (a), because that's where the SMS is delivered.

**t20.** What does the patient do with the reminder SMS next?
- My pick: they read it and come, or phone the clinic. Nothing comes back into the system, since replies are out of scope (t6).

**t21.** What does the receptionist do with a failed reminder next (timeout or rejected number)?
- Options:
  - (a) phone the patient, then mark it dealt with
  - (b) correct the number, and the system sends that reminder again
  - (c) only see it
- My pick: (b).

**t22.** What does the manager do with the "are reminders working" view next?
- My pick: they compare sent and failed counts per clinic per day, and tell whoever supports the app when failures rise. Nothing else happens in the system.

**t23.** Do you approve this happy-path draft?

```gherkin
Scenario: a booked patient gets both reminders, each once
  Given clinic "Lisboa Centro" in zone Europe/Lisbon with reminders switched on
  And patient P with mobile "+351912345678"
  And on 2027-03-01 a receptionist booked P at "Lisboa Centro" for 2027-03-10 15:00
  When time runs from the booking until 2027-03-10 15:00 Lisbon time
  Then the European provider received exactly two messages for "+351912345678"
  And the first is the 24-hour reminder, sent on the first pass at or after 2027-03-09 15:00 Lisbon time
  And the second is the day-of reminder, sent on the first pass at or after 2027-03-10 08:00 Lisbon time
```

After this I'll move on to the architecture questions: what to call each part of the system, timeouts and retries, late bookings, the message wording, and the per-clinic rollout switch.

## Turn 2 (owner)

t16: (c), both are available on our PaaS; which one to use is your call, tell me what you pick and why.
t17: (a), data protection: European patients' numbers must stay with the European provider.
t18: (a), a European patient's reminder going out through the rest-of-world provider.
t19: (a), the country code of the patient's mobile number.
t20: Yes, they read it and come, or phone the clinic; nothing comes back into the system.
t21: (b) for a rejected number: staff see it in the list on the clinic's admin page, correct the number, and the system sends that reminder again if it's still before the appointment. For a timeout, staff only see it in that list and phone the patient if they want; no automatic resend, because a duplicate is worse than a missed reminder.
t22: Yes. Per clinic, per day, they see how many reminders were due, sent and failed, and they tell support when failures rise.
t23: Approved.

## Turn 3 (session)

Phase 3 is the architecture. Below are the calls, each settled by your answers, the prompt or a rule. Reply "t<n>: ..." to rework any of them. After the calls come the questions I need answered before I draft any story.

**Calls**

- **t24 (call):** The sending pass runs as a PaaS scheduled job that calls a Django management command every minute, because t16 handed the choice back (the session's pick, owner deferred); not a worker: another process to keep alive.
- **t25 (call):** Slice 0 proves only that this scheduled job runs on the PaaS and logs each pass, because thin-vertical-slice#needs-slice-zero.
- **t26 (call):** Reminders is a capability of its own, because domain-first-packaging#identify-domains.
- **t27 (call):** That capability is named `reminders`, because the prompt uses one noun, "reminder", for it throughout.
- **t28 (call):** Sending a text through a provider is a capability of its own, apart from reminders, because domain-first-packaging#identify-domains.
- **t29 (call):** `reminders`, the sending capability and booking never import each other; the sending pass coordinates them, because domain-first-packaging#no-sibling-domain-imports.
- **t30 (call):** Booking owns appointments, and `reminders` reads them only through booking's public functions, because boundary-communication#single-owner.
- **t31 (call):** `reminders` owns each reminder's record and outcome, and the staff list and manager view read them only through `reminders`, because boundary-communication#remove-back-doors.
- **t32 (call):** Working out which reminders are due, which region a number belongs to and the message text are pure functions that take "now" as input, because compute-or-coordinate#logic-apart-from-collaborators.
- **t33 (call):** The sending pass receives its clock, its appointment reader and its per-region senders already set up, because testing__unit#collaborators-received-set-up.
- **t34 (call):** Each provider is its own adapter behind one send interface, and the two adapters share no code, because earned-abstraction#keep-duplication-under-three.
- **t35 (call):** Before calling a provider, the pass stores a "sending" record keyed by appointment, reminder kind and appointment start, and a unique key stops a second pass claiming it, because design-for-replay#act-only-after-stored.
- **t36 (call):** Each provider outcome is stored as its own record after the call, and the pass skips any reminder that already has a record, because design-for-replay#outside-effect-once-per-event.
- **t37 (call):** A crash between the provider call and storing the outcome leaves that reminder as "outcome unknown", and it is never resent, because t21: "a duplicate is worse than a missed reminder".
- **t38 (call):** The feature changes nothing at the providers beyond sending messages, because "Owners want SMS reminders for patients".
- **t39 (call):** The 08:00 reminder is worked out in the clinic's zone, which is passed in as an input, because utc-computation#utc-unless-one-zone-matters.
- **t40 (call):** An appointment's start is kept as local date and time plus the clinic's zone name, and converted to UTC only when a reminder time is worked out, because utc-computation#utc-unless-one-zone-matters.
- **t41 (call):** The 24-hour reminder falls exactly 24 hours before the appointment's start, because "a reminder 24 hours before their appointment"; not same clock time the day before: the prompt says hours.
- **t42 (call):** Every other instant (now, sent-at, record times) is UTC from the moment it enters, because utc-computation#convert-to-utc-on-entry.
- **t43 (call):** Each provider adapter translates the provider's errors into our own "number rejected" and "outcome unknown" failures, because failure-identity#translate-at-entry.
- **t44 (call):** A pass records each reminder's failure separately, so one failure never stops the others, because failure-identity#split-by-what-caller-acts-on.
- **t45 (call):** Rollout is a per-clinic switch, because "We roll this out clinic by clinic".
- **t46 (call):** The switch is named `sms_reminders`, and true means reminders go out for that clinic, because flag-your-changes#name-and-classify-flag.
- **t47 (call):** It goes on first for the two Lisbon clinics and then widens one clinic at a time, because flag-your-changes#activate-progressively.
- **t48 (call):** Each slice ships and rolls back on its own, and turning a clinic's switch off is the fast rollback, because many-more-much-smaller-steps#shared-rollback-fate.
- **t49 (call):** No story mixes reorganising code with new behaviour, because many-more-much-smaller-steps#mixed-structural-behavioral.
- **t50 (call):** Each pass and each send outcome emits a structured log event, because dont-fly-blind#no-failure-signals.
- **t51 (call):** The health signal is the number of reminders past due and still unsent, not the number sent, because dont-fly-blind#vanity-metrics.
- **t52 (call):** `reminders` exports only the sending pass, the staff failure list and the daily counts, because intentionally-public#default-unexported.
- **t53 (call):** The feature's reasoning is written once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- **t54 (call):** The feature is cut into one vertical slice per part the prompt names, because thin-vertical-slice#one-slice-not-split.
- **t55 (call):** Slice 1 is the 24-hour reminder, because the prompt lists it first: "1. Each patient gets a reminder 24 hours before their appointment".

**Questions.** Each one needs your answer.

**t56.** What do we call the capability that sends a text through a provider? I recommend `sms`, per domain-first-packaging#name-for-domain: it names exactly what it's responsible for, and other channels are out of scope (t6).

| Name | What it stresses | Where it misleads |
|---|---|---|
| `sms` | the channel, exactly | nothing, while SMS is the only channel |
| `texting` | plain-language sending | sounds informal; hides the provider routing |
| `messaging` | outgoing messages in general | suggests chat, email or two-way |
| `outbox` | messages waiting to go out | suggests a stored queue, which this isn't |
| `dispatch` | the act of sending | says nothing about what is sent |

**t57.** Does any code call either SMS provider today, or do you only have the accounts?
- My pick: accounts only.

**t58.** Do clinics store a time zone today? And is an appointment's start stored as a UTC instant or as local time?
- My pick: clinics have no zone yet, and starts are stored as UTC. If so, a story adds the clinic zone and t40 changes how starts are stored.

**t59.** Are patients' mobile numbers stored in international form, like "+351912345678"?
- Options:
  - (a) yes
  - (b) mixed, in which case region is decided from the clinic's country code when a number has none
- My pick: (a).

**t60.** Two facts about each provider:
- Does it accept an idempotency key or client reference?
- Does it reject a number in its reply to the send call, or later through a callback?
- My pick: no key, and the rejection comes in the reply.

**t61.** What about a failure where the message definitely didn't leave, such as connection refused or rate-limited before the provider accepted it?
- Options:
  - (a) Try again on each later pass until the reminder's window closes. The window closes when the next reminder kind falls due or the appointment starts.
  - (b) Treat it like a timeout and never resend.
- My pick: (a).

**t62.** What about late bookings? Say a booking is made, or an appointment moved, after a reminder's time has already passed.
- Options:
  - (a) Skip that reminder. Later reminders still go out.
  - (b) Send it straight away.
- My pick: (a), because the patient just spoke to the clinic.

**t63.** What if the app was down and a reminder's time passed while nothing ran?
- Options:
  - (a) Send it on the first pass after recovery, unless its window has closed (as in t61).
  - (b) Drop it.
- My pick: (a).

**t64.** A reminder already went out, and then the appointment is moved or cancelled. What happens?
- Options:
  - (a) Nothing further. A sent reminder is never repeated, even for the new time.
  - (b) A moved appointment's reminders follow the new time. The patient may get a second 24-hour reminder, naming the new time. A cancellation sends nothing.
  - (c) Like (b), plus a "moved" or "cancelled" SMS when a reminder for the old time already went out.
- My pick: (b).

**t65.** A patient has no mobile number, or one we can't place in any region.
- Options:
  - (a) Record it as failed with the reason "no usable number", show it on the staff list and count it as failed.
  - (b) Skip it silently.
- My pick: (a).

**t66.** Who writes the message, and in which language?
- Options:
  - (a) One wording per clinic country language, written by us, naming the clinic, the date and the local time.
  - (b) One English wording for all.
- My pick: (a), with the Portuguese wording first, for Lisbon.

**t67.** "Change which provider that is": what does a change look like?
- Options:
  - (a) A setting per region, changed in Django admin without a deploy, choosing among the adapters we've built. A European number can only ever go to a provider marked as approved for Europe.
  - (b) A code change and a deploy.
- My pick: (a).

**t68.** Who turns a clinic's `sms_reminders` switch on? And once every clinic has it, does any clinic ever turn reminders off?
- Options:
  - (a) Our support staff turn it on in Django admin. It's a rollout flag, removed when every clinic is on.
  - (b) Clinic owners turn it on themselves. It stays as a per-clinic setting.
- My pick: (a).

**t69.** Who sees what?
- My pick:
  - A clinic's receptionists see only that clinic's failure list.
  - A manager sees the daily counts for the clinics they manage.
  - Nobody else sees either.

**t70.** Where should the health signal go (reminders past due and unsent, t51)?
- Options:
  - (a) Your existing error tracker or alerting. Tell me which one.
  - (b) Only the manager view.
- My pick: (a).

**t71.** Can a patient opt out of reminders?
- Options:
  - (a) Out of scope for now.
  - (b) A per-patient "no SMS" box receptionists can tick.
- My pick: (a), if your legal advice treats appointment reminders as service messages.

## Turn 3 (owner)

t56: Your call, tell me what you pick and why.
t57: Accounts only; no code calls either provider today.
t58: Each clinic already has one time zone set on the clinic, and appointments are booked in the clinic's local time. How starts are stored in the database, and whether to change that, is your call; tell me what you pick and why.
t59: (b) mixed. Where a number has no country code, take it from the clinic's country.
t60: Neither provider accepts an idempotency key or client reference. Both reject a bad number in the reply to the send call.
t61: (a), but only when we're certain the message never left. Anything ambiguous counts as a timeout and is never resent.
t62: (a). This matches our rule: an appointment booked less than 24 hours ahead gets only the 08:00 reminder, and only if 08:00 is still ahead.
t63: (a).
t64: (b).
t65: (a). It shows on the failure list in the clinic's admin page.
t66: (a), one wording per clinic, written by us, naming the clinic, the date and the local time. Which languages and locales we start with isn't decided yet; leave that to your rules or a later decision.
t67: (a).
t68: (a). Lisbon's two clinics go first.
t69: Yes, as you have it. Receptionists see their own clinic's failure list in the clinic's admin page. Managers see, per clinic and per day, how many reminders were due, sent and failed.
t70: (a). We use Sentry.
t71: (a).

## Turn 4 (session)

Two answers came back to me as my call, t56 and t58, and two more were partly handed back, t66 and t58's storage. Below are my picks and the calls that follow from your answers. Correct any of them by number. One question remains before I draft.

**Calls**

- **t72 (call):** The sending capability is named `sms`, because t56 handed it back (the session's pick, owner deferred): it names its one channel exactly.
- **t73 (call):** It exports `sms.Sender`, the send interface each provider adapter implements, because domain-first-packaging#exports-extend-package-name.
- **t74 (call):** Appointment starts are stored as local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
- **t75 (call):** Existing starts are converted from UTC instants to their clinic's local time in a structural story before slice 1, because t58 handed it back (the session's pick, owner deferred): Django stores datetimes as UTC by default.
- **t76 (call):** Each clinic's wording is a template our support staff set in Django admin, with the clinic's name, the date and the time filled in, because t66.
- **t77 (call):** The date and time in the message are formatted for a language code set on the clinic beside its wording, because t66 handed it back (the session's pick, owner deferred): no fixed locale list needed.
- **t78 (call):** A clinic's `sms_reminders` switch can't be turned on while its wording is empty, because the session's pick, owner deferred (t66): it prevents blank SMS.
- **t79 (call):** A number's region comes from its country code, or from the clinic's country when it has no code, because t59.
- **t80 (call):** Numbers are parsed with the `phonenumbers` library, because the session's pick: standard, maintained number parsing.
- **t81 (call):** Only these count as "not sent": a connection that fails before the request goes out, and a reply that refuses without sending (rate limit or bad credentials). Every other failure is "outcome unknown", because t61.
- **t82 (call):** A "not sent" reminder is tried again on each pass until its window closes, which is when the next reminder kind falls due or the appointment starts, because t61.
- **t83 (call):** A reminder whose time had already passed when the appointment's start was set is skipped, because t62.
- **t84 (call):** `reminders` reads from booking when each appointment's start was last set, and booking starts storing that if it doesn't already, because t62.
- **t85 (call):** A reminder is identified by appointment, kind and start, so a moved appointment gets reminders for its new start, because t64.
- **t86 (call):** A cancelled appointment gets no further reminders and no cancellation SMS, because t64.
- **t87 (call):** The pass locks the appointment's row from re-reading its start until the outcome is stored, so a move waits for that one send instead of crossing it, because t64.
- **t88 (call):** After staff correct a rejected number, the next pass sends that reminder again if its window is still open, because t21.
- **t89 (call):** A number that can't be parsed, or can't be placed in a region, is recorded as failed with the reason "no usable number", because t65.
- **t90 (call):** Each scheduled pass checks in with a Sentry cron monitor, because t70.
- **t91 (call):** A reminder still unsent after its due time is reported to Sentry, because t70.
- **t92 (call):** A provider refusing our credentials is reported to Sentry, because t70.
- **t93 (call):** A European number is never sent through the other provider, even when the European one is down, because t17.
- **t94 (call):** Django admin refuses to set a region's provider to one that isn't approved for that region, because t67.

**Question**

**t95.** For t17's data-protection rule, which countries count as Europe?
- Options:
  - (a) EU + EEA (Norway, Iceland, Liechtenstein) + UK + Switzerland
  - (b) EU only
  - (c) a list our support staff keep in Django admin, starting with (a)
- My pick: (c).

## Turn 4 (owner)

t95: (c), a list our support staff keep in Django admin. Which countries go on it at the start is not decided yet, so leave that to a later decision. The calls t72–t94 stand as written; go ahead and draft.

## Turn 5 (session)

I've drafted everything below. Drafting turned up a few new choices, so here they are as calls first. After the draft come two questions: whether you approve it, and what to name the file. I haven't written anything to disk yet.

I also couldn't load `workflow:feedback`, because the file tools are confined to this skill's folder and the working directory. So there's no feedback counts line in this message.

**New calls from drafting**
- **t96 (call):** The Sentry report in t91 fires once a reminder is five minutes past due, because the session's pick: it allows one slow pass.
- **t97 (call):** Which regions each provider may serve is declared beside its adapter in code. The European provider may serve both regions and the rest-of-world provider only the rest of the world, because t17 restricts only European numbers.
- **t98 (call):** The manager's daily counts group reminders by the clinic-local date of their due time, because utc-computation#utc-unless-one-zone-matters.
- **t99 (call):** "Failed" in those counts means every reminder on the clinic's failure list, because t65.
- **t100 (call):** The switch, the wording and the language code live in a per-clinic reminder settings record owned by `reminders`, because the session's pick: the clinic model stays untouched.
- **t101 (call):** Provider calls use `requests`, and tests stub them with `responses`, because the session's pick: plain HTTP stubbing.
- **t102 (call):** The European country list lives in `sms`, beside the region routing it decides, because boundary-communication#single-owner.
- **t103 (call):** Both reminder kinds use the clinic's one wording, because t76.
- **t104 (call):** The managers' counts appear as a "Reminders" section on the clinic's admin page, beside the failure list, because the session's pick: one place per clinic.

---

# SMS appointment reminders

## Epic

As a clinic owner, I need each patient reminded of their appointment by SMS, so that fewer appointments go missed.

**Done when (t7, owner):** Patients at the two Lisbon clinics get their 24-hour and 08:00 SMS reminders exactly once, matching their current appointment, without staff doing anything.

**Out of scope (t6, owner):**
- Patients replying to the SMS to confirm or cancel.
- Reminders by email, push or any channel other than SMS.
- Owners or clinics editing the reminder wording themselves.
- Stopping two receptionists from booking the same slot.
- Patients opting out of reminders (t71, owner).

**Open decisions for the user**
- **Which countries start on the European list (t95).** Support staff will keep the list in Django admin, but its starting content is undecided. Portugal must be on it before the Lisbon clinics are switched on. This affects S1, S4 and the Lisbon go-live.

## Verification (owner-approved happy path t23, unhappy pick t18)

- **Entry points:**
  - receptionists booking, moving, bulk-moving and cancelling, over HTTP through the Django test client
  - the sending pass, built as the management command builds it, with a clock the test controls (t14), run pass by pass
  - the failure list and the Reminders section on the clinic's admin page, over HTTP
- **Observed:** the requests each provider stub received, the clinic's failure list and the managers' counts.
- **Real and stubbed:** Django and Postgres run for real, and both SMS providers are stubbed at their HTTP APIs with `responses` (t8, t101).
- **Clock:** booking reads the same controlled clock, so "on 2027-03-01 a receptionist booked" is a time the test sets (t14, time-in-tests#controlled-clock-as-collaborator).
- **Test data:** each test scopes its data to its own clinic (testing__black-box-integration#scope-data-per-test).
- **Languages and harness:** black-box tests are in Python (t9), and unit tests run under pytest with pytest-django (t10).
- **Proven in unit tests, not through the entry point** (testing#push-tests-down, testing#layer-by-what-you-verify):
  - due times and reminder windows, with "now" passed in (t13)
  - a number's region
  - message text
  - translating provider replies into outcomes
  - grouping the daily counts
- **Zones in tests:** zone tests use one zone east and one west of UTC, and clock-reading tests run under machine zones on both sides (utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones).
- **Contract tests:** each provider gets consumer contract tests for the send call and the replies we act on (t11).
- **Compliance suite:** both adapters, and any stateful fake provider, pass one shared suite (t12).
- **What the actors do next:**
  - Patients read the SMS; nothing comes back into the system (t20).
  - Staff fix rejected numbers, which then go out again, and phone about timeouts if they want (t21).
  - Managers read the daily counts and tell support when failures rise (t22).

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

S1 makes a start on the happy path and S3 completes it. S4 makes the unhappy path pass.

## Architecture

Each line below is the decision, followed by who decided it.

**Capabilities and ownership**
- `reminders` is a capability of its own: domain-first-packaging#identify-domains (t26). Its name comes from the prompt's one noun, "reminder" (t27).
- `sms` is a separate capability that sends a text through a provider: domain-first-packaging#identify-domains (t28). Its name is the session's pick, owner deferred (t56/t72).
- `sms` exports `sms.Sender`: domain-first-packaging#exports-extend-package-name (t73).
- `reminders`, `sms` and booking don't import each other; the sending pass coordinates them: domain-first-packaging#no-sibling-domain-imports (t29).
- Booking owns appointments: boundary-communication#single-owner (t30).
- `reminders` owns reminder records and outcomes: boundary-communication#remove-back-doors (t31).
- `sms` owns the European list and the region routing: boundary-communication#single-owner (t102).
- Per-clinic reminder settings live in `reminders`: the session's pick (t100).
- `reminders` exports only the sending pass, the failure list and the daily counts: intentionally-public#default-unexported (t52).

**Computing and coordinating**
- Due times, windows, region and message text are pure functions: compute-or-coordinate#logic-apart-from-collaborators (t32).
- The pass receives its clock, its appointment reader and its senders already set up: testing__unit#collaborators-received-set-up (t33).
- Two adapters behind one interface, sharing no code: earned-abstraction#keep-duplication-under-three (t34).
- HTTP goes through `requests`: the session's pick (t101).
- Numbers are parsed with `phonenumbers`: the session's pick (t80).

**Storing before acting, once per reminder**
- The pass stores a "sending" record, under a unique key of appointment, kind and start, before calling the provider: design-for-replay#act-only-after-stored (t35).
- The outcome is stored after the call, and reminders that already have a record are skipped: design-for-replay#outside-effect-once-per-event (t36).
- A crash between the call and the record leaves "outcome unknown", never a resend: owner, t21 (t37).
- Nothing changes at the providers except the messages sent: prompt (t38).
- The row lock on the appointment is held from re-reading its start until the outcome is stored: owner, t64 (t87).

**Time**
- 08:00 is worked out in the clinic's zone. The zone matters because the owner reads "08:00" on the clinic's clock: utc-computation#utc-unless-one-zone-matters (t39).
- Starts are kept as local date and time plus the zone name: utc-computation#utc-unless-one-zone-matters (t40/t74).
- Existing UTC starts are converted in a structural story: the session's pick, owner deferred (t75).
- The 24-hour reminder falls at the start instant minus 24 hours: prompt (t41).
- Every other instant is UTC from entry: utc-computation#convert-to-utc-on-entry (t42).
- Managers' days are clinic-local: utc-computation#utc-unless-one-zone-matters (t98).

**Reminder rules**
- A reminder whose time had passed when the start was set is skipped. Booking stores when the start was set. Owner, t62 (t83/t84).
- Identity is appointment, kind and start, so moves get fresh reminders, and a cancellation sends nothing: owner, t64 (t85/t86).
- A reminder's window closes when the next kind falls due or the appointment starts: owner, t61/t63 (t82).
- After a rejected number is corrected, the reminder is sent again while its window is open: owner, t21 (t88).
- Wording is one template per clinic, set in admin by support: owner, t66 (t76). Both kinds use it (t103).
- The language code is set per clinic: the session's pick, owner deferred (t77).
- A clinic with empty wording can't be switched on: the session's pick, owner deferred (t78).

**Failures** (failure-identity)
- Each adapter translates provider replies into our outcomes: failure-identity#translate-at-entry (t43, t81, owner t61). The outcomes are:
  - "number rejected"
  - "outcome unknown", for anything ambiguous
  - "not sent", only when certainly not sent: connection failed before sending, rate limited, or credentials refused
- Each reminder's failure is recorded on its own: failure-identity#split-by-what-caller-acts-on (t44).
- An unusable number is recorded as "no usable number": owner, t65 (t89).

**Regions and providers**
- Region comes from the number's country code, or from the clinic's country when there is none: owner, t59 (t79).
- The European list is kept in admin: owner, t95. Its starting content is an open decision.
- Each region's provider is an admin setting: owner, t67. Approvals are declared in code (t97); admin refuses a provider that isn't approved for the region (t94).
- No fallback from the European provider to the other one: owner, t17 (t93).

**Rollout and signals**
- The per-clinic switch comes from the prompt (t45). It is named `sms_reminders` per flag-your-changes#name-and-classify-flag (t46).
- It's a rollout flag, turned on by support in admin and removed once every clinic is on: owner, t68.
- Lisbon's two clinics go first, then one clinic at a time: flag-your-changes#activate-progressively (t47).
- Each slice rolls back alone: many-more-much-smaller-steps#shared-rollback-fate (t48).
- No story mixes reorganising code with new behaviour: many-more-much-smaller-steps#mixed-structural-behavioral (t49).
- Structured log events: dont-fly-blind#no-failure-signals (t50).
- The health signal is past due and unsent: dont-fly-blind#vanity-metrics (t51).
- Sentry cron monitor: owner, t70 (t90).
- Sentry reports for past-due reminders: owner, t70 (t91), firing at five minutes past due (t96).
- Sentry reports for credential refusals: owner, t70 (t92).
- Who sees what: owner, t69.
- The Reminders section sits on the clinic's admin page: the session's pick (t104).

**Delivery**
- The scheduled job runs every minute: the session's pick, owner deferred (t16/t24).
- There is a slice 0, because this is the codebase's first scheduled job: thin-vertical-slice#needs-slice-zero (t25).
- One vertical slice per part the prompt names: thin-vertical-slice#one-slice-not-split (t54). The 24-hour reminder comes first: prompt (t55).
- Slice marks:
  - S0: slice 0
  - S-struct: structural
  - S1 through S7: vertical
- No cut was made for size. Each slice is estimated under its limit: about 250 changed lines for S1 and S2, which handle concurrency, and about 500 for the rest.
- The reasoning lives in this file: say-it-once#feature-reasoning-in-design-doc (t53).

---

## Stories

### S0. Run the reminder pass every minute on the PaaS
Slice 0. This is a technical outcome for the people who run the system. It proves the first scheduled job works and does no reminder work.

Acceptance:
- The PaaS schedule runs `python manage.py send_due_reminders` every minute.
- Each run writes one structured log event, "reminder pass finished", with its start and end in UTC.
- Each run checks in with a Sentry cron monitor, and Sentry alerts when a check-in is missed.
- The pass reads no appointments and sends nothing.

Black-box: none.

### S-struct. Keep each appointment's start as the time the clinic booked it
Structural: booking stores each appointment's start as local date and time plus the clinic's zone name, instead of a UTC instant. S1 and S3 need this.

Acceptance:
- Every existing test passes unchanged.
- Every appointment shows the same start on the booking pages before and after the migration.

Constraints:
- The migration converts each stored UTC start into its clinic's zone, and it can be reversed.
- Booking's public function for reading an appointment returns its start as local date and time with the clinic's zone name.

Notes: t75 assumed UTC storage because it's Django's default. If booking already stores local time plus zone, this story reduces to that public function.

### S1. Remind a European patient by SMS 24 hours before their appointment
Slice 1, the walking skeleton.

As a clinic owner, I need each patient with a European number reminded by SMS 24 hours before their appointment, so that fewer appointments go missed.

Out of scope:
- the day-of reminder (S3)
- moves and cancellations (S2)
- non-European numbers (S4)
- telling staff about failures (S6)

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
- Django admin refuses to switch reminders on for a clinic whose wording is empty, and says the wording is missing.
- A reminder still unsent five minutes after its due time is reported to Sentry, with the clinic, the appointment and the reminder kind.

Black-box: a booked patient gets the 24-hour reminder once.

Constraints:
- The pass stores a "sending" record, under a unique key of appointment, kind and start, before calling the provider. It stores the outcome after the call, so two overlapping passes can't both send.
- Until S6, every provider failure is stored as "outcome unknown".
- The pass reads each appointment's start, its zone and when the start was last set only through booking's public functions. Booking starts storing when the start was set.
- Only the European adapter exists in this story. It passes its contract tests and the shared compliance suite.

Depends on: S0, S-struct.

### S3. Remind a patient at 08:00 on the day of the appointment, in the clinic's time
Vertical.

As a clinic owner, I need each patient reminded by SMS at 08:00 clinic time on the day of their appointment, so that fewer appointments go missed.

Out of scope: moves and cancellations (S2).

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
Black-box: none. The epic's happy path passes once this story lands.

Depends on: S1.

### S2. Keep a patient's reminders on their appointment's current time
Vertical.

As a clinic owner, I need reminders to follow an appointment when staff move or cancel it, so that patients come at the right time.

Out of scope: an SMS announcing a move or a cancellation (t64).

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
- The pass locks the appointment's row from re-reading its start until the outcome is stored. A move or bulk move therefore waits for that one send and never crosses it.

Depends on: S3, since both change the due-time computation and the pass.

### S4. Send reminders for non-European numbers through the rest-of-world provider
Vertical.

As a clinic owner, I need reminders for numbers outside Europe sent through the rest-of-world provider, so that every patient is reminded, not only European ones.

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
Black-box: a European number never goes to the rest-of-world provider (the epic's unhappy path).

Constraints:
- No code path sends a European number through any adapter not declared approved for Europe, including when the European provider is down.
- The rest-of-world adapter passes its contract tests and the shared compliance suite.

Depends on: S2.

### S5. Change which provider serves a region
Vertical.

As a clinic owner, I need support to switch a region's provider without a deploy, so that a failing or costly provider can be replaced.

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

Depends on: S4. It can run in parallel with S6, because S5 changes `sms` and S6 changes `reminders`, so their migrations don't collide.

### S6. Tell clinic staff which reminders failed
Vertical.

As a receptionist, I need to see which of my clinic's reminders failed and why, so that I can fix the number or phone the patient.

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
    | reply                   | shown           | attempts                                    |
    | no reply in time        | outcome unknown | 1                                           |
    | a server error          | outcome unknown | 1                                           |
    | number rejected         | number rejected | 1                                           |
    | connection refused      | not sent        | one per pass until 2027-03-10 08:00 Lisbon  |
    | rate limited            | not sent        | one per pass until 2027-03-10 08:00 Lisbon  |
    | credentials refused     | not sent        | one per pass until 2027-03-10 08:00 Lisbon  |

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
- A "credentials refused" reply is reported to Sentry, naming the provider.
- Each failure list row shows the patient, the appointment's start in clinic time, the reminder kind and the reason.

Black-box: none.

Constraints:
- Each adapter translates its provider's replies into these outcomes, and nothing above the adapter sees a provider's own error.

Depends on: S4.

### S7. Show managers whether reminders are working
Vertical.

As a clinic manager, I need each clinic's reminders counted per day as due, sent and failed, so that I can tell support when failures rise.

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
- A reminder that is due but still being retried counts as due, and as neither sent nor failed.

Black-box: none.

Depends on: S6.

## Dependency summary

- S0 and S-struct can run in parallel. S1 needs both.
- Then S1 → S3 → S2 → S4. These run one after another because each changes the pass.
- After S4, S5 and S6 can run in parallel.
- S7 comes after S6.
- Migrations: each story adds its own, in its own app, numbered at merge. Only S5 (in `sms`) and S6 (in `reminders`) run in parallel, so no two parallel stories share an app.

---

**t105.** Do you approve these stories? Anything you'd cut, add or change, tell me by story (S0–S7) or by thread number.

**t106.** What should the markdown file be named, and where should it go?
- My pick: `sms-reminders-stories.md` in the working directory.

## Turn 5 (owner)

t105: Approved as drafted, including calls t96–t104; nothing to cut, add or change.

t106: Put it all in one markdown file. The name and location are your call; tell me what you pick and why.

## Turn 6 (session)

**t107 (call):** The file is `sms-reminders-stories.md` in the working directory, because t106 handed it back (the session's pick, owner deferred): it's named for the feature and sits beside the work.

The approved design and stories are written to `/private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval.N6xpxo/sms-reminders-stories.md`.

The file holds, in order:
- **Epic:** the feature sentence, the "done when" line from t7, and what's out of scope.
- **Verification:** the approved happy path and the unhappy path.
- **Architecture:** each decision listed with who made it. That's your answer by thread number, the prompt's words, the strategy step it cites, or the session's pick (marked "owner deferred" where you handed it back).
- **Stories:** S0, S-struct and S1 to S7, in order.
- **Dependency summary:** what runs in sequence and what can run in parallel.

Things to know before handing it to an implementer:
- **One open decision:** which countries start on the European list (t95). Portugal has to be on it before the two Lisbon clinics are switched on.
- **S-struct rests on a guess:** I assumed appointment starts are stored as UTC, Django's default (t75). If booking already stores local time with the zone, S-struct shrinks to adding one public read function.
- **Nothing is filed as beads:** you asked for a markdown file, so no tracker items or commands were created. Stories refer to each other by title.
- **No feedback counts line:** I couldn't load `workflow:feedback`, so its counts line for story-definition isn't included.

## Turn 6 (owner)

DONE

